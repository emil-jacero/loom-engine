package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	firstLessons  = "# Lessons\n\n- Name the source of each claim.\n"
	addedLesson   = "- Prefer a primary source to a summary of it.\n"
	secondLessons = "# Lessons\n\n- Name the source of each claim.\n- Prefer a primary source to a summary of it.\n"
	firstEditWhy  = "The first lessons, from the review of the sky run."
	secondEditWhy = "Added the lesson on primary sources."
)

// projectEnv gives the commands a fresh store under LOOM_HOME: a real SQLite
// file and a real artifact folder. A test that also needs a run calls
// revisionsEnv instead.
func projectEnv(t *testing.T) {
	t.Helper()
	t.Setenv("LOOM_HOME", t.TempDir())
}

// shellQuoted quotes a path for sh. A path of t.TempDir holds no quote.
func shellQuoted(s string) string { return "'" + s + "'" }

// editorScript writes a script that stands in for an editor and returns its
// path and the path of its log. Each start of the script writes the line
// "start" and then each of its arguments on a line of its own to the log.
// The body is sh, run with $file set to the last argument.
func editorScript(t *testing.T, body string) (script, log string) {
	t.Helper()
	dir := t.TempDir()
	script, log = filepath.Join(dir, "editor.sh"), filepath.Join(dir, "started.log")
	text := "#!/bin/sh\nfor file; do :; done\n" +
		"{ echo start; for a; do echo \"$a\"; done; } >> " + shellQuoted(log) + "\n" + body + "\n"
	if err := os.WriteFile(script, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return script, log
}

// setEditor sets EDITOR to an editor script with this body, and returns the
// path of its log.
func setEditor(t *testing.T, body string) string {
	t.Helper()
	script, log := editorScript(t, body)
	t.Setenv("EDITOR", script)
	return log
}

// textFile writes a text to a file of its own, for an editor script to copy.
func textFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "text")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// saves is the body of an editor that saves this text in place of what the
// file held.
func saves(t *testing.T, text string) string {
	return "cat " + shellQuoted(textFile(t, text)) + " > \"$file\""
}

// appends is the body of an editor that adds this text to the end of the file.
func appends(t *testing.T, text string) string {
	return "cat " + shellQuoted(textFile(t, text)) + " >> \"$file\""
}

// keeps is the body of an editor that leaves the file as it is.
const keeps = ":"

// empties is the body of an editor that saves an empty file.
const empties = ": > \"$file\""

// startsOf returns the arguments of each start of an editor script, from its log.
func startsOf(t *testing.T, log string) [][]string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var starts [][]string
	for line := range strings.SplitSeq(strings.TrimSuffix(string(b), "\n"), "\n") {
		if line == "start" {
			starts = append(starts, []string{})
			continue
		}
		starts[len(starts)-1] = append(starts[len(starts)-1], line)
	}
	return starts
}

func mustStartNoEditor(t *testing.T, log string) {
	t.Helper()
	if starts := startsOf(t, log); len(starts) != 0 {
		t.Errorf("an editor was started %d times, want none: %q", len(starts), starts)
	}
}

// loomResult runs a command and returns its output and its error, for a
// scenario that does not say whether the command fails.
func loomResult(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(context.Background(), args, &out)
	return out.String(), err
}

// firstRevision makes revision 1 of the project artifact lessons by hand,
// with firstLessons and firstEditWhy.
func firstRevision(t *testing.T) {
	t.Helper()
	setEditor(t, saves(t, firstLessons))
	loom(t, "artifact", "edit", "lessons", "-m", firstEditWhy)
	listOf(t, "lessons", 1)
}

// Scenario: A changed file becomes the next revision. The editor adds a line
// to the file, so the file it is handed holds revision 1.
func TestArtifactEditOfAChangedFileAddsTheNextRevision(t *testing.T) {
	projectEnv(t)
	firstRevision(t)
	setEditor(t, appends(t, addedLesson))
	loom(t, "artifact", "edit", "lessons", "-m", secondEditWhy)
	lines := listOf(t, "lessons", 2)
	if revisionNumber(lines[1]) != "2" {
		t.Fatalf("the second line is not revision 2: %q", lines[1])
	}
	mustContain(t, "revision 2", lines[1], "person", secondEditWhy, digestOf(secondLessons))
	if got := loom(t, "artifact", "show", "lessons@2"); got != secondLessons {
		t.Errorf("revision 2 is %q, want %q", got, secondLessons)
	}
}

