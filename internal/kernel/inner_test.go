package kernel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// itemWorkflow is the workflow inside: it rates its question and has a gate.
const itemWorkflow = `{
  "schema": "loom.workflow/v1",
  "name": "item",
  "entry": "rate",
  "steps": {
    "rate": {"kind": "process", "module": "../modules/rate",
      "takes": [{"input": "question"}, {"input": "prompt"}],
      "gives": [{"name": "score", "media_type": "application/json"}, {"name": "note.md", "media_type": "text/markdown"}],
      "on": {"done": "check"}},
    "check": {"kind": "gate", "answers": ["approve", "reject"], "on": {"approve": "deliver", "reject": "abandon"}}
  }
}`

// listWorkflow starts the workflow item once and then sorts.
const listWorkflow = `{
  "schema": "loom.workflow/v1",
  "name": "list",
  "entry": "score",
  "steps": {
    "score": {"kind": "workflow", "workflow": "item",
      "inputs": {"question": {"input": "question"}},
      "gives": [{"name": "score", "media_type": "application/json"}, {"name": "note.md", "media_type": "text/markdown"}],
      "on": {"done": "sort"}},
    "sort": {"kind": "process", "module": "../modules/sort",
      "takes": [{"step": "score", "name": "score"}, {"step": "score", "name": "note.md"}],
      "gives": [{"name": "sorted", "media_type": "application/json"}],
      "on": {"done": "deliver"}}
  }
}`

// writeWorkflows writes workflow folders beside each other, each from its
// manifest, and the modules rate and sort. It returns their root.
func writeWorkflows(t *testing.T, manifests map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for _, m := range []string{"rate", "sort"} {
		writeLocalModule(t, filepath.Join(root, "modules", m), m, "# "+m+"\n")
	}
	for name, src := range manifests {
		writeFile(t, filepath.Join(root, name, "workflow.json"), src)
	}
	return root
}

func loadList(t *testing.T, list, item string) (LoadedWorkflow, error) {
	t.Helper()
	return LoadWorkflow(filepath.Join(writeWorkflows(t, map[string]string{"list": list, "item": item}), "list"))
}

func rated(score string) reply {
	return reply{out: `{"outcome": "done", "output": {"score": ` + score + `}, "artifacts": [{"name": "note.md", "media_type": "text/markdown", "content": "a note", "why": "a test"}]}`}
}

// innerHarness is a harness with the workflow list, whose inner workflow is
// item, and one run of it that has started.
func innerHarness(t *testing.T, list, item string, replies map[string][]reply) (*harness, Run) {
	t.Helper()
	wf, err := loadList(t, list, item)
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, replies)
	return h, h.start()
}

func (h *harness) inner(run string) []InnerRun {
	h.t.Helper()
	runs, err := h.store.InnerRuns(run)
	if err != nil {
		h.t.Fatal(err)
	}
	return runs
}

func (h *harness) lastStep(run string) (outcome, reason string) {
	h.t.Helper()
	entries, err := h.store.Journal(run)
	if err != nil {
		h.t.Fatal(err)
	}
	e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventStepEnd })
	if !ok {
		h.t.Fatalf("run %s: no step has ended", run)
	}
	var attrs struct{ Outcome, Error string }
	if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
		h.t.Fatal(err)
	}
	return attrs.Outcome, attrs.Error
}

