package kernel

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// The tests of the stop request of a running run (run-actions, slice S2;
// design.md, Interface sheet, Kernel store), on a real SQLite file in a temp
// folder. A run of research is put in place as running with the store's own
// Begin, as the kernel does at a launch. The watcher, EndStopped and the
// loop's handling of a stopping run are slice S3, and not tested here.

// runningAtScope starts a run of research and begins its step scope, so
// that it is running at scope with one launch.
func runningAtScope(t *testing.T) (*harness, Run) {
	t.Helper()
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	if err := h.store.Begin(r, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	h.expect(r.ID, Running, "scope")
	return h, h.get(r.ID)
}

// stoppingAtScope is a run of research that is running at scope and got a
// stop request from the command line. The test fails when the store does
// not take the stop request.
func stoppingAtScope(t *testing.T) (*harness, Run) {
	t.Helper()
	h, r := runningAtScope(t)
	if status, err := h.store.Abandon(r.ID, ByCLI, "wrong question"); err != nil || status != Stopping {
		t.Fatalf("the test needs a stopping run: Abandon of a running run returned %q, %v, want stopping and no error", status, err)
	}
	return h, r
}

// deliveredRun is a run of research that went through its gate plan and
// was delivered.
func deliveredRun(t *testing.T) (*harness, Run) {
	t.Helper()
	h, r := waitingAtPlan(t)
	h.answer(r.ID, "approve", "")
	h.drain()
	if got := h.get(r.ID).Status; got != Delivered {
		t.Fatalf("the run is %s, the test needs it delivered\njournal: %v", got, h.events(r.ID))
	}
	return h, h.get(r.ID)
}

// lastEntry returns the last entry of the run's journal.
func (h *harness) lastEntry(id string) Entry {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	if len(entries) == 0 {
		h.t.Fatalf("the run %s has no journal entry", id)
	}
	return entries[len(entries)-1]
}

func TestAbandonOfARunningRunMakesItStopping(t *testing.T) {
	// Scenario: A running run gets a stop request
	// Fails when: Abandon of a running run is refused, returns another status than stopping, ends the run at once as abandoned, or moves the row off its state scope, its visits or its one launch
	h, r := runningAtScope(t)
	status, err := h.store.Abandon(r.ID, ByCLI, "wrong question")
	if err != nil || status != Stopping {
		t.Fatalf("Abandon of a running run returned %q, %v, want stopping and no error", status, err)
	}
	after := h.get(r.ID)
	if after.Status != Stopping || after.State != "scope" || after.Launches != 1 || !reflect.DeepEqual(after.Visits, r.Visits) {
		t.Errorf("after the stop request the row is %s at %s with %d launches and the visits %v, want stopping at scope with 1 launch and the visits %v",
			after.Status, after.State, after.Launches, after.Visits, r.Visits)
	}
}

func TestAStopRequestIsRecordedWithWhoAskedAndTheReason(t *testing.T) {
	// Scenario: The stop request is recorded with the status
	// Fails when: after the stop request of a running run with the reason too slow, the row is not stopping, or the last journal entry is not loom.stop_request.start at scope with exactly the attrs by cli and reason too slow and the body {}
	h, r := runningAtScope(t)
	if _, err := h.store.Abandon(r.ID, ByCLI, "too slow"); err != nil {
		t.Fatal(err)
	}
	if got := h.get(r.ID).Status; got != Stopping {
		t.Errorf("the run is %s, want stopping", got)
	}
	last := h.lastEntry(r.ID)
	want := map[string]any{"by": "cli", "reason": "too slow"}
	if last.Event != EventStopRequestStart || last.Step != "scope" || !reflect.DeepEqual(jsonOf(t, last.Attrs), want) {
		t.Fatalf("the last entry is %s at %q with the attrs %s, want loom.stop_request.start at scope with %v\njournal: %v",
			last.Event, last.Step, last.Attrs, want, h.events(r.ID))
	}
	if got := jsonOf(t, last.Body); !reflect.DeepEqual(got, map[string]any{}) {
		t.Errorf("the stop request has the body %s, want {}", last.Body)
	}
}

func TestAStopRequestFromTheViewerNamesTheViewerAndNoReason(t *testing.T) {
	// Scenario: A running run gets a stop request from the viewer
	// Fails when: the stop request of a running run with who asked viewer and no reason writes another who asked than viewer, writes a reason attr (even an empty one), or returns another status than stopping
	h, r := runningAtScope(t)
	status, err := h.store.Abandon(r.ID, ByViewer, "")
	if err != nil || status != Stopping {
		t.Fatalf("Abandon of a running run returned %q, %v, want stopping and no error", status, err)
	}
	last := h.lastEntry(r.ID)
	want := map[string]any{"by": "viewer"}
	if last.Event != EventStopRequestStart || !reflect.DeepEqual(jsonOf(t, last.Attrs), want) {
		t.Errorf("the last entry is %s with the attrs %s, want loom.stop_request.start with %v", last.Event, last.Attrs, want)
	}
}

func TestAStopRequestDoesNotEndTheRun(t *testing.T) {
	// Scenario: The stop request is recorded with the status
	// Fails when: the stop request of a running run writes a loom.run.end entry, or more than one entry, as when Abandon ends the run at once or writes the stop request twice
	h, r := runningAtScope(t)
	before, err := h.store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.Abandon(r.ID, ByCLI, "too slow"); err != nil {
		t.Fatal(err)
	}
	after, err := h.store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("the stop request added %d journal entries, want one\njournal: %v", len(after)-len(before), h.events(r.ID))
	}
	if ends, _ := h.endEntries(r.ID); len(ends) != 0 {
		t.Errorf("the stopping run has %d loom.run.end entries, want none", len(ends))
	}
}

