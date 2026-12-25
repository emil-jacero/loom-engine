package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// draftRunner is the step of a workflow like recall: each launch writes the
// next draft through the memory notes.
type draftRunner struct {
	Runner
	drafts int
	silent bool // the next launches write nothing
}

func (d *draftRunner) Launch(context.Context, string, Step, []byte, Folders) ([]byte, error) {
	if d.silent {
		return []byte(`{"outcome": "done", "output": {}}`), nil
	}
	d.drafts++
	return json.Marshal(map[string]any{"outcome": "done", "output": map[string]any{}, "artifacts": []any{map[string]any{
		"name": "n.md", "media_type": "text/markdown", "content": fmt.Sprint("draft ", d.drafts), "why": "A test.", "memory": "notes"}}})
}

// draftHarness holds runs of a workflow whose draft counts after the answer
// approve at its gate, as the lessons of recall do.
type draftHarness struct {
	*harness
	wf LoadedWorkflow
}

func newDrafts(t *testing.T) *draftHarness {
	root := codeFolder(t)
	top := topology(t, `{"schema":"loom.workflow/v1","name":"w","entry":"a","memory":{"notes":{"description":"d","write":true}},"steps":{
		"a":{"kind":"agent","module":"./a","takes":[{"memory":"notes"},{"answer":"review"}],"gives":[{"name":"n.md","media_type":"text/markdown"}],"max_visits":3,"on":{"done":"review"}},
		"review":{"kind":"gate","gate_kind":"review","shows":["n.md"],"answers":["approve","revise"],"on":{"approve":"deliver","revise":"a"}}}}`)
	for i, s := range top.Steps {
		if s.Kind != KindGate {
			top.Steps[i].Module = root + "/modules/last"
		}
	}
	h := &draftHarness{newHarness(t, top, nil), LoadedWorkflow{Topology: top, Dir: root}}
	h.kernel.Runner = &draftRunner{}
	return h
}

// draft starts a run and works until it waits at the gate.
func (h *draftHarness) draft() string {
	h.t.Helper()
	r := NewRun(NewRunID(), h.wf.Dir, "", h.wf.Topology, []byte(`{"question": "why?"}`))
	r.Memory = map[string]BoundMemory{"notes": h.newest()}
	if err := h.store.CreateRun(r); err != nil {
		h.t.Fatal(err)
	}
	h.drain()
	h.expect(r.ID, Waiting, "review")
	return r.ID
}

// newest is what a start binds: the newest revision of notes that counts.
func (h *draftHarness) newest() BoundMemory {
	h.t.Helper()
	m, err := h.store.BindMemory(h.wf.Topology, "notes", "notes", 0)
	if err != nil {
		h.t.Fatal(err)
	}
	return m
}

func (h *draftHarness) abandon(run string) {
	h.t.Helper()
	if _, err := h.store.Abandon(run, "test", ""); err != nil {
		h.t.Fatal(err)
	}
}

// goOn goes on from the gate of a run that has ended.
func (h *draftHarness) goOn(g GoOn) string {
	h.t.Helper()
	g.Step = "review"
	r, err := h.store.GoOnFrom(g, h.wf)
	if err != nil {
		h.t.Fatal(err)
	}
	if err := h.store.CreateRun(r); err != nil {
		h.t.Fatal(err)
	}
	h.drain()
	return r.ID
}

// counts wants the revision of notes that a new run gets, and 0 for none.
func (h *draftHarness) counts(when string, want int) {
	h.t.Helper()
	bound, err := h.store.BindMemory(h.wf.Topology, "notes", "notes", 0)
	if err != nil || bound.Revision != want {
		h.t.Errorf("%s: a new run gets revision %d (%v), want %d", when, bound.Revision, err, want)
	}
}

// Scenario: A person approves in a run that goes on
func TestADraftCountsWhenItIsApprovedInARunThatGoesOn(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	h.counts("the run was abandoned", 0)

	second := h.goOn(GoOn{Run: first})
	h.counts("the run that goes on waits", 0)
	h.abandon(second)
	h.counts("the run that goes on was abandoned too", 0)

	// The third one takes the draft over from the first, through the second.
	third := h.goOn(GoOn{Run: second})
	h.answer(third, "approve", "")
	h.expect(third, Delivered, "review")
	h.counts("a person approved it", 1)
	if v, ok, err := h.store.NewestThatCounts("notes"); err != nil || !ok || v.Run != first || v.Digest == "" {
		t.Errorf("the revision that counts is %+v, %v, %v, want the one of %s", v, ok, err, first)
	}
	if revs, err := h.store.Revisions("notes"); err != nil || len(revs) != 1 {
		t.Errorf("notes has the revisions %+v, %v, want the one draft", revs, err)
	}
}

