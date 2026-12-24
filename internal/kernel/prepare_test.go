package kernel

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/engine"
)

// preparedRunner refuses the runs of a map, and launches the others.
type preparedRunner struct {
	refuse   map[string]error
	launched []string
}

func (r *preparedRunner) Prepare(_ context.Context, run Run, _ Step) error { return r.refuse[run.ID] }

func (r *preparedRunner) Launch(_ context.Context, _ string, s Step, _ []byte, _ Folders) ([]byte, error) {
	r.launched = append(r.launched, s.ID)
	return nil, errors.New("no more is needed")
}

func TestARunThatIsNotPreparedKeepsItsLaunches(t *testing.T) {
	top := Topology{Schema: SchemaV1, Name: "toy", Entry: "a", Steps: []Step{{ID: "a", Kind: KindAgent, Module: "m",
		Takes: []Take{}, Gives: []Give{}, On: map[string]string{"done": TerminalDeliver}}}}
	for name, c := range map[string]struct {
		err   error
		ends  bool // the kernel ends with the error
		other int  // the launches of the run after it
	}{
		"an old run":   {fmt.Errorf("%w: it is old", ErrSkipRun), false, 1},
		"no engine":    {errors.New("no docker"), true, 0},
		"all is ready": {nil, false, 0},
	} {
		store := callStore(t)
		first, second := NewRun(NewRunID(), t.TempDir(), "", top, []byte(`{}`)), NewRun(NewRunID(), t.TempDir(), "", top, []byte(`{}`))
		for _, run := range []Run{first, second} {
			if err := store.CreateRun(run); err != nil {
				t.Fatal(err)
			}
		}
		k := &Kernel{Store: store, Artifacts: store.Artifacts, Runner: &preparedRunner{refuse: map[string]error{first.ID: c.err}}}
		for range 2 {
			if _, err := k.Tick(context.Background()); (err != nil) != c.ends {
				t.Errorf("%s: Tick gives %v", name, err)
			}
		}
		run, _, err := store.Get(first.ID)
		if err != nil {
			t.Fatal(err)
		}
		if c.err != nil && (run.Launches != 0 || run.Status != Ready) {
			t.Errorf("%s: the run has %d launches and is %s", name, run.Launches, run.Status)
		}
		if run, _, err = store.Get(second.ID); err != nil || run.Launches != c.other {
			t.Errorf("%s: the next run has %d launches, want %d (%v)", name, run.Launches, c.other, err)
		}
	}
}

// The steps of a run are copied when it starts, so one from before the closed
// engine has no grant for the web.
func TestARunFromBeforeTheClosedEngineIsNotLost(t *testing.T) {
	store := callStore(t)
	folder := filepath.Join(repoRootOfKernel(t), "workflows", "deep-research")
	wf, err := LoadWorkflow(folder)
	if err != nil {
		t.Fatal(err)
	}
	d := Dagger{Engines: store, Closed: &ClosedEngine{}}
	d.Closed.door = &engine.Door{} // it is open, so nothing starts
	old := wf.Topology
	old.Steps = append([]Step{}, old.Steps...)
	for i := range old.Steps {
		old.Steps[i].Grants = nil
	}
	research, _ := old.Step("research")
	scope, _ := old.Step("scope")
	run := NewRun(NewRunID(), folder, "", old, []byte(`{"question": "?"}`))
	if err := store.CreateRun(run); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := d.Prepare(ctx, run, research); !errors.Is(err, ErrSkipRun) {
		t.Errorf("the step that lacks its grant: %v", err)
	}
	if err := d.Prepare(ctx, run, scope); err != nil {
		t.Errorf("a step that needs no grant: %v", err)
	}
	moved := run
	moved.Module = t.TempDir() // nobody can tell what the step needs
	if err := d.Prepare(ctx, moved, scope); err != nil {
		t.Errorf("a new run whose folder is gone: %v", err)
	}
	if _, err := store.db.Exec(`INSERT INTO journal (run_id, time, event, step, attrs, body) VALUES (?, '', ?, 'scope', '{}', '{}')`, run.ID, EventStepEnd); err != nil {
		t.Fatal(err)
	}
	if err := d.Prepare(ctx, moved, scope); !errors.Is(err, ErrSkipRun) {
		t.Errorf("an old run whose folder is gone: %v", err)
	}
	granted, _ := wf.Topology.Step("research")
	if err := d.Prepare(ctx, run, granted); err != nil {
		t.Errorf("a step with its grant: %v", err)
	}
	d.Closed = nil
	if err := d.Prepare(ctx, run, research); err != nil {
		t.Errorf("on the open engine: %v", err)
	}
}
