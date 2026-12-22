//go:build integration

package kernel

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The integration tests of the storage kind git for the line that says why a
// read failed. The real git runs, and a stand-in for ssh prints what OpenSSH
// prints. git then adds its own end: that it could not read, and two lines of
// advice.

// The warnings of OpenSSH, line by line.
var (
	// keyExchangeWarning is about a server with an old key exchange.
	keyExchangeWarning = []string{
		"** WARNING: connection is not using a post-quantum key exchange algorithm.",
		"** This session may be vulnerable to \"store now, decrypt later\" attacks.",
		"** The server may need to be upgraded. See https://openssh.com/pq.html",
	}
	// hostKeyWarning is about a server whose key is another one than before.
	hostKeyWarning = []string{
		strings.Repeat("@", 59),
		"@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @",
		strings.Repeat("@", 59),
		"IT IS POSSIBLE THAT SOMEONE IS DOING SOMETHING NASTY!",
		"Someone could be eavesdropping on you right now (man-in-the-middle attack)!",
		"It is also possible that a host key has just been changed.",
		"The fingerprint for the ED25519 key sent by the remote host is",
		"SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA.",
		"Please contact your system administrator.",
		"Add correct host key in /srv/ssh/known_hosts to get rid of this message.",
		"Offending ED25519 key in /srv/ssh/known_hosts:1",
	}
	// openKeyWarning is about a private key that others can read.
	openKeyWarning = []string{
		strings.Repeat("@", 59),
		"@         WARNING: UNPROTECTED PRIVATE KEY FILE!          @",
		strings.Repeat("@", 59),
		"Permissions 0644 for '/srv/ssh/id_ed25519' are too open.",
		"It is required that your private key files are NOT accessible by others.",
		"This private key will be ignored.",
	}
	// newHostWarning is about a server that ssh did not know before.
	newHostWarning = []string{
		"Warning: Permanently added 'git.example' (ED25519) to the list of known hosts.",
	}
	// addressKeyWarning is about a server whose name and whose IP address have
	// different keys in the file of known hosts.
	addressKeyWarning = []string{
		"Warning: the ED25519 host key for 'git.example' differs from the key for the IP address '192.0.2.1'",
		"Offending key for IP in /srv/ssh/known_hosts:2",
		"Matching host key in /srv/ssh/known_hosts:1",
	}
)

// sshPrints makes a stand-in for ssh that prints these lines as OpenSSH does,
// each with a carriage return at its end, and then fails as OpenSSH does.
func sshPrints(t *testing.T, lines ...string) {
	t.Helper()
	gitSettings(t, "")
	said := filepath.Join(t.TempDir(), "said.txt")
	if err := os.WriteFile(said, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ssh, _ := script(t, "cat '"+said+"' >&2\nexit 255")
	t.Setenv("GIT_SSH_COMMAND", ssh)
	t.Setenv("GIT_SSH_VARIANT", "ssh")
}

// mustSayTheCause checks that a resolve and a read at the place both fail,
// with a message that names the place, holds the cause, and holds none of the
// other lines and not the advice of git.
func mustSayTheCause(t *testing.T, place, cause string, others ...string) {
	t.Helper()
	_, readErr := GitKind{}.Read(t.Context(), place, toolCommitID)
	if readErr == nil {
		t.Fatal("Read gives no error")
	}
	for what, message := range map[string]string{"Resolve": mustNotResolve(t, place, "main"), "Read": readErr.Error()} {
		if !strings.Contains(message, place) || !strings.Contains(message, cause) {
			t.Errorf("the message of %s is %q, want the place %s and the cause %q", what, message, place, cause)
		}
		for _, other := range append(others, "Please make sure", "and the repository exists") {
			if strings.Contains(message, other) {
				t.Errorf("the message of %s holds %q, which is not the cause: %q", what, other, message)
			}
		}
	}
}

// sshPlace is a place that git reads with ssh.
const sshPlace = "ssh://git.example/tool.git"

// refusedKey is what ssh prints when the server takes no key. The user name
// before the cause may stay in a message or not.
const (
	refusedKey = userAtHost + "Permission denied (publickey)."
	userAtHost = "git@git.example: "
)

func TestGitKindSaysTheCauseAfterAWarningOfSSH(t *testing.T) {
	// Scenario: A warning of ssh does not hide the cause
	// Fails when: a warning of ssh that does not start with "warning:", such as one that starts with stars or stands in a frame of at signs, or a line that explains it, is taken for the cause, or the message does not hold the line with the cause
	for _, tc := range []struct {
		name     string
		warnings []string
		cause    string
	}{
		{"an old key exchange and a refused key", keyExchangeWarning, refusedKey},
		{"a changed host key", hostKeyWarning, "Host key verification failed."},
		{"a private key that others can read", openKeyWarning, refusedKey},
		{"two warnings", slices.Concat(newHostWarning, keyExchangeWarning), refusedKey},
		{"another key for the IP address", addressKeyWarning, refusedKey},
		// The git of the other computer says this one, through ssh.
		{"a repository that is not there", keyExchangeWarning, "fatal: '/tool.git' does not appear to be a git repository"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, slices.Concat(tc.warnings, []string{tc.cause})...)
			mustSayTheCause(t, sshPlace, strings.TrimPrefix(tc.cause, userAtHost), tc.warnings...)
		})
	}
}

