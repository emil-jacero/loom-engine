package kernel

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type scriptArtifact struct{ name, memory, content string }
type scriptReply struct {
	outcome string
	arts    []scriptArtifact
	out     map[string]any
}

// scripted answers each launch by step and by how often the step was launched.
type scripted struct {
	Runner
	says map[string][]scriptReply
	n    map[string]int
}

func (d *scripted) Launch(_ context.Context, _ string, s Step, _ []byte, _ Folders) ([]byte, error) {
	list := d.says[s.ID]
	i := min(d.n[s.ID], len(list)-1)
	d.n[s.ID]++
	r := list[i]
	arts := []any{}
	for _, a := range r.arts {
		m := map[string]any{"name": a.name, "media_type": "text/markdown", "content": fmt.Sprint(a.content, " ", d.n[s.ID]), "why": "t"}
		if a.memory != "" {
			m["memory"] = a.memory
		}
		arts = append(arts, m)
	}
	if r.outcome == "" {
		r.outcome = "done"
	}
	if r.out == nil {
		r.out = map[string]any{}
	}
	return json.Marshal(map[string]any{"outcome": r.outcome, "output": r.out, "artifacts": arts})
}

type scriptHarness struct {
	*harness
	wf  LoadedWorkflow
	run *scripted
}

func newScript(t *testing.T, src string, says map[string][]scriptReply) *scriptHarness {
	root := codeFolder(t)
	top := topology(t, src)
	for i, s := range top.Steps {
		if s.Kind != KindGate {
			top.Steps[i].Module = root + "/modules/last"
		}
	}
	h := &scriptHarness{newHarness(t, top, nil), LoadedWorkflow{Topology: top, Dir: root}, &scripted{says: says, n: map[string]int{}}}
	h.kernel.Runner = h.run
	return h
}
func (h *scriptHarness) begin(mem ...string) string {
	h.t.Helper()
	r := NewRun(NewRunID(), h.wf.Dir, "", h.wf.Topology, []byte(`{"question": "why?"}`))
	r.Memory = map[string]BoundMemory{}
	for _, m := range mem {
		r.Memory[m] = BoundMemory{Artifact: m}
	}
	if err := h.store.CreateRun(r); err != nil {
		h.t.Fatal(err)
	}
	h.drain()
	return r.ID
}
func (h *scriptHarness) kill(run string) {
	h.t.Helper()
	if _, err := h.store.Abandon(run, "test", ""); err != nil {
		h.t.Fatal(err)
	}
}
func (h *scriptHarness) on(g GoOn) string {
	h.t.Helper()
	r, err := h.store.GoOnFrom(g, h.wf)
	if err != nil {
		h.t.Fatal("REFUSED: ", err)
	}
	if err := h.store.CreateRun(r); err != nil {
		h.t.Fatal(err)
	}
	h.drain()
	return r.ID
}
func (h *scriptHarness) newest(a string) int {
	h.t.Helper()
	v, _, err := h.store.NewestThatCounts(a)
	if err != nil {
		h.t.Fatal(err)
	}
	return v.Number
}
func (h *scriptHarness) shown(run string) []ArtifactAt {
	h.t.Helper()
	gs, err := h.store.WaitingGates()
	if err != nil {
		h.t.Fatal(err)
	}
	for _, g := range gs {
		if g.Run == run {
			return g.About
		}
	}
	return nil
}

func md(names ...string) string {
	s := ""
	for i, n := range names {
		if i > 0 {
			s += ","
		}
		s += `{"name":"` + n + `","media_type":"text/markdown"}`
	}
	return "[" + s + "]"
}

const memXY = `"memory":{"mx":{"description":"d","write":true},"my":{"description":"d","write":true}}`

