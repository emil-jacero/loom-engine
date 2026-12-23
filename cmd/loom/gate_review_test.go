package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The tests of a review gate through the commands (gate-link, slice S2;
// design.md, Interface sheet, Manifest validation and loom commands). Each
// runs loom through run() on a temp LOOM_HOME and a workflow folder in a temp
// folder, or on the workflow folders of the repo. loom check and loom start
// read a workflow folder with no Dagger call, so the manifest tests run with
// a LOOM_DAGGER that does not exist.

// gatesManifest is a workflow with the gate sign-off between write and
// publish. gate holds the fields of the gate after its kind, answers and on.
// No other word of the manifest is review, page or shows, so an error that
// names one of them names it for the gate.
func gatesManifest(gate string) string {
	if gate != "" {
		gate = ", " + gate
	}
	return `{
  "schema": "loom.workflow/v1",
  "name": "gates",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "max_visits": 3, "on": {"done": "sign-off"}},
    "sign-off": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "publish", "revise": "write"}` + gate + `},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  }
}`
}

// gatesEnv writes the workflow folder gates of gatesManifest(gate) under a
// new LOOM_WORKFLOWS, with the modules write, publish and plannotator, and
// no Dagger.
func gatesEnv(t *testing.T, gate string) {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	writeFakeWorkflow(t, filepath.Join(root, "gates"), gatesManifest(gate), fakeModules{
		"write": {}, "publish": {}, "plannotator": {},
	})
}

// A page of the module plannotator that maps approve and feedback to
// declared answers, with no function.
const plannotatorPage = `"page": {"module": "./modules/plannotator", "results": {"approve": "approve", "feedback": "revise"}}`

// --- The gate forms that loom check and loom start refuse ---

func TestCheckAndStartRefuseAGateFormThatIsNotWellFormed(t *testing.T) {
	// Scenario: An unknown kind is refused
	// Scenario: A list of methods on a gate is refused
	// Scenario: A choice that shows an artifact is refused
	// Scenario: A review with nothing to show is refused
	// Scenario: A page with two artifacts to show is refused
	// Scenario: A page with no module is refused
	// Scenario: A page result mapped to an undeclared answer is refused
	// Scenario: A page result with an unknown key is refused
	// Scenario: A missing local module or missing dagger-module.toml is refused
	// Fails when: loom check or loom start takes the gate form of a row, gives an error that does not name each part of the row (the gate sign-off and what its scenario says is wrong), or loom start creates a run
	rows := []struct {
		name  string
		gate  string
		parts []string
	}{
		{"an unknown kind", `"gate_kind": "grant"`, []string{"sign-off", "grant"}},
		{"a list of the command line", `"methods": [{"kind": "command"}]`, []string{"sign-off", "methods", "gate_kind"}},
		{"a list with a page", `"methods": [{"kind": "command"}, {"kind": "annotate", "module": "./modules/plannotator",
			"inputs": ["plan.md"], "results": {"approve": "approve", "feedback": "revise"}}]`, []string{"sign-off", "methods", "gate_kind"}},
		{"a review with a list", `"gate_kind": "review", "shows": ["plan.md"], "methods": [{"kind": "command"}]`, []string{"sign-off", "methods", "gate_kind"}},
		{"a gate with no kind that shows an artifact", `"shows": ["plan.md"]`, []string{"sign-off", "review", "shows"}},
		{"a choice that shows an artifact", `"gate_kind": "choice", "shows": ["plan.md"]`, []string{"sign-off", "review", "shows"}},
		{"a gate with no kind that names a page", plannotatorPage, []string{"sign-off", "review", "page"}},
		{"a review with no shows", `"gate_kind": "review"`, []string{"sign-off", "shows"}},
		{"a page with two artifacts", `"gate_kind": "review", "shows": ["plan.md", "notes.md"], ` + plannotatorPage,
			[]string{"sign-off", "one artifact"}},
		{"a page with no module", `"gate_kind": "review", "shows": ["plan.md"],
			"page": {"function": "annotate", "results": {"approve": "approve", "feedback": "revise"}}`, []string{"sign-off", "no module"}},
		{"a page result mapped to an undeclared answer", `"gate_kind": "review", "shows": ["plan.md"],
			"page": {"module": "./modules/plannotator", "results": {"approve": "approve", "feedback": "reject"}}`, []string{"sign-off", "reject"}},
		{"a page result with an unknown key", `"gate_kind": "review", "shows": ["plan.md"],
			"page": {"module": "./modules/plannotator", "results": {"approve": "approve", "feedback": "revise", "later": "revise"}}`,
			[]string{"sign-off", "later"}},
		{"a page module that is not there", `"gate_kind": "review", "shows": ["plan.md"],
			"page": {"module": "./modules/missing-page", "results": {"approve": "approve", "feedback": "revise"}}`,
			[]string{"sign-off", "modules/missing-page"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			_, err := runCheck(t, "gates")
			if err == nil {
				t.Fatalf("loom check took the gate %s", row.gate)
			}
			mustContain(t, "the error of loom check", err.Error(), row.parts...)
			got := loomFails(t, "start", "gates", "why is the sky blue?")
			mustContain(t, "the error of loom start", got, row.parts...)
			mustCreateNoRun(t)
		})
	}
}

// --- The gate forms that loom check and loom start take ---

func TestCheckAndStartTakeAWellFormedGateForm(t *testing.T) {
	// Scenario: A review with a page starts a run
	// Scenario: A page with two artifacts to show is refused
	// Fails when: loom check or loom start refuses a well-formed gate: a review with a page and no function, a review with no page that shows one or two artifacts (only a page shows exactly one), or a gate that declares the kind choice; or loom start creates no run
	rows := []struct{ name, gate string }{
		{"a review with a page and no function", `"gate_kind": "review", "shows": ["plan.md"], ` + plannotatorPage},
		{"a review with a page and a function", `"gate_kind": "review", "shows": ["plan.md"],
			"page": {"module": "./modules/plannotator", "function": "review_plan", "results": {"approve": "approve", "feedback": "revise"}}`},
		{"a review with no page that shows one artifact", `"gate_kind": "review", "shows": ["plan.md"]`},
		{"a review with no page that shows two artifacts", `"gate_kind": "review", "shows": ["plan.md", "notes.md"]`},
		{"a gate that declares the kind choice", `"gate_kind": "choice"`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			if out, err := runCheck(t, "gates"); err != nil {
				t.Fatalf("loom check refused the gate %s: %v\n%s", row.gate, err, out)
			}
			startsARun(t, "gates", "why is the sky blue?")
		})
	}
}

