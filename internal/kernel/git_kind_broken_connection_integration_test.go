//go:build integration

package kernel

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The integration tests of the storage kind git for a connection that breaks
// in the middle of an answer. The real git runs and ends with a line of its
// own. A stand-in for ssh, or a web server in the test process, sends a part
// of a real answer of git.

// resetByPeer is a reason of OpenSSH that Loom knows.
const resetByPeer = "Connection reset by 192.0.2.1 port 22"

// firstAnswer is what git sends first for the repository that toolRepo makes,
// in this version of its protocol, with the four zeros at its end. It is a
// list of names with their commits in version 0, and a list of what the server
// can do in version 2.
func firstAnswer(t *testing.T, protocol int) string {
	t.Helper()
	place := toolRepo(t)
	// Without this setting git prints a warning of its own about the filter.
	inRepo(t, place, "config", "uploadpack.allowFilter", "true")
	cmd := exec.Command("git", "upload-pack", "--advertise-refs", strings.TrimPrefix(place, "file://"))
	cmd.Env = append(os.Environ(), fmt.Sprintf("GIT_PROTOCOL=version=%d", protocol))
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(out), "0000") {
		t.Fatalf("the first answer of git is %q, want one that ends with 0000", out)
	}
	return string(out)
}

// lineBreak is a place at which a connection over ssh breaks, with the line
// that git then ends with, in a resolve and in a read.
type lineBreak struct {
	name string
	// protocol is the version of the protocol of git that the server speaks.
	protocol int
	// inFirst says that the end of the first answer is missing. Else the
	// connection breaks after the next question of git.
	inFirst           bool
	ofResolve, ofRead string
	// sent is what the server sends of its answer to a read before the
	// connection breaks, after the list of names.
	sent string
}

// packStarts is the answer of a server that speaks version 0 to a read of the
// commit of toolRepo, up to the pack: the end of the history, and that the
// server knows no commit of Loom.
const packStarts = "0034shallow " + toolCommitID + "0000" + "0008NAK\n"

const (
	hungUp  = "fatal: the remote end hung up unexpectedly"
	badPack = "fatal: protocol error: bad pack header"
)

var breaks = []lineBreak{
	{"protocol 0, in the list of names", 0, true,
		"fatal: the remote end hung up upon initial contact", "fatal: the remote end hung up upon initial contact", ""},
	{"protocol 0, after the list of names", 0, false, hungUp, hungUp, ""},
	// A resolve reads the commit too. git says a line of its own before the
	// last one here: "fetch-pack: unexpected disconnect while reading sideband
	// packet". It is no line of ssh.
	{"protocol 0, in the pack", 0, false, badPack, badPack, packStarts + "0009\x01PACK"},
	{"protocol 2, in the first answer", 2, true,
		"fatal: expected flush after capabilities", "fatal: expected flush after capabilities", ""},
	// A read asks for no list of names, so it breaks at the commit.
	{"protocol 2, after the first answer", 2, false, "fatal: expected flush after ref listing", hungUp, ""},
}

// sshBreaks makes a stand-in for ssh that sends the first answer of a real git,
// or a part of it, prints these lines as OpenSSH does, and ends with a failure.
// It returns the messages of a resolve and of a read, which both fail. A git
// that asks for nothing more after the first answer gets no failure.
func (at lineBreak) sshBreaks(t *testing.T, lines ...string) (resolve, read string) {
	t.Helper()
	answer := firstAnswer(t, at.protocol)
	wait := "if [ \"$(head -c 4)\" = 0000 ]; then exit 0; fi\n"
	if at.inFirst {
		answer, wait = strings.TrimSuffix(answer, "0000"), ""
	}
	gitSettings(t, "")
	folder := t.TempDir()
	sent, said, pack := filepath.Join(folder, "sent"), filepath.Join(folder, "said"), filepath.Join(folder, "pack")
	if at.sent != "" {
		// git has asked all when it says "done".
		wait += "cat '" + pack + "'\nsed -n '/done$/q'\n"
	}
	for path, text := range map[string]string{sent: answer, pack: at.sent, said: strings.Join(append(lines, ""), "\r\n")} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ssh, _ := script(t, "cat '"+sent+"'\n"+wait+"cat '"+said+"' >&2\nexit 255")
	t.Setenv("GIT_SSH_COMMAND", ssh)
	t.Setenv("GIT_SSH_VARIANT", "ssh")
	_, err := GitKind{}.Read(t.Context(), sshPlace, toolCommitID)
	if err == nil {
		t.Fatal("Read gives no error")
	}
	return mustNotResolve(t, sshPlace, "main"), err.Error()
}

// mustEndWith checks that a message names the place of ssh and then holds this
// line and nothing else.
func mustEndWith(t *testing.T, what, message, line string) {
	t.Helper()
	if !strings.HasSuffix(message, "cannot read "+sshPlace+": "+line) {
		t.Errorf("the message of %s is %q, want only the line %q after the place", what, message, line)
	}
}

