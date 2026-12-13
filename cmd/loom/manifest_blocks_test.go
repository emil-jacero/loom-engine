package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// The scenarios of the blocks of a topology that start from a workflow
// manifest (change migrate-workflows-to-manifests, slice S5): feedback
// fields, slots, gate methods and the snapshot. loom start reads a workflow
// folder with no Dagger call, so these tests start real workflow folders of
// the repo with a LOOM_DAGGER that does not exist. Each is a guard: the
// kernel reads these blocks from a manifest already, and the tests keep it
// while legacy loading goes.

// repoWorkflowsEnv points loom at the workflow folders of the repo, with a
// new LOOM_HOME and no Dagger. The current folder is the root of the repo.
func repoWorkflowsEnv(t *testing.T) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
}

// plainManifest declares no feedback block, no slots block, no snapshot
// block, and a gate with no list of methods.
const plainManifest = `{
  "schema": "loom.workflow/v1",
  "name": "plain",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "check"}},
    "check": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "deliver"}}
  }
}`

// startsARun runs loom start with the arguments, and checks that it prints
// the id of a run that loom status lists.
func startsARun(t *testing.T, args ...string) string {
	t.Helper()
	id := startRun(t, args...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start %s printed no run id: %q", strings.Join(args, " "), id)
	}
	mustContain(t, "loom status", loom(t, "status"), id)
	return id
}

// plainEnv writes the workflow folder plain of plainManifest under a new
// LOOM_WORKFLOWS, with no Dagger.
func plainEnv(t *testing.T) {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	writeFakeWorkflow(t, filepath.Join(root, "plain"), plainManifest, fakeModules{"write": {}})
}

// Scenario (feedback-fields): A well-formed block starts a run. The
// manifest of workflows/stub declares the scopes sources, style and
// coverage with their descriptions, the rating overall with a scale of 1 to
// 5 and a pass mark of 4, and the thumbs rating useful.
// Guard.
func TestStartOfAManifestWithAWellFormedFeedbackBlockCreatesTheRun(t *testing.T) {
	repoWorkflowsEnv(t)
	id := startsARun(t, "stub", "why is the sky blue?")
	checkFieldsOutput(t, "the fields of the stub run", loom(t, "feedback", "fields", id))
}

// Scenario (feedback-fields): A topology with no block still starts.
// Guard.
func TestStartOfAManifestWithNoFeedbackBlockCreatesTheRun(t *testing.T) {
	plainEnv(t)
	id := startsARun(t, "plain", "why is the sky blue?")
	mustContain(t, "the fields", loom(t, "feedback", "fields", id), "no feedback fields")
}

// Scenario (workflow-slots): A workflow with a declared slot starts. The
// manifest of workflows/stub declares the slot recall with a description.
// Guard.
func TestStartOfAManifestWithADeclaredSlotCreatesTheRun(t *testing.T) {
	repoWorkflowsEnv(t)
	startsARun(t, "stub", "why is the sky blue?")
}

// Scenario (workflow-slots): A workflow with no slots block starts, and the
// workflow declares no slot: a --slot for it is refused and names the slot.
// Guard.
func TestStartOfAManifestWithNoSlotsBlockCreatesTheRun(t *testing.T) {
	plainEnv(t)
	startsARun(t, "plain", "why is the sky blue?")
	got := loomFails(t, "start", "plain", "--slot", "recall=team-lessons", "why is the sky blue?")
	mustContain(t, "the error", got, "recall")
	if n := runCount(t); n != 1 {
		t.Errorf("loom status lists %d runs, want the first run only", n)
	}
}

// Scenario (gate-methods): A gate with a well-formed list starts a run. The
// gate plan of workflows/stub lists the method command, and a method
// annotate with a module, the input plan.md, and a result for approve and
// for feedback that the gate declares as answers. Its function is the
// default, annotate.
// Guard.
func TestStartOfAManifestWithAGateThatListsMethodsCreatesTheRun(t *testing.T) {
	repoWorkflowsEnv(t)
	startsARun(t, "stub", "why is the sky blue?")
}

// Scenario (gate-methods): A gate with no list still starts.
// Guard.
func TestStartOfAManifestWithAGateWithNoMethodsCreatesTheRun(t *testing.T) {
	plainEnv(t)
	startsARun(t, "plain", "why is the sky blue?")
}

// Scenario (gate-methods): An unknown kind is refused. loom start fails,
// names the kind, and creates no run.
// Guard of the sentence of the requirement "A workflow declares the methods
// of a gate": "The kernel MUST refuse a topology whose list is not well
// formed, when the run starts."
func TestStartOfAManifestWithAGateThatListsAnUnknownKindCreatesNoRun(t *testing.T) {
	const manifest = `{
  "schema": "loom.workflow/v1",
  "name": "plain",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "check"}},
    "check": {"kind": "gate", "answers": ["approve", "revise"], "methods": [{"kind": "form"}], "on": {"approve": "deliver"}}
  }
}`
	root := fakeWorkflowsEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	writeFakeWorkflow(t, filepath.Join(root, "plain"), manifest, fakeModules{"write": {}})
	got := loomFails(t, "start", "plain", "why is the sky blue?")
	mustContain(t, "the error", got, `"form"`)
	mustCreateNoRun(t)
}

// Scenario (snapshots): A workflow with a snapshot block starts. A workflow
// manifest declares a snapshot block with a description and a step that
// names the argument records, and the question names a workflow that has a
// run. The workflow folders are those of the test; the step module is never
// launched.
// Guard.
func TestStartOfAManifestWithASnapshotBlockCreatesTheRun(t *testing.T) {
	root := fakeWorkflowsEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	writeFakeWorkflow(t, filepath.Join(root, "plain"), plainManifest, fakeModules{"write": {}})
	writeFakeWorkflow(t, filepath.Join(root, "learn"), `{
  "schema": "loom.workflow/v1",
  "name": "recall",
  "entry": "distill",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "steps": {"distill": {"kind": "agent", "module": "./modules/distill", "snapshot": "records", "on": {"done": "deliver"}}}
}`, fakeModules{"distill": {}})
	startsARun(t, "plain", "why is the sky blue?")
	startsARun(t, "learn", "plain")
}

// Scenario (snapshots): A workflow with a snapshot block starts, on the
// workflow folder workflows/recall, whose step distill names the snapshot
// argument folder. The question names deep-research, the name of the
// workflow of workflows/stub, which has a run.
// Guard.
func TestStartOfTheRecallFolderWithItsSnapshotBlockCreatesTheRun(t *testing.T) {
	repoWorkflowsEnv(t)
	startsARun(t, "stub", "why is the sky blue?")
	startsARun(t, "recall", "--slot", "recall=new-lessons", "deep-research")
}

// Scenario (snapshots): A workflow with no snapshot block starts as before,
// with any question.
// Guard.
func TestStartOfAManifestWithNoSnapshotBlockTakesAnyQuestion(t *testing.T) {
	plainEnv(t)
	startsARun(t, "plain", "what did people say?")
}
