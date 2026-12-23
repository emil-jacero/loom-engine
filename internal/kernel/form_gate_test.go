package kernel

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// The store tests of AnswerGate at a form gate (gate-link, slice S5;
// design.md, Interface sheet, Kernel store), on a real SQLite file in a temp
// folder: the fields of an answer, each refusal of a field with nothing
// written, fields at a gate that is not a form, and the bundle of the next
// step with the fields of the answer.

// budgetForm is a workflow whose gate decide is a form between go and stop
// with a required number budget, an optional pick model of small and large,
// an optional text note and an optional boolean rush.
const budgetForm = `{
  "schema": "loom.workflow/v1",
  "name": "budget",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "decide"}},
    "decide": {"kind": "gate", "gate_kind": "form", "answers": ["go", "stop"], "on": {"go": "write", "stop": "abandon"},
      "fields": {
        "budget": {"type": "number", "required": true},
        "model": {"type": "one_of", "values": ["small", "large"]},
        "note": {"type": "text"},
        "rush": {"type": "boolean"}}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// waitingAtForm starts a run of budgetForm and drains it, so that it waits
// at the form decide.
func waitingAtForm(t *testing.T) (*harness, Run) {
	t.Helper()
	h := newHarness(t, topology(t, budgetForm), chooseReplies())
	r := h.start()
	h.drain()
	h.expect(r.ID, Waiting, "decide")
	return h, r
}

// fieldsOf reads a JSON object of fields as the fields of an answer.
func fieldsOf(t *testing.T, object string) map[string]json.RawMessage {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(object), &out); err != nil {
		t.Fatalf("the fields %s: %v", object, err)
	}
	return out
}

// lastBundleAnswer returns the answer of the bundle of the last launch,
// as a JSON value, and whether the bundle holds one.
func (h *harness) lastBundleAnswer() (map[string]any, string) {
	h.t.Helper()
	if len(h.runner.calls) == 0 {
		h.t.Fatal("no step was launched")
	}
	last := h.runner.calls[len(h.runner.calls)-1]
	var b struct {
		Answer map[string]any `json:"answer"`
	}
	if err := json.Unmarshal([]byte(last.bundle), &b); err != nil {
		h.t.Fatalf("the bundle of %s: %v", last.function, err)
	}
	return b.Answer, last.bundle
}

// --- A form answer that fits its fields ---

func TestAnswerGateAtAFormWithItsFieldsMovesTheRunOnAndTheNextBundleHoldsThem(t *testing.T) {
	// Scenario: A form answer with its fields moves the run on
	// Fails when: AnswerGate with the answer go and the field budget 5 at the form decide is refused, leaves the run other than ready at write, or the bundle of write holds an answer other than exactly the step decide, the answer go, the comment and the fields {"budget": 5}
	h, r := waitingAtForm(t)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "go", Fields: fieldsOf(t, `{"budget": 5}`)}); err != nil {
		t.Fatalf("AnswerGate go with budget 5 at the form: %v", err)
	}
	h.expect(r.ID, Ready, "write")
	h.drain()
	if got := h.runner.calls[len(h.runner.calls)-1].function; got != "write" {
		t.Fatalf("the last launch is %s, want write", got)
	}
	got, raw := h.lastBundleAnswer()
	want := map[string]any{"step": "decide", "answer": "go", "comment": "", "fields": map[string]any{"budget": float64(5)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the bundle of write holds the answer %v, want %v\nbundle: %s", got, want, raw)
	}
}

func TestAnswerGateAtAFormWritesItsFieldsInTheJournal(t *testing.T) {
	// Scenario: A form answer with its fields moves the run on
	// Fails when: the loom.gate.answer entry of the answer go with budget 5 and model large through the viewer at the form decide has other attrs than exactly the answer go, the method viewer and the fields {"budget": 5, "model": "large"}
	h, r := waitingAtForm(t)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "go", Fields: fieldsOf(t, `{"budget": 5, "model": "large"}`)}); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"answer": "go", "method": "viewer", "fields": map[string]any{"budget": float64(5), "model": "large"}}
	if got := h.oneAnswerAttrs(r.ID, "decide"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

func TestAnswerGateAtAFormTakesEachValueThatFitsItsField(t *testing.T) {
	// Scenario: A form answer with its fields moves the run on
	// Scenario: A value of the wrong type is refused
	// Scenario: A value that the pick does not declare is refused
	// Fails when: AnswerGate at the form decide refuses a value that fits its field (a whole or a decimal number for budget, a string for the text note, true or false for the boolean rush, a declared value small or large for the pick model, every optional field left out), or leaves the run other than ready at write, or the bundle of write holds other fields than the ones given
	rows := []struct{ name, fields string }{
		{"only the required budget", `{"budget": 5}`},
		{"a decimal budget", `{"budget": 2.5}`},
		{"a budget of zero", `{"budget": 0}`},
		{"the declared value small", `{"budget": 5, "model": "small"}`},
		{"the declared value large", `{"budget": 5, "model": "large"}`},
		{"a text note", `{"budget": 5, "note": "keep it cheap"}`},
		{"a text note of digits", `{"budget": 5, "note": "5"}`},
		{"rush true", `{"budget": 5, "rush": true}`},
		{"rush false", `{"budget": 5, "rush": false}`},
		{"every field", `{"budget": 5, "model": "large", "note": "keep it cheap", "rush": true}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, r := waitingAtForm(t)
			if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "go", Fields: fieldsOf(t, row.fields)}); err != nil {
				t.Fatalf("AnswerGate go with the fields %s: %v", row.fields, err)
			}
			h.expect(r.ID, Ready, "write")
			h.drain()
			got, raw := h.lastBundleAnswer()
			if want := jsonOf(t, json.RawMessage(row.fields)); !reflect.DeepEqual(got["fields"], want) {
				t.Errorf("the bundle of write holds the fields %v, want %v\nbundle: %s", got["fields"], want, raw)
			}
		})
	}
}

