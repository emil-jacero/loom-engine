package view_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/manifesttest"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The viewer server tests of live runs and the run list (slice S6): the run
// list through the handler, and the stream of a run through a real listener,
// read line by line as server-sent events. The store is filled through the
// kernel's store and model proxy while the stream is open.

// within is how soon the viewer must show a new journal entry (run-viewer,
// "The viewer follows a live run"; the Done when line of S6).
const within = time.Second

// settle is how long a test waits after it opens a stream before it writes
// to the store, so that the server has read the journal as it stood.
const settle = 300 * time.Millisecond

// listRow is one row of GET /api/runs as the page reads it.
type listRow struct {
	ID       string `json:"id"`
	Workflow string `json:"workflow"`
	Status   string `json:"status"`
	State    string `json:"state"`
	Started  string `json:"started"`
	Updated  string `json:"updated"`
}

// runList gets the run list from the viewer.
func runList(t *testing.T, h http.Handler) ([]listRow, []byte) {
	t.Helper()
	status, raw := fetch(t, h, "/api/runs")
	if status != http.StatusOK {
		t.Fatalf("GET /api/runs: status %d, %s", status, raw)
	}
	var rows []listRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("the run list %s: %v", raw, err)
	}
	return rows, raw
}

// at sets the clock of the store, so that its next write happens at ts.
func at(t *testing.T, store *kernel.SQLite, ts string) {
	t.Helper()
	when, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		t.Fatal(err)
	}
	store.Now = func() time.Time { return when }
}

