package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of loom abandon on a running, a stopping and a delivered run,
// and of loom status of a stopping run (run-actions, slice S2; design.md,
// Interface sheet, loom abandon command), through run() on a temp
// LOOM_HOME. A running run is put in place with the store's own Begin, as
// loom serve does at a launch, so that no launch is at work.

// runningStubRun starts a run of stub and begins its step scope through
// the store of LOOM_HOME, so that it is running at scope, and returns its
// id.
func runningStubRun(t *testing.T) string {
	t.Helper()
	stubEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	r, ok, err := store.Get(id)
	if err != nil || !ok {
		t.Fatalf("the store holds no run %s: %v", id, err)
	}
	if err := store.Begin(r, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if got := statusField(t, id, "status"); got != "running" {
		t.Fatalf("the run is %s, the test needs it running", got)
	}
	return id
}

// stoppingStubRun is a running run of stub that loom abandon gave a stop
// request. The test fails when loom abandon refuses it.
func stoppingStubRun(t *testing.T) string {
	t.Helper()
	id := runningStubRun(t)
	var out strings.Builder
	if err := run(t.Context(), []string{"abandon", id, "--reason", "wrong question"}, &out); err != nil {
		t.Fatalf("the test needs a stopping run: loom abandon of a running run failed with %v", err)
	}
	return id
}

// deliveredStubRun serves a run of stub through its gate plan until it is
// delivered, and returns its id.
func deliveredStubRun(t *testing.T) string {
	t.Helper()
	id := waitingStubRun(t)
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	if got := statusField(t, id, "status"); got != "delivered" {
		t.Fatalf("the run is %s, the test needs it delivered", got)
	}
	return id
}

// lastRecorded returns the last journal entry of the run.
func lastRecorded(t *testing.T, id string) recordedEntry {
	t.Helper()
	journal := recorded(t, id).Journal
	if len(journal) == 0 {
		t.Fatalf("the run %s has no journal entry", id)
	}
	return journal[len(journal)-1]
}

func TestAbandonOfARunningRunPrintsStoppingAndTheRunIsStopping(t *testing.T) {
	// Scenario: A running run gets a stop request
	// Done when: loom abandon on a running run sets it to stopping with a loom.stop_request.start entry
	// Fails when: loom abandon --reason "wrong question" of a running run fails, prints another line than "<run>: stopping, loom serve ends it", or leaves loom status <run> showing another status than stopping
	id := runningStubRun(t)
	got := loom(t, "abandon", id, "--reason", "wrong question")
	if want := id + ": stopping, loom serve ends it\n"; got != want {
		t.Errorf("loom abandon printed %q, want %q", got, want)
	}
	if status := statusField(t, id, "status"); status != "stopping" {
		t.Errorf("loom status shows %s, want stopping", status)
	}
}

func TestAbandonOfARunningRunRecordsTheStopRequestWithCliAndTheReason(t *testing.T) {
	// Scenario: The stop request is recorded with the status
	// Done when: loom abandon on a running run sets it to stopping with a loom.stop_request.start entry
	// Fails when: after loom abandon --reason "too slow" of a running run, its row is not stopping, or its last journal entry is not loom.stop_request.start at scope with exactly who asked cli and the reason too slow, or the run has a loom.run.end entry
	id := runningStubRun(t)
	loom(t, "abandon", id, "--reason", "too slow")
	if got := recorded(t, id).Status; got != "stopping" {
		t.Errorf("the run is %s, want stopping", got)
	}
	last := lastRecorded(t, id)
	want := map[string]any{"by": "cli", "reason": "too slow"}
	if last.Event != "loom.stop_request.start" || last.Step != "scope" || !reflect.DeepEqual(last.Attrs, want) {
		t.Errorf("the last entry is %s at %q with the attrs %v, want loom.stop_request.start at scope with %v", last.Event, last.Step, last.Attrs, want)
	}
	if ends, _ := runEnds(t, id); len(ends) != 0 {
		t.Errorf("the stopping run has %d loom.run.end entries, want none", len(ends))
	}
}

func TestAbandonOfADeliveredRunIsRefused(t *testing.T) {
	// Scenario: An ended run is refused
	// Guard: S1 built the refusal of an ended run; S2 must keep it while a running run gets a stop request.
	// Done when: an abandon of a delivered run is refused with exit 1
	// Fails when: loom abandon of a delivered run succeeds, fails with another message than "run <run>: has ended as delivered", or changes the run's row or journal
	id := deliveredStubRun(t)
	before := recorded(t, id)
	if got, want := loomFails(t, "abandon", id, "--reason", "too late"), "run "+id+": has ended as delivered"; got != want {
		t.Errorf("loom abandon of a delivered run failed with %q, want %q", got, want)
	}
	if after := recorded(t, id); !reflect.DeepEqual(after, before) {
		t.Errorf("the refused abandon changed the run:\nbefore %+v\nafter  %+v", before, after)
	}
}

func TestAbandonOfAStoppingRunIsRefused(t *testing.T) {
	// Scenario: A stopping run is refused
	// Done when: an abandon of a stopping run is refused with exit 1
	// Fails when: a second loom abandon of a stopping run succeeds, fails with another message than "run <run>: is already stopping", or changes the run's row or journal
	id := stoppingStubRun(t)
	before := recorded(t, id)
	if got, want := loomFails(t, "abandon", id), "run "+id+": is already stopping"; got != want {
		t.Errorf("loom abandon of a stopping run failed with %q, want %q", got, want)
	}
	if after := recorded(t, id); !reflect.DeepEqual(after, before) {
		t.Errorf("the refused abandon changed the run:\nbefore %+v\nafter  %+v", before, after)
	}
}

func TestLoomStatusShowsAStoppingRunAsStopping(t *testing.T) {
	// Scenario: loom status shows a stopping run
	// Done when: loom status gives the status stopping
	// Fails when: loom status with no run lists the stopping run with another status than stopping, or loom status <run> shows another status than stopping
	id := stoppingStubRun(t)
	var listed string
	for _, l := range strings.Split(loom(t, "status"), "\n") {
		if f := strings.Fields(l); len(f) == 4 && f[0] == id {
			listed = f[2]
		}
	}
	if listed != "stopping" {
		t.Errorf("loom status lists the run with the status %q, want stopping:\n%s", listed, loom(t, "status"))
	}
	if got := statusField(t, id, "status"); got != "stopping" {
		t.Errorf("loom status %s shows %s, want stopping", id, got)
	}
}

func TestViewAsksAStopOfARunningRunWithTheViewer(t *testing.T) {
	// Scenario: A running run gets a stop request from the viewer
	// Fails when: the Abandon that loom view gives the viewer answers an abandon of a running run with another status than 200 and {"status": "stopping"}, or the run's loom.stop_request.start entry names another who asked than viewer, or holds a reason for the body {}
	id := runningStubRun(t)
	startView(t)
	status, raw := postAbandon(t, id, `{}`)
	var got map[string]any
	if status != http.StatusOK || json.Unmarshal([]byte(raw), &got) != nil || !reflect.DeepEqual(got, map[string]any{"status": "stopping"}) {
		t.Fatalf("POST /api/runs/%s/abandon {}: status %d with %s, want 200 with {\"status\": \"stopping\"}", id, status, raw)
	}
	last := lastRecorded(t, id)
	want := map[string]any{"by": "viewer"}
	if last.Event != "loom.stop_request.start" || !reflect.DeepEqual(last.Attrs, want) {
		t.Errorf("the last entry is %s with the attrs %v, want loom.stop_request.start with %v", last.Event, last.Attrs, want)
	}
}
