package kernel

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// A run that goes on from an earlier one could do again what that one did
// outside, such as a push. So the kernel launches no step that may change
// something outside in such a run before a person allows it. The run waits at
// the step as it waits at a gate, with the answers allow and abandon.

const (
	// EventHold says that a run waits before a step that may change something
	// outside, and names the acts.
	EventHold = "loom.hold"
	// EventAllow says that a person allowed the step in this run. It is no
	// answer of a gate of the workflow, so it moves the run nowhere.
	EventAllow = "loom.allow"
)

// The answers to a run that waits before a step.
const (
	AnswerAllow   = "allow"
	AnswerAbandon = "abandon"
)

// readsOnly reports whether an act changes nothing outside. A manifest does
// not say of which kind a connection is, so each connector that knows the act
// must say that it only reads.
func readsOnly(act string) bool {
	known := false
	for _, c := range connectors {
		if c.checkAct(act) != nil {
			continue
		}
		if !c.reads(act) {
			return false
		}
		known = true
	}
	return known
}

// changesOutside returns the grants of a step, and of the steps inside it,
// with only the acts that change something outside. A grant to read from hosts
// is not among them.
func (s Step) changesOutside() []Grant {
	var out []Grant
	for _, g := range s.Grants {
		g.Acts = slices.DeleteFunc(slices.Clone(g.Acts), readsOnly)
		if len(g.Acts) > 0 {
			out = append(out, g)
		}
	}
	if s.Inner != nil {
		for _, inner := range s.Inner.Topology.Steps {
			out = append(out, inner.changesOutside()...)
		}
	}
	return out
}

// held reports whether the run must wait for a person before the step: it
// goes on from an earlier run, the step may change something outside, and
// nobody has allowed the step in this run.
func (r Run) held(s Step) bool {
	return r.From != nil && !slices.Contains(r.allowed, s.ID) && len(s.changesOutside()) > 0
}

// readAllowed returns the steps that a person allowed, from the journal of
// the run.
func readAllowed(own []Entry) []string {
	var steps []string
	for _, e := range own {
		if e.Event == EventAllow {
			steps = append(steps, e.Step)
		}
	}
	return steps
}

// WaitsAt returns the gate at which the run waits, and whether it waits. That
// is a gate of its workflow, or the question whether a step may change
// something outside, which has the id of that step.
func (r Run) WaitsAt() (Step, bool) {
	step, ok := r.Topology.Step(r.State)
	if !ok || r.Status != Waiting {
		return Step{}, false
	}
	return r.gateAt(step), true
}

// gateAt is the gate that a run shows when it waits at the step.
func (r Run) gateAt(s Step) Step {
	if s.Kind == KindGate {
		return s
	}
	var acts []string
	for _, g := range forRun(s.changesOutside(), r.ID) {
		acts = append(acts, fmt.Sprintf("%s on %s, through the connection %s", strings.Join(g.Acts, ", "), strings.Join(g.On, ", "), g.Connection))
	}
	return Step{
		ID: s.ID, Kind: KindGate, GateKind: GateChoice, Answers: []string{AnswerAllow, AnswerAbandon},
		Title: fmt.Sprintf("May %s change something outside?", s.ID),
		Text: fmt.Sprintf("This run goes on from an earlier one, which may have done this already. The step %s may: %s. Nothing has gone out in this run from this step yet. With %s the step starts, and %s ends the run.",
			s.ID, strings.Join(acts, "; "), AnswerAllow, AnswerAbandon),
	}
}

// Hold makes a ready run wait before the step at which it stands, and records
// what the step may do outside, in one transaction.
func (s *SQLite) Hold(run Run) error {
	step, _ := run.Topology.Step(run.State)
	return s.tx(func(tx *sql.Tx, now string) error {
		err := record(tx, now, run.ID, EventHold, run.State, map[string]any{"grants": forRun(step.changesOutside(), run.ID)}, map[string]any{})
		if err != nil {
			return err
		}
		visits, err := json.Marshal(run.Visits)
		if err != nil {
			return err
		}
		return move(tx, now, run.ID, run.State, Waiting, string(visits), Ready)
	})
}

// answerHold records what a person said about the step before which the run
// waits, in the transaction tx. The step then starts, or the run ends.
func answerHold(tx *sql.Tx, now string, r Run, a GateAnswer) error {
	if len(a.Rows) > 0 {
		return fmt.Errorf("run %s: %w: feedback goes with the answer to a gate of the workflow, and %s is a step", r.ID, ErrAnswerRefused, r.State)
	}
	if a.Answer == AnswerAbandon {
		by := ByCLI
		if a.Method == MethodViewer {
			by = ByViewer
		}
		_, err := abandonRun(tx, now, r.ID, by, a.Comment)
		return err
	}
	if err := record(tx, now, r.ID, EventAllow, r.State, map[string]any{"method": a.Method}, map[string]any{"comment": a.Comment}); err != nil {
		return err
	}
	if err := tellGate(tx, now, r, GateClosed); err != nil {
		return err
	}
	visits, err := json.Marshal(r.Visits)
	if err != nil {
		return err
	}
	return move(tx, now, r.ID, r.State, Ready, string(visits), Waiting)
}
