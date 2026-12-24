package kernel

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// codeFolder writes a repository with the modules first and last, which both
// use the local package lib, and first calls the module tools through a
// generated client.
func codeFolder(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range map[string]string{
		"modules/first/pyproject.toml":                                    "[tool.uv.sources]\nlib = { path = \"../lib\" }\n",
		"modules/first/main.py":                                           "first\n",
		"modules/first/clients/tools/src/dagger_clients/tools/_target.py": "REF = \"/modules/tools\"\n",
		"modules/last/pyproject.toml":                                     "[tool.uv.sources]\nlib = { path = \"../lib\" }\n",
		"modules/last/main.py":                                            "last\n",
		"modules/lib/lib.py":                                              "lib\n",
		"modules/tools/pyproject.toml":                                    "\n",
		"modules/tools/main.py":                                           "tools\n",
	} {
		writeCode(t, root, name, content)
	}
	return root
}

func writeCode(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// withCodeIn puts the modules of a topology into root.
func withCodeIn(top Topology, root string) Topology {
	top.Steps = slices.Clone(top.Steps)
	for i, s := range top.Steps {
		if s.Module != "" {
			top.Steps[i].Module = filepath.Join(root, s.Module)
		}
	}
	return top
}

// twoSteps goes from first to last, which takes what first gave and what the
// person said between them.
const twoSteps = `{"id": "one", "kind": "agent", "module": "./modules/first", "takes": [{"input": "question"}, {"input": "today"}],
	"gives": [{"name": "x", "media_type": "application/json"}, {"name": "x.md", "media_type": "text/markdown"}]},
	{"id": "ask", "kind": "gate", "answers": ["yes"]},
	{"id": "two", "kind": "agent", "module": "./modules/last", "gives": [],
	 "takes": [{"step": "one", "name": "x"}, {"step": "one", "name": "x.md"}, {"answer": "ask"}]}`

func twoReplies() map[string][]reply {
	return map[string][]reply{
		"first": {{out: `{"outcome": "done", "output": {"x": 1}, "artifacts": [{"name": "x.md", "media_type": "text/markdown", "content": "# X\n", "why": "X."}]}`}},
		"last":  {ok(`{}`)},
	}
}

type madeVisit struct {
	Step, Digest string
	Made         MadeFrom
}

// visits returns each launch of a run, with the digest of its visit.
func (h *harness) visits(id string) []madeVisit {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	var out []madeVisit
	for _, e := range entries {
		if e.Event != EventStepStart {
			continue
		}
		var attrs struct {
			Digest string   `json:"digest"`
			Made   MadeFrom `json:"made_from"`
		}
		if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
			h.t.Fatal(err)
		}
		out = append(out, madeVisit{e.Step, attrs.Digest, attrs.Made})
	}
	return out
}

// throughGate runs a run of twoSteps to its end and returns its visits.
func (h *harness) throughGate(comment string) []madeVisit {
	h.t.Helper()
	r := h.start()
	h.drain()
	h.answer(r.ID, "yes", comment)
	h.drain()
	h.expect(r.ID, Delivered, "two")
	got := h.visits(r.ID)
	if len(got) != 2 || got[0].Digest == "" || got[1].Digest == "" {
		h.t.Fatalf("the visits are %+v, want two with a digest", got)
	}
	return got
}

// clockAt has the store read one time of its own.
func (h *harness) clockAt(at time.Time) { h.store.Now = func() time.Time { return at } }

func TestTheSameRunTwiceHasTheSameDigests(t *testing.T) {
	h := newHarness(t, withCodeIn(topology(t, string(manifestOf(twoSteps))), codeFolder(t)), twoReplies())
	noon := time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC)
	h.clockAt(noon)
	first, second := h.throughGate("good"), h.throughGate("good")
	for i := range first {
		if first[i].Digest != second[i].Digest {
			t.Errorf("the step %s has the digests %s and %s\n%+v\n%+v", first[i].Step, first[i].Digest, second[i].Digest, first[i].Made, second[i].Made)
		}
	}
	if first[0].Digest == first[1].Digest {
		t.Error("two steps have one digest")
	}

	// A person who says the same words later has said them another time.
	h.clockAt(noon.Add(time.Hour))
	later := h.throughGate("good")
	if later[0].Digest != first[0].Digest {
		t.Error("the step before the gate has another digest an hour later")
	}
	if later[1].Digest == first[1].Digest {
		t.Error("the answer of another time gives the same digest")
	}
	if got := differ(first[1].Made, later[1].Made); !slices.Equal(got, []string{"answer/ask"}) {
		t.Errorf("the parts that differ are %v, want the answer alone", got)
	}
}

