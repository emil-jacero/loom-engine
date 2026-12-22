package view_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The viewer tests of a stopping run (run-actions, slice S2; design.md,
// Interface sheet, Viewer server): the abandon of a running, a stopping and
// a delivered run through POST /api/runs/{id}/abandon with the Abandon of
// server_abandon_test.go over a real store, the status stopping in the run
// list, the run document and the stream, and a call with no end entry of a
// stopping run. A running run is put in place with the store's own Begin.
// cmd/loom/abandon_stop_test.go proves the Abandon that loom view gives the
// server for a running run.

// abandonRunning is a viewer on loopbackAddr with an Abandon over its
// store, which holds one run of oneStep that is running at scope.
func abandonRunning(t *testing.T) (http.Handler, *abandons, kernel.Run) {
	t.Helper()
	a := &abandons{store: emptyStore(t)}
	r := created(t, a.store, oneStep)
	begun(t, a.store, r)
	h := view.Server{Store: a.store, Workflows: t.TempDir(), Addr: loopbackAddr, Abandon: a.abandon}.Handler()
	return h, a, r
}

// stopped gives the running run a stop request through the store, as loom
// abandon does. The test fails when the store does not take it.
func stopped(t *testing.T, store *kernel.SQLite, id string) {
	t.Helper()
	if status, err := store.Abandon(id, kernel.ByCLI, "wrong question"); err != nil || status != kernel.Stopping {
		t.Fatalf("the test needs a stopping run: Abandon of a running run returned %q, %v, want stopping and no error", status, err)
	}
}

// lastOf returns the last journal entry of the run.
func lastOf(t *testing.T, store *kernel.SQLite, id string) kernel.Entry {
	t.Helper()
	entries, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatalf("the run %s has no journal entry", id)
	}
	return entries[len(entries)-1]
}

// --- The abandon of a running, a stopping and a delivered run ---

func TestAnAbandonOfARunningRunAnswers200WithStopping(t *testing.T) {
	// Scenario: A running run gets a stop request from the viewer
	// Fails when: an abandon of a running run is answered with another status than 200, or with another body than the JSON object {"status": "stopping"}, or the run's last entry is not a loom.stop_request.start that names who asked viewer
	h, a, r := abandonRunning(t)
	status, raw := answer(serve(h, postAbandonOf(r.ID, `{}`)))
	var got map[string]any
	if status != http.StatusOK || json.Unmarshal([]byte(raw), &got) != nil || !reflect.DeepEqual(got, map[string]any{"status": "stopping"}) {
		t.Fatalf("an abandon of a running run: status %d with %s, want 200 with {\"status\": \"stopping\"}", status, raw)
	}
	last := lastOf(t, a.store, r.ID)
	var attrs map[string]any
	json.Unmarshal(last.Attrs, &attrs) //nolint:errcheck // a wrong attrs fails below
	if last.Event != kernel.EventStopRequestStart || attrs["by"] != "viewer" {
		t.Errorf("the last entry is %s with the attrs %s, want loom.stop_request.start with by viewer", last.Event, last.Attrs)
	}
}

func TestAnAbandonOfADeliveredRunAnswers409AndChangesNothing(t *testing.T) {
	// Scenario: An ended or stopping run is refused
	// Guard: S1 built the 409 of an ended run; S2 must keep it while a running run gets a stop request.
	// Done when: an abandon of a delivered run is refused with 409
	// Fails when: an abandon of a delivered run is answered with another status than 409, with another message than "run <run>: has ended as delivered", or changes the run's row or journal
	h, a, r := abandonRunning(t)
	finished(t, a.store, r, kernel.Done)
	before := storedOf(t, a.store, r.ID)
	status, raw := answer(serve(h, postAbandonOf(r.ID, wrongMemory)))
	if want := "run " + r.ID + ": has ended as delivered"; status != http.StatusConflict || strings.TrimSpace(raw) != want {
		t.Fatalf("an abandon of a delivered run: status %d with %q, want 409 with %q", status, strings.TrimSpace(raw), want)
	}
	sameStore(t, before, storedOf(t, a.store, r.ID))
}

func TestAnAbandonOfAStoppingRunAnswers409AndChangesNothing(t *testing.T) {
	// Scenario: An ended or stopping run is refused
	// Done when: an abandon of a stopping run is refused with 409
	// Fails when: an abandon of a stopping run is answered with another status than 409, as 500 or 200, with another message than "run <run>: is already stopping", or changes the run's row or journal
	h, a, r := abandonRunning(t)
	stopped(t, a.store, r.ID)
	before := storedOf(t, a.store, r.ID)
	status, raw := answer(serve(h, postAbandonOf(r.ID, wrongMemory)))
	if want := "run " + r.ID + ": is already stopping"; status != http.StatusConflict || strings.TrimSpace(raw) != want {
		t.Fatalf("an abandon of a stopping run: status %d with %q, want 409 with %q", status, strings.TrimSpace(raw), want)
	}
	sameStore(t, before, storedOf(t, a.store, r.ID))
}

func TestAnAbandonThatFailsAsStoppingAnswers409WithItsMessage(t *testing.T) {
	// Scenario: An ended or stopping run is refused
	// Fails when: an error of Abandon that wraps ErrRunStopping is answered with another status than 409, as the 500 of any other error, or with another text than the error's message
	h, a, id := abandonOnLoopback(t)
	a.fail = fmt.Errorf("run %s: %w", id, kernel.ErrRunStopping)
	status, raw := answer(serve(h, postAbandonOf(id, wrongMemory)))
	if want := a.fail.Error(); status != http.StatusConflict || strings.TrimSpace(raw) != want {
		t.Fatalf("an abandon that fails with %q: status %d with %q, want 409 with that message", want, status, strings.TrimSpace(raw))
	}
}

