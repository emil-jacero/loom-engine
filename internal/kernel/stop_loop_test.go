package kernel

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

// The tests of loom serve honouring a stop (run-actions, slice S3;
// design.md, Interface sheet, Kernel loop): Kernel.Tick and Kernel.Serve on
// a real store, with a runner whose first launch a person stops through the
// real store's Abandon. Each later launch is answered by the fake runner.
// Each test has a deadline of its own, so that a loop that does not watch
// the run fails on an assertion within seconds and never hangs.

// testPoll is the Poll of the kernel in the tests of the watcher, and
// cutWithin how soon after the stop request the launch must be cut: about
// one poll interval, with room for a slow machine.
const (
	testPoll  = 100 * time.Millisecond
	cutWithin = 5 * testPoll
	// notCut is how long a launch that waits for its cut waits at most,
	// so that a kernel that never cuts it still gets an answer.
	notCut = 3 * time.Second
)

// stopRunner answers the first launch with first, called with the launch
// context, and each later launch with the fake runner.
type stopRunner struct {
	*fakeRunner
	first func(ctx context.Context) ([]byte, error)

	mu       sync.Mutex
	launches int
}

func (r *stopRunner) Launch(ctx context.Context, module string, s Step, bundle []byte, folder Folders) ([]byte, error) {
	r.mu.Lock()
	r.launches++
	n := r.launches
	r.mu.Unlock()
	if n == 1 {
		return r.first(ctx)
	}
	return r.fakeRunner.Launch(ctx, module, s, bundle, folder)
}

func (r *stopRunner) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.launches
}

// cut is what a launch that waited for its cut saw.
type cut struct {
	mu    sync.Mutex
	done  bool          // the launch context was cancelled
	after time.Duration // the time from the stop request to the cancel
}

func (c *cut) get() (bool, time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.done, c.after
}

// stoppedDuringLaunch is a first launch at work, which a person stops from
// the command line with reason, from another goroutine, as loom abandon in
// another process does. The launch then blocks until its context is
// cancelled, and records in c how long after the stop request that came. A
// launch that no one cuts fails after notCut.
func stoppedDuringLaunch(t *testing.T, h *harness, run, reason string, c *cut) func(context.Context) ([]byte, error) {
	return func(ctx context.Context) ([]byte, error) {
		asked := make(chan time.Time, 1)
		go func() {
			if _, err := h.store.Abandon(run, ByCLI, reason); err != nil {
				t.Errorf("the stop request during the launch failed: %v", err)
			}
			asked <- time.Now()
		}()
		select {
		case <-ctx.Done():
			at := <-asked
			c.mu.Lock()
			c.done, c.after = true, time.Since(at)
			c.mu.Unlock()
			return nil, ctx.Err()
		case <-time.After(notCut):
			return nil, errors.New("the launch was not cut")
		}
	}
}

// stoppedThen is a first launch that a person stops from the command line
// before it returns out and err, as a step that ends, or a launch that
// fails, just after the stop request.
func stoppedThen(t *testing.T, h *harness, run string, out []byte, err error) func(context.Context) ([]byte, error) {
	return func(context.Context) ([]byte, error) {
		if _, aerr := h.store.Abandon(run, ByCLI, "too slow"); aerr != nil {
			t.Errorf("the stop request during the launch failed: %v", aerr)
		}
		return out, err
	}
}

// serveWithin runs Serve with drain on the kernel, and fails the test when
// it has not returned within limit and two seconds more.
func serveWithin(t *testing.T, k *Kernel, limit time.Duration) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- k.Serve(ctx, 0, true) }()
	select {
	case err := <-done:
		return err
	case <-time.After(limit + 2*time.Second):
		t.Fatalf("loom serve did not return within %s", limit)
		return nil
	}
}

