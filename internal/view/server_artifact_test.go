package view_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of GET /api/runs/{id}/artifacts/{name}, the artifact of a run
// that the viewer shows (gate-link, slice S3; design.md, Interface sheet,
// Viewer server). Each test builds a run in a temp store as loom serve
// does: it stores what a step returned in the store's artifact folder,
// writes the step's end record with the refs, and moves the run on. It then
// asks the viewer through its handler, as the page does.

// reviewLoop has an agent step, scope, then the review gate plan, which
// shows plan.md with a page and sends the run on to write or back to scope.
const reviewLoop = `{
  "schema": "loom.workflow/v1",
  "name": "reviewloop",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {
      "kind": "gate",
      "answers": ["approve", "revise"],
      "gate_kind": "review",
      "shows": ["plan.md"],
      "page": {"module": "./modules/plannotator", "results": {"approve": "approve", "feedback": "revise"}},
      "on": {"approve": "write", "revise": "scope"}
    },
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// planText is the plan.md of a run. It holds a carriage return, letters
// outside ASCII, markup and no last newline, so only the bytes as the step
// returned them match it.
const planText = "# Plan\r\n\nRésumé: <b>blå</b> ✓\n\t1. Ask <script>alert(1)</script>"

// planFirst is the plan.md of the first visit of scope in the tests of the
// newest artifact, and planText that of the second.
const planFirst = "# Plan\n\nThe first draft.\n"

// textPlain is the type that the viewer gives an artifact.
const textPlain = "text/plain; charset=utf-8"

// md is an artifact of the type text/markdown, named and holding content.
func md(name, content string) kernel.Artifact {
	return kernel.Artifact{Name: name, MediaType: "text/markdown", Content: content, Why: "The step returns it."}
}

// deliveredBy begins the current step of the run and ends it with done and
// the artifacts given, as loom serve does: the artifacts go in the store's
// artifact folder and their refs in the step's end record, and the run
// moves on by Next. It returns the run's row as it is then.
func deliveredBy(t *testing.T, store *kernel.SQLite, id string, arts ...kernel.Artifact) kernel.Run {
	t.Helper()
	r := fresh(t, store, id)
	begun(t, store, r)
	refs, err := store.Artifacts.PutAll(arts)
	if err != nil {
		t.Fatal(err)
	}
	state, status, visits := kernel.Next(r.Topology, r.State, r.Visits, string(kernel.Done))
	rec := kernel.Record{Outcome: kernel.Done, Output: json.RawMessage(`{"step":"` + r.State + `"}`), Artifacts: refs}
	if err := store.Finish(r, rec, state, status, visits); err != nil {
		t.Fatal(err)
	}
	return fresh(t, store, id)
}

// planWaiting is a run of reviewLoop whose step scope delivered plan.md
// with planText, and which waits at the gate plan.
func planWaiting(t *testing.T, store *kernel.SQLite) string {
	t.Helper()
	r := created(t, store, reviewLoop)
	if got := deliveredBy(t, store, r.ID, md("plan.md", planText)); got.Status != kernel.Waiting || got.State != "plan" {
		t.Fatalf("the run of reviewloop is %s at %s, want waiting at plan", got.Status, got.State)
	}
	return r.ID
}

// artifactOf gets GET /api/runs/<id>/artifacts/<name> from the viewer on
// loopbackAddr and returns the status, the type and the body.
func artifactOf(t *testing.T, h http.Handler, id, name string) (int, string, string) {
	t.Helper()
	resp := serve(h, get(loopbackAddr, "/api/runs/"+id+"/artifacts/"+name))
	status, body := answer(resp)
	return status, resp.Header.Get("Content-Type"), body
}

// mustShowPlan checks that the viewer answers plan.md of the run with 200,
// the type text/plain and the content want, byte for byte.
func mustShowPlan(t *testing.T, h http.Handler, id, want string) {
	t.Helper()
	status, typ, body := artifactOf(t, h, id, "plan.md")
	if status != http.StatusOK {
		t.Fatalf("GET plan.md of %s: status %d, want 200: %s", id, status, body)
	}
	if typ != textPlain {
		t.Errorf("GET plan.md of %s: the type %q, want %q", id, typ, textPlain)
	}
	if body != want {
		t.Errorf("GET plan.md of %s gives\n%q\nwant\n%q", id, body, want)
	}
}

func TestTheArtifactThatAWaitingReviewShowsIsServedByteForByte(t *testing.T) {
	// Scenario: The artifact of a gate is shown
	// Fails when: GET /api/runs/{id}/artifacts/plan.md of a run that waits at the review gate plan, which shows plan.md, does not answer 200, gives another type than text/plain; charset=utf-8, or gives other bytes than the plan.md that the step scope delivered: a changed line end, letter or markup, an added newline
	store := emptyStore(t)
	id := planWaiting(t, store)
	mustShowPlan(t, viewer(t, store), id, planText)
}

func TestTheNewestArtifactOfTheNameIsServed(t *testing.T) {
	// Scenario: The artifact of a gate is shown
	// Fails when: after scope delivered plan.md twice, the second time after the answer revise at plan, the viewer gives the plan.md of the first visit, or both, and not the newest one alone
	store := emptyStore(t)
	r := created(t, store, reviewLoop)
	deliveredBy(t, store, r.ID, md("plan.md", planFirst))
	if _, err := store.AnswerGate(r.ID, kernel.GateAnswer{Method: kernel.MethodCommand, Answer: "revise"}); err != nil {
		t.Fatal(err)
	}
	if got := deliveredBy(t, store, r.ID, md("plan.md", planText)); got.Status != kernel.Waiting || got.State != "plan" {
		t.Fatalf("the run is %s at %s, want waiting at plan again", got.Status, got.State)
	}
	mustShowPlan(t, viewer(t, store), r.ID, planText)
}

func TestTheArtifactOfTheRunAskedForIsServedAndNotOneOfAnotherRun(t *testing.T) {
	// Scenario: The artifact of a gate is shown
	// Fails when: of two runs that each delivered a plan.md of their own, the viewer gives one run the plan.md of the other
	store := emptyStore(t)
	other := created(t, store, reviewLoop)
	deliveredBy(t, store, other.ID, md("plan.md", planFirst))
	id := planWaiting(t, store)
	h := viewer(t, store)
	mustShowPlan(t, h, id, planText)
	mustShowPlan(t, h, other.ID, planFirst)
}

func TestReadingAnArtifactChangesNothingInTheStore(t *testing.T) {
	// Scenario: The artifact of a gate is shown
	// Fails when: GET /api/runs/{id}/artifacts/plan.md answers no 200, or changes the run's row, its journal or the run list of the store
	store := emptyStore(t)
	id := planWaiting(t, store)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	mustShowPlan(t, h, id, planText)
	sameStore(t, before, storedOf(t, store, id))
}

func TestAnArtifactThatTheRunDidNotDeliverIsNotFoundAndChangesNothing(t *testing.T) {
	// Scenario: An artifact that the run did not deliver is not found
	// Fails when: GET notes.md of a run whose steps delivered only plan.md answers another status than 404, or changes the store; or GET plan.md of the same run, the other side of the rule, does not answer 200, so the 404 is not the route's own
	store := emptyStore(t)
	id := planWaiting(t, store)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	if status, _, body := artifactOf(t, h, id, "notes.md"); status != http.StatusNotFound {
		t.Errorf("GET notes.md of a run that delivered no notes.md: status %d, want 404: %s", status, body)
	}
	sameStore(t, before, storedOf(t, store, id))
	mustShowPlan(t, h, id, planText)
}

func TestAnArtifactThatOnlyAnotherRunDeliveredIsNotFound(t *testing.T) {
	// Scenario: An artifact that the run did not deliver is not found
	// Fails when: GET notes.md of a run that delivered only plan.md answers another status than 404 while another run of the store delivered a notes.md, as when the route looks the name up in the store's artifacts and not in the run's step ends; or GET notes.md of that other run does not answer 200 with its content
	store := emptyStore(t)
	other := created(t, store, reviewLoop)
	deliveredBy(t, store, other.ID, md("notes.md", "# Notes\n\ndelta five.\n"))
	id := planWaiting(t, store)
	h := viewer(t, store)
	if status, _, body := artifactOf(t, h, id, "notes.md"); status != http.StatusNotFound {
		t.Errorf("GET notes.md of a run that delivered no notes.md: status %d, want 404: %s", status, body)
	}
	if status, _, body := artifactOf(t, h, other.ID, "notes.md"); status != http.StatusOK || body != "# Notes\n\ndelta five.\n" {
		t.Errorf("GET notes.md of the run that delivered it: status %d with %q, want 200 with its content", status, body)
	}
}

func TestAnArtifactOfAnUnknownRunIsNotFoundAndChangesNothing(t *testing.T) {
	// Scenario: An artifact that the run did not deliver is not found
	// Fails when: GET plan.md of a run id that the store does not hold answers another status than 404, or changes the store; or GET plan.md of the run of the store that delivered it, the other side of the rule, does not answer 200
	store := emptyStore(t)
	id := planWaiting(t, store)
	h := viewer(t, store)
	before := storedOf(t, store, id)
	if status, _, body := artifactOf(t, h, "r-nope", "plan.md"); status != http.StatusNotFound {
		t.Errorf("GET plan.md of the unknown run r-nope: status %d, want 404: %s", status, body)
	}
	sameStore(t, before, storedOf(t, store, id))
	mustShowPlan(t, h, id, planText)
}

func TestAnArtifactOnAnotherAddressNeedsTheToken(t *testing.T) {
	// Interface sheet, Viewer server: every route passes the Host, Origin and token guard of the server
	// Fails when: on a viewer with a token, GET plan.md with neither the token nor its cookie answers another status than 401 or gives the artifact; or the same request with ?token= does not answer 200 with plan.md
	store := emptyStore(t)
	id := planWaiting(t, store)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: otherAddr, Token: theToken}.Handler()
	path := "/api/runs/" + id + "/artifacts/plan.md"
	if status, body := answer(serve(h, get(otherAddr, path))); status != http.StatusUnauthorized || body == planText {
		t.Errorf("GET plan.md with no token: status %d, want 401 and no artifact", status)
	}
	if status, body := answer(serve(h, get(otherAddr, path+"?token="+theToken))); status != http.StatusOK || body != planText {
		t.Errorf("GET plan.md with the token: status %d with %q, want 200 with plan.md", status, body)
	}
}

// --- Done when ---

// stubGate is the waiting gate of the run document, with the keys that the
// page reads of a review.
type stubGate struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	GateKind string   `json:"gate_kind"`
	Shows    []string `json:"shows"`
	Page     bool     `json:"page"`
}

func TestAStubRunAtPlanServesItsPlanAndItsDocumentGivesTheReview(t *testing.T) {
	// Done when: GET /api/runs/{id}/artifacts/plan.md of a run of the stub workflow that waits at plan answers with the bytes of its plan.md, and its run document gives the waiting gate the kind review, the artifact plan.md and a page
	// Fails when: for a run of workflows/stub of the repo whose step scope delivered plan.md, GET plan.md does not answer 200 with its bytes, or GET /api/runs/{id} does not give the waiting gate plan the gate_kind review, shows [plan.md] and page true
	store := emptyStore(t)
	r := startedFrom(t, store, repoWorkflows+"/stub", `{"question":"Why is the sky blue?"}`, nil)
	if got := deliveredBy(t, store, r.ID, md("plan.md", planText)); got.Status != kernel.Waiting || got.State != "plan" {
		t.Fatalf("the run of the stub workflow is %s at %s, want waiting at plan", got.Status, got.State)
	}
	h := viewer(t, store)
	mustShowPlan(t, h, r.ID, planText)

	_, raw := runDoc(t, h, r.ID)
	var d struct {
		Steps []stubGate `json:"steps"`
	}
	if err := json.Unmarshal(raw, &d); err != nil || len(d.Steps) == 0 {
		t.Fatalf("the run document %s: %v", raw, err)
	}
	plan := d.Steps[len(d.Steps)-1]
	if plan.ID != "plan" || plan.Status != "waiting" {
		t.Fatalf("the last step is %+v, want the gate plan waiting: %s", plan, raw)
	}
	if plan.GateKind != "review" || !slices.Equal(plan.Shows, []string{"plan.md"}) || !plan.Page {
		t.Errorf("the waiting gate plan has the gate_kind %q, shows %q and page %v, want review, [plan.md] and true: %s",
			plan.GateKind, plan.Shows, plan.Page, raw)
	}
}
