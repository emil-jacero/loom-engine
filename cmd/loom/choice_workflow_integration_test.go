//go:build integration

package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the workflow folder workflows/choice, as loom
// start does on a local machine (change migrate-workflows-to-manifests,
// slice S1). They never serve it, as in feedback_fields_integration_test.go,
// so no step is launched and no model is called. The launch of the step
// decide on the local Dagger engine is tested in
// internal/kernel/choice_integration_test.go.

// choiceQuestion is a question of the form that the choice workflow takes:
// one JSON object with a question text and lettered options.
const choiceQuestion = `{"question": "Where does the list of runs live?", "options": {"a": "In the store.", "b": "In a file of its own.", "c": "In memory."}}`

// choiceRepoRoot returns the root of the repo, which holds workflows/ and
// modules/.
func choiceRepoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// choiceWorkflowEnv points loom at the workflow folders of the repo, and
// LOOM_MODULES at an empty folder, so that the name choice can only resolve
// to workflows/choice and never to a legacy module. The current folder is
// the root of the repo, so that the path workflows/choice resolves as a
// person at the root types it.
func choiceWorkflowEnv(t *testing.T) {
	t.Helper()
	root := choiceRepoRoot(t)
	t.Chdir(root)
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_WORKFLOWS", filepath.Join(root, "workflows"))
	t.Setenv("LOOM_MODULES", t.TempDir())
	t.Setenv("LOOM_DAGGER", "dagger")
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
}

// startChoiceRun starts a run of the choice workflow, named as workflow, and
// returns its id. It fails the test when loom start prints no run id.
func startChoiceRun(t *testing.T, workflow string, args ...string) string {
	t.Helper()
	id := startRun(t, append(append([]string{workflow}, args...), choiceQuestion)...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
	}
	return id
}

// tokens splits a line into its words, so that a single letter is found as
// a value and not as a part of a word.
func tokens(line string) []string {
	return regexp.MustCompile(`[A-Za-z0-9_.-]+`).FindAllString(line, -1)
}

// Done when: loom check choice passes.
// Requirement: The choice workflow declares one step, its answer and its slot.
func TestChoiceWorkflowPassesLoomCheck(t *testing.T) {
	choiceWorkflowEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	out, err := runCheck(t, "choice")
	if err != nil {
		t.Fatalf("loom check choice failed: %v", err)
	}
	if !slices.Contains(tokens(out), "choice") {
		t.Errorf("loom check choice does not name the workflow choice: %q", out)
	}
}

// choiceManifest is the part of workflow.json that the requirement names.
type choiceManifest struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
	Entry  string `json:"entry"`
	Steps  map[string]struct {
		Kind   string            `json:"kind"`
		Module string            `json:"module"`
		On     map[string]string `json:"on"`
	} `json:"steps"`
	Slots map[string]struct {
		Description string `json:"description"`
	} `json:"slots"`
}

// Requirement: The choice workflow declares one step, its answer and its
// slot. workflows/choice/workflow.json is a loom.workflow/v1 manifest named
// choice, with the entry decide, one agent step decide on ./modules/decide
// that goes on done to deliver, no gate, and the slot recall with a
// description.
func TestChoiceWorkflowManifestDeclaresOneStepAndTheSlotRecall(t *testing.T) {
	path := filepath.Join(choiceRepoRoot(t), "workflows", "choice", "workflow.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the choice workflow has no manifest: %v", err)
	}
	var m choiceManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("workflows/choice/workflow.json is no JSON object: %v", err)
	}
	if m.Schema != "loom.workflow/v1" || m.Name != "choice" || m.Entry != "decide" {
		t.Errorf("the manifest has schema %q, name %q and entry %q, want loom.workflow/v1, choice and decide", m.Schema, m.Name, m.Entry)
	}
	var ids []string
	for id := range m.Steps {
		ids = append(ids, id)
	}
	if !slices.Equal(ids, []string{"decide"}) {
		t.Fatalf("the manifest has the steps %v, want the one step decide and no gate", ids)
	}
	decide := m.Steps["decide"]
	if decide.Kind != "agent" || decide.Module != "./modules/decide" {
		t.Errorf("the step decide has kind %q and module %q, want agent and ./modules/decide", decide.Kind, decide.Module)
	}
	if want := map[string]string{"done": "deliver"}; !maps.Equal(decide.On, want) {
		t.Errorf("the step decide goes on %v, want %v", decide.On, want)
	}
	recall, ok := m.Slots["recall"]
	if !ok || len(m.Slots) != 1 {
		t.Fatalf("the manifest declares the slots %v, want the one slot recall", m.Slots)
	}
	if strings.TrimSpace(recall.Description) == "" {
		t.Errorf("the slot recall has no description")
	}
}

// Scenario: A run of the choice workflow starts.
// Done when: on a local engine, loom start choice and loom start
// workflows/choice each create a run, and loom status shows it with the
// workflow choice.
func TestChoiceWorkflowRunStarts(t *testing.T) {
	for _, workflow := range []string{"choice", "workflows/choice"} {
		t.Run(strings.ReplaceAll(workflow, "/", "_"), func(t *testing.T) {
			choiceWorkflowEnv(t)
			id := startChoiceRun(t, workflow)
			status := loom(t, "status")
			var line string
			for l := range strings.SplitSeq(status, "\n") {
				if strings.HasPrefix(l, id) {
					line = l
				}
			}
			if line == "" {
				t.Fatalf("loom status does not list the run %s:\n%s", id, status)
			}
			if !slices.Contains(tokens(line), "choice") {
				t.Errorf("loom status does not show the run %s with the workflow choice: %q", id, line)
			}
		})
	}
}

// Scenario: The field of the letter is listed.
// Done when: loom feedback fields lists the field choice of answer.json with
// its four letters.
func TestChoiceWorkflowFieldOfTheLetterIsListed(t *testing.T) {
	choiceWorkflowEnv(t)
	id := startChoiceRun(t, "choice")
	got := loom(t, "feedback", "fields", id)
	art := strings.Index(got, "answer.json")
	if art < 0 {
		t.Fatalf("loom feedback fields does not name answer.json:\n%s", got)
	}
	var field string
	for l := range strings.SplitSeq(got[art+len("answer.json"):], "\n") {
		if slices.Contains(tokens(l), "choice") {
			field = l
			break
		}
	}
	if field == "" {
		t.Fatalf("loom feedback fields names no field choice under answer.json:\n%s", got)
	}
	var letters []string
	for _, w := range tokens(field) {
		if len(w) == 1 {
			letters = append(letters, w)
		}
	}
	slices.Sort(letters)
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(letters, want) {
		t.Errorf("the field choice has the values %v, want %v: %q", letters, want, field)
	}
}

// Scenario: A run binds the slot recall.
// Done when: a run started with --slot recall=<name> names the slot with the
// project artifact and its revision.
func TestChoiceWorkflowRunBindsTheSlotRecall(t *testing.T) {
	choiceWorkflowEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startChoiceRun(t, "choice", "--slot", "recall=team-lessons")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}

// Done when: modules/choice is gone, and dagger.toml names no scope for it.
func TestChoiceWorkflowLegacyModuleIsGone(t *testing.T) {
	root := choiceRepoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "modules", "choice")); !os.IsNotExist(err) {
		t.Errorf("modules/choice still exists (stat error %v), want it gone", err)
	}
	toml, err := os.ReadFile(filepath.Join(root, "dagger.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(toml), `"modules/choice"`) {
		t.Errorf("dagger.toml still names the scope modules/choice")
	}
}
