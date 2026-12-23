package kernel

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

// The tests of a review gate in the kernel (gate-link, slice S2; design.md,
// Interface sheet, Manifest validation and Kernel store): the topology that
// ParseManifest reads from a review with a page, the methods that serve it,
// and AnswerGate at a review on a real SQLite file in a temp folder. A run
// stored before gate kinds with a gate that lists a method annotate is a
// review too.

// reviewResearch is the research workflow with its gate plan declared as a
// review that shows plan.md, with the page of the module plannotator and no
// function.
const reviewResearch = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "gate_kind": "review", "shows": ["plan.md"],
      "page": {"module": "./modules/plannotator", "results": {"approve": "approve", "feedback": "revise"}},
      "answers": ["approve", "revise"], "on": {"approve": "research", "revise": "scope"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// reviewResearchNoPage is reviewResearch with a review that names no page.
const reviewResearchNoPage = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "gate_kind": "review", "shows": ["plan.md"],
      "answers": ["approve", "revise"], "on": {"approve": "research", "revise": "scope"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// oldPageMethods is the list of methods of a gate as a kernel before gate
// kinds stored it: the command line and a page of the module plannotator on
// plan.md, with the function annotate.
const oldPageMethods = `[{"kind": "command"}, {"kind": "annotate", "module": "/pinned/modules/plannotator",
  "function": "annotate", "inputs": ["plan.md"], "results": {"approve": "approve", "feedback": "revise"}}]`

// oldOnlyPageMethods lists only the page, with no command line.
const oldOnlyPageMethods = `[{"kind": "annotate", "module": "/pinned/modules/plannotator",
  "function": "annotate", "inputs": ["plan.md"], "results": {"approve": "approve", "feedback": "revise"}}]`

// waitingAtReview starts a run of the workflow and drains it, so that it
// waits at its gate plan.
func waitingAtReview(t *testing.T, src string) (*harness, Run) {
	t.Helper()
	h := newHarness(t, topology(t, src), researchReplies())
	r := h.start()
	h.drain()
	h.expect(r.ID, Waiting, "plan")
	return h, r
}

// storedPlan returns the step plan of the run as the store reads it back.
func storedPlan(h *harness, id string) Step {
	h.t.Helper()
	step, ok := h.get(id).Topology.Step("plan")
	if !ok {
		h.t.Fatalf("the stored topology of %s holds no step plan", id)
	}
	return step
}

// --- The topology of a review ---

func TestParseManifestReadsTheReviewWithAPageAndItsDefaultFunction(t *testing.T) {
	// Scenario: A review with a page starts a run
	// Fails when: ParseManifest refuses a review that shows plan.md with a page of a module and no function, or the gate it reads is no review, shows other artifacts than plan.md, has no page, or a page whose function is not annotate, whose module is not ./modules/plannotator, or whose results are not approve to approve and feedback to revise
	plan, ok := topology(t, reviewResearch).Step("plan")
	if !ok {
		t.Fatal("the topology has no step plan")
	}
	if got := plan.GateKindOf(); got != GateReview {
		t.Errorf("the gate plan is a %q, want review", got)
	}
	if got := plan.GateShows(); !slices.Equal(got, []string{"plan.md"}) {
		t.Errorf("the gate plan shows %v, want [plan.md]", got)
	}
	page, ok := plan.GatePage()
	if !ok {
		t.Fatal("the gate plan has no page")
	}
	if page.Function != "annotate" || page.Module != "./modules/plannotator" {
		t.Errorf("the page is the function %q of %q, want annotate of ./modules/plannotator", page.Function, page.Module)
	}
	if want := map[string]string{"approve": "approve", "feedback": "revise"}; !maps.Equal(page.Results, want) {
		t.Errorf("the page maps the results %v, want %v", page.Results, want)
	}
}

func TestParseManifestKeepsTheFunctionThatAPageNames(t *testing.T) {
	// Scenario: A review with a page starts a run
	// Fails when: a page that names the function review_plan is read with another function, as when the default annotate overwrites a named function
	src := `{
  "schema": "loom.workflow/v1",
  "name": "toy",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "gate_kind": "review", "shows": ["plan.md"],
      "page": {"module": "./modules/plannotator", "function": "review_plan", "results": {"approve": "approve", "feedback": "revise"}},
      "answers": ["approve", "revise"], "on": {"approve": "deliver", "revise": "scope"}}
  }
}`
	plan, _ := topology(t, src).Step("plan")
	page, ok := plan.GatePage()
	if !ok || page.Function != "review_plan" {
		t.Errorf("the page is %+v (found %v), want the function review_plan", page, ok)
	}
}

// --- The methods that serve a review ---

func TestGateMethodsOfAReviewWithAPageAreTheCommandLineTheViewerAndThePage(t *testing.T) {
	// Scenario: A waiting gate shows its methods
	// Fails when: the methods of a review with a page are not exactly command, viewer and annotate in that order
	plan, _ := topology(t, reviewResearch).Step("plan")
	if got, want := plan.GateMethods(), []string{"command", "viewer", "annotate"}; !slices.Equal(got, want) {
		t.Errorf("the methods of the review are %v, want %v", got, want)
	}
}

func TestGateMethodsOfAReviewWithNoPageAreTheCommandLineAndTheViewer(t *testing.T) {
	// Scenario: A waiting gate shows its methods
	// Fails when: a review that names no page lists the method annotate, which only a review with a page has (design.md, Interface sheet, loom commands), or does not list command and viewer
	plan, _ := topology(t, reviewResearchNoPage).Step("plan")
	if got, want := plan.GateMethods(), []string{"command", "viewer"}; !slices.Equal(got, want) {
		t.Errorf("the methods of a review with no page are %v, want %v", got, want)
	}
}

// --- AnswerGate at a review ---

func TestAnswerGateFromTheCommandLineMovesAReviewOn(t *testing.T) {
	// Scenario: The command line answers a review
	// Fails when: AnswerGate with the method command and the answer approve at a review is refused, leaves the run other than ready at research, or writes a loom.gate.answer entry with other attrs than exactly the answer approve and the method command
	h, r := waitingAtReview(t, reviewResearch)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "approve"}); err != nil {
		t.Fatalf("AnswerGate through the command line at a review: %v", err)
	}
	h.expect(r.ID, Ready, "research")
	want := map[string]any{"answer": "approve", "method": "command"}
	if got := h.oneAnswerAttrs(r.ID, "plan"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

func TestAnswerGateFromTheViewerMovesAReviewOn(t *testing.T) {
	// Scenario: The command line answers a review
	// Fails when: the viewer, which serves every gate kind, is refused at a review, or the run does not move on to research, or the entry does not name the method viewer
	h, r := waitingAtReview(t, reviewResearch)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "approve"}); err != nil {
		t.Fatalf("AnswerGate through the viewer at a review: %v", err)
	}
	h.expect(r.ID, Ready, "research")
	want := map[string]any{"answer": "approve", "method": "viewer"}
	if got := h.oneAnswerAttrs(r.ID, "plan"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

func TestAnswerGateThroughThePageOfAReviewNamesThePage(t *testing.T) {
	// Scenario: An answer from a page records its method
	// Fails when: AnswerGate with the method annotate at a review with a page is refused, does not move the run back to scope on revise, or writes an entry that does not name the method annotate
	h, r := waitingAtReview(t, reviewResearch)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodAnnotate, Answer: "revise", Comment: "narrower"}); err != nil {
		t.Fatalf("AnswerGate through the page at a review: %v", err)
	}
	h.expect(r.ID, Ready, "scope")
	want := map[string]any{"answer": "revise", "method": "annotate"}
	if got := h.oneAnswerAttrs(r.ID, "plan"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

// --- A gate stored before gate kinds with a page ---

func TestAnOldGateWithAPageReadsAsAReviewWithThatPage(t *testing.T) {
	// Scenario: An old gate with a page is a review
	// Fails when: a stored gate that lists command and an annotate method on plan.md, with no gate_kind, is not read as a review that shows plan.md, with the page of that method's module, function and results
	h, r := waitingAtPlan(t)
	withOldGateMethods(t, h.store, r.ID, "plan", oldPageMethods)
	plan := storedPlan(h, r.ID)
	if got := plan.GateKindOf(); got != GateReview {
		t.Errorf("the old gate is a %q, want review", got)
	}
	if got := plan.GateShows(); !slices.Equal(got, []string{"plan.md"}) {
		t.Errorf("the old gate shows %v, want [plan.md]", got)
	}
	page, ok := plan.GatePage()
	if !ok {
		t.Fatal("the old gate has no page")
	}
	want := ReviewPage{Module: "/pinned/modules/plannotator", Function: "annotate",
		Results: map[string]string{"approve": "approve", "feedback": "revise"}}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("the page of the old gate is %+v, want %+v", page, want)
	}
}

func TestAnOldGateWithAPageTakesAnAnswerFromTheCommandLine(t *testing.T) {
	// Scenario: An old gate with a page is a review
	// Fails when: at a stored gate that lists command and an annotate method, AnswerGate with the method command and the answer approve is refused, or the run does not move on to research
	h, r := waitingAtPlan(t)
	withOldGateMethods(t, h.store, r.ID, "plan", oldPageMethods)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "approve"}); err != nil {
		t.Fatalf("AnswerGate through the command line at an old gate with a page: %v", err)
	}
	h.expect(r.ID, Ready, "research")
}

func TestAnOldGateThatListsOnlyAPageTakesAnAnswerFromTheCommandLine(t *testing.T) {
	// Scenario: The command line answers a review
	// Fails when: a stored gate that lists only an annotate method still refuses the command line, as it did before gate kinds, though the command line answers every gate kind; or the run does not move on to research
	h, r := waitingAtPlan(t)
	withOldGateMethods(t, h.store, r.ID, "plan", oldOnlyPageMethods)
	if got, want := storedPlan(h, r.ID).GateMethods(), []string{"command", "viewer", "annotate"}; !slices.Equal(got, want) {
		t.Errorf("the methods of an old gate that lists only a page are %v, want %v", got, want)
	}
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "approve"}); err != nil {
		t.Fatalf("AnswerGate through the command line at an old gate that lists only a page: %v", err)
	}
	h.expect(r.ID, Ready, "research")
}
