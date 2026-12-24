package kernel

import (
	"context"
	"errors"
)

// ErrSkipRun is the error for a run that a runner should not launch.
var ErrSkipRun = errors.New("the run is not launched")

// Preparer is a runner that has something to do before a launch counts. With
// ErrSkipRun the kernel leaves the run as it is and goes on with the next one.
// Any other error ends the kernel. Neither takes a launch from the run.
type Preparer interface {
	Prepare(ctx context.Context, run Run, s Step) error
}

// Runner is the kernel's only way to reach the step modules of a workflow folder (ADR 0001).
type Runner interface {
	// Launch runs one step and returns what it printed. An error is a failed
	// launch. snapshotFolder is the path of the snapshot folder of the run,
	// which the kernel wrote for this launch and removes after it. The
	// runner hands it to the function of the step under the argument that
	// Step.Snapshot names, beside the bundle. It is the empty string for a
	// step that names no snapshot argument, and such a step is handed the
	// bundle only.
	Launch(ctx context.Context, module string, s Step, bundle []byte, snapshotFolder string) ([]byte, error)
}
