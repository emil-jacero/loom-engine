package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// The command tests of slice S4 of the change artifact-model: every artifact
// has one address, loom: and its name with the percent form, and loom
// artifact show, list and facts take an address where they take a name.
// Each test runs the command entry with a real store and real files in a
// temporary LOOM_HOME. A command that run refuses exits 1 in main.

const (
	spacedPlan    = "# My plan\n\n1. Why is the sky blue?\n"
	spacedPlanWhy = "The plan, under a name with a space."
)

// runWithArtifact starts a run whose step scope returns one artifact of
// this name and content, serves it to its gate, and returns the id of the
// run.
func runWithArtifact(t *testing.T, name, content, why string) string {
	t.Helper()
	revisionsEnv(t, map[string]string{"scope.json": envelope(art{name: name, content: content, why: why})})
	return startToGate(t)
}

// notesTwice adds addedNotes as revision 1 and otherNotes as revision 2 of
// the project artifact notes.
func notesTwice(t *testing.T) {
	t.Helper()
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	loom(t, "artifact", "add", "notes", workFile(t, "other.md", []byte(otherNotes)), "-m", "Other notes.")
}

func TestArtifactFactsShowsTheAddressOfAnArtifactOfARun(t *testing.T) {
	// Scenario: The address of an artifact of a run
	// Fails when: the first line of loom artifact facts <run>/report.md is not the address loom:<run>/report.md
	id := runWithArtifact(t, "report.md", "# Report\n", "The report of the run.")
	first := factsLines(t, id+"/report.md")[0]
	if want := (factLine{"address", "loom:" + id + "/report.md"}); first != want {
		t.Errorf("the first line is %q %q, want %q %q", first.name, first.value, want.name, want.value)
	}
}

func TestArtifactFactsShowsTheSameAddressForEveryRevision(t *testing.T) {
	// Scenario: The address is the same for every revision
	// Fails when: loom artifact facts notes@1 and notes@2 show another address than loom:notes, or not the same one
	projectEnv(t)
	notesTwice(t)
	first, second := factsLines(t, "notes@1")[0], factsLines(t, "notes@2")[0]
	want := factLine{"address", "loom:notes"}
	if first != want || second != want {
		t.Errorf("revision 1 shows %q %q and revision 2 shows %q %q, want %q %q for both", first.name, first.value, second.name, second.value, want.name, want.value)
	}
}

func TestArtifactFactsShowsThePercentFormOfANameWithASpace(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: the address of the artifact my plan.md of a run holds the space, or another form than %20
	id := runWithArtifact(t, "my plan.md", spacedPlan, spacedPlanWhy)
	first := factsLines(t, id+"/my plan.md")[0]
	if want := (factLine{"address", "loom:" + id + "/my%20plan.md"}); first != want {
		t.Errorf("the first line is %q %q, want %q %q", first.name, first.value, want.name, want.value)
	}
}

func TestArtifactShowTakesTheAddressOfANameWithASpace(t *testing.T) {
	// Scenario: A name with a space has a percent form
	// Fails when: loom artifact show loom:<run>/my%20plan.md fails, or prints other content than the step returned
	id := runWithArtifact(t, "my plan.md", spacedPlan, spacedPlanWhy)
	address := "loom:" + id + "/my%20plan.md"
	if got := loom(t, "artifact", "show", address); got != spacedPlan {
		t.Errorf("loom artifact show %s printed %q, want %q", address, got, spacedPlan)
	}
}

func TestArtifactShowTakesAnAddress(t *testing.T) {
	// Scenario: Show takes an address
	// Fails when: loom artifact show loom:notes fails, or prints other than loom artifact show notes prints
	projectEnv(t)
	notesTwice(t)
	byName := loom(t, "artifact", "show", "notes")
	if byName != otherNotes {
		t.Fatalf("loom artifact show notes printed %q, want %q", byName, otherNotes)
	}
	if got := loom(t, "artifact", "show", "loom:notes"); got != byName {
		t.Errorf("loom artifact show loom:notes printed %q, want %q, as show notes prints", got, byName)
	}
}

func TestArtifactShowTakesAnAddressWithARevision(t *testing.T) {
	// Scenario: An address with a revision
	// Fails when: loom artifact show loom:notes@1 fails, or prints other than the content of revision 1
	projectEnv(t)
	notesTwice(t)
	if got := loom(t, "artifact", "show", "loom:notes@1"); got != addedNotes {
		t.Errorf("loom artifact show loom:notes@1 printed %q, want the content of revision 1, %q", got, addedNotes)
	}
}

