package kernel

import (
	"context"
	"encoding/json"
	"fmt"
)

// The kinds of an actor (seam 5 of the design, "who acts, and for whom").
const (
	ActorPerson     = "person"
	ActorLaunch     = "launch"
	ActorAutomation = "automation"
	ActorLiveData   = "live-data"
	ActorProgram    = "program"
)

// Actor names who does something, and for whom. For is the start of the
// chain: the person, the program or the automation that the work goes back
// to. It is nil when the actor is that start itself.
type Actor struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	For  *Actor `json:"for,omitempty"`
}

// LocalPerson is the one person of one computer. Whoever runs the command is
// that person, and there is no sign-in.
var LocalPerson = Actor{Kind: ActorPerson, Name: "local"}

// startOf returns the start of the chain of a.
func (a Actor) startOf() Actor {
	if a.For != nil {
		return *a.For
	}
	return a
}

// Starter returns who started the run. A run that was stored before runs
// kept that was started by the one person of the computer.
func (r Run) Starter() Actor {
	if r.StartedBy.Kind == "" {
		return LocalPerson
	}
	return r.StartedBy
}

// LaunchCaller is a launch as the gateway knows it: its name and its chain,
// and the workflow that it belongs to.
type LaunchCaller struct {
	Actor    Actor
	Run      string
	Step     string
	Workflow string
}

// nextLaunch names the launch that the kernel is about to start for the run:
// the run, its step, the visit of the step and the launch in that visit.
func nextLaunch(r Run) LaunchCaller {
	start := r.Starter().startOf()
	return LaunchCaller{
		Actor: Actor{
			Kind: ActorLaunch,
			Name: fmt.Sprintf("run/%s/step/%s/visit/%d/launch/%d", r.ID, r.State, r.Visits[r.State], r.Launches+1),
			For:  &start,
		},
		Run: r.ID, Step: r.State, Workflow: r.Workflow,
	}
}

type launchCallerKey struct{}

// withLaunchCaller hands the name of a launch to the runner. It travels in
// the context, so a runner that has no gateway does not have to know it.
func withLaunchCaller(ctx context.Context, c LaunchCaller) context.Context {
	return context.WithValue(ctx, launchCallerKey{}, c)
}

// launchCaller returns the name of the launch that ctx belongs to. A launch
// that no kernel started, as in a test, is named by its run and its step.
func launchCaller(ctx context.Context, run, step string) LaunchCaller {
	if c, ok := ctx.Value(launchCallerKey{}).(LaunchCaller); ok {
		return c
	}
	start := LocalPerson
	return LaunchCaller{Actor: Actor{Kind: ActorLaunch, Name: "run/" + run + "/step/" + step, For: &start}, Run: run, Step: step}
}

// readActor reads an actor from its JSON.
func readActor(raw string) (Actor, error) {
	var a Actor
	err := json.Unmarshal([]byte(raw), &a)
	return a, err
}

// StarterOf returns who started a run, from its journal.
func StarterOf(entries []Entry) Actor {
	by, err := readStarter(entries)
	if err != nil {
		by = Actor{}
	}
	return Run{StartedBy: by}.Starter()
}

// readStarter returns who started a run, from its start record. It is the
// empty actor for a run that was stored before runs kept that.
func readStarter(entries []Entry) (Actor, error) {
	for _, e := range entries {
		if e.Event != EventRunStart {
			continue
		}
		var attrs struct {
			StartedBy Actor `json:"started_by"`
		}
		if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
			return Actor{}, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		return attrs.StartedBy, nil
	}
	return Actor{}, nil
}
