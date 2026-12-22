package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The command tests of slice S1 of the change artifact-model: a person adds
// a local file as a project artifact and reads the facts of its revision.
// Each test runs the command entry with a real store and real files in a
// temporary LOOM_HOME.

const (
	addedNotes    = "# Notes\n\nThe sky is blue because air scatters blue light most.\n"
	addedNotesWhy = "The first notes."
)

// notesFile writes addedNotes to the file notes.md in a fresh folder, makes
// that folder the working folder, and returns the path ./notes.md, as a
// person types it.
func notesFile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte(addedNotes), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	return "./notes.md"
}

// factLine is one line of loom artifact facts: a name and its value.
type factLine struct{ name, value string }

// factsLines runs loom artifact facts with this argument and returns its
// lines in order. The name is the first word of a line, and the value is
// the rest of the line with the space around it cut off.
func factsLines(t *testing.T, arg string) []factLine {
	t.Helper()
	out := loom(t, "artifact", "facts", arg)
	var lines []factLine
	for line := range strings.SplitSeq(strings.TrimRight(out, "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		value := strings.TrimSpace(strings.TrimLeft(line, " \t")[len(name):])
		lines = append(lines, factLine{name, value})
	}
	if len(lines) < 2 {
		t.Fatalf("loom artifact facts %s printed %d lines, want the address, the revision and the facts:\n%s", arg, len(lines), out)
	}
	return lines
}

// factsOf returns the facts of the lines after the address and the
// revision, by name.
func factsOf(lines []factLine) map[string]string {
	facts := map[string]string{}
	for _, l := range lines[2:] {
		facts[l.name] = l.value
	}
	return facts
}

func TestArtifactAddOfANewNameIsRevision1(t *testing.T) {
	// Scenario: A file becomes revision 1
	// Fails when: the add prints anything other than loom:notes@1, or show prints other content than the file held
	projectEnv(t)
	path := notesFile(t)
	if got := strings.TrimSpace(loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy)); got != "loom:notes@1" {
		t.Errorf("loom artifact add printed %q, want %q", got, "loom:notes@1")
	}
	if got := loom(t, "artifact", "show", "notes"); got != addedNotes {
		t.Errorf("loom artifact show notes printed %q, want %q", got, addedNotes)
	}
}

func TestArtifactFactsShowsTheFactsOfTheKernel(t *testing.T) {
	// Scenario: The kernel sets its facts
	// Fails when: loom artifact facts leaves out a fact of the kernel, or shows a maker other than person or a why other than the one given
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	facts := factsOf(factsLines(t, "notes"))
	for name, value := range map[string]string{
		"loom.digest": digestOf(addedNotes),
		"loom.maker":  "person",
		"loom.why":    addedNotesWhy,
	} {
		if facts[name] != value {
			t.Errorf("the fact %s is %q, want %q (facts: %v)", name, facts[name], value, facts)
		}
	}
	if facts["loom.media_type"] == "" {
		t.Errorf("loom artifact facts shows no loom.media_type: %v", facts)
	}
	if _, err := time.Parse(time.RFC3339, facts["loom.time"]); err != nil {
		t.Errorf("the fact loom.time is %q, which is no time in RFC 3339: %v", facts["loom.time"], err)
	}
}

func TestArtifactAddSetsFacts(t *testing.T) {
	// Scenario: An add sets facts
	// Fails when: a fact given with --fact is missing from loom artifact facts or has another value
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source=feed", "--fact", "year=2026")
	facts := factsOf(factsLines(t, "notes"))
	if facts["source"] != "feed" || facts["year"] != "2026" {
		t.Errorf("source is %q and year is %q, want feed and 2026 (facts: %v)", facts["source"], facts["year"], facts)
	}
}

func TestArtifactFactsShowsTheAddressOfAProjectArtifact(t *testing.T) {
	// Scenario: The address of a project artifact
	// Fails when: the first line of loom artifact facts is not the address loom:notes
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	first := factsLines(t, "notes")[0]
	if first != (factLine{"address", "loom:notes"}) {
		t.Errorf("the first line is %q %q, want address loom:notes", first.name, first.value)
	}
}

func TestArtifactFactsSortsTheFactsByName(t *testing.T) {
	// Scenario: The facts are sorted by name
	// Fails when: the facts are printed in another order than by name, with the facts of the kernel before source and year
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "year=2026", "--fact", "source=feed")
	var names []string
	for _, l := range factsLines(t, "notes")[2:] {
		names = append(names, l.name)
	}
	want := []string{"loom.digest", "loom.maker", "loom.media_type", "loom.storage_kind", "loom.time", "loom.why", "source", "year"}
	if !slices.Equal(names, want) {
		t.Errorf("the facts are printed in the order %v, want %v", names, want)
	}
}

func TestArtifactAddWithAFactAndItsFactsOfTheDoneWhenLine(t *testing.T) {
	// Scenario: none, this test covers the Done when line of slice S1
	// Fails when: the add does not print loom:notes@1, or facts does not print the address, the revision 1, the facts of the kernel and source
	projectEnv(t)
	path := notesFile(t)
	if got := strings.TrimSpace(loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed")); got != "loom:notes@1" {
		t.Fatalf("loom artifact add printed %q, want %q", got, "loom:notes@1")
	}
	lines := factsLines(t, "notes")
	if lines[0] != (factLine{"address", "loom:notes"}) || lines[1] != (factLine{"revision", "1"}) {
		t.Errorf("the first two lines are %v and %v, want address loom:notes and revision 1", lines[0], lines[1])
	}
	facts := factsOf(lines)
	for _, name := range []string{"loom.digest", "loom.maker", "loom.media_type", "loom.time", "loom.why"} {
		if facts[name] == "" {
			t.Errorf("loom artifact facts shows no %s: %v", name, facts)
		}
	}
	if facts["source"] != "feed" {
		t.Errorf("the fact source is %q, want feed (facts: %v)", facts["source"], facts)
	}
}