func TestAWorkflowStepStartsARunWaitsAndGivesWhatItDelivered(t *testing.T) {
	h, r := innerHarness(t, listWorkflow, itemWorkflow, map[string][]reply{"rate": {rated("7")}, "sort": {ok(`{"sorted": [7]}`)}})
	h.drain()
	h.expect(r.ID, Inside, "score")
	runs := h.inner(r.ID)
	if len(runs) != 1 || runs[0].Status != Waiting || runs[0].State != "check" {
		t.Fatalf("inner runs = %+v, want one that waits at its gate", runs)
	}
	in := runs[0].Run

	// The inner run got its question as an artifact that the outer step made,
	// and no prompt, because nobody gave one.
	took, err := h.store.TookIn(in)
	if err != nil || len(took) != 1 || took[0].Artifact != in+"/question" || took[0].Maker != MakerRun || took[0].Run != r.ID || took[0].Step != "score" {
		t.Errorf("took in = %+v, %v, want the question that the step score made", took, err)
	}
	if b := h.runner.calls[0].bundle; !strings.Contains(b, `"question":"why?"`) || strings.Contains(b, "prompt") {
		t.Errorf("the inner step got %s, want the question of the outer run alone", b)
	}
	// The run start record of the inner run names its parent and who is behind it.
	var attrs struct {
		Parent    Parent `json:"parent"`
		StartedBy Actor  `json:"started_by"`
	}
	if err := json.Unmarshal(runStartEntry(t, h.store, in).Attrs, &attrs); err != nil {
		t.Fatal(err)
	}
	if want := (Parent{Run: r.ID, Step: "score", Visit: 1}); attrs.Parent != want {
		t.Errorf("parent = %+v, want %+v", attrs.Parent, want)
	}
	if by := attrs.StartedBy; by.Kind != ActorLaunch || by.Name != "run/"+r.ID+"/step/score/visit/1/launch/1" || by.For == nil || *by.For != LocalPerson {
		t.Errorf("started by %+v, want the launch of the step, for the person", by)
	}

	// The gate is answered like any other.
	h.answer(in, "approve", "")
	h.drain()
	h.expect(in, Delivered, "check")
	h.expect(r.ID, Delivered, "sort")
	b := h.runner.calls[1].bundle
	if !strings.Contains(b, `"score":7`) || !strings.Contains(b, `"content":"a note"`) {
		t.Errorf("the next step got %s, want what the inner run delivered", b)
	}
	want := []string{"loom.run.start score", "loom.step.start score", "loom.inner_run.start score", "loom.step.end score",
		"loom.step.start sort", "loom.step.end sort", "loom.run.end sort"}
	if got := h.events(r.ID); !slices.Equal(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
	revs, err := h.store.RunRevisions(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, v := range revs {
		names = append(names, v.Artifact)
	}
	for _, n := range []string{"score", "note.md", "sorted"} {
		if !slices.Contains(names, r.ID+"/"+n) {
			t.Errorf("the outer run has the artifacts %v, want %s too", names, n)
		}
	}
}

func TestAnInnerRunThatIsNotDeliveredFailsTheStep(t *testing.T) {
	for name, c := range map[string]struct {
		rate reply
		end  func(h *harness, in string)
		want string
	}{
		"rejected at its gate": {rated("7"), func(h *harness, in string) { h.answer(in, "reject", "") }, "the answer at check was reject"},
		"abandoned by a person": {rated("7"), func(h *harness, in string) {
			if _, err := h.store.Abandon(in, ByCLI, "not this one"); err != nil {
				h.t.Fatal(err)
			}
		}, "a person ended it: not this one"},
		"failed in a step": {reply{out: `{"outcome": "invalid", "error": "no such advisory"}`}, func(*harness, string) {}, "rate ended as invalid: no such advisory"},
	} {
		t.Run(name, func(t *testing.T) {
			h, r := innerHarness(t, listWorkflow, itemWorkflow, map[string][]reply{"rate": {c.rate}})
			h.drain()
			in := h.inner(r.ID)[0].Run
			c.end(h, in)
			h.drain()
			h.expect(r.ID, Abandoned, "score")
			outcome, reason := h.lastStep(r.ID)
			if outcome != string(Invalid) || !strings.Contains(reason, in) || !strings.Contains(reason, c.want) {
				t.Errorf("the step ended as %s: %s\nwant invalid, with the run %s and %q", outcome, reason, in, c.want)
			}
		})
	}
}

func TestAWorkflowStepMayHandOverLessThanItGivesLikeAnyOtherStep(t *testing.T) {
	// The inner workflow has a way to deliver that passes by the step that
	// gives the note.
	item := strings.Replace(itemWorkflow, `"on": {"done": "check"}}`, `"on": {"done": "check"}},
    "write": {"kind": "process", "module": "../modules/write", "takes": [], "gives": [{"name": "extra", "media_type": "application/json"}], "on": {"done": "deliver"}}`, 1)
	item = strings.Replace(item, `"approve": "deliver"`, `"approve": "deliver", "more": "write"`, 1)
	item = strings.Replace(item, `"answers": ["approve"`, `"answers": ["more", "approve"`, 1)
	list := strings.Replace(listWorkflow, `"gives": [{"name": "score", "media_type": "application/json"}, `, `"gives": [{"name": "score", "media_type": "application/json"}, {"name": "extra", "media_type": "application/json"}, `, 1)
	root := writeWorkflows(t, map[string]string{"list": list, "item": item})
	writeLocalModule(t, filepath.Join(root, "modules", "write"), "write", "# write\n")
	wf, err := LoadWorkflow(filepath.Join(root, "list"))
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, map[string][]reply{"rate": {rated("7")}, "sort": {ok(`{"sorted": [7]}`)}})
	r := h.start()
	h.drain()
	h.answer(h.inner(r.ID)[0].Run, "approve", "")
	h.drain()
	h.expect(r.ID, Delivered, "sort")
	if b := h.runner.calls[1].bundle; strings.Contains(b, "extra") || !strings.Contains(b, `"score":7`) {
		t.Errorf("the next step got %s, want the score and nothing named extra", b)
	}
}

func TestAnInnerRunKeepsTheWorkflowFromTheStartOfTheOuterRun(t *testing.T) {
	root := writeWorkflows(t, map[string]string{"list": listWorkflow, "item": itemWorkflow})
	wf, err := LoadWorkflow(filepath.Join(root, "list"))
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, map[string][]reply{"rate": {rated("7")}})
	r := h.start()
	if err := os.RemoveAll(filepath.Join(root, "item")); err != nil {
		t.Fatal(err)
	}
	h.open()
	h.drain()
	in := h.get(h.inner(r.ID)[0].Run)
	if in.Workflow != "item" || in.ModuleDigest != wf.Topology.Steps[0].Inner.Digest {
		t.Errorf("inner run = %s with the digest %s, want item as it was at the start", in.Workflow, in.ModuleDigest)
	}
	h.expect(in.ID, Waiting, "check")
}

