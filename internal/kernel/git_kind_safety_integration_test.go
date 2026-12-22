//go:build integration

package kernel

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The integration tests of the storage kind git, slice S3 of the change
// outside-kinds: what the settings of a person and a server cannot make git
// do. Every server listens on this computer, in the test process.

// gitSettings gives git these settings and no other: no settings of the
// person or of the computer, and an empty home folder, which holds no login.
func gitSettings(t *testing.T, text string) {
	t.Helper()
	for _, name := range []string{
		"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS",
		"GIT_ALLOW_PROTOCOL", "http_proxy", "https_proxy", "all_proxy", "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY",
	} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	home := t.TempDir()
	path := filepath.Join(home, "settings")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", path)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("LC_ALL", "C")
}

// script writes a shell script that adds a line to a log each time it is
// started and then runs the body. It returns the paths of both.
func script(t *testing.T, body string) (path, log string) {
	t.Helper()
	dir := t.TempDir()
	path, log = filepath.Join(dir, "run.sh"), filepath.Join(dir, "started.log")
	text := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n" + body + "\n"
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return path, log
}

// started returns the log of a script, or an empty text when the script was
// never started.
func started(t *testing.T, log string) string {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

// resolveSoon resolves the name main at the place with a limit of 20
// seconds, far under the limit of Loom, and fails when the limit is reached.
func resolveSoon(t *testing.T, place string) (Pointer, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	got, err := GitKind{}.Resolve(ctx, gitSource(place, "main"))
	if ctx.Err() != nil {
		t.Fatalf("Resolve did not end in 20 seconds, so git waited: %v", err)
	}
	return got, err
}

func TestGitKindAsksNoQuestionForALogin(t *testing.T) {
	// Scenario: Git asks no question
	// Fails when: a server that needs a login makes git wait for an input or start a program of the person that asks for one, or the message does not name the server
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("WWW-Authenticate", `Basic realm="tools"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	ask, log := script(t, "sleep 30")
	gitSettings(t, "[core]\n\taskPass = "+ask+"\n")
	t.Setenv("GIT_ASKPASS", ask)
	t.Setenv("SSH_ASKPASS", ask)

	got, err := resolveSoon(t, server.URL+"/tool.git")

	if err == nil {
		t.Fatalf("Resolve is %+v, want an error", got)
	}
	mustSay(t, err.Error(), server.URL+"/tool.git")
	if calls.Load() == 0 {
		t.Error("git did not call the server, so nothing asked for a login")
	}
	if asked := started(t, log); asked != "" {
		t.Errorf("git started a program that asks for a login: %q", asked)
	}
}

func TestGitKindStartsNoProgramOfTheTransportExt(t *testing.T) {
	// Scenario: Another transport of git is refused
	// Fails when: the settings of the person turn the address into one with the transport ext, and git starts the program that it names
	program, log := script(t, "")
	gitSettings(t, "[protocol \"ext\"]\n\tallow = always\n"+
		"[url \"ext::"+program+" \"]\n\tinsteadOf = http://127.0.0.1:1/\n")

	got, err := resolveSoon(t, "http://127.0.0.1:1/tool.git")

	if err == nil {
		t.Errorf("Resolve is %+v, want an error", got)
	} else {
		mustSay(t, err.Error(), "'ext'")
	}
	if ran := started(t, log); ran != "" {
		t.Errorf("git started the program of the address with %q", ran)
	}
}

func TestGitKindMakesNoCallWithTheTransportGit(t *testing.T) {
	// Scenario: Another transport of git is refused
	// Fails when: the settings of the person turn the address into one with the transport git, which is not among https, http, ssh and file, and git calls it
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	var calls atomic.Int32
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			calls.Add(1)
			conn.Close()
		}
	}()
	gitSettings(t, "[protocol]\n\tallow = always\n"+
		"[url \"git://"+listener.Addr().String()+"/\"]\n\tinsteadOf = http://127.0.0.1:1/\n")

	got, err := resolveSoon(t, "http://127.0.0.1:1/tool.git")

	if err == nil {
		t.Errorf("Resolve is %+v, want an error", got)
	} else {
		mustSay(t, err.Error(), "'git'")
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("git made %d calls with the transport git, want none", n)
	}
}

func TestGitKindReadsAnSSHAddressWithItsUserName(t *testing.T) {
	// Scenario: The user name of an ssh address is taken
	// Fails when: the transport ssh is refused, or ssh is started without the user name git of the address
	repo := toolRepo(t)
	// The stand-in for ssh answers with the repository in the folder.
	ssh, log := script(t, "exec git upload-pack '"+strings.TrimPrefix(repo, "file://")+"'")
	gitSettings(t, "")
	t.Setenv("GIT_SSH_COMMAND", ssh)
	t.Setenv("GIT_SSH_VARIANT", "ssh")

	const place = "ssh://git@git.example/tool.git"
	got, err := resolveSoon(t, place)

	if err != nil {
		t.Fatalf("Resolve(%q): %v", place, err)
	}
	if want := (Pointer{Place: place, ContentID: toolCommitID, MediaType: "text/x-git-commit"}); got != want {
		t.Errorf("Resolve(%q) is %+v, want %+v", place, got, want)
	}
	if ran := started(t, log); !strings.Contains(ran, "git@git.example") {
		t.Errorf("ssh was started with %q, want the user name and the host git@git.example", ran)
	}
}

func TestGitKindPrintsNoLoginOfAPlace(t *testing.T) {
	// Scenario: A password in a source is refused
	// Fails when: a place with a password in it reaches the storage kind, and the message of a failed resolve or read prints the password
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	host := strings.TrimPrefix(server.URL, "http://")
	gitSettings(t, "")
	place := "http://me:secret@" + host + "/tool.git"

	_, resolveErr := resolveSoon(t, place)
	_, readErr := GitKind{}.Read(t.Context(), place, toolCommitID)

	for what, err := range map[string]error{"Resolve": resolveErr, "Read": readErr} {
		if err == nil {
			t.Errorf("%s of a repository that does not exist gives no error", what)
			continue
		}
		mustSay(t, err.Error(), host+"/tool.git")
		if strings.Contains(err.Error(), "secret") {
			t.Errorf("the message of %s prints the password: %q", what, err)
		}
	}
}

func TestGitKindSaysThatGitIsMissing(t *testing.T) {
	// Scenario: A commit without git is refused
	// Fails when: a resolve or a read with no git program on the path gives a commit, or a message that does not say that git is missing
	place := toolRepo(t)
	t.Setenv("PATH", t.TempDir())
	mustSay(t, mustNotResolve(t, place, "main"), "git is missing")
	if got, err := (GitKind{}).Read(t.Context(), place, toolCommitID); err == nil {
		t.Errorf("Read without git gives %q, want an error", got)
	} else {
		mustSay(t, err.Error(), "git is missing")
	}
}

func TestGitKindRepeatsTheCauseOfGitInEnglish(t *testing.T) {
	// Scenario: A warning of git does not hide the cause
	// Fails when: git gets the language of the person, so that its message is not in English and its warning is not known as one, or the message holds the warning, a line after the cause or a login that git prints
	//
	// The stand-in for git picks its language as git does: LC_ALL comes
	// before LC_MESSAGES, which comes before LANG, and LANGUAGE counts when
	// that language is not C.
	const body = `case "$*" in *" init "*) exit 0 ;; esac
language="${LC_ALL:-${LC_MESSAGES:-${LANG:-C}}}"
case "$language" in C | POSIX) ;; *) language="${LANGUAGE:-$language}" ;; esac
case "$language" in
C | C.* | POSIX | en*)
	echo "warning: the server knows no filter" >&2
	echo "fatal: the disk of http://me:secret@git.example/tool.git is broken" >&2
	echo "fatal: the second line" >&2 ;;
