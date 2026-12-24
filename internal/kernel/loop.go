package kernel

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Kernel launches the steps of ready runs, up to Parallel of them at the same
// time and never two of one run.
type Kernel struct {
	Store     Store
	Runner    Runner
	Artifacts Artifacts
	Timeout   time.Duration // the time limit of one launch; 0 means none
	Poll      time.Duration // how often a launch reads the status of its run; 0 means no watch
	Parallel  int           // how many launches Serve does at the same time; 0 means 1

	// skipped holds the ids of the stored runs that the kernel refused to
	// launch, so that it looks past them and goes on with the next run.
	skipped []string
}

// Tick does one launch for one run, or takes one run with a workflow step a
// step further: it starts inner runs or ends the step. It returns false when
// there is nothing to do.
// During the launch it reads the run's status every Poll, and cancels the
// launch when a person asked to stop the run (the run is stopping). After a
// launch cut that way, or when the write of the launch's result finds the
// run stopping, Tick ends the run as abandoned (EndStopped): no step result
// is applied and no retry is written. A run that ended under it, as when a
// person abandoned it between its pick and a write of the kernel, is left
// alone: Tick prints one line on standard error and returns true. A read
// of the run's status that fails during the launch stops the watch but not
// the launch: Tick writes the launch's result as usual and then returns the
// read's error, wrapped; when that write fails, it returns an error that
// wraps both the write's error and the read's error.
// Any other error of the store is returned.
func (k *Kernel) Tick(ctx context.Context) (bool, error) {
	launch, worked, err := k.next(ctx)
	if launch != nil {
		return launch()
	}
	return worked, err
}

// next takes the next piece of work. When that is a launch, it records the
// start of the step and returns the rest as launch, which another goroutine
// may do: the run is then running, so no other call of next takes it. Any
// other work it does at once, and it reports whether there was any.
func (k *Kernel) next(ctx context.Context) (launch func() (bool, error), worked bool, err error) {
	if run, ok, err := k.Store.NextInside(); err != nil {
		return nil, false, err
	} else if ok {
		worked, err := k.moveInside(run)
		return nil, worked, err
	}
	run, ok, err := k.Store.NextReady(k.skipped...)
	if err != nil || !ok {
		return nil, false, err
	}
	if !run.Topology.isManifest() {
		// A run stored with the legacy list of steps. The kernel launches
		// nothing for it and leaves the run as it is.
		k.skipped = append(k.skipped, run.ID)
		fmt.Fprintf(os.Stderr, "loom: run %s is not launched: its topology is the legacy list of steps, which Loom no longer runs\n", run.ID)
		return nil, true, nil
	}
	step, ok := run.Topology.Step(run.State)
	if ok && step.Kind == KindGate && step.Off {
		worked, err := k.leaveEnded(run, k.Store.PassGate(run))
		return nil, worked, err
	}
	hold := ok && run.held(step)
	if ok && step.Kind == KindWorkflow && !hold {
		worked, err := k.openInside(run, step)
		return nil, worked, err
	}
	if !ok || !step.launched() && !hold {
		return nil, false, fmt.Errorf("run %s: ready at %q, which is no step that the kernel launches", run.ID, run.State)
	}

	if failed := run.Launches - run.Cut; failed >= MaxLaunches {
		rec := Record{Outcome: Invalid, Error: fmt.Sprintf("%d launches returned no valid envelope", failed)}
		worked, err := k.leaveEnded(run, k.finish(run, rec))
		return nil, worked, err
	}

	if hold {
		worked, err := k.leaveEnded(run, k.Store.Hold(run))
		return nil, worked, err
	}

	if p, ok := k.Runner.(Preparer); ok {
		err := p.Prepare(ctx, run, step)
		if errors.Is(err, ErrSkipRun) {
			k.skipped = append(k.skipped, run.ID)
			fmt.Fprintf(os.Stderr, "loom: run %s: %v\n", run.ID, err)
			return nil, true, nil
		}
		if err != nil {
			return nil, false, err
		}
	}

	bundle, err := k.Store.Bundle(run)
	if err != nil {
		return nil, false, err
	}
	if changed := step.moduleChanged(); changed != nil {
		if err := k.Store.Begin(run, bundle); err != nil {
			worked, err := k.leaveEnded(run, err)
			return nil, worked, err
		}
		worked, err := k.leaveEnded(run, k.finish(run, Record{Outcome: Invalid, Error: changed.Error()}))
		return nil, worked, err
	}
	step, err = step.grantsFromBundle(bundle)
	if err != nil {
		if err := k.Store.Begin(run, bundle); err != nil {
			worked, err := k.leaveEnded(run, err)
			return nil, worked, err
		}
		worked, err := k.leaveEnded(run, k.finish(run, Record{Outcome: Invalid, Error: "the grants of the step: " + err.Error()}))
		return nil, worked, err
	}
	folders, remove, err := k.folders(run, step, bundle)
	if err != nil {
		return nil, false, fmt.Errorf("run %s: the folders of the step %q: %w", run.ID, step.ID, err)
	}
	if err := k.Store.Begin(run, bundle); err != nil {
		remove()
		if errors.Is(err, ErrRunEnded) {
			worked, err := k.leaveEnded(run, err)
			return nil, worked, err
		}
		return nil, false, err
	}

	return func() (bool, error) {
		defer remove()
		return k.launch(ctx, run, step, bundle, folders)
	}, true, nil
}

