// Package view is the viewer of loom view: the fold of a run's journal into
// the view document, and the HTTP server of the page.
package view

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Doc is the view document of one run: what the page draws. It holds no
// body of a model call, only the digests of its bodies.
type Doc struct {
	Run RunInfo `json:"run"`
	// Taken are the visits that the run took over from earlier runs, in their
	// order. The server sets them, and the fold leaves them out.
	Taken []Taken `json:"taken,omitempty"`
	Steps []Step  `json:"steps"`
	// Asked is the last question whether a step may change something outside,
	// when no launch of the step followed it yet.
	Asked  *Asked  `json:"asked,omitempty"`
	Events []Event `json:"events"`
}

// Asked is the question whether a step may change something outside, and what
// a person said. Answer is empty while nobody has answered, and when the run
// ended at the question.
type Asked struct {
	Step    string `json:"step"`
	Time    string `json:"time"` // of the answer, and else of the question
	Answer  string `json:"answer,omitempty"`
	Method  string `json:"method,omitempty"`
	Comment string `json:"comment,omitempty"`
}

// RunInfo is the run of a view document.
type RunInfo struct {
	ID       string   `json:"id"`
	Workflow string   `json:"workflow"`
	Status   string   `json:"status"`
	State    string   `json:"state"`
	Input    RunInput `json:"input"`
	// WorkflowDir is the name of the run's workflow folder when that folder
	// lies right under LOOM_WORKFLOWS and holds a workflow.json, so that
	// Start again can name it, and "" otherwise. The fold leaves it "": the
	// server, which knows LOOM_WORKFLOWS, sets it.
	WorkflowDir string `json:"workflow_dir"`
	// Parent is the visit of a workflow step that started the run, for an
	// inner run.
	Parent *kernel.Parent `json:"parent,omitempty"`
	// GoesOnFrom is the visit of an earlier run from which the run goes on,
	// and Changed what a person changed before, by its source.
	GoesOnFrom *GoesOnFrom `json:"goes_on_from,omitempty"`
	Changed    []string    `json:"changed,omitempty"`
	// Abandonable is whether a person can abandon the run: true for a
	// ready, running, waiting or inside run, and false for a stopping run, which
	// has its stop request already, and for a delivered or abandoned run,
	// which has ended. The page shows the Abandon button only when it is
	// true.
	Abandonable bool `json:"abandonable"`
	// End is who asked for the end of the run and why, from its
	// loom.run.end entry when that entry names who asked. It is nil for a
	// run that has not ended, and for one that its workflow ended.
	End     *RunEnd `json:"end,omitempty"`
	Started string  `json:"started,omitempty"` // the time of the first entry
	Updated string  `json:"updated,omitempty"` // the time of the last entry
	// StartedBy is who started the run.
	StartedBy kernel.Actor `json:"started_by"`
}

// RunInput is the input of a run: the question and the prompt of its row,
// and the memory that its loom.run.start entry bound. Prompt is "" for a
// run started with no prompt. Memory is sorted by name, and is an empty
// list for a run with no bound memory.
type RunInput struct {
	Question string        `json:"question"`
	Prompt   string        `json:"prompt"`
	Memory   []InputMemory `json:"memory"`
	// GatesOff are the optional gates that the start of the run switched off,
	// as values of --without.
	GatesOff []string `json:"gates_off,omitempty"`
}

// InputMemory is one bound memory of a run: its name, and the project
// artifact and the revision it was bound to. A revision of 0 means that the
// memory was bound to the artifact with no revision yet. Value is the
// memory as a value of --memory, which Start again puts in the Start screen
// as it is: <name>=<artifact>@<revision>, or <name>=<artifact> when the
// revision is 0.
type InputMemory struct {
	Name     string `json:"name"`
	Artifact string `json:"artifact"`
	Revision int    `json:"revision"`
	Value    string `json:"value"`
}

// memoryValue gives a bound memory as a value of --memory:
// <name>=<artifact>@<revision>, or <name>=<artifact> when the memory was
// bound to the artifact with no revision yet.
func memoryValue(name string, m kernel.BoundMemory) string {
	if m.Revision == 0 {
		return name + "=" + m.Artifact
	}
	return fmt.Sprintf("%s=%s@%d", name, m.Artifact, m.Revision)
}

