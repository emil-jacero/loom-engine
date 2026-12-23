package main

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The command tests of slice S6 of the change outside-kinds for a start and
// an edit: both refuse a pointer, and take a capture as a local file. Each
// test runs the command entry with the stand-in for dagger and a real store
// in a temporary LOOM_HOME. The pointers name places that do not exist, so a
// command that asks a place fails.

// The content ids of the pointers are invented.
const (
	pointedCommit   = "c0ffee00aa11bb22cc33dd44ee55ff6677889900"
	pointedManifest = "sha256:feedface00112233445566778899aabbccddeeff00112233445566778899aabb"
	gitPointerWhy   = "The lessons of the tool."
	ociPointerWhy   = "The lessons of the chart."
)

// gitPointer is a revision of team-lessons that is a git commit.
func gitPointer() kernel.Revision {
	const place = "file:///no/such/place/tool.git"
	return kernel.Revision{Artifact: "team-lessons", Digest: pointedCommit, MediaType: "text/x-git-commit", Why: gitPointerWhy,
		StorageKind: "git", Place: place, Source: "git+file:///no/such/place/tool.git@main"}
}

// ociPointer is a revision of team-lessons that is an OCI artifact.
func ociPointer() kernel.Revision {
	const place = "registry.invalid/charts/app"
	return kernel.Revision{Artifact: "team-lessons", Digest: pointedManifest, MediaType: "application/vnd.oci.image.manifest.v1+json", Why: ociPointerWhy,
		StorageKind: "oci", Place: place, Source: "oci://" + place + ":1.2"}
}

// point adds a pointer as the next revision of its artifact by a person. It
// writes to the store that loom uses, because loom artifact add reads the
// place of a pointer, and these places do not exist.
func point(t *testing.T, v kernel.Revision) {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.AddPersonRevision(v); err != nil {
		t.Fatal(err)
	}
}

// firstThenPointer makes revision 1 of team-lessons text, by an edit of a
// person, and revision 2 a pointer.
func firstThenPointer(t *testing.T, pointer kernel.Revision) {
	t.Helper()
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	point(t, pointer)
	listOf(t, "team-lessons", 2)
}

// mustNameThePointer checks that an error names team-lessons and this
// revision, and says that it is a pointer. The number must stand apart from
// the content id.
func mustNameThePointer(t *testing.T, got, revision string) {
	t.Helper()
	mustContain(t, "the error", got, "team-lessons", "pointer")
	rest := strings.NewReplacer(pointedCommit, "", pointedManifest, "").Replace(got)
	if !regexp.MustCompile(`(^|\D)` + revision + `(\D|$)`).MatchString(rest) {
		t.Errorf("the error does not name revision %s:\n%s", revision, got)
	}
}

// mustRefuseAPointer checks the error of a start: it names the pointer, and
// says that a step cannot read it.
func mustRefuseAPointer(t *testing.T, got, revision string) {
	t.Helper()
	mustNameThePointer(t, got, revision)
	mustContain(t, "the error", got, "step")
}

