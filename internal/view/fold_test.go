package view_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/manifesttest"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of the fold (design.md, Seam map): a run and its journal entries
// in, the view document out. They read the document as the page gets it, as
// JSON, under the names of the interface sheet: run, steps, launches, calls
// and events.

// doc is the view document as JSON.
type doc struct {
	Run struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"run"`
	Steps []struct {
		ID       string `json:"id"`
		Kind     string `json:"kind"`
		Launches []struct {
			Calls []docCall `json:"calls"`
		} `json:"launches"`
	} `json:"steps"`
	Events []struct {
		Seq int64 `json:"seq"`
	} `json:"events"`
}

type docCall struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Model    string `json:"model"`
	Thinking []struct {
		Text     string `json:"text"`
		Redacted bool   `json:"redacted"`
	} `json:"thinking"`
	Text []string `json:"text"`
}

// readDoc gives the view document as the page reads it.
func readDoc(t *testing.T, d view.Doc) doc {
	t.Helper()
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var got doc
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	return got
}

const threeSteps = `{
  "schema": "loom.workflow/v1",
  "name": "three",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "research"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

const deliveredRun = "r-de11fe"

// journal builds the entries of a run in journal order, with their seqs.
type journal struct{ entries []kernel.Entry }

func (j *journal) add(event, step, attrs, body string) int64 {
	seq := int64(len(j.entries) + 1)
	j.entries = append(j.entries, kernel.Entry{
		Seq: seq, RunID: deliveredRun, Time: "2026-12-21T10:00:00Z", Event: event, Step: step,
		Attrs: json.RawMessage(attrs), Body: json.RawMessage(body),
	})
	return seq
}

// call adds the start and the end entry of one JSON model call, in the
// form of the interface sheet.
func (j *journal) call(step, id, thinking, text string) {
	j.add("loom.model_call.start", step,
		`{"call":"`+id+`","model":"claude-opus-5-5","stream":false,"request":{"digest":"`+id+`-request","size":120}}`, `{}`)
	j.add("loom.model_call.end", step,
		`{"call":"`+id+`","status":"ok","http_status":200,"request_id":"req_`+id+`","stop_reason":"end_turn","duration_ms":800,`+
			`"usage":{"input_tokens":12,"output_tokens":34},"reply":{"digest":"`+id+`-reply","size":300}}`,
		`{"thinking":[{"text":"`+thinking+`"}],"text":["`+text+`"],"tool_calls":[]}`)
}

func done(j *journal, step string) {
	j.add("loom.step.end", step, `{"outcome":"done","tool_calls":{}}`,
		`{"output":{"step":"`+step+`"},"conversations":[],"artifacts":[]}`)
}

// delivered is a delivered run of three steps. The first step, scope, made
// no model call. The second, research, was launched twice: its first launch
// made one call and then failed, and its second made one call. The last
// step, write, made two calls. So the launches hold no call, one call and
// two calls. It returns
// the run, its entries, and the seq of its end entry.
func delivered(t *testing.T) (kernel.Run, []kernel.Entry, int64) {
	t.Helper()
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(threeSteps, nil)))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(deliveredRun, "workflows/three", "digest", top, json.RawMessage(`{"question":"Why is the sky blue?"}`))
	r.State, r.Status = "write", kernel.Delivered

	j := &journal{}
	j.add("loom.run.start", "scope", `{"workflow":"three","module":"workflows/three","module_digest":"digest"}`,
		`{"input":{"question":"Why is the sky blue?"}}`)
	j.add("loom.step.start", "scope", `{"launch":1}`, `{"run":"r-de11fe","step":"scope"}`)
	done(j, "scope")
	j.add("loom.step.start", "research", `{"launch":1}`, `{"run":"r-de11fe","step":"research"}`)
	j.call("research", "c-000002", "Search first.", "No envelope.")
	j.add("loom.retry", "research", `{"launch":1}`, `{"reason":"launch: exit status 1"}`)
	j.add("loom.step.start", "research", `{"launch":2}`, `{"run":"r-de11fe","step":"research"}`)
	j.call("research", "c-000003", "Search again.", "Three findings.")
	done(j, "research")
	j.add("loom.step.start", "write", `{"launch":1}`, `{"run":"r-de11fe","step":"write"}`)
	j.call("write", "c-000004", "Outline it.", "A draft.")
	j.call("write", "c-000005", "Check it.", "The report.")
	done(j, "write")
	end := j.add("loom.run.end", "write", `{"status":"delivered"}`, `{}`)
	return r, j.entries, end
}

