package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// The command tests of slice S3 of the change outside-kinds for the sources
// that are refused before any call. A server in the test process counts the
// calls, and a stand-in for git notes each start, so no program outside Go
// is needed.

// outside is what an add could reach: a server on this computer that counts
// the connections to it, and a stand-in for git, first on the path, that
// fails and notes each start.
type outside struct {
	host  string
	calls atomic.Int32
	log   string
}

func newOutside(t *testing.T) *outside {
	t.Helper()
	o := &outside{}
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			o.calls.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	o.host = strings.TrimPrefix(server.URL, "http://")
	dir := t.TempDir()
	o.log = filepath.Join(dir, "started.log")
	text := "#!/bin/sh\necho started >> " + shellQuoted(o.log) + "\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return o
}

// mustBeUntouched checks that no call was made and that git was not started.
func (o *outside) mustBeUntouched(t *testing.T) {
	t.Helper()
	if n := o.calls.Load(); n != 0 {
		t.Errorf("the add made %d calls to the server, want none", n)
	}
	if starts, err := os.ReadFile(o.log); !os.IsNotExist(err) {
		t.Errorf("the add started git: the log holds %q (%v), want no log", starts, err)
	}
}

// sourceRefused adds a source as the artifact tool, which must fail, print
// nothing and add no revision. It returns the error text.
func sourceRefused(t *testing.T, source string, options ...string) string {
	t.Helper()
	printed, refusal := loomRefused(t, append([]string{"artifact", "add", "tool", source, "-m", "The tool."}, options...)...)
	if printed != "" {
		t.Errorf("the refused add printed %q, want nothing", printed)
	}
	if got := loom(t, "artifact", "list"); got != "no project artifact\n" {
		t.Errorf("after the refused add loom artifact list prints %q, want no project artifact", got)
	}
	return refusal
}

