package kernel

import (
	"errors"
	"strings"
	"testing"
)

// The unit tests of slice S4 of the change artifact-model, at the seam
// Address: Address writes loom: and the name, with each character other
// than a letter, a digit, a hyphen, a dot, an underscore, a tilde and a
// slash in the percent form of a URI. ParseArtifactRef reads a name or an
// address, each with or without the number of a revision after @, and refuses an address with no
// name and an address with a broken percent form. Each edge of the percent
// rule is tested on both sides.

func TestAddressOfAProjectArtifact(t *testing.T) {
	// Scenario: The address of a project artifact
	// Fails when: the address of notes is anything other than loom:notes
	if got := Address("notes"); got != "loom:notes" {
		t.Errorf("Address(%q) = %q, want %q", "notes", got, "loom:notes")
	}
}

func TestAddressOfAnArtifactOfARun(t *testing.T) {
	// Scenario: The address of an artifact of a run
	// Fails when: the slash between the run and the name is written in the percent form, or the address is anything other than loom:<run>/report.md
	name := "20261221-101500-a1b2/report.md"
	if got, want := Address(name), "loom:20261221-101500-a1b2/report.md"; got != want {
		t.Errorf("Address(%q) = %q, want %q", name, got, want)
	}
}

func TestAddressOfANameWithASpaceHasThePercentForm(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: the space of my plan.md is written as it is, or in another form than %20
	name := "run-1/my plan.md"
	if got, want := Address(name), "loom:run-1/my%20plan.md"; got != want {
		t.Errorf("Address(%q) = %q, want %q", name, got, want)
	}
}

func TestAddressKeepsEachCharacterOfTheUnreservedSetAndTheSlash(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: a letter, a digit, a hyphen, a dot, an underscore, a tilde or a slash is written in the percent form
	for _, kept := range []string{"a", "z", "A", "Z", "0", "9", "-", ".", "_", "~", "/"} {
		name := "x" + kept + "y"
		if got, want := Address(name), "loom:"+name; got != want {
			t.Errorf("Address(%q) = %q, want %q: the character %q is kept as it is", name, got, want, kept)
		}
	}
}

func TestAddressWritesEachOtherCharacterInThePercentForm(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: a character next to the kept ones, or one that a URI or the revision sign gives a meaning, is written as it is, or in lowercase hex
	// Each row is the first character out of the kept set beside an edge of
	// it, or a character with a meaning in a URI or in a reference.
	for _, c := range []struct{ char, percent string }{
		{" ", "%20"},
		{"+", "%2B"},    // before the hyphen
		{",", "%2C"},    // before the hyphen
		{":", "%3A"},    // after the digit 9
		{"@", "%40"},    // before the letter A, and the revision sign
		{"[", "%5B"},    // after the letter Z
		{"^", "%5E"},    // before the underscore
		{"`", "%60"},    // after the underscore, before the letter a
		{"{", "%7B"},    // after the letter z
		{"}", "%7D"},    // before the tilde
		{"\x7f", "%7F"}, // after the tilde
		{"#", "%23"},
		{"%", "%25"},
		{"?", "%3F"},
		{"é", "%C3%A9"}, // a letter outside ASCII, by its UTF-8 bytes
	} {
		name := "x" + c.char + "y"
		if got, want := Address(name), "loom:x"+c.percent+"y"; got != want {
			t.Errorf("Address(%q) = %q, want %q", name, got, want)
		}
	}
}

// ref is what ParseArtifactRef returns for a text it takes.
type ref struct {
	name     string
	revision int
}

