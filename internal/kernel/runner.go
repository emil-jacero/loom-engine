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
	// launch. For a step that returns a folder, the runner writes that folder
	// into folders.Return and returns the envelope that lies in it.
	Launch(ctx context.Context, module string, s Step, bundle []byte, folders Folders) ([]byte, error)
}

// Folders are the folders of one launch on this computer. The kernel makes
// each one for the launch and removes it after it. A path is empty when the
// step has no such folder.
type Folders struct {
	// Snapshot is the snapshot folder of the run. The function of the step
	// gets it under the argument that Step.Snapshot names.
	Snapshot string
	// Files holds the files that the step takes and that are no text. The
	// function of the step gets it under the argument files.
	Files string
	// Return is an empty folder for a step that gives a file: its function
	// returns a folder, and not the envelope as a text.
	Return string
}
