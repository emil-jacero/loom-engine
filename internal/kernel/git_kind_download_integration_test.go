//go:build integration

package kernel

import (
	"context"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The integration tests of the storage kind git for the size of a download.
// The real git program serves a repository in a temporary folder, over http on
// this computer or from the folder. A repository leaves out the files of a
// commit only when its setting uploadpack.allowFilter is on, so one repository
// stands for each kind of server.

// largeRepo makes a repository whose branch main holds a commit with this many
// files of this many bytes each. The bytes are the same at each run and do not
// compress. It returns the address of the folder and the id of the commit.
func largeRepo(t *testing.T, files, size int) (place, id string) {
	t.Helper()
	gitSettings(t, "")
	place = "file://" + filepath.Join(t.TempDir(), "tool.git")
	dir := strings.TrimPrefix(place, "file://")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	inRepo(t, place, "init", "-q", "--object-format=sha1", "-b", "main")
	source := rand.NewChaCha8([32]byte{1})
	for i := range files {
		content := make([]byte, size)
		source.Read(content)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("part-%d.bin", i)), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inRepo(t, place, "add", ".")
	inRepo(t, place, "commit", "-q", "-m", "Add the parts.")
	return place, inRepo(t, place, "rev-parse", "main")
}

// gitServer serves a repository over http and counts the bytes that it sends.
type gitServer struct {
	place string
	sent  atomic.Int64
	// pauseAfter is the number of bytes after which the server sends nothing
	// more and waits for git to go. Zero means that it sends everything.
	pauseAfter int64
	// left is closed when git goes while the server waits.
	left chan struct{}
	once sync.Once
}

// serveGit serves the repository at the address of a folder with git
// http-backend, the web server part of git.
func serveGit(t *testing.T, folder string, pauseAfter int64) *gitServer {
	t.Helper()
	out, err := exec.Command("git", "--exec-path").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := strings.TrimPrefix(folder, "file://")
	backend := &cgi.Handler{
		Path: filepath.Join(strings.TrimSpace(string(out)), "git-http-backend"),
		Root: "/",
		Env: []string{
			"GIT_PROJECT_ROOT=" + filepath.Dir(dir), "GIT_HTTP_EXPORT_ALL=1",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		},
		Logger: log.New(io.Discard, "", 0),
		Stderr: io.Discard,
	}
	s := &gitServer{pauseAfter: pauseAfter, left: make(chan struct{})}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backend.ServeHTTP(&countedAnswer{ResponseWriter: w, server: s, ctx: r.Context()}, r)
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	s.place = server.URL + "/" + filepath.Base(dir)
	return s
}

// countedAnswer counts the bytes of an answer for its server, and waits when
// the server has sent enough.
type countedAnswer struct {
	http.ResponseWriter
	server *gitServer
	ctx    context.Context
}

func (a *countedAnswer) Write(p []byte) (int, error) {
	n, err := a.ResponseWriter.Write(p)
	sent := a.server.sent.Add(int64(n))
	if err != nil || a.server.pauseAfter == 0 || sent < a.server.pauseAfter {
		return n, err
	}
	http.NewResponseController(a.ResponseWriter).Flush()
	<-a.ctx.Done()
	a.server.once.Do(func() { close(a.server.left) })
	return n, a.ctx.Err()
}

// emptyTemp points the folder for temporary files at an empty one, and
// returns a check that it is empty again.
func emptyTemp(t *testing.T) (mustBeEmpty func()) {
	t.Helper()
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	return func() {
		t.Helper()
		left, err := os.ReadDir(temp)
		if err != nil {
			t.Fatal(err)
		}
		if len(left) != 0 {
			t.Errorf("the folder for temporary files holds %v, want nothing", left)
		}
	}
}

func TestGitKindReadsACommitWithoutItsFiles(t *testing.T) {
	// Scenario: A commit is read without its files
	// Fails when: a resolve or a read makes a server that can leave out the files of a commit send them, or is refused because the files are larger than the limit
	const limit = 1 << 20
	folder, id := largeRepo(t, 1, 3<<20)
	inRepo(t, folder, "config", "uploadpack.allowFilter", "true")
	kind := GitKind{MaxDownload: limit}

	t.Run("Resolve", func(t *testing.T) {
		server := serveGit(t, folder, 0)
		got, err := kind.Resolve(t.Context(), gitSource(server.place, "main"))
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if got.ContentID != id {
			t.Errorf("the content id is %s, want %s", got.ContentID, id)
		}
		if sent := server.sent.Load(); sent > limit {
			t.Errorf("the server sent %d bytes, want the commit without its file of %d bytes", sent, 3<<20)
		}
	})
	t.Run("Read", func(t *testing.T) {
		server := serveGit(t, folder, 0)
		got, err := kind.Read(t.Context(), server.place, id)
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		if !strings.HasSuffix(string(got), "\n\nAdd the parts.\n") {
			t.Errorf("the record is %q, want the commit with the message Add the parts.", got)
		}
		if sent := server.sent.Load(); sent > limit {
			t.Errorf("the server sent %d bytes, want the commit without its file of %d bytes", sent, 3<<20)
		}
	})
}

func TestGitKindStopsADownloadOverTheLimit(t *testing.T) {
	// Scenario: A download of git that is too large is stopped
	// Fails when: a server sends all files of a commit, together more than the limit, and a resolve or a read gives the commit, its message does not name the place and the limit, or a file of the download stays
	for _, tc := range []struct {
		name        string
		files, size int
		web         bool
	}{
		{"one file from a web server", 1, 3 << 20, true},
		{"one file from a folder", 1, 3 << 20, false},
		{"files that are each under the limit", 60, 3<<20/60 + 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			place, id := largeRepo(t, tc.files, tc.size)
			if tc.web {
				place = serveGit(t, place, 0).place
			}
			mustBeEmpty := emptyTemp(t)
			// The files alone have the size of the limit, and the commit
			// comes on top.
			kind := GitKind{MaxDownload: 3 << 20}

			if got, err := kind.Resolve(t.Context(), gitSource(place, "main")); err == nil {
				t.Errorf("Resolve is %+v, want an error", got)
			} else {
				mustSay(t, err.Error(), place, "3 MiB")
			}
			mustBeEmpty()
			if got, err := kind.Read(t.Context(), place, id); err == nil {
				t.Errorf("Read gives %q, want an error", got)
			} else {
				mustSay(t, err.Error(), place, "3 MiB")
			}
			mustBeEmpty()
		})
	}
}