// --- The three workflows of the repo ---

// repoGate is the gate of a workflow of the repo, as its workflow.json
// writes it.
type repoGate struct {
	Kind     string            `json:"kind"`
	GateKind string            `json:"gate_kind"`
	Answers  []string          `json:"answers"`
	Shows    []string          `json:"shows"`
	On       map[string]string `json:"on"`
	Methods  json.RawMessage   `json:"methods"`
	Page     *struct {
		Module   string            `json:"module"`
		Function string            `json:"function"`
		Results  map[string]string `json:"results"`
	} `json:"page"`
}

func TestCheckPassesOnTheWorkflowsOfTheRepoWithTheirGatesDeclaredAsReviews(t *testing.T) {
	// Done when: loom check passes on the three workflows of the repo with their gates declared as reviews
	// Scenario: The gate lists the command line and a page that shows the review text
	// Fails when: loom check fails on workflows/stub, workflows/deep-research or workflows/recall, or the gate of one of them is not declared in its workflow.json as a review that shows its artifact (plan.md for plan, review.md for review), with a page of ../../modules/plannotator that maps approve to approve and feedback to revise, and no list of methods
	rows := []struct{ workflow, gate, shows string }{
		{"stub", "plan", "plan.md"},
		{"deep-research", "plan", "plan.md"},
		{"recall", "review", "review.md"},
	}
	for _, row := range rows {
		t.Run(row.workflow, func(t *testing.T) {
			repoWorkflowsEnv(t)
			if out, err := runCheck(t, row.workflow); err != nil {
				t.Fatalf("loom check %s: %v\n%s", row.workflow, err, out)
			}
			raw, err := os.ReadFile(filepath.Join("workflows", row.workflow, "workflow.json"))
			if err != nil {
				t.Fatal(err)
			}
			var m struct {
				Steps map[string]repoGate `json:"steps"`
			}
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			g, ok := m.Steps[row.gate]
			if !ok || g.Kind != "gate" {
				t.Fatalf("workflows/%s has no gate %s", row.workflow, row.gate)
			}
			if g.GateKind != "review" || !slices.Equal(g.Shows, []string{row.shows}) {
				t.Errorf("the gate %s is of the gate kind %q and shows %v, want review and [%s]", row.gate, g.GateKind, g.Shows, row.shows)
			}
			if g.Methods != nil {
				t.Errorf("the gate %s still lists methods: %s", row.gate, g.Methods)
			}
			if g.Page == nil {
				t.Fatalf("the gate %s names no page", row.gate)
			}
			if g.Page.Module != "../../modules/plannotator" {
				t.Errorf("the page of %s is of the module %q, want ../../modules/plannotator", row.gate, g.Page.Module)
			}
			if want := map[string]string{"approve": "approve", "feedback": "revise"}; !reflect.DeepEqual(g.Page.Results, want) {
				t.Errorf("the page of %s maps the results %v, want %v", row.gate, g.Page.Results, want)
			}
		})
	}
}