func TestGitKindSaysTheCauseOfSSH(t *testing.T) {
	// Scenario: A warning of ssh does not hide the cause
	// Fails when: the line of ssh with the cause is lost where no warning stands before it, or only one that starts with "Warning:", such as when the message holds the last line of git, that it could not read, in its place
	for _, tc := range []struct {
		name     string
		warnings []string
		cause    string
	}{
		{"a server that cannot be reached", nil, "ssh: connect to host git.example port 22: Connection refused"},
		{"a refused key", nil, refusedKey},
		{"a refused key at a new host", newHostWarning, refusedKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, slices.Concat(tc.warnings, []string{tc.cause})...)
			mustSayTheCause(t, sshPlace, strings.TrimPrefix(tc.cause, userAtHost), tc.warnings...)
		})
	}
}

// lostServer is what git says after ssh ended with a failure.
const lostServer = "fatal: Could not read from remote repository."

func TestGitKindShowsNoWarningOfSSHWithoutACause(t *testing.T) {
	// Scenario: A warning of ssh with no cause after it is not shown
	// Fails when: ssh prints one of its warnings of several lines, or two warnings, and ends without a line that says why, and the message holds a line of a warning, such as its last one, in place of the line of git that it could not read
	for _, tc := range []struct {
		name     string
		warnings []string
	}{
		{"an old key exchange", keyExchangeWarning},
		{"a private key that others can read", openKeyWarning},
		// ssh goes on after this one when the person turned the strict check off.
		{"a changed host key", hostKeyWarning},
		{"another key for the IP address", addressKeyWarning},
		{"a new host and an old key exchange", slices.Concat(newHostWarning, keyExchangeWarning)},
		{"an old key exchange and an open private key", slices.Concat(keyExchangeWarning, openKeyWarning)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, tc.warnings...)
			mustSayTheCause(t, sshPlace, lostServer, tc.warnings...)
		})
	}
}

func TestGitKindShowsNoWarningOfANewHostWithoutACause(t *testing.T) {
	// Scenario: A warning of ssh with no cause after it is not shown
	// Fails when: ssh prints only its one line about a new host, which starts with "Warning:", and the message holds that line in place of the line of git that it could not read
	sshPrints(t, newHostWarning...)
	mustSayTheCause(t, sshPlace, lostServer, newHostWarning...)
}

func TestGitKindSaysTheCauseOfGitWithoutSSH(t *testing.T) {
	// Scenario: A warning of git does not hide the cause
	// Fails when: a read over http or from a folder, where the first line of git that starts with "fatal:" is the cause, gives another line, such as the one after it or none
	t.Run("a web server without the repository", func(t *testing.T) {
		gitSettings(t, "")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()
		place := server.URL + "/tool.git"
		mustSayTheCause(t, place, "fatal: repository '"+place+"/' not found")
	})
	t.Run("a web server that cannot be reached", func(t *testing.T) {
		gitSettings(t, "")
		server := httptest.NewServer(http.NotFoundHandler())
		place := server.URL + "/tool.git"
		server.Close()
		mustSayTheCause(t, place, "fatal: unable to access '"+place+"/'")
	})
	t.Run("a folder that does not exist", func(t *testing.T) {
		gitSettings(t, "")
		folder := filepath.Join(t.TempDir(), "gone.git")
		mustSayTheCause(t, "file://"+folder, "fatal: '"+folder+"' does not appear to be a git repository")
	})
}

// gitIs puts a stand-in for git first on the PATH. It makes a repository
// without a word, and runs the body for everything else.
func gitIs(t *testing.T, body string) {
	t.Helper()
	gitSettings(t, "")
	program, _ := script(t, "case \"$*\" in *\" init \"*) exit 0 ;; esac\n"+body)
	folder := filepath.Dir(program)
	if err := os.Rename(program, filepath.Join(folder, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestGitKindSaysTheExitStatusOfAGitThatOnlyWarns(t *testing.T) {
	// Scenario: A git that only warns gives its exit status
	// Fails when: git prints nothing but warnings and ends with the exit status 128, and the message gives a warning as the cause or leaves out the exit status
	const redirect = "warning: redirecting to https://git.example/tool.git/"
	const filter = "warning: filtering not recognized by server, ignoring"
	for _, tc := range []struct {
		name     string
		warnings []string
	}{
		{"one warning", []string{redirect}},
		{"two warnings", []string{redirect, filter}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gitIs(t, "echo '"+strings.Join(tc.warnings, "\n")+"' >&2\nexit 128")
			mustSayTheCause(t, "https://git.example/tool.git", "exit status 128", append(tc.warnings, "warning:")...)
		})
	}
}

func TestGitKindSaysTheCauseAfterATextOfAWebServer(t *testing.T) {
	// Scenario: A warning of git does not hide the cause
	// Fails when: a web server without the repository sends a text with its refusal, which git prints on lines that start with "remote:", and the message holds that text in place of the line in which git says why
	gitSettings(t, "")
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	place := server.URL + "/tool.git"
	mustSayTheCause(t, place, "fatal: repository '"+place+"/' not found")
}
