package main

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The command tests of slice S3 of the change artifact-model: the rules of
// a fact and of an add, the media type of an add, the add that changes
// nothing, and the revision argument of loom artifact facts. Each test runs
// the command entry with a real store and real files in a temporary
// LOOM_HOME. A command that run refuses exits 1 in main.

const otherNotes = "# Notes\n\nThe sky is red at dusk because the light crosses more air.\n"

// workFile writes this content to a file of this name in the working
// folder of the test, and returns the path as a person types it, ./<name>.
// The test makes the working folder first with workDir.
func workFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	if err := os.WriteFile(name, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return "./" + name
}

// workDir makes a fresh folder the working folder of the test.
func workDir(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

// revisionCount returns the number of revisions that loom artifact list
// shows for a name, and 0 when the list refuses the name because it has no
// revision.
func revisionCount(t *testing.T, name string) int {
	t.Helper()
	out, err := loomResult("artifact", "list", name)
	if err != nil {
		if strings.Contains(err.Error(), "no revision") {
			return 0
		}
		t.Fatalf("loom artifact list %s: %v", name, err)
	}
	return len(revisionLines(out))
}

// addRefused runs loom artifact add with these arguments, which the command
// must refuse, checks that the artifact still has the revisions it had, and
// returns the error text.
func addRefused(t *testing.T, name string, args ...string) string {
	t.Helper()
	before := revisionCount(t, name)
	got := loomFails(t, append([]string{"artifact", "add"}, args...)...)
	if after := revisionCount(t, name); after != before {
		t.Errorf("the refused add changed the revisions of %s from %d to %d", name, before, after)
	}
	return got
}

func TestArtifactFactsOfAnEarlierRevisionStay(t *testing.T) {
	// Scenario: A fact of an earlier revision stays
	// Fails when: loom artifact facts notes@1 fails, shows another revision than 1, or shows the value of source that revision 2 set
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source=feed")
	loom(t, "artifact", "add", "notes", workFile(t, "other.md", []byte(otherNotes)), "-m", "Other notes.", "--fact", "source=mail")
	lines := factsLines(t, "notes@1")
	if lines[1] != (factLine{"revision", "1"}) {
		t.Errorf("loom artifact facts notes@1 shows %v, want revision 1", lines[1])
	}
	if got := factsOf(lines)["source"]; got != "feed" {
		t.Errorf("the fact source of notes@1 is %q, want feed", got)
	}
}

func TestArtifactAddRefusesAFactNameThatBreaksTheRule(t *testing.T) {
	// Scenario: A fact name that breaks the rule is refused
	// Fails when: the add with --fact Source=feed succeeds, adds a revision, or its error does not name Source
	projectEnv(t)
	got := addRefused(t, "notes", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "Source=feed")
	mustContain(t, "the error", got, "Source")
}

func TestArtifactAddRefusesAFactNameOfTheKernel(t *testing.T) {
	// Scenario: A fact name of the kernel is refused
	// Fails when: the add with --fact loom.maker=me succeeds, adds a revision, or its error does not say that names that start with loom. belong to the kernel
	projectEnv(t)
	got := addRefused(t, "notes", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "loom.maker=me")
	mustContain(t, "the error", got, "loom.", "kernel")
}

func TestArtifactAddRefusesAFactWithAnEmptyValue(t *testing.T) {
	// Scenario: A fact with an empty value is refused
	// Fails when: the add with --fact source= succeeds, adds a revision, or its error does not name source
	projectEnv(t)
	got := addRefused(t, "notes", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source=")
	mustContain(t, "the error", got, "source")
}

func TestArtifactAddRefusesAFactValueOfTwoLines(t *testing.T) {
	// Scenario: A fact value of two lines is refused
	// Fails when: the add with a fact value that holds a line break succeeds, adds a revision, or its error does not name the fact
	projectEnv(t)
	got := addRefused(t, "notes", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source=feed\nmail")
	mustContain(t, "the error", got, "source")
}

func TestArtifactAddRefusesAFactValueThatIsTooLong(t *testing.T) {
	// Scenario: A fact value that is too long is refused
	// Fails when: the add with a fact value of 1001 characters succeeds, adds a revision, or its error does not name the fact
	projectEnv(t)
	got := addRefused(t, "notes", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source="+strings.Repeat("a", 1001))
	mustContain(t, "the error", got, "source")
}

func TestArtifactSecondAddIsRevision2(t *testing.T) {
	// Scenario: A second add is revision 2
	// Fails when: the second add of other content prints anything other than loom:notes@2, or show notes@1 no longer prints the first content
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	if got := strings.TrimSpace(loom(t, "artifact", "add", "notes", workFile(t, "other.md", []byte(otherNotes)), "-m", "Other notes.")); got != "loom:notes@2" {
		t.Errorf("the second add printed %q, want %q", got, "loom:notes@2")
	}
	if got := loom(t, "artifact", "show", "notes@1"); got != addedNotes {
		t.Errorf("loom artifact show notes@1 printed %q, want %q", got, addedNotes)
	}
}

func TestArtifactAddedRevisionIsACopy(t *testing.T) {
	// Scenario: The revision is a copy
	// Fails when: a change of the file on the disk after the add changes what loom artifact show prints
	projectEnv(t)
	path := notesFile(t)
	loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy)
	if err := os.WriteFile(path, []byte(otherNotes), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loom(t, "artifact", "show", "notes"); got != addedNotes {
		t.Errorf("loom artifact show notes printed %q after the file changed, want the content at the add %q", got, addedNotes)
	}
}

// notText is no text in UTF-8: it holds bytes that UTF-8 never uses, a zero
// byte and a lone continuation byte.
var notText = []byte{0x89, 'P', 'N', 'G', 0x00, 0xff, 0xfe, 0x80, 0x0d, 0x0a, 0xc3}

func TestArtifactAddOfAFileThatIsNotText(t *testing.T) {
	// Scenario: A file that is not text is added
	// Fails when: the add of bytes that are no UTF-8 fails or adds no revision, or loom artifact show writes other bytes than the file held
	projectEnv(t)
	workDir(t)
	if got := strings.TrimSpace(loom(t, "artifact", "add", "blob", workFile(t, "blob.bin", notText), "-m", "A file that is not text.")); got != "loom:blob@1" {
		t.Errorf("the add printed %q, want %q", got, "loom:blob@1")
	}
	if got := loom(t, "artifact", "show", "blob"); !bytes.Equal([]byte(got), notText) {
		t.Errorf("loom artifact show blob wrote % x, want % x", got, notText)
	}
}

// mediaTypeOf returns the fact loom.media_type of the newest revision of a
// name.
func mediaTypeOf(t *testing.T, name string) string {
	t.Helper()
	return factsOf(factsLines(t, name))["loom.media_type"]
}

func TestArtifactAddTakesTheMediaTypeFromTheEnding(t *testing.T) {
	// Scenario: The media type comes from the ending
	// Fails when: the add of advisory.json with no --media-type gives another media type than application/json
	projectEnv(t)
	workDir(t)
	loom(t, "artifact", "add", "advisory", workFile(t, "advisory.json", []byte(`{"id": "CVE-2026-0001"}`+"\n")), "-m", "The advisory.")
	if got := mediaTypeOf(t, "advisory"); got != "application/json" {
		t.Errorf("loom.media_type is %q, want application/json", got)
	}
}

func TestArtifactAddGivesEachKnownEndingItsMediaType(t *testing.T) {
	// Scenario: Each known ending has its media type
	// Fails when: an add with one of the known endings and no --media-type gives another media type than the one the spec lists for it
	projectEnv(t)
	workDir(t)
	for _, c := range []struct{ ending, mediaType string }{
		{"md", "text/markdown"},
		{"txt", "text/plain; charset=utf-8"},
		{"json", "application/json"},
		{"html", "text/html"},
		{"csv", "text/csv"},
		{"yaml", "application/yaml"},
		{"yml", "application/yaml"},
		{"pdf", "application/pdf"},
		{"png", "image/png"},
		{"jpg", "image/jpeg"},
		{"jpeg", "image/jpeg"},
		{"gif", "image/gif"},
		{"webp", "image/webp"},
		{"svg", "image/svg+xml"},
		{"mp4", "video/mp4"},
		{"webm", "video/webm"},
		{"mov", "video/quicktime"},
		{"mp3", "audio/mpeg"},
		{"m4a", "audio/mp4"},
		{"wav", "audio/wav"},
		{"ogg", "audio/ogg"},
		{"flac", "audio/flac"},
	} {
		t.Run(c.ending, func(t *testing.T) {
			name := "file-" + c.ending
			loom(t, "artifact", "add", name, workFile(t, "file."+c.ending, []byte("content of "+c.ending+"\n")), "-m", "A file that ends in "+c.ending+".")
			if got := mediaTypeOf(t, name); got != c.mediaType {
				t.Errorf("the media type of a file that ends in .%s is %q, want %q", c.ending, got, c.mediaType)
			}
		})
	}
}

func TestArtifactAddReadsTheEndingWithNoRegardToCase(t *testing.T) {
	// Scenario: An ending in capital letters has the same media type
	// Fails when: an add of NOTES.MD or Advisory.JsOn with no --media-type gives another media type than the ending in small letters gives, or an add of DATA.ZZZ9 gives another media type than application/octet-stream
	projectEnv(t)
	workDir(t)
	for _, c := range []struct{ name, file, mediaType string }{
		{"notes", "NOTES.MD", "text/markdown"},
		{"advisory", "Advisory.JsOn", "application/json"},
		{"data", "DATA.ZZZ9", "application/octet-stream"},
	} {
		t.Run(c.file, func(t *testing.T) {
			loom(t, "artifact", "add", c.name, workFile(t, c.file, []byte("content of "+c.file+"\n")), "-m", "A file named "+c.file+".")
			if got := mediaTypeOf(t, c.name); got != c.mediaType {
				t.Errorf("the media type of %s is %q, want %q", c.file, got, c.mediaType)
			}
		})
	}
}

func TestArtifactAddTakesTheMediaTypeFromTheOption(t *testing.T) {
	// Scenario: The media type comes from the option
	// Fails when: the add with --media-type text/markdown fails, or gives another media type, such as the one of the ending .json
	projectEnv(t)
	workDir(t)
	loom(t, "artifact", "add", "advisory", workFile(t, "advisory.json", []byte("# Advisory\n")), "-m", "The advisory.", "--media-type", "text/markdown")
	if got := mediaTypeOf(t, "advisory"); got != "text/markdown" {
		t.Errorf("loom.media_type is %q, want text/markdown", got)
	}
}

func TestArtifactAddGivesAnUnknownEndingTheGeneralMediaType(t *testing.T) {
	// Scenario: An unknown ending gives the general media type
	// Fails when: the add of data.zzz9 with no --media-type gives another media type than application/octet-stream
	projectEnv(t)
	workDir(t)
	loom(t, "artifact", "add", "data", workFile(t, "data.zzz9", []byte("some data\n")), "-m", "Some data.")
	if got := mediaTypeOf(t, "data"); got != "application/octet-stream" {
		t.Errorf("loom.media_type is %q, want application/octet-stream", got)
	}
}

func TestArtifactAddRefusesAnAddWithNoWhy(t *testing.T) {
	// Scenario: An add with no why is refused
	// Fails when: an add with no -m, or with an empty -m, succeeds, adds a revision, or its error does not ask for the why
	projectEnv(t)
	path := notesFile(t)
	mustContain(t, "the error with no -m", addRefused(t, "notes", "notes", path), "why")
	mustContain(t, "the error with an empty -m", addRefused(t, "notes", "notes", path, "-m", ""), "why")
}

func TestArtifactAddRefusesTheNameOfAnArtifactOfARun(t *testing.T) {
	// Scenario: The name of an artifact of a run is refused
	// Fails when: the add to <run>/report.md of a run that exists succeeds, adds a revision, or its error does not say that a run writes its own artifacts
	revisionsEnv(t, map[string]string{"scope.json": plan(firstPlan, firstWhy)})
	id := startToGate(t)
	workDir(t)
	path := workFile(t, "report.md", []byte("# A fixed report\n"))
	got := addRefused(t, id+"/report.md", id+"/report.md", path, "-m", "A fix.")
	mustContain(t, "the error", got, "run writes its own artifacts")
}

func TestArtifactAddRefusesAMissingFile(t *testing.T) {
	// Scenario: A missing file is refused
	// Fails when: the add of a file that does not exist succeeds, adds a revision, or its error does not name the path
	projectEnv(t)
	workDir(t)
	got := addRefused(t, "notes", "notes", "./missing.md", "-m", addedNotesWhy)
	mustContain(t, "the error", got, "missing.md")
}

func TestArtifactAddRefusesAFolder(t *testing.T) {
	// Scenario: A folder is refused
	// Fails when: the add of a folder succeeds, adds a revision, or its error does not say that the path is a folder
	projectEnv(t)
	workDir(t)
	if err := os.Mkdir("notes", 0o755); err != nil {
		t.Fatal(err)
	}
	got := addRefused(t, "notes", "notes", "./notes", "-m", addedNotesWhy)
	mustContain(t, "the error", got, "folder")
}

func TestArtifactAddRefusesAnEmptyFile(t *testing.T) {
	// Scenario: An empty file is refused
	// Fails when: the add of a file with no content succeeds, adds a revision, or its error does not say that the file is empty
	projectEnv(t)
	workDir(t)
	got := addRefused(t, "notes", "notes", workFile(t, "empty.md", nil), "-m", addedNotesWhy)
	mustContain(t, "the error", got, "empty")
}

func TestArtifactAddRefusesAFactWithNoEqualsSign(t *testing.T) {
	// Scenario: A fact with no equals sign is refused
	// Fails when: the add with --fact source succeeds, adds a revision, or its error does not show that a fact is written as a name, an equals sign and a value
	projectEnv(t)
	got := addRefused(t, "notes", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source")
	if !strings.Contains(got, "<name>=<value>") && !strings.Contains(got, "equals sign") {
		t.Errorf("the error does not say that a fact is written as a name, an equals sign and a value:\n%s", got)
	}
}

func TestArtifactAddRefusesAFactThatIsGivenTwice(t *testing.T) {
	// Scenario: A fact that is given twice is refused
	// Fails when: the add with the fact source given twice succeeds, with two values or with the same value, adds a revision, or its error does not name source
	projectEnv(t)
	path := notesFile(t)
	for _, second := range []string{"source=mail", "source=feed"} {
		got := addRefused(t, "notes", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed", "--fact", second)
		mustContain(t, "the error", got, "source")
	}
}

func TestArtifactAddThatChangesNothingAddsNoRevision(t *testing.T) {
	// Scenario: An add that changes nothing adds no revision
	// Fails when: a second add of the same file with the same media type and the same facts fails, adds a revision, or does not say that nothing changed
	projectEnv(t)
	path := notesFile(t)
	loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed")
	got := loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed")
	mustContain(t, "the output of the second add", got, "nothing changed")
	listOf(t, "notes", 1)
}

func TestArtifactAddThatChangesOnlyTheWhyAddsNoRevision(t *testing.T) {
	// Scenario: An add that changes nothing adds no revision
	// Fails when: a second add of the same file with the same media type and the same facts adds a revision because its why differs
	projectEnv(t)
	path := notesFile(t)
	loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy)
	got := loom(t, "artifact", "add", "notes", path, "-m", "Another why.")
	mustContain(t, "the output of the second add", got, "nothing changed")
	listOf(t, "notes", 1)
}

func TestArtifactAddOfTheSameContentWithAnotherMediaTypeIsANewRevision(t *testing.T) {
	// Scenario: An add that changes nothing adds no revision
	// Fails when: a second add of the same file with the same facts and another media type adds no revision
	projectEnv(t)
	path := notesFile(t)
	loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy)
	if got := strings.TrimSpace(loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--media-type", "text/plain")); got != "loom:notes@2" {
		t.Errorf("the add with another media type printed %q, want %q", got, "loom:notes@2")
	}
	listOf(t, "notes", 2)
}

func TestArtifactAddOfTheSameContentWithAnotherFactIsANewRevision(t *testing.T) {
	// Scenario: The same content with another fact is a new revision
	// Fails when: the add of the same file with one more fact adds no revision, the two revisions have other digests, or revision 1 shows the new fact
	projectEnv(t)
	path := notesFile(t)
	loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed")
	loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed", "--fact", "year=2026")
	lines := listOf(t, "notes", 2)
	if first, second := strings.Fields(lines[0])[3], strings.Fields(lines[1])[3]; first != digestOf(addedNotes) || second != digestOf(addedNotes) {
		t.Errorf("the digests of the revisions are %s and %s, want %s for both", first, second, digestOf(addedNotes))
	}
	if got, ok := factsOf(factsLines(t, "notes@1"))["year"]; ok {
		t.Errorf("revision 1 shows the fact year with the value %q, want no such fact", got)
	}
	if got := factsOf(factsLines(t, "notes@2"))["year"]; got != "2026" {
		t.Errorf("revision 2 shows the fact year with the value %q, want 2026", got)
	}
}

func TestArtifactFactsShowsTheNewestRevision(t *testing.T) {
	// Scenario: The facts of the newest revision
	// Fails when: loom artifact facts with no revision shows another number than 2, or the facts of revision 1
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source=feed")
	loom(t, "artifact", "add", "notes", workFile(t, "other.md", []byte(otherNotes)), "-m", "Other notes.", "--fact", "source=mail")
	lines := factsLines(t, "notes")
	if lines[1] != (factLine{"revision", "2"}) {
		t.Errorf("loom artifact facts notes shows %v, want revision 2", lines[1])
	}
	facts := factsOf(lines)
	if facts["source"] != "mail" || facts["loom.why"] != "Other notes." || facts["loom.digest"] != digestOf(otherNotes) {
		t.Errorf("loom artifact facts notes shows %v, want the facts of revision 2", facts)
	}
}

func TestArtifactFactsRefusesAnArtifactWithNoRevision(t *testing.T) {
	// Scenario: An artifact with no revision is refused
	// Fails when: loom artifact facts nothing succeeds, or its error does not say that the artifact has no revision
	projectEnv(t)
	got := loomFails(t, "artifact", "facts", "nothing")
	mustContain(t, "the error", got, "nothing", "no revision")
}

func TestArtifactFactsRefusesARevisionThatDoesNotExist(t *testing.T) {
	// Scenario: A revision that does not exist is refused
	// Fails when: loom artifact facts notes@4 of an artifact with one revision succeeds, or its error does not name the newest revision 1
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	got := loomFails(t, "artifact", "facts", "notes@4")
	if !regexp.MustCompile(`newest\D*\b1\b`).MatchString(got) {
		t.Errorf("the error does not name the newest revision 1:\n%s", got)
	}
}

func TestArtifactListOfRevisionsShowsNoFact(t *testing.T) {
	// Scenario: The list of revisions prints what it printed before
	// Fails when: loom artifact list of a revision with facts prints another header, leaves out the number, the time, the maker, the digest or the why, or prints a fact
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy, "--fact", "source=feedvalue")
	list := loom(t, "artifact", "list", "notes")
	lines := strings.Split(strings.TrimRight(list, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("loom artifact list notes printed %d lines, want a header and one revision:\n%s", len(lines), list)
	}
	if got := strings.Join(strings.Fields(lines[0]), " "); got != "REVISION TIME MAKER DIGEST WHY" {
		t.Errorf("the header is %q, want %q", got, "REVISION TIME MAKER DIGEST WHY")
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 5 || fields[0] != "1" || !timeOfRevision.MatchString(fields[1]) || fields[2] != "person" ||
		fields[3] != digestOf(addedNotes) || strings.Join(fields[4:], " ") != addedNotesWhy {
		t.Errorf("the line of revision 1 is %q, want 1, a time, person, %s and %q", lines[1], digestOf(addedNotes), addedNotesWhy)
	}
	if strings.Contains(list, "source") || strings.Contains(list, "feedvalue") {
		t.Errorf("loom artifact list notes prints a fact:\n%s", list)
	}
}