// --- loom answer at a review ---

func TestAnswerFromTheCommandLineMovesAReviewOnAndNamesTheCommandLine(t *testing.T) {
	// Scenario: The command line answers a review
	// Scenario: A declared answer moves the run on
	// Fails when: loom answer <run> approve at a review gate with a page is refused, does not print the run's new status and state (ready at publish), leaves the run waiting, or its loom.gate.answer entry has other attrs than exactly the answer approve and the method command
	w := newMethodsWorld(t, methodsTopology(reviewWithPage, ""))
	got := loom(t, "answer", w.run, "approve")
	mustContain(t, "the output of loom answer", got, w.run+": ready at publish")
	want := []any{map[string]any{"answer": "approve", "method": "command"}}
	if attrs := gateAnswerAttrs(t, w.run); !reflect.DeepEqual(attrs, want) {
		t.Errorf("the answer entries have the attrs %v, want %v", attrs, want)
	}
}

// --- A run stored before gate kinds, with a page ---

// planText is the plan that the step write of oldGateWorld delivers.
const planText = "# Plan\n\nangle one.\n"

// oldGateWorld is a run that waits at the gate review of a workflow whose
// step write delivers plan.md and report.md. The stored topology of the run
// is then rewritten as a kernel before gate kinds wrote it: the gate lists
// the methods given, and no step names a gate_kind, shows or page. methods
// is built from the folder of the fake page module, which sends the posts
// given when a command starts it.
func oldGateWorld(t *testing.T, posts string, methods func(page string) []any) pageWorld {
	t.Helper()
	root := pageWorkflowsEnv(t)
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "plan.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(planText) + `},
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`
	writeFakeWorkflow(t, filepath.Join(root, "stub"), pageTopology(""), fakeModules{
		"write":    {"run.json": write},
		"publish":  {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
		"fakepage": {"page.json": `{"posts": ` + posts + `}`},
	})
	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	w := pageWorld{gateWorld: gateWorld{run: id}, page: moduleOf(root, "stub", "fakepage")}
	w.stillWaits(t)
	rewriteStoredGate(t, id, "review", methods(w.page))
	return w
}

// oldPage is the method annotate of an old gate: the function page of the
// module folder given, on plan.md.
func oldPage(page string) map[string]any {
	return map[string]any{"kind": "annotate", "module": page, "function": "page",
		"inputs": []any{"plan.md"}, "results": map[string]any{"approve": "approve", "feedback": "revise"}}
}

// rewriteStoredGate rewrites the stored topology of the run: the gate given
// lists the methods given, and no step names a gate_kind, shows or page.
func rewriteStoredGate(t *testing.T, id, gate string, methods []any) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var text string
	if err := db.QueryRow(`SELECT topology FROM runs WHERE id = ?`, id).Scan(&text); err != nil {
		t.Fatal(err)
	}
	var top map[string]any
	if err := json.Unmarshal([]byte(text), &top); err != nil {
		t.Fatal(err)
	}
	steps, _ := top["steps"].([]any)
	found := false
	for _, s := range steps {
		step, _ := s.(map[string]any)
		delete(step, "gate_kind")
		delete(step, "shows")
		delete(step, "page")
		if step["id"] == gate {
			step["methods"] = methods
			found = true
		}
	}
	if !found {
		t.Fatalf("the stored topology holds no step %s: %s", gate, text)
	}
	raw, err := json.Marshal(top)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE runs SET topology = ? WHERE id = ?`, string(raw), id); err != nil {
		t.Fatal(err)
	}
}

