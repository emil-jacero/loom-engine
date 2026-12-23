package kernel

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// fileRows are the two comments of a file that comes with an answer.
func fileRows(run string) []FeedbackRow {
	person := Author{Kind: AuthorPerson}
	return []FeedbackRow{
		{Run: run, Step: "scope", Digest: "d1", Kind: FeedbackComment, Value: []byte(`"first remark"`), Author: person},
		{Run: run, Step: "scope", Digest: "d1", Kind: FeedbackComment, Value: []byte(`"second remark"`), Author: person},
	}
}

func kinds(rows []FeedbackRow) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Kind)
	}
	slices.Sort(out)
	return out
}

// expectNeither checks that a refused or stopped save left the run waiting
// at its gate, with no answer in the journal and no record.
func expectNeither(t *testing.T, h *harness, id string) {
	t.Helper()
	h.expect(id, Waiting, "plan")
	if slices.Contains(h.events(id), "loom.gate.answer plan") {
		t.Errorf("the journal holds the answer: %v", h.events(id))
	}
	rows, err := h.store.Feedback(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Errorf("the store holds %d records, want none: %v", len(rows), kinds(rows))
	}
}

// Scenario: A stop halfway leaves both or neither. The save stops at each of
// its points in turn, and the store is opened again as after a restart.
func TestAnswerStoppedHalfwayLeavesBothOrNeither(t *testing.T) {
	for n := 1; n <= 50; n++ {
		h := newHarness(t, topology(t, research), researchReplies())
		r := h.start()
		h.drain()
		h.expect(r.ID, Waiting, "plan")

		calls, fired := 0, false
		h.store.Stop = func() error {
			calls++
			if calls == n {
				fired = true
				return errors.New("stopped by the test")
			}
			return nil
		}
		_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "revise", Comment: "narrower", Rows: fileRows(r.ID)})
		h.open()

		if !fired {
			// The save ran to its end: it has the answer and every record.
			if err != nil {
				t.Fatalf("the save with no stop failed: %v", err)
			}
			if n < 2 {
				t.Fatalf("the save has %d failure points, want at least 1", n-1)
			}
			if !slices.Contains(h.events(r.ID), "loom.gate.answer plan") {
				t.Errorf("the journal has no answer: %v", h.events(r.ID))
			}
			if st := h.get(r.ID); st.Status == Waiting {
				t.Errorf("the run still waits after a saved answer")
			}
			rows, ferr := h.store.Feedback(r.ID)
			if ferr != nil {
				t.Fatal(ferr)
			}
			if want := []string{"answer", "comment", "comment"}; !slices.Equal(kinds(rows), want) {
				t.Errorf("records %v, want %v", kinds(rows), want)
			}
			return
		}
		if err == nil || !strings.Contains(err.Error(), "stopped by the test") {
			t.Fatalf("stop %d: Answer returned %v, want the stop", n, err)
		}
		expectNeither(t, h, r.ID)
	}
	t.Fatal("the save never ran to its end")
}

// Scenario: A refused record saves nothing, at the store. A record that
// repeats an unknown id is refused, and the answer is not saved either.
func TestAnswerWithARefusedRowSavesNothing(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.drain()
	rows := fileRows(r.ID)
	rows[1].Repeats = "f-999"
	_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "revise", Rows: rows})
	if err == nil || !strings.Contains(err.Error(), "f-999") {
		t.Fatalf("AnswerGate returned %v, want a refusal that names f-999", err)
	}
	h.open()
	expectNeither(t, h, r.ID)
}