func TestAbandonOfADeliveredRunIsRefusedAndWritesNothing(t *testing.T) {
	// Scenario: An ended run is refused
	// Guard: S1 built the refusal of an ended run; S2 must keep it while a running run gets a stop request.
	// Fails when: Abandon of a delivered run returns no error, an error that does not wrap ErrRunEnded, another message than "run <run>: has ended as delivered", or changes the run's row or journal
	h, r := deliveredRun(t)
	before := h.snapshot(r.ID)
	_, err := h.store.Abandon(r.ID, ByCLI, "too late")
	if !errors.Is(err, ErrRunEnded) {
		t.Fatalf("Abandon of a delivered run returned %v, want an error that wraps ErrRunEnded", err)
	}
	if want := "run " + r.ID + ": has ended as delivered"; err.Error() != want {
		t.Errorf("the error is %q, want %q", err.Error(), want)
	}
	h.same("the refused abandon", before)
}

func TestAbandonOfAStoppingRunIsRefusedAndWritesNothing(t *testing.T) {
	// Scenario: A stopping run is refused
	// Fails when: a second Abandon of a stopping run, from the command line or the viewer, returns no error, an error that does not wrap ErrRunStopping, another message than "run <run>: is already stopping", or changes the run's row or journal, as a second stop request entry
	for _, by := range []string{ByCLI, ByViewer} {
		t.Run(by, func(t *testing.T) {
			h, r := stoppingAtScope(t)
			before := h.snapshot(r.ID)
			_, err := h.store.Abandon(r.ID, by, "again")
			if !errors.Is(err, ErrRunStopping) {
				t.Fatalf("Abandon of a stopping run returned %v, want an error that wraps ErrRunStopping", err)
			}
			if want := "run " + r.ID + ": is already stopping"; err.Error() != want {
				t.Errorf("the error is %q, want %q", err.Error(), want)
			}
			h.same("the refused abandon", before)
		})
	}
}

func TestRetryAndFinishOfAStoppingRunAreRefusedAsStopping(t *testing.T) {
	// Scenario: A stopping run is refused
	// Fails when: Retry or Finish of the step of a stopping run, with the run as the kernel read it before the stop request, is not refused, is refused with an error that does not wrap ErrRunStopping, or writes a loom.retry or loom.step.end entry, or moves the row off stopping
	rows := []struct {
		name  string
		write func(h *harness, r Run) error
	}{
		{"Retry", func(h *harness, r Run) error {
			return h.store.Retry(r, "launch: exit status 1")
		}},
		{"Finish", func(h *harness, r Run) error {
			state, status, visits := Next(r.Topology, r.State, r.Visits, string(Done))
			return h.store.Finish(r, Record{Outcome: Done, Output: json.RawMessage(`{}`)}, state, status, visits)
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, r := stoppingAtScope(t)
			before := h.snapshot(r.ID)
			err := row.write(h, r)
			if !errors.Is(err, ErrRunStopping) {
				t.Fatalf("%s of a stopping run returned %v, want an error that wraps ErrRunStopping", row.name, err)
			}
			h.same(row.name+" of a stopping run", before)
		})
	}
}
