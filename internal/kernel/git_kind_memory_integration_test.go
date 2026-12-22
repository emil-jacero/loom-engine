//go:build integration

package kernel

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The integration tests of the storage kind git for the memory of git and of
// the programs that it starts. Each test sets a small limit, so that it needs
// little memory itself. Loom reads the memory on Linux only, so the tests of
// the limit run on Linux only.

// memoryLimit is far over the memory of a small read, which is 10 to 35 MiB,
// and far under what a server of these tests makes git keep.
const memoryLimit = 64 << 20

// onLinux skips a test on a system where Loom does not read the memory.
func onLinux(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("Loom limits the memory of git on Linux only")
	}
}

// serveNames starts a web server that answers a call for the names of a
// repository with a list of about this many bytes, and with no branch main in
// it. With wait, the list has no end: the server sends that many bytes and
// then nothing more, until git goes. It returns the address of the repository.
func serveNames(t *testing.T, size int, wait bool) (place string) {
	t.Helper()
	packet := func(w io.Writer, line string) error {
		_, err := fmt.Fprintf(w, "%04x%s", len(line)+4, line)
		return err
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tool.git/info/refs" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		packet(w, "# service=git-upload-pack\n")
		io.WriteString(w, "0000")
		id, long := strings.Repeat("1", 40), strings.Repeat("a", 60_000)
		capabilities := "\x00allow-tip-sha1-in-want shallow object-format=sha1"
		for i := 0; i*len(long) < size; i++ {
			if packet(w, fmt.Sprintf("%s refs/heads/%d-%s%s\n", id, i, long, capabilities)) != nil {
				return
			}
			capabilities = ""
		}
		if wait {
			http.NewResponseController(w).Flush()
			<-r.Context().Done()
			return
		}
		io.WriteString(w, "0000")
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	return server.URL + "/tool.git"
}

// largeCommit makes a repository whose branch main holds a commit with a
// message of this many bytes, all the same letter, so that it is small in a
// download. It returns the address of the folder and the id of the commit.
func largeCommit(t *testing.T, size int) (place, id string) {
	t.Helper()
	place = toolRepo(t)
	gitSettings(t, "")
	cmd := exec.Command("git", "hash-object", "-t", "commit", "-w", "--stdin", "--literally")
	cmd.Dir = strings.TrimPrefix(place, "file://")
	head, _, _ := strings.Cut(toolCommit, "\n\n")
	cmd.Stdin = io.MultiReader(strings.NewReader(head+"\n\n"), io.LimitReader(letters{}, int64(size)))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git hash-object: %v", err)
	}
	id = strings.TrimSpace(string(out))
	inRepo(t, place, "update-ref", "refs/heads/main", id)
	return place, id
}

// letters is a text with no end that holds one letter only.
type letters struct{}

func (letters) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	return len(p), nil
}

// gitReads are the two reads of the storage kind git at a place.
func gitReads(kind GitKind, place, id string) map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"Resolve": func(ctx context.Context) error {
			_, err := kind.Resolve(ctx, gitSource(place, "main"))
			return err
		},
		"Read": func(ctx context.Context) error {
			_, err := kind.Read(ctx, place, id)
			return err
		},
	}
}

// mustStopForMemory checks that the read ends by itself in 10 seconds, that
// its message names this place and this limit and says that it is the memory,
// and that no file and no process of git stays.
func mustStopForMemory(t *testing.T, read func(context.Context) error, place, limit string) {
	t.Helper()
	mustBeEmpty := emptyTemp(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	err := read(ctx)
	if err == nil {
		t.Fatal("the read gives no error, want a stop at the limit of the memory")
	}
	if ctx.Err() != nil {
		t.Fatalf("the read did not end at the limit of the memory, but after 10 seconds: %v", err)
	}
	mustSay(t, err.Error(), place, limit, "memory")
	mustBeEmpty()
	noProcessIn(t, os.Getenv("TMPDIR"))
}

// noProcessIn checks that no process works in a folder under this one. git
// works in its temporary repository, and so does each program that it starts.
// A process that was just killed gets 5 seconds to go.
func noProcessIn(t *testing.T, folder string) {
	t.Helper()
	folder, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		left = nil
		processes, _ := filepath.Glob("/proc/[0-9]*")
		for _, process := range processes {
			// The name of a folder that was removed ends in " (deleted)".
			if dir, err := os.Readlink(process + "/cwd"); err == nil && strings.HasPrefix(dir, folder+"/") {
				command, _ := os.ReadFile(process + "/cmdline")
				left = append(left, strings.ReplaceAll(string(command), "\x00", " "))
			}
		}
		if len(left) == 0 {
			return
		}
	}
	t.Errorf("5 seconds after the refusal these processes are left: %q", left)
}

