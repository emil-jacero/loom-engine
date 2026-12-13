package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// slotsTopology declares the slot recall, without write. Three agent steps
// run, with a gate before the last one, so a run can wait while a person
// adds a revision.
const slotsTopology = `{
  "schema": "loom.workflow/v1",
  "name": "bound",
  "entry": "scope",
  "slots": {"recall": {"description": "The lessons from feedback on earlier runs."}},
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "research"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve"], "on": {"approve": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// The texts of the revisions of the project artifact team-lessons. Revision
// 2 is the content of the slot recall in the sample bundle file.
const (
	firstTeamLessons = `{"lessons": [{"text": "Name the source of each claim.", "why": "The reviewer could not check two claims of the report on heat pumps.", "scope": "deep-research", "records": ["f-3", "f-4"]}]}` + "\n"
	thirdTeamLessons = `{"lessons": [{"text": "Say when a number is a vendor's own."}]}` + "\n"
)

// The digests below are SHA-256 of each content, computed with sha256sum.
const (
	firstTeamLessonsDigest  = "b45bcc3f6f880ae3e159eb04c49d24fb252bde33e6810a08dd2204c874370855"
	secondTeamLessonsDigest = "1407c9d468c1c8cca128afa8e07f9fe3d135024daf2a24a5f3462f83ecc7594b"
)

// sampleBundle reads the sample bundle file of assumption A25.
func sampleBundle(t *testing.T) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "sample-bundle.json"))
	if err != nil {
		t.Fatal(err)
	}
	var bundle map[string]any
	if err := json.Unmarshal(b, &bundle); err != nil {
		t.Fatal(err)
	}
	return bundle
}

// secondTeamLessons is the content of revision 2, taken from the sample
// bundle file.
func secondTeamLessons(t *testing.T) string {
	t.Helper()
	return sampleBundle(t)["slots"].(map[string]any)["recall"].(map[string]any)["content"].(string)
}

// done is an envelope of the stand-in with no artifact.
const done = `{"outcome": "done", "output": {"angles": []}, "artifacts": []}`

// slotsEnv sets up the workflow folder of slotsTopology, where every step
// returns done, and returns the workflow folder.
func slotsEnv(t *testing.T) string {
	t.Helper()
	module, _ := moduleEnv(t, slotsTopology, map[string]string{"scope.json": done, "research.json": done, "write.json": done})
	return module
}

// byPerson adds a revision of a project artifact by hand, with an editor
// script that saves the text.
func byPerson(t *testing.T, name, text, why string) {
	t.Helper()
	setEditor(t, saves(t, text))
	loom(t, "artifact", "edit", name, "-m", why)
}

// teamLessons makes revisions 1 and 2 of team-lessons by a person.
func teamLessons(t *testing.T) {
	t.Helper()
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	byPerson(t, "team-lessons", secondTeamLessons(t), "Added the lesson on primary sources.")
	listOf(t, "team-lessons", 2)
}

// keptBundle reads the bundle that the stand-in kept for the last call of
// the step module of a workflow folder.
func keptBundle(t *testing.T, workflow, module string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(workflow, "modules", module, "bundle-run.json"))
	if err != nil {
		t.Fatalf("the stand-in kept no bundle of %s: %v", module, err)
	}
	var bundle map[string]any
	if err := json.Unmarshal(b, &bundle); err != nil {
		t.Fatal(err)
	}
	return bundle
}

// keptSlot returns the slot recall of a kept bundle.
func keptSlot(t *testing.T, module, function string) map[string]any {
	t.Helper()
	bundle := keptBundle(t, module, function)
	slots, ok := bundle["slots"].(map[string]any)
	if !ok {
		t.Fatalf("the bundle of %s holds no field slots: %v", function, bundle)
	}
	slot, ok := slots["recall"].(map[string]any)
	if !ok {
		t.Fatalf("the field slots of the bundle of %s holds no slot recall: %v", function, slots)
	}
	return slot
}

// mustHoldRevision checks the slot recall of a kept bundle against the
// project artifact team-lessons at one revision.
func mustHoldRevision(t *testing.T, slot map[string]any, revision float64, digest, content string) {
	t.Helper()
	want := map[string]any{"artifact": "team-lessons", "revision": revision, "digest": digest, "content": content}
	if !reflect.DeepEqual(slot, want) {
		t.Errorf("the slot recall of the bundle is\n%v\nwant\n%v", slot, want)
	}
}

// startRun starts a run of the module stub and returns its id.
func startRun(t *testing.T, args ...string) string {
	t.Helper()
	return strings.TrimSpace(loom(t, append([]string{"start"}, args...)...))
}

// runCount is the number of runs that loom status lists.
func runCount(t *testing.T) int {
	t.Helper()
	n := 0
	for line := range strings.SplitSeq(loom(t, "status"), "\n") {
		if strings.HasPrefix(line, "r-") {
			n++
		}
	}
	return n
}

func mustCreateNoRun(t *testing.T) {
	t.Helper()
	if n := runCount(t); n != 0 {
		t.Errorf("loom status lists %d runs, want none", n)
	}
}

// slotLine returns the one line of loom status that names the project
// artifact. It fails the test when there is not exactly one.
func slotLine(t *testing.T, id, artifact string) string {
	t.Helper()
	status := loom(t, "status", id)
	var lines []string
	for line := range strings.SplitSeq(status, "\n") {
		if strings.Contains(line, artifact) {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("loom status has %d lines that name %s, want 1:\n%s", len(lines), artifact, status)
	}
	return lines[0]
}

// mustNameRevision checks that a slot line names the slot recall, the
// project artifact team-lessons, the revision and its digest. The revision
// is a number of its own once the digest and the name are taken out.
func mustNameRevision(t *testing.T, line, revision, digest string) {
	t.Helper()
	mustContain(t, "the slot line", line, "recall", "team-lessons", digest)
	rest := strings.NewReplacer(digest, "", "team-lessons", "").Replace(line)
	if !regexp.MustCompile(`(^|[^0-9a-f])` + revision + `([^0-9a-f]|$)`).MatchString(rest) {
		t.Errorf("the slot line does not name revision %s: %q", revision, line)
	}
}

// Scenario: A flag with a name binds a revision. The project artifact has
// two revisions by a person, so the name binds revision 2.
func TestSlotFlagWithANameBindsARevision(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--slot", "recall=team-lessons", "why is the sky blue?")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

// Scenario: A flag with a revision binds that revision.
func TestSlotFlagWithARevisionBindsThatRevision(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--slot", "recall=team-lessons@1", "why is the sky blue?")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}

// Scenario: A flag after the question is taken.
func TestSlotFlagAfterTheQuestionIsTaken(t *testing.T) {
	module := slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "why is the sky blue?", "--slot", "recall=team-lessons@2")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
	loom(t, "serve", "--drain")
	if q := keptBundle(t, module, "scope")["input"].(map[string]any)["question"]; q != "why is the sky blue?" {
		t.Errorf("the question of the run is %q, want %q", q, "why is the sky blue?")
	}
}

// Scenario: A slot that the workflow does not declare is refused.
func TestSlotThatTheWorkflowDoesNotDeclareIsRefused(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--slot", "notes=team-lessons", "why is the sky blue?")
	mustContain(t, "the error", got, "notes")
	mustCreateNoRun(t)
}

// Scenario: A slot that is named twice is refused. Each flag alone binds a
// revision that exists, so only the second flag is wrong.
func TestSlotNamedTwiceIsRefused(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--slot", "recall=team-lessons@1", "--slot", "recall=team-lessons@2", "why is the sky blue?")
	mustContain(t, "the error", got, "recall")
	mustCreateNoRun(t)
}

// Scenario: An unknown project artifact is refused. The slot recall has no
// write.
func TestSlotWithAnUnknownProjectArtifactIsRefused(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--slot", "recall=old-lessons", "why is the sky blue?")
	mustContain(t, "the error", got, "old-lessons")
	mustCreateNoRun(t)
}

// Scenario: A run's own artifact is refused. The first run returns plan.md,
// so the name exists, and it is a run's own artifact.
func TestSlotWithARunsOwnArtifactIsRefused(t *testing.T) {
	moduleEnv(t, slotsTopology, map[string]string{"scope.json": plan(firstPlan, firstWhy), "research.json": done, "write.json": done})
	first := startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	listOf(t, first+"/plan.md", 1)
	got := loomFails(t, "start", "stub", "--slot", "recall="+first+"/plan.md", "why is the sea blue?")
	mustContain(t, "the error", got, "project artifact")
	if n := runCount(t); n != 1 {
		t.Errorf("loom status lists %d runs, want the first run only", n)
	}
}

// Scenario: An unknown revision is refused.
func TestSlotWithAnUnknownRevisionIsRefused(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--slot", "recall=team-lessons@7", "why is the sky blue?")
	if !strings.Contains(got, "@7") && !strings.Contains(got, "revision 7") {
		t.Errorf("the error does not name revision 7: %s", got)
	}
	mustCreateNoRun(t)
}

// Scenario: A run with no flag has empty slots. Guard: a workflow that
// declares recall starts with no flag before this change.
func TestSlotRunWithNoFlagIsCreated(t *testing.T) {
	slotsEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	mustContain(t, "loom status", loom(t, "status"), id)
}

// Scenario: The status names what a slot held. The run bound revision 2 by
// its number, and the step has run, so the status is the one of a run that
// goes on.
func TestSlotStatusNamesWhatASlotHeld(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--slot", "recall=team-lessons@2", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

// Scenario: A run with no filled slot prints no slot line. Guard: the
// status of today prints no line on slots. The workflow declares recall, so
// a line for an empty slot would name it.
func TestSlotRunWithNoFilledSlotPrintsNoSlotLine(t *testing.T) {
	slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	status := loom(t, "status", id)
	for line := range strings.SplitSeq(status, "\n") {
		if strings.Contains(strings.ToLower(line), "slot") || strings.Contains(line, "recall") || strings.Contains(line, "team-lessons") {
			t.Errorf("loom status prints a slot line: %q", line)
		}
	}
}

// Scenario: A newer revision does not reach a run that waits. The run bound
// revision 2 by the name, a person adds revision 3 at the gate, and the step
// after the gate still receives revision 2.
func TestSlotNewerRevisionDoesNotReachARunThatWaits(t *testing.T) {
	module := slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--slot", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "waiting")
	byPerson(t, "team-lessons", thirdTeamLessons, "The lesson on vendor numbers.")
	listOf(t, "team-lessons", 3)
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptSlot(t, module, "write"), 2, secondTeamLessonsDigest, secondTeamLessons(t))
}

// Scenario: Every step reads the same revision. The three agent steps
// scope, research and write each receive revision 2 and its digest.
func TestSlotEveryStepReadsTheSameRevision(t *testing.T) {
	module := slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--slot", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "delivered")
	for _, function := range []string{"scope", "research", "write"} {
		slot := keptSlot(t, module, function)
		if slot["revision"] != float64(2) || slot["digest"] != secondTeamLessonsDigest {
			t.Errorf("the bundle of %s names revision %v and digest %v, want 2 and %s",
				function, slot["revision"], slot["digest"], secondTeamLessonsDigest)
		}
	}
}

// Scenario: The bundle holds the content of the slot. The run bound
// revision 1 by its number.
func TestSlotBundleHoldsTheContentOfTheSlot(t *testing.T) {
	module := slotsEnv(t)
	teamLessons(t)
	startRun(t, "stub", "--slot", "recall=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptSlot(t, module, "scope"), 1, firstTeamLessonsDigest, firstTeamLessons)
}

// Scenario: A run with no slot gets the bundle of today. Guard: the bundle
// of today has no field slots.
func TestSlotRunWithNoSlotGetsNoSlotsField(t *testing.T) {
	module := slotsEnv(t)
	teamLessons(t)
	startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	if slots, ok := keptBundle(t, module, "scope")["slots"]; ok {
		t.Errorf("the bundle holds a field slots: %v", slots)
	}
}

// Scenario: The kernel passes content that it cannot read. The revision
// holds text that is no JSON.
func TestSlotKernelPassesContentThatItCannotRead(t *testing.T) {
	const text = "Name the source of each claim. {not json\n"
	module := slotsEnv(t)
	byPerson(t, "team-lessons", text, "A lesson in plain text.")
	startRun(t, "stub", "--slot", "recall=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptSlot(t, module, "scope"), 1, digestOf(text), text)
}

// The Done when line of the slice: a run that is started with --slot hands
// its step a bundle whose field slots equals the field slots of the sample
// bundle file, and loom status names the slot, the project artifact, the
// revision and the digest.
func TestSlotBundleMatchesTheSampleBundleFile(t *testing.T) {
	module := slotsEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--slot", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	want := sampleBundle(t)["slots"]
	if got := keptBundle(t, module, "scope")["slots"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the field slots of the bundle is\n%v\nwant the one of the sample bundle file\n%v", got, want)
	}
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}
