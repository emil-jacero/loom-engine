package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// memoryTopology declares the memory recall, without write. Three agent steps
// run, with a gate before the last one, so a run can wait while a person
// adds a revision.
const memoryTopology = `{
  "schema": "loom.workflow/v1",
  "name": "bound",
  "entry": "scope",
  "memory": {"recall": {"description": "The lessons from feedback on earlier runs."}},
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "research"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve"], "on": {"approve": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// The texts of the revisions of the project artifact team-lessons. Revision
// 2 is the content of the memory recall in the sample bundle file.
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
	return sampleBundle(t)["memory"].(map[string]any)["recall"].(map[string]any)["content"].(string)
}

// done is an envelope of the stand-in with no artifact.
const done = `{"outcome": "done", "output": {"angles": []}, "artifacts": []}`

// memoryEnv sets up the workflow folder of memoryTopology, where every step
// returns done, and returns the workflow folder.
func memoryEnv(t *testing.T) string {
	t.Helper()
	module, _ := moduleEnv(t, memoryTopology, map[string]string{"scope.json": done, "research.json": done, "write.json": done})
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

// keptMemory returns the memory recall of a kept bundle, from its field
// memory.
func keptMemory(t *testing.T, module, function string) map[string]any {
	t.Helper()
	bundle := keptBundle(t, module, function)
	memory, ok := bundle["memory"].(map[string]any)
	if !ok {
		t.Fatalf("the bundle of %s holds no field memory: %v", function, bundle)
	}
	recall, ok := memory["recall"].(map[string]any)
	if !ok {
		t.Fatalf("the field memory of the bundle of %s holds no memory recall: %v", function, memory)
	}
	return recall
}

// mustHoldRevision checks the memory recall of a kept bundle against the
// project artifact team-lessons at one revision.
func mustHoldRevision(t *testing.T, memory map[string]any, revision float64, digest, content string) {
	t.Helper()
	want := map[string]any{"artifact": "team-lessons", "revision": revision, "digest": digest, "content": content}
	if !reflect.DeepEqual(memory, want) {
		t.Errorf("the memory recall of the bundle is\n%v\nwant\n%v", memory, want)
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

// memoryLine returns the one line of loom status that names the project
// artifact. It fails the test when there is not exactly one.
func memoryLine(t *testing.T, id, artifact string) string {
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

// mustNameRevision checks that a memory line says memory and names the
// memory recall, the project artifact team-lessons, the revision and its
// digest. The revision is a number of its own once the digest and the name
// are taken out.
func mustNameRevision(t *testing.T, line, revision, digest string) {
	t.Helper()
	mustContain(t, "the memory line", line, "memory", "recall", "team-lessons", digest)
	rest := strings.NewReplacer(digest, "", "team-lessons", "").Replace(line)
	if !regexp.MustCompile(`(^|[^0-9a-f])` + revision + `([^0-9a-f]|$)`).MatchString(rest) {
		t.Errorf("the memory line does not name revision %s: %q", revision, line)
	}
}

// The project artifact has two revisions by a person, so the name binds
// revision 2.
func TestMemoryFlagWithANameBindsARevision(t *testing.T) {
	// Scenario: A flag with a name binds a revision
	// Fails when: loom start does not take the flag --memory, or the status
	// does not name the memory recall with revision 2 and its digest.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

func TestMemoryFlagWithARevisionBindsThatRevision(t *testing.T) {
	// Scenario: A flag with a revision binds that revision
	// Fails when: --memory recall=team-lessons@1 is refused, or binds
	// another revision than 1.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}

func TestMemoryFlagAfterTheQuestionIsTaken(t *testing.T) {
	// Scenario: A flag after the question is taken
	// Fails when: a --memory flag after the question is refused, or is read
	// as part of the question.
	module := memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "why is the sky blue?", "--memory", "recall=team-lessons@2")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
	loom(t, "serve", "--drain")
	if q := keptBundle(t, module, "scope")["input"].(map[string]any)["question"]; q != "why is the sky blue?" {
		t.Errorf("the question of the run is %q, want %q", q, "why is the sky blue?")
	}
}

func TestMemoryThatTheWorkflowDoesNotDeclareIsRefused(t *testing.T) {
	// Scenario: A memory that the workflow does not declare is refused
	// Fails when: the refusal of --memory notes=team-lessons does not name
	// the memory notes, or a run is created.
	memoryEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--memory", "notes=team-lessons", "why is the sky blue?")
	mustContain(t, "the error", got, "notes")
	mustCreateNoRun(t)
}

// Each flag alone binds a revision that exists, so only the second flag is
// wrong.
func TestMemoryNamedTwiceIsRefused(t *testing.T) {
	// Scenario: A memory that is named twice is refused
	// Fails when: two --memory flags for recall start a run, or the error
	// does not name recall.
	memoryEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--memory", "recall=team-lessons@1", "--memory", "recall=team-lessons@2", "why is the sky blue?")
	mustContain(t, "the error", got, "recall")
	mustCreateNoRun(t)
}

// The memory recall has no write.
func TestMemoryWithAnUnknownProjectArtifactIsRefused(t *testing.T) {
	// Scenario: An unknown project artifact is refused
	// Fails when: --memory recall=old-lessons, a name with no revision, is
	// taken for a memory without write, or the error does not name it.
	memoryEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--memory", "recall=old-lessons", "why is the sky blue?")
	mustContain(t, "the error", got, "old-lessons")
	mustCreateNoRun(t)
}

// The first run returns plan.md, so the name exists, and it is a run's own
// artifact.
func TestMemoryWithARunsOwnArtifactIsRefused(t *testing.T) {
	// Scenario: A run's own artifact is refused
	// Fails when: --memory recall=<run>/plan.md starts a run, or the error
	// does not say that a memory takes a project artifact.
	moduleEnv(t, memoryTopology, map[string]string{"scope.json": plan(firstPlan, firstWhy), "research.json": done, "write.json": done})
	first := startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	listOf(t, first+"/plan.md", 1)
	got := loomFails(t, "start", "stub", "--memory", "recall="+first+"/plan.md", "why is the sea blue?")
	mustContain(t, "the error", got, "memory", "project artifact")
	if n := runCount(t); n != 1 {
		t.Errorf("loom status lists %d runs, want the first run only", n)
	}
}

func TestMemoryWithAnUnknownRevisionIsRefused(t *testing.T) {
	// Scenario: An unknown revision is refused
	// Fails when: --memory recall=team-lessons@7 starts a run, or the error
	// does not name revision 7.
	memoryEnv(t)
	teamLessons(t)
	got := loomFails(t, "start", "stub", "--memory", "recall=team-lessons@7", "why is the sky blue?")
	if !strings.Contains(got, "@7") && !strings.Contains(got, "revision 7") {
		t.Errorf("the error does not name revision 7: %s", got)
	}
	mustCreateNoRun(t)
}

func TestMemoryRunWithNoFlagIsCreated(t *testing.T) {
	// Scenario: A run with no flag has empty memory
	// Fails when: a workflow that declares the memory recall in the key
	// memory of its manifest does not start with no flag.
	memoryEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	mustContain(t, "loom status", loom(t, "status"), id)
}

// The run bound revision 2 by its number, and the step has run, so the
// status is the one of a run that goes on.
func TestMemoryStatusNamesWhatAMemoryHeld(t *testing.T) {
	// Scenario: The status names what a memory held
	// Fails when: loom status prints no memory line that names the memory
	// recall, team-lessons, revision 2 and its digest.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@2", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

// The workflow declares recall, so a line for an empty memory would name it.
func TestMemoryRunWithNoBoundMemoryPrintsNoMemoryLine(t *testing.T) {
	// Scenario: A run with no bound memory prints no memory
	// Fails when: loom status of a run started with no flag prints a line
	// on memory, on recall or on team-lessons.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	// The path of a data artifact holds the name of this test.
	status := strings.ReplaceAll(loom(t, "status", id), os.Getenv("LOOM_HOME"), "")
	for line := range strings.SplitSeq(status, "\n") {
		if strings.Contains(strings.ToLower(line), "memory") || strings.Contains(line, "recall") || strings.Contains(line, "team-lessons") {
			t.Errorf("loom status prints a memory line: %q", line)
		}
	}
}

// The run bound revision 2 by the name, a person adds revision 3 at the gate,
// and the step after the gate still receives revision 2.
func TestMemoryNewerRevisionDoesNotReachARunThatWaits(t *testing.T) {
	// Scenario: A newer revision does not reach a run that waits
	// Fails when: the bundle of the step after the gate holds no field
	// memory, or holds revision 3 in place of revision 2.
	module := memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "waiting")
	byPerson(t, "team-lessons", thirdTeamLessons, "The lesson on vendor numbers.")
	listOf(t, "team-lessons", 3)
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptMemory(t, module, "write"), 2, secondTeamLessonsDigest, secondTeamLessons(t))
}

// The three agent steps scope, research and write each receive revision 2
// and its digest.
func TestMemoryEveryStepReadsTheSameRevision(t *testing.T) {
	// Scenario: Every step reads the same revision
	// Fails when: the bundle of one of the three steps holds no field memory,
	// or names another revision or digest.
	module := memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "delivered")
	for _, function := range []string{"scope", "research", "write"} {
		memory := keptMemory(t, module, function)
		if memory["revision"] != float64(2) || memory["digest"] != secondTeamLessonsDigest {
			t.Errorf("the bundle of %s names revision %v and digest %v, want 2 and %s",
				function, memory["revision"], memory["digest"], secondTeamLessonsDigest)
		}
	}
}

// The run bound revision 1 by its number.
func TestMemoryBundleHoldsTheContentOfTheMemory(t *testing.T) {
	// Scenario: The bundle holds the content of the memory
	// Fails when: the bundle holds no field memory, or its memory recall
	// does not hold the artifact, revision 1, its digest and its content.
	module := memoryEnv(t)
	teamLessons(t)
	startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptMemory(t, module, "scope"), 1, firstTeamLessonsDigest, firstTeamLessons)
}

func TestMemoryRunWithNoMemoryGetsNoMemoryField(t *testing.T) {
	// Scenario: A run with no memory gets the bundle of today
	// Fails when: the bundle of a run with no bound memory holds a field
	// memory, or the field slots.
	module := memoryEnv(t)
	teamLessons(t)
	startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	bundle := keptBundle(t, module, "scope")
	for _, field := range []string{"memory", "slots"} {
		if v, ok := bundle[field]; ok {
			t.Errorf("the bundle holds a field %s: %v", field, v)
		}
	}
}

// The revision holds text that is no JSON.
func TestMemoryKernelPassesContentThatItCannotRead(t *testing.T) {
	// Scenario: The kernel passes content that it cannot read
	// Fails when: the bundle holds no field memory, or the text of the
	// revision is changed on its way into the bundle.
	const text = "Name the source of each claim. {not json\n"
	module := memoryEnv(t)
	byPerson(t, "team-lessons", text, "A lesson in plain text.")
	startRun(t, "stub", "--memory", "recall=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustHoldRevision(t, keptMemory(t, module, "scope"), 1, digestOf(text), text)
}

// The Done when line of the slice: a run that is started with --memory
// recall=<artifact> hands its step a bundle whose field memory equals the
// field memory of the sample bundle file, and loom status names the memory,
// the project artifact, the revision and the digest.
func TestMemoryBundleMatchesTheSampleBundleFile(t *testing.T) {
	// Scenario: The bundle holds the content of the memory
	// Fails when: a run started with --memory recall=team-lessons hands its
	// step no field memory, or one that differs from the field memory of the
	// sample bundle file.
	module := memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	want, ok := sampleBundle(t)["memory"]
	if !ok {
		t.Fatalf("the sample bundle file holds no field memory")
	}
	if got := keptBundle(t, module, "scope")["memory"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the field memory of the bundle is\n%v\nwant the one of the sample bundle file\n%v", got, want)
	}
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

// runStartBody returns the body of the run start record of a run, from its
// journal. No command prints the record, so the test reads the journal
// through the store that loom uses, as retryReasons does.
func runStartBody(t *testing.T, id string) map[string]json.RawMessage {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entries, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Event != kernel.EventRunStart {
			continue
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(e.Body, &body); err != nil {
			t.Fatal(err)
		}
		return body
	}
	t.Fatalf("the journal of %s holds no run start record", id)
	return nil
}

// The Done when line of the slice: the run start record holds memory. The
// record holds the project artifact, the revision and the digest of the
// memory recall, and no content.
func TestMemoryRunStartRecordHoldsTheBoundMemory(t *testing.T) {
	// Scenario: The status names what a memory held
	// Fails when: the run start record of a run started with --memory
	// recall=team-lessons@2 holds no key memory, or the key does not hold
	// team-lessons, revision 2 and its digest.
	memoryEnv(t)
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@2", "why is the sky blue?")
	raw, ok := runStartBody(t, id)["memory"]
	if !ok {
		t.Fatalf("the run start record of %s holds no key memory", id)
	}
	var got map[string]map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the key memory of the run start record is not a map of memories: %v\n%s", err, raw)
	}
	want := map[string]map[string]any{"recall": {"artifact": "team-lessons", "revision": float64(2), "digest": secondTeamLessonsDigest}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the key memory of the run start record is\n%v\nwant\n%v", got, want)
	}
}

// The Done when line of the slice: every workflow of the repo with an agent
// step declares memory. Each workflow.json under workflows/ declares the memory recall
// with a description under the key memory, and holds no key slots.
func TestEveryWorkflowOfTheRepoDeclaresTheMemoryRecall(t *testing.T) {
	// Scenario: A workflow with a declared memory starts
	// Fails when: a workflow.json of the repo still declares its memory
	// under the key slots, or declares no memory recall with a description
	// under the key memory.
	for _, name := range repoWorkflows {
		raw, err := os.ReadFile(filepath.Join("../../workflows", name, "workflow.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Memory map[string]struct {
				Description string `json:"description"`
			} `json:"memory"`
			Slots json.RawMessage `json:"slots"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("workflows/%s/workflow.json is no JSON object: %v", name, err)
		}
		if m.Slots != nil {
			t.Errorf("workflows/%s/workflow.json holds the key slots", name)
		}
		if !strings.Contains(string(raw), `"kind": "agent"`) {
			continue // no model reads a lesson there
		}
		if strings.TrimSpace(m.Memory["recall"].Description) == "" {
			t.Errorf("workflows/%s/workflow.json declares no memory recall with a description: %+v", name, m.Memory)
		}
	}
}
