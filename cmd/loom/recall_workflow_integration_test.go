//go:build integration

package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// These tests read the manifest of the workflow folder workflows/recall, and
// start a run of it, as loom start does on a local machine (change
// migrate-workflows-to-manifests, slice S3). They never serve the run, as in
// cve_workflow_integration_test.go, whose helpers they use, so no step is
// launched and no model is called. The launch of the step distill on the
// local Dagger engine is tested in internal/kernel/recall_integration_test.go.

// statusLine returns the one line of loom status <run> whose first word is
// the given word, split into its words. It fails the test when there is not
// exactly one.
func statusLine(t *testing.T, id, word string) []string {
	t.Helper()
	var lines [][]string
	for line := range strings.SplitSeq(loom(t, "status", id), "\n") {
		if w := tokens(line); len(w) > 0 && w[0] == word {
			lines = append(lines, w)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("loom status %s prints %d lines that start with %s, want 1:\n%s", id, len(lines), word, loom(t, "status", id))
	}
	return lines[0]
}

// recallStep is a step of workflows/recall/workflow.json: the fields that
// the requirements of the recall workflow name, for the step distill and for
// the gate review.
type recallStep struct {
	Kind      string            `json:"kind"`
	Module    string            `json:"module"`
	Snapshot  string            `json:"snapshot"`
	MaxVisits int               `json:"max_visits"`
	Answers   []string          `json:"answers"`
	On        map[string]string `json:"on"`
	Methods   json.RawMessage   `json:"methods"`
	GateKind  string            `json:"gate_kind"`
	Shows     []string          `json:"shows"`
	Page      *struct {
		Module   string            `json:"module"`
		Function string            `json:"function"`
		Results  map[string]string `json:"results"`
	} `json:"page"`
}

// recallManifest is the part of workflows/recall/workflow.json that the
// requirements of the recall workflow name.
type recallManifest struct {
	Schema   string                `json:"schema"`
	Name     string                `json:"name"`
	Entry    string                `json:"entry"`
	Steps    map[string]recallStep `json:"steps"`
	Snapshot *struct {
		Description string `json:"description"`
	} `json:"snapshot"`
	Memory map[string]struct {
		Description string `json:"description"`
		Write       bool   `json:"write"`
	} `json:"memory"`
}

// readRecallManifest reads workflows/recall/workflow.json. It fails the test
// when the folder has no manifest or the manifest is no JSON object.
func readRecallManifest(t *testing.T) recallManifest {
	t.Helper()
	path := filepath.Join(repoRoot(t), "workflows", "recall", "workflow.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the workflow folder workflows/recall has no manifest: %v", err)
	}
	var m recallManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("workflows/recall/workflow.json is no JSON object: %v", err)
	}
	return m
}

// recallStepOf returns the step with the id of workflows/recall/workflow.json.
// It fails the test when the manifest has no such step.
func recallStepOf(t *testing.T, id string) recallStep {
	t.Helper()
	m := readRecallManifest(t)
	s, ok := m.Steps[id]
	if !ok {
		t.Fatalf("workflows/recall/workflow.json has no step %s: it has the steps %v", id, slices.Sorted(maps.Keys(m.Steps)))
	}
	return s
}

// Done when: loom check recall passes.
// Requirement: A person starts a run of the recall workflow.
func TestRecallWorkflowPassesLoomCheck(t *testing.T) {
	workflowFoldersEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	out, err := runCheck(t, "recall")
	if err != nil {
		t.Fatalf("loom check recall failed: %v", err)
	}
	if !slices.Contains(tokens(out), "recall") {
		t.Errorf("loom check recall does not name the workflow recall: %q", out)
	}
}