func TestGitKindEndsADownloadAtTheLimitAndNotAtItsEnd(t *testing.T) {
	// Scenario: A download of git that is too large is stopped
	// Fails when: the size is looked at only after git has everything, so that a server that never ends its answer is stopped by the time and not by the limit, or git goes on after the refusal
	folder, _ := largeRepo(t, 1, 3<<20)
	server := serveGit(t, folder, 2<<20)
	mustBeEmpty := emptyTemp(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	got, err := GitKind{MaxDownload: 1 << 20}.Resolve(ctx, gitSource(server.place, "main"))

	if err == nil {
		t.Fatalf("Resolve is %+v, want an error", got)
	}
	if ctx.Err() != nil {
		t.Fatalf("the download did not end at the limit, but after 10 seconds: %v", err)
	}
	mustSay(t, err.Error(), server.place, "1 MiB")
	mustBeEmpty()
	select {
	case <-server.left:
	case <-time.After(5 * time.Second):
		t.Error("5 seconds after the refusal git still holds its connection to the server")
	}
}

func TestGitKindTakesADownloadUnderTheLimit(t *testing.T) {
	// Scenario: A download of git that is too large is stopped
	// Fails when: a server sends all files of a commit, and a download under the limit is refused, or a limit of zero means no download or the 4 MiB of a record in place of 100 MiB
	for _, tc := range []struct {
		name string
		size int
		kind GitKind
	}{
		{"a limit just over the files", 3 << 20, GitKind{MaxDownload: 3<<20 + 512<<10}},
		{"the limit of the spec", 5 << 20, GitKind{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			folder, id := largeRepo(t, 1, tc.size)
			got, err := tc.kind.Resolve(t.Context(), gitSource(folder, "main"))
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got.ContentID != id {
				t.Errorf("the content id is %s, want %s", got.ContentID, id)
			}
		})
	}
}

func TestGitKindNamesTheCauseAtAServerThatSendsAllFiles(t *testing.T) {
	// Scenario: A warning of git does not hide the cause
	// Fails when: a server that cannot leave out files does not hold the commit id, and the message repeats the warning of git about the filter in place of the cause
	place := toolRepo(t)
	gitSettings(t, "")
	missing := strings.Repeat("1", 40)
	_, readErr := GitKind{}.Read(t.Context(), place, missing)
	if readErr == nil {
		t.Fatal("Read of a commit id that the place does not hold gives no error")
	}
	for what, message := range map[string]string{"Resolve": mustNotResolve(t, place, missing), "Read": readErr.Error()} {
		mustSay(t, message, place, "not our ref "+missing)
		if strings.Contains(message, "filter") {
			t.Errorf("the message of %s names the filter and not the cause: %q", what, message)
		}
	}
}