// tickWithin runs one Tick of the kernel, and fails the test when it has not
// returned within limit and two seconds more.
func tickWithin(t *testing.T, k *Kernel, limit time.Duration) (bool, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	type result struct {
		worked bool
		err    error
	}
	done := make(chan result, 1)
	go func() {
		worked, err := k.Tick(ctx)
		done <- result{worked, err}
	}()
	select {
	case r := <-done:
		return r.worked, r.err
	case <-time.After(limit + 2*time.Second):
		t.Fatalf("Tick did not return within %s", limit)
		return false, nil
	}
}

// stopEndedJournal is the journal of a run of research that got a stop
// request during its first launch of scope and that loom serve ended: no
// end record of the step, no loom.retry, and one loom.run.end, the last.
var stopEndedJournal = []string{
	"loom.run.start scope",
	"loom.step.start scope",
	"loom.stop_request.start scope",
	"loom.run.end scope",
}

func TestAStopRequestCutsTheLaunchWithinAboutOnePollInterval(t *testing.T) {
	// Scenario: A running step is cut
	// Done when: with a fake Runner that blocks until its context is cancelled, a stop request ends the run as abandoned within one poll interval with who asked and the reason of the request
	// Fails when: no watcher reads the run during the launch, so the launch context is not cancelled within about one poll interval of the stop request; or loom serve stops with an error, or the run does not end as abandoned at scope with a loom.run.end entry of exactly status abandoned, by cli and reason wrong question; or the step is launched again
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	var c cut
	runner := &stopRunner{fakeRunner: h.runner, first: stoppedDuringLaunch(t, h, r.ID, "wrong question", &c)}
	h.kernel.Runner = runner
	h.kernel.Poll = testPoll

	err := serveWithin(t, h.kernel, 8*time.Second)

	if done, after := c.get(); !done || after > cutWithin {
		t.Errorf("the launch was cut: %v, %s after the stop request, want cut within %s (Poll %s)", done, after, cutWithin, testPoll)
	}
	if err != nil {
		t.Fatalf("loom serve stopped with %v at a stopping run, want it to end the run and go on", err)
	}
	h.expect(r.ID, Abandoned, "scope")
	want := map[string]any{"status": "abandoned", "by": "cli", "reason": "wrong question"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the loom.run.end entry has the attrs %v, want %v", got, want)
	}
	if n := runner.count(); n != 1 {
		t.Errorf("the step was launched %d times, want once: a cut step is not launched again", n)
	}
}

func TestACutLaunchLeavesNoRetryAndServeGoesOnWithTheNextReadyRun(t *testing.T) {
	// Scenario: A cut launch leaves no retry
	// Fails when: after the cut of a stopping run's launch, its journal holds a loom.retry or a loom.step.end entry, or more or fewer than one loom.run.end, or loom serve stops instead of going on to launch the next ready run
	h := newHarness(t, topology(t, research), researchReplies())
	first := h.start()
	next := h.start()
	var c cut
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: stoppedDuringLaunch(t, h, first.ID, "wrong question", &c)}
	h.kernel.Poll = testPoll

	err := serveWithin(t, h.kernel, 8*time.Second)

	if got := h.events(first.ID); !reflect.DeepEqual(got, stopEndedJournal) {
		t.Errorf("journal of the cut run:\n got %v\nwant %v", got, stopEndedJournal)
	}
	if err != nil {
		t.Fatalf("loom serve stopped with %v after the cut, want it to go on", err)
	}
	h.expect(next.ID, Waiting, "plan")
}

