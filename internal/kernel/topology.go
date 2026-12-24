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
	KindAgent    = "agent"
	KindProcess  = "process"
	KindWorkflow = "workflow"
	KindGate     = "gate"
)

// launched reports whether the kernel launches a module for the step: an
// agent step, or a process step, which is an agent step with no model.
func (s Step) launched() bool { return s.Kind == KindAgent || s.Kind == KindProcess }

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
	// ParseManifest checks it.
	Feedback Feedback `json:"feedback,omitzero"`

	// Memory declares the memory of the workflow, by memory name. It is
	// optional. ParseManifest checks it.
	Memory map[string]MemoryDecl `json:"memory,omitempty"`

	// Snapshot declares that the workflow reads a snapshot. It is optional,
	// and nil means that the workflow reads none. ParseManifest checks it.
	Snapshot *Snapshot `json:"snapshot,omitempty"`

	// Kinds declares the fields of the kinds that the steps give, by kind.
	// It is optional. ParseManifest checks it.
	Kinds map[string]KindDecl `json:"kinds,omitempty"`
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
// snapshot declaration. Only a step with a module names one, and only in a topology
// with a snapshot block, which declared reports. The name keeps the name
// rule, and the function of the step uses it for nothing else: it is not the
// bundle argument and not a secret of the step. The error names the step.
func (s Step) checkSnapshot(declared bool) error {
	if s.Snapshot == "" {
		return nil
	}
	if !s.launched() {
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

// MemoryDecl is one declared memory of a workflow. A run binds it to a
// project artifact when it starts, and a step writes through it only with
// write.
//
// MediaType is what the memory takes, such as application/pdf or image/*. It
// is optional, and a memory with none takes text only. With */* it takes a
// file of any kind.
type MemoryDecl struct {
	Description string `json:"description"`
	Write       bool   `json:"write,omitempty"`
	MediaType   string `json:"media_type,omitempty"`
}

// maxNameLen is the most characters a memory name or the name of a project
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
// breaks the name rule of memory names (assumption A5 of add-project-artifacts).
// So a project artifact has no slash, and never collides with a run's own
// artifact <run>/<name>.
func CheckProjectArtifactName(name string) error {
	if err := checkName(name); err != nil {
		return fmt.Errorf("project artifact name %q %w", name, err)
	}
	return nil
}

// checkMemory refuses a memory block that is not well formed. It names the
// memory.
func checkMemory(memory map[string]MemoryDecl) error {
	for _, name := range slices.Sorted(maps.Keys(memory)) {
		if err := checkName(name); err != nil {
			return fmt.Errorf("topology: memory name %q %w", name, err)
		}
		if strings.TrimSpace(memory[name].Description) == "" {
			return fmt.Errorf("topology: memory %q has no description", name)
		}
		if mt := memory[name].MediaType; mt != "" && !mediaTypePattern.MatchString(mt) {
			return fmt.Errorf("topology: memory %q: the media type %q has not the form type/subtype, in lowercase and with no parameter", name, mt)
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
			if err := checkMethods(a.Methods); err != nil {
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

// Method is one way through which a person gives feedback on an artifact.
// A method of the kind annotate names the module function that serves the
// page. A gate stored before gate kinds holds a list of methods too: there
// a method annotate also names the one artifact it shows and maps each
// result of the page to an answer of the gate (GatePage, GateShows).
type Method struct {
	Kind     string            `json:"kind"`
	Module   string            `json:"module,omitempty"`
	Function string            `json:"function,omitempty"`
	Inputs   []string          `json:"inputs,omitempty"`  // old gate: the one artifact the page shows
	Results  map[string]string `json:"results,omitempty"` // old gate: page result -> answer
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

// The results a page hands in at a review gate.
var pageResults = []string{"approve", "feedback"}

// checkMethods refuses a list of methods of an artifact that is not well
// formed. A method of an artifact names no input and no result.
func checkMethods(methods []Method) error {
	if len(methods) == 0 {
		return errors.New("the list of methods is empty")
	}
	seen := map[string]bool{}
	for i, m := range methods {
		switch m.Kind {
		case MethodCommand, MethodViewer:
			if seen[m.Kind] {
				return fmt.Errorf("lists the method %q more than once", m.Kind)
			}
			seen[m.Kind] = true
			if m.Module != "" || m.Function != "" || m.Inputs != nil || m.Results != nil {
				return fmt.Errorf("method %d: the method %q names no module, function, input or result", i+1, m.Kind)
			}
		case MethodAnnotate:
			if err := checkAnnotate(m); err != nil {
				return fmt.Errorf("method %d: %w", i+1, err)
			}
		default:
			return fmt.Errorf("method %d: unknown kind %q, want %q, %q or %q", i+1, m.Kind, MethodCommand, MethodViewer, MethodAnnotate)
		}
	}
	return nil
}

func checkAnnotate(m Method) error {
	if m.Module == "" {
		return fmt.Errorf("the method %q has no module", MethodAnnotate)
	}
	if m.Function == "" {
		return fmt.Errorf("the method %q has no function", MethodAnnotate)
	}
	if m.Inputs != nil {
		return fmt.Errorf("the method %q of an artifact names no input, because the artifact is its input", MethodAnnotate)
	}
	if m.Results != nil {
		return fmt.Errorf("the method %q of an artifact names no result, because it answers no gate", MethodAnnotate)
	}
	return nil
}

// gateKinds are the gate kinds that a workflow may declare.
var gateKinds = []string{GateChoice, GateReview, GateForm}

// check refuses a list of methods on any step, tools of a model on a process,
// and a gate whose form is not
// well formed: an unknown gate kind, shows or a page on a gate that is not
// a review, a review that shows nothing, and a page that shows other than
// one artifact, has no module, or maps a result that is unknown or an
// answer that the gate does not declare. It names the step.
func (s Step) check() error {
	if s.Methods != nil {
		if s.Kind != KindGate {
			return fmt.Errorf("topology: step %q is of the kind %q and takes no list of methods", s.ID, s.Kind)
		}
		return fmt.Errorf("topology: gate %q lists methods, and a gate lists no methods: it declares its gate_kind (%s), "+
			"and each method that serves that kind answers it", s.ID, strings.Join(gateKinds, " or "))
	}
	if s.Kind == KindProcess && s.BuiltinTools != nil {
		return fmt.Errorf("topology: step %q is a process and names builtin_tools, which are tools of a model, and a process has none", s.ID)
	}
	if s.Kind != KindGate {
		if s.Optional || s.WhenOff != "" {
			return fmt.Errorf("topology: step %q is of the kind %q and is optional, and only a gate can be", s.ID, s.Kind)
		}
		if s.Asks != nil {
			return fmt.Errorf("topology: step %q is of the kind %q and names asks, and only a gate asks", s.ID, s.Kind)
		}
		return nil
	}
	if s.GateKind != "" && !slices.Contains(gateKinds, s.GateKind) {
		return fmt.Errorf("topology: gate %q has the unknown gate_kind %q (gate kinds: %s)", s.ID, s.GateKind, strings.Join(gateKinds, ", "))
	}
	if err := s.checkOptional(); err != nil {
		return err
	}
	kind := s.GateKindOf()
	if kind != GateForm && s.Fields != nil {
		return fmt.Errorf("topology: gate %q is a %s and declares fields, and only a form takes fields", s.ID, kind)
	}
	if kind == GateForm {
		if s.Shows != nil {
			return fmt.Errorf("topology: gate %q is a form and declares shows, and only a review shows artifacts", s.ID)
		}
		if s.Page != nil {
			return fmt.Errorf("topology: gate %q is a form and names a page, and only a review has a page", s.ID)
		}
		return s.checkFields()
	}
	if kind != GateReview {
		if s.Shows != nil {
			return fmt.Errorf("topology: gate %q is a %s and declares shows, and only a review shows artifacts", s.ID, kind)
		}
		if s.Page != nil {
			return fmt.Errorf("topology: gate %q is a %s and names a page, and only a review has a page", s.ID, kind)
		}
		return nil
	}
	if len(s.Shows) == 0 {
		return fmt.Errorf("topology: gate %q is a review and shows nothing: a review declares shows, a list of one or more artifact names", s.ID)
	}
	for _, name := range s.Shows {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("topology: gate %q shows an artifact with no name", s.ID)
		}
	}
	if s.Page == nil {
		return nil
	}
	if len(s.Shows) != 1 {
		return fmt.Errorf("topology: gate %q has a page and shows %d artifacts, and a page shows one artifact", s.ID, len(s.Shows))
	}
	if err := s.Page.check(s.Answers); err != nil {
		return fmt.Errorf("topology: the page of gate %q %w", s.ID, err)
	}
	return nil
}

// FieldTypes are the types of a field of a form.
var FieldTypes = []string{FieldText, FieldNumber, FieldBoolean, FieldOneOf}

// checkFields refuses a form that declares no field, a field of an unknown
// type, a pick with no values, and values on a field that is not a pick. It
// names the gate and the field.
func (s Step) checkFields() error {
	if len(s.Fields) == 0 {
		return fmt.Errorf("topology: gate %q is a form and declares no field: a form declares fields, a map of one or more fields", s.ID)
	}
	for _, name := range slices.Sorted(maps.Keys(s.Fields)) {
		f := s.Fields[name]
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("topology: gate %q declares a field with no name", s.ID)
		}
		if !slices.Contains(FieldTypes, f.Type) {
			return fmt.Errorf("topology: gate %q: field %q has the unknown type %q (types: %s)", s.ID, name, f.Type, strings.Join(FieldTypes, ", "))
		}
		if f.Type == FieldOneOf && len(f.Values) == 0 {
			return fmt.Errorf("topology: gate %q: field %q is a one_of and declares no values: a pick declares values, a list of one or more texts", s.ID, name)
		}
		if f.Type != FieldOneOf && f.Values != nil {
			return fmt.Errorf("topology: gate %q: field %q is a %s and declares values, and only a one_of has values", s.ID, name, f.Type)
		}
	}
	return nil
}

// check refuses a page with no module or no function, and a map of results
// that misses approve or feedback, maps an unknown result, or maps to an
// answer that is not one of the gate's answers.
func (p ReviewPage) check(answers []string) error {
	if strings.TrimSpace(p.Module) == "" {
		return errors.New("has no module")
	}
	if strings.TrimSpace(p.Function) == "" {
		return errors.New("has no function")
	}
	for _, result := range slices.Sorted(maps.Keys(p.Results)) {
		if !slices.Contains(pageResults, result) {
			return fmt.Errorf("maps the unknown result %q, want %q and %q", result, pageResults[0], pageResults[1])
		}
	}
	for _, result := range pageResults {
		answer, ok := p.Results[result]
		if !ok {
			return fmt.Errorf("maps no answer to the result %q", result)
		}
		if !slices.Contains(answers, answer) {
			return fmt.Errorf("maps the result %q to %q, which the gate does not declare (answers: %s)",
				result, answer, strings.Join(answers, ", "))
		}
	}
	return nil
}

// The types of a field of a form.
const (
	FieldText    = "text"
	FieldNumber  = "number"
	FieldBoolean = "boolean"
	FieldOneOf   = "one_of"
)

// Field is one field of a form gate: its type, whether an answer must give
// it, and for a one_of the values that it may take.
type Field struct {
	Type     string   `json:"type"`
	Required bool     `json:"required,omitempty"`
	Values   []string `json:"values,omitempty"`
}

// Step is one state of a run. An agent step is launched, and so is a process
// step, which has every field of an agent step but BuiltinTools. A workflow
// step starts a run inside the run. A gate waits for an answer.
type Step struct {
	ID        string            `json:"id"`
	Kind      string            `json:"kind"`
	Module    string            `json:"module,omitempty"`     // agent: Dagger module ref
	MaxVisits int               `json:"max_visits,omitempty"` // 0 means no limit
	Config    json.RawMessage   `json:"config,omitempty"`     // agent: opaque JSON object passed in bundle.config
	Secrets   map[string]string `json:"secrets,omitempty"`    // agent: argument name -> environment variable
	Answers   []string          `json:"answers,omitempty"`    // gate
	On        map[string]string `json:"on,omitempty"`         // outcome or answer -> step id, deliver, or abandon

	// GateKind is the gate kind of a gate: choice, review, or empty, which
	// is a choice. Shows names the artifacts that a review shows, and Page
	// is the page of a review, which is optional. Fields declares the fields
	// of a form. GateKindOf, GateShows and GatePage read them.
	GateKind string           `json:"gate_kind,omitempty"` // gate
	Shows    []string         `json:"shows,omitempty"`     // gate: review
	Page     *ReviewPage      `json:"page,omitempty"`      // gate: review
	Fields   map[string]Field `json:"fields,omitempty"`    // gate: form

	// Title and Text are what the gate asks, in the words of the workflow.
	// Both are optional: WaitingGates says what stands in their place. Asks
	// names a thing that a step gives, a JSON object with a title and a text,
	// which come before the words of the workflow.
	Title string `json:"title,omitempty"` // gate
	Text  string `json:"text,omitempty"`  // gate
	Asks  *Take  `json:"asks,omitempty"`  // gate

	// Methods lists the methods of a gate in the old form, as a run stored
	// before gate kinds holds it. A workflow manifest may not declare it.
	// GateKindOf reads it as a gate kind: a list that holds a method
	// annotate is a review, with the page and the input of that method, and
	// any other list a choice. The command line and the viewer serve every
	// kind (GateMethods).
	Methods []Method `json:"methods,omitempty"` // gate

	// BuiltinTools names the tools of the runner's own that the step's model
	// may use (ADR 0007). In a workflow manifest,
	// a step without the list gets the runner's default and an empty list gives
	// none. The runner settles that when the run starts, so on a run nil means
	// none.
	BuiltinTools []string `json:"builtin_tools,omitempty"` // agent

	// Snapshot names the argument of the step's function that takes the
	// snapshot folder. It is optional, and a step with no name reads no
	// snapshot. ParseManifest checks it.
	Snapshot string `json:"snapshot,omitempty"` // agent

	// Takes names what the step gets, and Gives what it hands over. The
	// kernel puts nothing else into the bundle, and refuses anything else in
	// the envelope. Both are nil on a run stored before steps declared them:
	// such a step gets every earlier output, and may hand over anything. An
	// empty list is kept apart from nil in JSON, and means nothing.
	Takes []Take `json:"takes,omitzero"` // agent
	Gives []Give `json:"gives,omitzero"` // agent

	// Grants names what the step may reach outside, through the gateway. It
	// is optional, and a step without it reaches nothing there. A workflow
	// step reaches nothing itself: its grants are the most that the steps of
	// its inner run may have.
	Grants []Grant `json:"grants,omitempty"` // agent

	// Optional says that a person can switch the gate off when a run starts,
	// and WhenOff is the answer that the run then goes on with. Off is that
	// choice: it is part of the topology of the run, and no manifest has it.
	Optional bool   `json:"optional,omitempty"` // gate
	WhenOff  string `json:"when_off,omitempty"` // gate
	Off      bool   `json:"off,omitempty"`      // gate

	// Workflow names the workflow whose run a workflow step starts. Inputs
	// says what the question and the prompt of that inner run are, and Memory
	// which memory of this workflow each memory of the inner one gets.
	// LoadWorkflow sets Inner. inner.go holds the checks.
	Workflow string             `json:"workflow,omitempty"` // workflow
	Each     *Each              `json:"each,omitempty"`     // workflow step: one inner run for every item of a list
	Inputs   map[string]Binding `json:"inputs,omitempty"`   // workflow
	Memory   map[string]string  `json:"memory,omitempty"`   // workflow
	Inner    *InnerWorkflow     `json:"inner,omitempty"`    // workflow

	// ModuleDigest is the digest of the code of a local module, with the local
	// packages that it uses. LoadWorkflow sets it on the steps of an inner
	// workflow only: each inner run of a step gets the same program, or none
	// (moduleChanged).
	ModuleDigest string `json:"module_digest,omitempty"` // agent, process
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
