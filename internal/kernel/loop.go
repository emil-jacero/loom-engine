package kernel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Kernel launches the steps of ready runs, one at a time.
type Kernel struct {
	Store     Store
	Runner    Runner
	Artifacts Artifacts
	Timeout   time.Duration // the time limit of one launch; 0 means none

	// skipped holds the ids of the stored runs that the kernel refused to
	// launch, so that it looks past them and goes on with the next run.
	skipped []string
}

// Tick does one launch for one run. It returns false when no run is ready.
func (k *Kernel) Tick(ctx context.Context) (bool, error) {
	run, ok, err := k.Store.NextReady(k.skipped...)
	if err != nil || !ok {
		return false, err
	}
	if !run.Topology.isManifest() {
		// A run stored with the legacy list of steps. The kernel launches
		// nothing for it and leaves the run as it is.
		k.skipped = append(k.skipped, run.ID)
		fmt.Fprintf(os.Stderr, "loom: run %s is not launched: its topology is the legacy list of steps, which Loom no longer runs\n", run.ID)
		return true, nil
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
	folder, remove, err := k.snapshotFolder(run, step)
	if err != nil {
		return false, err
	}
	defer remove()
	if err := k.Store.Begin(run, bundle); err != nil {
		return false, err
	}

	launchCtx, cancel := ctx, context.CancelFunc(func() {})
	if k.Timeout > 0 {
		launchCtx, cancel = context.WithTimeout(ctx, k.Timeout)
	}
	out, err := k.Runner.Launch(launchCtx, run.Module, step, bundle, folder)
	cancel()
	if err != nil {
		return true, k.Store.Retry(run, "launch: "+err.Error())
	}
	env, err := ParseEnvelope(out)
	if err == nil {
		err = CheckMemoryWrites(env.Artifacts, run.Topology, run.Memory)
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

// snapshotFolder writes the snapshot folder of one launch, for a step that
// names a snapshot argument. The kernel makes a temporary folder for the
// launch, has the store write the snapshot folder into it, and returns the
// path of the snapshot folder with a function that removes the temporary
// folder. So the folder lives as long as the launch whatever the runner is.
// A step that names no snapshot argument gets the empty path, and nothing
// is written for it.
//
// The folder is written before the start record, as the bundle is built
// before it. A folder that cannot be written is an error of the kernel and
// not a failed launch: no start record is written and no launch is counted.
func (k *Kernel) snapshotFolder(run Run, step Step) (string, func(), error) {
	if step.Snapshot == "" {
		return "", func() {}, nil
	}
	dir, err := os.MkdirTemp("", "loom-launch-*")
	if err != nil {
		return "", nil, err
	}
	remove := func() { os.RemoveAll(dir) }
	folder := filepath.Join(dir, "snapshot")
	if err := k.Store.WriteSnapshotFolder(run, folder); err != nil {
		remove()
		return "", nil, err
	}
	return folder, remove, nil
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
