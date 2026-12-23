package view_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of POST /api/runs/{id}/abandon, the Abandon of the viewer
// (run-actions, slice S1; design.md, Interface sheet, Viewer server). The
// real abandon function lives in package main, so these tests give the
// server an Abandon that they build over the kernel's store: it notes each
// call, and abandons the run through the store with who asked viewer, as
// cmd/loom does, or fails with the error it was given.
// cmd/loom/view_abandon_test.go proves the abandon function that loom view
// gives the server.

// abandonCall is one call of Abandon: the run and the reason.
type abandonCall struct {
	Run, Reason string
}

// abandons is the Abandon that the tests give the server.
type abandons struct {
	store *kernel.SQLite
	fail  error // when not nil, Abandon fails with it and changes nothing
	mu    sync.Mutex
	got   []abandonCall
}

func (a *abandons) abandon(_ context.Context, run, reason string) (string, error) {
	a.mu.Lock()
	a.got = append(a.got, abandonCall{run, reason})
	a.mu.Unlock()
	if a.fail != nil {
		return "", a.fail
	}
	status, err := a.store.Abandon(run, kernel.ByViewer, reason)
	return string(status), err
}

func (a *abandons) calls() []abandonCall {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]abandonCall(nil), a.got...)
}

// abandonOnLoopback is a viewer on loopbackAddr with an Abandon over its
// store, which holds one run that waits at its gate plan.
func abandonOnLoopback(t *testing.T) (http.Handler, *abandons, string) {
	t.Helper()
	a := &abandons{store: emptyStore(t)}
	r := created(t, a.store, gateFirst)
	h := view.Server{Store: a.store, Workflows: t.TempDir(), Addr: loopbackAddr, Abandon: a.abandon}.Handler()
	return h, a, r.ID
}

// abandonWithToken is a viewer on otherAddr with theToken and an Abandon
// over its store, which holds one run that waits at its gate plan.
func abandonWithToken(t *testing.T) (http.Handler, *abandons, string) {
	t.Helper()
	a := &abandons{store: emptyStore(t)}
	r := created(t, a.store, gateFirst)
	h := view.Server{Store: a.store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken, Abandon: a.abandon}.Handler()
	return h, a, r.ID
}

// postAbandonOf is a POST /api/runs/<id>/abandon with the body, sent as
// application/json by the page of the viewer on loopbackAddr: its own Host
// and Origin.
func postAbandonOf(id, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/abandon", strings.NewReader(body))
	r.Host = loopbackAddr
	r.Header.Set("Origin", "http://"+loopbackAddr)
	r.Header.Set("Content-Type", "application/json")
	return r
}

// wrongMemory is the body of an abandon with the reason wrong memory.
const wrongMemory = `{"reason": "wrong memory"}`

// mustBeAbandoned checks that resp is 200 with the JSON object
// {"status": "abandoned"}.
func mustBeAbandoned(t *testing.T, resp *http.Response) {
	t.Helper()
	status, raw := answer(resp)
	if status != http.StatusOK {
		t.Fatalf("the abandon: status %d, want 200: %s", status, raw)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(raw), &got); err != nil || !reflect.DeepEqual(got, map[string]any{"status": "abandoned"}) {
		t.Fatalf("the answer to the abandon is %s, want {\"status\": \"abandoned\"}", raw)
	}
}

// --- The guard ---

func TestAnAbandonFromAnotherSiteIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: A request from another site abandons nothing
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: a request to abandon a waiting run with the Origin http://evil.example is answered with another status than 403, reaches Abandon, or changes the run's row or journal
	h, a, id := abandonOnLoopback(t)
	before := storedOf(t, a.store, id)
	r := postAbandonOf(id, wrongMemory)
	r.Header.Set("Origin", "http://evil.example")
	status, raw := answer(serve(h, r))
	if status != http.StatusForbidden || len(a.calls()) != 0 {
		t.Fatalf("an abandon with the Origin http://evil.example: status %d and %d calls of Abandon, want 403 and none: %s", status, len(a.calls()), raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAnAbandonFromThePagesOwnOriginEndsTheRun(t *testing.T) {
	// Scenario: A request from another site abandons nothing
	// Fails when: the same request to abandon a waiting run with the page's own Origin, http://127.0.0.1:7420, is not answered with 200 and the status abandoned, or does not reach Abandon once
	h, a, id := abandonOnLoopback(t)
	mustBeAbandoned(t, serve(h, postAbandonOf(id, wrongMemory)))
	if len(a.calls()) != 1 {
		t.Fatalf("Abandon was called %d times, want once", len(a.calls()))
	}
}

func TestAnAbandonWithoutTheTokenIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: Another address needs the token to abandon
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: on the address 100.64.0.1:7420, a request to abandon a waiting run with no token is answered with another status than 401, reaches Abandon, or changes the run's row or journal
	h, a, id := abandonWithToken(t)
	before := storedOf(t, a.store, id)
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/abandon", strings.NewReader(wrongMemory))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(a.calls()) != 0 {
		t.Fatalf("an abandon with no token: status %d and %d calls of Abandon, want 401 and none: %s", status, len(a.calls()), raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

func TestAnAbandonWithTheTokenInTheHeaderEndsTheRun(t *testing.T) {
	// Scenario: Another address needs the token to abandon
	// Fails when: on the address 100.64.0.1:7420, a request to abandon a waiting run that carries the header Authorization: Bearer <token> is not answered with 200 and the status abandoned, or does not reach Abandon once
	h, a, id := abandonWithToken(t)
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/abandon", strings.NewReader(wrongMemory))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	mustBeAbandoned(t, serve(h, bearer(r, theToken)))
	if len(a.calls()) != 1 {
		t.Fatalf("Abandon was called %d times, want once", len(a.calls()))
	}
}

func TestAnAbandonWithTheTokenOnlyInACookieIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: Another address needs the token to abandon
	// Fails when: on the address 100.64.0.1:7420, a request to abandon a waiting run that carries the token only in a cookie loom_view, as a page on another port of the host sends it, is answered with another status than 401, reaches Abandon, or changes the run's row or journal
	h, a, id := abandonWithToken(t)
	before := storedOf(t, a.store, id)
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/abandon", strings.NewReader(wrongMemory))
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: "loom_view", Value: theToken})
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(a.calls()) != 0 {
		t.Fatalf("an abandon with the token only in a cookie: status %d and %d calls of Abandon, want 401 and none: %s", status, len(a.calls()), raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
}

// --- The answers ---

func TestAnAbandonOfAWaitingRunAnswers200WithAbandoned(t *testing.T) {
	// Scenario: A waiting run is abandoned from the viewer
	// Fails when: an abandon of a waiting run with the reason wrong memory is answered with another status than 200, or with another body than the JSON object {"status": "abandoned"}
	h, _, id := abandonOnLoopback(t)
	mustBeAbandoned(t, serve(h, postAbandonOf(id, wrongMemory)))
}

func TestAnAbandonHandsAbandonTheRunAndTheReason(t *testing.T) {
	// Scenario: A waiting run is abandoned from the viewer
	// Fails when: the route hands Abandon another run than the id of its path, or drops or changes the reason wrong memory, or calls it more than once
	h, a, id := abandonOnLoopback(t)
	mustBeAbandoned(t, serve(h, postAbandonOf(id, wrongMemory)))
	want := []abandonCall{{Run: id, Reason: "wrong memory"}}
	if got := a.calls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Abandon got %+v, want %+v", got, want)
	}
}

func TestAnAbandonOfAnEmptyObjectHandsAbandonNoReason(t *testing.T) {
	// Scenario: A waiting run is abandoned from the viewer
	// Fails when: the body {} is refused, or reaches Abandon with a reason that is not empty
	h, a, id := abandonOnLoopback(t)
	mustBeAbandoned(t, serve(h, postAbandonOf(id, `{}`)))
	want := []abandonCall{{Run: id, Reason: ""}}
	if got := a.calls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Abandon got %+v, want %+v", got, want)
	}
}