// --- The status stopping in the list and the run document ---

func TestTheRunListShowsAStoppingRunAsStopping(t *testing.T) {
	// Scenario: A stopping run is shown as stopping
	// Done when: the run list gives the status stopping
	// Fails when: GET /api/runs lists a running run that got a stop request with another status than stopping, or at another step than scope
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	rows, raw := runList(t, viewer(t, store))
	if len(rows) != 1 || rows[0].ID != r.ID || rows[0].Status != "stopping" || rows[0].State != "scope" {
		t.Fatalf("the run list is %s, want the one run as stopping at scope", raw)
	}
}

func TestTheRunDocumentShowsAStoppingRunAsStopping(t *testing.T) {
	// Scenario: A stopping run is shown as stopping
	// Done when: the run document gives the status stopping
	// Fails when: GET /api/runs/{id} of a running run that got a stop request gives the run another status than stopping, as the running of a replay that skips the stop request
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	d, raw := runDoc(t, viewer(t, store), r.ID)
	if d.Run.Status != "stopping" {
		t.Fatalf("the run document gives the status %q, want stopping: %s", d.Run.Status, raw)
	}
}

func TestTheReplayAtTheStopRequestShowsTheRunAsStopping(t *testing.T) {
	// Scenario: A stopping run is shown as stopping
	// Fails when: GET /api/runs/{id}?at=<seq> at the loom.stop_request.start entry gives the run another status than stopping, as the running that the replay keeps when it skips an event, or ?at= at the entry before it gives another status than running
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	entries, err := store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 2 || entries[len(entries)-1].Event != kernel.EventStopRequestStart {
		t.Fatalf("the journal does not end with the stop request: %+v", entries)
	}
	h := viewer(t, store)
	for _, row := range []struct {
		seq  int64
		want string
	}{
		{entries[len(entries)-2].Seq, "running"},
		{entries[len(entries)-1].Seq, "stopping"},
	} {
		status, raw := fetch(t, h, fmt.Sprintf("/api/runs/%s?at=%d", r.ID, row.seq))
		if status != http.StatusOK {
			t.Fatalf("GET ?at=%d: status %d, %s", row.seq, status, raw)
		}
		if got := readWhole(t, raw).Run.Status; got != row.want {
			t.Errorf("the document at the entry %d gives the status %q, want %s: %s", row.seq, got, row.want, raw)
		}
	}
}

// --- The stream ---

func TestTheStreamFollowsARunThatGetsAStopRequest(t *testing.T) {
	// Scenario: The stream follows a stopping run
	// Fails when: after a stop request of a running run whose stream is open, no doc event shows the run as stopping within one second, or the stream sends end or closes, as for a run that has ended
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	stopped(t, store, r.ID)
	s.docUntil(t, deadline, "the run as stopping", func(d liveDoc) bool {
		return d.Run.ID == r.ID && d.Run.Status == "stopping"
	})
	// Three reads of the journal pass with no end.
	quiet := time.Now().Add(3 * 250 * time.Millisecond)
	for {
		ev, ok, closed := s.next(quiet)
		if closed {
			t.Fatal("the stream of a stopping run ended")
		}
		if !ok {
			return
		}
		if ev.name == "end" {
			t.Fatal("the stream sent end for a stopping run")
		}
	}
}

// --- A call of a stopping run ---

func TestTheViewerShowsAnUnendedCallOfAStoppingRunAsOpen(t *testing.T) {
	// Scenario: A call of a stopping run stays open
	// Fails when: GET /api/runs/{id} of a stopping run whose launch is still at work, with a model call that has its start entry and no end entry, shows that call as cut or with no status, as for a run that no longer runs
	store, r, _ := hanging(t)
	stopped(t, store, r.ID)
	d, raw := runDoc(t, viewer(t, store), r.ID)
	if c := onlyCall(t, d, raw); c.Status != "open" {
		t.Errorf("the call with no end entry of the stopping run shows the status %q, want open: %s", c.Status, raw)
	}
}

func TestACallOfAStoppingRunIsOpenWhileItsLaunchRunsAndCutOnceItEnded(t *testing.T) {
	// Scenario: A call of a stopping run stays open
	// Fails when: in the document of a stopping run, the call with no end entry of its launch that is still at work is not open, or the call with no end entry of its earlier launch, which a loom.retry ended, is not cut
	r := newRun(t, threeSteps, deliveredRun, "scope", kernel.Stopping)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	callStart(j, "scope", "c-0000c1")
	retried(j, "scope", "1", "launch: exit status 1")
	launchStart(j, "scope", "2")
	callStart(j, "scope", "c-0000c2")
	j.add("loom.stop_request.start", "scope", `{"by":"cli","reason":"wrong question"}`, `{}`)
	raw, err := json.Marshal(view.FoldWhole(r, j.entries))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"c-0000c1": "cut", "c-0000c2": "open"}
	if got := callStatuses(readWhole(t, raw)); !reflect.DeepEqual(got, want) {
		t.Errorf("the calls show the statuses %v, want %v: %s", got, want, raw)
	}
}
