package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// stubRunner does what the modules of workflows/stub do, without Dagger.
type stubRunner struct {
	Runner
	launched []string // the steps, in the order of their launches
	bundles  map[string][]byte
}

func (f *stubRunner) Launch(_ context.Context, _ string, s Step, raw []byte, _ Folders) ([]byte, error) {
	f.launched = append(f.launched, s.ID)
	if f.bundles == nil {
		f.bundles = map[string][]byte{}
	}
	f.bundles[s.ID] = raw
	var b struct {
		Input   map[string]string
		Outputs map[string]map[string]any
		Answer  struct{ Answer, Comment string }
		Memory  map[string]struct{ Content string }
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	env := map[string]any{"outcome": "done"}
	file := func(name, content string) {
		env["artifacts"] = []any{map[string]any{"name": name, "media_type": "text/markdown", "content": content, "why": "A test."}}
	}
	switch s.ID {
	case "scope":
		angle := "about " + b.Input["question"] + b.Answer.Comment + b.Memory["recall"].Content
		env["output"] = map[string]any{"angles": []string{angle}}
		file("plan.md", "# "+angle)
	case "research":
		env["output"] = map[string]any{"findings": []string{fmt.Sprint("found ", b.Outputs["scope"]["angles"])}}
	case "write":
		env["output"] = map[string]any{"title": "T"}
		file("report.md", b.Input["question"]+": "+fmt.Sprint(b.Outputs["research"]["findings"]))
	default:
		return nil, errors.New("no such step " + s.ID)
	}
	return json.Marshal(env)
}

// stubHarness is a kernel with a run of workflows/stub that has ended: the
// plan was sent back once and then approved.
type stubHarness struct {
	*harness
	stub *stubRunner
	wf   LoadedWorkflow
	old  string
}

func newStub(t *testing.T, dir string) *stubHarness {
	t.Helper()
	wf, err := LoadWorkflow(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := &stubHarness{harness: newHarness(t, wf.Topology, nil), stub: &stubRunner{}, wf: wf}
	h.kernel.Runner = h.stub
	r := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	r.Modules = wf.Modules
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.old = r.ID
	h.drain()
	h.answer(r.ID, "revise", " narrower")
	h.drain()
	h.answer(r.ID, "approve", "good")
	h.drain()
	h.expect(r.ID, Delivered, "write")
	h.stub.launched = nil
	return h
}

// reopen opens the store again, as a kernel that starts does.
func (h *stubHarness) reopen() {
	h.open()
	h.kernel.Runner = h.stub
}

// from makes and creates the run that goes on as g says.
func (h *stubHarness) from(g GoOn) Run {
	h.t.Helper()
	r, err := h.goOnFrom(g)
	if err != nil {
		h.t.Fatal(err)
	}
	return r
}

func (h *stubHarness) goOnFrom(g GoOn) (Run, error) {
	if g.Run == "" {
		g.Run = h.old
	}
	r, err := h.store.GoOnFrom(g, h.wf)
	if err != nil {
		return Run{}, err
	}
	return r, h.store.CreateRun(r)
}

// toEnd approves every gate until the run has ended.
func (h *stubHarness) toEnd(id string) {
	h.t.Helper()
	for range 5 {
		h.drain()
		if h.get(id).Status != Waiting {
			break
		}
		h.answer(id, "approve", "good")
	}
	h.expect(id, Delivered, "write")
}

// report returns the text of the report of a run.
func (h *stubHarness) report(id string) string {
	h.t.Helper()
	history, err := h.store.History(id)
	if err != nil {
		h.t.Fatal(err)
	}
	things, err := deliveredThings(history)
	if err != nil {
		h.t.Fatal(err)
	}
	content, err := os.ReadFile(h.store.Artifacts.Path(things["report.md"].Digest))
	if err != nil {
		h.t.Fatal(err)
	}
	return string(content)
}

// everything returns all that the store holds of a run.
func (h *stubHarness) everything(id string) string {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	revisions, err := h.store.RunRevisions(id)
	if err != nil {
		h.t.Fatal(err)
	}
	all, err := json.Marshal([]any{h.get(id), entries, revisions})
	if err != nil {
		h.t.Fatal(err)
	}
	return string(all)
}

// theVisits are the visits of the run of a stubHarness, in order.
var theVisits = []struct {
	step  string
	visit int
	kind  string
}{{"scope", 1, KindAgent}, {"plan", 1, KindGate}, {"scope", 2, KindAgent}, {"plan", 2, KindGate}, {"research", 1, KindAgent}, {"write", 1, KindAgent}}

func stubDir(t *testing.T) string { return filepath.Join("..", "..", "workflows", "stub") }

func TestARunGoesOnFromEachOfItsVisits(t *testing.T) {
	h := newStub(t, stubDir(t))
	before, oldVisits := h.everything(h.old), h.visits(h.old)
	oldReport := h.report(h.old)
	for i, at := range theVisits {
		t.Run(fmt.Sprintf("%s %d", at.step, at.visit), func(t *testing.T) {
			h.t, h.harness.t = t, t
			h.stub.launched = nil
			r := h.from(GoOn{Step: at.step, Visit: at.visit})
			want := Ready
			if at.kind == KindGate {
				want = Waiting
			}
			h.expect(r.ID, want, at.step)
			if got := h.get(r.ID).Visits[at.step]; got != at.visit {
				t.Errorf("the run counts %d visits of %s, want %d", got, at.step, at.visit)
			}

			// The visits before are those of the old run, and nothing of them
			// is launched or written again.
			visits, err := h.store.Visits(r.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(visits) != i+1 {
				t.Fatalf("the run has %d visits, want %d: %+v", len(visits), i+1, visits)
			}
			for j, v := range visits {
				from := h.old
				if j == i {
					from = r.ID
				}
				if v.Step != theVisits[j].step || v.Number != theVisits[j].visit || v.Run != from {
					t.Errorf("the visit %d is %+v, want %v of the run %s", j+1, v, theVisits[j], from)
				}
			}
			if at.visit == 1 && at.step == "scope" {
				// It goes the short way: no revise this time.
				h.toEnd(r.ID)
				if !slices.Equal(h.stub.launched, []string{"scope", "research", "write"}) {
					t.Errorf("launched %v", h.stub.launched)
				}
				return
			}
			if at.step == "plan" && at.visit == 1 {
				h.answer(r.ID, "revise", " narrower")
			}
			h.toEnd(r.ID)
			var launched []string
			for _, v := range theVisits[i:] {
				if v.kind != KindGate {
					launched = append(launched, v.step)
				}
			}
			if !slices.Equal(h.stub.launched, launched) {
				t.Errorf("launched %v, want %v", h.stub.launched, launched)
			}
			if got := h.report(r.ID); got != oldReport {
				t.Errorf("the report is %q, want %q as before", got, oldReport)
			}
			// Nothing changed, so each visit was made from the same things.
			if at.kind != KindGate {
				got := h.visits(r.ID)
				want := oldVisits[len(oldVisits)-len(got):]
				if got[0].Digest == "" || got[0].Digest != want[0].Digest {
					t.Errorf("the visit of %s differs from the old one in %v", got[0].Step, differ(want[0].Made, got[0].Made))
				}
			}
			for _, e := range h.events(r.ID) {
				if strings.HasPrefix(e, EventChange) {
					t.Errorf("the run names a change: %s", e)
				}
			}
			if after := h.everything(h.old); after != before {
				t.Error("the old run has changed")
			}
		})
	}
}

func TestEachKindOfChange(t *testing.T) {
	h := newStub(t, stubDir(t))
	before := h.everything(h.old)
	digest, err := h.store.Artifacts.Put([]byte(" with lessons"))
	if err != nil {
		t.Fatal(err)
	}
	lessons := BoundMemory{Artifact: "lessons", Revision: 1, Digest: digest}
	for _, c := range []struct {
		name string
		g    GoOn
		what string
		part string // what the digest of the first visit differs in
		want string // the report
	}{
		{"the question", GoOn{Step: "write", Inputs: map[string]string{"question": "how?"}}, "input/question", "input/question",
			"how?: [found [about why? narrower]]"},
		{"a memory", GoOn{Step: "scope", Memory: map[string]BoundMemory{"recall": lessons}}, "memory/recall", "memory/recall",
			"why?: [found [about why? narrower with lessons]]"},
		{"data that a step gave", GoOn{Step: "research", Things: map[string][]byte{"scope/angles": []byte(`["a better one"]`)}}, "step/scope/angles", "step/scope/angles",
			"why?: [found [a better one]]"},
		{"what a person said", GoOn{Step: "scope", Comments: map[string]string{"plan": " wider"}}, "answer/plan", "answer/plan",
			"why?: [found [about why? wider]]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h.t, h.harness.t = t, t
			r := h.from(c.g)
			h.toEnd(r.ID)
			if got := h.report(r.ID); got != c.want {
				t.Errorf("the report is %q, want %q", got, c.want)
			}
			entries, err := h.store.Journal(r.ID)
			if err != nil {
				t.Fatal(err)
			}
			changes, err := ReadChanges(r.ID, entries)
			if err != nil {
				t.Fatal(err)
			}
			if len(changes) != 1 || changes[0].What != c.what {
				t.Errorf("the run says that %+v changed, want %s", changes, c.what)
			}
			got := h.visits(r.ID)[0]
			for _, v := range h.visits(h.old) {
				if v.Step == got.Step && v.Made.Visit == got.Made.Visit {
					if d := differ(v.Made, got.Made); !slices.Equal(d, []string{c.part}) {
						t.Errorf("the visit differs in %v, want in %s alone", d, c.part)
					}
				}
			}
			if h.everything(h.old) != before {
				t.Error("the old run has changed")
			}
		})
	}
}

// A changed file stands at the gate that shows it, as an artifact of the new
// run. One that did not change is that of the old run.
func TestAGateShowsWhatTheRunTookOver(t *testing.T) {
	h := newStub(t, stubDir(t))
	same := h.from(GoOn{Step: "plan"})
	other := h.from(GoOn{Step: "plan", Things: map[string][]byte{"scope/plan.md": []byte("# mine")}})
	gates, err := h.store.WaitingGates()
	if err != nil {
		t.Fatal(err)
	}
	about := map[string][]ArtifactAt{}
	for _, g := range gates {
		about[g.Run] = g.About
	}
	want := map[string][]ArtifactAt{same.ID: {{h.old + "/plan.md", 2}}, other.ID: {{other.ID + "/plan.md", 1}}}
	if !reflect.DeepEqual(about, want) {
		t.Errorf("the gates show %v, want %v", about, want)
	}
	revs, err := h.store.Revisions(other.ID + "/plan.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 1 || revs[0].Maker != MakerPerson || revs[0].Kind != "plan" || !strings.Contains(revs[0].Why, h.old) {
		t.Errorf("the changed plan is %+v, want one of the person, of the kind plan, that names the old run", revs)
	}
}

// A run can go on from a run that itself went on, from its own visits and
// from those that it took over.
func TestARunGoesOnFromARunThatWentOn(t *testing.T) {
	h := newStub(t, stubDir(t))
	second := h.from(GoOn{Step: "research", Things: map[string][]byte{"scope/angles": []byte(`["a better one"]`)}})
	h.toEnd(second.ID)

	third := h.from(GoOn{Run: second.ID, Step: "write"})
	fourth := h.from(GoOn{Run: second.ID, Step: "research"})
	h.stub.launched = nil
	for _, r := range []Run{third, fourth} {
		h.toEnd(r.ID)
		if got, want := h.report(r.ID), "why?: [found [a better one]]"; got != want {
			t.Errorf("the report is %q, want %q: the change of the second run counts", got, want)
		}
	}
	if !slices.Equal(h.stub.launched, []string{"research", "write", "write"}) && !slices.Equal(h.stub.launched, []string{"write", "research", "write"}) {
		t.Errorf("launched %v", h.stub.launched)
	}
	visits, err := h.store.Visits(third.ID)
	if err != nil {
		t.Fatal(err)
	}
	var runs []string
	for _, v := range visits {
		runs = append(runs, v.Run)
	}
	if want := []string{h.old, h.old, h.old, h.old, second.ID, third.ID}; !slices.Equal(runs, want) {
		t.Errorf("the visits are of the runs %v, want %v", runs, want)
	}
	// The second run changed the plan after this visit, so it does not count.
	fifth := h.from(GoOn{Run: second.ID, Step: "scope"})
	h.toEnd(fifth.ID)
	if got, want := h.report(fifth.ID), "why?: [found [about why? narrower]]"; got != want {
		t.Errorf("the report is %q, want %q", got, want)
	}
}

func TestWhatCannotGoOn(t *testing.T) {
	h := newStub(t, stubDir(t))
	open := NewRun(NewRunID(), h.wf.Dir, h.wf.Digest, h.wf.Topology, []byte(`{"question": "why?"}`))
	early := NewRun(NewRunID(), h.wf.Dir, h.wf.Digest, h.wf.Topology, []byte(`{"question": "why?"}`))
	silent := h.wf.Topology
	silent.Steps = slices.Clone(silent.Steps)
	for i := range silent.Steps {
		silent.Steps[i].Takes = nil
	}
	old := NewRun(NewRunID(), h.wf.Dir, h.wf.Digest, silent, []byte(`{"question": "why?"}`))
	for _, r := range []Run{early, old, open} {
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{early.ID, old.ID} {
		if _, err := h.store.Abandon(id, ByCLI, ""); err != nil {
			t.Fatal(err)
		}
	}
	list := NewRun(NewRunID(), h.wf.Dir, "", Topology{Name: "old", Steps: []Step{{ID: "scope", Kind: KindAgent}}}, []byte(`{"question": "why?"}`))
	list.State, list.Status = "scope", Delivered
	if err := h.store.CreateRun(list); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		g    GoOn
		want string
	}{
		{"a run that is open", GoOn{Run: open.ID, Step: "scope"}, "only a run that has ended"},
		{"a run that never came there", GoOn{Run: early.ID, Step: "write"}, `never came to a step "write" (it came to: scope)`},
		{"a visit that it does not have", GoOn{Step: "scope", Visit: 3}, "no visit 3 of the step scope (its last one is 2)"},
		{"steps that say nothing", GoOn{Run: old.ID, Step: "scope"}, "from before steps said what they take in"},
		{"the old list of steps", GoOn{Run: list.ID, Step: "scope"}, "from before workflow.json"},
		{"a change that no step takes", GoOn{Step: "research", Inputs: map[string]string{"prompt": "x"}}, "no step from research on takes input/prompt"},
		{"a change of what comes later", GoOn{Step: "research", Things: map[string][]byte{"research/findings": []byte(`[]`)}}, `no step "research" gave anything before research`},
		{"data that is no JSON", GoOn{Step: "research", Things: map[string][]byte{"scope/angles": []byte(`[`)}}, "no JSON"},
		{"a thing that the step did not give", GoOn{Step: "research", Things: map[string][]byte{"scope/angels": []byte(`[]`)}}, `gave no "angels"`},
		{"a gate that nobody answered", GoOn{Step: "scope", Visit: 1, Comments: map[string]string{"plan": "x"}}, `nobody answered at "plan" before scope`},
		{"an input that no run has", GoOn{Step: "scope", Inputs: map[string]string{"mood": "x"}}, `no input "mood"`},
		{"a day that is none", GoOn{Step: "scope", Inputs: map[string]string{"today": "tomorrow"}}, `the day "tomorrow"`},
		{"no question", GoOn{Step: "scope", Inputs: map[string]string{"question": " "}}, "needs a question"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := h.goOnFrom(c.g)
			if !errors.Is(err, ErrCannotGoOn) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("the error is %v, want one that says %q", err, c.want)
			}
		})
	}
	if _, err := h.goOnFrom(GoOn{Run: "r-none", Step: "scope"}); !errors.Is(err, ErrRunNotFound) {
		t.Errorf("the error of an unknown run is %v", err)
	}
	// A run that was abandoned goes on from the step at which it stood.
	r := h.from(GoOn{Run: early.ID, Step: "scope"})
	h.expect(r.ID, Ready, "scope")
}

