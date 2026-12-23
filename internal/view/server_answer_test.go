package view_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of POST /api/runs/{id}/answer, the Answer of the viewer
// (gate-link, slice S1; design.md, Interface sheet, Viewer server). The real
// answer function lives in package main, so these tests give the server an
// Answer that they build over the kernel's store: it notes each call, and
// answers the gate through the store's AnswerGate, as cmd/loom does, or
// fails with the error it was given. cmd/loom/view_answer_test.go proves
// the answer function that loom view gives the server.

// choicePlan starts at its gate plan, which declares no gate_kind and no
// list of methods: a choice between approve and revise.
const choicePlan = `{
  "schema": "loom.workflow/v1",
  "name": "choiceplan",
  "entry": "plan",
  "steps": {
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "write", "revise": "abandon"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// writeOnly has one agent step, write, and no gate.
const writeOnly = `{
  "schema": "loom.workflow/v1",
  "name": "writeonly",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// answerCall is one call of Answer: the run and the answer.
type answerCall struct {
	Run    string
	Answer kernel.GateAnswer
}

// answers is the Answer that the tests give the server.
type answers struct {
	store *kernel.SQLite
	fail  error // when not nil, Answer fails with it and changes nothing
	mu    sync.Mutex
	got   []answerCall
}

func (a *answers) answer(_ context.Context, run string, g kernel.GateAnswer) (string, string, error) {
	a.mu.Lock()
	a.got = append(a.got, answerCall{run, g})
	a.mu.Unlock()
	if a.fail != nil {
		return "", "", a.fail
	}
	if _, err := a.store.AnswerGate(run, g); err != nil {
		return "", "", err
	}
	r, _, err := a.store.Get(run)
	return string(r.Status), r.State, err
}

func (a *answers) calls() []answerCall {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]answerCall(nil), a.got...)
}

// answerOnLoopback is a viewer on loopbackAddr with an Answer over its
// store, which holds one run that waits at its choice gate plan.
func answerOnLoopback(t *testing.T) (http.Handler, *answers, string) {
	t.Helper()
	a := &answers{store: emptyStore(t)}
	r := created(t, a.store, choicePlan)
	h := view.Server{Store: a.store, Workflows: t.TempDir(), Addr: loopbackAddr, Answer: a.answer}.Handler()
	return h, a, r.ID
}

// answerWithToken is a viewer on otherAddr with theToken and an Answer over
// its store, which holds one run that waits at its choice gate plan.
func answerWithToken(t *testing.T) (http.Handler, *answers, string) {
	t.Helper()
	a := &answers{store: emptyStore(t)}
	r := created(t, a.store, choicePlan)
	h := view.Server{Store: a.store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken, Answer: a.answer}.Handler()
	return h, a, r.ID
}

// postAnswerOf is a POST /api/runs/<id>/answer with the body, sent as
// application/json by the page of the viewer on loopbackAddr: its own Host
// and Origin.
func postAnswerOf(id, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/answer", strings.NewReader(body))
	r.Host = loopbackAddr
	r.Header.Set("Origin", "http://"+loopbackAddr)
	r.Header.Set("Content-Type", "application/json")
	return r
}

// looksRight is the body of the answer approve with the comment looks right.
const looksRight = `{"answer": "approve", "comment": "looks right"}`

// mustMoveOn checks that resp is 200 with the JSON object {"status":
// "ready", "state": "write"}: the run of choicePlan after approve.
func mustMoveOn(t *testing.T, resp *http.Response) {
	t.Helper()
	status, raw := answer(resp)
	if status != http.StatusOK {
		t.Fatalf("the answer: status %d, want 200: %s", status, raw)
	}
	var got map[string]any
	want := map[string]any{"status": "ready", "state": "write"}
	if err := json.Unmarshal([]byte(raw), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("the reply to the answer is %s, want %v", raw, want)
	}
}

// deliveredOf creates a run of writeOnly and ends it as delivered.
func deliveredOf(t *testing.T, store *kernel.SQLite) string {
	t.Helper()
	r := created(t, store, writeOnly)
	begun(t, store, r)
	finished(t, store, r, kernel.Done)
	if got := storedOf(t, store, r.ID).run.Status; got != kernel.Delivered {
		t.Fatalf("the run of writeonly is %s, want delivered", got)
	}
	return r.ID
}

// --- The guard ---

func TestAnAnswerFromAnotherSiteIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: A request from another site answers nothing
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: a request to answer a waiting gate with the Origin http://evil.example is answered with another status than 403, reaches Answer, or changes the run's row or journal
	h, a, id := answerOnLoopback(t)
	before := storedOf(t, a.store, id)
	r := postAnswerOf(id, looksRight)
	r.Header.Set("Origin", "http://evil.example")
	status, raw := answer(serve(h, r))
	if status != http.StatusForbidden || len(a.calls()) != 0 {
		t.Fatalf("an answer with the Origin http://evil.example: status %d and %d calls of Answer, want 403 and none: %s", status, len(a.calls()), raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAnAnswerFromThePagesOwnOriginMovesTheRunOn(t *testing.T) {
	// Scenario: A request from another site answers nothing
	// Fails when: the same request to answer a waiting gate with the page's own Origin, http://127.0.0.1:7420, is not answered with 200 and the run's new status and state, or does not reach Answer once
	h, a, id := answerOnLoopback(t)
	mustMoveOn(t, serve(h, postAnswerOf(id, looksRight)))
	if len(a.calls()) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(a.calls()))
	}
}

func TestAnAnswerWithoutTheTokenIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: Another address needs the token to answer
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: on the address 100.64.0.1:7420, a request to answer a waiting gate with no token is answered with another status than 401, reaches Answer, or changes the run's row or journal
	h, a, id := answerWithToken(t)
	before := storedOf(t, a.store, id)
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/answer", strings.NewReader(looksRight))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(a.calls()) != 0 {
		t.Fatalf("an answer with no token: status %d and %d calls of Answer, want 401 and none: %s", status, len(a.calls()), raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAnAnswerWithTheTokenInTheHeaderMovesTheRunOn(t *testing.T) {
	// Scenario: Another address needs the token to answer
	// Fails when: on the address 100.64.0.1:7420, a request to answer a waiting gate that carries the header Authorization: Bearer <token> is not answered with 200 and the run's new status and state, or does not reach Answer once
	h, a, id := answerWithToken(t)
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/answer", strings.NewReader(looksRight))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	mustMoveOn(t, serve(h, bearer(r, theToken)))
	if len(a.calls()) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(a.calls()))
	}
}

func TestAnAnswerWithTheTokenOnlyInACookieIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: Another address needs the token to answer
	// Fails when: on the address 100.64.0.1:7420, a request to answer a waiting gate that carries the token only in a cookie loom_view, as a page on another port of the host sends it, is answered with another status than 401, reaches Answer, or changes the run's row or journal
	h, a, id := answerWithToken(t)
	before := storedOf(t, a.store, id)
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/answer", strings.NewReader(looksRight))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: "loom_view", Value: theToken})
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(a.calls()) != 0 {
		t.Fatalf("an answer with the token only in a cookie: status %d and %d calls of Answer, want 401 and none: %s", status, len(a.calls()), raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

// --- The answers ---

func TestAnAnswerOfAWaitingGateAnswers200WithTheRunsNewStatusAndState(t *testing.T) {
	// Scenario: A waiting gate is answered from the viewer
	// Fails when: the answer approve with the comment looks right to a run that waits at plan is answered with another status than 200, or with another body than the JSON object {"status": "ready", "state": "write"}
	h, _, id := answerOnLoopback(t)
	mustMoveOn(t, serve(h, postAnswerOf(id, looksRight)))
}

func TestAnAnswerHandsAnswerTheRunTheAnswerAndTheCommentWithTheMethodViewer(t *testing.T) {
	// Scenario: The viewer answers a choice
	// Fails when: the route hands Answer another run than the id of its path, another method than viewer, drops or changes the answer approve or the comment looks right, hands it fields or records that the body did not hold, or calls it more than once
	h, a, id := answerOnLoopback(t)
	mustMoveOn(t, serve(h, postAnswerOf(id, looksRight)))
	got := a.calls()
	if len(got) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(got))
	}
	g := got[0]
	if g.Run != id || g.Answer.Method != "viewer" || g.Answer.Answer != "approve" || g.Answer.Comment != "looks right" ||
		len(g.Answer.Fields) != 0 || len(g.Answer.Rows) != 0 {
		t.Errorf("Answer got the run %q and %+v, want the run %q, the method viewer, the answer approve, the comment looks right and no fields or records",
			g.Run, g.Answer, id)
	}
}

func TestAnAnswerThatNamesAnotherMethodIsStillTheViewers(t *testing.T) {
	// Scenario: An answer from the viewer names the viewer
	// Fails when: a body that names the method annotate makes the route hand Answer another method than viewer, or the route answers it with another status than 200 or 400
	h, a, id := answerOnLoopback(t)
	status, raw := answer(serve(h, postAnswerOf(id, `{"answer": "approve", "method": "annotate"}`)))
	if status != http.StatusOK && status != http.StatusBadRequest {
		t.Fatalf("an answer that names the method annotate: status %d, want 200 or 400: %s", status, raw)
	}
	for _, c := range a.calls() {
		if c.Answer.Method != "viewer" {
			t.Errorf("Answer got the method %q, want viewer", c.Answer.Method)
		}
	}
}

