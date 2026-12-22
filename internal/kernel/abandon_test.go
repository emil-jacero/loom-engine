package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// The tests of Abandon of a ready and a waiting run (run-actions, slice S1;
// design.md, Interface sheet, Kernel store), on a real SQLite file in a temp
// folder. A run of research waits at the gate plan after one drain, and is
// ready at scope before it.

// waitingAtPlan starts a run of research and drains it, so that it waits at
// the gate plan.
func waitingAtPlan(t *testing.T) (*harness, Run) {
	t.Helper()
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.drain()
	h.expect(r.ID, Waiting, "plan")
	return h, r
}

// endEntries returns the run's loom.run.end entries, and whether the last
// entry of its journal is one of them.
func (h *harness) endEntries(id string) ([]Entry, bool) {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	var ends []Entry
	for _, e := range entries {
		if e.Event == EventRunEnd {
			ends = append(ends, e)
		}
	}
	last := len(entries) > 0 && entries[len(entries)-1].Event == EventRunEnd
	return ends, last
}

// theEnd returns the run's one loom.run.end entry, which must be the last
// entry of its journal.
func (h *harness) theEnd(id string) Entry {
	h.t.Helper()
	ends, last := h.endEntries(id)
	if len(ends) != 1 || !last {
		h.t.Fatalf("the run has %d loom.run.end entries, the last entry is one: %v, want one end and the last entry\njournal: %v",
			len(ends), last, h.events(id))
	}
	return ends[0]
}

// jsonOf reads raw JSON as a value to compare.
func jsonOf(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s is no JSON: %v", raw, err)
	}
	return v
}

// rowAndJournal is the row and the journal of a run, to hold against a later read.
type rowAndJournal struct {
	run     Run
	journal []Entry
}

func (h *harness) snapshot(id string) rowAndJournal {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	return rowAndJournal{h.get(id), entries}
}

func (h *harness) same(what string, before rowAndJournal) {
	h.t.Helper()
	after := h.snapshot(before.run.ID)
	if !reflect.DeepEqual(before.run, after.run) {
		h.t.Errorf("%s: the row changed:\nbefore %+v\nafter  %+v", what, before.run, after.run)
	}
	if !reflect.DeepEqual(before.journal, after.journal) {
		h.t.Errorf("%s: the journal changed: %d entries before, %d after", what, len(before.journal), len(after.journal))
	}
}

func TestAbandonEndsAWaitingRunAsAbandonedAtItsGate(t *testing.T) {
	// Scenario: A waiting run is abandoned
	// Fails when: Abandon of a run that waits at the gate plan returns another status than abandoned, returns an error, or leaves the row other than abandoned at plan
	h, r := waitingAtPlan(t)
	status, err := h.store.Abandon(r.ID, ByCLI, "")
	if err != nil || status != Abandoned {
		t.Fatalf("Abandon of a waiting run returned %q, %v, want abandoned and no error", status, err)
	}
	h.expect(r.ID, Abandoned, "plan")
}

func TestAbandonEndsAReadyRunThatIsNeverLaunched(t *testing.T) {
	// Scenario: A ready run is abandoned
	// Fails when: Abandon of a ready run returns another status than abandoned, moves the run off its step scope, or leaves it ready so that loom serve launches it later
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	status, err := h.store.Abandon(r.ID, ByCLI, "")
	if err != nil || status != Abandoned {
		t.Fatalf("Abandon of a ready run returned %q, %v, want abandoned and no error", status, err)
	}
	h.expect(r.ID, Abandoned, "scope")
	h.drain()
	if len(h.runner.calls) != 0 {
		t.Errorf("the abandoned run was launched %d times, want never", len(h.runner.calls))
	}
	h.expect(r.ID, Abandoned, "scope")
}