// mustNotBeInTheStore fails when a file under LOOM_HOME holds the text.
func mustNotBeInTheStore(t *testing.T, text string) {
	t.Helper()
	err := filepath.WalkDir(os.Getenv("LOOM_HOME"), func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if strings.Contains(string(content), text) {
			t.Errorf("the file %s of the store holds %q", entry.Name(), text)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestArtifactAddRefusesAPasswordInASource(t *testing.T) {
	// Scenario: A password in a source is refused
	// Fails when: an add of a source with a password calls the server, starts git or adds a revision, its message does not say that a source holds no login, or the password reaches the message, the output or the store
	for _, tc := range []struct{ name, start, rest string }{
		{"git over https", "git+https://me:secret@", "/tool.git@main"},
		{"git over http", "git+http://me:secret@", "/tool.git@main"},
		{"git over ssh", "git+ssh://git:secret@", "/tool.git@main"},
		{"a web page", "http://me:secret@", "/tool"},
		{"an OCI artifact", "oci://me:secret@", "/charts/app:1.2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectEnv(t)
			o := newOutside(t)
			refusal := sourceRefused(t, tc.start+o.host+tc.rest)
			mustContain(t, "the message", refusal, "login")
			if strings.Contains(refusal, "secret") {
				t.Errorf("the message %q prints the password", refusal)
			}
			mustNotBeInTheStore(t, "secret")
			o.mustBeUntouched(t)
		})
	}
}

func TestArtifactAddRefusesAUserNameInAWebAddress(t *testing.T) {
	// Scenario: A user name with no password in a web address is refused
	// Fails when: an add of a web address with a user name calls the server or adds a revision, its message does not say that a source holds no login, or the user name reaches the message, the output or the store
	projectEnv(t)
	o := newOutside(t)
	refusal := sourceRefused(t, "http://token@"+o.host+"/tool")
	mustContain(t, "the message", refusal, "login")
	if strings.Contains(refusal, "token") {
		t.Errorf("the message %q prints the user name", refusal)
	}
	mustNotBeInTheStore(t, "token@")
	o.mustBeUntouched(t)
}

func TestArtifactAddRefusesAUserNameInAGitWebAddress(t *testing.T) {
	// Scenario: A user name with no password in a git web address is refused
	// Fails when: an add of a git+https or a git+http address with a user name calls the server, starts git or adds a revision, its message does not say that a source holds no login, or the user name reaches the message, the output or the store
	for _, start := range []string{"git+https://", "git+http://"} {
		t.Run(start, func(t *testing.T) {
			projectEnv(t)
			o := newOutside(t)
			refusal := sourceRefused(t, start+"token@"+o.host+"/tool.git@main")
			mustContain(t, "the message", refusal, "holds no login")
			if strings.Contains(refusal, "token") {
				t.Errorf("the message %q prints the user name", refusal)
			}
			mustNotBeInTheStore(t, "token@")
			o.mustBeUntouched(t)
		})
	}
}

func TestArtifactAddRefusesAWebAddressOf1001Characters(t *testing.T) {
	// Scenario: A source that is too long is refused
	// Fails when: an add of a web address of 1001 characters calls the server or adds a revision, or its message does not name the limit of 1000
	projectEnv(t)
	o := newOutside(t)
	start := "http://" + o.host + "/"
	mustContain(t, "the message", sourceRefused(t, start+strings.Repeat("a", 1001-len(start))), "1000")
	o.mustBeUntouched(t)
}

func TestArtifactAddRefusesAGitSourceWithNoName(t *testing.T) {
	// Scenario: A git source with no name is refused
	// Fails when: an add of a git source with no name starts git, calls the server or adds a revision, or its message does not say that a branch, a tag or a commit id is missing
	projectEnv(t)
	o := newOutside(t)
	mustContain(t, "the message", sourceRefused(t, "git+http://"+o.host+"/tool.git"), "branch", "tag", "commit id", "missing")
	o.mustBeUntouched(t)
}

func TestArtifactAddStartsNoGitForANameWithAHyphen(t *testing.T) {
	// Scenario: A name that reads as an option is refused
	// Fails when: an add of a git source whose name starts with a hyphen starts git or adds a revision, or its message does not name the hyphen
	projectEnv(t)
	o := newOutside(t)
	mustContain(t, "the message", sourceRefused(t, "git+http://"+o.host+"/tool.git@--upload-pack=run"), "hyphen")
	o.mustBeUntouched(t)
}

func TestArtifactAddOfAGitSourceSaysThatGitIsMissing(t *testing.T) {
	// Scenario: A commit without git is refused
	// Fails when: an add of a git source with no git program on the path adds a revision, or its message does not say that git is missing
	projectEnv(t)
	t.Setenv("PATH", t.TempDir())
	mustContain(t, "the message", sourceRefused(t, "git+file:///srv/tool.git@main"), "git is missing")
}

func TestArtifactAddTakesAFileWhoseNameStartsLikeASource(t *testing.T) {
	// Scenario: A file whose name starts like a source is added by its path
	// Fails when: a path that holds the start of a source after ./ is read as that source and not as a file, or another content than that of the file is revision 1
	for _, tc := range []struct{ name, folder, path string }{
		{"oci", "oci:", "./oci:/x"},
		{"git", "git+file:", "./git+file:/x"},
		{"web", "https:", "./https:/x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectEnv(t)
			t.Chdir(t.TempDir())
			if err := os.Mkdir(tc.folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tc.folder, "x"), []byte(addedNotes), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := loom(t, "artifact", "add", "notes", tc.path, "-m", addedNotesWhy); got != "loom:notes@1\n" {
				t.Errorf("loom artifact add printed %q, want %q", got, "loom:notes@1\n")
			}
			if got := loom(t, "artifact", "show", "notes@1"); got != addedNotes {
				t.Errorf("loom artifact show notes@1 printed %q, want %q", got, addedNotes)
			}
		})
	}
}