// A run from before the day was an input goes on with the day of its start.
func TestARunFromBeforeTheDayKeepsTheDayOfItsStart(t *testing.T) {
	h := newStub(t, stubDir(t))
	h.clockAt(time.Date(2026, 5, 6, 12, 0, 0, 0, time.Local))
	old := NewRun(NewRunID(), h.wf.Dir, h.wf.Digest, h.wf.Topology, []byte(`{"question": "why?"}`))
	if err := h.store.CreateRun(old); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.Abandon(old.ID, ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	h.clockAt(time.Date(2027, 1, 31, 12, 0, 0, 0, time.Local))
	r := h.from(GoOn{Run: old.ID, Step: "scope"})
	if got := string(h.get(r.ID).Input); got != `{"question":"why?","today":"2026-05-06"}` {
		t.Errorf("the input is %s", got)
	}
}

// Loom keeps no copy of a workflow, so one that has changed is refused until
// the person says that they want it. A module that a module calls counts too.
func TestAChangedWorkflowIsRefusedUntilThePersonSaysSo(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"workflows/stub", "modules/plannotator"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join("..", "..", dir))); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, "workflows/stub")
	h := newStub(t, dir)
	writeCode(t, dir, "modules/write/src/extra.txt", "new\n")
	var err error
	if h.wf, err = LoadWorkflow(dir); err != nil {
		t.Fatal(err)
	}
	var changed *ChangedWorkflow
	_, err = h.goOnFrom(GoOn{Step: "research"})
	if !errors.As(err, &changed) || !slices.Equal(changed.Steps, []string{"write"}) || !errors.Is(err, ErrCannotGoOn) {
		t.Fatalf("the error is %v, want one that names the step write", err)
	}
	r := h.from(GoOn{Step: "research", WithChanges: true})
	entries, err := h.store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if from := ReadFrom(entries); from == nil || !from.WithChanges || from.Run != h.old || from.Step != "research" || from.Visit != 1 {
		t.Errorf("the run says that it goes on from %+v", from)
	}
	h.toEnd(r.ID)
}

