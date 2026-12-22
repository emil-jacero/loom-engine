package kernel

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// The tests of a run that ended under loom serve (run-actions, slice S1;
// design.md, Interface sheet, Kernel loop): Kernel.Tick and Kernel.Serve
// with the fake runner, on a real store. The store of the kernel is the
// real SQLite store with one race put in: a person abandons the run that
// the kernel picked, after NextReady and before Begin records its launch.
// Bundle is the one call of the store between the two.

// abandonedAfterPick is the store of the kernel. The first time the kernel
// builds the bundle of the run victim, a person abandons it from the
// command line, through the real store.
type abandonedAfterPick struct {
	*SQLite
	victim string
	done   bool
}

func (s *abandonedAfterPick) Bundle(r Run) ([]byte, error) {
	if r.ID == s.victim && !s.done {
		s.done = true
		if _, err := s.SQLite.Abandon(r.ID, ByCLI, ""); err != nil {
			return nil, err
		}
	}
	return s.SQLite.Bundle(r)
}

func TestATickLeavesARunAbandonedBeforeItsLaunchAlone(t *testing.T) {
	// Scenario: A run abandoned before its launch is left alone
	// Done when: Kernel.Tick goes on past a run that was abandoned between its pick and its launch
	// Fails when: Tick returns an error for a run that a person abandoned between its pick and its launch, returns false as if no run was ready, records a launch for it, or launches it
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.kernel.Store = &abandonedAfterPick{SQLite: h.store, victim: r.ID}
	worked, err := h.kernel.Tick(context.Background())
	if err != nil || !worked {
		t.Fatalf("Tick on a run abandoned before its launch returned %v, %v, want true and no error", worked, err)
	}
	if len(h.runner.calls) != 0 {
		t.Errorf("the abandoned run was launched %d times, want never", len(h.runner.calls))
	}
	h.expect(r.ID, Abandoned, "scope")
	want := []string{"loom.run.start scope", "loom.run.end scope"}
	if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
}

func TestServeGoesOnWithTheNextReadyRunPastARunAbandonedBeforeItsLaunch(t *testing.T) {
	// Scenario: A run abandoned before its launch is left alone
	// Done when: Kernel.Tick goes on past a run that was abandoned between its pick and its launch
	// Fails when: loom serve stops with an error at a run that a person abandoned between its pick and its launch, so the next ready run is not launched, or the abandoned run's journal holds a launch or more than one loom.run.end entry
	h := newHarness(t, topology(t, research), researchReplies())
	first := h.start()
	next := h.start()
	h.kernel.Store = &abandonedAfterPick{SQLite: h.store, victim: first.ID}
	if err := h.kernel.Serve(context.Background(), 0, true); err != nil {
		t.Fatalf("loom serve stopped with %v at a run abandoned before its launch, want it to go on", err)
	}
	h.expect(next.ID, Waiting, "plan")
	if len(h.runner.calls) != 1 || h.runner.calls[0].function != "scope" {
		t.Errorf("the launches were %v, want one launch of scope, for the next run", h.runner.calls)
	}
	h.expect(first.ID, Abandoned, "scope")
	want := []string{"loom.run.start scope", "loom.run.end scope"}
	if got := h.events(first.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal of the abandoned run:\n got %v\nwant %v", got, want)
	}
}

// beginFails is the store of the kernel, whose Begin fails with an error of
// the store that names no ended run.
type beginFails struct {
	*SQLite
}

var errDisk = errors.New("disk I/O error")

func (s beginFails) Begin(Run, []byte) error { return errDisk }

func TestServeStillStopsAtAnotherErrorOfBegin(t *testing.T) {
	// Scenario: A run abandoned before its launch is left alone
	// Guard: an error of Begin stops loom serve today; the skip covers only a run that ended (decisions.md, Which errors may loom serve skip).
	// Fails when: loom serve skips an error of Begin that does not wrap ErrRunEnded, as a fault of the store, and goes on as if the run had ended under it
	h := newHarness(t, topology(t, research), researchReplies())
	h.start()
	h.kernel.Store = beginFails{h.store}
	if err := h.kernel.Serve(context.Background(), 0, true); !errors.Is(err, errDisk) {
		t.Fatalf("loom serve returned %v at a failed Begin, want it to stop with %v", err, errDisk)
	}
}
