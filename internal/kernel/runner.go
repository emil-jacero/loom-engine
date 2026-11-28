package kernel

import "context"

// Runner is the kernel's only way to reach a workflow module (ADR 0001).
type Runner interface {
	// Workflow returns the module's topology and the digest of the module.
	Workflow(ctx context.Context, module string) (Topology, string, error)
	// Launch runs one step and returns what it printed. An error is a failed
	// launch. snapshotFolder is the path of the snapshot folder of the run,
	// which the kernel wrote for this launch and removes after it. The
	// runner hands it to the function of the step under the argument that
	// Step.Snapshot names, beside the bundle. It is the empty string for a
	// step that names no snapshot argument, and such a step is handed the
	// bundle only.
	Launch(ctx context.Context, module string, s Step, bundle []byte, snapshotFolder string) ([]byte, error)
}