func TestParseArtifactRefReadsANameAndAnAddress(t *testing.T) {
	// Scenario: Show takes an address
	// Fails when: an address is not read back to its name, a name is read in another way than today, or the number after @ is not the revision
	for _, c := range []struct {
		text string
		want ref
	}{
		{"notes", ref{"notes", 0}},
		{"notes@2", ref{"notes", 2}},
		{"loom:notes", ref{"notes", 0}},
		{"loom:notes@1", ref{"notes", 1}},
		{"run-1/report.md", ref{"run-1/report.md", 0}},
		{"loom:run-1/report.md@3", ref{"run-1/report.md", 3}},
		// An @ that is not followed by digits only is part of the name, as today.
		{"notes@draft", ref{"notes@draft", 0}},
		{"loom:notes@draft", ref{"notes@draft", 0}},
		// A name is no address, so its percent sign is part of the name.
		{"notes%zz", ref{"notes%zz", 0}},
	} {
		name, revision, err := ParseArtifactRef(c.text)
		if err != nil {
			t.Errorf("ParseArtifactRef(%q) = %v, want %q and the revision %d", c.text, err, c.want.name, c.want.revision)
			continue
		}
		if got := (ref{name, revision}); got != c.want {
			t.Errorf("ParseArtifactRef(%q) = %q and the revision %d, want %q and the revision %d", c.text, got.name, got.revision, c.want.name, c.want.revision)
		}
	}
}

func TestParseArtifactRefReadsThePercentFormBack(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: a percent form in an address is not turned back into its character, or an escaped @ is read as the revision sign
	for _, c := range []struct {
		text string
		want ref
	}{
		{"loom:run-1/my%20plan.md", ref{"run-1/my plan.md", 0}},
		{"loom:run-1/my%20plan.md@2", ref{"run-1/my plan.md", 2}},
		{"loom:v%401", ref{"v@1", 0}},
		{"loom:v%401@4", ref{"v@1", 4}},
		{"loom:x%C3%A9y", ref{"xéy", 0}},
	} {
		name, revision, err := ParseArtifactRef(c.text)
		if err != nil {
			t.Errorf("ParseArtifactRef(%q) = %v, want %q and the revision %d", c.text, err, c.want.name, c.want.revision)
			continue
		}
		if got := (ref{name, revision}); got != c.want {
			t.Errorf("ParseArtifactRef(%q) = %q and the revision %d, want %q and the revision %d", c.text, got.name, got.revision, c.want.name, c.want.revision)
		}
	}
}

func TestParseArtifactRefReadsBackEveryAddress(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: an address that Address writes is not read back to the same name
	for _, name := range []string{"notes", "run-1/report.md", "run-1/my plan.md", "a~b_c.d", "v@1", "50% done", "x#y?z", "xéy"} {
		got, revision, err := ParseArtifactRef(Address(name))
		if err != nil || got != name || revision != 0 {
			t.Errorf("ParseArtifactRef(Address(%q)) = %q, %d, %v, want %q, 0 and no error", name, got, revision, err, name)
		}
	}
}

func TestParseArtifactRefRefusesAnAddressWithNoName(t *testing.T) {
	// Scenario: An address with no name is refused
	// Fails when: loom: or loom:@1 is taken, or the error does not name the text and say that the address names no artifact
	for _, text := range []string{"loom:", "loom:@1"} {
		_, _, err := ParseArtifactRef(text)
		if err == nil {
			t.Errorf("ParseArtifactRef(%q) took the text, want an error", text)
			continue
		}
		for _, part := range []string{text, "names no artifact"} {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("ParseArtifactRef(%q) = %q, want an error that holds %q", text, err, part)
			}
		}
	}
}

func TestParseArtifactRefRefusesABrokenPercentForm(t *testing.T) {
	// Scenario: An address with a broken percent form is refused
	// Fails when: an address with a percent sign that is not followed by two hex digits is taken, or the error does not name the address
	for _, text := range []string{"loom:notes%zz", "loom:notes%2", "loom:notes%", "loom:notes%g0"} {
		_, _, err := ParseArtifactRef(text)
		if err == nil {
			t.Errorf("ParseArtifactRef(%q) took the text, want an error", text)
			continue
		}
		if !strings.Contains(err.Error(), text) {
			t.Errorf("ParseArtifactRef(%q) = %q, want an error that names the address", text, err)
		}
	}
}

