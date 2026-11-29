package kernel

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

// research is the MVP's topology. The kernel's own code never names it.
const research = `{
  "name": "deep-research",
  "steps": [
    {"id": "scope", "kind": "agent", "function": "scope", "max_visits": 3},
    {"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
     "jumps": [{"on": "revise", "to": "scope"}]},
    {"id": "research", "kind": "agent", "function": "research"},
    {"id": "write", "kind": "agent", "function": "write"}
  ]
}`

// toy has step names of its own, to show the kernel knows no workflow.
const toy = `{
  "name": "toy",
  "steps": [
    {"id": "alpha", "kind": "agent", "function": "first"},
    {"id": "check", "kind": "gate", "answers": ["yes", "no"], "continue_on": "yes"},
    {"id": "omega", "kind": "agent", "function": "last"}
  ]
}`

func topology(t *testing.T, src string) Topology {
	t.Helper()
	top, err := ParseTopology([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return top
}

// reply is what one launch returns.
type reply struct {
	out string
	err error
}

func ok(output string) reply { return reply{out: `{"outcome": "done", "output": ` + output + `}`} }

var crash = reply{err: errors.New("exit status 1")}

// fakeRunner returns canned replies, one per launch of a function. The last
// reply of a function repeats.
type fakeRunner struct {
	top     Topology
	replies map[string][]reply
	calls   []call
}

type call struct {
	function string
	bundle   string
}

func (f *fakeRunner) Workflow(context.Context, string) (Topology, string, error) {
	return f.top, "digest", nil
}

func (f *fakeRunner) Launch(_ context.Context, _ string, s Step, bundle []byte, _ string) ([]byte, error) {
	f.calls = append(f.calls, call{s.Function, string(bundle)})
	queue := f.replies[s.Function]
	if len(queue) == 0 {
		return nil, errors.New("fake runner: no reply for " + s.Function)
	}
	r := queue[0]
	if len(queue) > 1 {
		f.replies[s.Function] = queue[1:]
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
	if err := h.store.Answer(id, answer, comment); err != nil {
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
