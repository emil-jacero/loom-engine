package kernel

import (
	"strings"
	"testing"
)

// The unit tests of the source text, slice S3 of the change outside-kinds:
// the sources that Loom refuses before any call, and the ones next to them
// that it takes.

// refusedSource reads a source that must be refused and returns the error
// text.
func refusedSource(t *testing.T, text string) string {
	t.Helper()
	got, err := ParseSource(text)
	if err == nil {
		t.Fatalf("ParseSource(%q) is %+v, want an error", text, got)
	}
	return err.Error()
}

// mustSay fails for each part that the message does not hold, in letters of
// any case.
func mustSay(t *testing.T, message string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(strings.ToLower(message), strings.ToLower(part)) {
			t.Errorf("the message %q does not say %q", message, part)
		}
	}
}

func TestParseSourceRefusesAGitSourceWithNoName(t *testing.T) {
	// Scenario: A git source with no name is refused
	// Fails when: a git source with no text after the last at sign of its path is taken, such as with the user name of an ssh address read as the start of the name, or the message does not say that a branch, a tag or a commit id is missing
	for _, tc := range []struct{ name, text string }{
		{"https", "git+https://git.example/tool.git"},
		{"http", "git+http://git.example/tool.git"},
		{"file", "git+file:///srv/tool.git"},
		{"ssh with a user name", "git+ssh://git@git.example/tool.git"},
		{"an at sign with nothing after it", "git+https://git.example/tool.git@"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSay(t, refusedSource(t, tc.text), "branch", "tag", "commit id", "missing")
		})
	}
}

func TestParseSourceRefusesANameThatStartsWithAHyphen(t *testing.T) {
	// Scenario: A name that reads as an option is refused
	// Fails when: a git source whose name starts with a hyphen is taken, or the message does not name the hyphen
	for _, tc := range []struct{ name, text string }{
		{"a short option", "git+https://git.example/tool.git@-x"},
		{"a long option", "git+file:///srv/tool.git@--upload-pack=run"},
		{"a hyphen alone", "git+ssh://git@git.example/tool.git@-"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSay(t, refusedSource(t, tc.text), "hyphen")
		})
	}
}

func TestParseSourceTakesANameWithAHyphenInside(t *testing.T) {
	// Scenario: A name that reads as an option is refused
	// Fails when: a name that holds a hyphen after its first character is refused too, or is cut at the hyphen
	const text = "git+file:///srv/tool.git@fix-the-tool"
	got, err := ParseSource(text)
	if err != nil {
		t.Fatalf("ParseSource(%q): %v", text, err)
	}
	if want := (Source{Type: SourceGit, Text: text, Place: "file:///srv/tool.git", Ref: "fix-the-tool"}); got != want {
		t.Errorf("ParseSource(%q) is %+v, want %+v", text, got, want)
	}
}

// filled returns start, then as many letters as the text needs to have
// length characters, then end.
func filled(start, letter, end string, length int) string {
	n := length - len([]rune(start)) - len([]rune(end))
	return start + strings.Repeat(letter, n) + end
}

func TestParseSourceRefusesASourceOf1001Characters(t *testing.T) {
	// Scenario: A source that is too long is refused
	// Fails when: a source outside Loom of 1001 characters is taken, or the message does not name the limit of 1000
	for _, tc := range []struct{ name, text string }{
		{"a web address", filled("https://git.example/", "a", "", 1001)},
		{"a git source", filled("git+https://git.example/", "a", ".git@main", 1001)},
		{"a git source with letters of two bytes", filled("git+https://git.example/", "é", ".git@main", 1001)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSay(t, refusedSource(t, tc.text), "1000")
		})
	}
}

func TestParseSourceTakesASourceOf1000Characters(t *testing.T) {
	// Scenario: A source that is too long is refused
	// Fails when: a source of exactly 1000 characters is refused, or the limit counts bytes in place of characters
	for _, tc := range []struct{ name, letter string }{
		{"letters of one byte", "a"},
		{"letters of two bytes", "é"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := filled("git+https://git.example/", tc.letter, ".git@main", 1000)
			got, err := ParseSource(text)
			if err != nil {
				t.Fatalf("ParseSource of a source of 1000 characters: %v", err)
			}
			if got.Type != SourceGit || got.Ref != "main" || got.Text != text {
				t.Errorf("ParseSource of a source of 1000 characters is %+v, want the git source with the name main", got)
			}
		})
	}
}

