package main

import (
	"reflect"
	"strings"
	"testing"
)

// The tests of loom abandon on a ready and a waiting run (run-actions, slice
// S1; design.md, Interface sheet, loom abandon command), through run() on a
// temp LOOM_HOME. The workflow stub of stubEnv waits at the gate plan after
// its step scope; the stand-in for dagger answers scope.

// abandonUsage is the usage line of loom abandon.
const abandonUsage = `usage: loom abandon <run> [--reason "<text>"]`

// waitingStubRun starts a run of stub and serves it until it waits at the
// gate plan, and returns its id.
func waitingStubRun(t *testing.T) string {
	t.Helper()
	stubEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	if got := statusField(t, id, "status"); got != "waiting" {
		t.Fatalf("the run is %s, want it to wait at the gate plan", got)
	}
	return id
}

// statusField reads one field, as status or state, from loom status <run>.
func statusField(t *testing.T, id, field string) string {
	t.Helper()
	for _, l := range strings.Split(loom(t, "status", id), "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == field {
			return f[1]
		}
	}
	t.Fatalf("loom status %s shows no %s line", id, field)
	return ""
}

// runEnds returns the run's loom.run.end entries, and whether the last entry
// of its journal is one of them.
func runEnds(t *testing.T, id string) ([]recordedEntry, bool) {
	t.Helper()
	journal := recorded(t, id).Journal
	var ends []recordedEntry
	for _, e := range journal {
		if e.Event == "loom.run.end" {
			ends = append(ends, e)
		}
	}
	return ends, len(journal) > 0 && journal[len(journal)-1].Event == "loom.run.end"
}

// oneEndAttrs returns the attrs of the run's one loom.run.end entry, which
// must be the last entry of its journal.
func oneEndAttrs(t *testing.T, id string) any {
	t.Helper()
	ends, last := runEnds(t, id)
	if len(ends) != 1 || !last {
		t.Fatalf("the run has %d loom.run.end entries, the last entry is one: %v, want one end and the last entry\n%+v",
			len(ends), last, recorded(t, id).Journal)
	}
	return ends[0].Attrs
}

func TestAbandonOfAWaitingRunPrintsAbandonedAtPlan(t *testing.T) {
	// Scenario: A waiting run is abandoned
	// Fails when: loom abandon of a run that waits at the gate plan fails, prints another line than "<run>: abandoned at plan", or leaves loom status showing another status than abandoned
	id := waitingStubRun(t)
	got := loom(t, "abandon", id)
	if want := id + ": abandoned at plan\n"; got != want {
		t.Errorf("loom abandon printed %q, want %q", got, want)
	}
	if status := statusField(t, id, "status"); status != "abandoned" {
		t.Errorf("loom status shows %s, want abandoned", status)
	}
}

func TestAbandonOfAReadyRunPrintsItsStateAndTheRunIsNeverLaunched(t *testing.T) {
	// Scenario: A ready run is abandoned
	// Fails when: loom abandon of a ready run prints another line than "<run>: abandoned at scope", or a later loom serve launches the run
	stubEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	got := loom(t, "abandon", id)
	if want := id + ": abandoned at scope\n"; got != want {
		t.Errorf("loom abandon printed %q, want %q", got, want)
	}
	loom(t, "serve", "--drain")
	if status := statusField(t, id, "status"); status != "abandoned" {
		t.Errorf("after loom serve the run is %s, want abandoned", status)
	}
	for _, e := range recorded(t, id).Journal {
		if e.Event == "loom.step.start" {
			t.Errorf("the abandoned run was launched: its journal holds %+v", e)
		}
	}
}

func TestAbandonOfAnUnknownRunIsRefused(t *testing.T) {
	// Scenario: An unknown run is refused
	// Fails when: loom abandon of a run id that the store does not hold succeeds, prints another message than "run r-nope: not found", or changes the store
	id := waitingStubRun(t)
	before, runBefore := loom(t, "status"), recorded(t, id)
	if got := loomFails(t, "abandon", "r-nope"); got != "run r-nope: not found" {
		t.Errorf("loom abandon r-nope failed with %q, want %q", got, "run r-nope: not found")
	}
	if after := loom(t, "status"); after != before {
		t.Errorf("the run list changed:\nbefore\n%s\nafter\n%s", before, after)
	}
	if runAfter := recorded(t, id); !reflect.DeepEqual(runAfter, runBefore) {
		t.Errorf("the other run changed:\nbefore %+v\nafter  %+v", runBefore, runAfter)
	}
}