// refuses wants that nobody can go on from the gate as g says, and that the
// screen of the viewer says so too when it is not about a change.
func (h *draftHarness) refuses(g GoOn, why string) {
	h.t.Helper()
	g.Step = "review"
	_, err := h.store.GoOnFrom(g, h.wf)
	if !errors.Is(err, ErrCannotGoOn) || !strings.Contains(err.Error(), why) {
		h.t.Errorf("to go on from the gate gives %v, want a refusal with %q", err, why)
	}
	if g.Things == nil && g.Memory == nil {
		if _, _, err := h.store.CanChange(g.Run, "review", g.Visit); !errors.Is(err, ErrCannotGoOn) || !strings.Contains(err.Error(), why) {
			h.t.Errorf("what can be changed at the gate gives %v, want a refusal with %q", err, why)
		}
	}
}

// Scenario: Another draft than the last one
func TestOnlyTheDraftThatThePersonApprovedCounts(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.answer(first, "revise", "shorter")
	h.drain()
	h.expect(first, Waiting, "review")
	h.abandon(first)

	second := h.goOn(GoOn{Run: first, Visit: 1})
	h.answer(second, "approve", "")
	h.counts("a person approved the first draft and not the second", 1)

	// The second draft does not start from the first, which counts now.
	h.refuses(GoOn{Run: first, Visit: 2}, "notes@1 counts by now")
}

// The next visit wrote no draft, so the gate shows the one of before again. A
// yes is one to what it shows.
func TestAnOlderDraftThatTheGateShowsAgainCounts(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	h.kernel.Runner.(*draftRunner).silent = true
	second := h.goOn(GoOn{Run: first})
	h.answer(second, "revise", "look again")
	h.drain()
	h.abandon(second)
	third := h.goOn(GoOn{Run: second})
	gates, err := h.store.WaitingGates()
	if err != nil || len(gates) != 1 || !slices.Equal(gates[0].About, []ArtifactAt{{"notes", 1}}) {
		t.Errorf("the gate shows %+v, %v, want notes@1", gates, err)
	}
	h.answer(third, "approve", "")
	h.counts("a person approved what the gate showed", 1)
}

// Scenario: A changed draft
func TestADraftCannotBeChangedBeforeTheGateThatAsksAboutIt(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	h.refuses(GoOn{Run: first, Things: map[string][]byte{"a/n.md": []byte("my own words")}}, "not to a changed step/a/n.md")
	h.refuses(GoOn{Run: first, Memory: map[string]BoundMemory{"notes": {Artifact: "others"}}}, "not be bound to notes any more")
	if _, things, err := h.store.CanChange(first, "review", 0); err != nil || len(things) != 0 {
		t.Errorf("the screen offers %+v, %v, want nothing to change", things, err)
	}
	h.counts("nobody approved anything", 0)
}