func TestParseSourceRefusesAPassword(t *testing.T) {
	// Scenario: A password in a source is refused
	// Fails when: a source with a password in its address is taken in any form that can hold one, the message does not say that a source holds no login, or the message prints the password or a part of it
	for _, tc := range []struct{ name, text string }{
		{"git+https", "git+https://me:secret@git.example/tool.git@main"},
		{"git+http", "git+http://me:secret@git.example/tool.git@main"},
		{"git+ssh", "git+ssh://git:secret@git.example/tool.git@main"},
		{"git+file", "git+file://me:secret@git.example/srv/tool.git@main"},
		{"https", "https://me:secret@web.example/tool"},
		{"http", "http://me:secret@web.example/tool"},
		{"oci", "oci://me:secret@registry.example/charts/app:1.2"},
		{"no user name", "git+https://:secret@git.example/tool.git@main"},
		{"an at sign in the password", "git+https://me:x@secret@git.example/tool.git@main"},
		{"a colon in the password", "git+https://me:x:secret@git.example/tool.git@main"},
		{"a quote in the password", `git+https://me:x"secret@git.example/tool.git@main`},
		{"a space in the password", "git+https://me:x secret@git.example/tool.git@main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := refusedSource(t, tc.text)
			mustSay(t, message, "login")
			if strings.Contains(message, "secret") {
				t.Errorf("the message %q prints the password", message)
			}
		})
	}
}

func TestParseSourcePrintsNoPasswordOfASourceWithAnotherFault(t *testing.T) {
	// Scenario: A password in a source is refused
	// Fails when: a source with a password and another fault is taken, or the message of the other fault prints the password
	for _, tc := range []struct{ name, text string }{
		{"no name", "git+https://me:secret@git.example/tool.git"},
		{"no path", "git+https://me:secret@git.example"},
		{"a name with a hyphen", "git+https://me:secret@git.example/tool.git@-x"},
		{"too long", filled("git+https://me:secret@git.example/", "a", ".git@main", 1001)},
		{"a port that is no number", "git+https://me:secret@git.example:port/tool.git@main"},
		{"a broken percent form in the password", "https://me:secret%zz@web.example/tool"},
		{"a broken percent form in the path", "https://me:secret@web.example/%zz"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if message := refusedSource(t, tc.text); strings.Contains(message, "secret") {
				t.Errorf("the message %q prints the password", message)
			}
		})
	}
}

func TestParseSourceRefusesAUserNameInAWebAddress(t *testing.T) {
	// Scenario: A user name with no password in a web address is refused
	// Fails when: a web address with a user name before its host is taken, the message does not say that a source holds no login, or the message prints the user name
	for _, tc := range []struct{ name, text string }{
		{"https", "https://token@web.example/tool"},
		{"http", "http://token@web.example/tool"},
		{"no path", "https://token@web.example"},
		{"a query and no path", "https://token@web.example?page=1"},
		{"an empty password", "https://token:@web.example/tool"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := refusedSource(t, tc.text)
			mustSay(t, message, "login")
			if strings.Contains(message, "token") {
				t.Errorf("the message %q prints the user name", message)
			}
		})
	}
}

func TestParseSourceRefusesAUserNameInAGitSourceOnTheWeb(t *testing.T) {
	// Scenario: A user name with no password in a git web address is refused
	// Fails when: a token that stands as the user name of a git+https or a git+http address is taken, so that the store keeps it, the message does not say that a source holds no login, or the message prints the token
	for _, text := range []string{
		"git+https://token@git.example/tool.git@main",
		"git+http://token@git.example/tool.git@main",
	} {
		t.Run(text, func(t *testing.T) {
			message := refusedSource(t, text)
			mustSay(t, message, "login")
			if strings.Contains(message, "token") {
				t.Errorf("the message %q prints the user name", message)
			}
		})
	}
}

func TestParseSourceTakesAnAtSignAfterTheHostOfAWebAddress(t *testing.T) {
	// Scenario: A user name with no password in a web address is refused
	// Fails when: an at sign in the path or in the query of a web address is read as the end of a login, so a page with no login is refused
	for _, text := range []string{
		"https://web.example/ada@web.example/tool",
		"https://web.example/tool?mail=ada@web.example",
		"https://web.example:8443/a:b@c",
	} {
		t.Run(text, func(t *testing.T) {
			if _, err := ParseSource(text); err != nil {
				t.Errorf("ParseSource(%q): %v", text, err)
			}
		})
	}
}

func TestParseSourceTakesAnAddressWithNoPassword(t *testing.T) {
	// Scenario: The user name of an ssh address is taken
	// Fails when: the user name of an ssh address is refused or cut from the place, or the colon of a port or of a path is read as the start of a password
	for _, tc := range []struct{ name, text, place string }{
		{"the user name of ssh", "git+ssh://git@git.example/tool.git@main", "ssh://git@git.example/tool.git"},
		{"the user name of ssh and a port", "git+ssh://git@git.example:2222/tool.git@main", "ssh://git@git.example:2222/tool.git"},
		{"a port", "git+https://git.example:8443/tool.git@main", "https://git.example:8443/tool.git"},
		{"a colon and an at sign in the path", "git+https://git.example/a:b@c/tool.git@main", "https://git.example/a:b@c/tool.git"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSource(tc.text)
			if err != nil {
				t.Fatalf("ParseSource(%q): %v", tc.text, err)
			}
			if want := (Source{Type: SourceGit, Text: tc.text, Place: tc.place, Ref: "main"}); got != want {
				t.Errorf("ParseSource(%q) is %+v, want %+v", tc.text, got, want)
			}
		})
	}
}
