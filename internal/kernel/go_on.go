package kernel

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// A run can go on from a step of a run that has ended. That makes a new run,
// and the old one never changes. The visits before that step are not launched
// again and not copied: the new run points at their entries in the journal of
// the run that did them. This file makes such a run. history.go reads it.

// ErrCannotGoOn is wrapped by the refusal of a run that cannot go on from the
// step that a person names. The error says why.
var ErrCannotGoOn = errors.New("cannot go on")

// ChangedWorkflow is the refusal of a run whose workflow is not what it was
// when the run started, until the person says that they want it so.
type ChangedWorkflow struct {
	Run, Workflow string
	Steps         []string // the steps from there on whose code changed, when Loom knows them
}

func (e *ChangedWorkflow) Error() string {
	what := "the workflow " + e.Workflow
	if len(e.Steps) > 0 {
		what += ", in the code of " + strings.Join(e.Steps, " and ") + ","
	}
	return fmt.Sprintf("run %s: %s has changed since the run started, and Loom keeps no copy of it: say that the run goes on with the workflow as it is now", e.Run, what)
}

func (e *ChangedWorkflow) Unwrap() error { return ErrCannotGoOn }

// From names the visit of an earlier run from which a run goes on.
type From struct {
	Run   string `json:"run"`
	Step  string `json:"step"`
	Visit int    `json:"visit"`
	// Visits holds how often each step was entered when the visit began, with
	// that visit. The new run counts on from there.
	Visits map[string]int `json:"visits"`
	// WithChanges says that the workflow had changed since the earlier run
	// started, and that the person wanted it so.
	WithChanges bool `json:"with_changes,omitempty"`
}

// Change is one thing that a person changed in what a run takes over. What is
// its source, as in the digest of a visit: input/question, memory/recall,
// answer/plan or step/scope/angles.
type Change struct {
	What string `json:"what"`

	Value   *string                    `json:"value,omitempty"`   // of an input; an empty one takes it away
	Memory  *BoundMemory               `json:"memory,omitempty"`  // of a memory
	Thing   *ArtifactRef               `json:"thing,omitempty"`   // of a thing that a step gave
	Data    json.RawMessage            `json:"data,omitempty"`    // the content of a thing that is data
	Comment *string                    `json:"comment,omitempty"` // of an answer
	Fields  map[string]json.RawMessage `json:"fields,omitempty"`  // of an answer
}

// source splits the name of a change: its kind, and the name in that kind.
// For a thing of a step, name is the step and thing the name in its gives.
func (c Change) source() (kind, name, thing string) {
	kind, name, _ = strings.Cut(c.What, "/")
	if kind == "step" {
		name, thing, _ = strings.Cut(name, "/")
	}
	return kind, name, thing
}

// GoOn says from where a run goes on, and with what changed.
type GoOn struct {
	Run  string
	Step string
	// Visit is the number of the visit, and 0 means the last one.
	Visit int
	// Inputs holds the inputs to change, by name. An empty prompt takes the
	// prompt away.
	Inputs map[string]string
	// Memory holds the memory to bind anew, by name.
	Memory map[string]BoundMemory
	// Things holds the content to put in place of what a step gave, by step
	// and name, as <step>/<name>.
	Things map[string][]byte
	// Comments and Fields change what a person said at a gate, by gate. The
	// answer itself can lead another way, so for that a run goes on from the
	// gate.
	Comments map[string]string
	Fields   map[string]map[string]json.RawMessage
	// WithChanges takes the workflow as it is now, also when it has changed.
	WithChanges bool
}