// The kernel is killed at each of its writes while a run goes on from a step,
// before the write and after it. The next kernel ends the run, and nothing
// before that step is launched.
func TestARunThatGoesOnSurvivesAKillAtEachWrite(t *testing.T) {
	killed := map[string]int{}
	for i := range 20 {
		at, after := i/2+1, i%2 == 1
		h := newStub(t, stubDir(t))
		r := h.from(GoOn{Step: "research", Things: map[string][]byte{"scope/angles": []byte(`["a better one"]`)}})
		store := &killedStore{SQLite: h.store, at: at, after: after}
		h.kernel.Store = store
		if err := h.kernel.Serve(context.Background(), 0, true); err != nil && !errors.Is(err, errKilled) {
			t.Fatal(err)
		}
		killed[store.last]++
		h.reopen()
		h.toEnd(r.ID)
		if got, want := h.report(r.ID), "why?: [found [a better one]]"; got != want {
			t.Errorf("killed at the write %d (%s): the report is %q, want %q", at, store.last, got, want)
		}
		if slices.Contains(h.stub.launched, "scope") {
			t.Errorf("killed at the write %d (%s): launched %v", at, store.last, h.stub.launched)
		}
	}
	for _, w := range []string{"Requeue", "Begin", "Finish", ""} {
		if killed[w] == 0 {
			t.Errorf("no kernel was killed at %q: %v", w, killed)
		}
	}
}

