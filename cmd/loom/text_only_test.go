package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The command tests of slice S7 of the change artifact-model: a run reads
// only text from a project artifact. A start that names a project artifact
// whose chosen revision is not text in UTF-8 is refused, and loom artifact
// edit refuses a project artifact whose newest revision that counts is not
// text. Each test runs the command entry with the stand-in for dagger, a
// real store and real files in a temporary LOOM_HOME. A command that run
// refuses exits 1 in main.

// textInUTF8 is text in UTF-8 with letters outside ASCII, so it is the last
// content that is still in the rule.
const textInUTF8 = "Lärdomar: källan först ✓\n"

// cutUTF8 is the same text with its last letter cut in the middle of its
// bytes, so it is the first content that is out of the rule: no text in
// UTF-8.
var cutUTF8 = []byte("Lärdomar: källan först \xe2\x9c")

// addFile adds the next revision of a project artifact by a person, from a
// file of this content in a folder of its own, with loom artifact add.
func addFile(t *testing.T, name, file string, content []byte, why string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), file)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	loom(t, "artifact", "add", name, path, "-m", why)
}

// textThenNot makes revision 1 of team-lessons text, by an edit of a
// person, and revision 2 a file that is not text, by an add.
func textThenNot(t *testing.T) {
	t.Helper()
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	addFile(t, "team-lessons", "lessons.bin", notText, "A file that is not text.")
	listOf(t, "team-lessons", 2)
}

// runIDs returns the id of each run that loom status lists, in its order.
func runIDs(t *testing.T) []string {
	t.Helper()
	var ids []string
	for line := range strings.SplitSeq(loom(t, "status"), "\n") {
		if strings.HasPrefix(line, "r-") {
			ids = append(ids, strings.Fields(line)[0])
		}
	}
	return ids
}

// textStartRefused runs a start that the command must refuse, checks that the
// list of the runs is the same before and after, and returns the error
// text. One run is started first, so the list is not empty.
func textStartRefused(t *testing.T, args ...string) string {
	t.Helper()
	startRun(t, "stub", "why is the grass green?")
	before := runIDs(t)
	got := loomFails(t, append([]string{"start"}, args...)...)
	if after := runIDs(t); !reflect.DeepEqual(after, before) {
		t.Errorf("the refused start changed the list of the runs from %v to %v", before, after)
	}
	return got
}

// mustNameTextRefusal checks that the error of a refused start names
// team-lessons and this revision, and says that a step reads only text.
func mustNameTextRefusal(t *testing.T, got, revision string) {
	t.Helper()
	mustContain(t, "the error", got, "team-lessons", "text")
	rest := strings.ReplaceAll(got, "team-lessons", "")
	if !regexp.MustCompile(`(^|\D)` + revision + `(\D|$)`).MatchString(rest) {
		t.Errorf("the error does not name revision %s:\n%s", revision, got)
	}
}

func TestTextOnlyStartOnANewestRevisionThatIsNotTextIsRefused(t *testing.T) {
	// Scenario: A start on a file that is not text is refused
	// Fails when: a start with --memory recall=team-lessons, whose newest revision 2 is not text, starts a run, or its error does not name team-lessons, revision 2 and text
	memoryEnv(t)
	textThenNot(t)
	got := textStartRefused(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameTextRefusal(t, got, "2")
}

func TestTextOnlyStartOnANamedRevisionThatIsNotTextIsRefused(t *testing.T) {
	// Scenario: A start on a file that is not text is refused
	// Fails when: a start with --memory recall=team-lessons@2, a revision that is not text, starts a run, or its error does not name team-lessons, revision 2 and text
	memoryEnv(t)
	textThenNot(t)
	got := textStartRefused(t, "stub", "--memory", "recall=team-lessons@2", "why is the sky blue?")
	mustNameTextRefusal(t, got, "2")
}

func TestTextOnlyStartRefusesAFileThatEndsInTheMiddleOfALetter(t *testing.T) {
	// Scenario: A start on a file that is not text is refused
	// Fails when: a start on a revision whose last letter is cut in the middle of its UTF-8 bytes starts a run, so the check reads less than the whole content
	memoryEnv(t)
	addFile(t, "team-lessons", "lessons.md", cutUTF8, "Lessons with a cut letter.")
	got := textStartRefused(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameTextRefusal(t, got, "1")
}

func TestTextOnlyStartOnAnEarlierTextRevisionWorks(t *testing.T) {
	// Scenario: A start on an earlier text revision works
	// Fails when: a start with --memory recall=team-lessons@1, where revision 1 is text and revision 2 is not, is refused, or the run holds another revision than 1
	memoryEnv(t)
	textThenNot(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}

func TestTextOnlyStartOnTextOutsideASCIIWorks(t *testing.T) {
	// Scenario: A start on an earlier text revision works
	// Fails when: a start on a revision of text in UTF-8 with letters outside ASCII, added from a file whose ending is no text ending, is refused, or the step does not get that text
	workflow := memoryEnv(t)
	addFile(t, "team-lessons", "lessons.png", []byte(textInUTF8), "Lessons outside ASCII.")
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "1", digestOf(textInUTF8))
	loom(t, "serve", "--drain")
	recall := keptMemory(t, workflow, "scope")
	if recall["content"] != textInUTF8 {
		t.Errorf("the step got the content %q, want %q", recall["content"], textInUTF8)
	}
}

func TestTextOnlyEditOfANewestRevisionThatIsNotTextIsRefused(t *testing.T) {
	// Scenario: The editor refuses a file that is not text
	// Fails when: loom artifact edit team-lessons -m "A fix." on a newest revision that is not text succeeds, starts an editor, adds a revision, or its error does not say that the revision is not text
	projectEnv(t)
	textThenNot(t)
	log := setEditor(t, saves(t, firstTeamLessons))
	got := loomFails(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
	mustContain(t, "the error", got, "not text")
	mustStartNoEditor(t, log)
	listOf(t, "team-lessons", 2)
}

func TestTextOnlyEditRefusesAFileThatEndsInTheMiddleOfALetter(t *testing.T) {
	// Scenario: The editor refuses a file that is not text
	// Fails when: loom artifact edit on a newest revision whose last letter is cut in the middle of its UTF-8 bytes starts an editor
	projectEnv(t)
	addFile(t, "team-lessons", "lessons.md", cutUTF8, "Lessons with a cut letter.")
	log := setEditor(t, saves(t, firstTeamLessons))
	got := loomFails(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
	mustContain(t, "the error", got, "not text")
	mustStartNoEditor(t, log)
	listOf(t, "team-lessons", 1)
}

func TestTextOnlyEditOfTextOutsideASCIIStartsTheEditor(t *testing.T) {
	// Scenario: The editor refuses a file that is not text
	// Fails when: loom artifact edit on a newest revision of text in UTF-8 with letters outside ASCII is refused, or adds no revision when the editor changes the file
	projectEnv(t)
	addFile(t, "team-lessons", "lessons.png", []byte(textInUTF8), "Lessons outside ASCII.")
	log := setEditor(t, appends(t, addedLesson))
	loom(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
	if starts := startsOf(t, log); len(starts) != 1 {
		t.Errorf("the editor was started %d times, want once", len(starts))
	}
	listOf(t, "team-lessons", 2)
	if got := loom(t, "artifact", "show", "team-lessons@2"); got != textInUTF8+addedLesson {
		t.Errorf("revision 2 is %q, want %q", got, textInUTF8+addedLesson)
	}
}