func TestAbandonWithAReasonWritesTheEndWithWhoAskedAndTheReason(t *testing.T) {
	// Scenario: The end entry names the command line and the reason
	// Fails when: the run's last journal entry is not loom.run.end at its step, or its attrs are not exactly the status abandoned, by cli and the reason no longer needed, or its body is not {}
	h, r := waitingAtPlan(t)
	if _, err := h.store.Abandon(r.ID, ByCLI, "no longer needed"); err != nil {
		t.Fatal(err)
	}
	end := h.theEnd(r.ID)
	want := map[string]any{"status": "abandoned", "by": "cli", "reason": "no longer needed"}
	if got := jsonOf(t, end.Attrs); !reflect.DeepEqual(got, want) || end.Step != "plan" {
		t.Errorf("the end entry at %q has the attrs %s, want at plan %v", end.Step, end.Attrs, want)
	}
	if got := jsonOf(t, end.Body); !reflect.DeepEqual(got, map[string]any{}) {
		t.Errorf("the end entry has the body %s, want {}", end.Body)
	}
}

func TestAbandonFromTheViewerNamesTheViewer(t *testing.T) {
	// Scenario: A waiting run is abandoned from the viewer
	// Fails when: Abandon with who asked viewer writes another who asked than viewer, or drops the reason wrong memory
	h, r := waitingAtPlan(t)
	if _, err := h.store.Abandon(r.ID, ByViewer, "wrong memory"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"status": "abandoned", "by": "viewer", "reason": "wrong memory"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the end entry has the attrs %v, want %v", got, want)
	}
}

func TestAbandonWithNoReasonLeavesTheReasonOut(t *testing.T) {
	// Scenario: An abandon with no reason holds no reason
	// Fails when: an abandon with an empty reason writes a reason attr (even an empty one) into loom.run.end, or drops the status or who asked
	h, r := waitingAtPlan(t)
	if _, err := h.store.Abandon(r.ID, ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"status": "abandoned", "by": "cli"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the end entry has the attrs %v, want %v", got, want)
	}
}

func TestARunEndedByItsWorkflowNamesNoOne(t *testing.T) {
	// Scenario: A run ended by its workflow names no one
	// Guard: an end that Next writes holds the status alone today; the test keeps it while by and reason are added.
	// Fails when: the loom.run.end entry of a run that ended because its step's outcome is not in the on map holds who asked, a reason, or another status than abandoned
	replies := researchReplies()
	replies["scope"] = []reply{{out: `{"outcome": "escalate", "error": "the question is out of scope"}`}}
	h := newHarness(t, topology(t, research), replies)
	r := h.start()
	h.drain()
	h.expect(r.ID, Abandoned, "scope")
	want := map[string]any{"status": "abandoned"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the end entry has the attrs %v, want %v", got, want)
	}
}

func TestAbandonOfAnUnknownRunIsNotFoundAndWritesNothing(t *testing.T) {
	// Scenario: An unknown run is refused
	// Fails when: Abandon of a run id that the store does not hold returns no error, an error that does not wrap ErrRunNotFound, another message than "run r-nope: not found", or writes a row or a journal entry
	h, r := waitingAtPlan(t)
	before := h.snapshot(r.ID)
	_, err := h.store.Abandon("r-nope", ByCLI, "no longer needed")
	if !errors.Is(err, ErrRunNotFound) {
		t.Fatalf("Abandon of an unknown run returned %v, want an error that wraps ErrRunNotFound", err)
	}
	if err.Error() != "run r-nope: not found" {
		t.Errorf("the error is %q, want %q", err.Error(), "run r-nope: not found")
	}
	if _, ok, _ := h.store.Get("r-nope"); ok {
		t.Errorf("the store holds a row for r-nope after the refused abandon")
	}
	if entries, _ := h.store.Journal("r-nope"); len(entries) != 0 {
		t.Errorf("the store holds %d journal entries for r-nope, want none", len(entries))
	}
	if runs, _ := h.store.List(); len(runs) != 1 {
		t.Errorf("the store holds %d runs, want the one it held before", len(runs))
	}
	h.same("the other run", before)
}