func TestGitKindStopsAListOfNamesThatFillsTheMemory(t *testing.T) {
	// Scenario: A list of names that fills the memory is stopped
	// Fails when: a list of names is kept in memory past the limit until the time is over, the message does not name the place, the limit and the memory, or a process of git goes on after the refusal
	onLinux(t)
	gitSettings(t, "")
	place := serveNames(t, 2*memoryLimit, true)
	for name, read := range gitReads(GitKind{MaxMemory: memoryLimit}, place, toolCommitID) {
		t.Run(name, func(t *testing.T) {
			mustStopForMemory(t, read, place, "64 MiB")
		})
	}
}

func TestGitKindCountsTheMemoryOfAllProgramsOfGitTogether(t *testing.T) {
	// Scenario: A list of names that fills the memory is stopped
	// Fails when: only the memory of git itself is counted, or the memory of each program alone, so that two programs that are each under the limit are together over it and go on
	onLinux(t)
	gitSettings(t, "")
	// The stand-in for ssh starts two programs. Each keeps 50 MiB in memory
	// and then waits.
	const keep = "(head -c 52428800 /dev/zero; sleep 30) | tail -c 52428801"
	ssh, _ := script(t, keep+" &\n"+keep+" &\nwait")
	t.Setenv("GIT_SSH_COMMAND", ssh)
	t.Setenv("GIT_SSH_VARIANT", "ssh")
	const place = "ssh://git.example/tool.git"
	mustStopForMemory(t, func(ctx context.Context) error {
		_, err := GitKind{MaxMemory: 80 << 20}.Resolve(ctx, gitSource(place, "main"))
		return err
	}, place, "80 MiB")
}

func TestGitKindStopsACommitThatUnpacksPastTheMemoryLimit(t *testing.T) {
	// Scenario: A commit that unpacks to more than the memory limit is stopped
	// Fails when: a commit that is small in the download and large in memory is unpacked past the limit, or the message names the size of the record and not the place, the limit and the memory
	onLinux(t)
	folder, id := largeCommit(t, 2*memoryLimit)
	place := serveGit(t, folder, 0).place
	for name, read := range gitReads(GitKind{MaxMemory: memoryLimit}, place, id) {
		t.Run(name, func(t *testing.T) {
			mustStopForMemory(t, read, place, "64 MiB")
		})
	}
}

func TestGitKindTakesAReadUnderTheMemoryLimit(t *testing.T) {
	// Scenario: A list of names that fills the memory is stopped
	// Fails when: a small read that stays under the limit of the memory is refused, from a web server or from a folder
	folder := toolRepo(t)
	gitSettings(t, "")
	for name, place := range map[string]string{"web server": serveGit(t, folder, 0).place, "folder": folder} {
		for what, read := range gitReads(GitKind{MaxMemory: memoryLimit}, place, toolCommitID) {
			t.Run(what+" from a "+name, func(t *testing.T) {
				if err := read(t.Context()); err != nil {
					t.Errorf("the read is refused: %v", err)
				}
			})
		}
	}
}

func TestGitKindWithNoMemoryLimitSetTakesAReadOver100MiB(t *testing.T) {
	// Scenario: A list of names that fills the memory is stopped
	// Fails when: a limit of zero means no memory, or the 100 MiB of a download in place of 1 GiB, so that a read that needs about 200 MiB of memory is refused
	gitSettings(t, "")
	// git needs about three times the memory of the list.
	place := serveNames(t, 60<<20, false)

	message := mustNotResolve(t, place, "main")

	// The list is read to its end, and it holds no branch main.
	mustSay(t, message, `no branch or tag "main"`, place)
}