// Requirement: A person starts a run of the recall workflow.
// workflows/recall/workflow.json is a loom.workflow/v1 manifest named recall,
// that declares a snapshot, the memory recall with write, the entry distill,
// and the agent step distill on ./modules/distill with the snapshot argument
// folder, which goes on done to the gate review, and on escalate to the end.
func TestRecallWorkflowManifestDeclaresTheSnapshotTheMemoryAndTheStepDistill(t *testing.T) {
	// Scenario: A run starts with a new name for its lessons
	// Fails when: workflows/recall/workflow.json declares no memory recall
	// with write and a description under the key memory.
	m := readRecallManifest(t)
	if m.Schema != "loom.workflow/v1" || m.Name != "recall" || m.Entry != "distill" {
		t.Errorf("the manifest has schema %q, name %q and entry %q, want loom.workflow/v1, recall and distill", m.Schema, m.Name, m.Entry)
	}
	if m.Snapshot == nil || strings.TrimSpace(m.Snapshot.Description) == "" {
		t.Errorf("the manifest declares no snapshot with a description: %+v", m.Snapshot)
	}
	recall, ok := m.Memory["recall"]
	switch {
	case !ok || len(m.Memory) != 1:
		t.Errorf("the manifest declares the memory %v, want the one memory recall", slices.Sorted(maps.Keys(m.Memory)))
	case !recall.Write:
		t.Errorf("the memory recall has no write, want write")
	case strings.TrimSpace(recall.Description) == "":
		t.Errorf("the memory recall has no description")
	}
	distill, ok := m.Steps["distill"]
	if !ok {
		t.Fatalf("the manifest has no step distill: it has the steps %v", slices.Sorted(maps.Keys(m.Steps)))
	}
	if distill.Kind != "agent" || distill.Module != "./modules/distill" || distill.Snapshot != "folder" {
		t.Errorf("the step distill has kind %q, module %q and snapshot %q, want agent, ./modules/distill and folder", distill.Kind, distill.Module, distill.Snapshot)
	}
	if want := map[string]string{"done": "review", "escalate": "deliver"}; !maps.Equal(distill.On, want) {
		t.Errorf("the step distill goes on %v, want %v", distill.On, want)
	}
}

// Scenario: The gate has the answers approve and revise.
func TestRecallWorkflowGateHasTheAnswersApproveAndRevise(t *testing.T) {
	review := recallStepOf(t, "review")
	if review.Kind != "gate" {
		t.Errorf("the step review has the kind %q, want gate", review.Kind)
	}
	if want := []string{"approve", "revise"}; !slices.Equal(review.Answers, want) {
		t.Errorf("the gate review declares the answers %v, want %v and no other answer", review.Answers, want)
	}
}

// Scenario: Approve delivers the run.
func TestRecallWorkflowApproveDeliversTheRun(t *testing.T) {
	review := recallStepOf(t, "review")
	if got := review.On["approve"]; got != "deliver" {
		t.Errorf("the gate review maps approve to %q, want deliver", got)
	}
}

// Scenario: Revise goes back to the step distill.
func TestRecallWorkflowReviseGoesBackToTheStepDistill(t *testing.T) {
	review := recallStepOf(t, "review")
	if got := review.On["revise"]; got != "distill" {
		t.Errorf("the gate review maps revise to %q, want distill", got)
	}
}

func TestRecallWorkflowGateListsTheCommandLineAndAPageThatShowsTheReviewText(t *testing.T) {
	// Scenario: The gate lists the command line and a page that shows the review text
	// Fails when: the gate review of workflows/recall still lists methods, or is not a review that shows review.md with a page of ../../modules/plannotator that maps approve to approve and feedback to revise
	review := recallStepOf(t, "review")
	if review.Methods != nil {
		t.Errorf("the gate review lists the methods %s, want none", review.Methods)
	}
	if review.GateKind != "review" || !slices.Equal(review.Shows, []string{"review.md"}) {
		t.Errorf("the gate review is of the gate kind %q and shows %v, want review and [review.md]", review.GateKind, review.Shows)
	}
	if review.Page == nil {
		t.Fatalf("the gate review names no page")
	}
	if review.Page.Module != "../../modules/plannotator" {
		t.Errorf("the page of review points to %q, want ../../modules/plannotator", review.Page.Module)
	}
	if want := map[string]string{"approve": "approve", "feedback": "revise"}; !maps.Equal(review.Page.Results, want) {
		t.Errorf("the page of review maps the results %v, want %v", review.Page.Results, want)
	}
}