// GoOnFrom returns the run that goes on as g says, with the workflow as it is
// in its folder now. The run is not created yet: CreateRun does that. A refusal
// wraps ErrCannotGoOn and says why.
func (s *SQLite) GoOnFrom(g GoOn, wf LoadedWorkflow) (Run, error) {
	old, visits, err := s.canGoOn(g.Run)
	if err != nil {
		return Run{}, err
	}
	refuse := func(format string, args ...any) (Run, error) {
		return Run{}, fmt.Errorf("run %s: %w: "+format, append([]any{g.Run, ErrCannotGoOn}, args...)...)
	}
	at, err := findVisit(g, visits)
	if err != nil {
		return Run{}, err
	}
	top := wf.Topology
	step, ok := top.Step(g.Step)
	if !ok {
		return refuse("its workflow has no step %q any more", g.Step)
	}
	changed, err := s.workflowChanged(old, wf, g.Step, visits)
	if err != nil {
		return Run{}, err
	}
	if changed != nil && !g.WithChanges {
		return Run{}, changed
	}
	// The gates that were off stay off. One that can no longer be off waits, and
	// so does the one from which the person goes on, because they want to answer.
	for _, gate := range old.Topology.GatesOff() {
		if gate == g.Step {
			continue
		}
		if err := top.SwitchOff(gate); err != nil && changed == nil {
			return Run{}, err
		}
	}
	step, _ = top.Step(g.Step)

	history, err := s.History(old.ID)
	if err != nil {
		return Run{}, err
	}
	taken := visits[:slices.IndexFunc(visits, func(v Visit) bool { return v.Step == at.Step && v.Number == at.Number })]
	r := Run{
		ID: NewRunID(), Workflow: top.Name, Module: wf.Dir, ModuleDigest: wf.Digest, Topology: top, Modules: wf.Modules,
		State: g.Step, Status: entryStatus(step), Visits: maps.Clone(at.counts),
		From: &From{Run: old.ID, Step: at.Step, Visit: at.Number, Visits: at.counts, WithChanges: changed != nil},
	}
	r.taken = takenRows(taken, at, history)
	if err := s.changeInputs(&r, old, g, history); err != nil {
		return Run{}, err
	}
	if err := s.changeWhatWasSaid(&r, g, taken, history); err != nil {
		return Run{}, err
	}
	for _, c := range r.Changes {
		if !top.usedFrom(g.Step, c) {
			return refuse("no step from %s on takes %s, so a change of it changes nothing", g.Step, c.What)
		}
	}
	drafts, err := s.draftsToAnswer(top, g.Step, taken)
	if err != nil {
		return Run{}, err
	}
	for _, d := range drafts {
		if err := s.canStillCount(g.Run, d); err != nil {
			return Run{}, err
		}
		for _, c := range r.Changes {
			if kind, name, _ := c.source(); kind == "step" && name == d.step {
				return refuse("the gate %s asks about %s@%d, which the step %s wrote. That stays as it is, so a yes would not count for a changed %s. Say at the gate what has to be different, or go on from %s",
					d.gate, d.wrote.Artifact, d.wrote.Revision, d.step, c.What, d.step)
			}
		}
		if !slices.ContainsFunc(slices.Collect(maps.Values(r.Memory)), func(m BoundMemory) bool { return m.Artifact == d.wrote.Artifact }) {
			return refuse("the gate %s asks about %s@%d, and the run would be bound to another artifact, so a yes would count for neither. Go on from %s",
				d.gate, d.wrote.Artifact, d.wrote.Revision, d.step)
		}
	}
	return r, nil
}

// draft is a revision of a project artifact that a taken visit wrote, and that
// a gate asks about once more in the run that goes on.
type draft struct {
	step, gate string
	wrote      ArtifactAt
}

// draftsToAnswer returns the drafts of a run that goes on from a step: what the
// last taken visit of each step wrote through a memory, when the run can come
// to a gate that shows something of that visit before the step runs again.
func (s *SQLite) draftsToAnswer(t Topology, from string, taken []Visit) ([]draft, error) {
	last := map[string]Visit{}
	for _, v := range taken {
		last[v.Step] = v
	}
	var drafts []draft
	for _, id := range slices.Sorted(maps.Keys(last)) {
		v := last[id]
		journal, err := s.Journal(v.Run)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(journal, func(e Entry) bool { return e.Seq == v.End && e.Event == EventStepEnd })
		if i < 0 {
			continue // a gate
		}
		bound, err := ReadBoundMemory(journal)
		if err != nil {
			return nil, err
		}
		wrote, err := writtenIn(journal[i], bound)
		if err != nil {
			return nil, err
		}
		if len(wrote) == 0 {
			continue
		}
		for _, gate := range t.gatesBefore(from, id) {
			if slices.ContainsFunc(gate.GateShows(), func(name string) bool { _, ok := thingOf(journal[i], name); return ok }) {
				for _, at := range wrote {
					drafts = append(drafts, draft{id, gate.ID, at})
				}
				break
			}
		}
	}
	return drafts, nil
}

