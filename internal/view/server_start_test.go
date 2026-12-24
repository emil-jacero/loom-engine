package view_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/manifesttest"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of POST /api/runs, the Start of the viewer (design.md, Interface
// sheet, Viewer server). The real start function of loom start lives in
// package main, so these tests give the server a Start that they build over
// the kernel's store: it notes each request, and creates a ready run of the
// stand-in workflow stub as loom start does, or refuses with the error it
// was given. cmd/loom/view_start_test.go proves that the Start loom view
// gives the server is loom start's own.

// stubManifest is the stand-in workflow stub: one agent step.
const stubManifest = `{
  "schema": "loom.workflow/v1",
  "name": "stub",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  }
}`

// skyQuestion is the question of the runs that these tests queue.
const skyQuestion = "why is the sky blue?"

// noWorkflowRefusal is the error that loom start gives for a workflow that
// reads a snapshot, when its question names no workflow that has a run.
const noWorkflowRefusal = `start: the question "what did people say?" names no workflow that has a run; the workflow recall reads a snapshot, so its question is the name of the workflow to learn from, as loom status lists it`

// starts is the Start that the tests give the server.
type starts struct {
	store  *kernel.SQLite
	refuse error // when not nil, Start refuses with it and creates no run
	mu     sync.Mutex
	got    []view.StartRequest
}

// start notes req, and creates a ready run of stubManifest with the question
// of req as its input, through the store, unless s refuses.
func (s *starts) start(_ context.Context, req view.StartRequest) (string, error) {
	s.mu.Lock()
	s.got = append(s.got, req)
	s.mu.Unlock()
	if s.refuse != nil {
		return "", s.refuse
	}
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(stubManifest, nil)))
	if err != nil {
		return "", err
	}
	input, err := json.Marshal(map[string]string{"question": req.Question})
	if err != nil {
		return "", err
	}
	r := kernel.NewRun(kernel.NewRunID(), "workflows/"+req.Workflow, "digest", top, input)
	if err := s.store.CreateRun(r); err != nil {
		return "", err
	}
	return r.ID, nil
}

// calls returns the requests that Start got, in order.
func (s *starts) calls() []view.StartRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]view.StartRequest(nil), s.got...)
}

// startOnLoopback is a viewer on loopbackAddr with a Start over its store.
func startOnLoopback(t *testing.T) (http.Handler, *starts) {
	t.Helper()
	s := &starts{store: emptyStore(t)}
	return view.Server{Store: s.store, Workflows: t.TempDir(), Addr: loopbackAddr, Start: s.start}.Handler(), s
}

// startWithToken is a viewer on otherAddr with theToken and a Start over its
// store.
func startWithToken(t *testing.T) (http.Handler, *starts) {
	t.Helper()
	s := &starts{store: emptyStore(t)}
	return view.Server{Store: s.store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken, Start: s.start}.Handler(), s
}

// postRuns is a POST /api/runs with the body, sent by the page of the viewer
// on loopbackAddr: its own Host and Origin.
func postRuns(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/runs", strings.NewReader(body))
	r.Host = loopbackAddr
	r.Header.Set("Origin", "http://"+loopbackAddr)
	r.Header.Set("Content-Type", "application/json")
	return r
}

// skyRun is the JSON object of a start of stub with skyQuestion.
const skyRun = `{"workflow": "stub", "question": "why is the sky blue?"}`

// answer reads the status and the body of resp.
func answer(resp *http.Response) (int, string) {
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp.StatusCode, string(raw)
}

// sentence reads the error of an answer of the API, {"error": <sentence>}, and
// gives the whole answer when it has another form.
func sentence(raw string) string {
	var refused struct{ Error string }
	if json.Unmarshal([]byte(raw), &refused) != nil || refused.Error == "" {
		return raw
	}
	return refused.Error
}

// queuedID reads the id of the answer to a POST /api/runs, which must be 201.
func queuedID(t *testing.T, resp *http.Response) string {
	t.Helper()
	status, raw := answer(resp)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/runs: status %d, want 201: %s", status, raw)
	}
	var got struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("the answer to POST /api/runs is %s, want a JSON object {id}: %v", raw, err)
	}
	return got.ID
}

