package kernel

import "context"

// Runner is the kernel's only way to reach a workflow module (ADR 0001).
type Runner interface {
	// Workflow returns the module's topology and the digest of the module.
	Workflow(ctx context.Context, module string) (Topology, string, error)
	// Launch runs one step and returns what it printed. An error is a failed
	// launch.
	Launch(ctx context.Context, module string, s Step, bundle []byte) ([]byte, error)
}