// gatesBefore returns the gates that a run can reach from the step from, with
// that step, before it comes to the step until.
func (t Topology) gatesBefore(from, until string) []Step {
	var gates []Step
	seen, queue := map[string]bool{until: true}, []string{from}
	for len(queue) > 0 {
		step, ok := t.Step(queue[0])
		queue = queue[1:]
		if !ok || seen[step.ID] {
			continue
		}
		seen[step.ID] = true
		if step.Kind == KindGate {
			gates = append(gates, step)
		}
		for _, result := range slices.Sorted(maps.Keys(step.On)) {
			queue = append(queue, step.On[result])
		}
	}
	return gates
}

// canStillCount refuses to go on to the question about a draft when a newer
// revision counts already: a yes to the draft would then change nothing.
func (s *SQLite) canStillCount(run string, d draft) error {
	newest, ok, err := s.NewestThatCounts(d.wrote.Artifact)
	if err != nil || !ok || newest.Number <= d.wrote.Revision {
		return err
	}
	return fmt.Errorf("run %s: %w: the gate %s asks about %s@%d, and @%d is newer and counts already, so a yes would change nothing. Start a new run",
		run, ErrCannotGoOn, d.gate, d.wrote.Artifact, d.wrote.Revision, newest.Number)
}

// canGoOn returns a run that can go on, with its visits, or says why it
// cannot.
func (s *SQLite) canGoOn(id string) (Run, []Visit, error) {
	refuse := func(why string, args ...any) error {
		return fmt.Errorf("run %s: %w: "+why, append([]any{id, ErrCannotGoOn}, args...)...)
	}
	old, ok, err := s.Get(id)
	if err != nil {
		return Run{}, nil, err
	}
	switch {
	case !ok:
		return Run{}, nil, fmt.Errorf("run %s: %w", id, ErrRunNotFound)
	case !old.Status.Final():
		return Run{}, nil, refuse("it is %s, and only a run that has ended goes on from a step", old.Status)
	case !old.Topology.isManifest():
		return Run{}, nil, refuse("it is from before workflow.json, and Loom no longer runs its list of steps")
	}
	for _, step := range old.Topology.Steps {
		if step.launched() && step.Takes == nil {
			return Run{}, nil, refuse("it is from before steps said what they take in, so Loom cannot tell what the step %s needs", step.ID)
		}
	}
	visits, err := s.Visits(id)
	return old, visits, err
}

// findVisit returns the visit that g names.
func findVisit(g GoOn, visits []Visit) (Visit, error) {
	var last Visit
	var seen []string
	for _, v := range visits {
		if !slices.Contains(seen, v.Step) {
			seen = append(seen, v.Step)
		}
		if v.Step == g.Step {
			last = v
			if v.Number == g.Visit {
				return v, nil
			}
		}
	}
	switch {
	case last.Step == "":
		return Visit{}, fmt.Errorf("run %s: %w: it never came to a step %q (it came to: %s)", g.Run, ErrCannotGoOn, g.Step, strings.Join(seen, ", "))
	case g.Visit != 0:
		return Visit{}, fmt.Errorf("run %s: %w: it has no visit %d of the step %s (its last one is %d)", g.Run, ErrCannotGoOn, g.Visit, g.Step, last.Number)
	}
	return last, nil
}

// workflowChanged says whether the workflow is another one than the run
// started with. The digest of a workflow does not cover the modules that a
// module calls, so the code of each step from there on is held against the one
// that its last visit recorded.
func (s *SQLite) workflowChanged(old Run, wf LoadedWorkflow, from string, visits []Visit) (error, error) {
	changed := &ChangedWorkflow{Run: old.ID, Workflow: old.Workflow}
	reached := wf.Topology.after(from)
	reached[from] = true
	last := map[string]Visit{}
	for _, v := range visits {
		last[v.Step] = v
	}
	for _, step := range wf.Topology.Steps {
		v, ok := last[step.ID]
		if !ok || !reached[step.ID] || step.Kind == KindGate {
			continue
		}
		made, ok, err := s.madeOf(v)
		if err != nil {
			return nil, err
		}
		if !ok || made.Module == "" {
			continue // from before a visit named its code
		}
		if code, err := step.code(); err != nil || code != made.Module {
			changed.Steps = append(changed.Steps, step.ID)
		}
	}
	if len(changed.Steps) == 0 && old.ModuleDigest == wf.Digest {
		return nil, nil
	}
	return changed, nil
}

