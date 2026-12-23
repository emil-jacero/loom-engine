package view_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/manifesttest"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The viewer server tests of the whole run (slice S5): the raw bodies on
// demand, crashed launches and cut calls filled through the kernel's store
// and model proxy, a waiting gate, and reads that change nothing.

// marker is a text that only the request of a model call holds.
const marker = "marker-7f3a"

// askBody is the request that a step sends to the model.
const askBody = `{"model":"claude-opus-5-5","max_tokens":1024,"stream":false,` +
	`"messages":[{"role":"user","content":"Why is the sky blue? ` + marker + `"}]}`

// standIn is the stand-in model API. It keeps each request body as it
// arrived, and answers modelReply once release is closed.
type standIn struct {
	mu      sync.Mutex
	got     [][]byte
	arrived chan struct{}
	release chan struct{}
}

func newStandIn(t *testing.T, hold bool) (*standIn, string) {
	t.Helper()
	m := &standIn{arrived: make(chan struct{}, 8), release: make(chan struct{})}
	if !hold {
		close(m.release)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		m.mu.Lock()
		m.got = append(m.got, b)
		m.mu.Unlock()
		m.arrived <- struct{}{}
		<-m.release
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("request-id", "req_1")
		io.WriteString(w, modelReply) //nolint:errcheck
	}))
	t.Cleanup(srv.Close)
	return m, srv.URL
}

func (m *standIn) requests() [][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.got)
}

