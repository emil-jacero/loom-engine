package view_test

import (
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The fold tests of slice S12: a call with no end entry is cut once the
// launch that made it has ended, also while the run still runs. A launch
// ends at a later loom.retry, loom.step.end or loom.step.start of the same
// step. They reuse unended of the S5 tests: a run of one step, scope, whose
// first launch made a call that ended ok, c-0000c1, and then a call with no
// end entry, c-0000c2.

// wantCalls checks the status of each call of the document, and that it
// shows no other call.
func wantCalls(t *testing.T, got wholeDoc, raw string, want map[string]string) {
	t.Helper()
	s := callStatuses(got)
	if len(s) != len(want) {
		t.Fatalf("the document shows the calls %v, want %v: %s", s, want, raw)
	}
	for id, status := range want {
		if s[id] != status {
			t.Errorf("call %s shows the status %q, want %q; all calls: %v", id, s[id], status, s)
		}
	}
}

func TestACallOfARetriedLaunchIsCutWhileTheNextLaunchRuns(t *testing.T) {
	// Scenario: A call of an ended launch is cut off while the run runs again
	// Fails when: in a running run whose kernel restarted, the call with no end entry of the launch that a loom.retry ended is shown as open, or the call with no end entry of the launch at work after it is not shown as open
	r, entries := unended(t, "scope", kernel.Running, func(j *journal) {
		retried(j, "scope", "1", "the kernel stopped during this launch")
		launchStart(j, "scope", "2")
		callStart(j, "scope", "c-0000c3")
	})
	got, raw := foldWhole(t, r, entries)
	wantCalls(t, got, raw, map[string]string{"c-0000c1": "ok", "c-0000c2": "cut", "c-0000c3": "open"})
}

func TestACallIsCutAtTheRetryOfItsLaunchBeforeTheNextLaunchStarts(t *testing.T) {
	// Scenario: A call of an ended launch is cut off while the run runs again
	// Fails when: a running run whose journal ends with the loom.retry of the launch that made a call with no end entry shows that call as open, as when the fold marks it cut only once a later launch has started
	r, entries := unended(t, "scope", kernel.Running, func(j *journal) {
		retried(j, "scope", "1", "the kernel stopped during this launch")
	})
	got, raw := foldWhole(t, r, entries)
	wantCalls(t, got, raw, map[string]string{"c-0000c1": "ok", "c-0000c2": "cut"})
}

func TestACallIsCutWhenALaterLaunchOfItsStepStartsWithNoRetry(t *testing.T) {
	// Scenario: A call of an ended launch is cut off while the run runs again
	// Fails when: in a running run, a call with no end entry whose launch was followed by a loom.step.start of launch 2 of the same step, with no loom.retry between them, is shown as open, or the call with no end entry of launch 2 is not shown as open
	r, entries := unended(t, "scope", kernel.Running, func(j *journal) {
		launchStart(j, "scope", "2")
		callStart(j, "scope", "c-0000c3")
	})
	got, raw := foldWhole(t, r, entries)
	wantCalls(t, got, raw, map[string]string{"c-0000c1": "ok", "c-0000c2": "cut", "c-0000c3": "open"})
}

func TestACallIsCutOnceItsStepHasEndedWhileTheNextStepRuns(t *testing.T) {
	// Scenario: A call of an ended launch is cut off while the run runs again
	// Fails when: in a running run at work in research, the call with no end entry of scope, whose loom.step.end follows it, is shown as open, or the call with no end entry of the research launch at work is not shown as open
	r, entries := unended(t, "research", kernel.Running, func(j *journal) {
		done(j, "scope")
		launchStart(j, "research", "1")
		callStart(j, "research", "c-0000c4")
	})
	got, raw := foldWhole(t, r, entries)
	wantCalls(t, got, raw, map[string]string{"c-0000c1": "ok", "c-0000c2": "cut", "c-0000c4": "open"})
}

func TestACallStaysOpenWhileItsLaunchMakesLaterCalls(t *testing.T) {
	// Scenario: A call of an ended launch is cut off while the run runs again
	// Guard: holds before S12, by design: the fold of S5 shows every call with no end entry of a running run as open
	// Fails when: in a running run, a call with no end entry is shown as cut because a later call of the same launch at work started and ended after it, as when any later entry of the step is taken for the end of the launch
	r, entries := unended(t, "scope", kernel.Running, func(j *journal) {
		j.call("scope", "c-0000c3", "Check.", "Checked.")
	})
	got, raw := foldWhole(t, r, entries)
	wantCalls(t, got, raw, map[string]string{"c-0000c1": "ok", "c-0000c2": "open", "c-0000c3": "ok"})
}