func TestAPostOfAStartAnswers201WithTheIDOfTheQueuedRun(t *testing.T) {
	// Scenario: A run is queued
	// Fails when: POST /api/runs answers another status than 201, or another id than the one Start gave for the new run
	h, s := startOnLoopback(t)
	id := queuedID(t, serve(h, postRuns(skyRun)))
	rows, _ := runList(t, h)
	if len(rows) != 1 || rows[0].ID != id {
		t.Fatalf("POST /api/runs answered the id %q, and the store holds the runs %+v, want the one run of that id", id, rows)
	}
	if len(s.calls()) != 1 {
		t.Fatalf("Start was called %d times, want once", len(s.calls()))
	}
}

func TestAPostOfAStartHandsStartEveryFieldOfTheRequest(t *testing.T) {
	// Scenario: A run is queued
	// Fails when: the route drops or swaps a field of the JSON object (workflow, question, prompt, each memory value or each gate that is off) on its way to Start
	h, s := startOnLoopback(t)
	body := `{"workflow": "stub", "question": "why is the sky blue?", "prompt": "Keep it short.",
		"memory": ["recall=team-lessons@2", "lessons=fresh-lessons"], "without": ["check"]}`
	queuedID(t, serve(h, postRuns(body)))
	want := []view.StartRequest{{
		Workflow: "stub",
		Question: "why is the sky blue?",
		Prompt:   "Keep it short.",
		Memory:   []string{"recall=team-lessons@2", "lessons=fresh-lessons"},
		Without:  []string{"check"},
	}}
	if got := s.calls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Start got %+v, want %+v", got, want)
	}
}

func TestOnePostOfAStartQueuesOneRun(t *testing.T) {
	// Scenario: A run is queued
	// Fails when: one POST /api/runs calls Start more than once, so the store holds two new runs for one press of Start
	h, _ := startOnLoopback(t)
	queuedID(t, serve(h, postRuns(skyRun)))
	if rows, _ := runList(t, h); len(rows) != 1 {
		t.Fatalf("after one POST /api/runs the store holds %d runs, want 1: %+v", len(rows), rows)
	}
}

