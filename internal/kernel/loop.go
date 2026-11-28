package kernel

import (
	"context"
	"fmt"
	"time"
)

// Kernel launches the steps of ready runs, one at a time.
type Kernel struct {
	Store     Store
	Runner    Runner
	Artifacts Artifacts
	Timeout   time.Duration // the time limit of one launch; 0 means none
}

// Tick does one launch for one run. It returns false when no run is ready.
func (k *Kernel) Tick(ctx context.Context) (bool, error) {
	run, ok, err := k.Store.NextReady()
	if err != nil || !ok {
		return false, err
	}
	step, ok := run.Topology.Step(run.State)
	if !ok || step.Kind != KindAgent {
		return false, fmt.Errorf("run %s: ready at %q, which is not an agent step", run.ID, run.State)
	}

	if run.Launches >= MaxLaunches {
		rec := Record{Outcome: Invalid, Error: fmt.Sprintf("%d launches returned no valid envelope", run.Launches)}
		return true, k.finish(run, rec)
	}

	bundle, err := k.Store.Bundle(run)
	if err != nil {
		return false, err
	}
	if err := k.Store.Begin(run, bundle); err != nil {
		return false, err
	}

	launchCtx, cancel := ctx, context.CancelFunc(func() {})
	if k.Timeout > 0 {
		launchCtx, cancel = context.WithTimeout(ctx, k.Timeout)
	}
	// Wiring of add-snapshots S4: no snapshot folder is handed yet. The code
	// writer completes it.
	out, err := k.Runner.Launch(launchCtx, run.Module, step, bundle, "")
	cancel()
	if err != nil {
		return true, k.Store.Retry(run, "launch: "+err.Error())
	}
	env, err := ParseEnvelope(out)
	if err == nil {
		err = CheckSlotWrites(env.Artifacts, run.Topology, run.Slots)
	}
	if err != nil {
		return true, k.Store.Retry(run, err.Error())
	}

	refs, err := k.Artifacts.PutAll(env.Artifacts)
	if err != nil {
		return false, err
	}
	return true, k.finish(run, Record{
		Outcome:       env.Outcome,
		Output:        env.Output,
		Conversations: env.Conversations,
		ToolCalls:     env.ToolCalls,
		Artifacts:     refs,
		Error:         env.Error,
	})
}

func (k *Kernel) finish(run Run, rec Record) error {
	state, status, visits := Next(run.Topology, run.State, run.Visits, string(rec.Outcome))
	return k.Store.Finish(run, rec, state, status, visits)
}

// Serve makes interrupted runs ready again, then ticks until ctx ends. With
// drain it returns as soon as no run is ready.
func (k *Kernel) Serve(ctx context.Context, poll time.Duration, drain bool) error {
	if err := k.Store.Requeue(); err != nil {
		return err
	}
	for ctx.Err() == nil {
		worked, err := k.Tick(ctx)
		if err != nil {
			return err
		}
		if worked {
			continue
		}
		if drain {
			return nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(poll):
		}
	}
	return nil
}
