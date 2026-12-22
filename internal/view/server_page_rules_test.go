package view_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The viewer server tests of the three rules of the page that sit in Go
// (run-actions, fix round after verify, findings F12, F13 and F14; design.md,
// Interface sheet, Viewer server; docs/test-strategy.md): run.abandonable,
// the value of each item of run.input.memory, and the running of each step
// visit, in the run document of GET /api/runs/{id}, of a replay with
// ?at=<seq> and of the stream. The store is filled through the kernel's
// store, as the other viewer server tests fill it.

// rulesDoc is the view document as JSON, with the keys of the three rules.
// A pointer is nil when its key is left out of the document: the interface
// sheet says the document holds each key, so a key left out fails.
type rulesDoc struct {
	Run struct {
		ID          string `json:"id"`
		Status      string `json:"status"`
		Abandonable *bool  `json:"abandonable"`
		Input       struct {
			Memory []struct {
				Name  string  `json:"name"`
				Value *string `json:"value"`
			} `json:"memory"`
		} `json:"input"`
	} `json:"run"`
	Steps []struct {
		ID      string `json:"id"`
		Running *bool  `json:"running"`
	} `json:"steps"`
}

// readRules reads a view document from its JSON.
func readRules(t *testing.T, raw []byte) rulesDoc {
	t.Helper()
	var d rulesDoc
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	return d
}

// rulesOf gets the view document at path from the viewer, and fails unless
// it answers 200.
func rulesOf(t *testing.T, h http.Handler, path string) (rulesDoc, []byte) {
	t.Helper()
	status, raw := fetch(t, h, path)
	if status != http.StatusOK {
		t.Fatalf("GET %s: status %d, %s", path, status, raw)
	}
	return readRules(t, raw), raw
}

// abandonableOf gives run.abandonable of the document as "true", "false" or
// "left out".
func abandonableOf(d rulesDoc) string {
	if d.Run.Abandonable == nil {
		return "left out"
	}
	return fmt.Sprint(*d.Run.Abandonable)
}

// visit is one step visit as the test wants it: its step id and its
// running, "true" or "false".
type visit struct {
	id      string
	running string
}

// visitsOf gives each step visit of the document with its running as
// "true", "false" or "left out", in order.
func visitsOf(d rulesDoc) []visit {
	out := []visit{}
	for _, s := range d.Steps {
		r := "left out"
		if s.Running != nil {
			r = fmt.Sprint(*s.Running)
		}
		out = append(out, visit{s.ID, r})
	}
	return out
}

// mustShowVisits checks that the document holds the step visits want, in
// order, each with its running.
func mustShowVisits(t *testing.T, d rulesDoc, raw []byte, want []visit) {
	t.Helper()
	got := visitsOf(d)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the step visits with their running are %v, want %v: %s", got, want, raw)
	}
}

// fresh reads the run's row as it is now, so that a test can begin its next
// step.
func fresh(t *testing.T, store *kernel.SQLite, id string) kernel.Run {
	t.Helper()
	r, ok, err := store.Get(id)
	if err != nil || !ok {
		t.Fatalf("the store does not give the run %s: %v", id, err)
	}
	return r
}

// --- run.abandonable (F12) ---

func TestTheRunDocumentSaysAReadyARunningAndAWaitingRunCanBeAbandoned(t *testing.T) {
	// Scenario: The run document says whether a run can be abandoned
	// Fails when: GET /api/runs/{id} of a ready, a running or a waiting run leaves out run.abandonable or gives it false, as when the rule stays in the page and the document holds no such key
	rows := map[string]func(t *testing.T, store *kernel.SQLite) kernel.Run{
		"ready": func(t *testing.T, store *kernel.SQLite) kernel.Run { return created(t, store, oneStep) },
		"running": func(t *testing.T, store *kernel.SQLite) kernel.Run {
			r := created(t, store, oneStep)
			begun(t, store, r)
			return r
		},
		"waiting": func(t *testing.T, store *kernel.SQLite) kernel.Run { return created(t, store, gateFirst) },
	}
	for status, build := range rows {
		t.Run(status, func(t *testing.T) {
			store := emptyStore(t)
			r := build(t, store)
			d, raw := rulesOf(t, viewer(t, store), "/api/runs/"+r.ID)
			if d.Run.Status != status {
				t.Fatalf("the test needs a %s run, the document gives %q: %s", status, d.Run.Status, raw)
			}
			if got := abandonableOf(d); got != "true" {
				t.Errorf("run.abandonable of a %s run is %s, want true: %s", status, got, raw)
			}
		})
	}
}

