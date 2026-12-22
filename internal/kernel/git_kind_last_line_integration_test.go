//go:build integration

package kernel

import (
	"slices"
	"strings"
	"testing"
)

// The integration tests of the storage kind git for a last line of ssh that is
// no reason and no warning that Loom knows. The real git runs, and a stand-in
// for ssh prints the lines of OpenSSH or of a git server.

// lastLine starts the line of a message that holds the last line of ssh.
const lastLine = "The last line before it: "

// unknownLines are lines of ssh, or of a git server through it, that Loom
// knows neither as a reason nor as a warning.
var unknownLines = []struct{ name, line string }{
	{"a host that cannot be noted", "Failed to add the host to the list of known hosts (/srv/ssh/known_hosts)."},
	{"an option that ssh does not know", `/srv/ssh/config line 2: Unsupported option "rsaauthentication"`},
	{"a folder that cannot be made", "Could not create directory '/srv/ssh' (Permission denied)."},
	{"a server in its own words", "Gitea: Unauthorized"},
}

// mustSayBothLines checks that a resolve and a read at the place of ssh both
// fail with the line of git and, after it, on a line of its own, the last line
// of ssh, and with none of the other lines.
func mustSayBothLines(t *testing.T, last string, others ...string) {
	t.Helper()
	mustSayTheCause(t, sshPlace, lostServer, others...)
	_, err := GitKind{}.Read(t.Context(), sshPlace, toolCommitID)
	if err == nil {
		t.Fatal("Read gives no error")
	}
	for what, message := range map[string]string{"Resolve": mustNotResolve(t, sshPlace, "main"), "Read": err.Error()} {
		mustEndWithBothLines(t, what, message, lostServer, last)
	}
}

// mustEndWithBothLines checks that a message ends with this line of git and,
// after it, on a line of its own, this last line of ssh.
func mustEndWithBothLines(t *testing.T, what, message, ofGit, last string) {
	t.Helper()
	if !strings.HasSuffix(message, ": "+ofGit+"\n"+lastLine+last) {
		t.Errorf("the message of %s is %q, want the line %q and after it the line %q", what, message, ofGit, lastLine+last)
	}
}

// mustSayOnly checks that a resolve and a read at the place of ssh both fail
// with this cause, with no other line of git or ssh.
func mustSayOnly(t *testing.T, cause string, others ...string) {
	t.Helper()
	mustSayTheCause(t, sshPlace, cause, append(others, strings.TrimSpace(lastLine))...)
}

func TestGitKindSaysALastLineOfSSHAfterTheLineOfGit(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: ssh ends after a line that Loom does not know, and the message gives that line as the cause, leaves it out, or puts it before the line of git
	for _, tc := range unknownLines {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, tc.line)
			mustSayBothLines(t, tc.line)
		})
	}
}

func TestGitKindSaysALastLineOfSSHAfterAWarning(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: ssh prints a warning that Loom knows and then a line that it does not know, and the message holds a line of the warning, or not the line of git and after it the last line of ssh
	for _, warning := range []struct {
		name  string
		lines []string
	}{
		{"an old key exchange", keyExchangeWarning},
		{"a new host", newHostWarning},
		{"another key for the IP address", addressKeyWarning},
	} {
		for _, tc := range unknownLines {
			t.Run(warning.name+"/"+tc.name, func(t *testing.T) {
				sshPrints(t, slices.Concat(warning.lines, []string{tc.line})...)
				mustSayBothLines(t, tc.line, warning.lines...)
			})
		}
	}
}

func TestGitKindSaysOnlyTheLastOfTheUnknownLines(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: ssh prints two lines that Loom does not know, and the message holds the first one, or not the last one after the line of git
	folder, host := unknownLines[2].line, unknownLines[0].line
	sshPrints(t, folder, host)
	mustSayBothLines(t, host, folder)
}

func TestGitKindSaysALastLineOfSSHWithADigitAndNoLetter(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: the last line of ssh holds a digit and no letter, and the message leaves it out or gives the line before it
	const welcome = "Welcome to git.example"
	for _, tc := range []struct{ name, last string }{
		{"a number", "#403 (12-7)"},
		{"a number in a frame", "=== 403 ==="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, welcome, tc.last)
			mustSayBothLines(t, tc.last, welcome)
		})
	}
}