// changeInputs gives the new run the inputs, the memory and the snapshot of
// the old one, with the changes.
func (s *SQLite) changeInputs(r *Run, old Run, g GoOn, history []Entry) error {
	var input map[string]string
	if err := json.Unmarshal(old.Input, &input); err != nil {
		return fmt.Errorf("run %s: input: %w", old.ID, err)
	}
	if input[InputToday] == "" {
		// A run from before the day was an input: its day is that of its start.
		if started, err := time.Parse(time.RFC3339, old.Created); err == nil {
			input[InputToday] = Today(started)
		}
	}
	snapshot, frozen, err := FrozenSnapshot(history)
	if err != nil {
		return err
	}
	refuse := func(format string, args ...any) error {
		return fmt.Errorf("run %s: %w: "+format, append([]any{old.ID, ErrCannotGoOn}, args...)...)
	}
	if r.Topology.Snapshot != nil {
		if !frozen {
			return refuse("its workflow reads a snapshot now, and the run froze none")
		}
		r.Snapshot = &snapshot
	}
	for _, name := range slices.Sorted(maps.Keys(g.Inputs)) {
		value := g.Inputs[name]
		if value == input[name] {
			continue
		}
		switch {
		case !slices.Contains(runInputs, name):
			return refuse("a run has no input %q (inputs: %s)", name, strings.Join(runInputs, ", "))
		case name == InputQuestion && r.Snapshot != nil:
			return refuse("its question names the workflow that it learned from, and the snapshot of that is frozen: start a new run for another one")
		case name == InputQuestion && strings.TrimSpace(value) == "":
			return refuse("a run needs a question")
		}
		if name == InputToday {
			if _, err := time.Parse(time.DateOnly, value); err != nil {
				return refuse("the day %q is not of the form 2027-01-31", value)
			}
		}
		input[name] = value
		if value == "" {
			delete(input, name)
		}
		r.Changes = append(r.Changes, Change{What: "input/" + name, Value: &value})
	}
	if r.Input, err = json.Marshal(input); err != nil {
		return err
	}

	bound, err := ReadBoundMemory(history)
	if err != nil {
		return err
	}
	for name, m := range bound {
		if _, ok := r.Topology.Memory[name]; ok {
			r.setMemory(name, m)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(g.Memory)) {
		m := g.Memory[name]
		if r.Memory[name] == m {
			continue
		}
		r.setMemory(name, m)
		r.Changes = append(r.Changes, Change{What: "memory/" + name, Memory: &m})
	}

	for _, name := range boundInputs {
		text, ok := input[name]
		if !ok {
			continue
		}
		digest, err := s.Artifacts.Put([]byte(text))
		if err != nil {
			return err
		}
		why := fmt.Sprintf("The %s of the run %s, from which this run goes on.", name, old.ID)
		if slices.ContainsFunc(r.Changes, func(c Change) bool { return c.What == "input/"+name }) {
			why = fmt.Sprintf("The %s of the run, changed from the one of the run %s.", name, old.ID)
		}
		r.TookIn = append(r.TookIn, ArtifactRef{Name: name, MediaType: "text/plain", Digest: digest, Why: why})
	}
	if r.Snapshot != nil {
		r.TookIn = append(r.TookIn, ArtifactRef{Name: SnapshotName, MediaType: "application/json", Digest: r.Snapshot.Digest,
			Why: fmt.Sprintf("The snapshot of the run %s, from which this run goes on.", old.ID)})
	}
	return nil
}

func (r *Run) setMemory(name string, m BoundMemory) {
	if r.Memory == nil {
		r.Memory = map[string]BoundMemory{}
	}
	r.Memory[name] = m
}

// changeWhatWasSaid makes the changes of what the taken visits gave and of
// what a person said at their gates.
func (s *SQLite) changeWhatWasSaid(r *Run, g GoOn, taken []Visit, history []Entry) error {
	refuse := func(format string, args ...any) error {
		return fmt.Errorf("run %s: %w: "+format, append([]any{g.Run, ErrCannotGoOn}, args...)...)
	}
	// ends are the entries in which the taken visits of a step ended, the last
	// one first.
	ends := func(id, event string) []Entry {
		var out []Entry
		for _, v := range slices.Backward(taken) {
			i := slices.IndexFunc(history, func(e Entry) bool { return e.Seq == v.End && e.Event == event })
			if v.Step == id && i >= 0 {
				out = append(out, history[i])
			}
		}
		return out
	}
	for _, at := range slices.Sorted(maps.Keys(g.Things)) {
		id, name, _ := strings.Cut(at, "/")
		visits := ends(id, EventStepEnd)
		if len(visits) == 0 {
			return refuse("no step %q gave anything before %s", id, g.Step)
		}
		i := slices.IndexFunc(visits, func(e Entry) bool { _, ok := thingOf(e, name); return ok })
		if i < 0 {
			return refuse("the step %s gave no %q before %s", id, name, g.Step)
		}
		ref, _ := thingOf(visits[i], name)
		content := g.Things[at]
		if ref.Data {
			if !json.Valid(content) {
				return refuse("%s is data, and the new one is no JSON", at)
			}
			content = bytes.TrimSpace(content)
		} else if limit := s.Artifacts.limit(); int64(len(content)) > limit {
			return refuse("the new %s is larger than %d bytes, the most that a file may have", at, limit)
		}
		values, err := r.Topology.Kinds[ref.Kind].ReadFields(content)
		if err != nil {
			return refuse("the new %s does not fit its kind %s: %v", at, ref.Kind, err)
		}
		digest, err := s.Artifacts.Put(content)
		if err != nil {
			return err
		}
		if digest == ref.Digest {
			continue
		}
		// What a step wrote through a memory is an artifact of the project. That
		// one stays, and the changed thing belongs to the new run alone.
		ref.Digest, ref.Fields, ref.Facts, ref.Revision, ref.Memory = digest, values, nil, 0, ""
		ref.Why = fmt.Sprintf("What the step %s gave in the run %s, changed before this run went on.", id, g.Run)
		c := Change{What: "step/" + at, Thing: &ref}
		if ref.Data {
			c.Data = content
		}
		r.Changes = append(r.Changes, c)
	}
	gates := slices.Sorted(maps.Keys(g.Comments))
	for gate := range g.Fields {
		if !slices.Contains(gates, gate) {
			gates = append(gates, gate)
		}
	}
	slices.Sort(gates)
	for _, id := range gates {
		answers := ends(id, EventGateAnswer)
		if len(answers) == 0 {
			return refuse("nobody answered at %q before %s", id, g.Step)
		}
		e := answers[0]
		said, err := readAnswer(e)
		if err != nil {
			return err
		}
		c := Change{What: "answer/" + id}
		if comment, ok := g.Comments[id]; ok && comment != said.Comment {
			c.Comment = &comment
		}
		if len(g.Fields[id]) > 0 {
			fields := maps.Clone(said.Fields)
			if fields == nil {
				fields = map[string]json.RawMessage{}
			}
			maps.Copy(fields, g.Fields[id])
			gate, _ := r.Topology.Step(id)
			if err := gate.takesFields(fields); err != nil {
				return refuse("%v", err)
			}
			if !maps.EqualFunc(fields, said.Fields, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
				c.Fields = fields
			}
		}
		if c.Comment != nil || c.Fields != nil {
			r.Changes = append(r.Changes, c)
		}
	}
	return nil
}

// thingOf returns the thing with a name that a step end hands over.
func thingOf(e Entry, name string) (ArtifactRef, bool) {
	var body struct {
		Artifacts []ArtifactRef `json:"artifacts"`
	}
	json.Unmarshal(e.Body, &body) //nolint:errcheck // an entry that does not read hands over nothing
	i := slices.IndexFunc(body.Artifacts, func(a ArtifactRef) bool { return a.Name == name })
	if i < 0 {
		return ArtifactRef{}, false
	}
	return body.Artifacts[i], true
}

// usedFrom reports whether a step that a run can reach from the step from,
// with that step, takes the changed thing, or a gate there shows it.
func (t Topology) usedFrom(from string, c Change) bool {
	kind, _, thing := c.source()
	return slices.ContainsFunc(t.reachedFrom(from), func(s Step) bool {
		return kind == "step" && slices.Contains(s.GateShows(), thing) || s.takesIn(c)
	})
}

// reachedFrom returns the step from and each step that a run can reach from it.
func (t Topology) reachedFrom(from string) []Step {
	reached := t.after(from)
	reached[from] = true
	return slices.DeleteFunc(slices.Clone(t.Steps), func(s Step) bool { return !reached[s.ID] })
}

// takesIn reports whether the step takes in the thing that c changes.
func (s Step) takesIn(c Change) bool {
	kind, name, thing := c.source()
	if kind == "memory" && s.Kind == KindWorkflow {
		return slices.Contains(slices.Collect(maps.Values(s.Memory)), name)
	}
	return slices.ContainsFunc(s.sources(), func(take Take) bool {
		switch kind {
		case "input":
			return take.Input == name
		case "memory":
			return take.Memory == name
		case "answer":
			return take.Answer == name
		}
		return take.Step == name && Give{Name: take.Name}.matches(thing)
	})
}

// OnlyShown says so when a person can change a thing of a step, named as
// <step>/<name>, and no step from there on takes it in: a gate shows it, and the
// steps after the gate work with something else. It names the first of them that
// takes something else from the same step. For a thing that a step takes, it is
// empty.
func (t Topology) OnlyShown(from, thing string) string {
	giver, _, _ := strings.Cut(thing, "/")
	hint := ""
	for _, s := range t.reachedFrom(from) {
		if s.Kind == KindGate {
			continue
		}
		if s.takesIn(Change{What: "step/" + thing}) {
			return ""
		}
		var other []string
		for _, take := range s.sources() {
			if take.Step == giver {
				other = append(other, take.Name)
			}
		}
		if hint == "" && len(other) > 0 {
			hint = fmt.Sprintf(" The step %s works with %s of %s. To change that, go on from %s, or give another answer at the gate.", s.ID, strings.Join(other, ", "), giver, s.ID)
		}
	}
	return "No later step takes this in, so a change of it changes nothing that a later step does." + hint
}

// insertChanges writes an entry for each change of a run that goes on, in the
// transaction that creates it. A changed thing becomes an artifact of the new
// run, made by whoever started it.
func insertChanges(tx *sql.Tx, now string, r Run) error {
	for _, c := range r.Changes {
		step := ""
		if kind, name, thing := c.source(); kind == "answer" || kind == "step" {
			step = name
			if c.Thing != nil {
				ref := *c.Thing
				v := Revision{Artifact: r.ID + "/" + thing, Digest: ref.Digest, MediaType: ref.MediaType, Maker: MakerPerson, Why: ref.Why}
				if r.Starter().Kind != ActorPerson {
					v.Maker = MakerProgram
				}
				facts := map[string]string{}
				if ref.Kind != "" {
					facts[factKind] = ref.Kind
				}
				number, err := insertRevision(tx, now, v, facts)
				if err != nil {
					return err
				}
				if err := insertFields(tx, v.Artifact, number, ref.Fields); err != nil {
					return err
				}
				if r.Starter() != LocalPerson {
					if err := insertAuthor(tx, v.Artifact, number, r.Starter()); err != nil {
						return err
					}
				}
				ref.Revision, ref.Run = number, r.ID
				c.Thing = &ref
			}
		}
		if err := record(tx, now, r.ID, EventChange, step, map[string]any{"what": c.What}, c); err != nil {
			return err
		}
	}
	return nil
}

// Taken is one thing that a visit took in, as a person reads and changes it.
type Taken struct {
	What      string `json:"what"` // its source, as in Change
	MediaType string `json:"media_type,omitempty"`
	// Text is the content: the text of an input, a file or a comment, or data as
	// JSON. It is empty for a thing that is no text.
	Text string `json:"text"`
	Data bool   `json:"data,omitempty"` // Text is JSON
	File bool   `json:"file,omitempty"` // no text
	// Note says when no step takes the thing in (Topology.OnlyShown).
	Note string `json:"note,omitempty"`
	// Answer is what a person answered, and Fields the fields of a form.
	Answer string                     `json:"answer,omitempty"`
	Fields map[string]json.RawMessage `json:"fields,omitempty"`
}

// CanChange returns what a person can change when the run goes on from a visit:
// each thing that the step takes in, or that a review shows. visit 0 means the
// last one. A run that cannot go on from there is refused, as in GoOnFrom.
func (s *SQLite) CanChange(run, stepID string, visit int) (Visit, []Taken, error) {
	old, visits, err := s.canGoOn(run)
	if err != nil {
		return Visit{}, nil, err
	}
	at, err := findVisit(GoOn{Run: run, Step: stepID, Visit: visit}, visits)
	if err != nil {
		return Visit{}, nil, err
	}
	history, err := s.History(run)
	if err != nil {
		return Visit{}, nil, err
	}
	var before []Entry
	for _, e := range history {
		if e.Event == EventRunStart || slices.ContainsFunc(visits, func(v Visit) bool { return v.End == e.Seq }) && (at.End == 0 || e.Seq < at.End) {
			before = append(before, e)
		}
	}
	drafts, err := s.draftsToAnswer(old.Topology, stepID, visits[:slices.IndexFunc(visits, func(v Visit) bool { return v.Step == at.Step && v.Number == at.Number })])
	if err != nil {
		return Visit{}, nil, err
	}
	for _, d := range drafts {
		if err := s.canStillCount(run, d); err != nil {
			return Visit{}, nil, err
		}
	}
	step, _ := old.Topology.Step(stepID)
	step.Takes = step.sources()
	if step.Kind == KindGate {
		step.Takes = nil
		for _, name := range step.GateShows() {
			for _, giver := range slices.Backward(before) {
				if _, ok := thingOf(giver, name); ok && giver.Event == EventStepEnd {
					step.Takes = append(step.Takes, Take{Step: giver.Step, Name: name})
					break
				}
			}
		}
	}
	b := bundle{Run: run, Step: stepID, Outputs: map[string]json.RawMessage{}}
	if err := s.takeInto(&b, old, step, before); err != nil {
		return Visit{}, nil, err
	}
	things := []Taken{}
	input := members(b.Input)
	for _, name := range runInputs {
		if name == InputQuestion && old.Topology.Snapshot != nil {
			continue // it names what was frozen, and changeInputs refuses another
		}
		if value, ok := input[name]; ok || name == InputPrompt && slices.Contains(step.Takes, Take{Input: name}) {
			things = append(things, Taken{What: "input/" + name, Text: textOf(value)})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(b.Memory)) {
		m := b.Memory[name]
		about := m.Artifact
		if !m.Empty() {
			about = fmt.Sprintf("%s@%d", m.Artifact, m.Revision)
		}
		things = append(things, Taken{What: "memory/" + name, Text: about})
	}
	for _, id := range slices.Sorted(maps.Keys(b.Answers)) {
		a := b.Answers[id]
		things = append(things, Taken{What: "answer/" + id, Text: a.Comment, Answer: a.Answer, Fields: a.Fields})
	}
	for _, id := range slices.Sorted(maps.Keys(b.Outputs)) {
		data := members(b.Outputs[id])
		for _, name := range slices.Sorted(maps.Keys(data)) {
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, data[name], "", "  "); err != nil {
				return Visit{}, nil, err
			}
			things = append(things, Taken{What: "step/" + id + "/" + name, MediaType: JSONMediaType, Text: pretty.String(), Data: true})
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.Files)) {
		for _, name := range slices.Sorted(maps.Keys(b.Files[id])) {
			f := b.Files[id][name]
			t := Taken{What: "step/" + id + "/" + name, MediaType: f.MediaType, File: f.Content == nil}
			if f.Content != nil {
				t.Text = *f.Content
			}
			things = append(things, t)
		}
	}
	// What a step gave with a draft that a gate asks about cannot be changed.
	things = slices.DeleteFunc(things, func(t Taken) bool {
		return slices.ContainsFunc(drafts, func(d draft) bool { return strings.HasPrefix(t.What, "step/"+d.step+"/") })
	})
	for i, t := range things {
		if thing, ok := strings.CutPrefix(t.What, "step/"); ok {
			things[i].Note = old.Topology.OnlyShown(stepID, thing)
		}
	}
	return at, things, nil
}