// launched fills a new store through the kernel: a run of oneStep whose
// scope step is launched, with the proxy launch of that step.
func launched(t *testing.T, upstream string) (*kernel.SQLite, kernel.Run, *kernel.ProxyLaunch) {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(oneStep, nil)))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(kernel.NewRunID(), "workflows/one", "digest", top, json.RawMessage(`{"question":"Why is the sky blue?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	if err := store.Begin(r, []byte(`{"run":"`+r.ID+`","step":"scope"}`)); err != nil {
		t.Fatal(err)
	}
	proxy, err := kernel.StartModelProxy("127.0.0.1:0", upstream, store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { proxy.Close() })
	launch, err := proxy.Open(nil, r.ID, "scope")
	if err != nil {
		t.Fatal(err)
	}
	return store, r, launch
}

// ask sends askBody through the launch and waits for the reply.
func ask(t *testing.T, launch *kernel.ProxyLaunch) {
	t.Helper()
	resp, err := http.Post(launch.URL+"/v1/messages", "application/json", strings.NewReader(askBody))
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body) //nolint:errcheck
	resp.Body.Close()
}

// hanging fills a store through the kernel with a run whose one launch has
// sent a model call that waits for its reply, as when the kernel stops
// there. It returns the request as the model API got it.
func hanging(t *testing.T) (*kernel.SQLite, kernel.Run, []byte) {
	t.Helper()
	model, upstream := newStandIn(t, true)
	store, r, launch := launched(t, upstream)
	posted := make(chan struct{})
	go func() {
		defer close(posted)
		resp, err := http.Post(launch.URL+"/v1/messages", "application/json", strings.NewReader(askBody))
		if err == nil {
			io.Copy(io.Discard, resp.Body) //nolint:errcheck
			resp.Body.Close()
		}
	}()
	// Runs first: the call ends after the test has looked.
	t.Cleanup(func() {
		close(model.release)
		<-posted
		launch.Close()
		launch.Unrecorded() //nolint:errcheck
	})
	select {
	case <-model.arrived:
	case <-time.After(10 * time.Second):
		t.Fatal("the model call did not reach the stand-in model API")
	}
	return store, r, model.requests()[0]
}

// viewer is the handler of a viewer on loopbackAddr over the store.
func viewer(t *testing.T, store *kernel.SQLite) http.Handler {
	t.Helper()
	return view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()
}

// fetch gets the path from the viewer and returns the status and the body.
func fetch(t *testing.T, h http.Handler, path string) (int, []byte) {
	t.Helper()
	resp := serve(h, get(loopbackAddr, path))
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, raw
}

// runDoc gets the view document of the run from the viewer.
func runDoc(t *testing.T, h http.Handler, id string) (wholeDoc, []byte) {
	t.Helper()
	status, raw := fetch(t, h, "/api/runs/"+id)
	if status != http.StatusOK {
		t.Fatalf("GET /api/runs/%s: status %d, %s", id, status, raw)
	}
	return readWhole(t, raw), raw
}

// onlyCall returns the one call of the document.
func onlyCall(t *testing.T, d wholeDoc, raw []byte) wholeCall {
	t.Helper()
	var calls []wholeCall
	for _, s := range d.Steps {
		for _, l := range s.Launches {
			calls = append(calls, l.Calls...)
		}
	}
	if len(calls) != 1 {
		t.Fatalf("the document shows %d calls, want 1: %s", len(calls), raw)
	}
	return calls[0]
}

// stored is what the store holds of a run, read through its interface.
type stored struct {
	run     kernel.Run
	journal []kernel.Entry
	runs    []kernel.Run
}

func storedOf(t *testing.T, store *kernel.SQLite, id string) stored {
	t.Helper()
	run, ok, err := store.Get(id)
	if err != nil || !ok {
		t.Fatalf("the store does not give the run %s: %v", id, err)
	}
	journal, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	runs, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	return stored{run, journal, runs}
}

func sameStore(t *testing.T, before, after stored) {
	t.Helper()
	if !reflect.DeepEqual(before.run, after.run) {
		t.Errorf("the run's row changed:\nbefore %+v\nafter  %+v", before.run, after.run)
	}
	if !reflect.DeepEqual(before.journal, after.journal) {
		t.Errorf("the run's journal changed: %d entries before, %d after", len(before.journal), len(after.journal))
	}
	if len(before.runs) != len(after.runs) {
		t.Errorf("the store held %d runs before and %d after", len(before.runs), len(after.runs))
	}
}

// --- The raw bodies ---

func TestTheRawRequestOfACallIsServedByteForByte(t *testing.T) {
	// Scenario: The raw request is shown on demand
	// Fails when: GET /api/bodies/{digest} with the request digest of a call does not answer 200 with the request exactly as the model API got it
	model, upstream := newStandIn(t, false)
	store, r, launch := launched(t, upstream)
	ask(t, launch)
	launch.Close()
	if err := launch.Unrecorded(); err != nil {
		t.Fatal(err)
	}
	h := viewer(t, store)
	d, raw := runDoc(t, h, r.ID)
	c := onlyCall(t, d, raw)
	if c.Request == nil || c.Request.Digest == "" {
		t.Fatalf("the call names no request digest: %s", raw)
	}
	status, body := fetch(t, h, "/api/bodies/"+c.Request.Digest)
	if status != http.StatusOK {
		t.Fatalf("GET /api/bodies/%s: status %d, %s", c.Request.Digest, status, body)
	}
	if sent := model.requests()[0]; string(body) != string(sent) {
		t.Errorf("the viewer gives the request\n%s\nwant the request the model API got\n%s", body, sent)
	}
}

func TestTheRawReplyOfACallIsServedByteForByte(t *testing.T) {
	// Scenario: The raw request is shown on demand
	// Fails when: GET /api/bodies/{digest} with the reply digest of a call does not answer 200 with the reply exactly as the model API sent it
	store, id := deliveredWithACall(t)
	h := viewer(t, store)
	d, raw := runDoc(t, h, id)
	c := onlyCall(t, d, raw)
	if c.Reply == nil || c.Reply.Digest == "" {
		t.Fatalf("the call names no reply digest: %s", raw)
	}
	status, body := fetch(t, h, "/api/bodies/"+c.Reply.Digest)
	if status != http.StatusOK {
		t.Fatalf("GET /api/bodies/%s: status %d, %s", c.Reply.Digest, status, body)
	}
	if string(body) != modelReply {
		t.Errorf("the viewer gives the reply\n%s\nwant the reply the model API sent\n%s", body, modelReply)
	}
}

func TestTheViewDocumentHoldsNoRawRequest(t *testing.T) {
	// Scenario: The raw request is shown on demand
	// Guard: holds before S5, by design: the document names a body only by its digest
	// Fails when: GET /api/runs/{id} carries the raw request of a call, so it is loaded before a person asks for it
	_, upstream := newStandIn(t, false)
	store, r, launch := launched(t, upstream)
	ask(t, launch)
	launch.Close()
	if err := launch.Unrecorded(); err != nil {
		t.Fatal(err)
	}
	_, raw := runDoc(t, viewer(t, store), r.ID)
	if strings.Contains(string(raw), marker) {
		t.Errorf("the view document holds text of the raw request (%s): %s", marker, raw)
	}
}

// --- Crashed launches and cut calls, through the kernel ---

func TestACrashedLaunchShowsBothCallsBeforeItsRetry(t *testing.T) {
	// Scenario: A crashed launch keeps its calls
	// Guard: holds before S5, by design: S1 records each call as it ends, before the kernel records the retry
	// Fails when: after a launch made two model calls and the kernel recorded its loom.retry, the viewer leaves out a call, a start or end entry of a call, shows a call entry after the retry, or does not show the launch as failed
	_, upstream := newStandIn(t, false)
	store, r, launch := launched(t, upstream)
	ask(t, launch)
	ask(t, launch)
	launch.Close()
	if err := launch.Unrecorded(); err != nil {
		t.Fatal(err)
	}
	if err := store.Retry(r, "launch: exit status 1"); err != nil {
		t.Fatal(err)
	}
	d, raw := runDoc(t, viewer(t, store), r.ID)
	if len(d.Steps) != 1 || len(d.Steps[0].Launches) != 1 {
		t.Fatalf("the document does not show scope with one launch: %s", raw)
	}
	l := d.Steps[0].Launches[0]
	if l.Status != "failed" || len(l.Calls) != 2 || l.Calls[0].Status != "ok" || l.Calls[1].Status != "ok" {
		t.Errorf("the crashed launch shows the status %q and the calls %+v, want failed with two calls of status ok: %s", l.Status, l.Calls, raw)
	}
	var retry int64
	var callEntries []int64
	for _, e := range d.Events {
		switch e.Event {
		case "loom.retry":
			retry = e.Seq
		case "loom.model_call.start", "loom.model_call.end":
			callEntries = append(callEntries, e.Seq)
		}
	}
	if retry == 0 || len(callEntries) != 4 {
		t.Fatalf("the events show %d call entries and the retry at seq %d, want 4 and a retry: %s", len(callEntries), retry, raw)
	}
	for _, seq := range callEntries {
		if seq > retry {
			t.Errorf("a call entry at seq %d comes after the loom.retry entry at seq %d", seq, retry)
		}
	}
}

func TestACallCutByACrashKeepsItsStartEntryAndRequest(t *testing.T) {
	// Scenario: A call cut by a crash keeps its start entry
	// Fails when: while a call waits for its reply, the viewer does not show it as open with the digest of its request, or does not serve that request as the model API got it
	store, r, sent := hanging(t)
	h := viewer(t, store)
	d, raw := runDoc(t, h, r.ID)
	c := onlyCall(t, d, raw)
	if c.Status != "open" || c.Request == nil {
		t.Fatalf("the waiting call shows the status %q and the request %+v, want open with a request digest: %s", c.Status, c.Request, raw)
	}
	status, body := fetch(t, h, "/api/bodies/"+c.Request.Digest)
	if status != http.StatusOK || string(body) != string(sent) {
		t.Errorf("GET /api/bodies/%s: status %d, %s; want 200 with the request the model API got, %s", c.Request.Digest, status, body, sent)
	}
}

func TestACallCutByACrashIsShownCutAfterTheRestart(t *testing.T) {
	// Scenario: A call with no end is shown as cut off
	// Fails when: after the kernel restarted and requeued the run, the viewer shows the call that never got its end entry as open, or with no status
	store, r, _ := hanging(t)
	if err := store.Requeue(); err != nil {
		t.Fatal(err)
	}
	d, raw := runDoc(t, viewer(t, store), r.ID)
	if c := onlyCall(t, d, raw); c.Status != "cut" {
		t.Errorf("the call with no end entry shows the status %q after the restart, want cut: %s", c.Status, raw)
	}
}

// --- A waiting gate, through the kernel ---

func TestTheViewerShowsAGateThatWaits(t *testing.T) {
	// Scenario: A gate that waits is shown as waiting
	// Fails when: GET /api/runs/{id} of a run that the kernel moved to a gate does not show that gate as the last step, waiting, with the answers of its manifest
	store := emptyStore(t)
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(gated, nil)))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(kernel.NewRunID(), "workflows/gated", "digest", top, json.RawMessage(`{"question":"Why is the sky blue?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	if err := store.Begin(r, []byte(`{"run":"`+r.ID+`","step":"scope"}`)); err != nil {
		t.Fatal(err)
	}
	state, status, visits := kernel.Next(r.Topology, r.State, r.Visits, string(kernel.Done))
	rec := kernel.Record{Outcome: kernel.Done, Output: json.RawMessage(`{"plan":"Look it up."}`)}
	if err := store.Finish(r, rec, state, status, visits); err != nil {
		t.Fatal(err)
	}
	d, raw := runDoc(t, viewer(t, store), r.ID)
	if len(d.Steps) != 2 {
		t.Fatalf("the document does not show scope and plan: %s", raw)
	}
	plan := d.Steps[1]
	if plan.ID != "plan" || plan.Kind != "gate" || plan.Status != "waiting" || strings.Join(plan.Answers, ",") != "approve,revise" {
		t.Errorf("the last step shows %q of kind %q, status %q and answers %q, want plan, gate, waiting and [approve revise]: %s",
			plan.ID, plan.Kind, plan.Status, plan.Answers, raw)
	}
}

// --- Reads change nothing ---

func TestOpeningARunAndEveryCallChangesNothing(t *testing.T) {
	// Scenario: Opening a run changes nothing
	// Fails when: opening the run list, a delivered run, and the request and the reply of each of its calls changes the run's row, its journal or the list of runs
	store, id := deliveredWithACall(t)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	if status, raw := fetch(t, h, "/api/runs"); status != http.StatusOK {
		t.Fatalf("GET /api/runs: status %d, %s", status, raw)
	}
	d, raw := runDoc(t, h, id)
	c := onlyCall(t, d, raw)
	if c.Request == nil || c.Reply == nil {
		t.Fatalf("the call names no request or no reply digest: %s", raw)
	}
	for _, digest := range []string{c.Request.Digest, c.Reply.Digest} {
		if status, body := fetch(t, h, "/api/bodies/"+digest); status != http.StatusOK {
			t.Fatalf("the person cannot open the body %s of the call: status %d, %s", digest, status, body)
		}
	}
	sameStore(t, before, storedOf(t, store, id))
}

func TestOpeningARunWithAnOpenCallChangesNothing(t *testing.T) {
	// Scenario: Opening a run changes nothing
	// Fails when: opening a running run whose call waits for its reply, and that call's request, writes an end entry for the call, or changes the run's row or its journal
	store, r, _ := hanging(t)
	h := viewer(t, store)
	before := storedOf(t, store, r.ID)
	d, raw := runDoc(t, h, r.ID)
	c := onlyCall(t, d, raw)
	if c.Request == nil {
		t.Fatalf("the open call names no request digest: %s", raw)
	}
	if status, body := fetch(t, h, "/api/bodies/"+c.Request.Digest); status != http.StatusOK {
		t.Fatalf("the person cannot open the request %s of the call: status %d, %s", c.Request.Digest, status, body)
	}
	sameStore(t, before, storedOf(t, store, r.ID))
}

func TestAnUnknownRunIsNotFoundAndChangesNothing(t *testing.T) {
	// Scenario: An unknown run or body is not found
	// Guard: holds before S5, by design: S1 answers 404 for a run the store does not hold
	// Fails when: GET /api/runs/{id} of a run id the store does not hold answers anything but 404, or changes a run of the store
	store, id := deliveredWithACall(t)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	if status, raw := fetch(t, h, "/api/runs/r-000000"); status != http.StatusNotFound {
		t.Errorf("GET /api/runs/r-000000: status %d, %s; want 404", status, raw)
	}
	sameStore(t, before, storedOf(t, store, id))
}

func TestAnUnknownBodyIsNotFoundAndChangesNothing(t *testing.T) {
	// Scenario: An unknown run or body is not found
	// Guard: holds before S5, but only because no route answers /api/bodies/ yet; it guards that the new route keeps 404
	// Fails when: GET /api/bodies/{digest} of a digest the store does not hold answers anything but 404, or changes a run of the store
	store, id := deliveredWithACall(t)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	unknown := strings.Repeat("0", 64)
	if status, raw := fetch(t, h, "/api/bodies/"+unknown); status != http.StatusNotFound {
		t.Errorf("GET /api/bodies/%s: status %d, %s; want 404", unknown, status, raw)
	}
	sameStore(t, before, storedOf(t, store, id))
}

// The run of the whole journal (fix round 1, F21): docs/principles.md rule
// 3, the run's row holds where the run is. The Fold seam cannot tell the
// whole journal from a prefix of it, so this test sits at the viewer server,
// which knows whether at was given.

func TestTheWholeRunShowsTheStatusAndStepOfItsRow(t *testing.T) {
	// Scenario: A gate that waits is shown as waiting
	// Fails when: GET /api/runs/{id} with no at gives the run the status and the current step that a replay of its journal gives (waiting at the gate plan), and not those that the run's row holds (ready at write)
	store := emptyStore(t)
	r := created(t, store, gated)
	begun(t, store, r)
	// The row moves on to write, where a replay of the step end of scope
	// would wait at plan.
	rec := kernel.Record{Outcome: kernel.Done, Output: json.RawMessage(`{"answer":"Rayleigh scattering."}`)}
	if err := store.Finish(r, rec, "write", kernel.Ready, map[string]int{"scope": 1}); err != nil {
		t.Fatal(err)
	}
	if row, ok, err := store.Get(r.ID); err != nil || !ok || row.State != "write" || row.Status != kernel.Ready {
		t.Fatalf("the row is %+v (found %v, error %v); the test needs it ready at write", row, ok, err)
	}

	_, raw := runDoc(t, viewer(t, store), r.ID)
	var got struct {
		Run struct {
			Status string `json:"status"`
			State  string `json:"state"`
		} `json:"run"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	if got.Run.Status != "ready" || got.Run.State != "write" {
		t.Fatalf("the whole run is %s at %s, want ready at write as its row holds: %s", got.Run.Status, got.Run.State, raw)
	}
}
