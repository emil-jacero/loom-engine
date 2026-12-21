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

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// stubManifestEnv configures LOOM_WORKFLOWS to point at the repository's
// workflows/ directory, so stub resolves to workflows/stub/.
func stubManifestEnv(t *testing.T) (home, workflowsDir string) {
	t.Helper()
	workflowsDir, err := filepath.Abs("../../workflows")
	if err != nil {
		t.Fatal(err)
	}
	home = t.TempDir()
	t.Setenv("LOOM_HOME", home)
	t.Setenv("LOOM_WORKFLOWS", workflowsDir)
	t.Setenv("LOOM_DAGGER", "dagger")
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	return home, workflowsDir
}

// artifactPathFromStatus extracts the file path from the line
// "artifact  <name> (<step>): <path>" in loom status output.
func artifactPathFromStatus(t *testing.T, status, name, step string) string {
	t.Helper()
	prefix := "artifact  " + name + " (" + step + "): "
	for line := range strings.SplitSeq(status, "\n") {
		if path, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSpace(path)
		}
	}
	t.Fatalf("loom status lists no %q:\n%s", prefix, status)
	return ""
}

// readRunJournal opens the SQLite store in home and returns the journal
// entries for runID.
func readRunJournal(t *testing.T, home, runID string) []kernel.Entry {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entries, err := store.Journal(runID)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// Requirement: The stub workflow runs as a manifest folder across three step modules.
// Scenario: workflows/stub passes loom check and delivers a run across three step modules.
// Done when: loom check stub and a full end-to-end workflows/stub/ run execute
// separate scope, research, and write Dagger modules on a local Dagger engine.
func TestStubManifestPassesCheckAndDeliversAcrossThreeStepModules(t *testing.T) {
	// Scenario: workflows/stub passes loom check and delivers a run across three step modules
	// Fails when: workflows/stub declares no memory recall in Topology.Memory,
	// or loom start stub does not take --memory recall=team-lessons.
	home, workflowsDir := stubManifestEnv(t)
	stubDir := filepath.Join(workflowsDir, "stub")

	// 1. loom check stub succeeds without creating loom.db or any state.
	checkOut, err := runCheck(t, "stub")
	if err != nil {
		t.Fatalf("loom check stub failed: %v", err)
	}
	if strings.TrimSpace(checkOut) == "" {
		t.Errorf("loom check stub printed nothing, want confirmation that workflow is valid")
	}
	assertNoStateCreated(t, home)

	// 2. workflows/stub/ holds workflow.json and three standalone Dagger step
	// modules (scope, research, write), plus the plan gate, recall memory, and
	// feedback block of the deep-research workflow.
	for _, stepName := range []string{"scope", "research", "write"} {
		tomlPath := filepath.Join(stubDir, "modules", stepName, "dagger-module.toml")
		if info, err := os.Stat(tomlPath); err != nil || info.IsDir() {
			t.Fatalf("missing standalone Dagger module file %s (err %v)", tomlPath, err)
		}
	}
	wf, err := kernel.LoadWorkflow(stubDir)
	if err != nil {
		t.Fatalf("LoadWorkflow(%s): %v", stubDir, err)
	}
	if wf.Topology.Schema != kernel.SchemaV1 {
		t.Errorf("manifest schema = %q, want %q", wf.Topology.Schema, kernel.SchemaV1)
	}
	planStep, ok := wf.Topology.Step("plan")
	if !ok || planStep.Kind != kernel.KindGate {
		t.Fatalf("workflows/stub has no gate step %q: %+v", "plan", planStep)
	}
	if !slices.Equal(planStep.Answers, []string{"approve", "revise"}) {
		t.Errorf("plan gate answers = %v, want [approve revise]", planStep.Answers)
	}
	if planStep.On["approve"] != "research" || planStep.On["revise"] != "scope" {
		t.Errorf("plan gate transitions = %v, want approve->research and revise->scope", planStep.On)
	}
	if _, ok := wf.Topology.Memory["recall"]; !ok {
		t.Errorf("workflows/stub does not declare memory %q: %+v", "recall", wf.Topology.Memory)
	}

	// 3. Start a run and verify feedback fields and pinned step modules in loom.run.start.
	const question = "Why is the sky blue?"
	id := strings.TrimSpace(loom(t, "start", "stub", question))
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start stub printed no run id: %q", id)
	}

	fields := loom(t, "feedback", "fields", id)
	checkFieldsOutput(t, "workflows/stub feedback fields", fields)
	hasReportMethods := false
	for line := range strings.SplitSeq(underArtifact(t, fields, "report.md"), "\n") {
		if commandWord.MatchString(line) && strings.Contains(line, "annotate") {
			hasReportMethods = true
			break
		}
	}
	if !hasReportMethods {
		t.Errorf("workflows/stub feedback fields do not list command and annotate methods under report.md:\n%s", fields)
	}

	startEntries := readRunJournal(t, home, id)
	var startBody struct {
		Modules map[string]kernel.PinnedModule `json:"modules"`
	}
	foundStart := false
	for _, e := range startEntries {
		if e.Event == kernel.EventRunStart {
			foundStart = true
			if err := json.Unmarshal(e.Body, &startBody); err != nil {
				t.Fatalf("unmarshal loom.run.start: %v", err)
			}
		}
	}
	if !foundStart {
		t.Fatalf("run %s has no loom.run.start journal entry", id)
	}
	seenRefs := map[string]string{}
	for _, stepName := range []string{"scope", "research", "write"} {
		wantDir, err := filepath.Abs(filepath.Join(stubDir, "modules", stepName))
		if err != nil {
			t.Fatal(err)
		}
		got, ok := startBody.Modules[stepName]
		if !ok {
			t.Fatalf("loom.run.start modules missing step %q: %+v", stepName, startBody.Modules)
		}
		if got.Ref != wantDir {
			t.Errorf("pinned module for %s = %q, want %q", stepName, got.Ref, wantDir)
		}
		if len(got.Digest) != 64 {
			t.Errorf("pinned module digest for %s = %q (len %d), want 64-char sha256 hex", stepName, got.Digest, len(got.Digest))
		}
		if prev, dup := seenRefs[got.Ref]; dup {
			t.Errorf("step %s shares module ref %q with step %s, want three separate Dagger modules", stepName, got.Ref, prev)
		}
		seenRefs[got.Ref] = stepName
	}

	// 4. Serve until the run pauses at gate plan with plan.md.
	loom(t, "serve", "--drain")
	atGate := loom(t, "status", id)
	if !strings.Contains(atGate, "status    waiting") || !strings.Contains(atGate, "state     plan") {
		t.Fatalf("run did not pause at plan gate:\n%s", atGate)
	}
	if !strings.Contains(atGate, "answers   approve, revise") {
		t.Errorf("status at plan gate does not list approve, revise:\n%s", atGate)
	}
	hasGateMethods := false
	for line := range strings.SplitSeq(atGate, "\n") {
		if strings.HasPrefix(line, "methods") && commandWord.MatchString(line) && strings.Contains(line, "annotate") {
			hasGateMethods = true
			break
		}
	}
	if !hasGateMethods {
		t.Errorf("status at plan gate does not list command and annotate methods:\n%s", atGate)
	}
	planPath := artifactPathFromStatus(t, atGate, "plan.md", "scope")
	planBytes, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatalf("read plan.md at %s: %v", planPath, err)
	}
	if !strings.Contains(string(planBytes), question) {
		t.Errorf("plan.md does not mention question %q:\n%s", question, planBytes)
	}

	// 5. Approve plan and drain: research and write run as separate Dagger
	// modules and deliver report.md.
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")

	delivered := loom(t, "status", id)
	if !strings.Contains(delivered, "status    delivered") {
		t.Fatalf("run did not end as delivered:\n%s", delivered)
	}
	reportPath := artifactPathFromStatus(t, delivered, "report.md", "write")
	reportBytes, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("read report.md at %s: %v", reportPath, err)
	}
	if !strings.Contains(string(reportBytes), "# "+question) {
		t.Errorf("report.md does not contain report heading %q:\n%s", "# "+question, reportBytes)
	}

	// Verify all three step modules completed as done in order.
	entries := readRunJournal(t, home, id)
	var endedSteps []string
	for _, e := range entries {
		if e.Event != kernel.EventStepEnd {
			continue
		}
		var attrs struct {
			Outcome kernel.Outcome `json:"outcome"`
		}
		if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
			t.Fatalf("unmarshal loom.step.end attrs (seq %d): %v", e.Seq, err)
		}
		if attrs.Outcome != kernel.Done {
			t.Errorf("step %s ended as %q, want %q", e.Step, attrs.Outcome, kernel.Done)
		}
		endedSteps = append(endedSteps, e.Step)
	}
	wantSteps := []string{"scope", "research", "write"}
	if !slices.Equal(endedSteps, wantSteps) {
		t.Errorf("completed steps = %v, want %v", endedSteps, wantSteps)
	}

	// 6. Verify workflows/stub binds the declared recall memory at loom start.
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	memoryID := startRun(t, "stub", "--memory", "recall=team-lessons", question)
	if !strings.HasPrefix(memoryID, "r-") {
		t.Fatalf("loom start stub --memory recall=team-lessons printed no run id: %q", memoryID)
	}
	mustContain(t, "the memory line of workflows/stub", memoryLine(t, memoryID, "team-lessons"), "memory", "recall")
}