func TestServeEndsAStoppingRunAtItsStartWithNoLaunch(t *testing.T) {
	// Scenario: A stop asked while no serve runs
	// Done when: Serve ends a stopping run at its start with no launch
	// Fails when: loom serve, started on a store with a run that got its stop request while no serve ran, launches the run, requeues it with a loom.retry entry, leaves it stopping, or ends it with a loom.run.end entry that is not exactly status abandoned, by cli and reason wrong question
	h, r := stoppingAtScope(t) // left running by a serve that ended, then stopped with the reason wrong question
	h.open()                   // a new loom serve starts

	if err := serveWithin(t, h.kernel, 5*time.Second); err != nil {
		t.Fatalf("loom serve returned %v, want it to end the stopping run and go on", err)
	}

	if len(h.runner.calls) != 0 {
		t.Errorf("the stopping run was launched %d times, want never", len(h.runner.calls))
	}
	h.expect(r.ID, Abandoned, "scope")
	if got := h.events(r.ID); !reflect.DeepEqual(got, stopEndedJournal) {
		t.Errorf("journal:\n got %v\nwant %v", got, stopEndedJournal)
	}
	want := map[string]any{"status": "abandoned", "by": "cli", "reason": "wrong question"}
	if got := jsonOf(t, h.theEnd(r.ID).Attrs); !reflect.DeepEqual(got, want) {
		t.Errorf("the loom.run.end entry has the attrs %v, want %v", got, want)
	}
}

func TestTheStopWinsOverAStepThatEndsAfterTheStopRequest(t *testing.T) {
	// Scenario: The stop wins over a step that ends
	// Done when: a step result that comes after a stop request is not applied
	// Fails when: Tick returns an error, or applies the valid envelope that the step returned after the stop request: the journal holds a loom.step.end entry or more or fewer than one loom.run.end, a revision of the envelope's artifact is added, or the run enters the gate plan instead of ending as abandoned at scope
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	envelope := []byte(`{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]},
		"artifacts": [{"name": "notes.md", "why": "The step wrote it.", "media_type": "text/markdown", "content": "# Notes\n"}]}`)
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: stoppedThen(t, h, r.ID, envelope, nil)}
	h.kernel.Poll = 0 // no watch: the step's end finds the run stopping

	worked, err := tickWithin(t, h.kernel, 5*time.Second)
	if err != nil || !worked {
		t.Fatalf("Tick returned %v, %v for a step that ended after a stop request, want true and no error", worked, err)
	}

	h.expect(r.ID, Abandoned, "scope")
	if got := h.events(r.ID); !reflect.DeepEqual(got, stopEndedJournal) {
		t.Errorf("journal:\n got %v\nwant %v", got, stopEndedJournal)
	}
	revs, err := h.store.RunRevisions(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 0 {
		t.Errorf("the run has %d revisions, want none: the envelope of a stopped step adds no revision", len(revs))
	}
}

func TestALaunchThatFailsWhileTheRunIsStoppingEndsTheRun(t *testing.T) {
	// Scenario: A launch that fails while the run is stopping ends the run
	// Fails when: Tick returns an error for a launch that returned no valid envelope after a stop request, or writes a loom.retry entry for it, or leaves the run open, or the step is launched again
	rows := []struct {
		name string
		out  []byte
		err  error
	}{
		{"a crash", nil, errors.New("exit status 1")},
		{"no JSON", []byte("not json"), nil},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h := newHarness(t, topology(t, research), researchReplies())
			r := h.start()
			runner := &stopRunner{fakeRunner: h.runner, first: stoppedThen(t, h, r.ID, row.out, row.err)}
			h.kernel.Runner = runner
			h.kernel.Poll = 0 // no watch: the failed launch finds the run stopping

			worked, err := tickWithin(t, h.kernel, 5*time.Second)
			if err != nil || !worked {
				t.Fatalf("Tick returned %v, %v for a launch that failed after a stop request, want true and no error", worked, err)
			}
			if got := h.events(r.ID); !reflect.DeepEqual(got, stopEndedJournal) {
				t.Errorf("journal:\n got %v\nwant %v", got, stopEndedJournal)
			}
			if err := serveWithin(t, h.kernel, 5*time.Second); err != nil {
				t.Fatalf("loom serve returned %v after the run ended, want no error", err)
			}
			if n := runner.count(); n != 1 {
				t.Errorf("the step was launched %d times, want once", n)
			}
			h.expect(r.ID, Abandoned, "scope")
		})
	}
}

