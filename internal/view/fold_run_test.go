package view_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/manifesttest"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The fold tests of the whole run (slice S5): retries, crashed launches,
// calls with no end entry, gates and the end of a run. They read the view
// document as JSON, as the page gets it.

// wholeDoc is the view document as JSON, with the keys that the tests of
// the whole run read.
type wholeDoc struct {
	Run struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"run"`
	Steps  []wholeStep `json:"steps"`
	Events []struct {
		Seq   int64  `json:"seq"`
		Event string `json:"event"`
		Step  string `json:"step"`
	} `json:"events"`
}

type wholeStep struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Outcome string `json:"outcome"`
	Error   string `json:"error"`
	// Status is waiting for a gate that has started and has no answer.
	Status string `json:"status"`
	// Answers are the answers a gate takes, as its manifest declares them.
	Answers []string `json:"answers"`
	// Answer and Method are the answer of a gate and how it came.
	Answer   string        `json:"answer"`
	Method   string        `json:"method"`
	Launches []wholeLaunch `json:"launches"`
}

type wholeLaunch struct {
	Launch int         `json:"launch"`
	Status string      `json:"status"`
	Reason string      `json:"reason"`
	Calls  []wholeCall `json:"calls"`
}

type wholeCall struct {
	ID      string          `json:"id"`
	Status  string          `json:"status"`
	Request *kernel.BodyRef `json:"request"`
	Reply   *kernel.BodyRef `json:"reply"`
}

// readWhole reads a view document from its JSON.
func readWhole(t *testing.T, raw []byte) wholeDoc {
	t.Helper()
	var got wholeDoc
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	return got
}

// foldWhole folds a run and its entries and reads the document as JSON.
func foldWhole(t *testing.T, r kernel.Run, entries []kernel.Entry) (wholeDoc, string) {
	t.Helper()
	raw, err := json.Marshal(view.Fold(r, entries))
	if err != nil {
		t.Fatal(err)
	}
	return readWhole(t, raw), string(raw)
}

// stepsOf returns the steps of the document with the id given, in order.
func stepsOf(d wholeDoc, id string) []wholeStep {
	var out []wholeStep
	for _, s := range d.Steps {
		if s.ID == id {
			out = append(out, s)
		}
	}
	return out
}

// newRun gives a run of the manifest given, at the state and status given.
func newRun(t *testing.T, manifest, id, state string, status kernel.Status) kernel.Run {
	t.Helper()
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(manifest, nil)))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(id, "workflows/"+top.Name, "digest", top, json.RawMessage(`{"question":"Why is the sky blue?"}`))
	r.State, r.Status = state, status
	return r
}

// callStart adds the start entry of a model call and no end entry.
func callStart(j *journal, step, id string) {
	j.add("loom.model_call.start", step,
		`{"call":"`+id+`","model":"claude-opus-5-5","stream":true,"request":{"digest":"`+id+`-request","size":120}}`, `{}`)
}

func launchStart(j *journal, step string, launch string) {
	j.add("loom.step.start", step, `{"launch":`+launch+`}`, `{"run":"r-de11fe","step":"`+step+`"}`)
}

func retried(j *journal, step, launch, reason string) int64 {
	return j.add("loom.retry", step, `{"launch":`+launch+`}`, `{"reason":"`+reason+`"}`)
}

func runStart(j *journal, step string) {
	j.add("loom.run.start", step, `{"workflow":"w","module":"workflows/w","module_digest":"digest"}`,
		`{"input":{"question":"Why is the sky blue?"}}`)
}

// --- Retries and crashed launches ---

func TestARetriedStepShowsItsFailedLaunchWithTheReason(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Guard: holds before S5, by design: the fold of S1 marks a launch failed at its loom.retry entry
	// Fails when: the launch that ended in a loom.retry entry is not shown as failed with the reason of that entry, or the launch after it is not shown with the outcome of the step
	r, entries, _ := delivered(t)
	got, raw := foldWhole(t, r, entries)
	research := stepsOf(got, "research")
	if len(research) != 1 || len(research[0].Launches) != 2 {
		t.Fatalf("the document does not show research once with two launches: %s", raw)
	}
	first, second := research[0].Launches[0], research[0].Launches[1]
	if first.Launch != 1 || first.Status != "failed" || first.Reason != "launch: exit status 1" {
		t.Errorf("the first launch of research shows launch %d, status %q and reason %q, want 1, failed and launch: exit status 1",
			first.Launch, first.Status, first.Reason)
	}
	if second.Launch != 2 || second.Status != "done" {
		t.Errorf("the second launch of research shows launch %d and status %q, want 2 and done", second.Launch, second.Status)
	}
}

// crashedLaunch is a delivered run of one step, research, whose first
// launch made two model calls, each with its end entry, and then exited
// with no valid envelope; its second launch made one call and ended done.
func crashedLaunch(t *testing.T) (kernel.Run, []kernel.Entry) {
	t.Helper()
	r := newRun(t, threeSteps, deliveredRun, "write", kernel.Delivered)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	done(j, "scope")
	launchStart(j, "research", "1")
	j.call("research", "c-0000a1", "Look up Rayleigh.", "Found it.")
	j.call("research", "c-0000a2", "Look up Mie.", "Found it too.")
	retried(j, "research", "1", "launch: no valid envelope")
	launchStart(j, "research", "2")
	j.call("research", "c-0000a3", "Once more.", "Three findings.")
	done(j, "research")
	launchStart(j, "write", "1")
	done(j, "write")
	j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
	return r, j.entries
}

func TestACrashedLaunchKeepsBothItsCalls(t *testing.T) {
	// Scenario: A crashed launch keeps its calls
	// Guard: holds before S5, by design: the fold of S1 pairs each call with the launch that was open at its start entry
	// Fails when: a launch that ended with no valid envelope loses one of its two model calls, shows them under the launch after it, or shows a call that ended ok as anything but ok
	r, entries := crashedLaunch(t)
	got, raw := foldWhole(t, r, entries)
	research := stepsOf(got, "research")
	if len(research) != 1 || len(research[0].Launches) != 2 {
		t.Fatalf("the document does not show research once with two launches: %s", raw)
	}
	type shown struct{ id, status string }
	var calls [][]shown
	for _, l := range research[0].Launches {
		cs := []shown{}
		for _, c := range l.Calls {
			cs = append(cs, shown{c.ID, c.Status})
		}
		calls = append(calls, cs)
	}
	want := [][]shown{{{"c-0000a1", "ok"}, {"c-0000a2", "ok"}}, {{"c-0000a3", "ok"}}}
	if !slices.EqualFunc(calls, want, slices.Equal) {
		t.Errorf("research shows the calls %v by launch, want %v", calls, want)
	}
	if s := research[0].Launches[0].Status; s != "failed" {
		t.Errorf("the crashed launch shows the status %q, want failed", s)
	}
}

// abandoned is a run of one step, research, whose two launches both
// failed, so the kernel ended the step as invalid and the run as abandoned.
func abandoned(t *testing.T) (kernel.Run, []kernel.Entry, int64) {
	t.Helper()
	r := newRun(t, threeSteps, deliveredRun, "research", kernel.Abandoned)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	done(j, "scope")
	launchStart(j, "research", "1")
	j.call("research", "c-0000b1", "Try.", "No envelope.")
	retried(j, "research", "1", "launch: exit status 1")
	launchStart(j, "research", "2")
	j.call("research", "c-0000b2", "Try again.", "Still no envelope.")
	retried(j, "research", "2", "launch: exit status 2")
	j.add("loom.step.end", "research", `{"outcome":"invalid","tool_calls":{},"error":"2 launches returned no valid envelope"}`,
		`{"output":null,"conversations":[],"artifacts":[]}`)
	end := j.add("loom.run.end", "research", `{"status":"abandoned"}`, `{}`)
	return r, j.entries, end
}

func TestAStepThatEndsInvalidKeepsBothLaunchesFailed(t *testing.T) {
	// Scenario: A crashed launch keeps its calls
	// Fails when: the end entry of a step that ended invalid after two failed launches overwrites the second launch's failed status or its reason with the outcome of the step
	r, entries, _ := abandoned(t)
	got, raw := foldWhole(t, r, entries)
	research := stepsOf(got, "research")
	if len(research) != 1 || len(research[0].Launches) != 2 {
		t.Fatalf("the document does not show research once with two launches: %s", raw)
	}
	for i, reason := range []string{"launch: exit status 1", "launch: exit status 2"} {
		l := research[0].Launches[i]
		if l.Status != "failed" || l.Reason != reason {
			t.Errorf("launch %d of research shows the status %q and the reason %q, want failed and %q", i+1, l.Status, l.Reason, reason)
		}
	}
}

func TestTheEndOfAnAbandonedRunIsShown(t *testing.T) {
	// Scenario: A crashed launch keeps its calls
	// Guard: holds before S5, by design: the fold of S1 takes the outcome and error of a step end entry and the status of the runs table
	// Fails when: the document of an abandoned run leaves out the invalid outcome and the error of its last step, does not show the run as abandoned, or leaves out its end entry
	r, entries, end := abandoned(t)
	got, raw := foldWhole(t, r, entries)
	research := stepsOf(got, "research")
	if len(research) != 1 {
		t.Fatalf("the document does not show research once: %s", raw)
	}
	if research[0].Outcome != "invalid" || research[0].Error != "2 launches returned no valid envelope" {
		t.Errorf("research shows the outcome %q and the error %q, want invalid and 2 launches returned no valid envelope",
			research[0].Outcome, research[0].Error)
	}
	if got.Run.Status != "abandoned" {
		t.Errorf("the document shows the run as %q, want abandoned", got.Run.Status)
	}
	if n := len(got.Events); n == 0 || got.Events[n-1].Seq != end || got.Events[n-1].Event != "loom.run.end" {
		t.Errorf("the events do not end with the end entry of the run at seq %d: %s", end, raw)
	}
}

// --- Calls with no end entry ---

// unended is a run of one step, scope, whose first launch made a call that
// ended ok, c-0000c1, and then a call with no end entry, c-0000c2. extra
// adds the entries that came after.
func unended(t *testing.T, state string, status kernel.Status, extra func(j *journal)) (kernel.Run, []kernel.Entry) {
	t.Helper()
	r := newRun(t, threeSteps, deliveredRun, state, status)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	j.call("scope", "c-0000c1", "Plan.", "A plan.")
	callStart(j, "scope", "c-0000c2")
	if extra != nil {
		extra(j)
	}
	return r, j.entries
}

// callStatuses gives the status of each call of the document by its id.
func callStatuses(d wholeDoc) map[string]string {
	out := map[string]string{}
	for _, s := range d.Steps {
		for _, l := range s.Launches {
			for _, c := range l.Calls {
				out[c.ID] = c.Status
			}
		}
	}
	return out
}

func TestACallWithNoEndIsOpenWhileTheRunRuns(t *testing.T) {
	// Scenario: A call with no end is shown as cut off
	// Fails when: a call with a start entry and no end entry in a run whose status is running is not shown as open, or the call before it that has its end entry is shown as open
	r, entries := unended(t, "scope", kernel.Running, nil)
	got, raw := foldWhole(t, r, entries)
	want := map[string]string{"c-0000c1": "ok", "c-0000c2": "open"}
	if s := callStatuses(got); len(s) != 2 || s["c-0000c1"] != want["c-0000c1"] || s["c-0000c2"] != want["c-0000c2"] {
		t.Errorf("the calls show the statuses %v, want %v: %s", s, want, raw)
	}
}

func TestACallWithNoEndIsCutOnceTheRunNoLongerRuns(t *testing.T) {
	// Scenario: A call with no end is shown as cut off
	// Fails when: a call with a start entry and no end entry in a run that is no longer running (ready after a restart, abandoned or delivered) is shown as open or with no status, or a call that has its end entry is shown as cut
	rows := []struct {
		name   string
		state  string
		status kernel.Status
		extra  func(j *journal)
	}{
		{"ready after the kernel restarted", "scope", kernel.Ready, func(j *journal) {
			retried(j, "scope", "1", "the kernel stopped during this launch")
		}},
		{"abandoned", "scope", kernel.Abandoned, func(j *journal) {
			retried(j, "scope", "1", "the kernel stopped during this launch")
			launchStart(j, "scope", "2")
			retried(j, "scope", "2", "launch: exit status 1")
			j.add("loom.step.end", "scope", `{"outcome":"invalid","tool_calls":{},"error":"2 launches returned no valid envelope"}`,
				`{"output":null,"conversations":[],"artifacts":[]}`)
			j.add("loom.run.end", "scope", `{"status":"abandoned"}`, `{}`)
		}},
		{"delivered", "write", kernel.Delivered, func(j *journal) {
			retried(j, "scope", "1", "the end entry of model call c-0000c2 could not be written")
			launchStart(j, "scope", "2")
			done(j, "scope")
			launchStart(j, "research", "1")
			done(j, "research")
			launchStart(j, "write", "1")
			done(j, "write")
			j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			r, entries := unended(t, row.state, row.status, row.extra)
			got, raw := foldWhole(t, r, entries)
			want := map[string]string{"c-0000c1": "ok", "c-0000c2": "cut"}
			if s := callStatuses(got); len(s) != 2 || s["c-0000c1"] != want["c-0000c1"] || s["c-0000c2"] != want["c-0000c2"] {
				t.Errorf("the calls show the statuses %v, want %v: %s", s, want, raw)
			}
		})
	}
}

// --- Gates ---

// gated has an agent step, scope, then a gate, plan, that sends the run on
// to write or back to scope.
const gated = `{
  "schema": "loom.workflow/v1",
  "name": "gated",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {
      "kind": "gate",
      "answers": ["approve", "revise"],
      "on": {"approve": "write", "revise": "scope"}
    },
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// gateFirst starts at its gate.
const gateFirst = `{
  "schema": "loom.workflow/v1",
  "name": "gatefirst",
  "entry": "plan",
  "steps": {
    "plan": {
      "kind": "gate",
      "answers": ["approve", "revise"],
      "on": {"approve": "write", "revise": "abandon"}
    },
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

func TestAGateThatWaitsIsShownAsWaitingWithItsAnswers(t *testing.T) {
	// Scenario: A gate that waits is shown as waiting
	// Fails when: a gate that the run has entered and that has no answer is left out of the steps, is not the last step, is not of the kind gate, is not shown as waiting, or does not list the answers its manifest declares
	rows := []struct {
		name     string
		manifest string
		entries  func(j *journal)
		steps    []string
	}{
		{"after an agent step", gated, func(j *journal) {
			runStart(j, "scope")
			launchStart(j, "scope", "1")
			done(j, "scope")
		}, []string{"scope", "plan"}},
		{"as the entry of the run", gateFirst, func(j *journal) {
			runStart(j, "plan")
		}, []string{"plan"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			r := newRun(t, row.manifest, deliveredRun, "plan", kernel.Waiting)
			j := &journal{}
			row.entries(j)
			got, raw := foldWhole(t, r, j.entries)
			var ids []string
			for _, s := range got.Steps {
				ids = append(ids, s.ID)
			}
			if !slices.Equal(ids, row.steps) {
				t.Fatalf("the document shows the steps %q, want %q: %s", ids, row.steps, raw)
			}
			plan := got.Steps[len(got.Steps)-1]
			if plan.Kind != "gate" || plan.Status != "waiting" {
				t.Errorf("plan shows the kind %q and the status %q, want gate and waiting: %s", plan.Kind, plan.Status, raw)
			}
			if !slices.Equal(plan.Answers, []string{"approve", "revise"}) {
				t.Errorf("plan shows the answers %q, want [approve revise]: %s", plan.Answers, raw)
			}
			if plan.Answer != "" {
				t.Errorf("plan shows the answer %q, want none while it waits", plan.Answer)
			}
		})
	}
}

func TestAnAnsweredGateShowsItsAnswerAndMethodAndDoesNotWait(t *testing.T) {
	// Scenario: A gate that waits is shown as waiting
	// Fails when: a gate with a loom.gate.answer entry is shown as waiting, or without the answer and the method of that entry, or out of its place between the step before it and the step after it
	r := newRun(t, gated, deliveredRun, "write", kernel.Delivered)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	done(j, "scope")
	j.add("loom.gate.answer", "plan", `{"answer":"approve","method":"command"}`, `{"comment":"Looks right."}`)
	launchStart(j, "write", "1")
	done(j, "write")
	j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
	got, raw := foldWhole(t, r, j.entries)
	var ids []string
	for _, s := range got.Steps {
		ids = append(ids, s.ID)
	}
	if !slices.Equal(ids, []string{"scope", "plan", "write"}) {
		t.Fatalf("the document shows the steps %q, want scope, plan, write: %s", ids, raw)
	}
	plan := got.Steps[1]
	if plan.Kind != "gate" || plan.Answer != "approve" || plan.Method != "command" {
		t.Errorf("plan shows the kind %q, the answer %q and the method %q, want gate, approve and command: %s",
			plan.Kind, plan.Answer, plan.Method, raw)
	}
	if plan.Status == "waiting" {
		t.Errorf("plan is shown as waiting after its answer: %s", raw)
	}
}

func TestAGateVisitedAgainWaitsWhileItsFirstVisitKeepsItsAnswer(t *testing.T) {
	// Scenario: A gate that waits is shown as waiting
	// Fails when: a gate entered a second time after an answer of revise is not shown as a second, waiting visit, or its first visit loses its answer or is shown as waiting
	r := newRun(t, gated, deliveredRun, "plan", kernel.Waiting)
	j := &journal{}
	runStart(j, "scope")
	launchStart(j, "scope", "1")
	done(j, "scope")
	j.add("loom.gate.answer", "plan", `{"answer":"revise","method":"annotate"}`, `{"comment":"Add sources."}`)
	launchStart(j, "scope", "1")
	done(j, "scope")
	got, raw := foldWhole(t, r, j.entries)
	plans := stepsOf(got, "plan")
	if len(got.Steps) != 4 || len(plans) != 2 {
		t.Fatalf("the document does not show scope, plan, scope, plan: %s", raw)
	}
	if plans[0].Answer != "revise" || plans[0].Method != "annotate" || plans[0].Status == "waiting" {
		t.Errorf("the first visit of plan shows the answer %q, the method %q and the status %q, want revise, annotate and not waiting",
			plans[0].Answer, plans[0].Method, plans[0].Status)
	}
	if plans[1].Status != "waiting" || plans[1].Answer != "" {
		t.Errorf("the second visit of plan shows the status %q and the answer %q, want waiting and none", plans[1].Status, plans[1].Answer)
	}
}