func TestAbandonWithNoRunOrTwoRunsPrintsItsUsageLine(t *testing.T) {
	// Scenario: A command with no run is refused
	// Fails when: loom abandon with no run id, with only a reason, or with two run ids succeeds, fails with another message than its usage line (as the unknown command of a loom with no abandon), or changes a run
	rows := map[string]func(id, other string) []string{
		"no run":        func(_, _ string) []string { return []string{"abandon"} },
		"only a reason": func(_, _ string) []string { return []string{"abandon", "--reason", "no longer needed"} },
		"two runs":      func(id, other string) []string { return []string{"abandon", id, other} },
	}
	for name, args := range rows {
		t.Run(name, func(t *testing.T) {
			id := waitingStubRun(t)
			other := startRun(t, "stub", "why is the sea blue?")
			before, idBefore, otherBefore := loom(t, "status"), recorded(t, id), recorded(t, other)
			if got := loomFails(t, args(id, other)...); got != abandonUsage {
				t.Errorf("loom %s failed with %q, want the usage line %q", strings.Join(args(id, other), " "), got, abandonUsage)
			}
			if after := loom(t, "status"); after != before {
				t.Errorf("the run list changed:\nbefore\n%s\nafter\n%s", before, after)
			}
			if !reflect.DeepEqual(recorded(t, id), idBefore) || !reflect.DeepEqual(recorded(t, other), otherBefore) {
				t.Errorf("a run changed after the refused command")
			}
		})
	}
}

func TestAbandonWithAReasonEndsTheRunWithCliAndTheReason(t *testing.T) {
	// Scenario: The end entry names the command line and the reason
	// Fails when: after loom abandon with --reason "no longer needed", given after the run, before it, or as --reason=, the run's last journal entry is not one loom.run.end with exactly the status abandoned, who asked cli and the reason no longer needed
	rows := map[string]func(id string) []string{
		"--reason after the run":  func(id string) []string { return []string{"abandon", id, "--reason", "no longer needed"} },
		"--reason before the run": func(id string) []string { return []string{"abandon", "--reason", "no longer needed", id} },
		"--reason=":               func(id string) []string { return []string{"abandon", id, "--reason=no longer needed"} },
	}
	for name, args := range rows {
		t.Run(name, func(t *testing.T) {
			id := waitingStubRun(t)
			loom(t, args(id)...)
			want := map[string]any{"status": "abandoned", "by": "cli", "reason": "no longer needed"}
			if got := oneEndAttrs(t, id); !reflect.DeepEqual(got, want) {
				t.Errorf("the end entry has the attrs %v, want %v", got, want)
			}
		})
	}
}

func TestAbandonWithNoReasonHoldsNoReason(t *testing.T) {
	// Scenario: An abandon with no reason holds no reason
	// Fails when: after loom abandon with no --reason, the run's loom.run.end entry holds a reason attr, or not exactly the status abandoned and who asked cli
	id := waitingStubRun(t)
	loom(t, "abandon", id)
	want := map[string]any{"status": "abandoned", "by": "cli"}
	if got := oneEndAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the end entry has the attrs %v, want %v", got, want)
	}
}

func TestAnAbandonedRunHasOneEndAndASecondAbandonIsRefused(t *testing.T) {
	// Scenario: An abandoned run has one end
	// Fails when: after loom abandon of a waiting run its row is not abandoned or its journal holds not exactly one loom.run.end as the last entry, or a second loom abandon succeeds, fails with another message than "run <run>: has ended as abandoned", or adds an entry
	id := waitingStubRun(t)
	loom(t, "abandon", id)
	if status := statusField(t, id, "status"); status != "abandoned" {
		t.Errorf("the run is %s, want abandoned", status)
	}
	oneEndAttrs(t, id)
	before := recorded(t, id)
	if got, want := loomFails(t, "abandon", id), "run "+id+": has ended as abandoned"; got != want {
		t.Errorf("the second loom abandon failed with %q, want %q", got, want)
	}
	if after := recorded(t, id); !reflect.DeepEqual(after, before) {
		t.Errorf("the second loom abandon changed the run:\nbefore %+v\nafter  %+v", before, after)
	}
}

