package view_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of the page error in the run document (gate-link, fix round 1
// after verify, findings F256 and F257; run-viewer, "The viewer keeps the
// error of a page"). The real pages of the viewer live in package main, so
// these tests give the server a PageError that answers the error that the
// test set for a run: it stands for the pages that keep the error.
// cmd/loom/view_page_test.go proves the pages that loom view gives the
// server.

// saveFailed is the error of a page result that the store refused.
const saveFailed = `the page of run: the result is not saved: record 1: repeats "f-999" names no stored record`

// pageErrors is the PageError that the tests give the server: the error of
// each run, which the test sets and clears.
type pageErrors struct {
	mu  sync.Mutex
	err map[string]string
}

func (p *pageErrors) set(run, text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err == nil {
		p.err = map[string]string{}
	}
	p.err[run] = text
}

func (p *pageErrors) pageError(run string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err[run]
}

// errorStep is a step of the run document, with the keys that these tests
// read.
type errorStep struct {
	ID        string  `json:"id"`
	Status    string  `json:"status"`
	PageError *string `json:"page_error"`
}

// errorStepsOf reads the steps of a run document.
func errorStepsOf(t *testing.T, raw []byte) []errorStep {
	t.Helper()
	var d struct {
		Steps []errorStep `json:"steps"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("the run document %s: %v", raw, err)
	}
	return d.Steps
}

// waitingGateOf returns the last step of the document, which must be the
// gate plan, waiting.
func waitingGateOf(t *testing.T, raw []byte) errorStep {
	t.Helper()
	steps := errorStepsOf(t, raw)
	if len(steps) == 0 {
		t.Fatalf("the run document holds no step: %s", raw)
	}
	last := steps[len(steps)-1]
	if last.ID != "plan" || last.Status != "waiting" {
		t.Fatalf("the last step is %+v, want the gate plan waiting: %s", last, raw)
	}
	return last
}

func TestTheRunDocumentGivesTheWaitingGateItsPageError(t *testing.T) {
	// Scenario: A result that cannot be saved is shown on the run page
	// Fails when: GET /api/runs/{id} of a run that waits at the review gate plan, while PageError answers an error for the run, does not give the waiting gate plan a page_error with that text, or gives a page_error to a step that does not wait, such as scope
	store := emptyStore(t)
	id := planWaiting(t, store)
	p := &pageErrors{}
	p.set(id, saveFailed)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, PageError: p.pageError}.Handler()
	_, raw := runDoc(t, h, id)
	steps := errorStepsOf(t, raw)
	gate := waitingGateOf(t, raw)
	if gate.PageError == nil || *gate.PageError != saveFailed {
		t.Errorf("the waiting gate plan has the page_error %v, want %q: %s", gate.PageError, saveFailed, raw)
	}
	for _, s := range steps[:len(steps)-1] {
		if s.PageError != nil {
			t.Errorf("the step %s, which does not wait, has the page_error %q: %s", s.ID, *s.PageError, raw)
		}
	}
}

func TestTheRunDocumentGivesNoPageErrorWhenThereIsNone(t *testing.T) {
	// Scenario: A page that fails is shown on the run page
	// Guard: the run document gives no page_error before the field exists; it is the other side of the rule.
	// Fails when: GET /api/runs/{id} of a run that waits at the review gate plan gives the gate a page_error while PageError answers "" for the run, or while the viewer has no PageError
	store := emptyStore(t)
	id := planWaiting(t, store)
	rows := []struct {
		name string
		srv  view.Server
	}{
		{"PageError answers nothing", view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, PageError: (&pageErrors{}).pageError}},
		{"no PageError", view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			_, raw := runDoc(t, row.srv.Handler(), id)
			if gate := waitingGateOf(t, raw); gate.PageError != nil {
				t.Errorf("the waiting gate plan has the page_error %q, want none: %s", *gate.PageError, raw)
			}
		})
	}
}

func TestThePageErrorOfOneRunIsNotGivenToAnother(t *testing.T) {
	// Scenario: A page that fails is shown on the run page
	// Fails when: of two runs that wait at the review gate plan, the one for which PageError answers an error does not get it as the page_error of its gate, or the other run, for which PageError answers "", gets a page_error, as when the server asks PageError for another run than the one of the document
	store := emptyStore(t)
	failed := planWaiting(t, store)
	other := planWaiting(t, store)
	p := &pageErrors{}
	p.set(failed, "dagger api call page: the page ended before it handed in a result: exit status 4")
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, PageError: p.pageError}.Handler()
	_, raw := runDoc(t, h, failed)
	if gate := waitingGateOf(t, raw); gate.PageError == nil || !strings.Contains(*gate.PageError, "ended before it handed in a result") {
		t.Errorf("the waiting gate of the run whose page failed has the page_error %v, want the error of its page: %s", gate.PageError, raw)
	}
	_, raw = runDoc(t, h, other)
	if gate := waitingGateOf(t, raw); gate.PageError != nil {
		t.Errorf("the waiting gate of the other run has the page_error %q, want none: %s", *gate.PageError, raw)
	}
}

func TestAPageErrorGoesToNoStepOfARunThatWaitsAtNoGate(t *testing.T) {
	// Scenario: A result that cannot be saved is shown on the run page
	// Guard: no step gets a page_error before the field exists; it is the edge of "to the waiting gate".
	// Fails when: GET /api/runs/{id} of a run that was answered at plan and is ready at write gives any step a page_error, while PageError still answers an error for the run
	store := emptyStore(t)
	id := planWaiting(t, store)
	if _, err := store.AnswerGate(id, kernel.GateAnswer{Method: kernel.MethodCommand, Answer: "approve"}); err != nil {
		t.Fatal(err)
	}
	p := &pageErrors{}
	p.set(id, saveFailed)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr, PageError: p.pageError}.Handler()
	_, raw := runDoc(t, h, id)
	for _, s := range errorStepsOf(t, raw) {
		if s.PageError != nil {
			t.Errorf("the step %s of a run that waits at no gate has the page_error %q: %s", s.ID, *s.PageError, raw)
		}
	}
}

// liveErrorViewer starts a viewer with the PageError of p on a real
// listener, as liveViewer does, and returns its URL.
func liveErrorViewer(t *testing.T, store *kernel.SQLite, p *pageErrors) string {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = view.Server{Store: store, Workflows: t.TempDir(), Addr: srv.Listener.Addr().String(), PageError: p.pageError}.Handler()
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL
}

// gateErrorOf reads the page_error of the last step of the document of a
// doc event, and whether it has one.
func gateErrorOf(t *testing.T, data string) (string, bool) {
	t.Helper()
	steps := errorStepsOf(t, []byte(data))
	if len(steps) == 0 || steps[len(steps)-1].PageError == nil {
		return "", false
	}
	return *steps[len(steps)-1].PageError, true
}

func TestTheStreamSendsTheDocumentAgainWhenAPageErrorComes(t *testing.T) {
	// Scenario: A page that fails is shown on the run page
	// Fails when: after the stream of a run that waits at the review gate plan sent its doc with no page_error, PageError starts to answer an error for the run, and no doc event whose waiting gate has that page_error comes within a second, as when the stream sends a doc only when the journal or the run's row changes
	store := emptyStore(t)
	id := planWaiting(t, store)
	p := &pageErrors{}
	s := openStream(t, liveErrorViewer(t, store, p), id)
	ev, ok, closed := s.next(time.Now().Add(within))
	if !ok || ev.name != "doc" {
		s.missed(t, "first doc event", closed, nil)
	}
	if text, has := gateErrorOf(t, ev.data); has {
		t.Fatalf("the first doc gives the gate the page_error %q, want none", text)
	}
	time.Sleep(settle)
	p.set(id, saveFailed)
	s.gateErrorUntil(t, "doc event whose gate has the page_error", func(text string, has bool) bool { return has && text == saveFailed })
}

// gateErrorUntil reads events until a doc event whose last step's
// page_error makes want true, and fails the test when none comes within a
// second.
func (s *stream) gateErrorUntil(t *testing.T, what string, want func(text string, has bool) bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	var seen []string
	for {
		ev, ok, closed := s.next(deadline)
		if !ok {
			s.missed(t, what, closed, seen)
		}
		seen = append(seen, ev.name)
		if ev.name != "doc" {
			continue
		}
		if text, has := gateErrorOf(t, ev.data); want(text, has) {
			return
		}
	}
}

func TestTheStreamSendsTheDocumentAgainWhenThePageErrorIsCleared(t *testing.T) {
	// Scenario: A result that cannot be saved is shown on the run page
	// Fails when: the first doc of the stream of a run that waits at the review gate plan, while PageError answers an error for the run, does not give the gate that page_error; or after PageError answers "" again, as when a new page of the run opens, no doc event whose gate has no page_error comes within a second
	store := emptyStore(t)
	id := planWaiting(t, store)
	p := &pageErrors{}
	p.set(id, saveFailed)
	s := openStream(t, liveErrorViewer(t, store, p), id)
	ev, ok, closed := s.next(time.Now().Add(within))
	if !ok || ev.name != "doc" {
		s.missed(t, "first doc event", closed, nil)
	}
	if text, has := gateErrorOf(t, ev.data); !has || text != saveFailed {
		t.Fatalf("the first doc gives the gate the page_error %q (%v), want %q", text, has, saveFailed)
	}
	time.Sleep(settle)
	p.set(id, "")
	s.gateErrorUntil(t, "doc event whose gate has no page_error", func(_ string, has bool) bool { return !has })
}