// A start that fails in the middle leaves nothing behind.
func TestAStartThatFailsLeavesNoRun(t *testing.T) {
	h := newStub(t, stubDir(t))
	r, err := h.store.GoOnFrom(GoOn{Run: h.old, Step: "research", Things: map[string][]byte{"scope/angles": []byte(`[]`)}}, h.wf)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.db.Exec(`CREATE TRIGGER no_change BEFORE INSERT ON journal WHEN NEW.event = 'loom.change' BEGIN SELECT RAISE(ABORT, 'killed'); END`); err != nil {
		t.Fatal(err)
	}
	if err := h.store.CreateRun(r); err == nil {
		t.Fatal("the run was created")
	}
	var rows int
	if err := h.store.db.QueryRow(`SELECT (SELECT COUNT(*) FROM runs WHERE id = ?1) + (SELECT COUNT(*) FROM taken_visits WHERE run = ?1) + (SELECT COUNT(*) FROM journal WHERE run_id = ?1)`, r.ID).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("the store holds %d rows of the run, %v", rows, err)
	}
}

// A person who goes on from a gate wants to answer it, also when it was off.
func TestARunGoesOnFromAGateThatWasOff(t *testing.T) {
	h := newStub(t, stubDir(t))
	i := slices.IndexFunc(h.wf.Topology.Steps, func(s Step) bool { return s.ID == "plan" })
	h.wf.Topology.Steps[i].Optional, h.wf.Topology.Steps[i].WhenOff = true, "approve"
	off := h.wf.Topology
	off.Steps = slices.Clone(off.Steps)
	if err := off.SwitchOff("plan"); err != nil {
		t.Fatal(err)
	}
	old := NewRun(NewRunID(), h.wf.Dir, h.wf.Digest, off, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	if err := h.store.CreateRun(old); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(old.ID, Delivered, "write")

	r := h.from(GoOn{Run: old.ID, Step: "plan"})
	h.drain()
	h.expect(r.ID, Waiting, "plan")
	h.answer(r.ID, "revise", " narrower")
	h.toEnd(r.ID)
	if got, want := h.report(r.ID), "why?: [found [about why? narrower]]"; got != want {
		t.Errorf("the report is %q, want %q", got, want)
	}
	// From another step the gate stays off.
	r = h.from(GoOn{Run: old.ID, Step: "scope"})
	h.drain()
	h.expect(r.ID, Delivered, "write")
}

// memoryRunner writes a file through the memory notes in its step a, and
// keeps what the step b is given.
type memoryRunner struct {
	Runner
	bundle string
}

func (m *memoryRunner) Launch(_ context.Context, _ string, s Step, raw []byte, _ Folders) ([]byte, error) {
	env := map[string]any{"outcome": "done", "output": map[string]any{}}
	if s.ID == "a" {
		env["artifacts"] = []any{map[string]any{"name": "n.md", "media_type": "text/markdown", "content": "old notes", "why": "A test.", "memory": "notes"}}
	} else {
		m.bundle = string(raw)
	}
	return json.Marshal(env)
}

// What a step wrote through a memory can be changed as anything else that it
// gave. The changed thing is an artifact of the new run, and the one that the
// memory names keeps its revisions.
func TestAThingThatWentIntoAMemoryCanBeChanged(t *testing.T) {
	root := codeFolder(t)
	top := topology(t, `{"schema":"loom.workflow/v1","name":"w","entry":"a","memory":{"notes":{"description":"d","write":true}},"steps":{
		"a":{"kind":"agent","module":"./a","takes":[],"gives":[{"name":"n.md","media_type":"text/markdown"}],"on":{"done":"b"}},
		"b":{"kind":"agent","module":"./b","takes":[{"step":"a","name":"n.md"}],"gives":[],"on":{"done":"deliver"}}}}`)
	for i := range top.Steps {
		top.Steps[i].Module = root + "/modules/last"
	}
	h, runner := newHarness(t, top, nil), &memoryRunner{}
	h.kernel.Runner = runner
	old := NewRun(NewRunID(), root, "", top, []byte(`{"question": "why?"}`))
	old.Memory = map[string]BoundMemory{"notes": {Artifact: "notes"}}
	if err := h.store.CreateRun(old); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(old.ID, Delivered, "b")

	_, things, err := h.store.CanChange(old.ID, "b", 0)
	if err != nil || len(things) != 1 || things[0].What != "step/a/n.md" || things[0].Text != "old notes" {
		t.Fatalf("a person can change %+v, %v", things, err)
	}
	r, err := h.store.GoOnFrom(GoOn{Run: old.ID, Step: "b", Things: map[string][]byte{"a/n.md": []byte("new notes")}}, LoadedWorkflow{Topology: top, Dir: root})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(r.ID, Delivered, "b")
	if !strings.Contains(runner.bundle, `"new notes"`) {
		t.Errorf("the step b is given %s, want the changed notes", runner.bundle)
	}
	for id, n := range map[string]int{"notes": 1, r.ID + "/n.md": 1} {
		if revs, err := h.store.Revisions(id); err != nil || len(revs) != n {
			t.Errorf("%s has the revisions %+v, %v, want %d", id, revs, err, n)
		}
	}
}

// The question of a workflow with a snapshot names what was frozen, so no
// person can change it, and it is not offered.
func TestAFrozenQuestionIsNotOffered(t *testing.T) {
	q := []Take{{Input: InputQuestion}}
	top := Topology{Schema: SchemaV1, Name: "w", Entry: "a", Steps: []Step{{ID: "a", Kind: KindAgent, Module: codeFolder(t) + "/modules/last", Takes: q, On: map[string]string{"done": TerminalDeliver}}}}
	for name, snapshot := range map[string]*Snapshot{"none": nil, "one": {Description: "d"}} {
		top.Snapshot = snapshot
		h := newHarness(t, top, map[string][]reply{"last": {ok(`{}`)}})
		r := h.start()
		h.drain()
		_, things, err := h.store.CanChange(r.ID, "a", 0)
		if err != nil {
			t.Fatal(err)
		}
		offered := slices.ContainsFunc(things, func(x Taken) bool { return x.What == "input/question" })
		if offered != (snapshot == nil) {
			t.Errorf("with the snapshot %s a person can change %+v", name, things)
		}
	}
}

// The fields of an answer change one by one, and must be those of the form.
func TestTheFieldsOfAnAnswerCanBeChanged(t *testing.T) {
	top := topology(t, budgetForm)
	for i := range top.Steps {
		if top.Steps[i].Kind == KindAgent {
			top.Steps[i].Module, top.Steps[i].Takes = codeFolder(t)+"/modules/"+top.Steps[i].ID, []Take{}
			writeCode(t, top.Steps[i].Module, "main.py", "code\n")
		}
		if top.Steps[i].ID == "write" {
			top.Steps[i].Takes = []Take{{Answer: "decide"}}
		}
	}
	h := newHarness(t, top, map[string][]reply{"scope": {ok(`{"plan": "p"}`)}, "write": {ok(`{"title": "T"}`), ok(`{"title": "T"}`)}})
	old := h.start()
	h.drain()
	if _, err := h.store.AnswerGate(old.ID, GateAnswer{Method: MethodCommand, Answer: "go", Fields: fieldsOf(t, `{"budget": 5, "model": "large"}`)}); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(old.ID, Delivered, "write")

	wf := LoadedWorkflow{Topology: top, Dir: old.Module, Digest: old.ModuleDigest}
	g := GoOn{Run: old.ID, Step: "write", Fields: map[string]map[string]json.RawMessage{"decide": fieldsOf(t, `{"budget": "much"}`)}}
	if _, err := h.store.GoOnFrom(g, wf); !errors.Is(err, ErrCannotGoOn) {
		t.Errorf("a budget that is no number: %v", err)
	}
	g.Fields["decide"] = fieldsOf(t, `{"budget": 9}`)
	r, err := h.store.GoOnFrom(g, wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(r.ID, Delivered, "write")
	answer, _ := h.lastBundleAnswer()
	if want := map[string]any{"budget": 9.0, "model": "large"}; !reflect.DeepEqual(answer["fields"], want) {
		t.Errorf("the step write is given the answer %v, want the fields %v", answer, want)
	}
}

// A gate that asks with the words of a step, and shows a file of it, does so
// with those that the run took over, and with a change of them, also when the
// step ended as ask and no other step takes them.
func TestAGateAsksWithWhatTheRunTookOver(t *testing.T) {
	module := codeFolder(t) + "/modules/last"
	top := Topology{Schema: SchemaV1, Name: "w", Entry: "file", Steps: []Step{
		{ID: "file", Kind: KindAgent, Module: module, Takes: []Take{}, Gives: []Give{{Name: "asks", MediaType: JSONMediaType}, {Name: "q.md", MediaType: "text/markdown"}}, On: map[string]string{"ask": "check"}},
		{ID: "check", Kind: KindGate, GateKind: GateReview, Shows: []string{"q.md"}, Answers: []string{"approve"}, Asks: &Take{Step: "file", Name: "asks"}, On: map[string]string{"approve": TerminalDeliver}}}}
	h := newHarness(t, top, map[string][]reply{"last": {{out: `{"outcome": "ask", "output": {"asks": {"title": "Old?", "text": "old"}}, "artifacts": [{"name": "q.md", "media_type": "text/markdown", "content": "old", "why": "A test."}]}`}}})
	old := h.start()
	h.drain()
	h.answer(old.ID, "approve", "")
	h.expect(old.ID, Delivered, "check")
	for want, things := range map[string]map[string][]byte{"Old?": nil, "New?": {"file/asks": []byte(`{"title": "New?", "text": "new"}`), "file/q.md": []byte("new")}} {
		r, err := h.store.GoOnFrom(GoOn{Run: old.ID, Step: "check", Things: things}, LoadedWorkflow{Topology: top, Dir: old.Module, Digest: old.ModuleDigest})
		if err != nil {
			t.Fatal(err)
		}
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		gates, err := h.store.WaitingGates()
		if err != nil {
			t.Fatal(err)
		}
		about := ArtifactAt{old.ID + "/q.md", 1}
		if things != nil {
			about.Artifact = r.ID + "/q.md"
		}
		if len(gates) != 1 || gates[0].Title != want || !slices.Equal(gates[0].About, []ArtifactAt{about}) {
			t.Errorf("the gate asks %+v, want %q", gates, want)
		}
		if _, err := h.store.Abandon(r.ID, ByCLI, ""); err != nil {
			t.Fatal(err)
		}
	}
}

// Nothing takes plan.md of the stub, so a better plan written there changes no
// report. The person is told so, and where to change the plan.
func TestAThingThatIsOnlyShownSaysSo(t *testing.T) {
	h := newStub(t, stubDir(t))
	_, things, err := h.store.CanChange(h.old, "plan", 0)
	if err != nil || len(things) != 1 || things[0].What != "step/scope/plan.md" {
		t.Fatalf("a person can change %+v, %v", things, err)
	}
	if note := things[0].Note; !strings.Contains(note, "No later step takes this in") || !strings.Contains(note, "go on from research") || !strings.Contains(note, "angles of scope") {
		t.Errorf("the note says %q", note)
	}
	_, things, err = h.store.CanChange(h.old, "research", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range things {
		if x.Note != "" {
			t.Errorf("%s is taken in, and its note says %q", x.What, x.Note)
		}
	}
}