// RunEnd is who asked for the end of a run, cli or viewer, and the reason
// they gave, which may be empty.
type RunEnd struct {
	By     string `json:"by"`
	Reason string `json:"reason,omitempty"`
}

// Step is one visit of a step. An agent step runs its launches from its
// first start entry to its end entry. A gate has no launch: it runs from
// the entry before it to its loom.gate.answer entry, and a gate that the
// run waits at has no answer yet.
type Step struct {
	ID string `json:"id"`
	// Visit is the number of the visit. In a run that goes on from an earlier
	// one it counts on from there.
	Visit   int    `json:"visit"`
	Kind    string `json:"kind"`
	Outcome string `json:"outcome,omitempty"` // of its end entry
	Error   string `json:"error,omitempty"`
	// Says is the text says of its output, with which a step tells in one
	// sentence how it ended.
	Says string `json:"says,omitempty"`
	// Status is waiting for the gate that the run waits at, and empty
	// otherwise.
	Status string `json:"status,omitempty"`
	// Answers are the answers a gate takes, as its manifest declares them.
	Answers []string `json:"answers,omitempty"`
	// GateKind is the gate kind of the gate that the run waits at
	// (kernel.Step.GateKindOf), and empty otherwise.
	GateKind string `json:"gate_kind,omitempty"`
	// Text says what a person allows, when the run waits before a step that may
	// change something outside (kernel.Run.WaitsAt).
	Text string `json:"text,omitempty"`
	// Shows are the names of the artifacts that the waiting review shows
	// (kernel.Step.GateShows), and Page is whether it has a page that can
	// be opened (kernel.Step.GatePage). Both are left out for any other gate.
	Shows []string `json:"shows,omitempty"`
	Page  bool     `json:"page,omitempty"`
	// Fields are the fields of the waiting form (kernel.Step.Fields), each
	// with its type, whether it is required and its values. They are left
	// out for any other gate.
	Fields map[string]Field `json:"fields,omitempty"`
	// PageError is the error of the last review page that the viewer opened
	// for the run, on the gate that the run waits at: the server sets it,
	// the fold leaves it empty.
	PageError string `json:"page_error,omitempty"`
	// Answer and Method are the answer of a gate and how it came, from its
	// loom.gate.answer entry.
	Answer  string `json:"answer,omitempty"`
	Method  string `json:"method,omitempty"`
	Started string `json:"started,omitempty"`
	Ended   string `json:"ended,omitempty"`
	// Running is whether the visit runs: true while its launch has not
	// ended and the run, as the document gives it, is running or stopping,
	// since loom serve has not cut the launch of a stopping run yet. It is
	// false otherwise, and always false for a gate, which has no launch.
	// The step graph draws a visit as running from it.
	Running  bool     `json:"running"`
	Launches []Launch `json:"launches"`
	// Inner are the inner runs of the visit of a workflow step, by item.
	Inner []InnerRun `json:"inner,omitempty"`
}

// Launch is one launch of a step, with the model calls it made.
type Launch struct {
	Launch  int    `json:"launch"`           // 1 or 2, as the start entry counts it
	Status  string `json:"status,omitempty"` // failed, or else the outcome of the step
	Reason  string `json:"reason,omitempty"` // why it failed
	Started string `json:"started,omitempty"`
	Ended   string `json:"ended,omitempty"`
	// Asked is what a person said before the launch, when the run asked whether
	// the step may change something outside.
	Asked *Asked `json:"asked,omitempty"`
	Calls []Call `json:"calls"`
}

// Call is one model call of a launch, from its start and its end entry.
// A call with no end entry is open while the run's status is running or
// stopping and its launch is still at work, and cut once its launch has
// ended (a later loom.retry, loom.step.end or loom.step.start of the same
// step) or the run no longer runs.
type Call struct {
	ID         string            `json:"id"`
	Status     string            `json:"status,omitempty"` // of its end entry, or open or cut
	Model      string            `json:"model"`
	Stream     bool              `json:"stream"`
	Started    string            `json:"started,omitempty"`
	Ended      string            `json:"ended,omitempty"`
	DurationMS int64             `json:"duration_ms,omitempty"`
	HTTPStatus int               `json:"http_status,omitempty"`
	RequestID  string            `json:"request_id,omitempty"`
	StopReason string            `json:"stop_reason,omitempty"`
	Usage      json.RawMessage   `json:"usage,omitempty"`
	Request    *kernel.BodyRef   `json:"request,omitempty"`
	Reply      *kernel.BodyRef   `json:"reply,omitempty"`
	Thinking   []kernel.Thinking `json:"thinking"`
	Text       []string          `json:"text"`
	ToolCalls  []kernel.ToolCall `json:"tool_calls"`
}