// created creates a run of the manifest in the store.
func created(t *testing.T, store *kernel.SQLite, manifest string) kernel.Run {
	t.Helper()
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(manifest, nil)))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(kernel.NewRunID(), "workflows/"+top.Name, "digest", top, json.RawMessage(`{"question":"Why is the sky blue?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	return r
}

// begun begins the current step of the run, as the kernel does at a launch.
func begun(t *testing.T, store *kernel.SQLite, r kernel.Run) {
	t.Helper()
	if err := store.Begin(r, []byte(`{"run":"`+r.ID+`","step":"`+r.State+`"}`)); err != nil {
		t.Fatal(err)
	}
}

// finished ends the current step of the running run with the outcome, and
// moves the run on as the kernel does.
func finished(t *testing.T, store *kernel.SQLite, r kernel.Run, outcome kernel.Outcome) {
	t.Helper()
	state, status, visits := kernel.Next(r.Topology, r.State, r.Visits, string(outcome))
	rec := kernel.Record{Outcome: outcome, Output: json.RawMessage(`{"answer":"Rayleigh scattering."}`)}
	if outcome == kernel.Invalid {
		rec.Error = "no valid envelope"
	}
	if err := store.Finish(r, rec, state, status, visits); err != nil {
		t.Fatal(err)
	}
}

// sameInstant reports whether the time text got names the instant want.
func sameInstant(got, want string) bool {
	g, err := time.Parse(time.RFC3339Nano, got)
	if err != nil {
		return false
	}
	w, _ := time.Parse(time.RFC3339, want)
	return g.Equal(w)
}

// --- The run list ---

func TestTheRunListShowsADeliveredAWaitingAndARunningRunNewestFirst(t *testing.T) {
	// Scenario: Running and ended runs are listed
	// Guard: holds before S6, by design: S1 lists every run of the store, the newest first, with its status
	// Fails when: GET /api/runs leaves out the delivered, the waiting or the running run, lists them in another order than the newest started first, or gives one of them the wrong id, workflow, status or current step
	store := emptyStore(t)
	first := created(t, store, oneStep)
	second := created(t, store, gated)
	third := created(t, store, oneStep)
	// The oldest run changes last, so the order by last change is the
	// other way round.
	begun(t, store, third)
	begun(t, store, second)
	finished(t, store, second, kernel.Done)
	begun(t, store, first)
	finished(t, store, first, kernel.Done)

	rows, raw := runList(t, viewer(t, store))
	want := []listRow{
		{ID: third.ID, Workflow: "one", Status: "running", State: "scope"},
		{ID: second.ID, Workflow: "gated", Status: "waiting", State: "plan"},
		{ID: first.ID, Workflow: "one", Status: "delivered", State: "scope"},
	}
	if len(rows) != len(want) {
		t.Fatalf("the run list holds %d runs, want 3: %s", len(rows), raw)
	}
	for i, w := range want {
		g := rows[i]
		if g.ID != w.ID || g.Workflow != w.Workflow || g.Status != w.Status || g.State != w.State {
			t.Errorf("row %d of the run list is %s of %q, %q at %q; want %s of %q, %q at %q: %s",
				i, g.ID, g.Workflow, g.Status, g.State, w.ID, w.Workflow, w.Status, w.State, raw)
		}
	}
}

func TestTheRunListShowsWhenEachRunStartedAndLastChanged(t *testing.T) {
	// Scenario: Running and ended runs are listed
	// Fails when: a row of GET /api/runs leaves out the time its run started or the time it last changed, or gives the time of another write of the store
	store := emptyStore(t)
	at(t, store, "2026-12-21T10:00:01Z")
	first := created(t, store, oneStep)
	at(t, store, "2026-12-21T10:00:02Z")
	second := created(t, store, gated)
	at(t, store, "2026-12-21T10:00:03Z")
	third := created(t, store, oneStep)
	at(t, store, "2026-12-21T10:00:04Z")
	begun(t, store, third)
	at(t, store, "2026-12-21T10:00:05Z")
	begun(t, store, second)
	at(t, store, "2026-12-21T10:00:06Z")
	finished(t, store, second, kernel.Done)
	at(t, store, "2026-12-21T10:00:07Z")
	begun(t, store, first)
	at(t, store, "2026-12-21T10:00:08Z")
	finished(t, store, first, kernel.Done)

	rows, raw := runList(t, viewer(t, store))
	want := map[string][2]string{
		third.ID:  {"2026-12-21T10:00:03Z", "2026-12-21T10:00:04Z"},
		second.ID: {"2026-12-21T10:00:02Z", "2026-12-21T10:00:06Z"},
		first.ID:  {"2026-12-21T10:00:01Z", "2026-12-21T10:00:08Z"},
	}
	if len(rows) != len(want) {
		t.Fatalf("the run list holds %d runs, want 3: %s", len(rows), raw)
	}
	for _, g := range rows {
		w, ok := want[g.ID]
		if !ok {
			t.Fatalf("the run list holds the run %s that the store does not: %s", g.ID, raw)
		}
		if !sameInstant(g.Started, w[0]) || !sameInstant(g.Updated, w[1]) {
			t.Errorf("the run %s shows started %q and updated %q, want %s and %s: %s", g.ID, g.Started, g.Updated, w[0], w[1], raw)
		}
	}
}

func TestTheRunListShowsAReadyAndAnAbandonedRun(t *testing.T) {
	// Scenario: Running and ended runs are listed
	// Guard: holds before S6, by design: S1 lists every run whatever its status
	// Fails when: GET /api/runs leaves out a run that waits for its first launch or a run that ended abandoned, or shows them with another status than ready and abandoned
	store := emptyStore(t)
	gone := created(t, store, oneStep)
	begun(t, store, gone)
	finished(t, store, gone, kernel.Invalid)
	queued := created(t, store, oneStep)

	rows, raw := runList(t, viewer(t, store))
	if len(rows) != 2 || rows[0].ID != queued.ID || rows[0].Status != "ready" || rows[1].ID != gone.ID || rows[1].Status != "abandoned" {
		t.Errorf("the run list is %s, want %s as ready and then %s as abandoned", raw, queued.ID, gone.ID)
	}
}

func TestTheRunListOfAnEmptyStoreIsAnEmptyList(t *testing.T) {
	// Scenario: Running and ended runs are listed
	// Guard: holds before S6, by design: S1 answers an empty list for a store with no run
	// Fails when: GET /api/runs of a store with no run answers null, an error or anything but an empty JSON list
	status, raw := fetch(t, viewer(t, emptyStore(t)), "/api/runs")
	if status != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Errorf("GET /api/runs of an empty store: status %d, %s; want 200 with []", status, raw)
	}
}

func TestARunStartedAfterTheListWasReadIsFirstInTheNextRead(t *testing.T) {
	// Scenario: A new run appears
	// Guard: holds before S6, by design: S1 reads the store on each request; the page's re-read every 2 s is not proven by a test
	// Fails when: a run created after the page first read GET /api/runs is missing from the next read of the list, or is not first in it, as when the server keeps the list it read first
	store := emptyStore(t)
	old := created(t, store, oneStep)
	h := viewer(t, store)
	if rows, raw := runList(t, h); len(rows) != 1 || rows[0].ID != old.ID {
		t.Fatalf("the first read of the run list is %s, want only %s", raw, old.ID)
	}
	fresh := created(t, store, oneStep)
	rows, raw := runList(t, h)
	if len(rows) != 2 || rows[0].ID != fresh.ID || rows[0].Status != "ready" || rows[1].ID != old.ID {
		t.Errorf("the next read of the run list is %s, want %s as ready first and then %s", raw, fresh.ID, old.ID)
	}
}

// --- The stream of a run ---

// sseEvent is one server-sent event.
type sseEvent struct {
	name string
	data string
}

// stream is an open GET /api/runs/{id}/stream, read line by line in the
// background.
type stream struct {
	events chan sseEvent // closed when the body ends
	code   atomic.Int64  // the status of the answer, 0 until it comes
}

// liveViewer starts a viewer on a real listener, with its Addr, as the S2
// tests do, and returns its URL.
func liveViewer(t *testing.T, store *kernel.SQLite) string {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = view.Server{Store: store, Workflows: t.TempDir(), Addr: srv.Listener.Addr().String()}.Handler()
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL
}

// openStream opens the stream of the run. The request goes out at once; the
// answer is read in the background. The connection is closed when the test
// ends, before the viewer is.
func openStream(t *testing.T, base, id string) *stream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	s := &stream{events: make(chan sseEvent, 64)}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/runs/"+id+"/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(s.events)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		s.code.Store(int64(resp.StatusCode))
		if resp.StatusCode != http.StatusOK {
			io.Copy(io.Discard, resp.Body) //nolint:errcheck
			return
		}
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
		var ev sseEvent
		var data []string
		for sc.Scan() {
			line := sc.Text()
			switch {
			case line == "":
				if ev.name != "" || len(data) > 0 {
					ev.data = strings.Join(data, "\n")
					s.events <- ev
				}
				ev, data = sseEvent{}, nil
			case strings.HasPrefix(line, ":"): // a comment
			default:
				field, value, _ := strings.Cut(line, ":")
				value = strings.TrimPrefix(value, " ")
				switch field {
				case "event":
					ev.name = value
				case "data":
					data = append(data, value)
				}
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return s
}

// next waits until the deadline for the next event. ok is false when the
// deadline passes or the stream has ended, and closed tells them apart.
func (s *stream) next(deadline time.Time) (ev sseEvent, ok, closed bool) {
	select {
	case ev, ok := <-s.events:
		return ev, ok, !ok
	case <-time.After(time.Until(deadline)):
		return sseEvent{}, false, false
	}
}

// missed fails the test: no event came that the test waited for.
func (s *stream) missed(t *testing.T, what string, closed bool, seen []string) {
	t.Helper()
	why := "the deadline passed"
	if closed {
		why = "the stream ended"
	}
	t.Fatalf("no %s within %s (%s; the stream was answered with status %d; events read: %q)",
		what, within, why, s.code.Load(), seen)
}

// liveDoc is a view document of a doc event, with the keys that the stream
// tests read.
type liveDoc struct {
	Run struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"run"`
	Steps []struct {
		Launches []struct {
			Status string `json:"status"`
			Calls  []struct {
				Status string   `json:"status"`
				Text   []string `json:"text"`
			} `json:"calls"`
		} `json:"launches"`
	} `json:"steps"`
}

// readLive reads the view document of a doc event.
func readLive(t *testing.T, data string) liveDoc {
	t.Helper()
	var d liveDoc
	if err := json.Unmarshal([]byte(data), &d); err != nil {
		t.Fatalf("a doc event that is not the view document, %s: %v", data, err)
	}
	return d
}

// docUntil reads events until a doc event for which want is true, and
// fails the test when none comes before the deadline.
func (s *stream) docUntil(t *testing.T, deadline time.Time, what string, want func(liveDoc) bool) {
	t.Helper()
	var seen []string
	for {
		ev, ok, closed := s.next(deadline)
		if !ok {
			s.missed(t, "doc event showing "+what, closed, seen)
		}
		seen = append(seen, ev.name)
		if ev.name == "doc" && want(readLive(t, ev.data)) {
			return
		}
	}
}

// endUntil reads events until the event end, and fails the test when none
// comes before the deadline. It returns the last doc before it, and
// whether one came.
func (s *stream) endUntil(t *testing.T, deadline time.Time, what string) (liveDoc, bool) {
	t.Helper()
	var last liveDoc
	var hasDoc bool
	var seen []string
	for {
		ev, ok, closed := s.next(deadline)
		if !ok {
			s.missed(t, "end event "+what, closed, seen)
		}
		seen = append(seen, ev.name)
		switch ev.name {
		case "doc":
			last, hasDoc = readLive(t, ev.data), true
		case "end":
			return last, hasDoc
		}
	}
}

// onlyLiveCall reports whether the document holds exactly one call, of the
// status given, and returns its text.
func onlyLiveCall(d liveDoc, status string) ([]string, bool) {
	var n int
	var text []string
	var got string
	for _, s := range d.Steps {
		for _, l := range s.Launches {
			for _, c := range l.Calls {
				n++
				got, text = c.Status, c.Text
			}
		}
	}
	return text, n == 1 && got == status
}

// liveCall is a running run whose scope step is launched, with the stand-in
// model API held, and a viewer on a real listener.
type liveCall struct {
	store   *kernel.SQLite
	run     kernel.Run
	model   *standIn
	launch  *kernel.ProxyLaunch
	base    string
	release func() // lets the stand-in answer; it may be called again
}

func newLiveCall(t *testing.T) *liveCall {
	t.Helper()
	model, upstream := newStandIn(t, true)
	store, r, launch := launched(t, upstream)
	var once sync.Once
	lc := &liveCall{store: store, run: r, model: model, launch: launch,
		release: func() { once.Do(func() { close(model.release) }) }}
	t.Cleanup(func() {
		lc.release()
		launch.Close()
		launch.Unrecorded() //nolint:errcheck
	})
	lc.base = liveViewer(t, store)
	return lc
}

// send sends askBody through the launch in the background, and returns
// once the call has reached the stand-in, which holds it until release.
func (lc *liveCall) send(t *testing.T) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		resp, err := http.Post(lc.launch.URL+"/v1/messages", "application/json", strings.NewReader(askBody))
		if err == nil {
			io.Copy(io.Discard, resp.Body) //nolint:errcheck
			resp.Body.Close()
		}
	}()
	t.Cleanup(func() {
		lc.release()
		<-done
	})
	select {
	case <-lc.model.arrived:
	case <-time.After(10 * time.Second):
		t.Fatal("the model call did not reach the stand-in model API")
	}
}

