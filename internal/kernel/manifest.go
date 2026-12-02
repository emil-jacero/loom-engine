package kernel

import "errors"

// ParseManifest validates a loom.workflow/v1 JSON manifest against the
// embedded CUE schema and graph rules and returns its Topology.
func ParseManifest(data []byte) (Topology, error) {
	return Topology{}, errors.New("not implemented")
}