func TestTheWatcherLeavesTheLaunchOfARunWithNoStopRequestAlone(t *testing.T) {
	// Scenario: A running step is cut
	// Guard: a launch is cut only when its run is stopping; a launch of a run with no stop request runs to its end as before, under a watch of many poll intervals.
	// Fails when: the watcher cancels the launch of a running run that got no stop request, so its valid envelope is lost and the run does not wait at the gate plan
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	cancelled := false
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: func(ctx context.Context) ([]byte, error) {
		select {
		case <-ctx.Done():
			cancelled = true
			return nil, ctx.Err()
		case <-time.After(10 * 20 * time.Millisecond):
			return []byte(`{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`), nil
		}
	}}
	h.kernel.Poll = 20 * time.Millisecond

	worked, err := tickWithin(t, h.kernel, 5*time.Second)
	if err != nil || !worked {
		t.Fatalf("Tick returned %v, %v, want true and no error", worked, err)
	}
	if cancelled {
		t.Errorf("the launch of a run with no stop request was cancelled")
	}
	h.expect(r.ID, Waiting, "plan")
}

func TestALaunchCutByItsTimeoutIsStillRetried(t *testing.T) {
	// Scenario: A cut launch leaves no retry
	// Guard: only a launch cut by a stop leaves no retry; a launch cut by the launch timeout, of a run with no stop request, is still recorded with loom.retry and the run is ready again, as before.
	// Fails when: the kernel takes a launch cut by its timeout for a cut by a stop: it writes no loom.retry, ends the run, or returns an error
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: func(ctx context.Context) ([]byte, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(notCut):
			return nil, errors.New("the launch was not cut by its timeout")
		}
	}}
	h.kernel.Timeout = 200 * time.Millisecond
	h.kernel.Poll = 20 * time.Millisecond

	worked, err := tickWithin(t, h.kernel, 5*time.Second)
	if err != nil || !worked {
		t.Fatalf("Tick returned %v, %v, want true and no error", worked, err)
	}
	h.expect(r.ID, Ready, "scope")
	want := []string{"loom.run.start scope", "loom.step.start scope", "loom.retry scope"}
	if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
}

// errRead is the error of a read of the store that fails, as a busy store
// does.
var errRead = errors.New("database is locked")

// readFails is a stand-in for the store whose Get fails with errRead while
// failing is on, and is the real store for every other call. Each failed
// Get is signalled on failed, so that a launch can wait for one.
type readFails struct {
	*SQLite
	mu      sync.Mutex
	failing bool
	failed  chan struct{}
}

func newReadFails(store *SQLite) *readFails {
	return &readFails{SQLite: store, failed: make(chan struct{}, 1)}
}

func (s *readFails) setFailing(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failing = on
}

func (s *readFails) Get(id string) (Run, bool, error) {
	s.mu.Lock()
	failing := s.failing
	s.mu.Unlock()
	if failing {
		select {
		case s.failed <- struct{}{}:
		default:
		}
		return Run{}, false, errRead
	}
	return s.SQLite.Get(id)
}

// scopeDone is a valid envelope of the step scope of research.
var scopeDone = []byte(`{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`)

