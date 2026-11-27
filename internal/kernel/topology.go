// Package kernel runs workflows. It reads a topology, launches each step
// through a Runner and records every transition in a Store. It names no
// workflow and no step (docs/principles.md, principle 7).
package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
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

	// Feedback declares what a person can rate and correct. It is optional.
	// ParseTopology checks it.
	Feedback Feedback `json:"feedback,omitzero"`
}

// Feedback is the optional block of a topology that declares feedback fields.
type Feedback struct {
	// Scopes maps each scope name to its description.
	Scopes map[string]string `json:"scopes,omitempty"`
	// Artifacts maps an artifact name to what a person can rate and correct on it.
	Artifacts map[string]FeedbackArtifact `json:"artifacts,omitempty"`
}

// FeedbackArtifact declares the ratings and the correctable items of one artifact.
type FeedbackArtifact struct {
	Ratings map[string]Rating `json:"ratings,omitempty"`
	Items   Items             `json:"items,omitzero"`
}

// UnmarshalJSON reads the artifact and names the rating that it cannot read.
func (a *FeedbackArtifact) UnmarshalJSON(data []byte) error {
	var raw struct {
		Ratings map[string]json.RawMessage `json:"ratings"`
		Items   Items                      `json:"items"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	a.Items = raw.Items
	a.Ratings = nil
	if len(raw.Ratings) > 0 {
		a.Ratings = make(map[string]Rating, len(raw.Ratings))
	}
	for _, name := range slices.Sorted(maps.Keys(raw.Ratings)) {
		msg := raw.Ratings[name]
		var r Rating
		if err := json.Unmarshal(msg, &r); err != nil {
			return fmt.Errorf("rating %q: %w", name, err)
		}
		a.Ratings[name] = r
	}
	return nil
}

// Rating is a declared rating. It is either a scale with a pass mark, or
// thumbs. In JSON it is {"scale":[lo,hi],"pass":n} or the string "thumbs".
type Rating struct {
	Scale  [2]int
	Pass   int
	Thumbs bool
}

type ratingJSON struct {
	Scale *[2]int `json:"scale"`
	Pass  *int    `json:"pass"`
}

// UnmarshalJSON reads the two forms of a rating and refuses any other.
func (r *Rating) UnmarshalJSON(data []byte) error {
	var word string
	if json.Unmarshal(data, &word) == nil {
		if word != "thumbs" {
			return fmt.Errorf("%q is neither a scale with a pass mark nor \"thumbs\"", word)
		}
		*r = Rating{Thumbs: true}
		return nil
	}
	var raw struct {
		Scale []int `json:"scale"`
		Pass  *int  `json:"pass"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return errors.New("is neither a scale with a pass mark nor \"thumbs\"")
	}
	if raw.Scale == nil || raw.Pass == nil {
		return errors.New("needs both a scale and a pass mark")
	}
	if len(raw.Scale) != 2 {
		return fmt.Errorf("has a scale of %d numbers, and a scale is [low, high]", len(raw.Scale))
	}
	*r = Rating{Scale: [2]int{raw.Scale[0], raw.Scale[1]}, Pass: *raw.Pass}
	return nil
}

// MarshalJSON writes a rating in the form that UnmarshalJSON reads.
func (r Rating) MarshalJSON() ([]byte, error) {
	if r.Thumbs {
		return json.Marshal("thumbs")
	}
	return json.Marshal(ratingJSON{Scale: &r.Scale, Pass: &r.Pass})
}

// Items says where the items of a JSON artifact are, which field names one,
// and which fields a person can correct, each with its allowed values.
type Items struct {
	Path   string              `json:"path,omitempty"`
	Key    string              `json:"key,omitempty"`
	Fields map[string][]string `json:"fields,omitempty"`
}

func (it Items) declared() bool {
	return it.Path != "" || it.Key != "" || len(it.Fields) > 0
}

// check refuses a feedback block that is not well formed. It names the part.
func (f Feedback) check() error {
	for _, name := range slices.Sorted(maps.Keys(f.Scopes)) {
		if strings.TrimSpace(f.Scopes[name]) == "" {
			return fmt.Errorf("topology: feedback scope %q has no description", name)
		}
	}
	for _, art := range slices.Sorted(maps.Keys(f.Artifacts)) {
		a := f.Artifacts[art]
		for _, name := range slices.Sorted(maps.Keys(a.Ratings)) {
			r := a.Ratings[name]
			if r.Thumbs {
				continue
			}
			lo, hi := r.Scale[0], r.Scale[1]
			if lo >= hi {
				return fmt.Errorf("topology: feedback rating %q of %q has an empty scale %d to %d", name, art, lo, hi)
			}
			if r.Pass < lo || r.Pass > hi {
				return fmt.Errorf("topology: feedback rating %q of %q has pass mark %d outside its scale %d to %d", name, art, r.Pass, lo, hi)
			}
		}
		if !a.Items.declared() {
			continue
		}
		if a.Items.Path == "" || a.Items.Key == "" {
			return fmt.Errorf("topology: feedback items of %q need a path and a key", art)
		}
		for _, field := range slices.Sorted(maps.Keys(a.Items.Fields)) {
			if len(a.Items.Fields[field]) == 0 {
				return fmt.Errorf("topology: feedback field %q of %q has no allowed value", field, art)
			}
		}
	}
	return nil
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

// ParseTopology reads the JSON a module's workflow() returns. It refuses a
// feedback block that is not well formed. It does not check jump targets or
// answers. That check is deferred (docs/mvp.md,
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
	if err := t.Feedback.check(); err != nil {
		return Topology{}, err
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