// The last visit wrote only what changed. The gate shows both.
func TestAGateShowsDraftsOfSeveralVisits(t *testing.T) {
	h := newScript(t, `{"schema":"loom.workflow/v1","name":"w","entry":"a",`+memXY+`,"steps":{
	 "a":{"kind":"agent","module":"./a","takes":[{"answer":"review"}],"gives":`+md("x.md", "y.md")+`,"max_visits":3,"on":{"done":"review"}},
	 "review":{"kind":"gate","gate_kind":"review","shows":["x.md","y.md"],"answers":["approve","revise"],"on":{"approve":"deliver","revise":"a"}}}}`,
		map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}, {"y.md", "my", "y"}}}, {arts: []scriptArtifact{{"x.md", "mx", "x"}}}}})
	r1 := h.begin("mx", "my")
	h.answer(r1, "revise", "x shorter")
	h.drain()
	h.kill(r1)
	r2 := h.on(GoOn{Run: r1, Step: "review"})
	t.Log("the gate shows", h.shown(r2))
	h.answer(r2, "approve", "")
	h.expect(r2, Delivered, "review")
	if x, y := h.newest("mx"), h.newest("my"); x != 2 || y != 1 {
		t.Errorf("X counts @%d, Y counts @%d; want 2 and 1, both shown and approved", x, y)
	}
}

const reportWF = `{"schema":"loom.workflow/v1","name":"w","entry":"a",` + memXY + `,"steps":{
	 "a":{"kind":"agent","module":"./a","takes":[],"gives":[{"name":"x.md","media_type":"text/markdown"},{"name":"sum.md","media_type":"text/markdown"}],"max_visits":3,"on":{"done":"review"}},
	 "review":{"kind":"gate","gate_kind":"review","shows":["x.md"],"answers":["approve","revise"],"on":{"approve":"report","revise":"a"}},
	 "report":{"kind":"agent","module":"./b","takes":[{"step":"a","name":"sum.md"},{"memory":"mx"}],"gives":[],"on":{"done":"deliver"}}}}`

func reportSays() map[string][]scriptReply {
	return map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}, {"sum.md", "", "s"}}}}, "report": {{outcome: "invalid"}, {}}}
}

func TestADraftStaysApprovedWhenALaterStepFails(t *testing.T) {
	t.Run("as it was", func(t *testing.T) {
		h := newScript(t, reportWF, reportSays())
		r1 := h.begin("mx")
		h.answer(r1, "approve", "")
		h.drain()
		h.expect(r1, Abandoned, "report")
		r2 := h.on(GoOn{Run: r1, Step: "report"})
		h.expect(r2, Delivered, "report")
		if n := h.newest("mx"); n != 1 {
			t.Errorf("X@%d counts, want 1", n)
		}
	})
	t.Run("another summary for the report", func(t *testing.T) {
		h := newScript(t, reportWF, reportSays())
		r1 := h.begin("mx")
		h.answer(r1, "approve", "")
		h.drain()
		r2 := h.on(GoOn{Run: r1, Step: "report", Things: map[string][]byte{"a/sum.md": []byte("mine")}})
		h.expect(r2, Delivered, "report")
		if n := h.newest("mx"); n != 1 {
			t.Errorf("X@%d counts, want 1: a person approved it, and only the summary was changed", n)
		}
	})
	t.Run("another memory for the report", func(t *testing.T) {
		h := newScript(t, reportWF, reportSays())
		r1 := h.begin("mx")
		h.answer(r1, "approve", "")
		h.drain()
		r2 := h.on(GoOn{Run: r1, Step: "report", Memory: map[string]BoundMemory{"mx": {Artifact: "other"}}})
		h.expect(r2, Delivered, "report")
		if n := h.newest("mx"); n != 1 {
			t.Errorf("X@%d counts, want 1 or a refusal", n)
		}
	})
}

const renderWF = `{"schema":"loom.workflow/v1","name":"w","entry":"a",` + memXY + `,"steps":{
	 "a":{"kind":"agent","module":"./a","takes":[],"gives":` + `[{"name":"x.md","media_type":"text/markdown"}]` + `,"on":{"done":"render"}},
	 "render":{"kind":"process","module":"./b","takes":[{"step":"a","name":"x.md"}],"gives":[{"name":"page.md","media_type":"text/markdown"}],"on":{"done":"review"}},
	 "review":{"kind":"gate","gate_kind":"review","shows":["page.md"],"answers":["approve"],"on":{"approve":"deliver"}}}}`

