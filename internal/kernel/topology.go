// Package kernel runs workflows. It reads a topology, launches each step
// through a Runner and records every transition in a Store. It names no
// workflow and no step (docs/principles.md, principle 7).
package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Step kinds.
const (
	KindAgent = "agent"
	KindGate  = "gate"
)

// Topology is every path a run can take. It is copied onto the run at start.
type Topology struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`

	// Feedback is a compile-only stub for the tests of slice S2.
	Feedback Feedback `json:"-"`
}

// Feedback, Artifact, Rating and Items are compile-only stubs (design A2).
type Feedback struct {
	Scopes    map[string]string
	Artifacts map[string]FeedbackArtifact
}

type FeedbackArtifact struct {
	Ratings map[string]Rating
	Items   Items
}

type Rating struct {
	Scale  [2]int
	Pass   int
	Thumbs bool
}

type Items struct {
	Path   string
	Key    string
	Fields map[string][]string
}

// Step is one state of a run. An agent step is launched. A gate waits for an
// answer.
type Step struct {
	ID         string            `json:"id"`
	Kind       string            `json:"kind"`
	Function   string            `json:"function,omitempty"`    // agent: the module function
	MaxVisits  int               `json:"max_visits,omitempty"`  // 0 means no limit
	Secrets    map[string]string `json:"secrets,omitempty"`     // agent: argument name -> environment variable
	Answers    []string          `json:"answers,omitempty"`     // gate
	ContinueOn string            `json:"continue_on,omitempty"` // gate: the answer that goes on
	Jumps      []Jump            `json:"jumps,omitempty"`

	// BuiltinTools names the tools of the runner's own that the step's model
	// may use (ADR 0007). In the JSON a module returns, a step without the
	// list gets the runner's default and an empty list gives none. The
	// runner settles that when the run starts, so on a run nil means none.
	BuiltinTools []string `json:"builtin_tools,omitempty"` // agent
}

// Jump leaves the written order: on this outcome or answer, go to that step.
type Jump struct {
	On string `json:"on"`
	To string `json:"to"`
}

// ParseTopology reads the JSON a module's workflow() returns. It does not
// check jump targets or answers. That check is deferred (docs/mvp.md,
// "Known weak spots").
func ParseTopology(data []byte) (Topology, error) {
	var t Topology
	if err := json.Unmarshal(data, &t); err != nil {
		return Topology{}, fmt.Errorf("topology: %w", err)
	}
	if t.Name == "" {
		return Topology{}, errors.New("topology: no name")
	}
	if len(t.Steps) == 0 {
		return Topology{}, errors.New("topology: no steps")
	}
	return t, nil
}

// Step returns the step with the given id.
func (t Topology) Step(id string) (Step, bool) {
	for _, s := range t.Steps {
		if s.ID == id {
			return s, true
		}
	}
	return Step{}, false
}

func (t Topology) index(id string) int {
	for i, s := range t.Steps {
		if s.ID == id {
			return i
		}
	}
	return -1
}

func (s Step) jump(on string) (string, bool) {
	for _, j := range s.Jumps {
		if j.On == on {
			return j.To, true
		}
	}
	return "", false
}