func TestTheQueuedRunOpensInTheViewerAsReady(t *testing.T) {
	// Scenario: The viewer runs nothing
	// Fails when: after POST /api/runs the queued run is not ready at its entry step with its question, or shows a launched step, as when the route begins or launches the run after Start
	h, _ := startOnLoopback(t)
	id := queuedID(t, serve(h, postRuns(skyRun)))
	status, raw := answer(serve(h, get(loopbackAddr, "/api/runs/"+id)))
	if status != http.StatusOK {
		t.Fatalf("GET /api/runs/%s: status %d, want the queued run: %s", id, status, raw)
	}
	var got struct {
		Run struct {
			ID     string          `json:"id"`
			Status string          `json:"status"`
			State  string          `json:"state"`
			Input  json.RawMessage `json:"input"`
		} `json:"run"`
		Steps []json.RawMessage `json:"steps"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	var input map[string]string
	json.Unmarshal(got.Run.Input, &input) //nolint:errcheck // checked below
	if got.Run.Status != "ready" || got.Run.State != "scope" || input["question"] != skyQuestion || len(got.Steps) != 0 {
		t.Fatalf("the queued run is %s at %s with the input %s and %d steps, want ready at scope with the question %q and no step",
			got.Run.Status, got.Run.State, got.Run.Input, len(got.Steps), skyQuestion)
	}
}

func TestARefusedStartAnswers400(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: the route answers an error of Start with another status than 400, as 500 or 422
	h, s := startOnLoopback(t)
	s.refuse = errors.New(noWorkflowRefusal)
	status, raw := answer(serve(h, postRuns(`{"workflow": "recall", "question": "what did people say?"}`)))
	if status != http.StatusBadRequest {
		t.Fatalf("POST /api/runs that Start refuses: status %d, want 400: %s", status, raw)
	}
}

func TestARefusedStartShowsTheMessageOfLoomStart(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: the answer to a refused start holds another text than the error of Start, as the route's own text or the message wrapped in more words
	h, s := startOnLoopback(t)
	s.refuse = errors.New(noWorkflowRefusal)
	_, raw := answer(serve(h, postRuns(`{"workflow": "recall", "question": "what did people say?"}`)))
	if sentence(raw) != noWorkflowRefusal {
		t.Fatalf("the answer to a refused start is\n%s\nwant the message of loom start\n%s", raw, noWorkflowRefusal)
	}
}

func TestABodyThatIsNotJSONStartsNothing(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: a POST /api/runs whose body is not JSON, as a form of another site, reaches Start or is answered with another status than 400
	h, s := startOnLoopback(t)
	r := postRuns("workflow=stub&question=why+is+the+sky+blue%3F")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	status, raw := answer(serve(h, r))
	if status != http.StatusBadRequest || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with a form body: status %d and %d calls of Start, want 400 and none: %s", status, len(s.calls()), raw)
	}
}

func TestAMemoryThatIsNotAListStartsNothing(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: a JSON object whose memory is one string, not a list, reaches Start with no memory or a guessed one, or is answered with another status than 400
	h, s := startOnLoopback(t)
	status, raw := answer(serve(h, postRuns(`{"workflow": "stub", "question": "why is the sky blue?", "memory": "recall=team-lessons"}`)))
	if status != http.StatusBadRequest || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with memory as a string: status %d and %d calls of Start, want 400 and none: %s", status, len(s.calls()), raw)
	}
}

func TestAStartFromAPageWithTheOriginNullQueuesNothing(t *testing.T) {
	// Scenario: A run is queued
	// Guard: the guard of S2 refuses it already; it holds before the route exists.
	// Fails when: the guard lets a POST /api/runs from a page whose Origin is null, as a sandboxed frame or a file sends, reach Start
	h, s := startOnLoopback(t)
	r := postRuns(skyRun)
	r.Header.Set("Origin", "null")
	status, _ := answer(serve(h, r))
	if status != http.StatusForbidden || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with the Origin null: status %d and %d calls of Start, want 403 and none", status, len(s.calls()))
	}
}

func TestAStartForAnotherHostNameQueuesNothing(t *testing.T) {
	// Scenario: A run is queued
	// Guard: the guard of S2 refuses it already; it holds before the route exists.
	// Fails when: POST /api/runs reaches Start for a request whose Host is another name than the listen address, as a page of a rebound DNS name sends
	h, s := startOnLoopback(t)
	r := postRuns(skyRun)
	r.Host = "evil.example:7420"
	r.Header.Del("Origin")
	status, _ := answer(serve(h, r))
	if status != http.StatusForbidden || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with the Host evil.example:7420: status %d and %d calls of Start, want 403 and none", status, len(s.calls()))
	}
}

func TestAStartWithoutTheTokenQueuesNothing(t *testing.T) {
	// Scenario: A run is queued
	// Guard: the guard of S2 refuses it already; it holds before the route exists.
	// Fails when: on an address that is not loopback, a POST /api/runs with no token reaches Start
	h, s := startWithToken(t)
	r := httptest.NewRequest(http.MethodPost, "/api/runs", strings.NewReader(skyRun))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	status, _ := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with no token: status %d and %d calls of Start, want 401 and none", status, len(s.calls()))
	}
}

func TestAStartWithTheTokenInTheHeaderIsQueued(t *testing.T) {
	// Scenario: Another address needs the token
	// Fails when: on an address that is not loopback, the route refuses a POST /api/runs that carries the header Authorization: Bearer <token>, or does not reach Start once
	h, s := startWithToken(t)
	r := httptest.NewRequest(http.MethodPost, "/api/runs", strings.NewReader(skyRun))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	queuedID(t, serve(h, bearer(r, theToken)))
	if len(s.calls()) != 1 {
		t.Fatalf("Start was called %d times, want once", len(s.calls()))
	}
}

func TestAStartWithTheTokenOnlyInACookieQueuesNothing(t *testing.T) {
	// Scenario: A cookie is no token
	// Fails when: on an address that is not loopback, a POST /api/runs that carries the token only in a cookie loom_view is answered with another status than 401, or reaches Start
	h, s := startWithToken(t)
	r := httptest.NewRequest(http.MethodPost, "/api/runs", strings.NewReader(skyRun))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: "loom_view", Value: theToken})
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with the token only in a cookie: status %d and %d calls of Start, want 401 and none: %s", status, len(s.calls()), raw)
	}
}

func TestAGetOfTheRunListQueuesNothing(t *testing.T) {
	// Scenario: A run is queued
	// Guard: GET /api/runs is the run list; it holds before the route exists.
	// Fails when: GET /api/runs with a workflow and a question in its query reaches Start, so a link or an image of another site, which sends no Origin, queues a paid run
	h, s := startOnLoopback(t)
	status, raw := answer(serve(h, get(loopbackAddr, "/api/runs?workflow=stub&question=why")))
	if status != http.StatusOK || len(s.calls()) != 0 {
		t.Fatalf("GET /api/runs with a query: status %d and %d calls of Start, want the run list and none: %s", status, len(s.calls()), raw)
	}
}

// The workflow of a start is a name of the workflow list, never a path (fix
// round 1, F7; design.md, Interface sheet, Viewer server: 400 for a workflow
// that is no name of the list).

func TestAStartOfAWorkflowPathReachesNoStart(t *testing.T) {
	// Scenario: A workflow path is refused
	// Fails when: the server hands Start a workflow given as a folder path (relative with .., with a slash, or absolute, each to a folder that holds a workflow.json), or answers it with another status than 400
	// Each path names a folder that holds a workflow.json, from the working
	// folder <outside>/work of the test.
	outside := t.TempDir()
	workflowFolder(t, outside, "other", stubManifest, "scope")
	workflowFolder(t, filepath.Join(outside, "work", "nested"), "other", stubManifest, "scope")
	t.Chdir(filepath.Join(outside, "work"))
	for name, path := range map[string]string{
		"a relative path with ..":  "../other",
		"a relative path with a /": "nested/other",
		"an absolute path":         filepath.Join(outside, "other"),
	} {
		t.Run(name, func(t *testing.T) {
			h, s := startOnLoopback(t)
			body, _ := json.Marshal(map[string]string{"workflow": path, "question": skyQuestion})
			status, raw := answer(serve(h, postRuns(string(body))))
			if status != http.StatusBadRequest || len(s.calls()) != 0 {
				t.Fatalf("POST /api/runs with the workflow %q: status %d and %d calls of Start, want 400 and none: %s", path, status, len(s.calls()), raw)
			}
		})
	}
}

// A start that is no single JSON object is refused (fix round 2; design.md,
// Interface sheet, Viewer server: the body is one JSON object of the type
// application/json, at most 1 MiB, and 400 for any other).

// sizedRun is a start of stub whose body is exactly size bytes: skyRun's
// fields, with the question padded with the letter a.
func sizedRun(t *testing.T, size int) string {
	t.Helper()
	head, tail := `{"workflow": "stub", "question": "`, `"}`
	pad := size - len(head) - len(tail)
	if pad < 0 {
		t.Fatalf("a start of %d bytes is too small to hold a question", size)
	}
	return head + strings.Repeat("a", pad) + tail
}

func TestAJSONStartSentAsAnotherTypeStartsNothing(t *testing.T) {
	// Scenario: A start that is no single JSON object is refused
	// Fails when: a POST /api/runs whose body is a valid JSON object of a start, sent as text/plain or with no Content-Type, as a page of another site may send it with no preflight, reaches Start or is answered with another status than 400
	for name, contentType := range map[string]string{
		"text/plain":              "text/plain",
		"text/plain with charset": "text/plain;charset=UTF-8",
		"with no Content-Type":    "",
	} {
		t.Run(name, func(t *testing.T) {
			h, s := startOnLoopback(t)
			r := postRuns(skyRun)
			if contentType == "" {
				r.Header.Del("Content-Type")
			} else {
				r.Header.Set("Content-Type", contentType)
			}
			status, raw := answer(serve(h, r))
			if status != http.StatusBadRequest || len(s.calls()) != 0 {
				t.Fatalf("POST /api/runs of a JSON object sent as %q: status %d and %d calls of Start, want 400 and none: %s", contentType, status, len(s.calls()), raw)
			}
		})
	}
}

func TestAStartSentAsJSONWithACharsetIsQueued(t *testing.T) {
	// Scenario: A start that is no single JSON object is refused
	// Fails when: the server refuses a start sent as application/json with a parameter, as application/json; charset=utf-8, because it compares the whole Content-Type and not its media type
	h, s := startOnLoopback(t)
	r := postRuns(skyRun)
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	queuedID(t, serve(h, r))
	if len(s.calls()) != 1 {
		t.Fatalf("Start was called %d times, want once", len(s.calls()))
	}
}

func TestABodyOverOneMiBStartsNothing(t *testing.T) {
	// Scenario: A start that is no single JSON object is refused
	// Fails when: a POST /api/runs whose body is a valid JSON object of 1 MiB and one byte reaches Start or is answered with another status than 400, as when the server reads a body of any size
	h, s := startOnLoopback(t)
	status, raw := answer(serve(h, postRuns(sizedRun(t, 1<<20+1))))
	if len(raw) > 200 {
		raw = raw[:200]
	}
	if status != http.StatusBadRequest || len(s.calls()) != 0 {
		t.Fatalf("POST /api/runs with a body of 1 MiB and one byte: status %d and %d calls of Start, want 400 and none: %s", status, len(s.calls()), raw)
	}
}

func TestABodyOfOneMiBIsQueued(t *testing.T) {
	// Scenario: A start that is no single JSON object is refused
	// Fails when: the server refuses a valid start whose body is exactly 1 MiB, as with a limit set lower than 1 MiB or off by one
	h, s := startOnLoopback(t)
	queuedID(t, serve(h, postRuns(sizedRun(t, 1<<20))))
	if len(s.calls()) != 1 {
		t.Fatalf("Start was called %d times, want once", len(s.calls()))
	}
}

func TestABodyOfTwoJSONValuesStartsNothing(t *testing.T) {
	// Scenario: A start that is no single JSON object is refused
	// Fails when: a POST /api/runs whose body holds a JSON object of a start and then a second JSON value reaches Start with the first object, or is answered with another status than 400
	for name, body := range map[string]string{
		"two objects":            skyRun + skyRun,
		"an object and a number": skyRun + " 1",
	} {
		t.Run(name, func(t *testing.T) {
			h, s := startOnLoopback(t)
			status, raw := answer(serve(h, postRuns(body)))
			if status != http.StatusBadRequest || len(s.calls()) != 0 {
				t.Fatalf("POST /api/runs with the body %s: status %d and %d calls of Start, want 400 and none: %s", body, status, len(s.calls()), raw)
			}
		})
	}
}

func TestAStartThatEndsInANewlineIsQueued(t *testing.T) {
	// Scenario: A start that is no single JSON object is refused
	// Fails when: the server refuses one JSON object of a start followed only by white space, as a body that ends with a newline, as if it held a second value
	h, s := startOnLoopback(t)
	queuedID(t, serve(h, postRuns(skyRun+"\n")))
	if len(s.calls()) != 1 {
		t.Fatalf("Start was called %d times, want once", len(s.calls()))
	}
}

func TestAViewerWithNoStartAnswers501(t *testing.T) {
	// Scenario: A refused start creates no run
	// Fails when: a viewer built with no Start function answers a valid POST /api/runs with another status than 501, as 400, 201 or a crash on the missing function, or the store holds a new run after it
	h := onLoopback(t)
	status, raw := answer(serve(h, postRuns(skyRun)))
	if status != http.StatusNotImplemented {
		t.Fatalf("POST /api/runs to a viewer with no Start: status %d, want 501: %s", status, raw)
	}
	if rows, _ := runList(t, h); len(rows) != 0 {
		t.Fatalf("after POST /api/runs to a viewer with no Start the store holds %d runs, want none: %+v", len(rows), rows)
	}
}