func TestAFailedReadOfTheWatchIsReturnedByTickAfterTheStepResultIsWritten(t *testing.T) {
	// Scenario: F49, decision of verify: the watch stops at its first failed read, and Tick returns that read error once the launch has returned and its result is written as usual
	// Fails when: a read of the run's status by the watch fails during the launch and Tick returns no error or one that does not wrap the read error, as when the watch drops it; or the step's result is not written, so the run does not wait at the gate plan with a loom.step.end entry of scope
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	store := newReadFails(h.store)
	h.kernel.Store = store
	h.kernel.Poll = 20 * time.Millisecond
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: func(context.Context) ([]byte, error) {
		store.setFailing(true)
		defer store.setFailing(false)
		select {
		case <-store.failed:
		case <-time.After(notCut):
			t.Errorf("the watch read the run's status no time during the launch")
		}
		return scopeDone, nil
	}}

	_, err := tickWithin(t, h.kernel, 5*time.Second)

	if !errors.Is(err, errRead) {
		t.Errorf("Tick returned %v after a failed read of the watch, want an error that wraps %q", err, errRead)
	}
	h.expect(r.ID, Waiting, "plan")
	want := []string{"loom.run.start scope", "loom.step.start scope", "loom.step.end scope"}
	if got := h.events(r.ID); len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
		t.Errorf("journal:\n got %v\nwant it to start with %v", got, want)
	}
}

func TestTickUnderAWatchWhoseReadsAllSucceedReturnsNoError(t *testing.T) {
	// Scenario: F49, decision of verify: the watch stops at its first failed read, and Tick returns that read error once the launch has returned and its result is written as usual
	// Guard: the watch of today passes over read errors, so this passes before the fix; it guards that the fix returns only a read that failed.
	// Fails when: Tick returns an error for a launch whose every read of the run's status by the watch succeeded, through the same stand-in store, as when the end of the watch at the launch's return is taken for a failed read
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	store := newReadFails(h.store)
	h.kernel.Store = store
	h.kernel.Poll = 20 * time.Millisecond
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: func(context.Context) ([]byte, error) {
		time.Sleep(5 * 20 * time.Millisecond) // a few reads of the watch
		return scopeDone, nil
	}}

	worked, err := tickWithin(t, h.kernel, 5*time.Second)

	if err != nil || !worked {
		t.Fatalf("Tick returned %v, %v under a watch whose reads all succeeded, want true and no error", worked, err)
	}
	h.expect(r.ID, Waiting, "plan")
}

// errWrite is the error of a write of the store that fails, for a reason
// other than the run's status.
var errWrite = errors.New("disk I/O error")

// finishFails is the stand-in store of readFails whose Finish fails with
// errWrite, so that the write of a launch's result fails.
type finishFails struct {
	*readFails
}

func (s *finishFails) Finish(Run, Record, string, Status, map[string]int) error {
	return errWrite
}

func TestAFailedReadOfTheWatchIsReturnedWithTheWriteErrorWhenTheStepResultCannotBeWritten(t *testing.T) {
	// Scenario: F63, principle 2 (no error logged and dropped), near "A failed read of the run's status during a launch stops serve" of run-abandon: when the watch's read fails during the launch and the write of the launch's result fails too, Tick returns an error that wraps both
	// Fails when: a read of the run's status by the watch fails during the launch, the write of the step's result (Finish) fails too, and Tick returns an error that does not wrap both the read error and the write error, as when it returns only the write error and drops the read error
	h := newHarness(t, topology(t, research), researchReplies())
	h.start()
	reads := newReadFails(h.store)
	h.kernel.Store = &finishFails{readFails: reads}
	h.kernel.Poll = 20 * time.Millisecond
	h.kernel.Runner = &stopRunner{fakeRunner: h.runner, first: func(context.Context) ([]byte, error) {
		reads.setFailing(true)
		defer reads.setFailing(false)
		select {
		case <-reads.failed:
		case <-time.After(notCut):
			t.Errorf("the watch read the run's status no time during the launch")
		}
		return scopeDone, nil
	}}

	_, err := tickWithin(t, h.kernel, 5*time.Second)

	if !errors.Is(err, errWrite) {
		t.Errorf("Tick returned %v after a failed write of the step's result, want an error that wraps %q", err, errWrite)
	}
	if !errors.Is(err, errRead) {
		t.Errorf("Tick returned %v after a failed read of the watch and a failed write, want an error that wraps %q as well", err, errRead)
	}
}