func renderSays() map[string][]scriptReply {
	return map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}}}}, "render": {{arts: []scriptArtifact{{"page.md", "", "p"}}}}}
}

func TestADraftThatAnotherStepRendered(t *testing.T) {
	t.Run("a newer one counts", func(t *testing.T) {
		h := newScript(t, renderWF, renderSays())
		r1 := h.begin("mx")
		h.kill(r1)
		r2 := h.begin("mx")
		h.answer(r2, "approve", "")
		if _, err := h.store.GoOnFrom(GoOn{Run: r1, Step: "review"}, h.wf); err == nil {
			t.Error("going on is not refused, and a yes to X@1 changes nothing: X@2 counts")
		}
		if _, _, err := h.store.CanChange(r1, "review", 0); err == nil {
			t.Error("CanChange does not refuse either")
		}
	})
	t.Run("a changed page", func(t *testing.T) {
		h := newScript(t, renderWF, renderSays())
		r1 := h.begin("mx")
		h.kill(r1)
		r, err := h.store.GoOnFrom(GoOn{Run: r1, Step: "review", Things: map[string][]byte{"render/page.md": []byte("other words")}}, h.wf)
		if err != nil {
			t.Skip("refused: ", err)
		}
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		h.answer(r.ID, "approve", "")
		if n := h.newest("mx"); n != 0 {
			t.Errorf("X@%d counts, and the person approved other words", n)
		}
	})
}

// A choice gate that asks with a thing of the step.
func TestADraftAtAChoiceThatAsksWithItsStep(t *testing.T) {
	src := `{"schema":"loom.workflow/v1","name":"w","entry":"a",` + memXY + `,"steps":{
	 "a":{"kind":"agent","module":"./a","takes":[],"gives":[{"name":"x.md","media_type":"text/markdown"},{"name":"asks","media_type":"application/json"}],"on":{"done":"review"}},
	 "review":{"kind":"gate","asks":{"step":"a","name":"asks"},"answers":["approve"],"on":{"approve":"deliver"}}}}`
	h := newScript(t, src, map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}}, out: map[string]any{"asks": map[string]string{"title": "Keep these notes?", "text": "x"}}}}})
	r1 := h.begin("mx")
	h.kill(r1)
	r2 := h.begin("mx")
	h.answer(r2, "approve", "")
	if _, err := h.store.GoOnFrom(GoOn{Run: r1, Step: "review"}, h.wf); err == nil {
		t.Error("not refused, and a yes to X@1 changes nothing: X@2 counts")
	}
}

// Two steps write the same artifact; the gate shows the one of the second.
func TestOfTwoStepsThatWriteTheLastDraftIsAskedAbout(t *testing.T) {
	src := `{"schema":"loom.workflow/v1","name":"w","entry":"a",` + memXY + `,"steps":{
	 "a":{"kind":"agent","module":"./a","takes":[],"gives":[{"name":"x.md","media_type":"text/markdown"}],"on":{"done":"polish"}},
	 "polish":{"kind":"agent","module":"./b","takes":[{"step":"a","name":"x.md"},{"answer":"review"}],"gives":[{"name":"x.md","media_type":"text/markdown"}],"max_visits":3,"on":{"done":"review"}},
	 "review":{"kind":"gate","gate_kind":"review","shows":["x.md"],"answers":["approve","revise"],"on":{"approve":"deliver","revise":"polish"}}}}`
	h := newScript(t, src, map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}}}}, "polish": {{arts: []scriptArtifact{{"x.md", "mx", "p"}}}}})
	r1 := h.begin("mx")
	h.kill(r1)
	r2 := h.on(GoOn{Run: r1, Step: "review"})
	h.answer(r2, "approve", "")
	if n := h.newest("mx"); n != 2 {
		t.Errorf("X@%d counts, want 2", n)
	}
	if _, err := h.store.GoOnFrom(GoOn{Run: r2, Step: "review"}, h.wf); err != nil {
		t.Errorf("X@2 is what the gate shows and nothing is newer: %v", err)
	}
}

