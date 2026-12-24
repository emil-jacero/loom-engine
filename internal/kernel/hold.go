package kernel

import (
	"database/sql"
	"fmt"
	"maps"
	"os"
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

// keys returns the keys that a step, or a step inside it, holds itself, by the
// variable that each comes from. Loom cannot see what a step does with such a
// key: a host that it reads from gets it encrypted, and on an open engine no
// call passes the gateway.
func (s Step) keys() []string {
	names := slices.Collect(maps.Values(s.Secrets))
	if s.Inner != nil {
		for _, inner := range s.Inner.Topology.Steps {
			names = append(names, inner.keys()...)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// held reports whether the run must wait for a person before the step: it
// goes on from an earlier run, the step may change something outside, and
// nobody has allowed it in this run. A step that was allowed, and whose launch
// broke off when it may have changed something already, is held again. That
// also holds for a run inside such a run, for which a person allowed the outer
// step.
func (r Run) held(s Step) bool {
	if !r.repeats || len(s.changesOutside()) == 0 && len(s.keys()) == 0 {
		return false
	}
	allowed := r.From == nil || slices.ContainsFunc(r.own, func(e Entry) bool { return e.Event == EventAllow && e.Step == s.ID })
	return !allowed || s.mayHaveActed(r.own)
}

// mayHaveActed reports whether an earlier launch of the visit that the run is
// in may have changed something outside since a person last allowed the step.
// Of a step that holds a key Loom knows only that it was launched.
func (s Step) mayHaveActed(own []Entry) bool {
	for _, e := range slices.Backward(own) {
		if e.Step != s.ID {
			continue
		}
		switch e.Event {
		case EventStepEnd, EventAllow:
			return false
		case EventStepStart:
			if len(s.keys()) > 0 {
				return true
			}
		case EventOutsideCallStart:
			c, err := ReadOutsideCall(e)
			if err != nil || slices.ContainsFunc(c.Acts, func(a Act) bool { return !readsOnly(a.Name) }) && c.Connection != "" {
				return true
			}
		}
	}
	return false
}

// repeats reports whether a run, whose journal is own, goes on from an earlier
// one or is inside a run that does.
func (s *SQLite) repeats(own []Entry) (bool, error) {
	for ReadFrom(own) == nil {
		parent := ReadParent(own)
		if parent == nil {
			return false, nil
		}
		var err error
		if own, err = s.entries(`WHERE run_id = ? AND event = ? ORDER BY seq`, parent.Run, EventRunStart); err != nil {
			return false, err
		}
	}
	return true, nil
}

// mayChange returns the grants of a step that change something outside, as the
// person who is asked reads them. In a grant of the step itself the id of the
// run stands in place of {run}. A step inside it gets the id of the inner run,
// which does not exist yet, so {run} stays there.
func (r Run) mayChange(s Step) []Grant {
	own, inside := s, s
	own.Inner, inside.Grants = nil, nil
	return append(forRun(own.changesOutside(), r.ID), inside.changesOutside()...)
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
	var may []string
	do := r.mayDo
	if do == nil { // no store gave this run
		do = r.mayChange(s)
	}
	for _, g := range do {
		on := strings.Join(g.On, ", ")
		if strings.Contains(on, runPlaceholder) {
			on += " (" + runPlaceholder + " is the id of each run that the step starts)"
		}
		may = append(may, fmt.Sprintf("%s on %s, through the connection %s", strings.Join(g.Acts, ", "), on, g.Connection))
	}
	if keys := s.keys(); len(keys) > 0 {
		may = append(may, fmt.Sprintf("do what Loom cannot see, because it holds %s itself", strings.Join(keys, ", ")))
	}
	return Step{
		ID: s.ID, Kind: KindGate, GateKind: GateChoice, Answers: []string{AnswerAllow, AnswerAbandon},
		Title: fmt.Sprintf("May %s change something outside?", s.ID),
		Text: fmt.Sprintf("This run goes on from an earlier one. The step %s may: %s. The earlier run may have done this already, and so may a launch of this step that broke off. With %s the step starts, and %s ends the run.",
			s.ID, strings.Join(may, "; "), AnswerAllow, AnswerAbandon),
	}
}

// Hold makes a ready run wait before the step at which it stands, and records
// what the step may do outside, in one transaction. The grants hold the values
// of the memories, because the person has to read which repo a step would
// change, and not where its name stands.
func (s *SQLite) Hold(run Run) error {
	step, _ := run.Topology.Step(run.State)
	one, err := Topology{Steps: []Step{step}}.GrantsWithMemory(func(memory string) (string, error) {
		content, err := os.ReadFile(s.Artifacts.Path(run.Memory[memory].Digest))
		return string(content), err
	})
	if err == nil {
		step = one.Steps[0]
	} // else the launch fails for the same reason and says it, with nothing done
	return s.tx(func(tx *sql.Tx, now string) error {
		attrs := map[string]any{"grants": run.mayChange(step)}
		if keys := step.keys(); len(keys) > 0 {
			attrs["keys"] = keys
		}
		if err := record(tx, now, run.ID, EventHold, run.State, attrs, map[string]any{}); err != nil {
			return err
		}
		return turn(tx, now, run.ID, Ready, Waiting)
	})
}

// turn changes the status of a run that stays in its visit. The launches of the
// visit stay counted, so a wait gives a step that fails no further launch.
func turn(tx *sql.Tx, now, run string, from, to Status) error {
	res, err := tx.Exec(`UPDATE runs SET status = ?, updated = ? WHERE id = ? AND status = ?`, to, now, run, from)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		was, err := statusOf(tx, run)
		if err != nil {
			return err
		}
		if refused := closedTo(run, was); refused != nil {
			return refused
		}
		return fmt.Errorf("run %s: its status changed under the kernel", run)
	}
	return tellRun(tx, now, run)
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
	return turn(tx, now, r.ID, Waiting, Ready)
}
