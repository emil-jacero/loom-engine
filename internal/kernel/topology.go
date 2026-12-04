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

// SchemaV1 is the schema identifier of a loom.workflow/v1 manifest.
const SchemaV1 = "loom.workflow/v1"

// Reserved terminal transition targets in a loom.workflow/v1 manifest.
const (
	TerminalDeliver = "deliver"
	TerminalAbandon = "abandon"
)

// Topology is every path a run can take. It is copied onto the run at start.
type Topology struct {
	Schema string `json:"schema,omitempty"`
	Name   string `json:"name"`
	Entry  string `json:"entry,omitempty"`
	Steps  []Step `json:"steps"`

	// Feedback declares what a person can rate and correct. It is optional.
	// ParseTopology and ParseManifest check it.
	Feedback Feedback `json:"feedback,omitzero"`

	// Slots declares the slots of the workflow, by slot name. It is optional.
	// ParseTopology and ParseManifest check it.
	Slots Slots `json:"slots,omitempty"`

	// Snapshot declares that the workflow reads a snapshot. It is optional,
	// and nil means that the workflow reads none. ParseTopology and
	// ParseManifest check it.
	Snapshot *Snapshot `json:"snapshot,omitempty"`
}

func (t Topology) isManifest() bool {
	return t.Schema == SchemaV1
}

// Snapshot is the optional block of a topology that declares that the
// workflow reads a snapshot (docs/snapshots.md). A step that reads the snapshot names
// the argument of its function that takes the folder, in Step.Snapshot.
type Snapshot struct {
	// Description says what the snapshot holds. It is not empty.
	Description string `json:"description"`
}

// check refuses a snapshot block with no description. It names the block.
func (s *Snapshot) check() error {
	if s == nil {
		return nil
	}
	if strings.TrimSpace(s.Description) == "" {
		return errors.New("topology: the snapshot block has no description")
	}
	return nil
}

// bundleArgument is the argument of every step function that takes the
// bundle. A step cannot name it as its snapshot argument.
const bundleArgument = "bundle"

// maxArgumentLen is the most characters the name of a snapshot argument may
// have.
const maxArgumentLen = 64

// checkArgumentName refuses the name of a snapshot argument that breaks the
// name rule: lowercase letters, digits and underscores, a letter first, at
// most 64 characters. The caller passes a name that is not empty.
func checkArgumentName(name string) error {
	if name[0] < 'a' || name[0] > 'z' {
		return errors.New("does not start with a lowercase letter")
	}
	for _, c := range name {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return errors.New("holds a character other than a lowercase letter, a digit or an underscore")
		}
	}
	// Every character is one byte here, so the length in bytes is the count.
	if len(name) > maxArgumentLen {
		return fmt.Errorf("has %d characters, and an argument name has at most %d", len(name), maxArgumentLen)
	}
	return nil
}

// checkSnapshot refuses a snapshot argument that breaks a rule of the
// snapshot declaration. Only an agent step names one, and only in a topology
// with a snapshot block, which declared reports. The name keeps the name
// rule, and the function of the step uses it for nothing else: it is not the
// bundle argument and not a secret of the step. The error names the step.
func (s Step) checkSnapshot(declared bool) error {
	if s.Snapshot == "" {
		return nil
	}
	if s.Kind != KindAgent {
		return fmt.Errorf("topology: step %q is of the kind %q and takes no snapshot argument", s.ID, s.Kind)
	}
	if !declared {
		return fmt.Errorf("topology: step %q names the snapshot argument %q, and the topology has no snapshot block", s.ID, s.Snapshot)
	}
	if err := checkArgumentName(s.Snapshot); err != nil {
		return fmt.Errorf("topology: snapshot argument %q of step %q %w", s.Snapshot, s.ID, err)
	}
	if s.Snapshot == bundleArgument {
		return fmt.Errorf("topology: step %q names the snapshot argument %q, which takes the bundle", s.ID, s.Snapshot)
	}
	if _, ok := s.Secrets[s.Snapshot]; ok {
		return fmt.Errorf("topology: step %q names the snapshot argument %q, which is also a secret of the step", s.ID, s.Snapshot)
	}
	return nil
}

// Slots maps each slot name of a workflow to its declaration.
type Slots map[string]Slot

// Slot is one declared slot of a workflow.
type Slot struct {
	Description string `json:"description"`
	Write       bool   `json:"write,omitempty"`
}

// maxNameLen is the most characters a slot name or the name of a project
// artifact may have.
const maxNameLen = 64

// checkName refuses a name that breaks the name rule: lowercase letters,
// digits and hyphens, a letter or a digit first, at most 64 characters.
func checkName(name string) error {
	if name == "" {
		return errors.New("is empty")
	}
	if len(name) > maxNameLen {
		return fmt.Errorf("has %d characters, and a name has at most %d", len(name), maxNameLen)
	}
	if name[0] == '-' {
		return errors.New("starts with a hyphen, and a name starts with a letter or a digit")
	}
	for _, c := range name {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return errors.New("holds a character other than a lowercase letter, a digit or a hyphen")
		}
	}
	return nil
}