// Scenario: A newer revision counts already
func TestAYesThatWouldChangeNothingIsRefused(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	h.answer(h.draft(), "approve", "")
	h.counts("a later run was delivered", 2)
	h.refuses(GoOn{Run: first}, "@2 is newer and counts already")
	h.refuses(GoOn{Run: first}, "loom artifact edit notes")
	// From the step itself a new draft is written, so that a yes counts.
	r, err := h.store.GoOnFrom(GoOn{Run: first, Step: "a", Memory: map[string]BoundMemory{"notes": h.newest()}}, h.wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.answer(r.ID, "approve", "")
	h.counts("a person approved a new draft", 3)
}

// A run stored by a Loom from before the refusals could change a draft, or
// what the gate showed of it, and be delivered. Nobody approved the draft
// there.
func TestAChangedDraftOfAnOlderLoomDoesNotCount(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	r, err := h.store.GoOnFrom(GoOn{Run: first, Step: "review"}, h.wf)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := h.store.Artifacts.Put([]byte("my own words"))
	if err != nil {
		t.Fatal(err)
	}
	r.Changes = []Change{{What: "step/a/n.md", Thing: &ArtifactRef{Name: "n.md", MediaType: "text/markdown", Digest: digest, Why: "A test."}}}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.answer(r.ID, "approve", "")
	h.expect(r.ID, Delivered, "review")
	h.counts("a person approved other words", 0)
}

// Scenario: The step would start from an older revision
func TestAStepThatWritesAnewStartsFromTheNewestThatCounts(t *testing.T) {
	// Fails when: a yes in a run that goes on takes away what a person approved in between
	h := newDrafts(t)
	first := h.draft()
	h.answer(first, "approve", "")
	refused := func(when string, g GoOn) {
		t.Helper()
		g.Run, g.Step = first, "a"
		if _, err := h.store.GoOnFrom(g, h.wf); !errors.Is(err, ErrCannotGoOn) || !strings.Contains(err.Error(), "--memory notes=notes") {
			t.Errorf("%s: %v, want a refusal that names --memory notes=notes", when, err)
		}
	}
	refused("its own draft counts", GoOn{})
	h.answer(h.draft(), "approve", "")
	refused("a later one counts", GoOn{})
	old, err := h.store.BindMemory(h.wf.Topology, "notes", "notes", 1)
	if err != nil {
		t.Fatal(err)
	}
	refused("an older one was named", GoOn{Memory: map[string]BoundMemory{"notes": old}})
	if _, err := h.store.GoOnFrom(GoOn{Run: first, Step: "a", Memory: map[string]BoundMemory{"notes": h.newest()}}, h.wf); err != nil {
		t.Errorf("with the newest one: %v", err)
	}
	// The newest that counts is still the one that the run read.
	last := h.draft()
	h.abandon(last)
	if _, err := h.store.GoOnFrom(GoOn{Run: last, Step: "a"}, h.wf); err != nil {
		t.Errorf("nothing newer counts: %v", err)
	}
}

// Scenario: The draft starts from an older revision
func TestADraftFromAnOlderRevisionIsNotApproved(t *testing.T) {
	// Fails when: a draft with the higher number, made before the other was approved, takes its place
	h := newDrafts(t)
	early, late := h.draft(), h.draft()
	h.abandon(late)
	h.answer(early, "approve", "")
	h.counts("the first was approved", 1)
	h.refuses(GoOn{Run: late}, "notes@1 counts by now")
	h.refuses(GoOn{Run: late, Memory: map[string]BoundMemory{"notes": h.newest()}}, "notes@1 counts by now")
	// The one that counts can be asked about again, and sent back.
	again := h.goOn(GoOn{Run: early})
	h.answer(again, "revise", "shorter")
	h.drain()
	h.expect(again, Waiting, "review")
}

// canned holds the envelope of each step.
type canned map[string]string

func (c canned) Launch(_ context.Context, _ string, s Step, _ []byte, _ Folders) ([]byte, error) {
	return []byte(c[s.ID]), nil
}

// Scenario: A step that only reads
// In advisories the step match reads the memory score, and file writes it. The
// score that counts is newer than the one that the first run read.
func TestAdvisoriesGoesOnFromEachStepWhenANewerScoreCounts(t *testing.T) {
	// Fails when: a step that reads a memory, and does not write it, is refused
	wf, err := LoadWorkflow("../../workflows/advisories")
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, nil)
	h.kernel.Runner = canned{
		"match": `{"outcome": "done", "output": {"match": {}, "says": "s"}}`,
		"score": `{"outcome": "done", "output": {"score": {}, "said": []}}`,
		"file": `{"outcome": "ask", "output": {"says": "s", "asks": {"title": "t", "text": "x"}}, "artifacts": [
			{"name": "question.txt", "media_type": "text/plain", "content": "q", "why": "t"},
			{"name": "score.json", "media_type": "application/json", "content": "{\"severity\": \"low\", \"package\": \"p\", \"advisory\": \"a\", \"affects\": \"s\", \"why\": \"w\"}", "why": "t", "memory": "score"}]}`}
	start := func() string {
		m, err := h.store.BindMemory(wf.Topology, "score", "score-1", 0)
		if err != nil {
			t.Fatal(err)
		}
		r := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "{}"}`))
		r.Memory = map[string]BoundMemory{"score": m}
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		h.drain()
		h.expect(r.ID, Waiting, "check")
		return r.ID
	}
	first := start()
	h.answer(first, "approve", "")
	h.answer(start(), "approve", "")
	for _, step := range []string{"match", "score", "file"} {
		if _, err := h.store.GoOnFrom(GoOn{Run: first, Step: step}, wf); err != nil {
			t.Errorf("from %s: %v", step, err)
		}
	}
}