func TestTheStreamShowsANewCallAsOpenWithinOneSecond(t *testing.T) {
	// Scenario: A new call appears while the run runs
	// Fails when: after the kernel records the start entry of a model call of a running run whose stream is open, no doc event shows that call as open within one second
	lc := newLiveCall(t)
	s := openStream(t, lc.base, lc.run.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	lc.send(t)
	s.docUntil(t, deadline, "the new call as open", func(d liveDoc) bool {
		_, ok := onlyLiveCall(d, "open")
		return d.Run.ID == lc.run.ID && ok
	})
}

func TestTheStreamShowsTheReplyOfACallWithinOneSecondOfItsEnd(t *testing.T) {
	// Scenario: A new call appears while the run runs
	// Fails when: after the end entry of an open model call is written while the stream is open, no doc event shows the call as ok with the text of its reply within one second
	lc := newLiveCall(t)
	lc.send(t)
	s := openStream(t, lc.base, lc.run.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	lc.release()
	s.docUntil(t, deadline, "the call as ok with the text Rayleigh scattering.", func(d liveDoc) bool {
		text, ok := onlyLiveCall(d, "ok")
		return ok && strings.Join(text, "") == "Rayleigh scattering."
	})
}

func TestTheStreamSendsADocWithinOneSecondOfANewEntry(t *testing.T) {
	// Scenario: Done when: the stream sends a new document within one second of a new entry
	// Fails when: the stream sends a doc only for model call entries, or later than one second after an entry of another event, here the loom.retry of a failed launch
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	if err := store.Retry(r, "launch: exit status 1"); err != nil {
		t.Fatal(err)
	}
	s.docUntil(t, deadline, "the launch as failed after its loom.retry", func(d liveDoc) bool {
		return len(d.Steps) == 1 && len(d.Steps[0].Launches) == 1 && d.Steps[0].Launches[0].Status == "failed"
	})
}

func TestTheStreamShowsTheRunDeliveredAndSendsEnd(t *testing.T) {
	// Scenario: The stream ends with the run
	// Fails when: after an open run is delivered, the stream sends no end event within one second, or the last doc before end does not show the run as delivered
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	finished(t, store, r, kernel.Done)
	last, hasDoc := s.endUntil(t, deadline, "after the run was delivered")
	if !hasDoc || last.Run.Status != "delivered" {
		t.Errorf("the last doc before end shows the run as %q (a doc came: %t), want delivered", last.Run.Status, hasDoc)
	}
}

func TestTheStreamClosesAfterEnd(t *testing.T) {
	// Scenario: The stream ends with the run
	// Fails when: the server keeps the stream of a delivered run open, or sends more events, after its end event, so the page goes on following a run that has ended
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)

	finished(t, store, r, kernel.Done)
	s.endUntil(t, time.Now().Add(within), "after the run was delivered")
	closeBy := time.Now().Add(within)
	for {
		ev, ok, closed := s.next(closeBy)
		if closed {
			return
		}
		if !ok {
			t.Fatalf("the stream is still open %s after its end event", within)
		}
		t.Errorf("the stream sent the event %q after its end event", ev.name)
	}
}

func TestTheStreamSendsEndWhenTheRunIsAbandoned(t *testing.T) {
	// Scenario: The stream ends with the run
	// Fails when: the stream sends end only for a delivered run, so the stream of a run that ends abandoned sends no end event within one second, or its last doc does not show the run as abandoned
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	finished(t, store, r, kernel.Invalid)
	last, hasDoc := s.endUntil(t, deadline, "after the run was abandoned")
	if !hasDoc || last.Run.Status != "abandoned" {
		t.Errorf("the last doc before end shows the run as %q (a doc came: %t), want abandoned", last.Run.Status, hasDoc)
	}
}

func TestTheStreamKeepsFollowingARunThatWaitsAtAGate(t *testing.T) {
	// Scenario: The stream ends with the run
	// Fails when: the stream sends end or closes when a run moves to a gate and waits, a run that has not ended, as when it ends the stream on any status but running
	store := emptyStore(t)
	r := created(t, store, gated)
	begun(t, store, r)
	s := openStream(t, liveViewer(t, store), r.ID)
	time.Sleep(settle)

	deadline := time.Now().Add(within)
	finished(t, store, r, kernel.Done)
	s.docUntil(t, deadline, "the run as waiting at its gate", func(d liveDoc) bool {
		return d.Run.Status == "waiting"
	})
	// Three reads of the journal pass with no end.
	quiet := time.Now().Add(3 * 250 * time.Millisecond)
	for {
		ev, ok, closed := s.next(quiet)
		if closed {
			t.Fatal("the stream of a run that waits at a gate ended")
		}
		if !ok {
			return
		}
		if ev.name == "end" {
			t.Fatal("the stream sent end for a run that waits at a gate")
		}
	}
}

func TestTheStreamOfARunThatHasEndedSendsEnd(t *testing.T) {
	// Scenario: The stream ends with the run
	// Fails when: the stream of a run that was delivered before the stream opened follows it as if it were live, and sends no end event within one second
	store, id := deliveredWithACall(t)
	s := openStream(t, liveViewer(t, store), id)
	s.endUntil(t, time.Now().Add(within), "for a run that had ended before the stream opened")
}