func TestTheDigestOfAWorkflowCoversTheWorkflowInside(t *testing.T) {
	before, err := loadList(t, listWorkflow, itemWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	after, err := loadList(t, listWorkflow, strings.Replace(itemWorkflow, `"reject": "abandon"`, `"reject": "deliver"`, 1))
	if err != nil {
		t.Fatal(err)
	}
	if before.Digest == after.Digest {
		t.Error("the digest of list did not change with the workflow item")
	}
}

func TestLoadWorkflowRefusesAWorkflowStepThatCannotWork(t *testing.T) {
	toList := func(from, to string) func(l, i string) (string, string) {
		return func(l, i string) (string, string) { return strings.Replace(l, from, to, 1), i }
	}
	toItem := func(from, to string) func(l, i string) (string, string) {
		return func(l, i string) (string, string) { return l, strings.Replace(i, from, to, 1) }
	}
	for name, c := range map[string]struct {
		change func(l, i string) (string, string)
		want   string
	}{
		"itself":                 {toList(`"workflow": "item"`, `"workflow": "list"`), `workflow: "list" contains itself: list -> list`},
		"unknown workflow":       {toList(`"workflow": "item"`, `"workflow": "other"`), `there is no workflow "other"`},
		"no question":            {toList(`{"question": {"input": "question"}}`, `{"prompt": {"input": "question"}}`), "question"},
		"unknown input":          {toList(`{"question": {"input": "question"}}`, `{"question": {"input": "question"}, "colour": {"input": "question"}}`), "colour"},
		"takes":                  {toList(`"inputs":`, `"takes": [], "inputs":`), "takes"},
		"a give not given there": {toItem(`{"name": "score"`, `{"name": "rank"`), `gives "score", which no step there gives`},
		"an unknown memory":      {toList(`"gives": [{"name": "score"`, `"memory": {"notes": "notes"}, "gives": [{"name": "score"`), `declares no memory "notes"`},
		"more grants than the step": {toItem(`"takes": [{"input": "question"}, {"input": "prompt"}]`, `"grants": [{"hosts": ["example.com"]}], "takes": [{"input": "question"}, {"input": "prompt"}]`),
			`may read from the host "example.com", and this step may not`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadList(t, first(c.change(listWorkflow, itemWorkflow)), second(c.change(listWorkflow, itemWorkflow)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v\nwant one with %q", err, c.want)
			}
		})
	}
}

func first(a, _ string) string  { return a }
func second(_, b string) string { return b }

func TestAWorkflowThatContainsItselfThroughAnotherIsRefused(t *testing.T) {
	item := `{"schema": "loom.workflow/v1", "name": "item", "entry": "again", "steps": {
	  "again": {"kind": "workflow", "workflow": "list", "inputs": {"question": {"input": "question"}},
	    "gives": [{"name": "score", "media_type": "application/json"}, {"name": "note.md", "media_type": "text/markdown"}], "on": {"done": "deliver"}}}}`
	_, err := loadList(t, listWorkflow, item)
	if err == nil || !strings.Contains(err.Error(), `"list" contains itself: list -> item -> list`) {
		t.Errorf("error = %v, want one that shows the way back to list", err)
	}
}