func TestGitKindPassesOverALineOfSSHWithNoLetterAndNoDigit(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: the last line of ssh holds signs only, and the message gives it as the last line, or leaves out the line with words before it
	const words, signs = "Quota used up, ask Ada", "========"
	t.Run("after a line with words", func(t *testing.T) {
		sshPrints(t, signs, words, signs)
		mustSayBothLines(t, words, signs)
	})
	t.Run("alone", func(t *testing.T) {
		sshPrints(t, signs)
		mustSayOnly(t, lostServer, signs)
	})
}

func TestGitKindSaysTheLineOfGitWhenAWarningIsLast(t *testing.T) {
	// Scenario: A warning of ssh with no cause after it is not shown
	// Fails when: ssh prints a line that Loom does not know and then a warning that it knows, and the message holds a line of the warning or does not hold the line of git
	sshPrints(t, slices.Concat([]string{unknownLines[0].line}, keyExchangeWarning)...)
	mustSayTheCause(t, sshPlace, lostServer, keyExchangeWarning...)
}

func TestGitKindShowsNoLoginInTheLastLineOfSSH(t *testing.T) {
	// Scenario: A last line of ssh that Loom does not know follows the line of git
	// Fails when: the last line of ssh, which Loom does not know, holds an address with a login, and the message repeats the user name or the password
	sshPrints(t, "Gitea: use https://ada-login:ada-password@git.example/tool.git and not ssh")
	mustSayBothLines(t, "Gitea: use https://git.example/tool.git and not ssh", "ada-login", "ada-password")
}

func TestGitKindSaysAKnownReasonAlone(t *testing.T) {
	// Scenario: A warning of ssh does not hide the cause
	// Fails when: ssh, or a server through it, gives a reason that Loom knows, and the message also holds the line of git that it could not read, or gives the reason as the last line before it
	for _, tc := range []struct{ name, reason string }{
		{"a refused key", "Permission denied (publickey)."},
		{"a refused connection", "ssh: connect to host git.example port 22: Connection refused"},
		{"a host key", "Host key verification failed."},
		{"a closed connection", "Connection closed by 192.0.2.1 port 22"},
		{"a reset connection", "Connection reset by 192.0.2.1 port 22"},
		{"a slow connection", "Connection timed out during banner exchange"},
		{"a closed key exchange", "kex_exchange_identification: Connection closed by remote host"},
		{"a disconnect of the server", "Received disconnect from 192.0.2.1 port 22:2: Too many authentication failures"},
		{"a disconnect", "Disconnected from 192.0.2.1 port 22"},
		{"no common key", "Unable to negotiate with 192.0.2.1 port 22: no matching host key type found. Their offer: ssh-rsa"},
		{"a server that says ERROR", "ERROR: Repository not found."},
		{"a server that says remote and ERROR", "remote: ERROR: The project you were looking for could not be found."},
		{"a git server", "fatal: '/tool.git' does not appear to be a git repository"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, tc.reason)
			mustSayOnly(t, tc.reason, lostServer)
		})
	}
}

func TestGitKindSaysAKnownReasonAfterAnUnknownLine(t *testing.T) {
	// Scenario: A warning of ssh does not hide the cause
	// Fails when: ssh prints a line that Loom does not know and then a reason that it knows, and the message holds the line of git or the unknown line
	unknown := unknownLines[0].line
	sshPrints(t, unknown, refusedKey)
	mustSayOnly(t, strings.TrimPrefix(refusedKey, userAtHost), lostServer, unknown)
}

func TestGitKindSaysAKnownReasonBeforeAnUnknownLine(t *testing.T) {
	// Scenario: A warning of ssh does not hide the cause
	// Fails when: a server gives a reason that Loom knows and explains it on a line after it, and the message gives that line, or the line of git, in place of the reason
	const reason = "ERROR: The 'example' organization has enabled or enforced SAML SSO."
	const more = "Visit https://docs.example/saml for more information."
	sshPrints(t, reason, more)
	mustSayOnly(t, reason, lostServer, more)
}

func TestGitKindSaysNoLastLineOfSSHWhenThereIsNone(t *testing.T) {
	// Scenario: A warning of ssh with no cause after it is not shown
	// Fails when: ssh ends without a word, or with only a warning that Loom knows, and the message says something of a last line before the line of git
	for _, tc := range []struct {
		name  string
		lines []string
	}{
		{"no word", nil},
		{"an old key exchange", keyExchangeWarning},
		{"a private key that others can read", openKeyWarning},
		{"a new host", newHostWarning},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sshPrints(t, tc.lines...)
			mustSayOnly(t, lostServer, tc.lines...)
		})
	}
}