const midWF = `{"schema":"loom.workflow/v1","name":"w","entry":"a",` + memXY + `,"steps":{
	 "a":{"kind":"agent","module":"./a","takes":[],"gives":[{"name":"x.md","media_type":"text/markdown"}],"on":{"done":"mid"}},
	 "mid":{"kind":"agent","module":"./b","takes":[{"input":"prompt"},{"step":"a","name":"x.md"}],"gives":[],"on":{"done":"review"}},
	 "review":{"kind":"gate","gate_kind":"review","shows":["x.md"],"answers":["approve"],"optional":true,"when_off":"approve","on":{"approve":"deliver"}}}}`

// The gate is off: nobody is asked.
func TestAGateThatIsOffAsksAboutNoDraft(t *testing.T) {
	h := newScript(t, midWF, map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}}}}, "mid": {{}}})
	on := h.wf.Topology
	off := on
	off.Steps = slices.Clone(off.Steps)
	if err := off.SwitchOff("review"); err != nil {
		t.Fatal(err)
	}
	h.wf.Topology = off
	r1 := h.begin("mx")
	h.expect(r1, Delivered, "review")
	r2 := h.begin("mx")
	h.expect(r2, Delivered, "review")
	h.wf.Topology = on
	if _, err := h.store.GoOnFrom(GoOn{Run: r1, Step: "mid"}, h.wf); err != nil {
		t.Errorf("no gate asks anybody, but: %v", err)
	}
	if _, err := h.store.GoOnFrom(GoOn{Run: r2, Step: "mid", Things: map[string][]byte{"a/x.md": []byte("mine")}}, h.wf); err != nil {
		t.Errorf("no gate asks anybody, but: %v", err)
	}
}

// Sent back, and then the run ends another way as delivered.
func TestADraftThatWasOnlySentBackDoesNotCount(t *testing.T) {
	src := `{"schema":"loom.workflow/v1","name":"w","entry":"plan",` + memXY + `,"steps":{
	 "plan":{"kind":"agent","module":"./b","takes":[{"answer":"review"}],"gives":[],"max_visits":3,"on":{"done":"a","escalate":"deliver"}},
	 "a":{"kind":"agent","module":"./a","takes":[],"gives":[{"name":"x.md","media_type":"text/markdown"}],"max_visits":3,"on":{"done":"review"}},
	 "review":{"kind":"gate","gate_kind":"review","shows":["x.md"],"answers":["approve","revise"],"on":{"approve":"deliver","revise":"plan"}}}}`
	h := newScript(t, src, map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}}}}, "plan": {{}, {outcome: "invalid"}, {outcome: "escalate"}}})
	r1 := h.begin("mx")
	h.answer(r1, "revise", "wrong")
	h.drain()
	h.expect(r1, Abandoned, "plan")
	r2 := h.on(GoOn{Run: r1, Step: "plan"})
	h.expect(r2, Delivered, "plan")
	if n := h.newest("mx"); n != 0 {
		t.Errorf("X@%d counts, and the only answer about it was revise", n)
	}
}

// A chain with a change of an older Loom in the middle.
func TestAChangeOfAnOlderLoomInAChainIsRefused(t *testing.T) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	r, err := h.store.GoOnFrom(GoOn{Run: first, Step: "review"}, h.wf)
	if err != nil {
		t.Fatal(err)
	}
	digest, _ := h.store.Artifacts.Put([]byte("my own words"))
	r.Changes = []Change{{What: "step/a/n.md", Thing: &ArtifactRef{Name: "n.md", MediaType: "text/markdown", Digest: digest, Why: "A test."}}}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.abandon(r.ID)
	r3, err := h.store.GoOnFrom(GoOn{Run: r.ID, Step: "review"}, h.wf)
	if err != nil {
		t.Skip("refused: ", err)
	}
	if err := h.store.CreateRun(r3); err != nil {
		t.Fatal(err)
	}
	h.answer(r3.ID, "approve", "")
	bound, _ := h.store.BindMemory(h.wf.Topology, "notes", "notes", 0)
	t.Errorf("going on was not refused, the person said yes, and notes@%d counts", bound.Revision)
}