func TestTheBundleOfAnAnswerWithNoFieldsHoldsNoFields(t *testing.T) {
	// Scenario: A form answer with its fields moves the run on
	// Guard: the bundle's last answer of a choice holds the step, the answer and the comment only before the change; design.md (Interface sheet, Kernel store) leaves fields out when the answer has none.
	// Fails when: the bundle of write after the answer go with the comment ok at the choice decide holds a key fields, or another answer than exactly the step decide, the answer go and the comment ok
	h, r := waitingAtDecide(t)
	h.answer(r.ID, "go", "ok")
	h.drain()
	got, raw := h.lastBundleAnswer()
	want := map[string]any{"step": "decide", "answer": "go", "comment": "ok"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the bundle of write holds the answer %v, want %v\nbundle: %s", got, want, raw)
	}
}

// --- The refusals of the fields of a form ---

// refusedAtForm answers go with the fields given at the form decide, and
// checks that AnswerGate refuses it with an error that wraps
// ErrAnswerRefused and names each part, that nothing is written, and that
// the run still waits at decide.
func refusedAtForm(t *testing.T, fields string, parts ...string) {
	t.Helper()
	h, r := waitingAtForm(t)
	before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
	var given map[string]json.RawMessage
	if fields != "" {
		given = fieldsOf(t, fields)
	}
	_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "go", Fields: given})
	if !errors.Is(err, ErrAnswerRefused) {
		t.Fatalf("AnswerGate go with the fields %q returned %v, want an error that wraps ErrAnswerRefused", fields, err)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("the refusal %q does not name %s", err, part)
		}
	}
	h.nothingWritten("a refused form answer", before, feedback)
	h.expect(r.ID, Waiting, "decide")
}