// launch does the launch of a run whose start is recorded, and records its
// result.
func (k *Kernel) launch(ctx context.Context, run Run, step Step, bundle []byte, folders Folders) (bool, error) {
	var launchCtx context.Context
	var cancel context.CancelFunc
	if k.Timeout > 0 {
		launchCtx, cancel = context.WithTimeout(ctx, k.Timeout)
	} else {
		launchCtx, cancel = context.WithCancel(ctx)
	}
	launchCtx = withLaunchCaller(launchCtx, nextLaunch(run))
	stop := k.watch(run.ID, cancel)
	out, err := k.Runner.Launch(launchCtx, run.Module, step, bundle, folders)
	cancel()
	stopped, readErr := stop()
	if stopped {
		// A person asked to stop the run, and the launch was cut for it.
		return k.leaveEnded(run, k.Store.EndStopped(run.ID))
	}
	var worked bool
	if err != nil && ctx.Err() != nil {
		// The kernel stops and cut the launch, so the launch has not failed.
		worked, err = k.leaveEnded(run, k.Store.CutLaunch(run))
	} else {
		worked, err = k.recordLaunch(run, out, folders.Return, err)
	}
	if readErr != nil {
		// The write of the launch's result is done or has failed; the
		// failed read of the watch is returned now, as any other error of
		// the store, and with the write's error when the write failed.
		readErr = fmt.Errorf("run %s: read its status during the launch: %w", run.ID, readErr)
		if err == nil {
			err = readErr
		} else {
			err = errors.Join(err, readErr)
		}
	}
	return worked, err
}

// recordLaunch writes the result of a launch of run that no stop cut: a
// retry for a launch that failed or returned no valid envelope, and the
// step's record otherwise, through leaveEnded. returned is the folder that the
// step returned, for a step that gives a file. A file over the limit ends the
// step as invalid at once: a second launch would make the same file, and cost
// the same again.
func (k *Kernel) recordLaunch(run Run, out []byte, returned string, err error) (bool, error) {
	if err != nil {
		return k.leaveEnded(run, k.Store.Retry(run, "launch: "+err.Error()))
	}
	env, err := ParseEnvelope(out)
	var things []Artifact
	if err == nil {
		step, _ := run.Topology.Step(run.State)
		if returned != "" {
			err = readFolder(returned, step, env.Artifacts, k.Artifacts.limit())
		}
		if err == nil {
			things, err = Handed(env, step, run.Topology.Kinds)
		}
	}
	if err == nil {
		err = CheckMemoryWrites(env.Artifacts, run.Topology, run.Memory)
	}
	if err == nil {
		err = CheckLoomNames(things)
	}
	var large *FileTooLarge
	if errors.As(err, &large) {
		return k.leaveEnded(run, k.finish(run, Record{Outcome: Invalid, Conversations: env.Conversations, ToolCalls: env.ToolCalls,
			Error: strings.TrimPrefix(err.Error(), "envelope: ")}))
	}
	if err != nil {
		return k.leaveEnded(run, k.Store.Retry(run, err.Error()))
	}

	refs, err := k.Artifacts.PutAll(things)
	if err != nil {
		return false, fmt.Errorf("run %s: store what the step %q handed over: %w", run.ID, run.State, err)
	}
	return k.leaveEnded(run, k.finish(run, Record{
		Outcome:       env.Outcome,
		Output:        env.Output,
		Conversations: env.Conversations,
		ToolCalls:     env.ToolCalls,
		Artifacts:     refs,
		Error:         env.Error,
	}))
}

