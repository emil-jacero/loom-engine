package kernel

import (
	"encoding/json"
	"errors"
)

// FeedbackRecord is one feedback record in the format of the design (assumption A1).
// Compile-only stub: the types are real, CheckRecord is not.
type FeedbackRecord struct {
	Target  Target          `json:"target"`
	Kind    string          `json:"kind"`
	Scope   string          `json:"scope,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
	Reason  string          `json:"reason,omitempty"`
	Repeats string          `json:"repeats,omitempty"`
	Author  Author          `json:"author"`
}

// Target is a part of an artifact, or a gate in a run.
type Target struct {
	Artifact string    `json:"artifact,omitempty"`
	Selector *Selector `json:"selector,omitempty"`
	Run      string    `json:"run,omitempty"`
	Step     string    `json:"step,omitempty"`
}

// Selector is a quote with optional context, or an item and a field.
type Selector struct {
	Quote  string `json:"quote,omitempty"`
	Prefix string `json:"prefix,omitempty"`
	Suffix string `json:"suffix,omitempty"`
	Item   string `json:"item,omitempty"`
	Field  string `json:"field,omitempty"`
}

// Author is the kind of the author, and for a model its role, model and run.
type Author struct {
	Kind  string `json:"kind"`
	Role  string `json:"role,omitempty"`
	Model string `json:"model,omitempty"`
	Run   string `json:"run,omitempty"`
}

// CheckRecord refuses a record that the topology and the artifact do not allow.
func CheckRecord(topo Topology, artifact []byte, rec FeedbackRecord) error {
	return errors.New("not implemented")
}