// CheckProjectArtifactName refuses the name of a project artifact that
// breaks the name rule of slot names (assumption A5 of add-project-artifacts).
// So a project artifact has no slash, and never collides with a run's own
// artifact <run>/<name>.
func CheckProjectArtifactName(name string) error {
	if err := checkName(name); err != nil {
		return fmt.Errorf("project artifact name %q %w", name, err)
	}
	return nil
}

// check refuses a slots block that is not well formed. It names the slot.
func (s Slots) check() error {
	for _, name := range slices.Sorted(maps.Keys(s)) {
		if err := checkName(name); err != nil {
			return fmt.Errorf("topology: slot name %q %w", name, err)
		}
		if strings.TrimSpace(s[name].Description) == "" {
			return fmt.Errorf("topology: slot %q has no description", name)
		}
	}
	return nil
}

// Feedback is the optional block of a topology that declares feedback fields.
type Feedback struct {
	// Scopes maps each scope name to its description.
	Scopes map[string]string `json:"scopes,omitempty"`
	// Artifacts maps an artifact name to what a person can rate and correct on it.
	Artifacts map[string]FeedbackArtifact `json:"artifacts,omitempty"`
}

// FeedbackArtifact declares the ratings, the correctable items and the
// methods of feedback of one artifact.
type FeedbackArtifact struct {
	Ratings map[string]Rating `json:"ratings,omitempty"`
	Items   Items             `json:"items,omitzero"`
	// Methods lists how a person gives feedback on the artifact. It is
	// optional. A method on an artifact names no input and no result.
	Methods []Method `json:"methods,omitempty"`
}

