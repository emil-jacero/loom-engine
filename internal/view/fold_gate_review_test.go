package view_test

import (
	"encoding/json"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The fold tests of what a waiting review shows and whether it has a page
// (gate-link, slice S3; design.md, Interface sheet, Viewer server: the run
// document gives a waiting gate step shows, the names, and page, true when
// a page can be opened). They read the view document as JSON, as the page
// gets it.

// reviewStep is a step of the view document with the keys of a waiting
// review. Page is nil when the key is left out.
type reviewStep struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	GateKind string   `json:"gate_kind"`
	Shows    []string `json:"shows"`
	Page     *bool    `json:"page"`
}

// reviewGateFirst starts at its gate plan with the gate fields given after
// its kind, answers and on.
func reviewGateFirst(fields string) string {
	if fields != "" {
		fields = ", " + fields
	}
	return `{
  "schema": "loom.workflow/v1",
  "name": "reviewfirst",
  "entry": "plan",
  "steps": {
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "write", "revise": "abandon"}` + fields + `},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`
}

// thePlanPage is a page of the module plannotator that maps approve and
// feedback to the gate's answers.
const thePlanPage = `"page": {"module": "./modules/plannotator", "results": {"approve": "approve", "feedback": "revise"}}`

// waitingReview folds a run that waits at its entry gate plan, and returns
// the gate plan of its document.
func waitingReview(t *testing.T, r kernel.Run) (reviewStep, string) {
	t.Helper()
	j := &journal{}
	runStart(j, "plan")
	_, raw := foldWhole(t, r, j.entries)
	var got struct {
		Steps []reviewStep `json:"steps"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	if len(got.Steps) == 0 {
		t.Fatalf("the document shows no step: %s", raw)
	}
	plan := got.Steps[len(got.Steps)-1]
	if plan.ID != "plan" || plan.Status != "waiting" {
		t.Fatalf("the last step is %+v, want the gate plan waiting: %s", plan, raw)
	}
	return plan, raw
}

// pageOf is the value of page, false when the key is left out.
func pageOf(s reviewStep) bool { return s.Page != nil && *s.Page }

func TestTheRunDocumentOfAWaitingReviewGivesWhatItShowsAndItsPage(t *testing.T) {
	// Scenario: The run document of a waiting review gives what it shows and its page
	// Fails when: the run document of a run that waits at a review that shows plan.md and names a page gives the waiting gate another gate_kind than review, other names in shows than exactly plan.md, or a page that is false or left out
	r := newRun(t, reviewGateFirst(`"gate_kind": "review", "shows": ["plan.md"], `+thePlanPage), deliveredRun, "plan", kernel.Waiting)
	plan, raw := waitingReview(t, r)
	if plan.GateKind != "review" {
		t.Errorf("the waiting gate has the gate_kind %q, want review: %s", plan.GateKind, raw)
	}
	if len(plan.Shows) != 1 || plan.Shows[0] != "plan.md" {
		t.Errorf("the waiting gate shows %q, want [plan.md]: %s", plan.Shows, raw)
	}
	if !pageOf(plan) {
		t.Errorf("the waiting gate gives no page that can be opened: %s", raw)
	}
}

func TestTheRunDocumentOfAWaitingReviewWithNoPageGivesWhatItShowsAndNoPage(t *testing.T) {
	// Scenario: The run document of a waiting review gives what it shows and its page
	// Fails when: the run document of a run that waits at a review that shows plan.md and notes.md and names no page gives the waiting gate other names in shows than plan.md then notes.md, or a page that is true, as when page follows the kind and not the page
	r := newRun(t, reviewGateFirst(`"gate_kind": "review", "shows": ["plan.md", "notes.md"]`), deliveredRun, "plan", kernel.Waiting)
	plan, raw := waitingReview(t, r)
	if plan.GateKind != "review" || len(plan.Shows) != 2 || plan.Shows[0] != "plan.md" || plan.Shows[1] != "notes.md" {
		t.Errorf("the waiting gate has the gate_kind %q and shows %q, want review and [plan.md notes.md]: %s", plan.GateKind, plan.Shows, raw)
	}
	if pageOf(plan) {
		t.Errorf("the waiting review with no page gives a page that can be opened: %s", raw)
	}
}

func TestTheRunDocumentOfAWaitingChoiceGivesNothingShownAndNoPage(t *testing.T) {
	// Scenario: The run document of a waiting review gives what it shows and its page
	// Guard: a choice shows nothing and has no page; the fold gives no shows and no page before the change, and must go on to do so.
	// Fails when: the run document of a run that waits at a gate with no gate_kind gives the waiting gate a name in shows, or a page that is true
	r := newRun(t, reviewGateFirst(""), deliveredRun, "plan", kernel.Waiting)
	plan, raw := waitingReview(t, r)
	if len(plan.Shows) != 0 || pageOf(plan) {
		t.Errorf("the waiting choice shows %q with the page %v, want nothing shown and no page: %s", plan.Shows, pageOf(plan), raw)
	}
}

func TestTheRunDocumentOfAWaitingOldGateWithAPageGivesItsInputAndItsPage(t *testing.T) {
	// Scenario: The run document of a waiting review gives what it shows and its page
	// Fails when: the run document of a run whose stored gate names no gate_kind and lists the command line and an annotate method on plan.md gives the waiting gate another gate_kind than review, other names in shows than exactly plan.md, or a page that is false or left out
	r := newRun(t, reviewGateFirst(""), deliveredRun, "plan", kernel.Waiting)
	for i := range r.Topology.Steps {
		if r.Topology.Steps[i].ID == "plan" {
			r.Topology.Steps[i].Methods = []kernel.Method{
				{Kind: kernel.MethodCommand},
				{Kind: kernel.MethodAnnotate, Module: "/abs/modules/plannotator", Function: "annotate",
					Inputs: []string{"plan.md"}, Results: map[string]string{"approve": "approve", "feedback": "revise"}},
			}
		}
	}
	plan, raw := waitingReview(t, r)
	if plan.GateKind != "review" || len(plan.Shows) != 1 || plan.Shows[0] != "plan.md" || !pageOf(plan) {
		t.Errorf("the waiting old gate has the gate_kind %q, shows %q and the page %v, want review, [plan.md] and true: %s",
			plan.GateKind, plan.Shows, pageOf(plan), raw)
	}
}