func TestADeliveredRunShowsItsThreeStepsInOrder(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Fails when: the document leaves out a step, shows a step twice, or shows the steps in another order than the journal's
	r, entries, _ := delivered(t)
	got := readDoc(t, view.Fold(r, entries))
	var ids []string
	for _, s := range got.Steps {
		ids = append(ids, s.ID)
	}
	if !slices.Equal(ids, []string{"scope", "research", "write"}) {
		t.Fatalf("the document shows the steps %q, want scope, research, write", ids)
	}
}

func TestARetriedStepShowsTwoLaunches(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Fails when: the retried step shows one launch, or its two launches are merged into one, or a step that ran once shows more than one
	r, entries, _ := delivered(t)
	got := readDoc(t, view.Fold(r, entries))
	want := map[string]int{"scope": 1, "research": 2, "write": 1}
	if len(got.Steps) != 3 {
		t.Fatalf("the document shows %d steps, want 3", len(got.Steps))
	}
	for _, s := range got.Steps {
		if len(s.Launches) != want[s.ID] {
			t.Errorf("the step %s shows %d launches, want %d", s.ID, len(s.Launches), want[s.ID])
		}
	}
}

func TestEveryModelCallOfEachLaunchIsShown(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Fails when: a model call is left out, shown twice, or shown under another launch or step than the one that made it, or a launch that made no call shows one
	r, entries, _ := delivered(t)
	got := readDoc(t, view.Fold(r, entries))
	want := map[string][][]string{
		"scope":    {{}},
		"research": {{"c-000002"}, {"c-000003"}},
		"write":    {{"c-000004", "c-000005"}},
	}
	if len(got.Steps) != 3 {
		t.Fatalf("the document shows %d steps, want 3", len(got.Steps))
	}
	for _, s := range got.Steps {
		var launches [][]string
		for _, l := range s.Launches {
			ids := []string{}
			for _, c := range l.Calls {
				ids = append(ids, c.ID)
			}
			launches = append(launches, ids)
		}
		if !slices.EqualFunc(launches, want[s.ID], slices.Equal) {
			t.Errorf("the step %s shows the calls %q by launch, want %q", s.ID, launches, want[s.ID])
		}
	}
}

func TestACallShowsItsThinkingApartFromItsText(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Fails when: the document drops the thinking or the text of a call, mixes them, or leaves out the status and model of the call
	r, entries, _ := delivered(t)
	got := readDoc(t, view.Fold(r, entries))
	if len(got.Steps) != 3 || len(got.Steps[2].Launches) != 1 || len(got.Steps[2].Launches[0].Calls) != 2 {
		t.Fatalf("the document does not show the two calls of write: %+v", got.Steps)
	}
	c := got.Steps[2].Launches[0].Calls[1]
	if len(c.Thinking) != 1 || c.Thinking[0].Text != "Check it." || c.Thinking[0].Redacted {
		t.Errorf("the call %s shows the thinking %+v, want [Check it.]", c.ID, c.Thinking)
	}
	if !slices.Equal(c.Text, []string{"The report."}) {
		t.Errorf("the call %s shows the text %q, want [The report.]", c.ID, c.Text)
	}
	if c.Status != "ok" || c.Model != "claude-opus-5-5" {
		t.Errorf("the call %s shows the status %q and the model %q, want ok and claude-opus-5-5", c.ID, c.Status, c.Model)
	}
}

func TestTheEndOfTheRunIsShown(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Fails when: the document leaves out the end entry of the run, or does not show the run as delivered
	r, entries, end := delivered(t)
	got := readDoc(t, view.Fold(r, entries))
	if got.Run.ID != deliveredRun || got.Run.Status != "delivered" {
		t.Errorf("the document shows the run %q as %q, want %s as delivered", got.Run.ID, got.Run.Status, deliveredRun)
	}
	if n := len(got.Events); n != len(entries) || got.Events[n-1].Seq != end {
		t.Fatalf("the document shows %d events, want %d ending with the end of the run at seq %d", n, len(entries), end)
	}
}