func TestAnAbandonedGateTakesNoAnswer(t *testing.T) {
	// Scenario: An abandoned gate takes no answer
	// Fails when: loom answer approve after loom abandon of a run that waits at its gate is not refused as a run that is not waiting for an answer, or moves the run off abandoned
	id := waitingStubRun(t)
	loom(t, "abandon", id)
	before := recorded(t, id)
	mustContain(t, "the error of loom answer", loomFails(t, "answer", id, "approve"), "not waiting for an answer")
	if status := statusField(t, id, "status"); status != "abandoned" {
		t.Errorf("after the refused answer the run is %s, want abandoned", status)
	}
	if after := recorded(t, id); !reflect.DeepEqual(after, before) {
		t.Errorf("the refused answer changed the run:\nbefore %+v\nafter  %+v", before, after)
	}
}

func TestAbandonWithAnUnknownFlagOrAReasonWithNoTextPrintsItsUsageLine(t *testing.T) {
	// Scenario: An unknown flag is refused
	// Guard: passes before the fix round by design, since abandon.go already refuses these; it guards the refusal that the owner kept in verify (finding F6)
	// Fails when: loom abandon with a flag other than --reason (--force, -f, --why with a text), or with --reason as its last word and no text after it, succeeds, fails with another message than its usage line, or changes a run, as when an unknown flag is read as a run id or skipped
	rows := map[string]func(id string) []string{
		"--force after the run": func(id string) []string { return []string{"abandon", id, "--force"} },
		"-f before the run":     func(id string) []string { return []string{"abandon", "-f", id} },
		"--why with a text":     func(id string) []string { return []string{"abandon", id, "--why", "no longer needed"} },
		"--reason with no text": func(id string) []string { return []string{"abandon", id, "--reason"} },
	}
	for name, args := range rows {
		t.Run(name, func(t *testing.T) {
			id := waitingStubRun(t)
			before, idBefore := loom(t, "status"), recorded(t, id)
			if got := loomFails(t, args(id)...); got != abandonUsage {
				t.Errorf("loom %s failed with %q, want the usage line %q", strings.Join(args(id), " "), got, abandonUsage)
			}
			if after := loom(t, "status"); after != before {
				t.Errorf("the run list changed:\nbefore\n%s\nafter\n%s", before, after)
			}
			if !reflect.DeepEqual(recorded(t, id), idBefore) {
				t.Errorf("the run changed after the refused command")
			}
		})
	}
}

func TestAbandonWithASingleDashReasonPrintsItsUsageLine(t *testing.T) {
	// Scenario: An unknown flag is refused
	// Fails when: loom abandon with the single-dash flag -reason, as -reason <text> or as -reason=<text>, succeeds, fails with another message than its usage line, or changes a run, as when -reason is taken as a spelling of --reason
	rows := map[string]func(id string) []string{
		"-reason with a text": func(id string) []string { return []string{"abandon", id, "-reason", "no longer needed"} },
		"-reason=<text>":      func(id string) []string { return []string{"abandon", id, "-reason=no longer needed"} },
	}
	for name, args := range rows {
		t.Run(name, func(t *testing.T) {
			id := waitingStubRun(t)
			before, idBefore := loom(t, "status"), recorded(t, id)
			if got := loomFails(t, args(id)...); got != abandonUsage {
				t.Errorf("loom %s failed with %q, want the usage line %q", strings.Join(args(id), " "), got, abandonUsage)
			}
			if after := loom(t, "status"); after != before {
				t.Errorf("the run list changed:\nbefore\n%s\nafter\n%s", before, after)
			}
			if !reflect.DeepEqual(recorded(t, id), idBefore) {
				t.Errorf("the run changed after the refused command")
			}
		})
	}
}