func TestTheRunDocumentSaysAStoppingRunCannotBeAbandoned(t *testing.T) {
	// Scenario: The run document says whether a run can be abandoned
	// Fails when: GET /api/runs/{id} of a running run that got a stop request leaves out run.abandonable or gives it true, as when every run that has not ended counts as one that can be abandoned
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	d, raw := rulesOf(t, viewer(t, store), "/api/runs/"+r.ID)
	if d.Run.Status != "stopping" {
		t.Fatalf("the test needs a stopping run, the document gives %q: %s", d.Run.Status, raw)
	}
	if got := abandonableOf(d); got != "false" {
		t.Errorf("run.abandonable of a stopping run is %s, want false: %s", got, raw)
	}
}

func TestTheRunDocumentSaysADeliveredAndAnAbandonedRunCannotBeAbandoned(t *testing.T) {
	// Scenario: The run document says whether a run can be abandoned
	// Fails when: GET /api/runs/{id} of a delivered run, or of a waiting run that loom abandon ended, leaves out run.abandonable or gives it true, as when an ended run still counts as one that can be abandoned
	rows := map[string]func(t *testing.T, store *kernel.SQLite) kernel.Run{
		"delivered": func(t *testing.T, store *kernel.SQLite) kernel.Run {
			r := created(t, store, oneStep)
			begun(t, store, r)
			finished(t, store, r, kernel.Done)
			return r
		},
		"abandoned": func(t *testing.T, store *kernel.SQLite) kernel.Run {
			r := created(t, store, gateFirst)
			abandonedBy(t, store, r.ID, kernel.ByCLI, noLongerNeeded)
			return r
		},
	}
	for status, build := range rows {
		t.Run(status, func(t *testing.T) {
			store := emptyStore(t)
			r := build(t, store)
			d, raw := rulesOf(t, viewer(t, store), "/api/runs/"+r.ID)
			if d.Run.Status != status {
				t.Fatalf("the test needs a %s run, the document gives %q: %s", status, d.Run.Status, raw)
			}
			if got := abandonableOf(d); got != "false" {
				t.Errorf("run.abandonable of a %s run is %s, want false: %s", status, got, raw)
			}
		})
	}
}

// --- The value of each memory (F13) ---

// twoMemoryFlow is the workflow of a folder whose one agent step, scope, is
// its entry, and which declares the memory notes and the memory refs.
const twoMemoryFlow = `{
  "schema": "loom.workflow/v1",
  "name": "two-memory",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  },
  "memory": {
    "notes": {"description": "Notes that a person keeps."},
    "refs": {"description": "References that a person keeps."}
  }
}`

// notesAndRefs binds the memory notes to revision 2 of team-notes, and the
// memory refs to team-refs, which holds no revision yet (revision 0).
var notesAndRefs = map[string]kernel.BoundMemory{
	"notes": {Artifact: "team-notes", Revision: 2, Digest: notesDigest},
	"refs":  {Artifact: "team-refs"},
}

// twoMemoryRun is a store with one run of the folder two-memory right under
// root, the folder of LOOM_WORKFLOWS, started with againInput and
// notesAndRefs. The run is ready at scope.
func twoMemoryRun(t *testing.T) (*kernel.SQLite, string, kernel.Run) {
	t.Helper()
	root := t.TempDir()
	dir := workflowFolder(t, root, "two-memory", twoMemoryFlow, "scope")
	store := emptyStore(t)
	return store, root, startedFrom(t, store, dir, againInput, notesAndRefs)
}

// memoryValues gives the value of each item of run.input.memory by its
// name, or "left out".
func memoryValues(d rulesDoc) map[string]string {
	out := map[string]string{}
	for _, m := range d.Run.Input.Memory {
		v := "left out"
		if m.Value != nil {
			v = *m.Value
		}
		out[m.Name] = v
	}
	return out
}

