package kernel

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// The store tests of AnswerGate at a choice gate (gate-link, slice S1;
// design.md, Interface sheet, Kernel store), on a real SQLite file in a temp
// folder. A gate with no gate_kind and no list of methods is a choice, and a
// run stored before gate kinds with a gate that lists only the command line
// is a choice too. The command line and the viewer serve a choice, a page
// does not.

// choose is a workflow whose gate decide declares no gate_kind and no list
// of methods: a choice between go and stop.
const choose = `{
  "schema": "loom.workflow/v1",
  "name": "choose",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "decide"}},
    "decide": {"kind": "gate", "answers": ["go", "stop"], "on": {"go": "write", "stop": "abandon"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

func chooseReplies() map[string][]reply {
	return map[string][]reply{
		"scope": {ok(`{"plan": "p"}`)},
		"write": {ok(`{"title": "T"}`)},
	}
}

// waitingAtDecide starts a run of choose and drains it, so that it waits at
// the choice gate decide.
func waitingAtDecide(t *testing.T) (*harness, Run) {
	t.Helper()
	h := newHarness(t, topology(t, choose), chooseReplies())
	r := h.start()
	h.drain()
	h.expect(r.ID, Waiting, "decide")
	return h, r
}

// gateAnswers returns the run's loom.gate.answer entries.
func (h *harness) gateAnswers(id string) []Entry {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	var out []Entry
	for _, e := range entries {
		if e.Event == EventGateAnswer {
			out = append(out, e)
		}
	}
	return out
}

// oneAnswerAttrs returns the attrs of the run's one loom.gate.answer entry,
// at the gate given.
func (h *harness) oneAnswerAttrs(id, gate string) any {
	h.t.Helper()
	answers := h.gateAnswers(id)
	if len(answers) != 1 || answers[0].Step != gate {
		h.t.Fatalf("the run has %d loom.gate.answer entries, want one at %s\njournal: %v", len(answers), gate, h.events(id))
	}
	return jsonOf(h.t, answers[0].Attrs)
}

// feedbackCount is the number of feedback records of the run.
func (h *harness) feedbackCount(id string) int {
	h.t.Helper()
	rows, err := h.store.Feedback(id)
	if err != nil {
		h.t.Fatal(err)
	}
	return len(rows)
}

// nothingWritten checks that a refused answer left the run's row, its
// journal and its feedback records as they were.
func (h *harness) nothingWritten(what string, before rowAndJournal, feedback int) {
	h.t.Helper()
	h.same(what, before)
	if got := h.feedbackCount(before.run.ID); got != feedback {
		h.t.Errorf("%s: the run has %d feedback records, want %d as before", what, got, feedback)
	}
}

// withOldGateMethods rewrites the stored topology of a run as a kernel
// before gate kinds wrote it: the gate given lists the methods given, and
// no step names a gate_kind.
func withOldGateMethods(t *testing.T, store *SQLite, runID, gate, methods string) {
	t.Helper()
	var text string
	if err := store.db.QueryRow(`SELECT topology FROM runs WHERE id = ?`, runID).Scan(&text); err != nil {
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
		if step["id"] == gate {
			step["methods"] = jsonOf(t, json.RawMessage(methods))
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
	storeTopology(t, store, runID, string(raw))
}

// --- A choice through each method ---

func TestAnswerGateFromTheViewerMovesAChoiceOn(t *testing.T) {
	// Scenario: The viewer answers a choice
	// Fails when: AnswerGate with the method viewer and the answer go at a gate with no gate_kind returns an error, or leaves the run other than ready at write, the step that go leads to
	h, r := waitingAtDecide(t)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "go"}); err != nil {
		t.Fatalf("AnswerGate through the viewer at a choice: %v", err)
	}
	h.expect(r.ID, Ready, "write")
}

func TestAnswerGateFromTheViewerNamesTheViewerInTheJournal(t *testing.T) {
	// Scenario: An answer from the viewer names the viewer
	// Fails when: the loom.gate.answer entry of an answer through the viewer is missing, is not at the gate decide, or has other attrs than exactly the answer go and the method viewer, as when it names command or no method
	h, r := waitingAtDecide(t)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "go"}); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"answer": "go", "method": "viewer"}
	if got := h.oneAnswerAttrs(r.ID, "decide"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

func TestAnswerGateFromTheCommandLineNamesTheCommandLineInTheJournal(t *testing.T) {
	// Scenario: An answer from the command line names the command line
	// Fails when: AnswerGate with the method command at a choice is refused, or its loom.gate.answer entry has other attrs than exactly the answer go and the method command, as when every answer is written as the viewer's
	h, r := waitingAtDecide(t)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "go"}); err != nil {
		t.Fatalf("AnswerGate through the command line at a choice: %v", err)
	}
	want := map[string]any{"answer": "go", "method": "command"}
	if got := h.oneAnswerAttrs(r.ID, "decide"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

func TestAnswerGateStoresTheAnswerOfTheViewerWithItsComment(t *testing.T) {
	// Scenario: A waiting gate is answered from the viewer
	// Fails when: an answer approve with the comment looks right through the viewer stores no feedback record of kind answer, or one with another value than approve, another reason than looks right, or at another step than plan
	h, r := waitingAtPlan(t)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "approve", Comment: "looks right"}); err != nil {
		t.Fatal(err)
	}
	rows, err := h.store.Feedback(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("the run has %d feedback records, want the one answer", len(rows))
	}
	got := rows[0]
	if got.Kind != FeedbackAnswer || got.Step != "plan" || !reflect.DeepEqual(jsonOf(t, got.Value), "approve") || got.Reason != "looks right" {
		t.Errorf("the record is of kind %q at %q with the value %s and the reason %q, want an answer at plan, \"approve\" and looks right",
			got.Kind, got.Step, got.Value, got.Reason)
	}
}

func TestAnswerGateThroughAPageAtAChoiceIsRefused(t *testing.T) {
	// Scenario: A page does not answer a choice
	// Fails when: AnswerGate with the method annotate at a gate with no gate_kind is taken, gives an error that wraps no ErrAnswerRefused, gives a message that does not name the methods command and viewer, or writes anything
	h, r := waitingAtDecide(t)
	before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
	_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodAnnotate, Answer: "go"})
	if !errors.Is(err, ErrAnswerRefused) {
		t.Fatalf("AnswerGate through a page at a choice returned %v, want an error that wraps ErrAnswerRefused", err)
	}
	for _, method := range []string{"command", "viewer"} {
		if !strings.Contains(err.Error(), method) {
			t.Errorf("the refusal %q does not name the method %s", err, method)
		}
	}
	h.nothingWritten("a page at a choice", before, feedback)
	h.expect(r.ID, Waiting, "decide")
}

func TestServesGivesTheMethodsOfEachGateKind(t *testing.T) {
	// Scenario: A page does not answer a choice
	// Fails when: the command line or the viewer does not serve a gate kind, the page of a module serves a choice or a form, or does not serve a review
	rows := []struct {
		method, kind string
		want         bool
	}{
		{MethodCommand, GateChoice, true},
		{MethodCommand, GateReview, true},
		{MethodCommand, GateForm, true},
		{MethodViewer, GateChoice, true},
		{MethodViewer, GateReview, true},
		{MethodViewer, GateForm, true},
		{MethodAnnotate, GateReview, true},
		{MethodAnnotate, GateChoice, false},
		{MethodAnnotate, GateForm, false},
	}
	for _, row := range rows {
		t.Run(row.method+" at "+row.kind, func(t *testing.T) {
			if got := Serves(row.method, row.kind); got != row.want {
				t.Errorf("Serves(%q, %q) = %v, want %v", row.method, row.kind, got, row.want)
			}
		})
	}
}

// --- The refusals ---

func TestAnswerGateOfAnUnknownRunIsNotFound(t *testing.T) {
	// Scenario: An answer of an unknown run is not found
	// Fails when: AnswerGate of a run id that the store does not hold gives an error that wraps no ErrRunNotFound, a message that does not name the id r-nope, or creates a run or changes the waiting run of the store
	h, r := waitingAtDecide(t)
	before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
	_, err := h.store.AnswerGate("r-nope", GateAnswer{Method: MethodViewer, Answer: "go"})
	if !errors.Is(err, ErrRunNotFound) || !strings.Contains(err.Error(), "r-nope") {
		t.Fatalf("AnswerGate of r-nope returned %v, want an error that wraps ErrRunNotFound and names r-nope", err)
	}
	if _, ok, _ := h.store.Get("r-nope"); ok {
		t.Errorf("the store holds a run r-nope after the answer")
	}
	h.nothingWritten("an unknown run", before, feedback)
}

func TestAnswerGateOfARunThatDoesNotWaitIsRefused(t *testing.T) {
	// Scenario: An answer to a run that does not wait is refused
	// Fails when: AnswerGate through the viewer of a run that is ready at an agent step, delivered or abandoned is taken, gives an error that wraps no ErrNotWaiting, or changes the run's row, journal or feedback records
	rows := []struct {
		name   string
		status Status
		to     func(h *harness, id string)
	}{
		{"ready at scope", Ready, func(h *harness, id string) {}},
		{"delivered", Delivered, func(h *harness, id string) {
			h.drain()
			h.answer(id, "go", "")
			h.drain()
		}},
		{"abandoned at decide", Abandoned, func(h *harness, id string) {
			h.drain()
			h.answer(id, "stop", "")
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h := newHarness(t, topology(t, choose), chooseReplies())
			r := h.start()
			row.to(h, r.ID)
			if got := h.get(r.ID).Status; got != row.status {
				t.Fatalf("the run is %s, want %s", got, row.status)
			}
			before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
			_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "go"})
			if !errors.Is(err, ErrNotWaiting) {
				t.Fatalf("AnswerGate of a run that is %s returned %v, want an error that wraps ErrNotWaiting", row.name, err)
			}
			h.nothingWritten(row.name, before, feedback)
		})
	}
}

func TestAnswerGateRefusesAnAnswerThatTheGateDoesNotDeclare(t *testing.T) {
	// Scenario: An undeclared answer is refused
	// Fails when: AnswerGate through the viewer of the answer maybe at a gate that declares approve and revise is taken, gives an error that wraps no ErrAnswerRefused, gives a message that does not name approve and revise, or writes anything
	h, r := waitingAtPlan(t)
	before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
	_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "maybe"})
	if !errors.Is(err, ErrAnswerRefused) {
		t.Fatalf("AnswerGate of maybe returned %v, want an error that wraps ErrAnswerRefused", err)
	}
	for _, answer := range []string{"approve", "revise"} {
		if !strings.Contains(err.Error(), answer) {
			t.Errorf("the refusal %q does not name the answer %s", err, answer)
		}
	}
	h.nothingWritten("an undeclared answer", before, feedback)
	h.expect(r.ID, Waiting, "plan")
}

// --- A gate stored before gate kinds ---

func TestAnswerGateFromTheViewerAnswersAnOldGateThatListsOnlyTheCommandLine(t *testing.T) {
	// Scenario: An old gate with the command line only is a choice
	// Fails when: at a run whose stored gate lists only the method command and names no gate_kind, AnswerGate through the viewer is refused because the list does not hold viewer, the run does not move on to research, or the answer entry does not name the method viewer
	h, r := waitingAtPlan(t)
	withOldGateMethods(t, h.store, r.ID, "plan", `[{"kind": "command"}]`)
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodViewer, Answer: "approve"}); err != nil {
		t.Fatalf("AnswerGate through the viewer at an old gate of the command line: %v", err)
	}
	h.expect(r.ID, Ready, "research")
	want := map[string]any{"answer": "approve", "method": "viewer"}
	if got := h.oneAnswerAttrs(r.ID, "plan"); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entry has the attrs %v, want %v", got, want)
	}
}

func TestAnswerGateThroughAPageAtAnOldGateThatListsOnlyTheCommandLineIsRefused(t *testing.T) {
	// Scenario: An old gate with the command line only is a choice
	// Fails when: at a run whose stored gate lists only the method command, the old list is read as a review, so AnswerGate through the method annotate is taken, or its refusal wraps no ErrAnswerRefused, does not name command and viewer, or writes anything
	h, r := waitingAtPlan(t)
	withOldGateMethods(t, h.store, r.ID, "plan", `[{"kind": "command"}]`)
	before, feedback := h.snapshot(r.ID), h.feedbackCount(r.ID)
	_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodAnnotate, Answer: "approve"})
	if !errors.Is(err, ErrAnswerRefused) {
		t.Fatalf("AnswerGate through a page at an old choice returned %v, want an error that wraps ErrAnswerRefused", err)
	}
	for _, method := range []string{"command", "viewer"} {
		if !strings.Contains(err.Error(), method) {
			t.Errorf("the refusal %q does not name the method %s", err, method)
		}
	}
	h.nothingWritten("a page at an old choice", before, feedback)
}