// draftAboveAPointer makes revision 1 of team-lessons text, revision 2 a git
// commit, and revision 3 a draft of a run that took in revision 1 and waits
// at its gate. It returns the id of that run.
func draftAboveAPointer(t *testing.T) string {
	t.Helper()
	writesEnv(t, throughMemory("recall"))
	firstThenPointer(t, gitPointer())
	id := atGate(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	listOf(t, "team-lessons", 3)
	return id
}

func TestStartOnANewestRevisionThatIsAPointerIsRefused(t *testing.T) {
	// Scenario: A start on a pointer is refused
	// Done when: a start on a pointer exits 1 and says that it is a pointer
	// Fails when: a start with --memory recall=team-lessons, whose newest revision 2 is a git commit or an OCI artifact, creates a run, or its error does not name team-lessons and revision 2 or does not say that a step cannot read a pointer
	for name, pointer := range map[string]kernel.Revision{"git": gitPointer(), "oci": ociPointer()} {
		t.Run(name, func(t *testing.T) {
			memoryEnv(t)
			firstThenPointer(t, pointer)
			got := textStartRefused(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
			mustRefuseAPointer(t, got, "2")
		})
	}
}

func TestStartOnANamedOlderPointerIsRefused(t *testing.T) {
	// Scenario: A start on a pointer is refused
	// Fails when: a start with --memory recall=team-lessons@2, where revision 2 is a git commit and the newest revision 3 is text, creates a run, or its error does not name revision 2 as a pointer, as when the start looks at the newest revision and not at the chosen one
	memoryEnv(t)
	firstThenPointer(t, gitPointer())
	addFile(t, "team-lessons", "lessons.json", []byte(thirdTeamLessons), "Back to a file.")
	got := textStartRefused(t, "stub", "--memory", "recall=team-lessons@2", "why is the sky blue?")
	mustRefuseAPointer(t, got, "2")
}

func TestStartOnAPointerBelowADraftIsRefused(t *testing.T) {
	// Scenario: A start on a pointer is refused
	// Fails when: a start with --memory recall=team-lessons creates a run or does not name revision 2 as a pointer, where revision 2, the newest that counts, is a git commit and revision 3 is the draft of a run that waits, as when the start looks at the newest revision of all
	draftAboveAPointer(t)
	got := textStartRefused(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustRefuseAPointer(t, got, "2")
}

func TestStartOnAPointerThroughAMemoryWithWriteIsRefused(t *testing.T) {
	// Scenario: A start on a pointer is refused
	// Fails when: a start of a workflow that reads a snapshot takes a name whose only revision is a git commit through a memory with write, as when the pointer reads as a name with no revision, or the error does not name revision 1 as a pointer
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	point(t, gitPointer())
	got := loomFails(t, "start", learnModule, "--memory", "lessons=team-lessons", "deep-research")
	mustRefuseAPointer(t, got, "1")
	mustListNoMoreRuns(t, 1)
}

func TestViewRefusesAStartOnAPointerAsLoomStartDoes(t *testing.T) {
	// Scenario: A start on a pointer is refused
	// Fails when: POST /api/runs of loom view with a memory whose chosen revision is a git commit creates a run, answers another status than 400, or answers a message that does not name revision 2 of team-lessons as a pointer
	memoryEnv(t)
	firstThenPointer(t, gitPointer())
	startView(t)
	for _, value := range []string{"recall=team-lessons", "recall=team-lessons@2"} {
		status, got := postStart(t, `{"workflow": "stub", "question": "why is the sky blue?", "memory": ["`+value+`"]}`)
		if status != http.StatusBadRequest {
			t.Errorf("POST /api/runs with the memory %s: status %d, want 400: %s", value, status, got)
		}
		mustRefuseAPointer(t, got, "2")
	}
	mustCreateNoRun(t)
}

func TestStartOnAFileBesideAPointerWorks(t *testing.T) {
	// Scenario: A start on a pointer is refused
	// Guard: a start on a text revision works before the change too.
	// Fails when: a start on a chosen revision that is text is refused because another revision of team-lessons, a newer or an older one, is a pointer
	memoryEnv(t)
	firstThenPointer(t, gitPointer())
	byNumber := startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, byNumber, "team-lessons"), "1", firstTeamLessonsDigest)

	addFile(t, "team-lessons", "lessons.json", []byte(thirdTeamLessons), "Back to a file.")
	newest := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, newest, "team-lessons"), "3", digestOf(thirdTeamLessons))
}

func TestStartOnACaptureThatIsTextWorks(t *testing.T) {
	// Scenario: A start on a capture that is text works
	// Guard: a capture is stored as a file, which a start takes before the change too.
	// Fails when: a start whose chosen revision is a capture of text is refused as a pointer, or the step does not get the content of the capture, also after the web page is gone
	s := startSite(t)
	s.put("/lessons.md", webPage{mediaType: "text/markdown", content: textInUTF8})
	workflow := memoryEnv(t)
	loom(t, "artifact", "add", "team-lessons", s.URL+"/lessons.md", "-m", "The lessons of the site.")
	s.stop()
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "1", digestOf(textInUTF8))
	loom(t, "serve", "--drain")
	want := map[string]any{"artifact": "team-lessons", "revision": 1.0, "digest": digestOf(textInUTF8), "content": textInUTF8}
	if got := keptMemory(t, workflow, "scope"); !reflect.DeepEqual(got, want) {
		t.Errorf("the memory recall of the step is\n%v\nwant\n%v", got, want)
	}
}

