//go:build integration

package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These tests read the manifest of the workflow folder
// workflows/deep-research, its three step modules and their Dagger scopes,
// and start a run of it, as loom start does on a local machine (spec
// deep-research-workflow of the change migrate-workflows-to-manifests, slice
// S4). They never serve the run, as in cve_workflow_integration_test.go,
// whose helpers they use, so no step is launched and no model is called. The
// launch of each step module on the local Dagger engine is tested in
// internal/kernel/research_integration_test.go.
//
// The expected manifest is the topology that modules/research declared: the
// agent step scope with a limit of three visits, the gate plan with the
// answers approve and revise as a review that shows plan.md with the page
// of modules/plannotator,
// the agent step research with the secret search_key from BRAVE_API_KEY, the
// agent step write, the feedback block of report.md and the memory recall.

// deepResearchSteps are the three agent steps, each on a step module of its
// own under workflows/deep-research/modules.
var deepResearchSteps = []string{"scope", "research", "write"}

// deepResearchMethod is a method of a gate or of an artifact in the manifest.
type deepResearchMethod struct {
	Kind    string            `json:"kind"`
	Module  string            `json:"module"`
	Inputs  []string          `json:"inputs"`
	Results map[string]string `json:"results"`
}

// deepResearchStep is a step of workflows/deep-research/workflow.json.
type deepResearchStep struct {
	Kind      string               `json:"kind"`
	Module    string               `json:"module"`
	MaxVisits int                  `json:"max_visits"`
	Secrets   map[string]string    `json:"secrets"`
	Answers   []string             `json:"answers"`
	Methods   []deepResearchMethod `json:"methods"`
	On        map[string]string    `json:"on"`
	GateKind  string               `json:"gate_kind"`
	Shows     []string             `json:"shows"`
	Page      *deepResearchPage    `json:"page"`
}

// deepResearchPage is the page of a review gate in the manifest.
type deepResearchPage struct {
	Module   string            `json:"module"`
	Function string            `json:"function"`
	Results  map[string]string `json:"results"`
}

// deepResearchManifest is the part of workflows/deep-research/workflow.json
// that the requirement of the deep-research workflow names.
type deepResearchManifest struct {
	Schema   string                      `json:"schema"`
	Name     string                      `json:"name"`
	Entry    string                      `json:"entry"`
	Steps    map[string]deepResearchStep `json:"steps"`
	Feedback struct {
		Scopes    map[string]string `json:"scopes"`
		Artifacts map[string]struct {
			Ratings json.RawMessage      `json:"ratings"`
			Methods []deepResearchMethod `json:"methods"`
		} `json:"artifacts"`
	} `json:"feedback"`
	Memory map[string]struct {
		Description string `json:"description"`
	} `json:"memory"`
}

// readDeepResearchManifest reads workflows/deep-research/workflow.json. It
// fails the test when the folder has no manifest or the manifest is no JSON
// object.
func readDeepResearchManifest(t *testing.T) deepResearchManifest {
	t.Helper()
	path := filepath.Join(repoRoot(t), "workflows", "deep-research", "workflow.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the workflow folder workflows/deep-research has no manifest: %v", err)
	}
	var m deepResearchManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("workflows/deep-research/workflow.json is no JSON object: %v", err)
	}
	return m
}

// deepResearchStepOf returns the step with the id of the manifest. It fails
// the test when the manifest has no such step.
func deepResearchStepOf(t *testing.T, m deepResearchManifest, id string) deepResearchStep {
	t.Helper()
	s, ok := m.Steps[id]
	if !ok {
		t.Fatalf("workflows/deep-research/workflow.json has no step %s: it has the steps %v", id, slices.Sorted(maps.Keys(m.Steps)))
	}
	return s
}

// tomlQuoted matches each text in double quotes on a line of a TOML file.
var tomlQuoted = regexp.MustCompile(`"([^"]*)"`)