// Scenario: workflows/stub passes step config through bundle.config.
// WHEN a manifest sets "config" on a step pointing to workflows/stub/modules/scope
// THEN the step executes run and receives the "config" object in its bundle.
func TestStubManifestPassesStepConfigThroughBundleConfig(t *testing.T) {
	// Scenario: workflows/stub passes step config through bundle.config
	// Fails when: the step module scope of workflows/stub no longer receives
	// the config of its step.
	// Guard: the rename does not touch the config of a step.
	scopeModuleDir, err := filepath.Abs("../../workflows/stub/modules/scope")
	if err != nil {
		t.Fatal(err)
	}

	workflowsDir := t.TempDir()
	wfDir := filepath.Join(workflowsDir, "stub-config-test")
	moduleJSON, err := json.Marshal(scopeModuleDir)
	if err != nil {
		t.Fatal(err)
	}
	manifest := `{
		"schema": "loom.workflow/v1",
		"name": "stub-config-test",
		"entry": "scope",
		"steps": {
			"scope": {
				"kind": "agent",
				"module": ` + string(moduleJSON) + `,
				"config": {
					"model": "stub-model",
					"max_steps": 4
				},
				"on": {
					"done": "deliver"
				}
			}
		}
	}`
	writeTestFile(t, filepath.Join(wfDir, "workflow.json"), manifest)

	home := t.TempDir()
	t.Setenv("LOOM_HOME", home)
	t.Setenv("LOOM_WORKFLOWS", workflowsDir)
	t.Setenv("LOOM_DAGGER", "dagger")
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")

	if _, err := runCheck(t, "stub-config-test"); err != nil {
		t.Fatalf("loom check stub-config-test failed: %v", err)
	}
	assertNoStateCreated(t, home)

	id := strings.TrimSpace(loom(t, "start", "stub-config-test", "Why is the sky blue?"))
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start stub-config-test printed no run id: %q", id)
	}

	loom(t, "serve", "--drain")
	status := loom(t, "status", id)
	if !strings.Contains(status, "status    delivered") {
		t.Fatalf("run did not end as delivered:\n%s", status)
	}

	wantConfig := map[string]any{
		"model":     "stub-model",
		"max_steps": float64(4),
	}

	entries := readRunJournal(t, home, id)
	var sawStart, sawEnd bool
	for _, e := range entries {
		if e.Step != "scope" {
			continue
		}
		switch e.Event {
		case kernel.EventStepStart:
			sawStart = true
			var bundle map[string]any
			if err := json.Unmarshal(e.Body, &bundle); err != nil {
				t.Fatalf("unmarshal loom.step.start bundle: %v", err)
			}
			if !reflect.DeepEqual(bundle["config"], wantConfig) {
				t.Errorf("loom.step.start bundle.config = %#v, want %#v", bundle["config"], wantConfig)
			}
		case kernel.EventStepEnd:
			sawEnd = true
			var attrs struct {
				Outcome kernel.Outcome `json:"outcome"`
			}
			if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
				t.Fatalf("unmarshal loom.step.end attrs: %v", err)
			}
			if attrs.Outcome != kernel.Done {
				t.Errorf("scope outcome = %q, want %q", attrs.Outcome, kernel.Done)
			}
			var body struct {
				Output map[string]any `json:"output"`
			}
			if err := json.Unmarshal(e.Body, &body); err != nil {
				t.Fatalf("unmarshal loom.step.end body: %v", err)
			}
			if !reflect.DeepEqual(body.Output["config"], wantConfig) {
				t.Errorf("scope output.config = %#v, want %#v (echoed from bundle.config)", body.Output["config"], wantConfig)
			}
		}
	}
	if !sawStart {
		t.Errorf("journal for %s has no loom.step.start for scope", id)
	}
	if !sawEnd {
		t.Errorf("journal for %s has no loom.step.end for scope", id)
	}
}
