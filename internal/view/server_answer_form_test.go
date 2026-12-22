package view_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of POST /api/runs/{id}/answer at a form gate (gate-link, slice
// S5; design.md, Interface sheet, Viewer server). The server gets the Answer
// of server_answer_test.go, which answers the gate through the store's
// AnswerGate, on a store that holds one run that waits at the form plan of
// formFirst.

// formFirst starts at its form plan, with a required number budget and a
// pick model of small and large.
const formFirst = `{
  "schema": "loom.workflow/v1",
  "name": "formfirst",
  "entry": "plan",
  "steps": {
    "plan": {"kind": "gate", "gate_kind": "form", "answers": ["go", "stop"], "on": {"go": "write", "stop": "abandon"},
      "fields": {
        "budget": {"type": "number", "required": true},
        "model": {"type": "one_of", "values": ["small", "large"]}}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// formOnLoopback is a viewer on loopbackAddr with an Answer over its store,
// which holds one run that waits at the form plan of formFirst.
func formOnLoopback(t *testing.T) (http.Handler, *answers, string) {
	t.Helper()
	a := &answers{store: emptyStore(t)}
	r := created(t, a.store, formFirst)
	h := view.Server{Store: a.store, Workflows: t.TempDir(), Addr: loopbackAddr, Answer: a.answer}.Handler()
	return h, a, r.ID
}

func TestAFormAnswerWithABadFieldIsRefusedWithTheFieldAndChangesNothing(t *testing.T) {
	// Scenario: A form answer with a bad field is refused
	// Fails when: the answer go to the form plan whose number field budget holds the text five is answered with another status than 400, with a message that does not name budget, or changes the run's row or journal
	h, a, id := formOnLoopback(t)
	before := storedOf(t, a.store, id)
	status, raw := answer(serve(h, postAnswerOf(id, `{"answer": "go", "fields": {"budget": "five"}}`)))
	if status != http.StatusBadRequest || !strings.Contains(raw, "budget") {
		t.Fatalf("a form answer with budget five: status %d with %q, want 400 with a message that names budget", status, strings.TrimSpace(raw))
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAFormAnswerWithItsFieldsMovesTheRunOnAndHandsAnswerTheFields(t *testing.T) {
	// Scenario: A form answer with a bad field is refused
	// Fails when: the answer go to the form plan with the fields budget 5 and model large is answered with another status than 200, the run is not ready at write, or Answer is handed other fields than exactly budget 5 and model large with the method viewer
	h, a, id := formOnLoopback(t)
	status, raw := answer(serve(h, postAnswerOf(id, `{"answer": "go", "fields": {"budget": 5, "model": "large"}}`)))
	if status != http.StatusOK {
		t.Fatalf("a form answer with budget 5 and model large: status %d, want 200: %s", status, raw)
	}
	if got := storedOf(t, a.store, id).run; got.Status != kernel.Ready || got.State != "write" {
		t.Errorf("the run is %s at %s, want ready at write", got.Status, got.State)
	}
	calls := a.calls()
	if len(calls) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(calls))
	}
	got := map[string]string{}
	for name, v := range calls[0].Answer.Fields {
		got[name] = strings.TrimSpace(string(v))
	}
	want := map[string]string{"budget": "5", "model": `"large"`}
	if calls[0].Answer.Method != kernel.MethodViewer || !reflect.DeepEqual(got, want) {
		t.Errorf("Answer got the method %q and the fields %v, want viewer and %v", calls[0].Answer.Method, got, want)
	}
}