// tomlList returns the texts of the list that a line `key = [...]` of the
// table holds, in the TOML file at path, and whether the table has that key.
// The table is the lines from its header to the next header. It fails the
// test when the file has no such table. A list on one line is the form that
// dagger.toml and the pyproject.toml of each module use.
func tomlList(t *testing.T, path, header, key string) ([]string, bool) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	in := false
	found := false
	for line := range strings.SplitSeq(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && !strings.HasPrefix(line, "[\"") {
			if in {
				break
			}
			in = line == header
			found = found || in
			continue
		}
		if !in {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(name) != key {
			continue
		}
		var list []string
		for _, m := range tomlQuoted.FindAllStringSubmatch(value, -1) {
			list = append(list, m[1])
		}
		return list, true
	}
	if !found {
		rel, _ := filepath.Rel(repoRoot(t), path)
		t.Fatalf("%s has no table %s", rel, header)
	}
	return nil, false
}

// Done when: loom check deep-research passes.
// Scenario: deep-research passes loom check and starts as a manifest
// workflow (loom check exits 0).
func TestDeepResearchWorkflowPassesLoomCheck(t *testing.T) {
	// Scenario: deep-research passes loom check and starts as a manifest workflow
	// Fails when: loom check refuses workflows/deep-research once its
	// manifest says memory.
	// Guard: loom check passes before and after the rename.
	workflowFoldersEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	out, err := runCheck(t, "deep-research")
	if err != nil {
		t.Fatalf("loom check deep-research failed: %v", err)
	}
	if !slices.Contains(tokens(out), "deep-research") {
		t.Errorf("loom check deep-research does not name the workflow deep-research: %q", out)
	}
}

// Requirement: Deep research runs as a manifest folder split across three
// step modules. workflows/deep-research/workflow.json is a loom.workflow/v1
// manifest named deep-research with the entry scope, whose agent steps scope,
// research and write each run on their own step module, ./modules/<step>.
func TestDeepResearchWorkflowManifestPutsEachAgentStepOnItsOwnStepModule(t *testing.T) {
	m := readDeepResearchManifest(t)
	if m.Schema != "loom.workflow/v1" || m.Name != "deep-research" || m.Entry != "scope" {
		t.Errorf("the manifest has schema %q, name %q and entry %q, want loom.workflow/v1, deep-research and scope", m.Schema, m.Name, m.Entry)
	}
	if ids, want := slices.Sorted(maps.Keys(m.Steps)), []string{"plan", "research", "scope", "write"}; !slices.Equal(ids, want) {
		t.Errorf("the manifest has the steps %v, want %v", ids, want)
	}
	for _, id := range deepResearchSteps {
		s := deepResearchStepOf(t, m, id)
		if s.Kind != "agent" || s.Module != "./modules/"+id {
			t.Errorf("the step %s has kind %q and module %q, want agent and ./modules/%s", id, s.Kind, s.Module, id)
		}
	}
}

// Requirement: the steps go as the topology of modules/research declared
// them. scope goes on done to the gate plan and may run three times; approve
// at plan goes on to research and revise back to scope; research goes on to
// write, and write delivers the run.
func TestDeepResearchWorkflowManifestKeepsTheOrderOfTheSteps(t *testing.T) {
	m := readDeepResearchManifest(t)
	want := map[string]map[string]string{
		"scope":    {"done": "plan"},
		"plan":     {"approve": "research", "revise": "scope"},
		"research": {"done": "write"},
		"write":    {"done": "deliver"},
	}
	for _, id := range []string{"scope", "plan", "research", "write"} {
		if got := deepResearchStepOf(t, m, id).On; !maps.Equal(got, want[id]) {
			t.Errorf("the step %s goes on %v, want %v", id, got, want[id])
		}
	}
	if got := deepResearchStepOf(t, m, "scope").MaxVisits; got != 3 {
		t.Errorf("the step scope holds max_visits %d, want 3", got)
	}
}