// Scenario: An unchanged file adds no revision.
func TestArtifactEditOfAnUnchangedFileAddsNoRevision(t *testing.T) {
	projectEnv(t)
	firstRevision(t)
	log := setEditor(t, keeps)
	out := loom(t, "artifact", "edit", "lessons", "-m", secondEditWhy)
	if len(startsOf(t, log)) != 1 {
		t.Fatalf("the editor was not started once: %q", startsOf(t, log))
	}
	listOf(t, "lessons", 1)
	if !strings.Contains(strings.ToLower(out), "nothing changed") {
		t.Errorf("the output does not say that nothing changed: %q", out)
	}
}

// Scenario: A new name gets its first revision. The editor fails when the
// file it is handed is not empty, because a name with no revision starts
// with an empty file.
func TestArtifactEditOfANewNameMakesRevision1(t *testing.T) {
	projectEnv(t)
	setEditor(t, "[ -s \"$file\" ] && exit 7\n"+saves(t, firstLessons))
	loom(t, "artifact", "edit", "lessons", "-m", firstEditWhy)
	line := listOf(t, "lessons", 1)[0]
	if revisionNumber(line) != "1" {
		t.Errorf("the revision is not 1: %q", line)
	}
	mustContain(t, "revision 1", line, "person", firstEditWhy)
	if got := loom(t, "artifact", "show", "lessons"); got != firstLessons {
		t.Errorf("revision 1 is %q, want %q", got, firstLessons)
	}
}

// Scenario: An empty file adds no revision. The scenario does not say
// whether the command fails, so the test does not check it.
func TestArtifactEditOfAnEmptyFileAddsNoRevision(t *testing.T) {
	projectEnv(t)
	firstRevision(t)
	log := setEditor(t, empties)
	_, _ = loomResult("artifact", "edit", "lessons", "-m", secondEditWhy)
	if len(startsOf(t, log)) != 1 {
		t.Fatalf("the editor was not started once: %q", startsOf(t, log))
	}
	listOf(t, "lessons", 1)
	if got := loom(t, "artifact", "show", "lessons"); got != firstLessons {
		t.Errorf("the newest revision is %q, want revision 1 %q", got, firstLessons)
	}
}

// Scenario: A missing why is refused.
func TestArtifactEditWithNoWhyIsRefused(t *testing.T) {
	projectEnv(t)
	log := setEditor(t, saves(t, firstLessons))
	mustContain(t, "the error", loomFails(t, "artifact", "edit", "lessons"), "-m")
	mustStartNoEditor(t, log)
}

// Scenario: A name that breaks the rule is refused. The rule is named by its
// first words: lowercase letters, digits and hyphens.
func TestArtifactEditOfANameThatBreaksTheRuleIsRefused(t *testing.T) {
	projectEnv(t)
	log := setEditor(t, saves(t, firstLessons))
	got := loomFails(t, "artifact", "edit", "My Notes", "-m", firstEditWhy)
	mustContain(t, "the error", got, "My Notes", "lowercase")
	mustStartNoEditor(t, log)
}

// Scenario: An unset EDITOR is refused, and VISUAL is not read.
func TestArtifactEditWithNoEDITORIsRefused(t *testing.T) {
	projectEnv(t)
	visual, log := editorScript(t, saves(t, firstLessons))
	t.Setenv("VISUAL", visual)
	t.Setenv("EDITOR", "")
	os.Unsetenv("EDITOR")
	mustContain(t, "the error", loomFails(t, "artifact", "edit", "lessons", "-m", firstEditWhy), "EDITOR")
	mustStartNoEditor(t, log)
	if _, err := loomResult("artifact", "list", "lessons"); err == nil {
		t.Errorf("lessons has a revision after the refused edit")
	}
}

// Scenario: An editor with arguments is started. EDITOR holds the script and
// the argument --wait; the script writes to its last argument, so the
// revision exists only when the file is the last argument.
func TestArtifactEditStartsAnEditorWithItsArguments(t *testing.T) {
	projectEnv(t)
	script, log := editorScript(t, saves(t, firstLessons))
	t.Setenv("EDITOR", script+" --wait")
	loom(t, "artifact", "edit", "lessons", "-m", firstEditWhy)
	starts := startsOf(t, log)
	if len(starts) != 1 {
		t.Fatalf("the editor was started %d times, want once: %q", len(starts), starts)
	}
	if args := starts[0]; len(args) != 2 || args[0] != "--wait" {
		t.Errorf("the editor got the arguments %q, want --wait and then the file", args)
	}
	if got := loom(t, "artifact", "show", "lessons@1"); got != firstLessons {
		t.Errorf("revision 1 is %q, want %q", got, firstLessons)
	}
}

