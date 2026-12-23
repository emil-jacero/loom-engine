package kernel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func declaredReplies() map[string][]reply {
	return map[string][]reply{
		"scope": {{out: `{"outcome": "done", "output": {"angles": ["first"]}, "artifacts": [
			{"name": "plan.md", "media_type": "text/markdown", "content": "# The plan\n", "why": "The plan."}]}`}},
		"research": {{out: `{"outcome": "done", "output": {"findings": ["found"]}, "artifacts": [
			{"name": "sources/a.html", "media_type": "text/html", "content": "<p>a</p>", "why": "A page."}]}`}},
		"write": {{out: `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "report.md", "media_type": "text/markdown", "content": "# R\n", "why": "The report."}]}`}},
	}
}

// bundleOf returns the bundle of the nth launch, without the id of the run.
func (h *harness) bundleOf(n int) map[string]any {
	h.t.Helper()
	var b map[string]any
	if err := json.Unmarshal([]byte(h.runner.calls[n].bundle), &b); err != nil {
		h.t.Fatal(err)
	}
	delete(b, "run")
	return b
}

func asJSON(t *testing.T, src string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(src), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestTheBundleHoldsOnlyWhatTheStepTakes(t *testing.T) {
	h := newHarness(t, topology(t, contractManifest), declaredReplies())
	r := h.start()
	h.drain()
	h.answer(r.ID, "revise", "narrower")
	h.drain()
	h.answer(r.ID, "approve", "good")
	h.drain()
	h.expect(r.ID, Delivered, "write")

	revise := `{"step": "plan", "answer": "revise", "comment": "narrower"}`
	approve := `{"step": "plan", "answer": "approve", "comment": "good"}`
	for n, want := range []string{
		// Nothing is there yet to take but the question.
		`{"step": "scope", "input": {"question": "why?"}, "outputs": {}}`,
		`{"step": "scope", "input": {"question": "why?"}, "outputs": {"scope": {"angles": ["first"]}},
			"answer": ` + revise + `, "answers": {"plan": ` + revise + `}}`,
		// research takes no answer.
		`{"step": "research", "input": {"question": "why?"}, "outputs": {"scope": {"angles": ["first"]}}}`,
		// write takes no question and nothing of scope.
		`{"step": "write", "input": {}, "outputs": {"research": {"findings": ["found"]}},
			"answer": ` + approve + `, "answers": {"plan": ` + approve + `}}`,
	} {
		if got := h.bundleOf(n); !reflect.DeepEqual(got, asJSON(t, want)) {
			t.Errorf("bundle %d is\n%v\nwant\n%v", n+1, got, asJSON(t, want))
		}
	}
}

func TestAStepTakesFiles(t *testing.T) {
	src := strings.Replace(contractManifest, `{"step": "research", "name": "findings"}`, `{"step": "research", "name": "sources/*"}, {"step": "scope", "name": "plan.md"}`, 1)
	h := newHarness(t, topology(t, src), declaredReplies())
	r := h.start()
	h.drain()
	h.answer(r.ID, "approve", "")
	h.drain()
	got := h.bundleOf(2)
	want := asJSON(t, `{"scope": {"plan.md": {"media_type": "text/markdown", "content": "# The plan\n"}},
		"research": {"sources/a.html": {"media_type": "text/html", "content": "<p>a</p>"}}}`)
	if !reflect.DeepEqual(got["files"], any(want)) || len(got["outputs"].(map[string]any)) != 0 {
		t.Errorf("the bundle holds the files %v and the outputs %v", got["files"], got["outputs"])
	}
}

// Only the last visit of a step that ended as done counts, so a member that
// it left out is not filled from an earlier visit.
func TestATakeReadsTheLastDoneVisit(t *testing.T) {
	src := strings.Replace(contractManifest, `{"step": "scope", "name": "angles"}],
      "gives": [{"name": "angles", "media_type": "application/json"}`, `{"step": "scope", "name": "angles"}, {"step": "scope", "name": "note"}],
      "gives": [{"name": "note", "media_type": "application/json"}, {"name": "angles", "media_type": "application/json"}`, 1)
	replies := declaredReplies()
	replies["scope"] = []reply{ok(`{"angles": ["first"], "note": "only once"}`), ok(`{"angles": ["second"]}`)}
	h := newHarness(t, topology(t, src), replies)
	r := h.start()
	for range 2 {
		h.drain()
		h.answer(r.ID, "revise", "")
	}
	h.drain()
	if got, want := h.bundleOf(2)["outputs"], any(asJSON(t, `{"scope": {"angles": ["second"]}}`)); !reflect.DeepEqual(got, want) {
		t.Errorf("the third visit of scope got %v, want %v", got, want)
	}
}

// answers holds each gate that the step takes, and answer the newest of them.
func TestAStepTakesTheAnswersOfTwoGates(t *testing.T) {
	h := newHarness(t, topology(t, string(manifestOf(
		`{"id": "a", "kind": "gate", "answers": ["yes"]}, {"id": "b", "kind": "gate", "answers": ["go"]}, {"id": "c", "kind": "gate", "answers": ["on"]},
		 {"id": "work", "kind": "agent", "module": "./modules/work", "takes": [{"answer": "b"}, {"answer": "a"}], "gives": []}`))),
		map[string][]reply{"work": {ok(`{}`)}})
	r := h.start()
	h.answer(r.ID, "yes", "")
	h.answer(r.ID, "go", "")
	h.answer(r.ID, "on", "")
	h.drain()
	b := h.bundleOf(0)
	want := asJSON(t, `{"a": {"step": "a", "answer": "yes", "comment": ""}, "b": {"step": "b", "answer": "go", "comment": ""}}`)
	if !reflect.DeepEqual(b["answers"], any(want)) || !reflect.DeepEqual(b["answer"], want["b"]) {
		t.Errorf("the bundle holds the answers %v and the answer %v", b["answers"], b["answer"])
	}
}

// A memory that the step does not take is not in its bundle.
func TestAStepGetsOnlyTheMemoryItTakes(t *testing.T) {
	h := newHarness(t, topology(t, contractManifest), declaredReplies())
	digest, err := h.kernel.Artifacts.Put([]byte("lessons"))
	if err != nil {
		t.Fatal(err)
	}
	r := NewRun(NewRunID(), "module", "digest", h.runner.top, []byte(`{"question": "why?", "prompt": "be brief"}`))
	r.Memory = map[string]BoundMemory{"recall": {Artifact: "team", Revision: 1, Digest: digest}}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.answer(r.ID, "approve", "")
	h.drain()
	if got, _ := h.bundleOf(0)["memory"].(map[string]any); got["recall"] == nil {
		t.Errorf("scope takes the memory and got %v", got)
	}
	for n := range 3 {
		b := h.bundleOf(n)
		if _, ok := b["memory"]; ok && n > 0 {
			t.Errorf("%v takes no memory and got %v", b["step"], b["memory"])
		}
		if _, ok := b["input"].(map[string]any)["prompt"]; ok {
			t.Errorf("%v takes no prompt and got it", b["step"])
		}
	}
}

// A run that was stored before steps declared anything keeps the bundle that
// it had, and may hand over anything.
func TestARunFromBeforeTheTakesGoesOn(t *testing.T) {
	h := newHarness(t, topology(t, contractManifest), declaredReplies())
	for i := range h.runner.top.Steps {
		h.runner.top.Steps[i].Takes, h.runner.top.Steps[i].Gives = nil, nil
	}
	r := h.start()
	h.drain()
	h.open()
	h.answer(r.ID, "approve", "good")
	h.drain()
	h.expect(r.ID, Delivered, "write")
	want := asJSON(t, `{"step": "write", "input": {"question": "why?"},
		"outputs": {"scope": {"angles": ["first"]}, "research": {"findings": ["found"]}},
		"answer": {"step": "plan", "answer": "approve", "comment": "good"}}`)
	if got := h.bundleOf(2); !reflect.DeepEqual(got, want) {
		t.Errorf("write got\n%v\nwant\n%v", got, want)
	}
}
