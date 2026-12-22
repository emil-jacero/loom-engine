package kernel

import (
	"encoding/json"
	"errors"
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
	ErrNotWaiting    = errors.New("not waiting at a gate")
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

// Serves reports whether the method serves a gate of the gate kind.
func Serves(method, gateKind string) bool {
	panic("not implemented")
}

// AnswerGate records the answer of the gate at which the run waits.
func (s *SQLite) AnswerGate(run string, a GateAnswer) ([]string, error) {
	panic("not implemented")
}
