package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of the legacy removal (change migrate-workflows-to-manifests,
// slice S5): loom start takes only a workflow folder, loom reads no
// LOOM_MODULES, and loom serve launches no stored run whose topology is the
// legacy list of steps. A refusal calls no Dagger.

// legacyList is the topology that a module's workflow() returned before
// workflow manifests: no schema, and the steps as a list.
const legacyList = `{
  "name": "deep-research",
  "steps": [
    {"id": "scope", "kind": "agent", "function": "scope"},
    {"id": "write", "kind": "agent", "function": "write"}
  ]
}`

// legacyDagger is a stand-in for dagger that answers every call of
// workflow() with legacyList, and every other call with an envelope that
// ends as done. It logs each call in the file calls. So a loom that still
// loads a Dagger module as a legacy workflow creates a run from it, and the
// log shows the call.
func legacyDagger(t *testing.T) (bin, calls string) {
	t.Helper()
	dir := t.TempDir()
	calls = filepath.Join(dir, "calls")
	topology := filepath.Join(dir, "topology.json")
	writeTestFile(t, topology, legacyList)
	bin = filepath.Join(dir, "dagger")
	writeTestFile(t, bin, `#!/bin/sh
echo "$*" >> '`+calls+`'
case "$6" in
workflow) cat '`+topology+`' ;;
*) echo '{"outcome": "done", "output": {}}' ;;
esac
`)
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, calls
}

// startRefused runs loom start with the arguments, which must fail. It
// checks that the error names workflow.json, that no run is created, and
// that no Dagger call was made.
func startRefused(t *testing.T, calls string, args ...string) {
	t.Helper()
	var out strings.Builder
	err := run(context.Background(), append([]string{"start"}, args...), &out)
	if err == nil {
		t.Fatalf("loom start %s succeeded and printed %q, want a refusal", strings.Join(args, " "), out.String())
	}
	if !strings.Contains(err.Error(), "workflow.json") {
		t.Errorf("the error %q does not name workflow.json", err)
	}
	if n := runCount(t); n != 0 {
		t.Errorf("loom status lists %d runs after the refused start, want none:\n%s", n, loom(t, "status"))
	}
	if log, err := os.ReadFile(calls); err == nil {
		t.Errorf("the refused start called Dagger:\n%s", log)
	}
}

// legacyModule writes a Dagger module folder that holds no workflow.json.
func legacyModule(t *testing.T, dir string) {
	t.Helper()
	writeFakeModule(t, dir, map[string]string{"src/main.py": "# a workflow module of the legacy form\n"})
}

// Scenario: A folder with no workflow.json is refused.
func TestStartRefusesAFolderWithNoWorkflowJSON(t *testing.T) {
	fakeWorkflowsEnv(t)
	bin, calls := legacyDagger(t)
	t.Setenv("LOOM_DAGGER", bin)
	module := filepath.Join(t.TempDir(), "stub")
	legacyModule(t, module)

	startRefused(t, calls, module, "why is the sky blue?")
}

// Scenario: A short name resolves under LOOM_WORKFLOWS only. LOOM_MODULES
// names a folder that holds a module choice, and LOOM_WORKFLOWS a folder
// with no choice. The current folder holds no choice either, so the name
// can only be found through LOOM_MODULES.
func TestStartRefusesAShortNameThatOnlyLoomModulesFinds(t *testing.T) {
	fakeWorkflowsEnv(t)
	bin, calls := legacyDagger(t)
	t.Setenv("LOOM_DAGGER", bin)
	modules := t.TempDir()
	legacyModule(t, filepath.Join(modules, "choice"))
	t.Setenv("LOOM_MODULES", modules)
	t.Chdir(t.TempDir())

	startRefused(t, calls, "choice", "Which option fits best?")
}

// Scenario: A legacy array topology is refused, when a folder holds it as
// its workflow.json. loom start creates no run, and its error names the
// legacy form.
func TestStartRefusesAFolderWhoseWorkflowJSONIsALegacyList(t *testing.T) {
	root := fakeWorkflowsEnv(t)
	bin, calls := legacyDagger(t)
	t.Setenv("LOOM_DAGGER", bin)
	writeFakeWorkflow(t, filepath.Join(root, "old"), legacyList, fakeModules{"scope": {}, "write": {}})

	var out strings.Builder
	err := run(context.Background(), []string{"start", "old", "why is the sky blue?"}, &out)
	if err == nil {
		t.Fatalf("loom start of a legacy list succeeded and printed %q, want a refusal", out.String())
	}
	if !strings.Contains(strings.ToLower(err.Error()), "legacy") {
		t.Errorf("the error %q does not name the legacy form", err)
	}
	if n := runCount(t); n != 0 {
		t.Errorf("loom status lists %d runs after the refused start, want none", n)
	}
	if log, err := os.ReadFile(calls); err == nil {
		t.Errorf("the refused start called Dagger:\n%s", log)
	}
}

// Scenario: A stored run of a legacy module is not launched. The store holds
// a ready run whose topology is the legacy list, as an earlier loom stored
// it, and after it a ready run of a workflow folder. loom serve --drain
// prints an error that names the legacy run, launches no Dagger call for it,
// leaves it as it was, and goes on with the next run (design.md, interface
// sheet, "Legacy removal").
func TestServeDoesNotLaunchAStoredLegacyRun(t *testing.T) {
	root := fakeWorkflowsEnv(t)
	home := os.Getenv("LOOM_HOME")

	// The module of the legacy run answers from files, through
	// fake-dagger.sh, so a loom that still launches it leaves calls.log.
	module := filepath.Join(t.TempDir(), "stub")
	legacyModule(t, module)
	writeTestFile(t, filepath.Join(module, "scope.json"), `{"outcome": "done", "output": {}}`)
	writeTestFile(t, filepath.Join(module, "write.json"), `{"outcome": "done", "output": {}}`)

	var topology kernel.Topology
	if err := json.Unmarshal([]byte(legacyList), &topology); err != nil {
		t.Fatal(err)
	}
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	legacy := kernel.NewRun(kernel.NewRunID(), module, strings.Repeat("a", 64), topology, []byte(`{"question": "why is the sky blue?"}`))
	legacy.State, legacy.Status, legacy.Visits = "scope", kernel.Ready, map[string]int{"scope": 1}
	if err := store.CreateRun(legacy); err != nil {
		t.Fatal(err)
	}
	store.Close()

	writeFakeWorkflow(t, filepath.Join(root, "plain"), noFeedbackTopology, fakeModules{
		"write": {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
	})
	next := startRun(t, "plain", "why is the sea blue?")

	printed, err := serveDrainPrinting(t)

	got := printed
	if err != nil {
		got += err.Error()
	}
	if !strings.Contains(got, legacy.ID) {
		t.Errorf("loom serve printed no error that names the legacy run %s; it printed %q (error %v)", legacy.ID, printed, err)
	}
	if log, err := os.ReadFile(filepath.Join(module, "calls.log")); err == nil {
		t.Errorf("loom serve launched a Dagger call for the legacy run:\n%s", log)
	}

	store, err = kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	kept, ok, err := store.Get(legacy.ID)
	if err != nil || !ok {
		t.Fatalf("the legacy run %s: found %v, err %v", legacy.ID, ok, err)
	}
	if kept.Status != kernel.Ready || kept.State != "scope" || kept.Launches != 0 {
		t.Errorf("the legacy run is %s at %s after %d launches, want ready at scope after 0", kept.Status, kept.State, kept.Launches)
	}
	entries, err := store.Journal(legacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Event != kernel.EventRunStart {
		var events []string
		for _, e := range entries {
			events = append(events, e.Event+" "+e.Step)
		}
		t.Errorf("the journal of the legacy run is %q, want its start record only", events)
	}

	if got := statusOf(t, next); got != "delivered" {
		t.Errorf("the run %s of the workflow folder after the legacy run is %s, want delivered: loom serve did not go on", next, got)
	}
}

// serveDrainPrinting runs loom serve --drain with a time limit, and returns
// what it printed on its output and on stderr, with the error it returned.
func serveDrainPrinting(t *testing.T) (string, error) {
	t.Helper()
	stderr, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}
	defer stderr.Close()
	saved := os.Stderr
	os.Stderr = stderr
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	var out strings.Builder
	serveErr := run(ctx, []string{"serve", "--drain"}, &out)
	cancel()
	os.Stderr = saved
	printed, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatal(err)
	}
	return out.String() + string(printed), serveErr
}
