package view_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The fold tests of the fields of a waiting form (gate-link, slice S5;
// design.md, Interface sheet, Viewer server: the run document gives a
// waiting gate step fields, each with type, required and values). They read
// the view document as JSON, as the page gets it. formFirst is in
// server_answer_form_test.go.

// docField is a field of a waiting form in the view document.
type docField struct {
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Values   []string `json:"values"`
}

// formStep is a step of the view document with the keys of a waiting form.
// Page is nil when the key is left out.
type formStep struct {
	ID       string              `json:"id"`
	Status   string              `json:"status"`
	GateKind string              `json:"gate_kind"`
	Shows    []string            `json:"shows"`
	Page     *bool               `json:"page"`
	Fields   map[string]docField `json:"fields"`
}

// waitingForm folds a run that waits at its entry gate plan, and returns
// the gate plan of its document.
func waitingForm(t *testing.T, r kernel.Run) (formStep, string) {
	t.Helper()
	j := &journal{}
	runStart(j, "plan")
	_, raw := foldWhole(t, r, j.entries)
	var got struct {
		Steps []formStep `json:"steps"`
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

func TestTheRunDocumentOfAWaitingFormGivesItsFields(t *testing.T) {
	// Scenario: The run document gives a waiting form its fields
	// Fails when: the run document of a run that waits at the form plan gives the waiting gate another gate_kind than form, other fields than exactly budget (a required number with no values) and model (an optional one_of with the values small then large), a page that is true, or a name in shows
	r := newRun(t, formFirst, deliveredRun, "plan", kernel.Waiting)
	plan, raw := waitingForm(t, r)
	if plan.GateKind != "form" {
		t.Errorf("the waiting gate has the gate_kind %q, want form: %s", plan.GateKind, raw)
	}
	want := map[string]docField{
		"budget": {Type: "number", Required: true},
		"model":  {Type: "one_of", Values: []string{"small", "large"}},
	}
	got := map[string]docField{}
	for name, f := range plan.Fields {
		if len(f.Values) == 0 {
			f.Values = nil // an empty list and a left-out key both give no values
		}
		got[name] = f
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the waiting form has the fields %+v, want %+v: %s", plan.Fields, want, raw)
	}
	if plan.Page != nil && *plan.Page {
		t.Errorf("the waiting form gives a page that can be opened: %s", raw)
	}
	if len(plan.Shows) != 0 {
		t.Errorf("the waiting form shows %q, want nothing: %s", plan.Shows, raw)
	}
}

func TestTheRunDocumentOfAWaitingChoiceGivesNoFields(t *testing.T) {
	// Scenario: The run document gives a waiting form its fields
	// Guard: a choice takes no fields; the fold gives a waiting choice no fields before the change, and must go on to do so.
	// Fails when: the run document of a run that waits at a gate with no gate_kind gives the waiting gate a field
	r := newRun(t, reviewGateFirst(""), deliveredRun, "plan", kernel.Waiting)
	plan, raw := waitingForm(t, r)
	if len(plan.Fields) != 0 {
		t.Errorf("the waiting choice has the fields %+v, want none: %s", plan.Fields, raw)
	}
}