func TestArtifactFactsTakesAnAddressWithARevision(t *testing.T) {
	// Scenario: An address with a revision
	// Fails when: loom artifact facts loom:notes@1 fails, or shows another address or revision than loom:notes and 1
	projectEnv(t)
	notesTwice(t)
	lines := factsLines(t, "loom:notes@1")
	if lines[0] != (factLine{"address", "loom:notes"}) || lines[1] != (factLine{"revision", "1"}) {
		t.Errorf("the first two lines are %v and %v, want address loom:notes and revision 1", lines[0], lines[1])
	}
}

func TestArtifactListTakesAnAddress(t *testing.T) {
	// Scenario: List takes an address
	// Fails when: loom artifact list loom:notes fails, or prints other than loom artifact list notes prints
	projectEnv(t)
	notesTwice(t)
	byName := loom(t, "artifact", "list", "notes")
	if n := len(revisionLines(byName)); n != 2 {
		t.Fatalf("loom artifact list notes printed %d revisions, want 2:\n%s", n, byName)
	}
	if got := loom(t, "artifact", "list", "loom:notes"); got != byName {
		t.Errorf("loom artifact list loom:notes printed\n%s\nwant what list notes prints:\n%s", got, byName)
	}
}

func TestArtifactShowRefusesAnAddressWithNoName(t *testing.T) {
	// Scenario: An address with no name is refused
	// Fails when: loom artifact show loom: succeeds, or its error does not say that the address names no artifact
	projectEnv(t)
	mustContain(t, "the error", loomFails(t, "artifact", "show", "loom:"), "loom:", "names no artifact")
}

func TestArtifactShowRefusesABrokenPercentForm(t *testing.T) {
	// Scenario: An address with a broken percent form is refused
	// Fails when: loom artifact show loom:notes%zz succeeds, its error does not name the address, or it is refused only as an artifact with no revision
	projectEnv(t)
	notesTwice(t)
	got := loomFails(t, "artifact", "show", "loom:notes%zz")
	mustContain(t, "the error", got, "loom:notes%zz")
	if strings.Contains(got, "no revision") {
		t.Errorf("the error is %q: the address is read as a name with no revision, want a refusal of its broken percent form", got)
	}
}

func TestArtifactShowOfAnAddressOfTheDoneWhenLine(t *testing.T) {
	// Scenario: none, this test covers the Done when line of slice S4
	// Fails when: loom artifact show loom:notes@1 does not print the content of revision 1, or loom artifact show loom: does not fail
	projectEnv(t)
	notesTwice(t)
	if got := loom(t, "artifact", "show", "loom:notes@1"); got != addedNotes {
		t.Errorf("loom artifact show loom:notes@1 printed %q, want %q", got, addedNotes)
	}
	loomFails(t, "artifact", "show", "loom:")
}

// The tests of the findings F2 and F15 of verify pass 1. The rule that both
// findings cite is that no output that a person reads today changes. So the
// expected error of each test is the text that loom artifact show and list
// printed before the change.

// loomRefused runs a command that the kernel must refuse, and returns what it
// printed and its error text.
func loomRefused(t *testing.T, args ...string) (printed, refusal string) {
	t.Helper()
	var out bytes.Buffer
	err := run(context.Background(), args, &out)
	if err == nil {
		t.Fatalf("loom %s succeeded, and printed:\n%s", strings.Join(args, " "), out.String())
	}
	return out.String(), err.Error()
}

func TestArtifactShowOfRevisionZeroNamesTheNewestAsBefore(t *testing.T) {
	// Scenario: none, this test covers finding F2 of verify
	// Fails when: loom artifact show notes@0, on an artifact with two revisions, is refused with another error than artifact notes: no revision 0 (the newest is 2)
	projectEnv(t)
	notesTwice(t)
	printed, got := loomRefused(t, "artifact", "show", "notes@0")
	if want := "artifact notes: no revision 0 (the newest is 2)"; got != want {
		t.Errorf("loom artifact show notes@0 failed with %q, want %q", got, want)
	}
	if printed != "" {
		t.Errorf("loom artifact show notes@0 printed %q, want nothing", printed)
	}
}