func TestStartOnACaptureThatIsNotTextIsRefused(t *testing.T) {
	// Scenario: A start on a capture that is text works
	// Guard: a start refuses a file that is not text before the change too.
	// Fails when: a start on a capture whose bytes are not text in UTF-8 creates a run, or is refused as a pointer and not as a content that is not text
	s := startSite(t)
	memoryEnv(t)
	loom(t, "artifact", "add", "team-lessons", s.URL+"/advisory.html", "-m", "A page that is not text in UTF-8.")
	got := textStartRefused(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameTextRefusal(t, got, "1")
	if strings.Contains(got, "pointer") {
		t.Errorf("the error calls a capture a pointer:\n%s", got)
	}
}

func TestArtifactEditOfAPointerIsRefused(t *testing.T) {
	// Scenario: The editor refuses a pointer
	// Done when: an edit on a pointer exits 1 and says that it is a pointer
	// Fails when: loom artifact edit team-lessons -m "A fix." on a newest revision 2 that is a git commit or an OCI artifact succeeds, starts an editor, adds a revision, or its error does not say that revision 2 is a pointer
	for name, pointer := range map[string]kernel.Revision{"git": gitPointer(), "oci": ociPointer()} {
		t.Run(name, func(t *testing.T) {
			projectEnv(t)
			firstThenPointer(t, pointer)
			log := setEditor(t, saves(t, thirdTeamLessons))
			got := loomFails(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
			mustNameThePointer(t, got, "2")
			mustStartNoEditor(t, log)
			listOf(t, "team-lessons", 2)
		})
	}
}

func TestArtifactEditOfAPointerBelowADraftIsRefused(t *testing.T) {
	// Scenario: The editor refuses a pointer
	// Fails when: loom artifact edit starts an editor or does not name revision 2 as a pointer, where revision 2, the newest that counts, is a git commit and revision 3 is the draft of a run that waits
	draftAboveAPointer(t)
	log := setEditor(t, saves(t, firstTeamLessons))
	got := loomFails(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
	mustNameThePointer(t, got, "2")
	mustStartNoEditor(t, log)
	listOf(t, "team-lessons", 3)
}

func TestArtifactEditOfAFileAboveAPointerStartsTheEditor(t *testing.T) {
	// Scenario: The editor refuses a pointer
	// Guard: an edit of a text revision works before the change too.
	// Fails when: loom artifact edit is refused because an older revision is a pointer, where revision 3, which a delivered run wrote, is the newest that counts, or the editor does not get the text of revision 3
	run := draftAboveAPointer(t)
	deliver(t, run)
	log := setEditor(t, appends(t, addedLesson))
	loom(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
	if starts := startsOf(t, log); len(starts) != 1 {
		t.Errorf("the editor was started %d times, want once", len(starts))
	}
	mustShow(t, "team-lessons@4", thirdTeamLessons+addedLesson)
}

func TestArtifactEditOfACaptureStartsTheEditor(t *testing.T) {
	// Scenario: The editor refuses a pointer
	// Guard: an edit of a capture of text works before the change too.
	// Fails when: loom artifact edit refuses a capture of text as a pointer, or the editor does not get the content of the capture
	s := startSite(t)
	s.put("/lessons.md", webPage{mediaType: "text/markdown", content: textInUTF8})
	loom(t, "artifact", "add", "team-lessons", s.URL+"/lessons.md", "-m", "The lessons of the site.")
	setEditor(t, appends(t, addedLesson))
	loom(t, "artifact", "edit", "team-lessons", "-m", "A fix.")
	mustShow(t, "team-lessons@2", textInUTF8+addedLesson)
}
