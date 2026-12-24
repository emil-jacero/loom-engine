package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/manifesttest"
)

// research is the MVP's topology, as a workflow manifest. The kernel's own
// code never names it. Each agent step names a module of its own, and the
// fake runner answers by the last part of that module's path.
const research = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "research", "revise": "scope"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// toy has step names of its own, to show the kernel knows no workflow. Its
// modules have names other than its steps.
const toy = `{
  "schema": "loom.workflow/v1",
  "name": "toy",
  "entry": "alpha",
  "steps": {
    "alpha": {"kind": "agent", "module": "./modules/first", "on": {"done": "check"}},
    "check": {"kind": "gate", "answers": ["yes", "no"], "on": {"yes": "omega"}},
    "omega": {"kind": "agent", "module": "./modules/last", "on": {"done": "deliver"}}
  }
}`

// topology reads a workflow manifest. Every topology of these tests is a
// manifest: the kernel refuses the legacy list of steps. A step that says
// nothing about what it takes in and gives out is one of a run from before
// steps declared that: it gets every output and may hand over anything. The
// tests of the declarations are in the files contract*_test.go.
func topology(t *testing.T, src string) Topology {
	t.Helper()
	top, err := parseManifest([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var said struct {
		Steps map[string]struct{ Takes, Gives []any }
	}
	if err := json.Unmarshal([]byte(src), &said); err != nil {
		t.Fatal(err)
	}
	for i, s := range top.Steps {
		if said.Steps[s.ID].Takes == nil {
			top.Steps[i].Takes = nil
		}
		if said.Steps[s.ID].Gives == nil {
			top.Steps[i].Gives = nil
		}
	}
	return top
}

// parseManifest is ParseManifest for a test that is not about what the steps
// take in and give out: a step that does not say it gets a declaration first.
func parseManifest(src []byte) (Topology, error) {
	return ParseManifest([]byte(manifesttest.Declare(string(src), nil)))
}

// manifestOf builds a workflow manifest named toy from its steps and from
// the other members of its top level, such as a snapshot block. steps is a
// comma-separated list of JSON objects that each hold the "id" of the step.
// The first step is the entry. A step with no "on" goes on to the next step,
// an agent step on done and a gate on its first answer, and the last step
// goes on to deliver.
func manifestOf(steps string, members ...string) []byte {
	var list []map[string]any
	if err := json.Unmarshal([]byte("["+steps+"]"), &list); err != nil {
		panic("manifestOf: bad steps: " + err.Error())
	}
	m := map[string]any{"schema": SchemaV1, "name": "toy"}
	byID := map[string]any{}
	for i, s := range list {
		id, _ := s["id"].(string)
		if i == 0 {
			m["entry"] = id
		}
		if _, ok := s["on"]; !ok {
			next := TerminalDeliver
			if i+1 < len(list) {
				next, _ = list[i+1]["id"].(string)
			}
			key := string(Done)
			if answers, _ := s["answers"].([]any); s["kind"] == KindGate && len(answers) > 0 {
				key, _ = answers[0].(string)
			}
			s["on"] = map[string]any{key: next}
		}
		delete(s, "id")
		byID[id] = s
	}
	m["steps"] = byID
	for _, member := range members {
		var extra map[string]any
		if err := json.Unmarshal([]byte("{"+member+"}"), &extra); err != nil {
			panic("manifestOf: bad member: " + err.Error())
		}
		for k, v := range extra {
			m[k] = v
		}
	}
	out, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	return out
}

// reply is what one launch returns.
type reply struct {
	out string
	err error
}

func ok(output string) reply { return reply{out: `{"outcome": "done", "output": ` + output + `}`} }

var crash = reply{err: errors.New("exit status 1")}

// fakeRunner returns canned replies, one per launch of a module, by the last
// part of the module's path. The last reply of a module repeats. It
// implements Launch only: the embedded Runner is nil.
type fakeRunner struct {
	Runner
	top     Topology
	replies map[string][]reply
	calls   []call
}

// call is one launch: the module, by the last part of its path, and the
// bundle it was handed.
type call struct {
	function string
	bundle   string
}

func (f *fakeRunner) Launch(_ context.Context, _ string, s Step, bundle []byte, _ Folders) ([]byte, error) {
	name := filepath.Base(s.Module)
	f.calls = append(f.calls, call{name, string(bundle)})
	queue := f.replies[name]
	if len(queue) == 0 {
		return nil, errors.New("fake runner: no reply for " + name)
	}
	r := queue[0]
	if len(queue) > 1 {
		f.replies[name] = queue[1:]
	}
	return []byte(r.out), r.err
}

// harness is a kernel on a real SQLite file in a temporary directory.
type harness struct {
	t      *testing.T
	dir    string
	store  *SQLite
	runner *fakeRunner
	kernel *Kernel
}

func newHarness(t *testing.T, top Topology, replies map[string][]reply) *harness {
	t.Helper()
	h := &harness{t: t, dir: t.TempDir(), runner: &fakeRunner{top: top, replies: replies}}
	h.open()
	return h
}

// open opens the store again, as a kernel that starts does.
func (h *harness) open() {
	h.t.Helper()
	if h.store != nil {
		h.store.Close()
	}
	store, err := OpenSQLite(filepath.Join(h.dir, "loom.db"))
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { store.Close() })
	h.store = store
	h.kernel = &Kernel{Store: store, Runner: h.runner, Artifacts: Artifacts{Dir: filepath.Join(h.dir, "artifacts")}}
}

func (h *harness) start() Run {
	h.t.Helper()
	r := NewRun(NewRunID(), "module", "digest", h.runner.top, []byte(`{"question": "why?"}`))
	if err := h.store.CreateRun(r); err != nil {
		h.t.Fatal(err)
	}
	return r
}

// drain ticks until no run is ready.
func (h *harness) drain() {
	h.t.Helper()
	if err := h.kernel.Serve(context.Background(), 0, true); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) answer(id, answer, comment string) {
	h.t.Helper()
	if _, err := h.store.AnswerGate(id, GateAnswer{Method: MethodCommand, Answer: answer, Comment: comment}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) get(id string) Run {
	h.t.Helper()
	r, ok, err := h.store.Get(id)
	if err != nil || !ok {
		h.t.Fatalf("run %s: found %v, err %v", id, ok, err)
	}
	return r
}

// events returns the run's journal as event names with their step.
func (h *harness) events(id string) []string {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Event+" "+e.Step)
	}
	return out
}

func (h *harness) expect(id string, status Status, state string) {
	h.t.Helper()
	r := h.get(id)
	if r.Status != status || r.State != state {
		h.t.Fatalf("run is %s at %s, want %s at %s\njournal: %v", r.Status, r.State, status, state, h.events(id))
	}
}
