//go:build integration

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// readRecordsTopology is a toy workflow with a snapshot block. Its one step
// is the snapshot function of the real stub module, and it names the
// snapshot argument records. The run is delivered when that step ends as
// done.
const readRecordsTopology = `{
  "name": "read-records",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "steps": [
    {"id": "read", "kind": "agent", "function": "read_snapshot", "snapshot": "records"}
  ]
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
// read_snapshot of the real stub module, and the output of that step names
// the workflow and the id of the one feedback record.
//
// Both workflow modules are toys outside the modules folder, and their
// topologies come from files, through the stand-in for dagger. The workflow
// to learn from, deep-research, answers its step from a file. The workflow
// read-records hands its one step to the real dagger on the real stub
// module, with the kernel's own arguments: --bundle <file> and --records
// <folder> (assumption A11). No step calls a model.
//
// The test reads the output of the step where a person reads it: loom
// status <run> prints the output of the last step that ended, and the run
// has one step.
func TestSnapshotFunctionOfTheStubModuleReadsTheFrozenFile(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	modules, err := filepath.Abs("../../modules")
	if err != nil {
		t.Fatal(err)
	}
	toys := t.TempDir()
	research, learn := filepath.Join(toys, "research"), filepath.Join(toys, "learn")
	for dir, files := range map[string]map[string]string{
		research: {"workflow.json": researchTopology, "scope.json": plan(firstPlan, firstWhy)},
		// The stand-in hands the calls of read-snapshot to the real stub
		// module. The kernel writes the function read_snapshot with a hyphen.
		learn: {"workflow.json": readRecordsTopology, "read-snapshot.module": filepath.Join(modules, "stub")},
	} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_MODULES", modules)
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv(fakeScriptEnv, script)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")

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
		calls, _ := os.ReadFile(filepath.Join(learn, "calls.log"))
		t.Fatalf("the run is %s, want delivered\nthe calls of the module learn that the stand-in logged:\n%s\nloom status:\n%s", got, calls, status)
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