func TestAnswerGateAtAFormRefusesAMissingRequiredField(t *testing.T) {
	// Scenario: A missing required field is refused
	// Fails when: AnswerGate at the form decide takes an answer that carries no value for the required budget (no fields, only the optional fields, or budget null), gives an error that wraps no ErrAnswerRefused or does not name budget, writes anything, or the run no longer waits at decide
	rows := []struct{ name, fields string }{
		{"no fields", ""},
		{"an empty map of fields", `{}`},
		{"only the optional fields", `{"model": "small", "note": "keep it cheap", "rush": true}`},
		{"budget null", `{"budget": null}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			refusedAtForm(t, row.fields, "budget")
		})
	}
}

func TestAnswerGateAtAFormRefusesAValueOfTheWrongType(t *testing.T) {
	// Scenario: A value of the wrong type is refused
	// Fails when: AnswerGate at the form decide takes a value that is not of its field's type (the text "five" or "5", or true, for the number budget; a number for the text note; the text "yes" or a number for the boolean rush; a number for the pick model, where only the field must be named), gives an error that wraps no ErrAnswerRefused, does not name the field and its type, writes anything, or the run no longer waits
	rows := []struct {
		name, fields string
		parts        []string
	}{
		{"the text five for budget", `{"budget": "five"}`, []string{"budget", "number"}},
		{"the text 5 for budget", `{"budget": "5"}`, []string{"budget", "number"}},
		{"true for budget", `{"budget": true}`, []string{"budget", "number"}},
		{"a list for budget", `{"budget": [5]}`, []string{"budget", "number"}},
		{"a number for note", `{"budget": 5, "note": 5}`, []string{"note", "text"}},
		{"the text yes for rush", `{"budget": 5, "rush": "yes"}`, []string{"rush", "boolean"}},
		{"a number for rush", `{"budget": 5, "rush": 1}`, []string{"rush", "boolean"}},
		{"a number for model", `{"budget": 5, "model": 1}`, []string{"model"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			refusedAtForm(t, row.fields, row.parts...)
		})
	}
}

func TestAnswerGateAtAFormRefusesAValueThatThePickDoesNotDeclare(t *testing.T) {
	// Scenario: A value that the pick does not declare is refused
	// Fails when: AnswerGate at the form decide takes a value of the pick model that it does not declare (huge, Large or the empty text), gives an error that wraps no ErrAnswerRefused, does not name the field model and its declared values small and large, writes anything, or the run no longer waits
	rows := []struct{ name, fields string }{
		{"huge", `{"budget": 5, "model": "huge"}`},
		{"Large", `{"budget": 5, "model": "Large"}`},
		{"the empty text", `{"budget": 5, "model": ""}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			refusedAtForm(t, row.fields, "model", "small", "large")
		})
	}
}

func TestAnswerGateAtAFormRefusesAFieldThatTheFormDoesNotDeclare(t *testing.T) {
	// Scenario: A field that the form does not declare is refused
	// Fails when: AnswerGate at the form decide takes the answer go with budget 5 and a field colour that the form does not declare, gives an error that wraps no ErrAnswerRefused or does not name colour, writes anything, or the run no longer waits
	refusedAtForm(t, `{"budget": 5, "colour": "red"}`, "colour")
}

func TestAnswerGateRefusesFieldsAtAGateThatIsNotAForm(t *testing.T) {
	// Scenario: Fields at a choice are refused
	// Fails when: AnswerGate with the field budget 5 at a choice or at a review is taken, gives an error that wraps no ErrAnswerRefused, does not say "only a form takes fields", writes anything, or the run no longer waits at its gate
	rows := []struct {
		name, answer, gate string
		wait               func(t *testing.T) (*harness, Run)
	}{
		{"a choice", "go", "decide", waitingAtDecide},
		{"a review", "approve", "plan", func(t *testing.T) (*harness, Run) { return waitingAtReview(t, reviewResearch) }},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, r := row.wait(t)
			before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
			_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: row.answer, Fields: fieldsOf(t, `{"budget": 5}`)})
			if !errors.Is(err, ErrAnswerRefused) {
				t.Fatalf("AnswerGate with a field at %s returned %v, want an error that wraps ErrAnswerRefused", row.name, err)
			}
			if !strings.Contains(err.Error(), "only a form takes fields") {
				t.Errorf("the refusal %q does not say that only a form takes fields", err)
			}
			h.nothingWritten("fields at "+row.name, before, feedback)
			h.expect(r.ID, Waiting, row.gate)
		})
	}
}