// Scenario: The gate says what it asks.
func TestRecallAndDeepResearchAskInWords(t *testing.T) {
	for name, giver := range map[string]string{"recall": "distill", "deep-research": "scope"} {
		wf, err := kernel.LoadWorkflow(filepath.Join("..", "..", "workflows", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range wf.Topology.Steps {
			if s.Kind == kernel.KindGate && (s.Title == "" || s.Asks == nil || *s.Asks != kernel.Take{Step: giver, Name: "asks"}) {
				t.Errorf("the gate %s of %s has the title %q and asks with %+v, want words of its own and asks of %s", s.ID, name, s.Title, s.Asks, giver)
			}
		}
	}
}

// Scenario: The step distill has a limit of three visits.
func TestRecallWorkflowStepDistillHasALimitOfThreeVisits(t *testing.T) {
	if got := recallStepOf(t, "distill").MaxVisits; got != 3 {
		t.Errorf("the step distill holds max_visits %d, want 3", got)
	}
}

// On a local engine, loom start recall <workflow that has a run> --memory
// recall=<new name>, and loom start workflows/recall with the same
// arguments, each create a run, and loom status <run> shows the workflow
// recall, the state distill, the memory recall with that name and no
// revision, and the snapshot line with the named workflow.
//
// The workflow to learn from is the real CVE workflow, the folder
// workflows/cve: one run of it is started and never served. The store
// under LOOM_HOME is new, so no project artifact has the name new-lessons.
// The name recall resolves to workflows/recall.
func TestRecallWorkflowRunStartsWithANewNameForItsLessons(t *testing.T) {
	// Scenario: A run starts with a new name for its lessons
	// Fails when: loom start recall does not take --memory recall=new-lessons,
	// or loom status prints no line that starts with memory and names the
	// memory recall with new-lessons and no revision.
	for _, workflow := range []string{"recall", "workflows/recall"} {
		t.Run(strings.ReplaceAll(workflow, "/", "_"), func(t *testing.T) {
			workflowFoldersEnv(t)
			startCVERun(t, "cve")

			id := startRun(t, workflow, "cve-severity", "--memory", "recall=new-lessons")
			if !strings.HasPrefix(id, "r-") {
				t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
			}

			if got, want := statusLine(t, id, "workflow"), []string{"workflow", "recall"}; !slices.Equal(got, want) {
				t.Errorf("loom status shows the workflow line %q, want %q", got, want)
			}
			if got, want := statusLine(t, id, "state"), []string{"state", "distill"}; !slices.Equal(got, want) {
				t.Errorf("loom status shows the state line %q, want %q", got, want)
			}

			memory := statusLine(t, id, "memory")
			if !slices.Contains(memory, "recall") || !slices.Contains(memory, "new-lessons") {
				t.Errorf("the memory line does not name the memory recall and the name new-lessons: %q", memory)
			}
			// A bound revision has a digest.
			if slices.Contains(memory, "digest") {
				t.Errorf("the memory line names a revision, want none: %q", memory)
			}
			if !slices.Contains(memory, "no") || !slices.Contains(memory, "revision") {
				t.Errorf("the memory line does not say that new-lessons has no revision: %q", memory)
			}

			snapshot := statusLine(t, id, "snapshot")
			if len(snapshot) < 2 || snapshot[1] != "cve-severity" {
				t.Errorf("the snapshot line does not name the workflow cve-severity: %q", snapshot)
			}
		})
	}
}

// Done when: modules/recall is gone, and dagger.toml names no scope for it.
func TestRecallWorkflowLegacyModuleIsGone(t *testing.T) {
	mustBeGoneWithItsScope(t, "recall")
}
