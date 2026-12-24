package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
)

// The digest of a visit says what the visit was made from. Two visits with one
// digest had the same step, the same code, the same number and the same things
// taken in, also in two runs. The start record of the step holds it.

// visitForm names what a digest of a visit covers. A change of that gets a new
// name, so that a digest of the old form equals none of the new one.
const visitForm = "loom.visit/v1"

// MadeFrom is what a visit of a step was made from. The digest of the visit is
// that of this record, so a reader who finds two digests that differ sees here
// which part does. It holds no id of a run.
//
// It leaves out what Loom does not hold: the model, which the computer chooses
// and each model call names, what an outside service answers, and the version
// of Dagger.
type MadeFrom struct {
	Form string `json:"form"`
	// Step is the digest of what the workflow declares about the step.
	Step string `json:"step"`
	// Module is the digest of the code of the step at this launch. It is empty
	// when that code could not be read, and the visit then has no digest.
	Module string `json:"module,omitempty"`
	// Visit is the number of the visit in its run. It keeps two passes of a
	// loop apart that took in the same things.
	Visit int `json:"visit"`
	// Took holds a digest for each thing that the step got, by its source, such
	// as input/question, memory/recall, answer/plan or step/scope/angles.
	Took map[string]string `json:"took"`
}

// Digest returns the digest of the visit, or nothing when a part is not known.
func (m MadeFrom) Digest() (string, error) {
	if m.Module == "" {
		return "", nil
	}
	return digestOf(m)
}

// digestOf returns the digest of a value as JSON, in which the members of an
// object stand in the order of their names.
func digestOf(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// madeFrom returns what the visit that the run is in is made from. raw is the
// bundle that the step gets.
func (s *SQLite) madeFrom(r Run, raw []byte) (MadeFrom, error) {
	step, _ := r.Topology.Step(r.State)
	made := MadeFrom{Form: visitForm, Visit: r.Visits[r.State]}
	// The grants count with the values that the memory of the run puts in, as
	// the step is launched with them. When that fails, so does the launch, and
	// says why.
	granted, err := step.grantsFromBundle(raw)
	if err != nil {
		granted = step
	}
	if made.Step, err = digestOf(granted.declared()); err != nil {
		return MadeFrom{}, err
	}
	// Code that cannot be read is no fault of the record: the launch fails for
	// it and says why.
	if code, err := step.code(); err == nil {
		made.Module = code
	}
	entries, err := s.History(r.ID)
	if err != nil {
		return MadeFrom{}, err
	}
	made.Took, err = tookOf(raw, step, entries)
	if err != nil {
		return MadeFrom{}, fmt.Errorf("run %s: what the step %s took in: %w", r.ID, r.State, err)
	}
	return made, nil
}

// declared returns the step without what it never sees: where the run goes
// next, how often it may come back, and the place of a folder on this
// computer. The code that such a folder holds counts through code.
func (s Step) declared() Step {
	s.On, s.MaxVisits, s.Module, s.ModuleDigest, s.Inner = nil, 0, "", "", nil
	return s
}

// code returns the digest of the program of a step: of its module with the
// local packages that it uses, and of every module that it calls. For a remote
// module it is that of its reference, and for a workflow step that of the whole
// inner workflow as this run holds it.
func (s Step) code() (string, error) {
	if s.Kind == KindWorkflow {
		return s.Inner.code()
	}
	modules, err := modulesOf(s.Module)
	if err != nil {
		return "", err
	}
	var parts []string
	for _, module := range modules {
		digest := module
		if !IsRemoteModuleRef(module) {
			if digest, err = codeDigest(module); err != nil {
				return "", err
			}
		}
		parts = append(parts, digest)
	}
	return digestOf(parts)
}

// code returns the digest of an inner workflow: of its declaration, with its
// ways and the gates that are switched off, and of the code of its steps.
func (w *InnerWorkflow) code() (string, error) {
	if w == nil {
		return "", fmt.Errorf("the step has no inner workflow")
	}
	type innerStep struct {
		Declared  Step              `json:"declared"`
		On        map[string]string `json:"on"`
		MaxVisits int               `json:"max_visits"`
		Code      string            `json:"code,omitempty"`
	}
	t := w.Topology
	var steps []innerStep
	for _, s := range t.Steps {
		in := innerStep{Declared: s.declared(), On: s.On, MaxVisits: s.MaxVisits}
		// The page of a gate is what a person looks at. Its place is a folder
		// of this computer, and no step sees it.
		in.Declared.Page, in.Declared.Methods = nil, nil
		if s.Kind != KindGate {
			var err error
			if in.Code, err = s.code(); err != nil {
				return "", err
			}
		}
		steps = append(steps, in)
	}
	return digestOf(map[string]any{"entry": t.Entry, "steps": steps, "memory": t.Memory, "kinds": t.Kinds})
}

// tookOf returns a digest for each thing in the bundle of a step, by its
// source. The id of the run is not among them.
func tookOf(raw []byte, step Step, entries []Entry) (map[string]string, error) {
	var b bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("bundle: %w", err)
	}
	things := map[string]any{}
	for name, value := range members(b.Input) {
		things["input/"+name] = value
	}
	for name, m := range b.Memory {
		things["memory/"+name] = m.BoundMemory // it names the digest of its content
	}
	for id, output := range b.Outputs {
		data := members(output)
		if data == nil {
			things["step/"+id] = output // of a step from before takes
		}
		for name, value := range data {
			things["step/"+id+"/"+name] = value
		}
	}
	for id, files := range b.Files {
		for name, f := range files {
			if f.Content != nil {
				sum := sha256.Sum256([]byte(*f.Content))
				f.Digest = hex.EncodeToString(sum[:])
			}
			things["step/"+id+"/"+name] = map[string]string{"media_type": f.MediaType, "digest": f.Digest}
		}
	}
	answers := maps.Clone(b.Answers)
	if b.Answer != nil {
		if answers == nil {
			answers = map[string]*bundleAnswer{}
		}
		answers[b.Answer.Step] = b.Answer
		things["answer"] = b.Answer.Step // the newest one, which the step gets by itself
	}
	for id, answer := range answers {
		given, err := givenAt(entries, id)
		if err != nil {
			return nil, err
		}
		things["answer/"+id] = map[string]any{"answer": answer, "time": given}
	}
	if step.Snapshot != "" {
		ref, ok, err := FrozenSnapshot(entries)
		if err != nil {
			return nil, err
		}
		if ok {
			things["snapshot"] = ref.Digest
		}
	}
	took := make(map[string]string, len(things))
	for name, thing := range things {
		digest, err := digestOf(thing)
		if err != nil {
			return nil, err
		}
		took[name] = digest
	}
	return took, nil
}

// givenAt returns the time of the last answer at a gate, because what a person
// says once is not what they say another time. The answer that Loom writes at
// a gate that is switched off is always the same one, and has no time here.
func givenAt(entries []Entry, gate string) (string, error) {
	e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventGateAnswer && e.Step == gate })
	if !ok {
		return "", nil
	}
	var attrs struct {
		Method string `json:"method"`
	}
	if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
		return "", fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	if attrs.Method == MethodOff {
		return "", nil
	}
	return e.Time, nil
}