// differ names the parts in which two visits differ.
func differ(a, b MadeFrom) []string {
	var out []string
	for name, parts := range map[string][2]any{
		"form": {a.Form, b.Form}, "step": {a.Step, b.Step}, "module": {a.Module, b.Module}, "visit": {a.Visit, b.Visit},
	} {
		if parts[0] != parts[1] {
			out = append(out, name)
		}
	}
	all := maps.Clone(a.Took)
	maps.Copy(all, b.Took)
	for name := range all {
		if a.Took[name] != b.Took[name] {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func TestTwoEqualPassesOfALoopHaveTwoDigests(t *testing.T) {
	top := withCodeIn(topology(t, string(manifestOf(
		`{"id": "one", "kind": "agent", "module": "./modules/first", "takes": [{"input": "question"}], "gives": [], "max_visits": 2, "on": {"done": "two"}},
		 {"id": "two", "kind": "agent", "module": "./modules/last", "takes": [], "gives": [], "on": {"done": "one"}}`))), codeFolder(t))
	h := newHarness(t, top, map[string][]reply{"first": {ok(`{}`)}, "last": {ok(`{}`)}})
	r := h.start()
	h.drain()
	seen := map[string]bool{}
	got := h.visits(r.ID)
	for _, v := range got {
		if v.Digest == "" || seen[v.Digest] {
			t.Errorf("the visit %d of %s has the digest %q, which is empty or not its own", v.Made.Visit, v.Step, v.Digest)
		}
		seen[v.Digest] = true
	}
	if len(got) != 4 {
		t.Fatalf("the run has %d visits, want 4: %v", len(got), h.events(r.ID))
	}
	if d := differ(got[0].Made, got[2].Made); !slices.Equal(d, []string{"visit"}) {
		t.Errorf("the two passes differ in %v, want in the visit alone", d)
	}
}

func TestChangedCodeGivesAnotherDigest(t *testing.T) {
	for _, c := range []struct {
		file string
		want []string // the steps whose code changed
	}{
		{"modules/first/main.py", []string{"one"}},
		{"modules/tools/main.py", []string{"one"}}, // first calls it
		{"modules/lib/lib.py", []string{"one", "two"}},
	} {
		t.Run(c.file, func(t *testing.T) {
			root := codeFolder(t)
			h := newHarness(t, withCodeIn(topology(t, string(manifestOf(twoSteps))), root), twoReplies())
			h.clockAt(time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC))
			before := h.throughGate("good")
			writeCode(t, root, c.file, "other\n")
			var changed []string
			for i, after := range h.throughGate("good") {
				if d := differ(before[i].Made, after.Made); len(d) > 0 {
					if !slices.Equal(d, []string{"module"}) {
						t.Errorf("%s differs in %v", after.Step, d)
					}
					changed = append(changed, after.Step)
				}
				if (before[i].Digest != after.Digest) != slices.Contains(changed, after.Step) {
					t.Errorf("the digest of %s does not follow its parts", after.Step)
				}
			}
			if !slices.Equal(changed, c.want) {
				t.Errorf("the steps %v have another digest, want %v", changed, c.want)
			}
		})
	}
}

// What the step takes in counts by itself, so a reader sees which thing it is.
func TestEachThingThatAStepTakesHasItsOwnDigest(t *testing.T) {
	h := newHarness(t, withCodeIn(topology(t, string(manifestOf(twoSteps))), codeFolder(t)), twoReplies())
	got := h.throughGate("good")
	for i, want := range [][]string{{"input/question"}, {"answer", "answer/ask", "step/one/x", "step/one/x.md"}} {
		if took := slices.Sorted(maps.Keys(got[i].Made.Took)); !slices.Equal(took, want) {
			t.Errorf("the step %s took %v, want %v", got[i].Step, took, want)
		}
	}
}

// The day is an input: a step that takes it gets another digest on another
// day, and a step that does not take it keeps its own.
func TestTheDayCountsWhereAStepTakesIt(t *testing.T) {
	h := newHarness(t, withCodeIn(topology(t, string(manifestOf(twoSteps))), codeFolder(t)), twoReplies())
	h.clockAt(time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC))
	on := func(day string) []madeVisit {
		r := NewRun(NewRunID(), "module", "digest", h.runner.top, []byte(`{"question": "why?", "today": "`+day+`"}`))
		if err := h.store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		h.drain()
		h.answer(r.ID, "yes", "")
		h.drain()
		return h.visits(r.ID)
	}
	a, b := on("2027-01-31"), on("2027-02-01")
	if d := differ(a[0].Made, b[0].Made); !slices.Equal(d, []string{"input/today"}) {
		t.Errorf("the step that takes the day differs in %v", d)
	}
	if a[1].Digest != b[1].Digest {
		t.Error("the step that does not take the day has another digest")
	}
}

// A gate that is switched off gives the same answer at any time.
func TestTheAnswerOfAGateThatIsOffHasNoTime(t *testing.T) {
	src := string(manifestOf(`{"id": "one", "kind": "agent", "module": "./modules/first", "takes": [], "gives": []},
		{"id": "ask", "kind": "gate", "answers": ["yes"], "optional": true, "when_off": "yes"},
		{"id": "two", "kind": "agent", "module": "./modules/last", "takes": [{"answer": "ask"}], "gives": []}`))
	top := withCodeIn(topology(t, src), codeFolder(t))
	if err := top.SwitchOff("ask"); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, top, map[string][]reply{"first": {ok(`{}`)}, "last": {ok(`{}`)}})
	var digests []string
	for hour := range 2 {
		h.clockAt(time.Date(2027, 1, 31, hour, 0, 0, 0, time.UTC))
		r := h.start()
		h.drain()
		h.expect(r.ID, Delivered, "two")
		digests = append(digests, h.visits(r.ID)[1].Digest)
	}
	if digests[0] == "" || digests[0] != digests[1] {
		t.Errorf("the digests are %v, want one", digests)
	}
}