func TestAnAbandonOfAnUnknownRunIsNotFoundAndChangesNothing(t *testing.T) {
	// Scenario: An abandon of an unknown run is not found
	// Fails when: an abandon of a run id that the store does not hold, for which Abandon gives an error that wraps ErrRunNotFound, is answered with another status than 404, or changes the store
	h, a, id := abandonOnLoopback(t)
	before := storedOf(t, a.store, id)
	status, raw := answer(serve(h, postAbandonOf("r-nope", wrongMemory)))
	if status != http.StatusNotFound {
		t.Fatalf("an abandon of r-nope: status %d, want 404: %s", status, raw)
	}
	sameStore(t, before, storedOf(t, a.store, id))
	if _, ok, _ := a.store.Get("r-nope"); ok {
		t.Errorf("the store holds a run r-nope after the abandon")
	}
}

func TestAViewerWithNoAbandonAnswers501AndChangesNothing(t *testing.T) {
	// Scenario: A viewer with no way to abandon abandons nothing
	// Fails when: a viewer built with no Abandon function answers a valid abandon of a waiting run with another status than 501, as 200, 405 or a crash on the missing function, or the store changes
	store := emptyStore(t)
	id := created(t, store, gateFirst).ID
	before := storedOf(t, store, id)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()
	status, raw := answer(serve(h, postAbandonOf(id, wrongMemory)))
	if status != http.StatusNotImplemented {
		t.Fatalf("an abandon to a viewer with no Abandon: status %d, want 501: %s", status, raw)
	}
	sameStore(t, before, storedOf(t, store, id))
}

func TestAnAbandonThatFailsForAnotherReasonAnswers500WithItsMessage(t *testing.T) {
	// Scenario: An abandon that fails for another reason is a server error
	// Fails when: an error of Abandon that wraps no ErrRunNotFound or ErrRunEnded is answered with another status than 500, as 400, 404 or 409, or with another text than the error's message
	h, a, id := abandonOnLoopback(t)
	a.fail = errors.New("database is locked")
	status, raw := answer(serve(h, postAbandonOf(id, wrongMemory)))
	if status != http.StatusInternalServerError || strings.TrimSpace(raw) != "database is locked" {
		t.Fatalf("an abandon that fails with \"database is locked\": status %d with %q, want 500 with that message", status, strings.TrimSpace(raw))
	}
}

// --- The body ---

// sizedAbandon is an abandon whose body is exactly size bytes: a reason
// padded with the letter a.
func sizedAbandon(t *testing.T, size int) string {
	t.Helper()
	head, tail := `{"reason": "`, `"}`
	pad := size - len(head) - len(tail)
	if pad < 0 {
		t.Fatalf("an abandon of %d bytes is too small to hold a reason", size)
	}
	return head + strings.Repeat("a", pad) + tail
}

