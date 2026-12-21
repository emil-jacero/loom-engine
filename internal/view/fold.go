// Package view is the viewer of loom view: the fold of a run's journal into
// the view document, and the HTTP server of the page.
package view

import (
	"encoding/json"
	"fmt"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Doc is the view document of one run: what the page draws. It holds no
// body of a model call, only the digests of its bodies.
type Doc struct {
	Run    RunInfo `json:"run"`
	Steps  []Step  `json:"steps"`
	Events []Event `json:"events"`
}

// RunInfo is the run of a view document.
type RunInfo struct {
	ID       string          `json:"id"`
	Workflow string          `json:"workflow"`
	Status   string          `json:"status"`
	State    string          `json:"state"`
	Input    json.RawMessage `json:"input,omitempty"`
	Started  string          `json:"started,omitempty"` // the time of the first entry
	Updated  string          `json:"updated,omitempty"` // the time of the last entry
}

// Step is one visit of a step. An agent step runs its launches from its
// first start entry to its end entry. A gate has no launch: it runs from
// the entry before it to its loom.gate.answer entry, and a gate that the
// run waits at has no answer yet.
type Step struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Outcome string `json:"outcome,omitempty"` // of its end entry
	Error   string `json:"error,omitempty"`
	// Status is waiting for the gate that the run waits at, and empty
	// otherwise.
	Status string `json:"status,omitempty"`
	// Answers are the answers a gate takes, as its manifest declares them.
	Answers []string `json:"answers,omitempty"`
	// Answer and Method are the answer of a gate and how it came, from its
	// loom.gate.answer entry.
	Answer   string   `json:"answer,omitempty"`
	Method   string   `json:"method,omitempty"`
	Started  string   `json:"started,omitempty"`
	Ended    string   `json:"ended,omitempty"`
	Launches []Launch `json:"launches"`
}

// Launch is one launch of a step, with the model calls it made.
type Launch struct {
	Launch  int    `json:"launch"`           // 1 or 2, as the start entry counts it
	Status  string `json:"status,omitempty"` // failed, or else the outcome of the step
	Reason  string `json:"reason,omitempty"` // why it failed
	Started string `json:"started,omitempty"`
	Ended   string `json:"ended,omitempty"`
	Calls   []Call `json:"calls"`
}

// Call is one model call of a launch, from its start and its end entry.
// A call with no end entry is open while the run's status is running and
// its launch is still at work, and cut once its launch has ended (a later
// loom.retry, loom.step.end or loom.step.start of the same step) or the run
// no longer runs.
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
// document. An entry of an event it does not know is kept in the events and
// changes nothing else. The run's row gives what the journal does not hold:
// whether a call with no end entry of a launch still at work is open or
// cut, and the gate the run waits at, since the kernel writes no entry when
// it enters a gate.
func Fold(run kernel.Run, entries []kernel.Entry) Doc {
	f := folder{doc: Doc{
		Run: RunInfo{
			ID: run.ID, Workflow: run.Workflow, Status: string(run.Status), State: run.State, Input: run.Input,
		},
		Steps:  []Step{},
		Events: []Event{},
	}, run: run, calls: map[string]callAt{}}
	for _, e := range entries {
		f.add(e)
	}
	f.unended()
	f.waitingGate()
	return f.doc
}

// unended marks each call with no end entry whose launch is still at work:
// open while the run runs, and cut once it no longer runs. A call whose
// launch has ended is already cut by launchEnded.
func (f *folder) unended() {
	status := "cut"
	if f.run.Status == kernel.Running {
		status = "open"
	}
	for _, at := range f.calls {
		if c := &f.doc.Steps[at.step].Launches[at.launch].Calls[at.call]; c.Status == "" {
			c.Status = status
		}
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

// waitingGate adds the gate that the run waits at as its last step. It
// adds none while a step visit is open, as in a document of the entries
// before the gate.
func (f *folder) waitingGate() {
	if f.run.Status != kernel.Waiting {
		return
	}
	step, ok := f.run.Topology.Step(f.run.State)
	if !ok || step.Kind != kernel.KindGate {
		return
	}
	if n := len(f.doc.Steps); n > 0 && f.doc.Steps[n-1].Ended == "" {
		return
	}
	f.doc.Steps = append(f.doc.Steps, Step{
		ID: step.ID, Kind: kernel.KindGate, Status: string(kernel.Waiting), Answers: step.Answers,
		Started: f.doc.Run.Updated, Launches: []Launch{},
	})
}

type folder struct {
	doc   Doc
	run   kernel.Run
	calls map[string]callAt // by call id, the calls whose end entry is still to come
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
	case kernel.EventGateAnswer:
		label = f.gateAnswer(e, before)
	case kernel.EventRunEnd:
		var a struct {
			Status string `json:"status"`
		}
		json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the label then names no status
		label = "run " + a.Status
	}
	f.doc.Events = append(f.doc.Events, Event{Seq: e.Seq, Time: e.Time, Event: e.Event, Step: e.Step, Label: label})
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
		f.doc.Steps = append(f.doc.Steps, Step{ID: e.Step, Kind: kind, Started: e.Time, Launches: []Launch{}})
		s = &f.doc.Steps[len(f.doc.Steps)-1]
	}
	s.Launches = append(s.Launches, Launch{Launch: a.Launch, Started: e.Time, Calls: []Call{}})
	return fmt.Sprintf("%s started, launch %d", e.Step, a.Launch)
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
	f.doc.Steps = append(f.doc.Steps, s)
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
	json.Unmarshal(e.Attrs, &a) //nolint:errcheck // the step then shows no outcome
	f.launchEnded(e.Step)
	if l := f.openLaunch(e.Step); l != nil && l.Status != "failed" {
		l.Status, l.Ended = a.Outcome, e.Time
	}
	if s := f.openVisit(e.Step); s != nil {
		s.Outcome, s.Error, s.Ended = a.Outcome, a.Error, e.Time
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