// Code that cannot be read gives no digest, and does not stop the run here.
func TestCodeThatCannotBeReadGivesNoDigest(t *testing.T) {
	h := newHarness(t, withCodeIn(topology(t, string(manifestOf(twoSteps))), t.TempDir()), twoReplies())
	r := h.start()
	h.drain()
	v := h.visits(r.ID)[0]
	if v.Digest != "" || v.Made.Module != "" || v.Made.Visit != 1 || v.Made.Step == "" {
		t.Errorf("the visit is %+v, want its parts without the code and no digest", v)
	}
}

func TestAWorkflowStepHasTheDigestOfWhatRunsInside(t *testing.T) {
	root := codeFolder(t)
	step := Step{ID: "in", Kind: KindWorkflow, Workflow: "toy", Inner: &InnerWorkflow{Topology: withCodeIn(topology(t, string(manifestOf(twoSteps))), root)}}
	code := func(s Step) string {
		t.Helper()
		digest, err := s.code()
		if err != nil {
			t.Fatal(err)
		}
		return digest
	}
	before := code(step)
	if code(step) != before {
		t.Error("the same workflow has two digests")
	}
	writeCode(t, root, "modules/tools/main.py", "other\n")
	if code(step) == before {
		t.Error("changed code two levels down gives the same digest")
	}
	writeCode(t, root, "modules/tools/main.py", "tools\n")
	other := step
	inner := *step.Inner
	inner.Topology.Steps = slices.Clone(inner.Topology.Steps)
	inner.Topology.Steps[0].On = map[string]string{"done": TerminalDeliver}
	other.Inner = &inner
	if code(other) == before {
		t.Error("another way inside gives the same digest")
	}
}

// An inner run sees the day of its outer run, also when only a step inside
// takes it.
func TestAnInnerRunGetsTheDayOfItsOuterRun(t *testing.T) {
	inner := topology(t, string(manifestOf(twoSteps)))
	step := Step{ID: "in", Kind: KindWorkflow, Workflow: "toy", Gives: []Give{},
		Inputs: map[string]Binding{"question": {Take: Take{Input: "question"}}}, Inner: &InnerWorkflow{Topology: inner}}
	if !slices.Contains(step.sources(), Take{Input: InputToday}) {
		t.Fatalf("the step takes %v, want the day too", step.sources())
	}
	inputs, err := innerInputs(step, []byte(`{"input": {"question": "why?", "today": "2027-01-31"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 1 || string(inputs[0]) != `{"question":"why?","today":"2027-01-31"}` {
		t.Errorf("the inner run gets %s", inputs)
	}
	step.Inputs["today"] = Binding{Take: Take{Input: "question"}}
	if err := step.checkInner(); err == nil {
		t.Error("a workflow step may bind the day")
	}
}