// Event is one journal entry, for the lanes and the replay.
type Event struct {
	Seq   int64  `json:"seq"`
	Time  string `json:"time"`
	Event string `json:"event"`
	Step  string `json:"step"`
	Label string `json:"label"`
}

// Fold folds a run and its journal entries, in journal order, into the view
// document. A prefix of the entries gives the document as it stood after
// the last of them, which is the replay. An entry of an event it does not
// know is kept in the events and changes nothing else.
//
// The run's row gives the id, the workflow, the question, the prompt and
// the topology, and the run's loom.run.start entry gives its bound memory.
// The loom.run.end entry gives who asked for the end and why, when it
// names who asked. The
// status and the current step of the run are those that the kernel gave
// the run in the transaction of the last entry: the fold replays the
// kernel's own transition, kernel.Next, over the entries, so the document
// of a prefix shows the status of that time. That status says whether a
// call with no end entry of a launch still at work is open or cut, whether
// a step visit runs, whether the run can be abandoned, and which gate the
// run waits at, since the kernel writes no entry when it enters a gate. A run whose topology is no loom.workflow/v1 manifest,
// which the kernel no longer runs, has no transition to replay: its
// document takes the status and the current step from the row. The
// document of the whole journal is FoldWhole's.
func Fold(run kernel.Run, entries []kernel.Entry) Doc {
	return fold(run, entries, run.Topology.Schema == kernel.SchemaV1)
}

// FoldWhole folds a run and its whole journal, in journal order, into the
// view document of the run as it is now. It is Fold, except that the status
// and the current step of the run come from its row, which holds where the
// run is (docs/principles.md, rule 3), and not from a replay of the
// entries.
func FoldWhole(run kernel.Run, entries []kernel.Entry) Doc {
	return fold(run, entries, false)
}

// fold folds the entries into the document. With replay it replays the
// kernel's transitions to give the status and the current step; without,
// they are the row's.
func fold(run kernel.Run, entries []kernel.Entry, replay bool) Doc {
	f := folder{doc: Doc{
		Run: RunInfo{
			ID: run.ID, Workflow: run.Workflow, Status: string(run.Status), State: run.State,
			Input: inputOf(run, entries), Parent: kernel.ReadParent(entries), StartedBy: kernel.StarterOf(entries),
			GoesOnFrom: goesOnFrom(entries), Changed: changed(run.ID, entries),
		},
		Steps:  []Step{},
		Events: []Event{},
	}, run: run, calls: map[string]callAt{}, replay: replay, entered: enteredBefore(entries)}
	for _, e := range entries {
		f.add(e)
		f.transit(e)
	}
	f.unended()
	f.waitingGate()
	f.running()
	f.doc.Run.Abandonable = abandonable(kernel.Status(f.doc.Run.Status))
	return f.doc
}

// inputOf gives the input of the run: the question and the prompt of its
// row, and the memory of its loom.run.start entry among the entries. A row
// input or a start entry that does not read gives what could be read.
func inputOf(run kernel.Run, entries []kernel.Entry) RunInput {
	var in RunInput
	json.Unmarshal(run.Input, &in) //nolint:errcheck // the page then shows what could be read
	in.Memory = []InputMemory{}
	in.GatesOff = run.Topology.GatesOff()
	bound, _ := kernel.ReadBoundMemory(entries) // a start entry that does not read shows no memory
	for _, name := range slices.Sorted(maps.Keys(bound)) {
		m := bound[name]
		in.Memory = append(in.Memory, InputMemory{Name: name, Artifact: m.Artifact, Revision: m.Revision, Value: memoryValue(name, m)})
	}
	return in
}