func TestTheRunDocumentGivesEachMemoryAsStartAgainFillsIt(t *testing.T) {
	// Scenario: The run document gives each memory as Start again fills it
	// Fails when: GET /api/runs/{id} of a run that bound notes to revision 2 of team-notes and refs to team-refs with no revision leaves out the value of a memory, or gives another value than notes=team-notes@2 and refs=team-refs, as refs=team-refs@0 for the memory with revision 0
	store, root, r := twoMemoryRun(t)
	d, raw := rulesOf(t, onRoot(store, root), "/api/runs/"+r.ID)
	want := map[string]string{"notes": "notes=team-notes@2", "refs": "refs=team-refs"}
	if got := memoryValues(d); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the values of run.input.memory are %v, want %v: %s", got, want, raw)
	}
}

// --- The running of each step visit (F14) ---

func TestTheOpenStepOfARunningRunIsRunningAndItsEndedStepIsNot(t *testing.T) {
	// Scenario: The open step of a stopping run is drawn as running
	// Fails when: GET /api/runs/{id} of a running run whose step scope ended done and whose step research has begun gives research a running other than true, or gives scope a running other than false, as when every visit of a running run counts as running
	store := emptyStore(t)
	r := created(t, store, threeSteps)
	begun(t, store, r)
	finished(t, store, r, kernel.Done)
	begun(t, store, fresh(t, store, r.ID))
	d, raw := rulesOf(t, viewer(t, store), "/api/runs/"+r.ID)
	if d.Run.Status != "running" {
		t.Fatalf("the test needs a running run, the document gives %q: %s", d.Run.Status, raw)
	}
	mustShowVisits(t, d, raw, []visit{{"scope", "false"}, {"research", "true"}})
}

func TestTheOpenStepOfAStoppingRunIsRunning(t *testing.T) {
	// Scenario: The open step of a stopping run is drawn as running
	// Fails when: GET /api/runs/{id} of a stopping run whose launch of scope has not ended leaves out the running of that visit or gives it false, as when only a run whose status is running counts
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	d, raw := rulesOf(t, viewer(t, store), "/api/runs/"+r.ID)
	if d.Run.Status != "stopping" {
		t.Fatalf("the test needs a stopping run, the document gives %q: %s", d.Run.Status, raw)
	}
	mustShowVisits(t, d, raw, []visit{{"scope", "true"}})
}

func TestTheStepsOfARunThatNoLongerRunsAreNotRunning(t *testing.T) {
	// Scenario: The open step of a stopping run is drawn as running
	// Fails when: GET /api/runs/{id} of a waiting run, of a stopping run that loom serve ended as abandoned, or of a running run that a restart of loom serve made ready again, gives a step visit a running other than false, as when a visit with no end entry counts as running whatever the status of the run
	rows := []struct {
		status string
		build  func(t *testing.T, store *kernel.SQLite) kernel.Run
		want   []visit
	}{
		{"waiting", func(t *testing.T, store *kernel.SQLite) kernel.Run {
			r := created(t, store, gated)
			begun(t, store, r)
			finished(t, store, r, kernel.Done)
			return r
		}, []visit{{"scope", "false"}, {"plan", "false"}}},
		{"abandoned", func(t *testing.T, store *kernel.SQLite) kernel.Run {
			r := created(t, store, oneStep)
			begun(t, store, r)
			stopped(t, store, r.ID)
			if err := store.EndStopped(r.ID); err != nil {
				t.Fatalf("the test needs a run that loom serve ended after its stop request: EndStopped: %v", err)
			}
			return r
		}, []visit{{"scope", "false"}}},
		{"ready", func(t *testing.T, store *kernel.SQLite) kernel.Run {
			r := created(t, store, oneStep)
			begun(t, store, r)
			if err := store.Requeue(); err != nil {
				t.Fatalf("the test needs a run that a restart made ready again: Requeue: %v", err)
			}
			return r
		}, []visit{{"scope", "false"}}},
	}
	for _, row := range rows {
		t.Run(row.status, func(t *testing.T) {
			store := emptyStore(t)
			r := row.build(t, store)
			d, raw := rulesOf(t, viewer(t, store), "/api/runs/"+r.ID)
			if d.Run.Status != row.status {
				t.Fatalf("the test needs a %s run, the document gives %q: %s", row.status, d.Run.Status, raw)
			}
			mustShowVisits(t, d, raw, row.want)
		})
	}
}