// UnmarshalJSON reads the artifact and names the rating that it cannot read.
func (a *FeedbackArtifact) UnmarshalJSON(data []byte) error {
	var raw struct {
		Ratings map[string]json.RawMessage `json:"ratings"`
		Items   Items                      `json:"items"`
		Methods []Method                   `json:"methods"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	a.Items = raw.Items
	a.Methods = raw.Methods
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
		if a.Methods != nil {
			if err := checkMethods(a.Methods, nil); err != nil {
				return fmt.Errorf("topology: feedback methods of %q: %w", art, err)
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

// Method kinds: how a person answers a gate or gives feedback on an artifact.
const (
	MethodCommand  = "command"  // the command line
	MethodAnnotate = "annotate" // a page that a module function serves
)

// Method is one way through which a person answers a gate or gives feedback
// on an artifact. A method of the kind annotate names the module function
// that serves the page. At a gate it also names the one artifact it shows
// and maps each result of the page to an answer of the gate.
type Method struct {
	Kind     string            `json:"kind"`
	Module   string            `json:"module,omitempty"`
	Function string            `json:"function,omitempty"`
	Inputs   []string          `json:"inputs,omitempty"`  // gate: the one artifact the page shows
	Results  map[string]string `json:"results,omitempty"` // gate: page result -> answer
}

// MethodKinds returns the kinds of a list of methods, in the order of the
// list. A target with no list allows the command line only.
func MethodKinds(methods []Method) []string {
	if methods == nil {
		return []string{MethodCommand}
	}
	kinds := make([]string, len(methods))
	for i, m := range methods {
		kinds[i] = m.Kind
	}
	return kinds
}

// MethodName names a kind of method for a person, as an error prints it.
func MethodName(kind string) string {
	if kind == MethodCommand {
		return "the command line"
	}
	return fmt.Sprintf("the method %q", kind)
}

// AllowsMethod reports whether a list of methods allows the kind. A target
// with no list allows the command line only.
func AllowsMethod(methods []Method, kind string) bool {
	return slices.Contains(MethodKinds(methods), kind)
}

// The results a page of the kind annotate hands in at a gate.
var pageResults = []string{"approve", "feedback"}

// checkMethods refuses a list of methods that is not well formed. A gate
// passes its declared answers. An artifact passes nil, and then a method
// may name no input and no result.
func checkMethods(methods []Method, gate *Step) error {
	if len(methods) == 0 {
		return errors.New("the list of methods is empty")
	}
	commands := 0
	for i, m := range methods {
		switch m.Kind {
		case MethodCommand:
			commands++
			if commands > 1 {
				return fmt.Errorf("lists the method %q more than once", MethodCommand)
			}
			if m.Module != "" || m.Function != "" || m.Inputs != nil || m.Results != nil {
				return fmt.Errorf("method %d: the method %q names no module, function, input or result", i+1, MethodCommand)
			}
		case MethodAnnotate:
			if err := checkAnnotate(m, gate); err != nil {
				return fmt.Errorf("method %d: %w", i+1, err)
			}
		default:
			return fmt.Errorf("method %d: unknown kind %q, want %q or %q", i+1, m.Kind, MethodCommand, MethodAnnotate)
		}
	}
	return nil
}

func checkAnnotate(m Method, gate *Step) error {
	if m.Module == "" {
		return fmt.Errorf("the method %q has no module", MethodAnnotate)
	}
	if m.Function == "" {
		return fmt.Errorf("the method %q has no function", MethodAnnotate)
	}
	if gate == nil {
		if m.Inputs != nil {
			return fmt.Errorf("the method %q of an artifact names no input, because the artifact is its input", MethodAnnotate)
		}
		if m.Results != nil {
			return fmt.Errorf("the method %q of an artifact names no result, because it answers no gate", MethodAnnotate)
		}
		return nil
	}
	if len(m.Inputs) != 1 {
		return fmt.Errorf("the method %q names %d inputs, and a page takes one input", MethodAnnotate, len(m.Inputs))
	}
	if strings.TrimSpace(m.Inputs[0]) == "" {
		return fmt.Errorf("the method %q names an input with no name, and a page takes one input", MethodAnnotate)
	}
	for _, result := range pageResults {
		answer, ok := m.Results[result]
		if !ok {
			return fmt.Errorf("the method %q maps no answer to the result %q", MethodAnnotate, result)
		}
		if !slices.Contains(gate.Answers, answer) {
			return fmt.Errorf("the method %q maps the result %q to %q, which the gate does not declare (answers: %s)",
				MethodAnnotate, result, answer, strings.Join(gate.Answers, ", "))
		}
	}
	for _, result := range slices.Sorted(maps.Keys(m.Results)) {
		if !slices.Contains(pageResults, result) {
			return fmt.Errorf("the method %q maps the unknown result %q, want %q and %q", MethodAnnotate, result, pageResults[0], pageResults[1])
		}
	}
	return nil
}

// check refuses a list of methods on a step that is not a gate, and a list
// on a gate that is not well formed. It names the step.
func (s Step) check() error {
	if s.Methods == nil {
		return nil
	}
	if s.Kind != KindGate {
		return fmt.Errorf("topology: step %q is of the kind %q and takes no list of methods", s.ID, s.Kind)
	}
	if err := checkMethods(s.Methods, &s); err != nil {
		return fmt.Errorf("topology: methods of gate %q: %w", s.ID, err)
	}
	return nil
}

// Step is one state of a run. An agent step is launched. A gate waits for an
// answer.
type Step struct {
	ID         string            `json:"id"`
	Kind       string            `json:"kind"`
	Module     string            `json:"module,omitempty"`      // agent (manifest): Dagger module ref
	Function   string            `json:"function,omitempty"`    // agent (legacy): the module function
	MaxVisits  int               `json:"max_visits,omitempty"`  // 0 means no limit
	Config     json.RawMessage   `json:"config,omitempty"`      // agent (manifest): opaque JSON object passed in bundle.config
	Secrets    map[string]string `json:"secrets,omitempty"`     // agent: argument name -> environment variable
	Answers    []string          `json:"answers,omitempty"`     // gate
	ContinueOn string            `json:"continue_on,omitempty"` // gate (legacy): the answer that goes on
	Jumps      []Jump            `json:"jumps,omitempty"`       // legacy
	On         map[string]string `json:"on,omitempty"`          // manifest: outcome or answer -> step id, deliver, or abandon

	// Methods lists how a person answers the gate. It is optional. A gate
	// with no list takes the command line only.
	Methods []Method `json:"methods,omitempty"` // gate

	// BuiltinTools names the tools of the runner's own that the step's model
	// may use (ADR 0007). In a workflow manifest or the JSON a module returns,
	// a step without the list gets the runner's default and an empty list gives
	// none. The runner settles that when the run starts, so on a run nil means
	// none.
	BuiltinTools []string `json:"builtin_tools,omitempty"` // agent

	// Snapshot names the argument of the step's function that takes the
	// snapshot folder. It is optional, and a step with no name reads no
	// snapshot. ParseTopology and ParseManifest check it.
	Snapshot string `json:"snapshot,omitempty"` // agent
}

// Jump leaves the written order: on this outcome or answer, go to that step.
type Jump struct {
	On string `json:"on"`
	To string `json:"to"`
}

// ParseTopology reads the JSON a module's workflow() returns. It refuses a
// list of methods, a feedback block, a slots block and a snapshot declaration
// that are not well formed. It does not check jump targets, or the answers of
// a gate outside its list of methods. That check is deferred (docs/mvp.md,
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
	for _, s := range t.Steps {
		if err := s.check(); err != nil {
			return Topology{}, err
		}
	}
	if err := t.Feedback.check(); err != nil {
		return Topology{}, err
	}
	if err := t.Slots.check(); err != nil {
		return Topology{}, err
	}
	if err := t.Snapshot.check(); err != nil {
		return Topology{}, err
	}
	for _, s := range t.Steps {
		if err := s.checkSnapshot(t.Snapshot != nil); err != nil {
			return Topology{}, err
		}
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