// unended marks each call with no end entry whose launch is still at work:
// open while the run runs after the last entry, also while it is stopping,
// since loom serve has not cut its launch yet, and cut once it no longer
// runs. A call whose launch has ended is already cut by launchEnded.
func (f *folder) unended() {
	status := "cut"
	if s := kernel.Status(f.doc.Run.Status); s == kernel.Running || s == kernel.Stopping {
		status = "open"
	}
	for _, at := range f.calls {
		if c := &f.doc.Steps[at.step].Launches[at.launch].Calls[at.call]; c.Status == "" {
			c.Status = status
		}
	}
}

// abandonable reports whether a person can abandon a run of the status: a
// run that is ready, running, waiting or inside. A stopping run has its stop
// request already, and a delivered or abandoned run has ended.
func abandonable(s kernel.Status) bool {
	return s == kernel.Ready || s == kernel.Running || s == kernel.Waiting || s == kernel.Inside
}

// running marks the visit whose launch is still at work after the last
// entry as running, while the run is running or stopping. That is the open
// visit of an agent step (the last visit of its step, with no end entry)
// whose last launch has not ended: a loom.retry, a loom.step.end or a
// later loom.step.start of the same step ends a launch. A gate has no
// launch, so it never runs. The visit of a workflow step is running while the
// run is inside it.
func (f *folder) running() {
	if s := kernel.Status(f.doc.Run.Status); s != kernel.Running && s != kernel.Stopping && s != kernel.Inside {
		return
	}
	for i := range f.doc.Steps {
		s := &f.doc.Steps[i]
		if s.Kind == kernel.KindGate || f.openVisitAt(s.ID) != i || len(s.Launches) == 0 {
			continue
		}
		s.Running = s.Launches[len(s.Launches)-1].Ended == ""
	}
}

// launchEnded marks cut each call with no end entry yet of the step: an
// entry that ends a launch of the step, a loom.retry, a loom.step.end or a
// later loom.step.start, ends the launch that made it. The call stays among
// the calls whose end entry is still to come, so that an end entry that
// comes after all still gives its status.
func (f *folder) launchEnded(step string) {
	for _, at := range f.calls {
		if f.doc.Steps[at.step].ID == step {
			f.doc.Steps[at.step].Launches[at.launch].Calls[at.call].Status = "cut"
		}
	}
}

// Field is a field of a waiting form in the run document.
type Field struct {
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Values   []string `json:"values,omitempty"`
}

// waitingGate adds the gate that the run waits at after the last entry as
// its last step, with its answers, its gate kind, what it shows, whether it has a page and
// its fields. It adds none while a step visit is open, as when the
// status comes from the row of a run that the fold does not replay and the
// row is ahead of the entries.
func (f *folder) waitingGate() {
	if f.doc.Run.Status != string(kernel.Waiting) {
		return
	}
	run := f.run
	run.State, run.Status = f.doc.Run.State, kernel.Waiting
	step, ok := run.WaitsAt()
	if !ok {
		return
	}
	own, _ := run.Topology.Step(run.State)
	hold := own.Kind != kernel.KindGate
	open := f.openVisit(step.ID) // a launch of a held step broke off, and the visit is still open
	if n := len(f.doc.Steps); n > 0 && f.doc.Steps[n-1].Ended == "" && !(hold && open != nil) {
		return
	}
	_, page := step.GatePage()
	var fields map[string]Field
	if step.GateKindOf() == kernel.GateForm {
		fields = make(map[string]Field, len(step.Fields))
		for name, fd := range step.Fields {
			fields[name] = Field{Type: fd.Type, Required: fd.Required, Values: fd.Values}
		}
	}
	text := ""
	if hold {
		text = step.Text
	}
	if open != nil {
		f.entered[step.ID]-- // the wait is in the same visit
	}
	f.addVisit(Step{
		ID: step.ID, Kind: kernel.KindGate, Status: string(kernel.Waiting), Answers: step.Answers, Text: text,
		GateKind: step.GateKindOf(), Shows: step.GateShows(), Page: page, Fields: fields, Started: f.doc.Run.Updated, Launches: []Launch{},
	})
}

