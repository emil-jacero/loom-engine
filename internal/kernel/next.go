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
	Ready     Status = "ready"     // an agent step waits for the kernel
	Running   Status = "running"   // a launch is open
	Waiting   Status = "waiting"   // a gate waits for an answer
	Delivered Status = "delivered" // the run reached deliver or its last step ended as done
	Abandoned Status = "abandoned" // a step ended with no way on
)

// Final reports whether a run with this status never runs again.
func (s Status) Final() bool { return s == Delivered || s == Abandoned }

// Next returns where a run goes after result: the outcome of an agent step,
// or the answer at a gate. An empty state starts the run at entry for a
// manifest topology, or at the first step for a legacy topology. Entering a
// step past its MaxVisits counts as that step ending in limit. Next has no
// I/O and does not change visits.
func Next(t Topology, state string, visits map[string]int, result string) (string, Status, map[string]int) {
	if t.isManifest() {
		return nextManifest(t, state, visits, result)
	}
	return nextLegacy(t, state, visits, result)
}

func nextManifest(t Topology, state string, visits map[string]int, result string) (string, Status, map[string]int) {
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

func nextLegacy(t Topology, state string, visits map[string]int, result string) (string, Status, map[string]int) {
	v := make(map[string]int, len(visits)+1)
	maps.Copy(v, visits)
	if state == "" {
		if len(t.Steps) == 0 {
			return state, Abandoned, v
		}
		return enter(t, t.Steps[0].ID, v)
	}

	// Each pass either returns or follows a jump out of a step that was
	// entered past its limit. The bound stops a topology that jumps in a
	// circle between such steps.
	for range len(t.Steps) + 1 {
		i := t.index(state)
		if i < 0 {
			return state, Abandoned, v
		}
		step := t.Steps[i]

		target, ok := step.jump(result)
		if !ok {
			goesOn := result == string(Done)
			if step.Kind == KindGate {
				goesOn = result == step.ContinueOn
			}
			if !goesOn {
				return state, Abandoned, v
			}
			if i == len(t.Steps)-1 {
				return state, Delivered, v
			}
			target = t.Steps[i+1].ID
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
	if s.Kind == KindGate {
		return Waiting
	}
	return Ready
}
