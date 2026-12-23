package kernel

import "maps"

// Outcome is how a step ends. The set is closed (principle 2).
type Outcome string

const (
	Done     Outcome = "done"
	Ask      Outcome = "ask"
	Escalate Outcome = "escalate"
	Limit    Outcome = "limit"
	Invalid  Outcome = "invalid"
)

func (o Outcome) valid() bool {
	switch o {
	case Done, Ask, Escalate, Limit, Invalid:
		return true
	}
	return false
}

// Status is where a run is. Delivered and abandoned are final (principle 3).
type Status string

const (
	Ready     Status = "ready"     // a step waits for the kernel to launch it
	Running   Status = "running"   // a launch is open
	Waiting   Status = "waiting"   // a gate waits for an answer
	Inside    Status = "inside"    // a workflow step waits for its inner runs, which the kernel starts and follows
	Delivered Status = "delivered" // the run reached deliver or its last step ended as done
	Abandoned Status = "abandoned" // a step ended with no way on, or a person ended the run
	Stopping  Status = "stopping"  // a running run with a stop request that loom serve has not ended
)

// Final reports whether a run with this status never runs again.
func (s Status) Final() bool { return s == Delivered || s == Abandoned }

// Next returns where a run goes after result: the outcome of a step,
// or the answer at a gate. An empty state starts the run at the entry of the
// manifest. Entering a
// step past its MaxVisits counts as that step ending in limit. Next has no
// I/O and does not change visits.
func Next(t Topology, state string, visits map[string]int, result string) (string, Status, map[string]int) {
	v := make(map[string]int, len(visits)+1)
	maps.Copy(v, visits)
	if state == "" {
		if _, ok := t.Step(t.Entry); !ok {
			return state, Abandoned, v
		}
		return enter(t, t.Entry, v)
	}

	// Each pass either returns or follows a limit transition out of a step
	// entered past its MaxVisits. The bound stops a loop between such steps.
	for range len(t.Steps) + 1 {
		step, ok := t.Step(state)
		if !ok {
			return state, Abandoned, v
		}
		target, ok := step.On[result]
		if !ok {
			return state, Abandoned, v
		}
		switch target {
		case TerminalDeliver:
			return state, Delivered, v
		case TerminalAbandon:
			return state, Abandoned, v
		}

		next, found := t.Step(target)
		if !found {
			return state, Abandoned, v
		}
		v[target]++
		if next.MaxVisits == 0 || v[target] <= next.MaxVisits {
			return target, entryStatus(next), v
		}
		state, result = target, string(Limit)
	}
	return state, Abandoned, v
}

func enter(t Topology, id string, v map[string]int) (string, Status, map[string]int) {
	step, _ := t.Step(id)
	v[id]++
	return id, entryStatus(step), v
}

func entryStatus(s Step) Status {
	if s.Kind == KindGate && !s.Off {
		return Waiting
	}
	return Ready
}