type folder struct {
	doc   Doc
	run   kernel.Run
	calls map[string]callAt // by call id, the calls whose end entry is still to come
	// replay is whether the fold replays the kernel's transitions to give
	// the status and the current step, and visits are the visits of each
	// step that the replay counts, as the kernel counts them in the row.
	replay bool
	visits map[string]int
	// entered is how often each step has been entered so far.
	entered map[string]int
}

// addVisit adds a visit of a step to the document, with its number.
func (f *folder) addVisit(s Step) {
	f.entered[s.ID]++
	s.Visit = f.entered[s.ID]
	f.doc.Steps = append(f.doc.Steps, s)
}

// transit moves the status and the current step of the document as the
// kernel moved the run's row in the transaction of the entry. A model call
// entry, or an entry of an event it does not know, moves nothing: its
// transaction leaves the row as it was.
func (f *folder) transit(e kernel.Entry) {
	if !f.replay {
		return
	}
	var a struct {
		Outcome string `json:"outcome"`
		Answer  string `json:"answer"`
		Status  string `json:"status"`
	}
	state, status := e.Step, kernel.Status(f.doc.Run.Status)
	switch e.Event {
	case kernel.EventRunStart:
		state, status, f.visits = kernel.StartOf(f.run.Topology, e)
	case kernel.EventStepStart:
		status = kernel.Running
		if step, _ := f.run.Topology.Step(e.Step); step.Kind == kernel.KindWorkflow {
			status = kernel.Inside
		}
	case kernel.EventRetry:
		status = kernel.Ready
	case kernel.EventHold:
		status = kernel.Waiting
	case kernel.EventAllow:
		status = kernel.Ready
	case kernel.EventStopRequestStart:
		status = kernel.Stopping
	case kernel.EventStepEnd:
		json.Unmarshal(e.Attrs, &a) //nolint:errcheck // no outcome takes no way on, as in the kernel
		state, status, f.visits = kernel.Next(f.run.Topology, e.Step, f.visits, a.Outcome)
	case kernel.EventGateAnswer:
		json.Unmarshal(e.Attrs, &a) //nolint:errcheck // no answer takes no way on, as in the kernel
		state, status, f.visits = kernel.Next(f.run.Topology, e.Step, f.visits, a.Answer)
	case kernel.EventRunEnd:
		json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the status then stays as the step end left it
		if a.Status != "" {
			status = kernel.Status(a.Status)
		}
	default:
		return
	}
	f.doc.Run.State, f.doc.Run.Status = state, string(status)
}

// callAt is the place of a call in the document. The lists only grow, so
// the place stays.
type callAt struct{ step, launch, call int }

func (f *folder) add(e kernel.Entry) {
	if f.doc.Run.Started == "" {
		f.doc.Run.Started = e.Time
	}
	before := f.doc.Run.Updated
	f.doc.Run.Updated = e.Time
	label := e.Event
	switch e.Event {
	case kernel.EventRunStart:
		label = "run started"
		if from := f.doc.Run.GoesOnFrom; from != nil {
			label = fmt.Sprintf("run goes on from %s of the run %s", from.Step, from.Run)
		}
	case kernel.EventChange:
		label = "changed " + changeOf(e)
	case kernel.EventHold:
		label = fmt.Sprintf("waits before %s, which may change something outside", e.Step)
		f.doc.Asked = &Asked{Step: e.Step, Time: e.Time}
	case kernel.EventAllow:
		label = e.Step + " allowed to change something outside"
		f.doc.Asked = allowed(e)
	case kernel.EventStepStart:
		label = f.stepStart(e)
	case kernel.EventRetry:
		label = f.retry(e)
	case kernel.EventStepEnd:
		label = f.stepEnd(e)
	case kernel.EventModelCallStart:
		label = f.callStart(e)
	case kernel.EventModelCallEnd:
		label = f.callEnd(e)
	case kernel.EventOutsideCallStart:
		label = "call to the outside started"
	case kernel.EventOutsideCall:
		if c, err := kernel.ReadOutsideCall(e); err == nil {
			label = "call to the outside " + c.String()
		}
	case kernel.EventEngine:
		if u, err := kernel.ReadEngineUse(e); err == nil {
			label = u.String()
		}
	case kernel.EventInnerRunStart:
		label = f.innerStart(e)
	case kernel.EventGateAnswer:
		label = f.gateAnswer(e, before)
	case kernel.EventRunEnd:
		label = f.runEnd(e)
	}
	f.doc.Events = append(f.doc.Events, Event{Seq: e.Seq, Time: e.Time, Event: e.Event, Step: e.Step, Label: label})
}

