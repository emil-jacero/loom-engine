//go:build integration

package kernel

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode"
)

// The integration tests of the storage kind git for a control character in a
// line of a server. In a terminal, such a character can clear the screen or
// change what stands on it.

// controls are control characters and terminal codes as a server can send
// them. All of a code must go, and not only its first character.
var controls = []struct{ name, text string }{
	{"a code that clears the screen", "\x1b[2J"},
	{"a code for a colour", "\x1b[31m"},
	{"a code with two numbers", "\x1b[1;31m"},
	{"a code that starts with a C1 control", "\u009b2J"},
	{"a C1 control", "\u0085"},
	{"a bell", "\a"},
	{"a DEL", "\x7f"},
	{"a carriage return", "\r"},
	{"a tab", "\t"},
}

// mustHoldNoControl checks that a resolve and a read at the place both fail,
// and that each message holds no control character but the newline before the
// last line of ssh. It returns the messages, each with one space for every
// space or spaces in it, because a space may stand for a control character.
func mustHoldNoControl(t *testing.T, place string) (messages map[string]string) {
	t.Helper()
	_, err := GitKind{}.Read(t.Context(), place, toolCommitID)
	if err == nil {
		t.Fatal("Read gives no error")
	}
	messages = map[string]string{"Resolve": mustNotResolve(t, place, "main"), "Read": err.Error()}
	for what, message := range messages {
		if strings.ContainsFunc(strings.Replace(message, "\n"+lastLine, "", 1), unicode.IsControl) {
			t.Errorf("the message of %s holds a control character: %q", what, message)
		}
		messages[what] = strings.Join(strings.Fields(message), " ")
	}
	return messages
}

// mustHoldOnly is mustHoldNoControl, and checks that after the place each
// message holds these words and nothing else, so no rest of a terminal code.
func mustHoldOnly(t *testing.T, place, words string) {
	t.Helper()
	for what, message := range mustHoldNoControl(t, place) {
		if !strings.HasSuffix(message, "cannot read "+place+": "+words) {
			t.Errorf("the message of %s is %q, want only %q after the place", what, message, words)
		}
	}
}

func TestGitKindRepeatsNoControlCharacterOfSSH(t *testing.T) {
	// Scenario: A control character of a server is not repeated
	// Fails when: a line of ssh with a control character or a terminal code stands in the message, and the message holds the character, a rest of the code such as "[31m", or not all words, or a reason after a code is no longer known as one
	for _, line := range []struct{ name, form, words string }{
		{"in a known reason", "Connection closed by %s192.0.2.1 port 22", "Connection closed by 192.0.2.1 port 22"},
		{"before a known reason", "%sERROR: Repository not found.", "ERROR: Repository not found."},
		{"in an unknown last line", "Quota used up, %sask Ada", lostServer + " " + lastLine + "Quota used up, ask Ada"},
	} {
		for _, control := range controls {
			t.Run(line.name+"/"+control.name, func(t *testing.T) {
				sshPrints(t, fmt.Sprintf(line.form, control.text))
				mustHoldOnly(t, sshPlace, line.words)
			})
		}
	}
}

func TestGitKindPassesOverALineOfSSHWithOnlyATerminalCode(t *testing.T) {
	// Scenario: A control character of a server is not repeated
	// Fails when: ssh ends with a line that holds only a terminal code, and the letter or the digit in the code counts, so that the message gives that line as the last one or loses the line with words before it
	const code, words = "\x1b[0m", "Quota used up, ask Ada"
	t.Run("after a line with words", func(t *testing.T) {
		sshPrints(t, words, code)
		mustSayBothLines(t, words)
	})
	t.Run("alone", func(t *testing.T) {
		sshPrints(t, code)
		mustSayOnly(t, lostServer)
	})
}

func TestGitKindRepeatsNoControlCharacterOfAWebServer(t *testing.T) {
	// Scenario: A control character of a server is not repeated
	// Fails when: git repeats a text of a web server on a line that starts with "fatal:" or "remote:", with a control character or a terminal code in it, and the message holds the character, a rest of the code after "remote:", or not the words of the line
	for _, control := range controls {
		text := "Quota used up, " + control.text + "ask Ada"
		t.Run("fatal/"+control.name, func(t *testing.T) {
			gitSettings(t, "")
			// A server of git refuses with a line that starts with ERR.
			refusal := "ERR " + text
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
				fmt.Fprintf(w, "001e# service=git-upload-pack\n0000%04x%s", len(refusal)+4, refusal)
			}))
			defer server.Close()
			// git puts a question mark in place of some control characters of
			// this line, so the rest of a code can stay here.
			for _, message := range mustHoldNoControl(t, server.URL+"/tool.git") {
				mustSay(t, message, "fatal: remote error: Quota used up,", "ask Ada")
			}
		})
		t.Run("remote/"+control.name, func(t *testing.T) {
			// The real git prints a line that starts with "fatal:" after this one,
			// so a stand-in for git ends without it.
			gitIs(t, "printf '%s\n' 'remote: "+text+"' >&2\nexit 128")
			mustHoldOnly(t, "https://git.example/tool.git", "remote: Quota used up, ask Ada")
		})
	}
}