func TestGitKindSaysTheReasonOfSSHWhenTheConnectionBreaks(t *testing.T) {
	// Scenario: A connection that breaks keeps the reason of ssh
	// Fails when: ssh gives a reason that Loom knows, git ends with a line about the end of the answer, and the message holds that line of git, or not the reason alone
	for _, at := range breaks {
		t.Run(at.name, func(t *testing.T) {
			resolve, read := at.sshBreaks(t, resetByPeer)
			mustEndWith(t, "Resolve", resolve, resetByPeer)
			mustEndWith(t, "Read", read, resetByPeer)
		})
	}
}

func TestGitKindSaysALastLineOfSSHWhenTheConnectionBreaks(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: ssh ends with a line that Loom does not know, git ends with a line about the end of the answer, and the message leaves out one of the two or puts the line of ssh first
	const unknown = "Quota used up, ask Ada"
	for _, at := range breaks {
		t.Run(at.name, func(t *testing.T) {
			resolve, read := at.sshBreaks(t, unknown)
			mustEndWithBothLines(t, "Resolve", resolve, at.ofResolve, unknown)
			mustEndWithBothLines(t, "Read", read, at.ofRead, unknown)
		})
	}
}

func TestGitKindShowsNoWarningOfSSHWhenTheConnectionBreaks(t *testing.T) {
	// Scenario: A warning of ssh with no cause after it is not shown
	// Fails when: ssh prints only a warning that Loom knows, git ends with a line about the end of the answer, and the message holds a line of the warning, or not that line of git
	for _, at := range breaks {
		t.Run(at.name, func(t *testing.T) {
			resolve, read := at.sshBreaks(t, keyExchangeWarning...)
			mustEndWith(t, "Resolve", resolve, at.ofResolve)
			mustEndWith(t, "Read", read, at.ofRead)
		})
	}
}

func TestGitKindSaysNoLineOfGitAsTheLastOfSSHWhenThePackBreaks(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: the connection breaks after the head of the pack, git ends with more than one line, and the message gives a line of git as the last line before it, or not the last one of ssh after a line of git that starts with "fatal:"
	const unknown = "Quota used up, ask Ada"
	at := lineBreak{sent: packStarts + "0011\x01PACK\x00\x00\x00\x02\x00\x00\x00\x01"}
	resolve, read := at.sshBreaks(t, unknown)
	for what, message := range map[string]string{"Resolve": resolve, "Read": read} {
		_, said, _ := strings.Cut(message, "cannot read "+sshPlace+": ")
		ofGit, last, _ := strings.Cut(said, "\n")
		if !strings.HasPrefix(ofGit, "fatal: ") || last != lastLine+unknown {
			t.Errorf("the message of %s is %q, want a line of git and after it the line %q", what, message, lastLine+unknown)
		}
	}
}

func TestGitKindShowsNoTextOfTheServerWhenThePackBreaks(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: the server sends a text of its own, which git prints on a line that starts with "remote:", the connection breaks in the pack, ssh says nothing, and the message gives that text as the last line of ssh
	text := "\x02Counting objects: 3, done.\n"
	at := lineBreak{sent: packStarts + fmt.Sprintf("%04x%s", len(text)+4, text) + "0009\x01PACK"}
	resolve, read := at.sshBreaks(t)
	mustEndWith(t, "Resolve", resolve, badPack)
	mustEndWith(t, "Read", read, badPack)
}

func TestGitKindSaysTheFirstLineOfGitWhenAWebServerBreaks(t *testing.T) {
	// Scenario: A warning of git does not hide the cause
	// Fails when: the answer of a web server breaks, git says why on a line that starts with "error:" and ends with a line that starts with "fatal:", and the message holds the last line, or not the first
	list := firstAnswer(t, 0)
	gitSettings(t, "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
			w.Write([]byte("001e# service=git-upload-pack\n0000" + list))
			return
		}
		// The server says that more comes, and then ends the connection.
		w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("0008"))
	}))
	defer server.Close()
	mustSayTheCause(t, server.URL+"/tool.git", "error: RPC failed", "fatal:")
}

func TestGitKindSaysTheCauseOfGitAfterAKnownReasonOfAWebServer(t *testing.T) {
	// Scenario: A warning of git does not hide the cause
	// Fails when: a web server refuses with a text that looks like a reason that Loom knows of ssh, which git prints on a line that starts with "remote:", and the message holds that text, or not the line that starts with "fatal:" in which git says why
	for _, tc := range []struct {
		name   string
		status int
		cause  string
	}{
		{"a login that is refused", http.StatusUnauthorized, "fatal: Authentication failed for '"},
		{"a repository that is not there", http.StatusNotFound, "fatal: repository '"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A stand-in for a credential helper gives git a login to send.
			helper, _ := script(t, "echo username=ada-login\necho password=ada-password")
			gitSettings(t, "[credential]\n\thelper = "+helper+"\n")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("WWW-Authenticate", `Basic realm="tools"`)
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(tc.status)
				fmt.Fprintln(w, "ERROR: Ask Ada for the tool.")
			}))
			defer server.Close()
			mustSayTheCause(t, server.URL+"/tool.git", tc.cause, "remote:", "Ask Ada")
		})
	}
}