// Scenario: An editor that fails adds no revision. The editor changes the
// file and then ends with an error.
func TestArtifactEditOfAFailingEditorAddsNoRevision(t *testing.T) {
	projectEnv(t)
	firstRevision(t)
	setEditor(t, appends(t, addedLesson)+"\nexit 3")
	loomFails(t, "artifact", "edit", "lessons", "-m", secondEditWhy)
	listOf(t, "lessons", 1)
	if got := loom(t, "artifact", "show", "lessons"); got != firstLessons {
		t.Errorf("the newest revision is %q, want revision 1 %q", got, firstLessons)
	}
}

// Scenario: A run's own artifact is refused. The run has returned plan.md,
// so the name exists.
func TestArtifactEditOfARunsOwnArtifactIsRefused(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	log := setEditor(t, saves(t, secondPlan))
	got := loomFails(t, "artifact", "edit", id+"/plan.md", "-m", secondEditWhy)
	mustContain(t, "the error", got, "run writes its own artifacts")
	mustStartNoEditor(t, log)
	listOf(t, id+"/plan.md", 1)
}

// projectArtifactLine returns the line of loom artifact list that names a
// project artifact.
func projectArtifactLine(t *testing.T, list, name string) string {
	t.Helper()
	for line := range strings.SplitSeq(list, "\n") {
		if slices.Contains(strings.Fields(line), name) {
			return line
		}
	}
	t.Fatalf("loom artifact list does not name %s:\n%s", name, list)
	return ""
}

// Scenario: The project artifacts are listed. lessons has two revisions and
// style-guide one, and the run has returned plan.md.
func TestArtifactListPrintsTheProjectArtifacts(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	firstRevision(t)
	setEditor(t, appends(t, addedLesson))
	loom(t, "artifact", "edit", "lessons", "-m", secondEditWhy)
	setEditor(t, saves(t, "# Style\n\nShort sentences.\n"))
	loom(t, "artifact", "edit", "style-guide", "-m", "The first style guide.")

	list := loom(t, "artifact", "list")
	for _, c := range []struct{ name, newest string }{{"lessons", "2"}, {"style-guide", "1"}} {
		line := projectArtifactLine(t, list, c.name)
		if !slices.Contains(strings.Fields(line), c.newest) {
			t.Errorf("%s: want its newest revision %s: %q", c.name, c.newest, line)
		}
	}
	if strings.Contains(list, id) || strings.Contains(list, "plan.md") {
		t.Errorf("loom artifact list prints an artifact of the run %s:\n%s", id, list)
	}
}

// Scenario: A store with no project artifact prints none. The store holds
// the artifacts of a run.
func TestArtifactListWithNoProjectArtifactSaysThereIsNone(t *testing.T) {
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	list := loom(t, "artifact", "list")
	if !strings.Contains(strings.ToLower(list), "no project artifact") {
		t.Errorf("loom artifact list does not say that there is no project artifact:\n%s", list)
	}
	if strings.Contains(list, id) {
		t.Errorf("loom artifact list prints an artifact of the run %s:\n%s", id, list)
	}
}

// The Done when line of the slice: an editor that writes a text makes
// revision 1 of a new name, an editor that changes it adds revision 2 with
// the given why, an editor that changes nothing adds none, and loom
// artifact list prints the project artifact.
func TestArtifactEditMakesTheRevisionsOfAProjectArtifact(t *testing.T) {
	projectEnv(t)
	setEditor(t, saves(t, firstLessons))
	loom(t, "artifact", "edit", "lessons", "-m", firstEditWhy)
	mustContain(t, "revision 1", listOf(t, "lessons", 1)[0], firstEditWhy)

	setEditor(t, saves(t, secondLessons))
	loom(t, "artifact", "edit", "lessons", "-m", secondEditWhy)
	mustContain(t, "revision 2", listOf(t, "lessons", 2)[1], "person", secondEditWhy)

	setEditor(t, keeps)
	loom(t, "artifact", "edit", "lessons", "-m", "Nothing to change.")
	listOf(t, "lessons", 2)

	line := projectArtifactLine(t, loom(t, "artifact", "list"), "lessons")
	if !slices.Contains(strings.Fields(line), "2") {
		t.Errorf("lessons: want its newest revision 2: %q", line)
	}
}