// Random histories of the simple workflow against a model.
func TestWhatCountsInRandomHistories(t *testing.T) {
	for seed := range int64(60) {
		rnd := rand.New(rand.NewSource(seed))
		h := newDrafts(t)
		approved, refused, wentOn := 0, 0, 0
		var all []string
		all = append(all, h.draft())
		for range 25 {
			id := all[rnd.Intn(len(all))]
			r := h.get(id)
			switch {
			case rnd.Intn(5) == 0:
				d := NewRun(NewRunID(), h.wf.Dir, "", h.wf.Topology, []byte(`{"question": "why?"}`))
				d.Memory = map[string]BoundMemory{"notes": {Artifact: "notes"}}
				if err := h.store.CreateRun(d); err != nil {
					t.Fatal(err)
				}
				h.drain()
				all = append(all, d.ID)
			case r.Status == Waiting:
				gs, err := h.store.WaitingGates()
				if err != nil {
					t.Fatal(err)
				}
				i := slices.IndexFunc(gs, func(g WaitingGate) bool { return g.Run == id })
				switch rnd.Intn(4) {
				case 0:
					h.answer(id, "approve", "")
					approved = max(approved, gs[i].About[0].Revision)
				case 1:
					h.answer(id, "revise", "")
					h.drain()
				default:
					h.abandon(id)
				}
			case r.Status.Final():
				visits, _ := h.store.Visits(id)
				v := visits[rnd.Intn(len(visits))]
				g := GoOn{Run: id, Step: v.Step, Visit: v.Number}
				want := false
				if v.Step == "review" {
					// what that visit asks about: the last write before it
					hist, _ := h.store.History(id)
					n := 0
					for _, e := range hist {
						if e.Event == EventStepEnd && (v.End == 0 || e.Seq < v.End) {
							if ref, ok := thingOf(e, "n.md"); ok {
								n = ref.Revision
							}
						}
					}
					want = approved > n
				}
				nr, err := h.store.GoOnFrom(g, h.wf)
				if (err != nil) != want {
					t.Fatalf("seed %d: refused %v, want %v (counts %d)", seed, err, want, approved)
				}
				if _, _, err2 := h.store.CanChange(id, v.Step, v.Number); (err2 != nil) != want {
					t.Fatalf("seed %d: CanChange %v, want refused %v", seed, err2, want)
				}
				if err != nil {
					refused++
					continue
				}
				if err := h.store.CreateRun(nr); err != nil {
					t.Fatal(err)
				}
				h.drain()
				all = append(all, nr.ID)
				wentOn++
			}
			v, _, err := h.store.NewestThatCounts("notes")
			if err != nil || v.Number != approved {
				t.Fatalf("seed %d: notes@%d counts (%v), the model says %d", seed, v.Number, err, approved)
			}
		}
		_ = refused
	}
}

// How long it takes with n drafts that nobody approved.
func TestRvSpeedNewest(t *testing.T) {
	for _, n := range []int{100, 300, 1000} {
		for _, index := range []bool{false, true} {
			rvNewest(t, n, index)
		}
	}
}

