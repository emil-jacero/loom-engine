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

// The tests of POST /api/runs/{id}/page, the Page of the viewer (gate-link,
// slice S4; design.md, Interface sheet, Viewer server). The real page
// function lives in package main and starts a Dagger page, so these tests
// give the server a Page that only notes each call and answers the address
// it was given, or fails with the error it was given: a call of it stands
// for a page that was started. cmd/loom/view_page_test.go proves the page
// function that loom view gives the server.

// pageAddr is the address that the fake Page answers: the host of the
// request and the port of a page.
const pageAddr = "127.0.0.1:43117"

// reviewNoPage starts at scope, then waits at the review gate plan, which
// shows plan.md and names no page.
const reviewNoPage = `{
  "schema": "loom.workflow/v1",
  "name": "reviewnopage",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {
      "kind": "gate",
      "answers": ["approve", "revise"],
      "gate_kind": "review",
      "shows": ["plan.md"],
      "on": {"approve": "write", "revise": "scope"}
    },
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// pageCall is one call of Page: the run and the host.
type pageCall struct {
	Run  string
	Host string
}

// pages is the Page that the tests give the server.
type pages struct {
	fail error // when not nil, Page fails with it
	mu   sync.Mutex
	got  []pageCall
}

func (p *pages) page(_ context.Context, run, host string) (string, error) {
	p.mu.Lock()
	p.got = append(p.got, pageCall{run, host})
	p.mu.Unlock()
	if p.fail != nil {
		return "", p.fail
	}
	return pageAddr, nil
}

func (p *pages) calls() []pageCall {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]pageCall(nil), p.got...)
}

// pageOnLoopback is a viewer on loopbackAddr with a fake Page, over a store
// that holds one run of reviewLoop that waits at its review gate plan,
// which shows plan.md with a page. It returns the run's id, and a read of
// what the store holds of the run.
func pageOnLoopback(t *testing.T) (http.Handler, *pages, string, func() stored) {
	t.Helper()
	store := emptyStore(t)
	id := planWaiting(t, store)
	p := &pages{}
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, Page: p.page}.Handler()
	return h, p, id, func() stored { return storedOf(t, store, id) }
}

// postPageOf is a POST /api/runs/<id>/page with no body, sent by the page of
// the viewer on loopbackAddr: its own Host and Origin.
func postPageOf(id string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/page", nil)
	r.Host = loopbackAddr
	r.Header.Set("Origin", "http://"+loopbackAddr)
	return r
}

// --- The guard ---

func TestAPageRequestFromAnotherSiteIsRefusedAndStartsNoPage(t *testing.T) {
	// Scenario: A request from another site starts no page
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: a request to start the page of a waiting review gate with the Origin http://evil.example is answered with another status than 403, reaches Page, or changes the run's row or journal
	h, p, id, now := pageOnLoopback(t)
	before := now()
	r := postPageOf(id)
	r.Header.Set("Origin", "http://evil.example")
	status, raw := answer(serve(h, r))
	if status != http.StatusForbidden || len(p.calls()) != 0 {
		t.Fatalf("a page request with the Origin http://evil.example: status %d and %d calls of Page, want 403 and none: %s", status, len(p.calls()), raw)
	}
	sameStore(t, before, now())
}

func TestAPageRequestFromThePagesOwnOriginStartsThePage(t *testing.T) {
	// Scenario: A request from another site starts no page
	// Fails when: the same request to start the page of a waiting review gate with the page's own Origin, http://127.0.0.1:7420, is not answered with 200, or does not reach Page exactly once
	h, p, id, _ := pageOnLoopback(t)
	status, raw := answer(serve(h, postPageOf(id)))
	if status != http.StatusOK || len(p.calls()) != 1 {
		t.Fatalf("a page request with the page's own Origin: status %d and %d calls of Page, want 200 and one: %s", status, len(p.calls()), raw)
	}
}

func TestAPageRequestWithoutTheTokenIsRefusedAndStartsNoPage(t *testing.T) {
	// Scenario: (requirement) The viewer answers a gate only for the person who started it
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: on the address 100.64.0.1:7420, a request to start the page of a waiting review gate with no token is answered with another status than 401, or reaches Page
	store := emptyStore(t)
	id := planWaiting(t, store)
	p := &pages{}
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken, Page: p.page}.Handler()
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/page", nil)
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(p.calls()) != 0 {
		t.Fatalf("a page request with no token: status %d and %d calls of Page, want 401 and none: %s", status, len(p.calls()), raw)
	}
}

// pageWithToken is a viewer on otherAddr with theToken and a fake Page,
// over a store that holds one run that waits at the review gate plan, and a
// POST /api/runs/<id>/page from the viewer's own Origin with no token.
func pageWithToken(t *testing.T) (http.Handler, *pages, *http.Request, func() stored) {
	t.Helper()
	store := emptyStore(t)
	id := planWaiting(t, store)
	p := &pages{}
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken, Page: p.page}.Handler()
	r := httptest.NewRequest(http.MethodPost, "/api/runs/"+id+"/page", nil)
	r.Host = otherAddr
	r.Header.Set("Origin", "http://"+otherAddr)
	return h, p, r, func() stored { return storedOf(t, store, id) }
}

func TestAPageRequestWithTheTokenInTheHeaderStartsThePage(t *testing.T) {
	// Scenario: (requirement) The viewer answers a gate only for the person who started it
	// Fails when: on the address 100.64.0.1:7420, a request to start the page of a waiting review gate that carries the header Authorization: Bearer <token> is not answered with 200, or does not reach Page exactly once
	h, p, r, _ := pageWithToken(t)
	status, raw := answer(serve(h, bearer(r, theToken)))
	if status != http.StatusOK || len(p.calls()) != 1 {
		t.Fatalf("a page request with the token in the header: status %d and %d calls of Page, want 200 and one: %s", status, len(p.calls()), raw)
	}
}

func TestAPageRequestWithTheTokenOnlyInACookieIsRefusedAndStartsNoPage(t *testing.T) {
	// Scenario: A cookie is no token
	// Fails when: on the address 100.64.0.1:7420, a request to start the page of a waiting review gate that carries the token only in a cookie loom_view, as a form POST of a page on another port of the host sends it, is answered with another status than 401, reaches Page, or changes the run's row or journal
	h, p, r, now := pageWithToken(t)
	before := now()
	r.AddCookie(&http.Cookie{Name: "loom_view", Value: theToken})
	status, raw := answer(serve(h, r))
	if status != http.StatusUnauthorized || len(p.calls()) != 0 {
		t.Fatalf("a page request with the token only in a cookie: status %d and %d calls of Page, want 401 and none: %s", status, len(p.calls()), raw)
	}
	sameStore(t, before, now())
}

// --- The answers ---

func TestAPageRequestOfAWaitingReviewAnswersTheAddressOfThePage(t *testing.T) {
	// Scenario: The page of a waiting review is opened from the viewer
	// Fails when: a page request to a run that waits at a review gate with a page is answered with another status than 200, with another body than the JSON object {"address": <the address that Page answered>}, or hands Page another run than the id of its path
	h, p, id, _ := pageOnLoopback(t)
	status, raw := answer(serve(h, postPageOf(id)))
	if status != http.StatusOK {
		t.Fatalf("a page request: status %d, want 200: %s", status, raw)
	}
	var got map[string]any
	want := map[string]any{"address": pageAddr}
	if err := json.Unmarshal([]byte(raw), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("the reply to the page request is %s, want %v", raw, want)
	}
	if calls := p.calls(); len(calls) != 1 || calls[0].Run != id {
		t.Errorf("Page got the calls %+v, want one for the run %q", calls, id)
	}
}

func TestAPageRequestOfAnUnknownRunIsNotFoundAndStartsNoPage(t *testing.T) {
	// Scenario: (requirement) The viewer opens the review page of a gate: 404 for an unknown run
	// Fails when: a page request to a run id that the store does not hold is answered with another status than 404, or reaches Page
	h, p, _, _ := pageOnLoopback(t)
	status, raw := answer(serve(h, postPageOf("r-nope")))
	if status != http.StatusNotFound || len(p.calls()) != 0 {
		t.Fatalf("a page request to r-nope: status %d and %d calls of Page, want 404 and none: %s", status, len(p.calls()), raw)
	}
}

func TestAPageRequestToAGateWithNoPageIsAConflictAndStartsNoPage(t *testing.T) {
	// Scenario: A gate with no page is refused
	// Fails when: a page request to a run that waits at a choice gate, or at a review gate that names no page, is answered with another status than 409, with a message that does not say that the gate has no page, reaches Page, or changes the run's row or journal
	rows := []struct {
		name string
		run  func(t *testing.T, store *kernel.SQLite) string
	}{
		{"a choice", func(t *testing.T, store *kernel.SQLite) string { return created(t, store, choicePlan).ID }},
		{"a review with no page", func(t *testing.T, store *kernel.SQLite) string {
			r := created(t, store, reviewNoPage)
			deliveredBy(t, store, r.ID, md("plan.md", planText))
			return r.ID
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			store := emptyStore(t)
			id := row.run(t, store)
			if got := storedOf(t, store, id).run; got.State != "plan" || got.Status != "waiting" {
				t.Fatalf("the run is %s at %s, want waiting at plan", got.Status, got.State)
			}
			before := storedOf(t, store, id)
			p := &pages{}
			h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, Page: p.page}.Handler()
			status, raw := answer(serve(h, postPageOf(id)))
			if status != http.StatusConflict || !strings.Contains(raw, "has no page") || len(p.calls()) != 0 {
				t.Fatalf("a page request to %s: status %d with %q and %d calls of Page, want 409 with a message that says the gate has no page, and none",
					row.name, status, strings.TrimSpace(raw), len(p.calls()))
			}
			sameStore(t, before, storedOf(t, store, id))
		})
	}
}

func TestAViewerWithNoPageAnswers501AndStartsNoPage(t *testing.T) {
	// Scenario: A viewer with no way to start a page starts none
	// Fails when: a viewer built with no Page function answers a page request to a run that waits at a review gate with a page with another status than 501, as 200, 404, 405 or a crash on the missing function, or the store changes
	store := emptyStore(t)
	id := planWaiting(t, store)
	before := storedOf(t, store, id)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()
	status, raw := answer(serve(h, postPageOf(id)))
	if status != http.StatusNotImplemented {
		t.Fatalf("a page request to a viewer with no Page: status %d, want 501: %s", status, raw)
	}
	sameStore(t, before, storedOf(t, store, id))
}

func TestAPageThatFailsToStartAnswers500WithItsMessage(t *testing.T) {
	// Scenario: A page that fails to start is a server error
	// Fails when: an error of Page is answered with another status than 500, as 400, 404 or 409, with another text than the error's message, or the run's row or journal changes
	h, p, id, now := pageOnLoopback(t)
	p.fail = errors.New("dagger api call annotate: the page ended before it handed in a result: exit status 1")
	before := now()
	status, raw := answer(serve(h, postPageOf(id)))
	if want := p.fail.Error(); status != http.StatusInternalServerError || strings.TrimSpace(raw) != want {
		t.Fatalf("a page that fails to start: status %d with %q, want 500 with %q", status, strings.TrimSpace(raw), want)
	}
	sameStore(t, before, now())
}