// Requirement: the gate plan as the topology of modules/research declared
// it: the answers approve and revise, as a review that shows plan.md with a
// page of modules/plannotator (gate-methods, "The deep-research workflow
// declares its methods").
func TestDeepResearchWorkflowManifestDeclaresTheGatePlan(t *testing.T) {
	// Scenario: A run of the deep-research workflow shows the methods of its report
	// Fails when: the gate plan of workflows/deep-research is no gate with the answers approve and revise, still lists methods, or is not a review that shows plan.md with a page of ../../modules/plannotator that maps approve to approve and feedback to revise
	plan := deepResearchStepOf(t, readDeepResearchManifest(t), "plan")
	if plan.Kind != "gate" {
		t.Errorf("the step plan has the kind %q, want gate", plan.Kind)
	}
	if want := []string{"approve", "revise"}; !slices.Equal(plan.Answers, want) {
		t.Errorf("the gate plan declares the answers %v, want %v", plan.Answers, want)
	}
	if plan.Methods != nil {
		t.Errorf("the gate plan lists the methods %+v, want none", plan.Methods)
	}
	if plan.GateKind != "review" || !slices.Equal(plan.Shows, []string{"plan.md"}) {
		t.Errorf("the gate plan is of the gate kind %q and shows %v, want review and [plan.md]", plan.GateKind, plan.Shows)
	}
	if plan.Page == nil {
		t.Fatalf("the gate plan names no page")
	}
	if plan.Page.Module != "../../modules/plannotator" {
		t.Errorf("the page of plan points to %q, want ../../modules/plannotator", plan.Page.Module)
	}
	if want := map[string]string{"approve": "approve", "feedback": "revise"}; !maps.Equal(plan.Page.Results, want) {
		t.Errorf("the page of plan maps the results %v, want %v", plan.Page.Results, want)
	}
}

// Requirement: the step research takes the secret search_key, which the
// kernel reads from BRAVE_API_KEY, as in the topology of modules/research.
// No other step takes a secret.
func TestDeepResearchWorkflowManifestGivesTheSearchKeyOnlyToResearch(t *testing.T) {
	m := readDeepResearchManifest(t)
	if got, want := deepResearchStepOf(t, m, "research").Secrets, map[string]string{"search_key": "BRAVE_API_KEY"}; !maps.Equal(got, want) {
		t.Errorf("the step research takes the secrets %v, want %v", got, want)
	}
	for _, id := range []string{"scope", "write"} {
		if got := deepResearchStepOf(t, m, id).Secrets; len(got) != 0 {
			t.Errorf("the step %s takes the secrets %v, want none", id, got)
		}
	}
}

