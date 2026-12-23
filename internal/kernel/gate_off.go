package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// An optional gate is one that a person can switch off when a run starts. The
// manifest says what the answer is then, and the kernel writes that answer
// itself when the run comes to the gate. So the journal shows that the gate
// was passed and how, and a step can take the answer like any other.

// MethodOff is the method of the answer that the kernel writes at a gate that
// is switched off. No person can answer through it.
const MethodOff = "off"

// checkOptional refuses an optional gate with no answer for when it is off,
// such an answer on another gate, one that the gate does not declare, and a
// form with a required field, which nobody would fill in.
func (s Step) checkOptional() error {
	refuse := func(format string, args ...any) error {
		return fmt.Errorf("topology: gate %q "+format, append([]any{s.ID}, args...)...)
	}
	if !s.Optional {
		if s.WhenOff != "" {
			return refuse("has when_off and is not optional: when_off is the answer of an optional gate that is switched off")
		}
		return nil
	}
	if s.WhenOff == "" {
		return refuse("is optional and has no when_off: it names the answer that the run goes on with when the gate is switched off (answers: %s)", strings.Join(s.Answers, ", "))
	}
	if !slices.Contains(s.Answers, s.WhenOff) {
		return refuse("goes on with %q when it is off, which is not one of its answers (answers: %s)", s.WhenOff, strings.Join(s.Answers, ", "))
	}
	for name, f := range s.Fields {
		if f.Required {
			return refuse("is optional and its field %q is required, and nobody fills it in when the gate is off", name)
		}
	}
	return nil
}

// OptionalGates returns the gates that a person can switch off at the start
// of a run, as SwitchOff names them: the id of the gate, with the ids of the
// workflow steps on the way to it, as in score/check.
func (t Topology) OptionalGates() []string {
	return t.gatesWhere(func(s Step) bool { return s.Optional })
}

// GatesOff returns the gates of a run that are switched off.
func (t Topology) GatesOff() []string {
	return t.gatesWhere(func(s Step) bool { return s.Off })
}

func (t Topology) gatesWhere(is func(Step) bool) []string {
	var names []string
	for _, s := range t.Steps {
		if s.Kind == KindGate && is(s) {
			names = append(names, s.ID)
		}
		if s.Inner != nil {
			for _, name := range s.Inner.Topology.gatesWhere(is) {
				names = append(names, s.ID+"/"+name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// SwitchOff switches an optional gate off, for a run that is about to start.
// It refuses a name that is no optional gate, and lists those there are.
func (t *Topology) SwitchOff(name string) error {
	optional := t.OptionalGates()
	if !slices.Contains(optional, name) {
		if len(optional) == 0 {
			return fmt.Errorf("the gate %q cannot be switched off: the workflow %s has no optional gate", name, t.Name)
		}
		return fmt.Errorf("the gate %q cannot be switched off (optional gates of %s: %s)", name, t.Name, strings.Join(optional, ", "))
	}
	// The id of a step may hold a slash itself.
	for i := range t.Steps {
		s := &t.Steps[i]
		if s.ID == name && s.Optional {
			s.Off = true
			continue
		}
		rest, inside := strings.CutPrefix(name, s.ID+"/")
		if inside && s.Inner != nil && slices.Contains(s.Inner.Topology.OptionalGates(), rest) {
			if err := s.Inner.Topology.SwitchOff(rest); err != nil {
				return err
			}
		}
	}
	return nil
}

// PassGate writes the answer of the gate that is switched off and at which
// the run stands, and moves the run on, in one transaction. No person gave
// that answer, so it is no feedback.
func (s *SQLite) PassGate(run Run) error {
	step, _ := run.Topology.Step(run.State)
	if step.Kind != KindGate || !step.Off {
		return fmt.Errorf("run %s: %q is no gate that is switched off", run.ID, run.State)
	}
	return s.tx(func(tx *sql.Tx, now string) error {
		status, err := statusOf(tx, run.ID)
		if err != nil {
			return err
		}
		if err := closedTo(run.ID, status); err != nil {
			return err
		}
		if status != Ready {
			return errors.Join(fmt.Errorf("run %s: is %s", run.ID, status), ErrNotReady)
		}
		err = record(tx, now, run.ID, EventGateAnswer, run.State, map[string]any{"answer": step.WhenOff, "method": MethodOff}, map[string]any{"comment": ""})
		if err != nil {
			return err
		}
		state, next, visits := Next(run.Topology, run.State, run.Visits, step.WhenOff)
		v, err := json.Marshal(visits)
		if err != nil {
			return err
		}
		return move(tx, now, run.ID, state, next, string(v), Ready)
	})
}