func rvNewest(t *testing.T, n int, index bool) {
	h := newDrafts(t)
	first := h.draft()
	h.abandon(first)
	second := h.goOn(GoOn{Run: first})
	h.abandon(second)
	if index {
		h.store.db.Exec(`CREATE INDEX tv ON taken_visits (from_run, step)`)
	}
	tx, _ := h.store.db.Begin()
	for i := 2; i <= n; i++ {
		id := fmt.Sprint("r-", i)
		for _, q := range []string{
			`INSERT INTO runs SELECT '` + id + `', workflow, module, module_digest, topology, input, state, status, visits, launches, cut, created, updated FROM runs WHERE id = '` + first + `'`,
			`INSERT INTO taken_visits SELECT '` + id + `', seq, from_run, step, visit, counts FROM taken_visits WHERE run = '` + second + `'`,
			fmt.Sprintf(`INSERT INTO revisions (artifact, number, digest, media_type, maker, run, step, why, time) SELECT artifact, %d, digest, media_type, maker, '%s', step, why, time FROM revisions WHERE artifact='notes' AND number=1`, i, id),
		} {
			if _, err := tx.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	tx.Commit()
	at := time.Now()
	h.store.NewestThatCounts("notes")
	t.Logf("NewestThatCounts over %d drafts that do not count, index %v: %v", n, index, time.Since(at))
	at = time.Now()
	h.store.Revisions("notes")
	t.Logf("of that Revisions: %v", time.Since(at))
}

// An inner run that writes: the gate is inside, and the person goes on from it.
func TestADraftOfAnInnerRun(t *testing.T) {
	root := t.TempDir()
	for _, m := range []string{"rate", "sort"} {
		writeLocalModule(t, filepath.Join(root, "modules", m), m, "# "+m+"\n")
	}
	writeFile(t, filepath.Join(root, "item", "workflow.json"), `{"schema":"loom.workflow/v1","name":"item","entry":"a","memory":{"mx":{"description":"d","write":true}},"steps":{
	 "a":{"kind":"agent","module":"../modules/rate","takes":[{"input":"question"},{"memory":"mx"},{"answer":"check"}],"gives":[{"name":"x.md","media_type":"text/markdown"}],"max_visits":3,"on":{"done":"check"}},
	 "check":{"kind":"gate","gate_kind":"review","shows":["x.md"],"answers":["approve","revise"],"on":{"approve":"deliver","revise":"a"}}}}`)
	writeFile(t, filepath.Join(root, "list", "workflow.json"), `{"schema":"loom.workflow/v1","name":"list","entry":"in","memory":{"mx":{"description":"d","write":true}},"steps":{
	 "in":{"kind":"workflow","workflow":"item","inputs":{"question":{"input":"question"}},"memory":{"mx":"mx"},"gives":[],"on":{"done":"last"}},
	 "last":{"kind":"gate","answers":["approve"],"on":{"approve":"deliver"}}}}`)
	outer, err := LoadWorkflow(filepath.Join(root, "list"))
	if err != nil {
		t.Fatal(err)
	}
	item, err := LoadWorkflow(filepath.Join(root, "item"))
	if err != nil {
		t.Fatal(err)
	}
	h := &scriptHarness{newHarness(t, outer.Topology, nil), outer, &scripted{says: map[string][]scriptReply{"a": {{arts: []scriptArtifact{{"x.md", "mx", "x"}}}}}, n: map[string]int{}}}
	h.kernel.Runner = h.run
	r1 := h.begin("mx")
	in := h.inner(r1)[0].Run
	h.expect(in, Waiting, "check")
	h.kill(r1)
	h.expect(in, Abandoned, "check")
	h.wf = item
	r2 := h.on(GoOn{Run: in, Step: "check", WithChanges: true})
	h.answer(r2, "approve", "")
	h.expect(r2, Delivered, "check")
	if n := h.newest("mx"); n != 1 {
		t.Errorf("inner draft approved in a run that goes on: mx@%d counts, want 1", n)
	}
	// The outer run goes on from the workflow step: a new inner run.
	h.wf = outer
	r3 := h.on(GoOn{Run: r1, Step: "in", WithChanges: true})
	in3 := h.inner(r3)[0].Run
	h.answer(in3, "approve", "")
	h.drain()
	h.expect(r3, Waiting, "last")
	t.Log("counts while the outer run waits:", h.newest("mx"))
	h.kill(r3)
	r4 := h.on(GoOn{Run: r3, Step: "last", WithChanges: true})
	h.answer(r4, "approve", "")
	if n := h.newest("mx"); n != 2 {
		t.Errorf("mx@%d counts, want 2", n)
	}
}