*)
	echo "Warnung: Der Server kennt keinen Filter" >&2
	echo "Schwerwiegend: Die Platte ist kaputt" >&2 ;;
esac
exit 128`
	for _, tc := range []struct{ name, all, messages, lang, language string }{
		{"LC_ALL", "de_DE.UTF-8", "", "", ""},
		{"LC_MESSAGES", "", "de_DE.UTF-8", "C", ""},
		{"LANG", "", "", "de_DE.UTF-8", ""},
		{"LANGUAGE", "", "", "en_US.UTF-8", "de"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gitSettings(t, "")
			for name, value := range map[string]string{
				"LC_ALL": tc.all, "LC_MESSAGES": tc.messages, "LANG": tc.lang, "LANGUAGE": tc.language,
			} {
				t.Setenv(name, value)
			}
			program, _ := script(t, body)
			if err := os.Rename(program, filepath.Join(filepath.Dir(program), "git")); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", filepath.Dir(program)+string(os.PathListSeparator)+os.Getenv("PATH"))

			message := mustNotResolve(t, "http://git.example/tool.git", "main")

			mustSay(t, message, "fatal: the disk of http://git.example/tool.git is broken")
			for _, part := range []string{"filter", "second line", "secret"} {
				if strings.Contains(message, part) {
					t.Errorf("the message %q holds %q", message, part)
				}
			}
		})
	}
}