// watch reads the status of the run every Poll, from a goroutine, while its
// launch runs, and calls cancel when the run is stopping. It returns a
// function that the kernel calls once the launch has returned: it ends the
// watch, waits for the goroutine to end, and reports whether the watch cut
// the launch, and the error of a read that failed. With Poll 0 there is no
// watch, and the launch is never cut.
//
// The watch stops at its first read that fails, and leaves the launch to
// run: the write of the launch's result is guarded by the run's status, so
// a stop that the watch misses still ends the run after the launch. Tick
// returns the read's error after the write of that result, joined with the
// write's error when the write fails. The store's one
// connection is held only for the length of one read, so the watch never
// blocks the writes of the model-call proxy during the launch for longer
// than that.
func (k *Kernel) watch(runID string, cancel context.CancelFunc) func() (bool, error) {
	if k.Poll <= 0 {
		return func() (bool, error) { return false, nil }
	}
	type end struct {
		stopped bool
		err     error
	}
	done := make(chan struct{})
	ended := make(chan end, 1)
	go func() {
		ticker := time.NewTicker(k.Poll)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				ended <- end{}
				return
			case <-ticker.C:
			}
			r, ok, err := k.Store.Get(runID)
			if err != nil {
				ended <- end{err: err}
				return
			}
			if ok && r.Status == Stopping {
				cancel()
				ended <- end{stopped: true}
				return
			}
		}
	}()
	return func() (bool, error) {
		close(done)
		e := <-ended
		return e.stopped, e.err
	}
}

// leaveEnded is the answer of Tick to the error of a write of the store
// that recorded the work on run. A run found stopping, whose error wraps
// ErrRunStopping, got a stop request during its launch: it ends as
// abandoned (EndStopped), and the work is not recorded. A run that ended
// under the kernel, whose error wraps ErrRunEnded, is left alone with one
// line on standard error. In both cases Tick goes on. Any other error is
// returned as it is.
func (k *Kernel) leaveEnded(run Run, err error) (bool, error) {
	if errors.Is(err, ErrRunStopping) {
		err = k.Store.EndStopped(run.ID)
	}
	if errors.Is(err, ErrRunEnded) {
		fmt.Fprintf(os.Stderr, "loom: run %s is left alone: %v\n", run.ID, err)
		return true, nil
	}
	return true, err
}

// folders makes the folders of one launch, and returns them with a function
// that removes them. As for the snapshot folder, an error is one of the kernel
// and no failed launch.
func (k *Kernel) folders(run Run, step Step, bundle []byte) (Folders, func(), error) {
	var made Folders
	var removes []func()
	remove := func() {
		for _, r := range removes {
			r()
		}
	}
	for _, f := range []struct {
		path *string
		make func() (string, func(), error)
	}{
		{&made.Snapshot, func() (string, func(), error) { return k.snapshotFolder(run, step) }},
		{&made.Files, func() (string, func(), error) { return k.filesFolder(run.Topology, step, bundle) }},
		{&made.Return, func() (string, func(), error) { return returnFolder(step) }},
	} {
		path, done, err := f.make()
		if err != nil {
			remove()
			return Folders{}, nil, err
		}
		*f.path = path
		removes = append(removes, done)
	}
	return made, remove, nil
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

// Serve makes interrupted runs ready again and ends each stopping run as
// abandoned (Requeue), then works until ctx ends: it does up to Parallel
// launches at the same time, each of another run, and everything else one
// after the other. With drain it returns as soon as there is nothing to do
// and no launch is at work. A run that ended under it is left alone, and a
// run that got a stop request under it is ended (Tick). Any other error ends
// it: it cuts the launches that are at work, waits until they are recorded,
// and returns the error.
func (k *Kernel) Serve(ctx context.Context, poll time.Duration, drain bool) error {
	if err := k.Store.Requeue(); err != nil {
		return err
	}
	ctx, cut := context.WithCancel(ctx)
	defer cut()
	ended := make(chan error)
	atWork := 0
	var failed error
	fail := func(err error) {
		if err != nil {
			failed = errors.Join(failed, err)
			cut()
		}
	}
	for {
		idle := false
		for ctx.Err() == nil && !idle && atWork < max(k.Parallel, 1) {
			launch, worked, err := k.next(ctx)
			switch {
			case err != nil:
				fail(err)
			case launch != nil:
				atWork++
				go func() {
					_, err := launch()
					ended <- err
				}()
			default:
				idle = !worked
			}
		}
		if atWork == 0 && (ctx.Err() != nil || idle && drain) {
			return failed
		}
		// Something new can come from outside while there is room for one
		// more launch. Otherwise only the end of a launch brings work.
		var look <-chan time.Time
		if idle && !drain {
			look = time.After(poll)
		}
		stop := ctx.Done()
		if atWork > 0 && ctx.Err() != nil {
			stop = nil // the launches at work are cut, and each one still ends
		}
		select {
		case err := <-ended:
			atWork--
			fail(err)
		case <-look:
		case <-stop:
		}
	}
}