func TestArtifactShowOfRevisionZeroOfANameWithNoRevisionSaysNoRevisionAsBefore(t *testing.T) {
	// Scenario: none, this test covers finding F2 of verify
	// Fails when: loom artifact show ghost@0, on a name with no revision, is refused with another error than artifact ghost: no revision
	projectEnv(t)
	if _, got := loomRefused(t, "artifact", "show", "ghost@0"); got != "artifact ghost: no revision" {
		t.Errorf("loom artifact show ghost@0 failed with %q, want %q", got, "artifact ghost: no revision")
	}
}

func TestArtifactShowOfARevisionPastTheNewestNamesTheNewestAsBefore(t *testing.T) {
	// Scenario: none, this test covers finding F2 of verify, at the other edge of the revisions
	// Fails when: loom artifact show notes@3, on an artifact with two revisions, is refused with another error than artifact notes: no revision 3 (the newest is 2)
	projectEnv(t)
	notesTwice(t)
	if _, got := loomRefused(t, "artifact", "show", "notes@3"); got != "artifact notes: no revision 3 (the newest is 2)" {
		t.Errorf("loom artifact show notes@3 failed with %q, want %q", got, "artifact notes: no revision 3 (the newest is 2)")
	}
}

func TestArtifactListOfANameWithARevisionFailsAsBefore(t *testing.T) {
	// Scenario: none, this test covers finding F15 of verify
	// Fails when: loom artifact list notes@1 cuts off the revision and lists the revisions of notes, or is refused with another error than artifact notes@1: no revision
	projectEnv(t)
	notesTwice(t)
	printed, got := loomRefused(t, "artifact", "list", "notes@1")
	if want := "artifact notes@1: no revision"; got != want {
		t.Errorf("loom artifact list notes@1 failed with %q, want %q", got, want)
	}
	if lines := revisionLines(printed); len(lines) != 0 {
		t.Errorf("loom artifact list notes@1 printed %d revision lines, want none:\n%s", len(lines), printed)
	}
}

func TestArtifactListOfAnAddressWithARevisionFails(t *testing.T) {
	// Scenario: none, this test covers finding F15 of verify
	// Fails when: loom artifact list loom:notes@1 succeeds, or prints a line of a revision of notes
	projectEnv(t)
	notesTwice(t)
	printed, _ := loomRefused(t, "artifact", "list", "loom:notes@1")
	if lines := revisionLines(printed); len(lines) != 0 {
		t.Errorf("loom artifact list loom:notes@1 printed %d revision lines, want none:\n%s", len(lines), printed)
	}
}

// The command tests of slice S7 of the change outside-kinds: an address with
// a broken percent form is refused as broken, whatever number follows it.

func TestArtifactShowRefusesABrokenPercentFormWithTheRevisionZero(t *testing.T) {
	// Scenario: A broken percent form with the revision 0 is refused as broken
	// Fails when: loom artifact show loom:no%zz@0 is refused as an artifact with no revision, or its error does not name the address and say that its percent form is broken
	projectEnv(t)
	printed, got := loomRefused(t, "artifact", "show", "loom:no%zz@0")
	mustContain(t, "the error", got, "loom:no%zz@0", "broken", "percent form")
	if printed != "" {
		t.Errorf("loom artifact show loom:no%%zz@0 printed %q, want nothing", printed)
	}
}

func TestArtifactFactsAndListRefuseABrokenPercentFormWithTheRevisionZero(t *testing.T) {
	// Scenario: A broken percent form with the revision 0 is refused as broken
	// Fails when: loom artifact facts or list refuses loom:no%zz@0 for its number, and does not say that its percent form is broken
	for _, command := range []string{"facts", "list"} {
		t.Run(command, func(t *testing.T) {
			projectEnv(t)
			_, got := loomRefused(t, "artifact", command, "loom:no%zz@0")
			mustContain(t, "the error", got, "loom:no%zz@0", "broken", "percent form")
		})
	}
}

func TestArtifactShowRefusesTheRevisionZeroOfAnAddress(t *testing.T) {
	// Scenario: An address with the revision 0 is refused
	// Fails when: loom artifact show loom:notes@0 prints a revision, or is refused with another error than artifact notes: no revision 0 (the newest is 2)
	projectEnv(t)
	notesTwice(t)
	printed, got := loomRefused(t, "artifact", "show", "loom:notes@0")
	if want := "artifact notes: no revision 0 (the newest is 2)"; got != want {
		t.Errorf("loom artifact show loom:notes@0 failed with %q, want %q", got, want)
	}
	if printed != "" {
		t.Errorf("loom artifact show loom:notes@0 printed %q, want nothing", printed)
	}
}
