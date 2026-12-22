package kernel

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// The store tests of the end of a stopping run (run-actions, slice S3;
// design.md, Interface sheet, Kernel store): EndStopped and Requeue, on a
// real SQLite file in a temp folder. A stopping run is put in place with
// the store's own Begin and Abandon (stoppingAtScope).

func TestEndStoppedEndsAStoppingRunWithWhoAskedAndTheReason(t *testing.T) {
	// Scenario: Only a stopping run is ended as stopped
	// Fails when: EndStopped of a stopping run returns an error, leaves the row off abandoned at scope, or writes no loom.run.end as the last entry, more than one, or one at another step or with other attrs than exactly status abandoned, by cli and reason wrong question from the stop request
	h, r := stoppingAtScope(t)
	if err := h.store.EndStopped(r.ID); err != nil {
		t.Fatalf("EndStopped of a stopping run returned %v, want no error", err)
	}
	h.expect(r.ID, Abandoned, "scope")
	end := h.theEnd(r.ID)
	want := map[string]any{"status": "abandoned", "by": "cli", "reason": "wrong question"}
	if got := jsonOf(t, end.Attrs); end.Step != "scope" || !reflect.DeepEqual(got, want) {
		t.Errorf("the loom.run.end entry is at %q with the attrs %v, want at scope with %v", end.Step, got, want)
	}
}

func TestEndStoppedOfAStopRequestWithNoReasonHoldsNoReason(t *testing.T) {
	// Scenario: Only a stopping run is ended as stopped
	// Fails when: EndStopped of a run that the viewer stopped with no reason writes an end whose attrs are not exactly status abandoned and by viewer, as when it writes a reason attr (even an empty one) or names the command line
	h, r := runningAtScope(t)
	if _, err := h.store.Abandon(r.ID, ByViewer, ""); err != nil {
		t.Fatal(err)
	}
	if err := h.store.EndStopped(r.ID); err != nil {
		t.Fatalf("EndStopped of a stopping run returned %v, want no error", err)
	}
	want := map[string]any{"status": "abandoned", "by": "viewer"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the loom.run.end entry has the attrs %v, want %v", got, want)
	}
}

func TestEndStoppedRefusesARunThatIsNotStoppingAndWritesNothing(t *testing.T) {
	// Scenario: Only a stopping run is ended as stopped
	// Fails when: EndStopped of a ready, running, waiting, delivered or abandoned run returns no error, returns for an ended run an error that does not wrap ErrRunEnded, returns for an open run an error that does not name its status, or changes the run's row or journal
	rows := []struct {
		name  string
		setUp func(t *testing.T) (*harness, Run)
		ended bool
	}{
		{"ready", func(t *testing.T) (*harness, Run) {
			h := newHarness(t, topology(t, research), researchReplies())
			return h, h.start()
		}, false},
		{"running", runningAtScope, false},
		{"waiting", waitingAtPlan, false},
		{"delivered", deliveredRun, true},
		{"abandoned", func(t *testing.T) (*harness, Run) {
			h, r := waitingAtPlan(t)
			if _, err := h.store.Abandon(r.ID, ByCLI, "no longer needed"); err != nil {
				t.Fatal(err)
			}
			return h, r
		}, true},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, r := row.setUp(t)
			if got := string(h.get(r.ID).Status); got != row.name {
				t.Fatalf("the run is %s, the test needs it %s", got, row.name)
			}
			before := h.snapshot(r.ID)
			err := h.store.EndStopped(r.ID)
			switch {
			case err == nil:
				t.Errorf("EndStopped of a %s run returned no error", row.name)
			case row.ended && !errors.Is(err, ErrRunEnded):
				t.Errorf("EndStopped of a %s run returned %v, want an error that wraps ErrRunEnded", row.name, err)
			case !row.ended && !strings.Contains(err.Error(), row.name):
				t.Errorf("EndStopped of a %s run returned %q, want an error that names the status %s", row.name, err, row.name)
			}
			h.same("the refused EndStopped", before)
		})
	}
}

func TestRequeueEndsAStoppingRunAsAbandonedWithItsStopRequest(t *testing.T) {
	// Scenario: A stop asked while no serve runs
	// Fails when: Requeue at the start of loom serve leaves a stopping run stopping, makes it ready with a loom.retry entry, or ends it with a journal other than its start, its step start, its stop request and one loom.run.end of exactly status abandoned, by cli and reason wrong question
	h, r := stoppingAtScope(t)
	if err := h.store.Requeue(); err != nil {
		t.Fatalf("Requeue returned %v, want no error", err)
	}
	h.expect(r.ID, Abandoned, "scope")
	want := []string{"loom.run.start scope", "loom.step.start scope", "loom.stop_request.start scope", "loom.run.end scope"}
	if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
	attrs := map[string]any{"status": "abandoned", "by": "cli", "reason": "wrong question"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, attrs) {
		t.Errorf("the loom.run.end entry has the attrs %v, want %v", got, attrs)
	}
}

func TestRequeueStillMakesARunningRunReadyBesideAStoppingRun(t *testing.T) {
	// Scenario: A stop asked while no serve runs
	// Guard: Requeue still makes each running run ready with a loom.retry entry, as before, also when the store holds a stopping run.
	// Fails when: Requeue on a store with a running and a stopping run leaves the running run running, ends it, or writes no loom.retry entry for it
	h, stopping := stoppingAtScope(t)
	running := h.start()
	if err := h.store.Begin(running, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := h.store.Requeue(); err != nil {
		t.Fatalf("Requeue returned %v, want no error", err)
	}
	h.expect(running.ID, Ready, "scope")
	want := []string{"loom.run.start scope", "loom.step.start scope", "loom.retry scope"}
	if got := h.events(running.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal of the running run:\n got %v\nwant %v", got, want)
	}
	if got := h.get(stopping.ID).Status; got == Running || got == Ready {
		t.Errorf("the stopping run is %s after Requeue, want it not running and not ready", got)
	}
}

func TestEndStoppedEndsAStoppingRunWithNoStopRequestWithNoOneWhoAsked(t *testing.T) {
	// Scenario: A stopping run with no stop request is still ended
	// Guard: EndStopped already ends such a run; the owner kept this behaviour in verify.
	// Fails when: EndStopped of a stopping run whose journal holds no loom.stop_request.start returns an error, leaves the row off abandoned at scope, or writes a loom.run.end with other attrs than exactly status abandoned, as when it names someone who asked or writes a reason
	h, r := runningAtScope(t)
	// The store writes a stop request with every stopping status, so the
	// test sets the status alone on its own temporary store.
	res, err := h.store.db.Exec(`UPDATE runs SET status = ? WHERE id = ?`, Stopping, r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("set the status of %d runs (err %v), want 1", n, err)
	}
	h.expect(r.ID, Stopping, "scope")
	if got, want := h.events(r.ID), []string{"loom.run.start scope", "loom.step.start scope"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the test needs a journal with no stop request:\n got %v\nwant %v", got, want)
	}
	if err := h.store.EndStopped(r.ID); err != nil {
		t.Fatalf("EndStopped of a stopping run with no stop request returned %v, want no error", err)
	}
	h.expect(r.ID, Abandoned, "scope")
	want := map[string]any{"status": "abandoned"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the loom.run.end entry has the attrs %v, want %v", got, want)
	}
}