func TestAnAnswerOfAnUnknownRunIsNotFoundAndChangesNothing(t *testing.T) {
	// Scenario: An answer of an unknown run is not found
	// Fails when: an answer to a run id that the store does not hold, for which Answer gives an error that wraps ErrRunNotFound, is answered with another status than 404, or changes the store
	h, a, id := answerOnLoopback(t)
	before := storedOf(t, a.store, id)
	status, raw := answer(serve(h, postAnswerOf("r-nope", looksRight)))
	if status != http.StatusNotFound {
		t.Fatalf("an answer to r-nope: status %d, want 404: %s", status, raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
	if _, ok, _ := a.store.Get("r-nope"); ok {
		t.Errorf("the store holds a run r-nope after the answer")
	}
}

func TestAnAnswerToADeliveredRunIsAConflictAndChangesNothing(t *testing.T) {
	// Scenario: An answer to a run that does not wait is refused
	// Fails when: an answer to a delivered run, for which Answer gives an error that wraps ErrNotWaiting, is answered with another status than 409, with no message, or changes the run's row or journal
	h, a, _ := answerOnLoopback(t)
	id := deliveredOf(t, a.store)
	before := storedOf(t, a.store, id)
	status, raw := answer(serve(h, postAnswerOf(id, looksRight)))
	if status != http.StatusConflict || strings.TrimSpace(raw) == "" {
		t.Fatalf("an answer to a delivered run: status %d with %q, want 409 with a message", status, strings.TrimSpace(raw))
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAnAnswerRefusedAsNotWaitingAnswers409WithItsMessage(t *testing.T) {
	// Scenario: An answer to a run that does not wait is refused
	// Fails when: an error of Answer that wraps ErrNotWaiting is answered with another status than 409, as 400 or 500, or with another text than the error's message, which says why
	h, a, id := answerOnLoopback(t)
	a.fail = fmt.Errorf("run %s: %w (status delivered at write)", id, kernel.ErrNotWaiting)
	status, raw := answer(serve(h, postAnswerOf(id, looksRight)))
	if want := a.fail.Error(); status != http.StatusConflict || strings.TrimSpace(raw) != want {
		t.Fatalf("an answer that Answer refuses as not waiting: status %d with %q, want 409 with %q", status, strings.TrimSpace(raw), want)
	}
}

func TestAnUndeclaredAnswerIsRefusedWithTheGatesAnswersAndChangesNothing(t *testing.T) {
	// Scenario: An undeclared answer is refused
	// Fails when: the answer maybe to a gate that declares approve and revise is answered with another status than 400, with a message that does not name approve and revise, or changes the run's row or journal
	h, a, id := answerOnLoopback(t)
	before := storedOf(t, a.store, id)
	status, raw := answer(serve(h, postAnswerOf(id, `{"answer": "maybe"}`)))
	if status != http.StatusBadRequest || !strings.Contains(raw, "approve") || !strings.Contains(raw, "revise") {
		t.Fatalf("the answer maybe: status %d with %q, want 400 with a message that names approve and revise", status, strings.TrimSpace(raw))
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAnAnswerRefusedByTheKernelAnswers400WithItsMessage(t *testing.T) {
	// Scenario: An undeclared answer is refused
	// Fails when: an error of Answer that wraps ErrAnswerRefused is answered with another status than 400, as 409 or 500, or with another text than the error's message
	h, a, id := answerOnLoopback(t)
	a.fail = fmt.Errorf("run %s: %w: \"maybe\" is not an answer of plan (answers: approve, revise)", id, kernel.ErrAnswerRefused)
	status, raw := answer(serve(h, postAnswerOf(id, `{"answer": "maybe"}`)))
	if want := a.fail.Error(); status != http.StatusBadRequest || strings.TrimSpace(raw) != want {
		t.Fatalf("an answer that Answer refuses: status %d with %q, want 400 with %q", status, strings.TrimSpace(raw), want)
	}
}

func TestAViewerWithNoAnswerAnswers501AndChangesNothing(t *testing.T) {
	// Scenario: A viewer with no way to answer answers nothing
	// Fails when: a viewer built with no Answer function answers a valid answer to a waiting gate with another status than 501, as 200, 404, 405 or a crash on the missing function, or the store changes
	store := emptyStore(t)
	id := created(t, store, choicePlan).ID
	before := storedOf(t, store, id)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()
	status, raw := answer(serve(h, postAnswerOf(id, looksRight)))
	if status != http.StatusNotImplemented {
		t.Fatalf("an answer to a viewer with no Answer: status %d, want 501: %s", status, raw)
	}
	sameStore(t, before, storedOf(t, store, id))
}

func TestAnAnswerThatFailsForAnotherReasonAnswers500WithItsMessage(t *testing.T) {
	// Scenario: An answer that fails for another reason is a server error
	// Fails when: an error of Answer that wraps no ErrRunNotFound, ErrNotWaiting or ErrAnswerRefused is answered with another status than 500, as 400, 404 or 409, or with another text than the error's message
	h, a, id := answerOnLoopback(t)
	a.fail = errors.New("database is locked")
	status, raw := answer(serve(h, postAnswerOf(id, looksRight)))
	if status != http.StatusInternalServerError || strings.TrimSpace(raw) != "database is locked" {
		t.Fatalf("an answer that fails with \"database is locked\": status %d with %q, want 500 with that message", status, strings.TrimSpace(raw))
	}
}

// --- The body ---

// sizedAnswer is the answer approve whose body is exactly size bytes: a
// comment padded with the letter a.
func sizedAnswer(t *testing.T, size int) string {
	t.Helper()
	head, tail := `{"answer": "approve", "comment": "`, `"}`
	pad := size - len(head) - len(tail)
	if pad < 0 {
		t.Fatalf("an answer of %d bytes is too small to hold a comment", size)
	}
	return head + strings.Repeat("a", pad) + tail
}

func TestAnAnswerThatIsNoSingleJSONObjectIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: An answer that is no single JSON object is refused
	// Fails when: an answer whose body is not of the type application/json, is larger than 1 MiB, holds more than one JSON value, is null or another JSON value that is no object, or holds an answer that is no string, reaches Answer, is answered with another status than 400, or changes the run's row or journal
	rows := []struct {
		name, body, contentType string
	}{
		{"a form of another site", "answer=approve", "application/x-www-form-urlencoded"},
		{"a JSON object sent as text/plain", looksRight, "text/plain"},
		{"a JSON object sent as text/plain with a charset", looksRight, "text/plain;charset=UTF-8"},
		{"a JSON object with no Content-Type", looksRight, ""},
		{"a body of 1 MiB and one byte", "", "application/json"}, // the body is set below
		{"two objects", looksRight + looksRight, "application/json"},
		{"an object and a number", looksRight + " 1", "application/json"},
		{"an empty body", "", "application/json"},
		{"null", `null`, "application/json"},
		{"a JSON list", `["approve"]`, "application/json"},
		{"a JSON string", `"approve"`, "application/json"},
		{"a JSON number", `1`, "application/json"},
		{"an answer that is a number", `{"answer": 1}`, "application/json"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, a, id := answerOnLoopback(t)
			before := storedOf(t, a.store, id)
			if before.run.Status != kernel.Waiting {
				t.Fatalf("the run is %s before the answer, want it waiting", before.run.Status)
			}
			body := row.body
			if row.name == "a body of 1 MiB and one byte" {
				body = sizedAnswer(t, 1<<20+1)
			}
			r := postAnswerOf(id, body)
			if row.contentType == "" {
				r.Header.Del("Content-Type")
			} else {
				r.Header.Set("Content-Type", row.contentType)
			}
			status, raw := answer(serve(h, r))
			if len(raw) > 200 {
				raw = raw[:200]
			}
			if status != http.StatusBadRequest || len(a.calls()) != 0 {
				t.Fatalf("an answer with %s: status %d and %d calls of Answer, want 400 and none: %s", row.name, status, len(a.calls()), raw)
			}
			sameStore(t, before, storedOf(t, a.store, id))
		})
	}
}

func TestAnAnswerOfOneMiBMovesTheRunOn(t *testing.T) {
	// Scenario: An answer that is no single JSON object is refused
	// Fails when: the server refuses a valid answer whose body is exactly 1 MiB, as with a limit set lower than 1 MiB or off by one
	h, a, id := answerOnLoopback(t)
	mustMoveOn(t, serve(h, postAnswerOf(id, sizedAnswer(t, 1<<20))))
	if len(a.calls()) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(a.calls()))
	}
}

func TestAnAnswerSentAsJSONWithACharsetMovesTheRunOn(t *testing.T) {
	// Scenario: An answer that is no single JSON object is refused
	// Fails when: the server refuses an answer sent as application/json; charset=utf-8, because it compares the whole Content-Type and not its media type
	h, a, id := answerOnLoopback(t)
	r := postAnswerOf(id, looksRight)
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	mustMoveOn(t, serve(h, r))
	if len(a.calls()) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(a.calls()))
	}
}

func TestAnAnswerThatEndsInANewlineMovesTheRunOn(t *testing.T) {
	// Scenario: An answer that is no single JSON object is refused
	// Fails when: the server refuses one JSON object of an answer followed only by white space, as a body that ends with a newline, as if it held a second value
	h, a, id := answerOnLoopback(t)
	mustMoveOn(t, serve(h, postAnswerOf(id, looksRight+"\n")))
	if len(a.calls()) != 1 {
		t.Fatalf("Answer was called %d times, want once", len(a.calls()))
	}
}