func TestStatusOfAnOldGateWithAPageNamesTheKindReviewAndItsMethods(t *testing.T) {
	// Scenario: An old gate with a page is a review
	// Guard: loom status reads an old list as a gate kind since slice S1.
	// Fails when: loom status of a run whose stored gate lists command and an annotate method on plan.md, with no gate_kind, prints no line "gate      review", or no line "methods   command, viewer, annotate"
	w := oldGateWorld(t, posts(result("approve", "")), func(page string) []any {
		return []any{map[string]any{"kind": "command"}, oldPage(page)}
	})
	mustHaveLines(t, "loom status", loom(t, "status", w.run), "gate      review", "methods   command, viewer, annotate")
}

func TestOpenOfAnOldGateWithAPageStartsThatPageOnItsInput(t *testing.T) {
	// Scenario: An old gate with a page is a review
	// Guard: loom open starts the page of an old list today; the test keeps it while loom open moves to the page of the gate kind.
	// Fails when: loom open of a run whose stored gate lists command and an annotate method on plan.md does not start that method's function page once, on the artifact plan.md with its content, or the page's approve does not move the run on to publish
	w := oldGateWorld(t, posts(result("approve", "")), func(page string) []any {
		return []any{map[string]any{"kind": "command"}, oldPage(page)}
	})
	got := openSucceeds(t, w.run)
	call := w.onlyCall(t)
	if call.Function != "page" || call.Name != "plan.md" || call.ArtifactContent != planText {
		t.Errorf("the page was started as the function %q on %q holding %q, want page on plan.md holding %q",
			call.Function, call.Name, call.ArtifactContent, planText)
	}
	mustContain(t, "the output of loom open", got, w.run+": ready at publish")
}

func TestAnswerAtAnOldGateWithAPageMovesTheRunOn(t *testing.T) {
	// Scenario: An old gate with a page is a review
	// Guard: loom answer takes an old list that holds the command line today.
	// Fails when: loom answer <run> approve at a run whose stored gate lists command and an annotate method is refused, or does not move the run on to publish
	w := oldGateWorld(t, posts(), func(page string) []any {
		return []any{map[string]any{"kind": "command"}, oldPage(page)}
	})
	mustContain(t, "the output of loom answer", loom(t, "answer", w.run, "approve"), w.run+": ready at publish")
}

func TestAnswerAtAnOldGateThatListsOnlyAPageMovesTheRunOn(t *testing.T) {
	// Scenario: The command line answers a review
	// Fails when: loom answer <run> approve at a run whose stored gate lists only an annotate method is refused, as it was before gate kinds, though the command line answers every gate kind; or the run does not move on, or loom status does not name the methods command, viewer and annotate while it waits
	w := oldGateWorld(t, posts(), func(page string) []any {
		return []any{oldPage(page)}
	})
	mustHaveLines(t, "loom status", loom(t, "status", w.run), "gate      review", "methods   command, viewer, annotate")
	mustContain(t, "the output of loom answer", loom(t, "answer", w.run, "approve"), w.run+": ready at publish")
}

// --- A name in a gate made only of blanks is refused ---

func TestCheckAndStartRefuseAnArtifactNameMadeOnlyOfBlanks(t *testing.T) {
	// Scenario: An artifact name made only of blanks is refused
	// Guard: the topology check refuses it since S2; the owner kept it at verify (F213).
	// Fails when: loom check or loom start takes a review that declares "shows": ["  "], with or without a page, gives an error that does not name the gate sign-off, or loom start creates a run
	rows := []struct{ name, gate string }{
		{"a review with no page", `"gate_kind": "review", "shows": ["  "]`},
		{"a review with a page", `"gate_kind": "review", "shows": ["  "], ` + plannotatorPage},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			mustRefuseTheGate(t, row.gate, "sign-off")
		})
	}
}

func TestCheckAndStartRefuseAPageFunctionMadeOnlyOfBlanks(t *testing.T) {
	// Scenario: A page function made only of blanks is refused
	// Guard: the topology check refuses it since S2; the owner kept it at verify (F213).
	// Fails when: loom check or loom start takes a review whose page declares the function "  ", gives an error that does not name the gate sign-off, or loom start creates a run
	gate := `"gate_kind": "review", "shows": ["plan.md"],
		"page": {"module": "./modules/plannotator", "function": "  ", "results": {"approve": "approve", "feedback": "revise"}}`
	gatesEnv(t, gate)
	mustRefuseTheGate(t, gate, "sign-off")
}