func TestTheReplayDrawsTheOpenStepAsRunningOnlyWhileTheRunRanThen(t *testing.T) {
	// Scenario: The open step of a stopping run is drawn as running
	// Fails when: GET /api/runs/{id}?at=<seq> of a run that loom serve ended after a stop request does not give its visit of scope running true at the step start entry and at the stop request entry, or false at the run end entry, as when running follows the row's status abandoned and not the run as it stood at seq
	store := emptyStore(t)
	r := created(t, store, oneStep)
	begun(t, store, r)
	stopped(t, store, r.ID)
	if err := store.EndStopped(r.ID); err != nil {
		t.Fatalf("the test needs a run that loom serve ended after its stop request: EndStopped: %v", err)
	}
	entries, err := store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	seqOf := map[string]int64{}
	for _, e := range entries {
		seqOf[e.Event] = e.Seq
	}
	h := viewer(t, store)
	for _, row := range []struct {
		event  string
		status string
		want   string
	}{
		{kernel.EventStepStart, "running", "true"},
		{kernel.EventStopRequestStart, "stopping", "true"},
		{kernel.EventRunEnd, "abandoned", "false"},
	} {
		seq, ok := seqOf[row.event]
		if !ok {
			t.Fatalf("the journal holds no %s: %+v", row.event, entries)
		}
		d, raw := rulesOf(t, h, fmt.Sprintf("/api/runs/%s?at=%d", r.ID, seq))
		if d.Run.Status != row.status {
			t.Fatalf("the document at %s gives the status %q, want %s: %s", row.event, d.Run.Status, row.status, raw)
		}
		got := visitsOf(d)
		if want := []visit{{"scope", row.want}}; fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("the document at %s gives the step visits %v, want %v: %s", row.event, got, want, raw)
		}
	}
}

// --- The stream ---

func TestTheStreamGivesTheThreeRulesAsTheRunDocumentDoes(t *testing.T) {
	// Scenario: The run document says whether a run can be abandoned
	// Fails when: the doc events of the stream of a running run with bound memory leave out run.abandonable, the value of each memory or the running of the open visit, or give them otherwise than GET /api/runs/{id} would, or after a stop request still give run.abandonable true, as when only GET /api/runs/{id} sets the three rules
	store, root, r := twoMemoryRun(t)
	begun(t, store, r)
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = view.Server{Store: store, Workflows: root, Addr: srv.Listener.Addr().String()}.Handler()
	srv.Start()
	t.Cleanup(srv.Close)
	s := openStream(t, srv.URL, r.ID)

	// nextDoc reads the doc events until one shows the run with the status
	// given.
	nextDoc := func(status string) (rulesDoc, string) {
		deadline := time.Now().Add(within)
		var seen []string
		for {
			ev, ok, closed := s.next(deadline)
			if !ok {
				s.missed(t, "doc event of the run as "+status, closed, seen)
			}
			seen = append(seen, ev.name)
			if ev.name != "doc" {
				continue
			}
			if d := readRules(t, []byte(ev.data)); d.Run.Status == status {
				return d, ev.data
			}
		}
	}

	d, raw := nextDoc("running")
	if got := abandonableOf(d); got != "true" {
		t.Errorf("run.abandonable in the stream of a running run is %s, want true: %s", got, raw)
	}
	want := map[string]string{"notes": "notes=team-notes@2", "refs": "refs=team-refs"}
	if got := memoryValues(d); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the values of run.input.memory in the stream are %v, want %v: %s", got, want, raw)
	}
	if got, want := visitsOf(d), []visit{{"scope", "true"}}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the step visits in the stream of a running run are %v, want %v: %s", got, want, raw)
	}

	time.Sleep(settle)
	stopped(t, store, r.ID)
	d, raw = nextDoc("stopping")
	if got := abandonableOf(d); got != "false" {
		t.Errorf("run.abandonable in the stream of a stopping run is %s, want false: %s", got, raw)
	}
}