// runEnd takes who asked for the end of the run and why from its end
// entry. An entry that names no one who asked, as the kernel writes when a
// step took no way on, leaves the end of the document nil.
func (f *folder) runEnd(e kernel.Entry) string {
	var a struct {
		Status string `json:"status"`
		By     string `json:"by"`
		Reason string `json:"reason"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the label then names no status, and no one asked
	if a.By != "" {
		f.doc.Run.End = &RunEnd{By: a.By, Reason: a.Reason}
	}
	return "run " + a.Status
}

// stepStart opens a launch. The first launch of a step opens a new visit of
// it; a later launch belongs to the visit that is open.
func (f *folder) stepStart(e kernel.Entry) string {
	var a struct {
		Launch int `json:"launch"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // a launch of no number is a new visit
	f.launchEnded(e.Step)
	s := f.openVisit(e.Step)
	if s == nil || a.Launch <= 1 {
		kind := kernel.KindAgent
		if step, ok := f.run.Topology.Step(e.Step); ok {
			kind = step.Kind
		}
		f.addVisit(Step{ID: e.Step, Kind: kind, Started: e.Time, Launches: []Launch{}})
		s = &f.doc.Steps[len(f.doc.Steps)-1]
	}
	s.Launches = append(s.Launches, Launch{Launch: a.Launch, Started: e.Time, Asked: f.doc.Asked, Calls: []Call{}})
	f.doc.Asked = nil
	return fmt.Sprintf("%s started, launch %d", e.Step, a.Launch)
}

// allowed reads the yes of a person from its entry.
func allowed(e kernel.Entry) *Asked {
	var a struct {
		Method string `json:"method"`
	}
	var said struct {
		Comment string `json:"comment"`
	}
	json.Unmarshal(e.Attrs, &a)   //nolint:errcheck // the page then names no method
	json.Unmarshal(e.Body, &said) //nolint:errcheck // and no comment
	return &Asked{Step: e.Step, Time: e.Time, Answer: kernel.AnswerAllow, Method: a.Method, Comment: said.Comment}
}

// innerStart adds an inner run to the open visit of the step that started it.
func (f *folder) innerStart(e kernel.Entry) string {
	var a struct {
		Run  string `json:"run"`
		Item int    `json:"item"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the visit then shows a run with no id
	if s := f.openVisit(e.Step); s != nil {
		s.Inner = append(s.Inner, InnerRun{Item: a.Item, Run: a.Run})
	}
	return fmt.Sprintf("%s started the run %s for the item %d", e.Step, a.Run, a.Item)
}

// openVisit returns the last visit of the step when it has not ended.
func (f *folder) openVisit(step string) *Step {
	if i := f.openVisitAt(step); i >= 0 {
		return &f.doc.Steps[i]
	}
	return nil
}

// openVisitAt returns the index of the last visit of the step when it has
// not ended, or -1.
func (f *folder) openVisitAt(step string) int {
	for i := len(f.doc.Steps) - 1; i >= 0; i-- {
		if f.doc.Steps[i].ID == step {
			if f.doc.Steps[i].Ended != "" {
				return -1
			}
			return i
		}
	}
	return -1
}

// openLaunch returns the last launch of the open visit of the step.
func (f *folder) openLaunch(step string) *Launch {
	s := f.openVisit(step)
	if s == nil || len(s.Launches) == 0 {
		return nil
	}
	return &s.Launches[len(s.Launches)-1]
}

func (f *folder) retry(e kernel.Entry) string {
	var b struct {
		Reason string `json:"reason"`
	}
	json.Unmarshal(e.Body, &b) //nolint:errcheck // the launch then shows no reason
	f.launchEnded(e.Step)
	if l := f.openLaunch(e.Step); l != nil {
		l.Status, l.Reason, l.Ended = "failed", b.Reason, e.Time
	}
	return e.Step + " retried"
}

// gateAnswer adds the visit of a gate that the entry answers. The gate ran
// from the entry before it, the end of the step before the gate, to its
// answer.
func (f *folder) gateAnswer(e kernel.Entry, before string) string {
	var a struct {
		Answer string `json:"answer"`
		Method string `json:"method"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the gate then shows no answer
	s := Step{ID: e.Step, Kind: kernel.KindGate, Answer: a.Answer, Method: a.Method, Started: before, Ended: e.Time, Launches: []Launch{}}
	if step, ok := f.run.Topology.Step(e.Step); ok {
		s.Answers = step.Answers
	}
	if s.Started == "" {
		s.Started = e.Time
	}
	f.addVisit(s)
	if a.Method == "" {
		return fmt.Sprintf("%s answered %s", e.Step, a.Answer)
	}
	return fmt.Sprintf("%s answered %s by %s", e.Step, a.Answer, a.Method)
}

// stepEnd ends the open visit of the step with the outcome of the entry.
// Its last launch takes that outcome too, unless a loom.retry entry has
// already marked it failed: then it keeps failed and its reason.
func (f *folder) stepEnd(e kernel.Entry) string {
	var a struct {
		Outcome string `json:"outcome"`
		Error   string `json:"error"`
	}
	var b struct {
		Output struct {
			Says any `json:"says"`
		} `json:"output"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the step then shows no outcome
	json.Unmarshal(e.Body, &b)  //nolint:errcheck // the step then says nothing
	says, _ := b.Output.Says.(string)
	f.launchEnded(e.Step)
	if l := f.openLaunch(e.Step); l != nil && l.Status != "failed" {
		l.Status, l.Ended = a.Outcome, e.Time
	}
	if s := f.openVisit(e.Step); s != nil {
		s.Outcome, s.Error, s.Says, s.Ended = a.Outcome, a.Error, says, e.Time
	}
	return e.Step + " ended " + a.Outcome
}

func (f *folder) callStart(e kernel.Entry) string {
	var a struct {
		Call    string          `json:"call"`
		Model   string          `json:"model"`
		Stream  bool            `json:"stream"`
		Request *kernel.BodyRef `json:"request"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the call then shows what it could read
	si := f.openVisitAt(e.Step)
	if si < 0 || len(f.doc.Steps[si].Launches) == 0 {
		return "model call " + a.Call
	}
	li := len(f.doc.Steps[si].Launches) - 1
	l := &f.doc.Steps[si].Launches[li]
	l.Calls = append(l.Calls, Call{
		ID: a.Call, Model: a.Model, Stream: a.Stream, Started: e.Time, Request: a.Request,
		Thinking: []kernel.Thinking{}, Text: []string{}, ToolCalls: []kernel.ToolCall{},
	})
	f.calls[a.Call] = callAt{si, li, len(l.Calls) - 1}
	return "model call " + a.Call
}

func (f *folder) callEnd(e kernel.Entry) string {
	var a struct {
		Call       string          `json:"call"`
		Status     string          `json:"status"`
		HTTPStatus int             `json:"http_status"`
		RequestID  string          `json:"request_id"`
		StopReason string          `json:"stop_reason"`
		DurationMS int64           `json:"duration_ms"`
		Usage      json.RawMessage `json:"usage"`
		Reply      *kernel.BodyRef `json:"reply"`
	}
	var b struct {
		Thinking  []kernel.Thinking `json:"thinking"`
		Text      []string          `json:"text"`
		ToolCalls []kernel.ToolCall `json:"tool_calls"`
	}
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the call then shows what it could read
	json.Unmarshal(e.Body, &b)  //nolint:errcheck
	at, ok := f.calls[a.Call]
	if !ok {
		return "model call " + a.Call + " ended"
	}
	delete(f.calls, a.Call)
	c := &f.doc.Steps[at.step].Launches[at.launch].Calls[at.call]
	c.Status, c.HTTPStatus, c.RequestID, c.StopReason = a.Status, a.HTTPStatus, a.RequestID, a.StopReason
	c.DurationMS, c.Usage, c.Reply, c.Ended = a.DurationMS, a.Usage, a.Reply, e.Time
	if b.Thinking != nil {
		c.Thinking = b.Thinking
	}
	if b.Text != nil {
		c.Text = b.Text
	}
	if b.ToolCalls != nil {
		c.ToolCalls = b.ToolCalls
	}
	return "model call " + a.Call + " " + a.Status
}