// The unit tests of slice S7 of the change outside-kinds, at the seam Source
// text: ParseArtifactRef refuses an address with a broken percent form before
// it reads the number of the revision. An address with a good percent form,
// and a name, are still refused for a number that is no revision.

// tooLarge is a number that no integer of 64 bits holds.
const tooLarge = "99999999999999999999"

// refusedAsBroken checks that ParseArtifactRef refuses an address, names it
// and says that its percent form is broken.
func refusedAsBroken(t *testing.T, text string) {
	t.Helper()
	_, _, err := ParseArtifactRef(text)
	if err == nil {
		t.Fatalf("ParseArtifactRef(%q) took the text, want an error", text)
	}
	for _, part := range []string{text, "broken", "percent form"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("ParseArtifactRef(%q) = %q, want an error that holds %q", text, err, part)
		}
	}
}

func TestParseArtifactRefRefusesABrokenPercentFormWithTheRevisionZero(t *testing.T) {
	// Scenario: A broken percent form with the revision 0 is refused as broken
	// Fails when: the number 0 is read before the percent form, so the error says that there is no revision 0
	for _, text := range []string{"loom:no%zz@0", "loom:no%2@0", "loom:no%@0"} {
		t.Run(text, func(t *testing.T) { refusedAsBroken(t, text) })
	}
}

func TestParseArtifactRefRefusesABrokenPercentFormWithANumberThatIsTooLarge(t *testing.T) {
	// Scenario: A broken percent form with the revision 0 is refused as broken
	// Fails when: a number that no integer holds is read before the percent form, so the error says that there is no such revision
	refusedAsBroken(t, "loom:no%zz@"+tooLarge)
}

func TestParseArtifactRefRefusesABrokenPercentFormWithAGoodNumber(t *testing.T) {
	// Scenario: An address with a broken percent form is refused
	// Fails when: a broken percent form before the number 1 is taken, or is refused without saying that it is broken
	refusedAsBroken(t, "loom:no%zz@1")
}

func TestParseArtifactRefRefusesTheRevisionZeroOfAGoodText(t *testing.T) {
	// Scenario: An address with the revision 0 is refused
	// Fails when: the number 0 is taken after a good address or a name, is refused as a broken percent form, or the error holds another name than the one the text gives
	for _, c := range []struct{ text, name string }{
		{"loom:notes@0", "notes"},
		{"loom:run-1/my%20plan.md@0", "run-1/my plan.md"},
		// A name is no address, so its percent sign is part of the name.
		{"notes%zz@0", "notes%zz"},
	} {
		t.Run(c.text, func(t *testing.T) {
			_, _, err := ParseArtifactRef(c.text)
			var zero *RevisionZeroError
			if !errors.As(err, &zero) {
				t.Fatalf("ParseArtifactRef(%q) = %v, want a *RevisionZeroError", c.text, err)
			}
			if zero.Name != c.name {
				t.Errorf("ParseArtifactRef(%q) refuses the revision 0 of %q, want %q", c.text, zero.Name, c.name)
			}
		})
	}
}

func TestParseArtifactRefRefusesANumberThatIsTooLargeAfterAGoodAddress(t *testing.T) {
	// Scenario: An address with the revision 0 is refused
	// Fails when: a number that no integer holds is taken after a good address, or is refused without saying that there is no such revision
	text := "loom:notes@" + tooLarge
	_, _, err := ParseArtifactRef(text)
	if err == nil {
		t.Fatalf("ParseArtifactRef(%q) took the text, want an error", text)
	}
	if want := "no revision " + tooLarge; !strings.Contains(err.Error(), want) {
		t.Errorf("ParseArtifactRef(%q) = %q, want an error that holds %q", text, err, want)
	}
}