func TestAnAbandonedRunHasOneEnd(t *testing.T) {
	// Scenario: An abandoned run has one end
	// Fails when: after the abandon of a waiting run the row is not abandoned, or its journal holds no loom.run.end, more than one, or one that is not the last entry
	h, r := waitingAtPlan(t)
	if _, err := h.store.Abandon(r.ID, ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	h.expect(r.ID, Abandoned, "plan")
	h.theEnd(r.ID)
}

func TestAnAbandonedRunTakesNoFurtherEndAnswerOrStepResult(t *testing.T) {
	// Scenario: An abandoned run has one end
	// Fails when: a write after the abandon of a ready or a waiting run (a second abandon, Begin, Retry, Finish of the step, or a gate answer) is not refused, is refused with an error that does not say the run has ended, or adds a journal entry or changes the row
	rows := []struct {
		name    string
		waiting bool
		write   func(h *harness, r Run) error
		ended   bool // the error must wrap ErrRunEnded
		message string
	}{
		{"a second abandon of a waiting run", true, func(h *harness, r Run) error {
			_, err := h.store.Abandon(r.ID, ByViewer, "again")
			return err
		}, true, "run %s: has ended as abandoned"},
		{"a second abandon of a ready run", false, func(h *harness, r Run) error {
			_, err := h.store.Abandon(r.ID, ByCLI, "")
			return err
		}, true, "run %s: has ended as abandoned"},
		{"Begin of the step of a ready run", false, func(h *harness, r Run) error {
			return h.store.Begin(r, []byte(`{}`))
		}, true, ""},
		{"Retry of a ready run", false, func(h *harness, r Run) error {
			return h.store.Retry(r, "launch: exit status 1")
		}, true, ""},
		{"Finish of the step of a ready run", false, func(h *harness, r Run) error {
			state, status, visits := Next(r.Topology, r.State, r.Visits, string(Done))
			return h.store.Finish(r, Record{Outcome: Done, Output: json.RawMessage(`{}`)}, state, status, visits)
		}, true, ""},
		{"an answer at the gate of a waiting run", true, func(h *harness, r Run) error {
			_, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "approve"})
			return err
		}, false, ""},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			var h *harness
			var r Run
			if row.waiting {
				h, r = waitingAtPlan(t)
				r = h.get(r.ID)
			} else {
				h = newHarness(t, topology(t, research), researchReplies())
				r = h.start()
			}
			if _, err := h.store.Abandon(r.ID, ByCLI, ""); err != nil {
				t.Fatal(err)
			}
			before := h.snapshot(r.ID)
			err := row.write(h, r)
			if err == nil {
				t.Fatalf("%s after the abandon was not refused", row.name)
			}
			if row.ended && !errors.Is(err, ErrRunEnded) {
				t.Errorf("%s after the abandon returned %v, want an error that wraps ErrRunEnded", row.name, err)
			}
			if row.message != "" {
				if want := fmt.Sprintf(row.message, r.ID); err.Error() != want {
					t.Errorf("the error is %q, want %q", err.Error(), want)
				}
			}
			h.same(row.name, before)
		})
	}
}

func TestBeginOfAnAbandonedRunStillSaysTheRunIsNotReady(t *testing.T) {
	// Scenario: A run abandoned before its launch is left alone
	// Fails when: Begin of a run that a person abandoned after the kernel picked it returns an error that no longer wraps ErrNotReady beside ErrRunEnded
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	if _, err := h.store.Abandon(r.ID, ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	err := h.store.Begin(r, []byte(`{}`))
	if !errors.Is(err, ErrRunEnded) || !errors.Is(err, ErrNotReady) {
		t.Errorf("Begin of an abandoned run returned %v, want an error that wraps ErrRunEnded and ErrNotReady", err)
	}
}