func TestAnAbandonThatIsNoSingleJSONObjectIsRefusedAndChangesNothing(t *testing.T) {
	// Scenario: An abandon that is no single JSON object is refused
	// Fails when: an abandon whose body is not of the type application/json, is larger than 1 MiB, holds more than one JSON value, or is no JSON object, reaches Abandon, is answered with another status than 400, or changes the run's row or journal
	rows := []struct {
		name, body, contentType string
	}{
		{"a form of another site", "reason=wrong+memory", "application/x-www-form-urlencoded"},
		{"a JSON object sent as text/plain", wrongMemory, "text/plain"},
		{"a JSON object sent as text/plain with a charset", wrongMemory, "text/plain;charset=UTF-8"},
		{"a JSON object with no Content-Type", wrongMemory, ""},
		{"a body of 1 MiB and one byte", "", "application/json"}, // the body is set below
		{"two objects", wrongMemory + wrongMemory, "application/json"},
		{"an object and a number", wrongMemory + " 1", "application/json"},
		{"an empty body", "", "application/json"},
		{"a JSON list", `["wrong memory"]`, "application/json"},
		{"a JSON string", `"wrong memory"`, "application/json"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, a, id := abandonOnLoopback(t)
			before := storedOf(t, a.store, id)
			body := row.body
			if row.name == "a body of 1 MiB and one byte" {
				body = sizedAbandon(t, 1<<20+1)
			}
			r := postAbandonOf(id, body)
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
				t.Fatalf("an abandon with %s: status %d and %d calls of Abandon, want 400 and none: %s", row.name, status, len(a.calls()), raw)
			}
			sameStore(t, before, storedOf(t, a.store, id))
		})
	}
}

func TestAnAbandonOfOneMiBEndsTheRun(t *testing.T) {
	// Scenario: An abandon that is no single JSON object is refused
	// Fails when: the server refuses a valid abandon whose body is exactly 1 MiB, as with a limit set lower than 1 MiB or off by one
	h, a, id := abandonOnLoopback(t)
	mustBeAbandoned(t, serve(h, postAbandonOf(id, sizedAbandon(t, 1<<20))))
	if len(a.calls()) != 1 {
		t.Fatalf("Abandon was called %d times, want once", len(a.calls()))
	}
}

func TestAnAbandonSentAsJSONWithACharsetEndsTheRun(t *testing.T) {
	// Scenario: An abandon that is no single JSON object is refused
	// Fails when: the server refuses an abandon sent as application/json; charset=utf-8, because it compares the whole Content-Type and not its media type
	h, a, id := abandonOnLoopback(t)
	r := postAbandonOf(id, wrongMemory)
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	mustBeAbandoned(t, serve(h, r))
	if len(a.calls()) != 1 {
		t.Fatalf("Abandon was called %d times, want once", len(a.calls()))
	}
}

func TestAnAbandonThatEndsInANewlineEndsTheRun(t *testing.T) {
	// Scenario: An abandon that is no single JSON object is refused
	// Fails when: the server refuses one JSON object of an abandon followed only by white space, as a body that ends with a newline, as if it held a second value
	h, a, id := abandonOnLoopback(t)
	mustBeAbandoned(t, serve(h, postAbandonOf(id, wrongMemory+"\n")))
	if len(a.calls()) != 1 {
		t.Fatalf("Abandon was called %d times, want once", len(a.calls()))
	}
}

func TestAnAbandonOfNullOrAnotherJSONValueThatIsNoObjectIsRefused(t *testing.T) {
	// Scenario: An abandon that is no single JSON object is refused
	// Guard: the rows [], "x" and 1 are refused already; the row null is the one of finding F54.
	// Fails when: an abandon of a waiting run whose body is one JSON value that is no object (null, an empty list, a string or a number), sent as application/json, reaches Abandon, is answered with another status than 400, or changes the run's row or journal, as when null is decoded into the request as an empty object
	rows := []struct{ name, body string }{
		{"null", `null`},
		{"an empty list", `[]`},
		{"a string", `"x"`},
		{"a number", `1`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			h, a, id := abandonOnLoopback(t)
			before := storedOf(t, a.store, id)
			if before.run.Status != kernel.Waiting {
				t.Fatalf("the run is %s before the abandon, want it waiting", before.run.Status)
			}
			status, raw := answer(serve(h, postAbandonOf(id, row.body)))
			if status != http.StatusBadRequest || len(a.calls()) != 0 {
				t.Fatalf("an abandon with the body %s: status %d and %d calls of Abandon, want 400 and none: %s", row.body, status, len(a.calls()), raw)
			}
			sameStore(t, before, storedOf(t, a.store, id))
		})
	}
}
