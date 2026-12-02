package kernel

import "errors"

// PinnedModule records the resolved reference and, for a local module, the
// directory digest of one module referenced by a workflow manifest.
type PinnedModule struct {
	Ref    string `json:"ref"`
	Digest string `json:"digest,omitempty"`
}

// LoadedWorkflow is a validated loom.workflow/v1 manifest with its module
// references resolved and pinned.
type LoadedWorkflow struct {
	Dir      string
	Topology Topology
	Digest   string
	Modules  map[string]PinnedModule
}

// LoadWorkflow reads, validates, resolves, and pins the workflow folder at dir.
func LoadWorkflow(dir string) (LoadedWorkflow, error) {
	return LoadedWorkflow{}, errors.New("not implemented")
}

// IsRemoteModuleRef reports whether ref is a remote module reference rather
// than a local filesystem path.
func IsRemoteModuleRef(ref string) bool {
	panic("not implemented")
}
