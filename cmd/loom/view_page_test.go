package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The tests of the Page that loom view gives the viewer, viewPage of
// cmd/loom/view.go (gate-link, slice S4; design.md, Interface sheet, Viewer
// server: the functions of cmd/loom/view.go on a real store with a fake
// page). Each runs loom view as the binary would, sends POST
// /api/runs/{id}/page as the page of the viewer does, and reads the run
// from the store of LOOM_HOME. The run waits at the gate review of
// pageTopology, and the page is the fake page module of fakepage_test.go,
// which records each start in page-calls.jsonl and posts its canned results
// to the kernel's listener.
//
// The viewer listens on localhost:7420, so that the host of the request,
// localhost, is not the 127.0.0.1 on which a page listens and which loom
// open prints: an address on the request's host can only come from the
// request.

// pageViewAddr is the address of loom view in these tests.
const pageViewAddr = "localhost:7420"

// postPage sends POST /api/runs/<id>/page with no body to loom view on
// pageViewAddr, with the Origin given, and returns the status and the body
// of the answer.
func postPage(t *testing.T, id, origin string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "http://"+pageViewAddr+"/api/runs/"+id+"/page", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", origin)
	client := http.Client{Timeout: time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /api/runs/%s/page: %v", id, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// openedPage sends a page request from the viewer's own page, which must be
// answered with 200 and {"address": ...}, and returns the address.
func openedPage(t *testing.T, id string) string {
	t.Helper()
	status, raw := postPage(t, id, "http://"+pageViewAddr)
	if status != http.StatusOK {
		t.Fatalf("POST /api/runs/%s/page: status %d, want 200: %s", id, status, raw)
	}
	var got struct {
		Address string `json:"address"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil || got.Address == "" {
		t.Fatalf("the reply to the page request is %s, want {\"address\": \"<host>:<port>\"}", raw)
	}
	return got.Address
}

// eventually waits up to the time given for cond, and fails the test with
// what when it does not hold by then.
func eventually(t *testing.T, within time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("%s: not within %s", what, within)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// viewUntilStopped runs loom view with args, and returns once it has printed
// its first line. The function it returns stops loom view as an interrupt
// does, and returns when loom view has ended. The test's end stops it too.
func viewUntilStopped(t *testing.T, args ...string) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	out := &syncBuffer{}
	finished := make(chan struct{})
	var runErr error
	go func() {
		defer close(finished)
		defer func() {
			if p := recover(); p != nil {
				runErr = fmt.Errorf("panic: %v", p)
			}
		}()
		runErr = run(ctx, append([]string{"view"}, args...), out)
	}()
	stop := func() {
		cancel()
		select {
		case <-finished:
		case <-time.After(30 * time.Second):
			t.Fatal("loom view did not end within 30 seconds of the interrupt")
		}
	}
	t.Cleanup(cancel)
	deadline := time.After(10 * time.Second)
	for !strings.Contains(out.String(), "\n") {
		select {
		case <-finished:
			t.Fatalf("loom view ended before it printed its URL: %v\n%s", runErr, out.String())
		case <-deadline:
			t.Fatalf("loom view printed no line in 10 seconds: %q", out.String())
		case <-time.After(20 * time.Millisecond):
		}
	}
	return stop
}

func TestViewOpensThePageOfAWaitingReviewOnTheRequestsHost(t *testing.T) {
	// Scenario: The page of a waiting review is opened from the viewer
	// Fails when: a page request through loom view on localhost:7420 to a run that waits at a review gate with a page is not answered with 200 and the address localhost:<the port of the page>, starts no page or more than one, the page's result approve does not move the run on, the run gets no loom.gate.answer entry, more than one, or one with other attrs than exactly the answer approve and the method annotate, or the page's address still answers after its result is saved
	w := newPageWorld(t, pageGate, posts(result("approve", "")))
	startView(t, "--addr", pageViewAddr)
	addr := openedPage(t, w.run)
	call := w.onlyCall(t)
	if want := "localhost:" + call.HostPort(); addr != want {
		t.Errorf("the page request answered the address %q, want %q: the host of the request and the port of the page", addr, want)
	}

	eventually(t, 30*time.Second, "the run moves on after the page's result approve", func() bool {
		return recorded(t, w.run).Status != "waiting"
	})
	want := []any{map[string]any{"answer": "approve", "method": "annotate"}}
	if got := gateAnswerAttrs(t, w.run); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entries have the attrs %v, want %v", got, want)
	}
	if got := recorded(t, w.run); got.Status != "ready" || got.State != "publish" {
		t.Errorf("the run is %s at %s after approve, want ready at publish", got.Status, got.State)
	}
	eventually(t, 10*time.Second, "the page's address "+addr+" no longer answers after its result is saved", func() bool {
		return !answers(addr)
	})
}

func TestViewGivesTheOpenPageToASecondPageRequest(t *testing.T) {
	// Scenario: A second page request gives the open page
	// Fails when: a second page request through loom view for a run whose page is open, and has handed in no result, is not answered with 200 and the same address as the first, or starts a second page
	w := newPageWorld(t, pageGate, posts())
	startView(t, "--addr", pageViewAddr)
	first := openedPage(t, w.run)
	second := openedPage(t, w.run)
	if second != first {
		t.Errorf("the second page request answered the address %q, want the address of the open page %q", second, first)
	}
	if calls := w.calls(t); len(calls) != 1 {
		t.Errorf("two page requests started the page %d times, want once: %+v", len(calls), calls)
	}
}

func TestViewPageThatHandsInNoDecisionStoresNothing(t *testing.T) {
	// Scenario: A page that hands in no decision stores nothing
	// Fails when: after the page that loom view opened hands in the result none, the page's address still answers, or the run does not still wait at the gate review with the same row and journal
	w := newPageWorld(t, pageGate, posts(result("none", "")))
	before := recorded(t, w.run)
	startView(t, "--addr", pageViewAddr)
	addr := openedPage(t, w.run)
	eventually(t, 10*time.Second, "the page's address "+addr+" no longer answers after the result none", func() bool {
		return !answers(addr)
	})
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("a page with no decision changed the run:\nbefore %+v\nafter  %+v", before, got)
	}
	w.stillWaits(t)
}

func TestViewPageRequestToAChoiceIsRefusedAndStartsNoPage(t *testing.T) {
	// Scenario: A gate with no page is refused
	// Fails when: a page request through loom view to a run that waits at a choice gate is answered with another status than 409, with a message that does not say that the gate has no page, starts a page, or changes the run
	w := newPageWorld(t, "", posts(result("approve", "")))
	before := recorded(t, w.run)
	startView(t, "--addr", pageViewAddr)
	status, raw := postPage(t, w.run, "http://"+pageViewAddr)
	if status != http.StatusConflict || !strings.Contains(raw, "has no page") {
		t.Fatalf("a page request to a choice: status %d with %q, want 409 with a message that says the gate has no page", status, strings.TrimSpace(raw))
	}
	w.noPageStarted(t)
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("a refused page request changed the run:\nbefore %+v\nafter  %+v", before, got)
	}
}

func TestViewPageRequestFromAnotherSiteStartsNoPage(t *testing.T) {
	// Scenario: A request from another site starts no page
	// Guard: the guard of every route refuses it already; it holds before the route exists.
	// Fails when: a page request through loom view to a run that waits at a review gate with a page, with the Origin http://evil.example, is answered with another status than 403, starts the page, or changes the run
	w := newPageWorld(t, pageGate, posts(result("approve", "")))
	before := recorded(t, w.run)
	startView(t, "--addr", pageViewAddr)
	status, raw := postPage(t, w.run, "http://evil.example")
	if status != http.StatusForbidden {
		t.Fatalf("a page request with the Origin http://evil.example: status %d, want 403: %s", status, raw)
	}
	w.noPageStarted(t)
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("a refused page request changed the run:\nbefore %+v\nafter  %+v", before, got)
	}
}

func TestViewPageThatFailsToStartIsAServerError(t *testing.T) {
	// Scenario: A page that fails to start is a server error
	// Fails when: a page request through loom view, whose page ends before its port answers because its page.json is no JSON, is answered with another status than 500, with a message that does not hold what the page printed (fake page: page.json), or changes the run's row or journal
	w := newPageWorld(t, pageGate, `"no JSON list"]`)
	before := recorded(t, w.run)
	startView(t, "--addr", pageViewAddr)
	status, raw := postPage(t, w.run, "http://"+pageViewAddr)
	if status != http.StatusInternalServerError || !strings.Contains(raw, "fake page: page.json") {
		t.Fatalf("a page that fails to start: status %d with %q, want 500 with the error's message, which holds what the page printed", status, strings.TrimSpace(raw))
	}
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("a page that failed to start changed the run:\nbefore %+v\nafter  %+v", before, got)
	}
	w.stillWaits(t)
}

func TestViewStopsTheOpenPageWhenItStops(t *testing.T) {
	// Scenario: A page that the viewer opened ends with the viewer
	// Fails when: after loom view stops while the page it opened has handed in no result, the page's address still answers, the run does not still wait at the gate review, or loom feedback list shows a new record
	w := newPageWorld(t, pageGate, posts())
	list := loom(t, "feedback", "list", w.run)
	stop := viewUntilStopped(t, "--addr", pageViewAddr)
	addr := openedPage(t, w.run)
	if !answers(addr) {
		t.Fatalf("the page's address %s does not answer while loom view runs", addr)
	}
	stop()
	eventually(t, 5*time.Second, "the page's address "+addr+" no longer answers after loom view stopped", func() bool {
		return !answers(addr)
	})
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != list {
		t.Errorf("loom view's stop changed the list:\nbefore:\n%s\nafter:\n%s", list, after)
	}
}

// --- A page for another gate replaces the open page ---

// twoReviewsTopology writes report.md and notes.md, then waits at the review
// review, which shows report.md, and on approve at the review check, which
// shows notes.md. Both have the page of the fake page module.
var twoReviewsTopology = `{
  "schema": "loom.workflow/v1",
  "name": "two-reviews",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "max_visits": 3, "on": {"done": "review"}},
    "review": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "check", "revise": "write"},
      ` + reviewGateFor("./modules/fakepage", "report.md") + `},
    "check": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "publish", "revise": "write"},
      ` + reviewGateFor("./modules/fakepage", "notes.md") + `},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  },
  "feedback": {
    "scopes": {"style": "How the report is written and laid out."},
    "artifacts": {"report.md": {}, "notes.md": {}}
  }
}`

func TestViewReplacesTheOpenPageWithThePageOfANewGate(t *testing.T) {
	// Scenario: A page for a new gate replaces the open page
	// Guard: viewPages.Open replaces a page of a gate that no longer waits since S4; the owner kept it at verify (F207).
	// Fails when: after a page of the review gate review is open and the run, answered approve from the command line, now waits at the review gate check, a page request through loom view is not answered with 200 and the address localhost:<the port of a second page>, the second page does not show notes.md, or the first page's address still answers
	w := servedPageWorld(t, twoReviewsTopology, posts())
	w.stillWaits(t)
	startView(t, "--addr", pageViewAddr)
	first := openedPage(t, w.run)
	loom(t, "answer", w.run, "approve")
	if got := recorded(t, w.run); got.Status != "waiting" || got.State != "check" {
		t.Fatalf("the run is %s at %s after approve, want waiting at check", got.Status, got.State)
	}
	second := openedPage(t, w.run)
	call := w.nthCall(t, 2)
	if call.Name != "notes.md" {
		t.Errorf("the second page shows %q, want notes.md, the artifact of the gate check", call.Name)
	}
	if want := "localhost:" + call.HostPort(); second != want {
		t.Errorf("the page request at check answered the address %q, want %q: the port of the new page", second, want)
	}
	eventually(t, 10*time.Second, "the first page's address "+first+" no longer answers once the page of check is open", func() bool {
		return !answers(first)
	})
}

// --- The viewer keeps the error of a page ---

// gateStep is the last step of the run document, with the keys that the
// tests of the page error read.
type gateStep struct {
	ID        string  `json:"id"`
	Status    string  `json:"status"`
	PageError *string `json:"page_error"`
}

// waitingGateDoc gets the run document of the run from loom view on
// pageViewAddr, and returns its last step.
func waitingGateDoc(t *testing.T, id string) (gateStep, string) {
	t.Helper()
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("http://" + pageViewAddr + "/api/runs/" + id)
	if err != nil {
		t.Fatalf("GET /api/runs/%s: %v", id, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs/%s: status %d: %s", id, resp.StatusCode, raw)
	}
	var d struct {
		Steps []gateStep `json:"steps"`
	}
	if err := json.Unmarshal(raw, &d); err != nil || len(d.Steps) == 0 {
		t.Fatalf("the run document %s: %v", raw, err)
	}
	return d.Steps[len(d.Steps)-1], string(raw)
}

// pageErrorHolds waits until the waiting gate review of the run document has
// a page_error that holds each part, and fails the test when it does not
// within 15 seconds.
func pageErrorHolds(t *testing.T, id string, parts ...string) {
	t.Helper()
	eventually(t, 15*time.Second, "the waiting gate review gets a page_error that holds "+strings.Join(parts, ", "), func() bool {
		gate, _ := waitingGateDoc(t, id)
		if gate.ID != "review" || gate.Status != "waiting" || gate.PageError == nil {
			return false
		}
		for _, p := range parts {
			if !strings.Contains(*gate.PageError, p) {
				return false
			}
		}
		return true
	})
}

// failingPage makes the fake page of the world end on its own with the
// status 4 once it has started, and send no result.
func (w pageWorld) failingPage(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(w.page, "page.json"), []byte(`{"posts": [], "exit": 4}`), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestViewShowsAResultThatCannotBeSavedOnTheRunPage(t *testing.T) {
	// Scenario: A result that cannot be saved is shown on the run page
	// Fails when: after the page that loom view opened hands in a feedback whose comment repeats f-999, a record that the store does not hold, so that AnswerGate refuses it, the run document does not give the waiting gate review a page_error that names f-999, the run's row or journal changes, or the page's address still answers
	w := newPageWorld(t, pageGate, posts(result("feedback", "one remark",
		repairComment("report.md", "gamma three", "again", "f-999"))))
	before := recorded(t, w.run)
	startView(t, "--addr", pageViewAddr)
	addr := openedPage(t, w.run)
	pageErrorHolds(t, w.run, "f-999")
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("a result that cannot be saved changed the run:\nbefore %+v\nafter  %+v", before, got)
	}
	w.stillWaits(t)
	eventually(t, 10*time.Second, "the page's address "+addr+" no longer answers after its result was refused", func() bool {
		return !answers(addr)
	})
}

func TestViewShowsAPageThatFailsOnTheRunPage(t *testing.T) {
	// Scenario: A page that fails is shown on the run page
	// Fails when: after the page that loom view opened ends on its own before it hands in a result, the run document does not give the waiting gate review a page_error that says the page ended before it handed in a result, or the run's row or journal changes
	w := newPageWorld(t, pageGate, posts())
	w.failingPage(t)
	before := recorded(t, w.run)
	startView(t, "--addr", pageViewAddr)
	openedPage(t, w.run)
	pageErrorHolds(t, w.run, "ended before it handed in a result")
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("a page that fails changed the run:\nbefore %+v\nafter  %+v", before, got)
	}
	w.stillWaits(t)
}

func TestViewClearsThePageErrorWhenANewPageOfTheRunOpens(t *testing.T) {
	// Scenario: A page that fails is shown on the run page
	// Fails when: the page_error of the waiting gate review, kept after its page failed, is still in the run document once a new page of the run has opened through a second page request, or the second request does not start a second page
	w := newPageWorld(t, pageGate, posts())
	w.failingPage(t)
	startView(t, "--addr", pageViewAddr)
	openedPage(t, w.run)
	pageErrorHolds(t, w.run, "ended before it handed in a result")
	w.nextPosts(t, posts())
	openedPage(t, w.run)
	w.nthCall(t, 2)
	if gate, raw := waitingGateDoc(t, w.run); gate.PageError != nil {
		t.Errorf("the waiting gate keeps the page_error %q after a new page opened: %s", *gate.PageError, raw)
	}
}

func TestViewClearsThePageErrorWhenTheRunWaitsAtALaterGate(t *testing.T) {
	// Scenario: A page error ends when the run leaves its gate
	// Fails when: after the page of the waiting review gate review failed and the run, answered approve from the command line, now waits at the later review gate check, the run document gives the gate check a page_error
	w := servedPageWorld(t, twoReviewsTopology, posts())
	w.stillWaits(t)
	w.failingPage(t)
	startView(t, "--addr", pageViewAddr)
	openedPage(t, w.run)
	pageErrorHolds(t, w.run, "ended before it handed in a result")
	loom(t, "answer", w.run, "approve")
	if got := recorded(t, w.run); got.Status != "waiting" || got.State != "check" {
		t.Fatalf("the run is %s at %s after approve, want waiting at check", got.Status, got.State)
	}
	gate, raw := waitingGateDoc(t, w.run)
	if gate.ID != "check" || gate.Status != "waiting" {
		t.Fatalf("the last step is %+v, want the gate check waiting: %s", gate, raw)
	}
	if gate.PageError != nil {
		t.Errorf("the later gate check has the page_error %q of the failed page of the gate review: %s", *gate.PageError, raw)
	}
}

func TestViewClearsThePageErrorWhenTheRunComesBackToTheSameGate(t *testing.T) {
	// Scenario: A page error ends when the run leaves its gate
	// Fails when: after the page of the waiting review gate review failed and the run, answered revise from the command line, ran the step write again and waits at the gate review once more, the run document gives the gate review the page_error of the page of its earlier wait
	w := newPageWorld(t, pageGate, posts())
	w.failingPage(t)
	startView(t, "--addr", pageViewAddr)
	openedPage(t, w.run)
	pageErrorHolds(t, w.run, "ended before it handed in a result")
	loom(t, "answer", w.run, "revise")
	loom(t, "serve", "--drain")
	if got := recorded(t, w.run); got.Status != "waiting" || got.State != "review" {
		t.Fatalf("the run is %s at %s after revise and a drain, want waiting at review", got.Status, got.State)
	}
	gate, raw := waitingGateDoc(t, w.run)
	if gate.ID != "review" || gate.Status != "waiting" {
		t.Fatalf("the last step is %+v, want the gate review waiting: %s", gate, raw)
	}
	if gate.PageError != nil {
		t.Errorf("the gate review, waiting again after revise, has the page_error %q of the page of its earlier wait: %s", *gate.PageError, raw)
	}
}

func TestViewShowsThePageErrorOfTheLaterGatesOwnPage(t *testing.T) {
	// Scenario: A page error ends when the run leaves its gate
	// Guard: the other side of the edge; the error of a page of the gate that waits now is shown since fix round 1 (F256, F257).
	// Fails when: after the page of the gate review failed and the run, answered approve from the command line, waits at the later gate check, whose own page then fails, the run document does not give the gate check a page_error that says its page ended before it handed in a result
	w := servedPageWorld(t, twoReviewsTopology, posts())
	w.stillWaits(t)
	w.failingPage(t)
	startView(t, "--addr", pageViewAddr)
	openedPage(t, w.run)
	pageErrorHolds(t, w.run, "ended before it handed in a result")
	loom(t, "answer", w.run, "approve")
	openedPage(t, w.run)
	if call := w.nthCall(t, 2); call.Name != "notes.md" {
		t.Fatalf("the second page shows %q, want notes.md, the artifact of the gate check", call.Name)
	}
	eventually(t, 15*time.Second, "the waiting gate check gets a page_error that says its page ended before it handed in a result", func() bool {
		gate, _ := waitingGateDoc(t, w.run)
		return gate.ID == "check" && gate.Status == "waiting" && gate.PageError != nil &&
			strings.Contains(*gate.PageError, "ended before it handed in a result")
	})
}

// --- The viewer stops a page whose gate no longer waits ---

func TestViewStopsThePageWhenItsGateIsAnsweredAnotherWay(t *testing.T) {
	// Scenario: A page stops when its gate is answered another way
	// Guard: viewPages.watch stops a page whose gate no longer waits since S4; the owner kept it at verify (F269).
	// Fails when: after the page that loom view opened for the gate review is open and a person answers the gate approve with loom answer, the page's address still answers after 5 seconds, or the journal holds another answer entry than the one of the command line, approve with the method command
	w := newPageWorld(t, pageGate, posts())
	startView(t, "--addr", pageViewAddr)
	addr := openedPage(t, w.run)
	if !answers(addr) {
		t.Fatalf("the page's address %s does not answer while its gate waits", addr)
	}
	loom(t, "answer", w.run, "approve")
	eventually(t, 5*time.Second, "the page's address "+addr+" no longer answers after the gate was answered with loom answer", func() bool {
		return !answers(addr)
	})
	want := []any{map[string]any{"answer": "approve", "method": "command"}}
	if got := gateAnswerAttrs(t, w.run); !reflect.DeepEqual(got, want) {
		t.Errorf("the answer entries have the attrs %v, want only the answer of the command line %v", got, want)
	}
}

func TestViewStopsThePageWhenItsRunIsAbandoned(t *testing.T) {
	// Scenario: A page stops when its run is abandoned
	// Guard: viewPages.watch stops a page whose run no longer waits since S4; the owner kept it at verify (F269).
	// Fails when: after the page that loom view opened for the gate review is open and the run is abandoned with loom abandon, the page's address still answers after 5 seconds
	w := newPageWorld(t, pageGate, posts())
	startView(t, "--addr", pageViewAddr)
	addr := openedPage(t, w.run)
	if !answers(addr) {
		t.Fatalf("the page's address %s does not answer while its gate waits", addr)
	}
	loom(t, "abandon", w.run, "--reason", "wrong question")
	eventually(t, 5*time.Second, "the page's address "+addr+" no longer answers after the run was abandoned", func() bool {
		return !answers(addr)
	})
}