// Requirement: the feedback block of report.md and the memory recall, as
// the topology of modules/research declared them.
func TestDeepResearchWorkflowManifestDeclaresTheFeedbackOfTheReportAndTheMemoryRecall(t *testing.T) {
	// Scenario: A run of the deep-research workflow takes the memory
	// Fails when: workflows/deep-research/workflow.json declares no memory
	// recall with a description under the key memory.
	m := readDeepResearchManifest(t)
	scopes := map[string]string{
		"sources":  "Which sources the report uses, and how it cites them.",
		"style":    "How the report is written and laid out.",
		"coverage": "Which parts of the question the report answers, and which it misses.",
	}
	if !maps.Equal(m.Feedback.Scopes, scopes) {
		t.Errorf("the feedback block declares the scopes %v, want %v", m.Feedback.Scopes, scopes)
	}
	if names := slices.Sorted(maps.Keys(m.Feedback.Artifacts)); !slices.Equal(names, []string{"report.md"}) {
		t.Fatalf("the feedback block declares the artifacts %v, want report.md", names)
	}
	report := m.Feedback.Artifacts["report.md"]
	var ratings, want any
	if err := json.Unmarshal(report.Ratings, &ratings); err != nil {
		t.Fatalf("the ratings of report.md are no JSON value: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"overall": {"scale": [1, 5], "pass": 4}, "useful": "thumbs"}`), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ratings, want) {
		t.Errorf("report.md has the ratings %s, want overall on the scale 1 to 5 with the pass mark 4, and useful as thumbs", report.Ratings)
	}
	var kinds []string
	for _, method := range report.Methods {
		kinds = append(kinds, method.Kind)
	}
	if want := []string{"command", "viewer", "annotate"}; !slices.Equal(kinds, want) {
		t.Fatalf("report.md lists the methods %v, want %v", kinds, want)
	}
	if got := report.Methods[2].Module; got != "../../modules/plannotator" {
		t.Errorf("the method annotate of report.md points to %q, want ../../modules/plannotator", got)
	}
	recall, ok := m.Memory["recall"]
	if !ok || len(m.Memory) != 1 {
		t.Fatalf("the manifest declares the memory %v, want the one memory recall", slices.Sorted(maps.Keys(m.Memory)))
	}
	if strings.TrimSpace(recall.Description) == "" {
		t.Errorf("the memory recall has no description")
	}
}

// Scenario: deep-research passes loom check and starts as a manifest
// workflow. loom start deep-research "Why is the sky blue?", and loom start
// workflows/deep-research with the same question, each create the run with
// the workflow deep-research at the state scope, with no Dagger call during
// the start: LOOM_DAGGER names a program that does not exist. The name
// resolves to the folder workflows/deep-research.
func TestDeepResearchWorkflowRunStartsAtScopeWithNoDaggerCall(t *testing.T) {
	// Scenario: deep-research passes loom check and starts as a manifest workflow
	// Fails when: loom start deep-research creates no run at the state scope
	// once its manifest says memory.
	// Guard: the run starts before and after the rename.
	for _, workflow := range []string{"deep-research", "workflows/deep-research"} {
		t.Run(strings.ReplaceAll(workflow, "/", "_"), func(t *testing.T) {
			workflowFoldersEnv(t)
			t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
			id := startRun(t, workflow, "Why is the sky blue?")
			if !strings.HasPrefix(id, "r-") {
				t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
			}
			if got, want := statusLine(t, id, "workflow"), []string{"workflow", "deep-research"}; !slices.Equal(got, want) {
				t.Errorf("loom status shows the workflow line %q, want %q", got, want)
			}
			if got, want := statusLine(t, id, "state"), []string{"state", "scope"}; !slices.Equal(got, want) {
				t.Errorf("loom status shows the state line %q, want %q", got, want)
			}
		})
	}
}

// Scenario: Each deep-research step runs as a standalone module exposing
// run (only research binds modules/tools).
// Done when: only research binds modules/tools.
//
// dagger.toml holds a scope for each of the three step modules, and only the
// scope of research names the client ./modules/tools. The pyproject.toml of
// each module agrees: only research depends on dagger-clients-tools.
func TestDeepResearchWorkflowOnlyResearchBindsModulesTools(t *testing.T) {
	// Scenario: Each deep-research step runs as a standalone module exposing run
	// Fails when: a step module other than research binds modules/tools.
	// Guard: the rename changes no module binding.
	root := repoRoot(t)
	toml := filepath.Join(root, "dagger.toml")
	for _, step := range deepResearchSteps {
		module := "workflows/deep-research/modules/" + step
		clients, _ := tomlList(t, toml, `[sdks.python.scopes."`+module+`"]`, "clients")
		if binds := slices.Contains(clients, "./modules/tools"); binds != (step == "research") {
			t.Errorf("the scope %s in dagger.toml has the clients %v: binds modules/tools is %v, want %v", module, clients, binds, step == "research")
		}
		deps, ok := tomlList(t, filepath.Join(root, module, "pyproject.toml"), "[project]", "dependencies")
		if !ok {
			t.Errorf("%s/pyproject.toml names no dependencies", module)
			continue
		}
		if needs := slices.Contains(deps, "dagger-clients-tools"); needs != (step == "research") {
			t.Errorf("%s/pyproject.toml has the dependencies %v: depends on dagger-clients-tools is %v, want %v", module, deps, needs, step == "research")
		}
	}
}

// Done when: modules/research is gone, and dagger.toml names no scope for it.
func TestDeepResearchWorkflowLegacyModuleIsGone(t *testing.T) {
	mustBeGoneWithItsScope(t, "research")
}
