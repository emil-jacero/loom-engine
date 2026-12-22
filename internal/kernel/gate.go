package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The gate kinds: what a gate asks of a person. A gate with no gate kind is
// a choice.
const (
	GateChoice = "choice"
	GateReview = "review"
	GateForm   = "form"
)

// MethodViewer is the method of an answer that the viewer gave.
const MethodViewer = "viewer"

// ErrNotWaiting and ErrAnswerRefused are the refusals of AnswerGate, beside
// ErrRunNotFound: a run that does not wait at a gate, and an answer that
// the gate does not take.
var (
	ErrNotWaiting    = errors.New("not waiting for an answer")
	ErrAnswerRefused = errors.New("answer refused")
)

// GateAnswer is one answer of a gate, through the method that gave it.
type GateAnswer struct {
	Method  string
	Answer  string
	Comment string
	Fields  map[string]json.RawMessage
	Rows    []FeedbackRow
}

// Serves reports whether the method serves a gate of the gate kind: the
// command line and the viewer serve every kind, and the page of a module
// serves a review.
func Serves(method, gateKind string) bool {
	switch method {
	case MethodCommand, MethodViewer:
		return gateKind == GateChoice || gateKind == GateReview || gateKind == GateForm
	case MethodAnnotate:
		return gateKind == GateReview
	}
	return false
}

// GateKindOf returns the gate kind of a gate. A gate stored with a list of
// methods, as a run from before gate kinds holds it, is a review when the
// list holds a method annotate, and a choice otherwise. A gate with no list
// is a choice.
func (s Step) GateKindOf() string {
	for _, m := range s.Methods {
		if m.Kind == MethodAnnotate {
			return GateReview
		}
	}
	return GateChoice
}

// gateMethodOrder is the order in which the methods of a gate are named.
var gateMethodOrder = []string{MethodCommand, MethodViewer, MethodAnnotate}

// GateMethods returns the methods that serve the gate, in the order
// command, viewer, annotate. A gate stored with a list of methods that does
// not hold the command line still refuses the command line, as it did
// before gate kinds.
func (s Step) GateMethods() []string {
	kind := s.GateKindOf()
	var out []string
	for _, m := range gateMethodOrder {
		if !Serves(m, kind) {
			continue
		}
		if m == MethodCommand && s.Methods != nil && !AllowsMethod(s.Methods, MethodCommand) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// AnswerGate records the answer of the gate at which the run waits, in one
// transaction: it checks that the run waits at a gate, that the method
// serves the gate, the answer and the fields; writes loom.gate.answer with
// the answer and the method; stores the answer as a feedback record of kind
// answer with the rows given; and applies Next. It returns the ids of the
// rows given, in their order. An unknown run is an error that wraps
// ErrRunNotFound, a run that does not wait at a gate one that wraps
// ErrNotWaiting, and an answer that the gate does not take one that wraps
// ErrAnswerRefused. A refusal, a refused row, or an error from Stop, saves
// nothing.
func (s *SQLite) AnswerGate(run string, a GateAnswer) ([]string, error) {
	var ids []string
	stop := func() error {
		if s.Stop != nil {
			return s.Stop()
		}
		return nil
	}
	err := s.tx(func(tx *sql.Tx, now string) error {
		r, err := scanRun(tx.QueryRow(`SELECT `+runRead+` FROM runs WHERE id = ?`, run))
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("run %s: %w", run, ErrRunNotFound)
		}
		if err != nil {
			return err
		}
		step, _ := r.Topology.Step(r.State)
		if r.Status != Waiting || step.Kind != KindGate {
			return fmt.Errorf("run %s: %w (status %s at %s)", run, ErrNotWaiting, r.Status, r.State)
		}
		if err := step.takes(a); err != nil {
			return fmt.Errorf("run %s: %w: %w", run, ErrAnswerRefused, err)
		}
		err = record(tx, now, r.ID, EventGateAnswer, r.State,
			map[string]any{"answer": a.Answer, "method": a.Method}, map[string]any{"comment": a.Comment})
		if err != nil {
			return err
		}
		if err := stop(); err != nil {
			return err
		}
		value, err := json.Marshal(a.Answer)
		if err != nil {
			return err
		}
		own := FeedbackRow{Run: r.ID, Step: r.State, Kind: FeedbackAnswer, Value: value, Reason: a.Comment,
			Author: Author{Kind: AuthorPerson}}
		if _, err := insertFeedback(tx, now, []FeedbackRow{own}, stop); err != nil {
			return err
		}
		if ids, err = insertFeedback(tx, now, a.Rows, stop); err != nil {
			return err
		}
		state, status, visits := Next(r.Topology, r.State, r.Visits, a.Answer)
		v, err := json.Marshal(visits)
		if err != nil {
			return err
		}
		return move(tx, now, r.ID, state, status, string(v), Waiting)
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// takes refuses an answer that the gate does not take: one through a method
// that does not serve the gate, an answer that the gate does not declare,
// and fields, which no gate kind of a gate with no form takes. The error
// says what is wrong.
func (s Step) takes(a GateAnswer) error {
	methods := s.GateMethods()
	if !slices.Contains(methods, a.Method) {
		return fmt.Errorf("gate %s is a %s and does not take %s (methods: %s)",
			s.ID, s.GateKindOf(), MethodName(a.Method), strings.Join(methods, ", "))
	}
	if !slices.Contains(s.Answers, a.Answer) {
		return fmt.Errorf("%q is not an answer of %s (answers: %s)", a.Answer, s.ID, strings.Join(s.Answers, ", "))
	}
	if len(a.Fields) > 0 {
		return fmt.Errorf("gate %s is a %s and takes no fields", s.ID, s.GateKindOf())
	}
	return nil
}

// ReviewPage is the page of a review gate: the module that serves it, its
// function, and the map of the page results approve and feedback to answers
// of the gate.
//
// Compile-only stub of gate-link slice S2: the code writer fills it in.
type ReviewPage struct {
	Module   string            `json:"module"`
	Function string            `json:"function,omitempty"`
	Results  map[string]string `json:"results,omitempty"`
}

// GatePage returns the page of a review gate, from its page or, for a gate
// stored with a list of methods, from its method annotate, and whether it
// has one.
//
// Compile-only stub of gate-link slice S2.
func (s Step) GatePage() (ReviewPage, bool) {
	panic("not implemented")
}

// GateShows returns the artifacts that a review gate shows, from its shows
// or, for a gate stored with a list of methods, from the input of its method
// annotate.
//
// Compile-only stub of gate-link slice S2.
func (s Step) GateShows() []string {
	panic("not implemented")
}
