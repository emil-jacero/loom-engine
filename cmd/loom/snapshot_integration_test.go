//go:build integration

package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// readRecordsTopology is a workflow manifest with a snapshot block. Its one
// step runs the test module test/modules/read-snapshot, whose path the
// caller puts in for MODULE, and it names the snapshot argument records. The
// run is delivered when that step ends as done.
const readRecordsTopology = `{
  "schema": "loom.workflow/v1",
  "name": "read-records",
  "entry": "read",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "steps": {
    "read": {"kind": "agent", "module": "MODULE", "snapshot": "records",
      "takes": [], "gives": [{"name": "workflow", "media_type": "application/json"}, {"name": "feedback", "media_type": "application/json"}],
      "on": {"done": "deliver"}}
  }
}`

// lastStepOutput reads what loom status prints for the last step that
// ended: its id, its outcome, and its output as JSON. It fails the test when
// the status holds no such line or no output.
func lastStepOutput(t *testing.T, status string) (step, outcome string, output any) {
	t.Helper()
	for line := range strings.SplitSeq(status, "\n") {
		if f := strings.Fields(line); len(f) >= 6 && f[0] == "last" && f[1] == "step" {
			step, outcome = f[2], strings.TrimSuffix(f[5], ":")
		}
	}
	if step == "" {
		t.Fatalf("loom status names no last step that ended:\n%s", status)
	}
	_, text, found := strings.Cut(status, "\noutput:\n")
	if !found {
		t.Fatalf("loom status prints no output of the step %s:\n%s", step, status)
	}
	if err := json.Unmarshal([]byte(text), &output); err != nil {
		t.Fatalf("the output of the step %s is not JSON: %v\n%s", step, err, status)
	}
	return step, outcome, output
}

// Scenario: A function of the stub module reads the frozen file on a local
// Dagger engine.
// Done when: the integration case delivers a run whose step is the function
// run of the test module test/modules/read-snapshot, and the output of that
// step names the workflow and the id of the one feedback record.
//
// Both workflows are workflow folders of the test. The workflow to learn
// from, deep-research, answers its steps from files, through the stand-in
// for dagger. The step of the workflow read-records is the test module
// test/modules/read-snapshot, which the stand-in hands to the real dagger,
// with the kernel's own arguments: --bundle <file> and --records <folder>
// (assumption A11). No step calls a model.
//
// The test reads the output of the step where a person reads it: loom
// status <run> prints the output of the last step that ended, and the run
// has one step.
func TestSnapshotFunctionOfTheStubModuleReadsTheFrozenFile(t *testing.T) {
	root := pageWorkflowsEnv(t)
	onTestEngine(t)
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	readSnapshot, err := filepath.Abs("../../test/modules/read-snapshot")
	if err != nil {
		t.Fatal(err)
	}
	research, learn := filepath.Join(root, "research"), filepath.Join(root, "learn")
	writeFakeWorkflow(t, research, researchTopology, fakeModules{"scope": {"run.json": plan(firstPlan, firstWhy)}, "write": {}})
	writeFakeWorkflow(t, learn, strings.Replace(readRecordsTopology, "MODULE", readSnapshot, 1), nil)

	// The run to learn from: a run of deep-research that waits at its gate,
	// with one feedback record, a comment of a person on its plan.
	from := atGate(t, research, "why is the sky blue?")
	record := commentOn(t, from, "plan.md", "Name the primary source of each claim.")
	if got := feedbackIDs(t, from); !slices.Equal(got, []string{record}) {
		t.Fatalf("the run to learn from has the feedback records %q, want the one record %q", got, record)
	}

	id := startRun(t, learn, "deep-research")
	loom(t, "serve", "--drain")

	status := loom(t, "status", id)
	if got := statusOf(t, id); got != "delivered" {
		t.Fatalf("the run is %s, want delivered\nloom status:\n%s", got, status)
	}
	step, outcome, output := lastStepOutput(t, status)
	if step != "read" || outcome != "done" {
		t.Fatalf("the last step that ended is %s, as %s, want the step read, as done:\n%s", step, outcome, status)
	}
	want := map[string]any{"workflow": "deep-research", "feedback": []any{record}}
	if !reflect.DeepEqual(output, want) {
		t.Errorf("the output of the step read is\n%#v\nwant the workflow and the id of the one feedback record, and no other field:\n%#v", output, want)
	}
}
