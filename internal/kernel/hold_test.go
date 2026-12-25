package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// pushRunner does two steps: write makes a text, and push sends it to the
// service through the gateway, with the grants of the step, as a launch does.
type pushRunner struct {
	Runner
	t        *testing.T
	gateway  *Gateway
	launched []string
	// broken says how many launches of a step break off after their call.
	broken map[string]int
}

func (p *pushRunner) Launch(ctx context.Context, _ string, s Step, _ []byte, _ Folders) ([]byte, error) {
	p.launched = append(p.launched, s.ID)
	if len(s.Grants) > 0 {
		caller := launchCaller(ctx, "", s.ID)
		l, err := p.gateway.Open(caller, forRun(s.Grants, caller.Run))
		if err != nil {
			return nil, err
		}
		defer l.Close()
		if status, body, _ := callOut(p.t, "POST", l.ConnectionURL("service")+"/shop/"+caller.Run, "the report", map[string]string{"Connection": "close"}); status != http.StatusOK {
			return nil, errors.New(body)
		}
	}
	if p.broken[s.ID] > 0 {
		p.broken[s.ID]--
		return nil, errors.New("the launch broke off")
	}
	return json.Marshal(map[string]any{"outcome": "done", "output": map[string]any{"text": s.ID}})
}

// pushed is a kernel with a delivered run of the steps write, push and tell,
// where push and tell each call the service once.
type pushed struct {
	*harness
	runner  *pushRunner
	service *outsideService
	wf      LoadedWorkflow
	old     string
}

func newPushed(t *testing.T) *pushed {
	t.Helper()
	t.Setenv("STANDIN_KEY", standInKey)
	service := newOutsideService(t, nil)
	grants := []Grant{{Connection: "service", Acts: []string{"GET", "POST"}, On: []string{"/shop/{run}"}}}
	text := []Give{{Name: "text", MediaType: "application/json"}}
	step := func(id, next string, grants []Grant) Step {
		return Step{ID: id, Kind: KindAgent, Module: codeFolder(t) + "/modules/first", Takes: []Take{{Input: "question"}}, Gives: text, Grants: grants, On: map[string]string{"done": next}}
	}
	top := Topology{Schema: SchemaV1, Name: "shop", Entry: "write", Steps: []Step{
		step("write", "push", nil), step("push", "tell", grants), step("tell", TerminalDeliver, grants)}}
	p := &pushed{harness: newHarness(t, top, nil), service: service, wf: LoadedWorkflow{Topology: top, Dir: t.TempDir()}}
	p.runner = &pushRunner{t: t}
	p.serve(serviceConnection(service.URL, ""))
	r := NewRun(NewRunID(), p.wf.Dir, "", top, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	if err := p.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	p.old = r.ID
	p.drain()
	p.expect(r.ID, Delivered, "tell")
	if service.calls() != 2 {
		t.Fatalf("the first run made %d calls", service.calls())
	}
	p.runner.launched = nil
	return p
}

// serve gives the kernel a gateway on its store, as a start of loom does.
func (p *pushed) serve(connections string) {
	p.t.Helper()
	path := writeConnections(p.t, connections)
	proxy, err := StartModelProxy("127.0.0.1:0", "", p.store)
	if err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(func() { proxy.Close() })
	p.runner.gateway = NewGateway(p.store)
	p.runner.gateway.Connections = func() (map[string]Connection, error) { return ReadConnections(path) }
	proxy.Serve(p.runner.gateway)
	p.kernel.Runner = p.runner
}

func (p *pushed) goOn(g GoOn) string {
	p.t.Helper()
	if g.Run == "" {
		g.Run = p.old
	}
	r, err := p.store.GoOnFrom(g, p.wf)
	if err != nil {
		p.t.Fatal(err)
	}
	if err := p.store.CreateRun(r); err != nil {
		p.t.Fatal(err)
	}
	return r.ID
}

func (p *pushed) say(run, answer string) {
	p.t.Helper()
	if _, err := p.store.AnswerGate(run, GateAnswer{Method: MethodCommand, Answer: answer, Comment: "the old one is gone"}); err != nil {
		p.t.Fatal(err)
	}
}

// Point 4 of the plan.
func TestNoCallGoesOutASecondTimeBeforeAPersonAllowsIt(t *testing.T) {
	for _, from := range []string{"write", "push"} {
		p := newPushed(t)
		id := p.goOn(GoOn{Step: from})
		p.drain()
		p.expect(id, Waiting, "push")
		if slices.Contains(p.runner.launched, "push") || p.service.calls() != 2 {
			t.Fatalf("from %s: launched %v, and the service got %d calls", from, p.runner.launched, p.service.calls())
		}
		gates, err := p.store.WaitingGates()
		if err != nil || len(gates) != 1 {
			t.Fatal(gates, err)
		}
		if g := gates[0]; !slices.Equal(g.Step.Answers, []string{"allow", "abandon"}) || g.Step.GateKindOf() != GateChoice ||
			!strings.Contains(g.Text, "POST on /shop/"+id+", through the connection service") || strings.Contains(g.Text, "GET") {
			t.Fatalf("the person reads %+v", g)
		}

		// Each step is a question of its own, and no launch counts twice.
		p.say(id, AnswerAllow)
		p.drain()
		p.expect(id, Waiting, "tell")
		if p.service.calls() != 3 {
			t.Fatalf("after the first yes the service got %d calls", p.service.calls())
		}
		p.say(id, AnswerAllow)
		p.drain()
		p.expect(id, Delivered, "tell")
		if p.service.calls() != 4 {
			t.Fatalf("after both the service got %d calls", p.service.calls())
		}
		visits, err := p.store.Visits(id)
		if err != nil || len(visits) != 3 || visits[1].Number != 1 {
			t.Fatalf("got the visits %+v, %v", visits, err)
		}
		// A yes holds for its run alone.
		third := p.goOn(GoOn{Run: id, Step: "tell"})
		p.drain()
		p.expect(third, Waiting, "tell")
	}
}

func TestAPersonCanEndARunThatWaitsBeforeAStep(t *testing.T) {
	p := newPushed(t)
	id := p.goOn(GoOn{Step: "push"})
	p.drain()
	p.say(id, AnswerAbandon)
	p.drain()
	p.expect(id, Abandoned, "push")
	if p.service.calls() != 2 {
		t.Fatalf("the service got %d calls", p.service.calls())
	}
	// Such a run can go on in its turn, from the step that never started.
	again := p.goOn(GoOn{Run: id, Step: "push"})
	p.drain()
	p.expect(again, Waiting, "push")
}

func TestOnlyTheTwoAnswersAreTaken(t *testing.T) {
	p := newPushed(t)
	id := p.goOn(GoOn{Step: "push"})
	p.drain()
	for _, a := range []GateAnswer{
		{Method: MethodCommand, Answer: "done"},
		{Method: MethodAnnotate, Answer: AnswerAllow},
		{Method: MethodCommand, Answer: AnswerAllow, Rows: []FeedbackRow{{}}},
	} {
		if _, err := p.store.AnswerGate(id, a); !errors.Is(err, ErrAnswerRefused) {
			t.Errorf("%+v: got %v", a, err)
		}
	}
	p.expect(id, Waiting, "push")
}

// The kernel is killed at each write between the start of the run and the end
// of the first step that calls out.
func TestTheQuestionSurvivesAKill(t *testing.T) {
	p := newPushed(t)
	id := p.goOn(GoOn{Step: "push"})
	run, ok, err := p.store.NextReady()
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	p.reopen()
	if err := p.store.Hold(run); err != nil {
		t.Fatal(err)
	}
	p.reopen()
	p.drain()
	p.expect(id, Waiting, "push")
	p.say(id, AnswerAllow)
	p.reopen()
	p.drain()
	p.expect(id, Waiting, "tell")
	if p.service.calls() != 3 {
		t.Fatalf("the service got %d calls", p.service.calls())
	}
}

// A launch that broke off may have pushed already, so its next one is a
// question again. The first one of the run is asked for in any case.
func TestALaunchThatBrokeOffAfterItsCallIsAskedForAgain(t *testing.T) {
	for name, breakOff := range map[string]func(p *pushed){
		"the launch fails": func(p *pushed) {
			p.runner.broken = map[string]int{"push": 1}
			p.drain()
		},
		"the kernel is killed": func(p *pushed) {
			p.kernel.Store = &killedStore{SQLite: p.store, at: 3}
			if err := p.kernel.Serve(context.Background(), 0, true); !errors.Is(err, errKilled) {
				t.Fatalf("got %v", err)
			}
			p.reopen()
			p.drain()
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPushed(t)
			id := p.goOn(GoOn{Step: "push"})
			p.drain()
			p.say(id, AnswerAllow)
			breakOff(p)
			p.expect(id, Waiting, "push")
			if p.service.calls() != 3 {
				t.Fatalf("the service got %d calls, want the one of the launch that broke off", p.service.calls())
			}
			p.say(id, AnswerAllow)
			p.drain()
			p.expect(id, Waiting, "tell")
			if p.service.calls() != 4 {
				t.Fatalf("after the second yes the service got %d calls", p.service.calls())
			}
		})
	}
}

// A yes gives a step that fails no launch more than it has in any run.
func TestAYesGivesNoFurtherLaunch(t *testing.T) {
	p := newPushed(t)
	p.runner.broken = map[string]int{"push": 9}
	id := p.goOn(GoOn{Step: "push"})
	for range MaxLaunches {
		p.drain()
		p.expect(id, Waiting, "push")
		p.say(id, AnswerAllow)
	}
	p.drain()
	p.expect(id, Abandoned, "push")
	if len(p.runner.launched) != MaxLaunches {
		t.Fatalf("launched %v", p.runner.launched)
	}
}

// Loom cannot see what a step does with a key that it holds itself.
func TestAStepThatHoldsAKeyIsHeld(t *testing.T) {
	p := newPushed(t)
	p.wf.Topology.Steps = slices.Clone(p.wf.Topology.Steps)
	p.wf.Topology.Steps[0].Secrets = map[string]string{"search": "BRAVE_API_KEY"}
	first := NewRun(NewRunID(), p.wf.Dir, "", p.wf.Topology, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	if err := p.store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	p.drain()
	p.expect(first.ID, Delivered, "tell") // a first run asks nothing

	p.runner.launched, p.runner.broken = nil, map[string]int{"write": 1}
	id := p.goOn(GoOn{Run: first.ID, Step: "write"})
	for range 2 { // before the first launch, and after the one that broke off
		p.drain()
		p.expect(id, Waiting, "write")
		gates, err := p.store.WaitingGates()
		if err != nil || len(gates) != 1 || !strings.Contains(gates[0].Text, "BRAVE_API_KEY") {
			t.Fatalf("the person reads %+v, %v", gates, err)
		}
		p.say(id, AnswerAllow)
	}
	p.drain()
	p.expect(id, Waiting, "push")
	if !slices.Equal(p.runner.launched, []string{"write", "write"}) {
		t.Fatalf("launched %v", p.runner.launched)
	}
}

// A yes for a workflow in a step holds for the steps inside it, until a launch
// of one of them breaks off after its call.
func TestAStepInsideIsAskedForAgainWhenItsLaunchBrokeOff(t *testing.T) {
	p := newPushed(t)
	outer := Topology{Schema: SchemaV1, Name: "outer", Entry: "in", Steps: []Step{{ID: "in", Kind: KindWorkflow, Workflow: "shop",
		Inputs: map[string]Binding{"question": {Take: Take{Input: "question"}}},
		Inner:  &InnerWorkflow{Topology: p.wf.Topology, Dir: p.wf.Dir}, On: map[string]string{"done": TerminalDeliver}}}}
	p.wf = LoadedWorkflow{Topology: outer, Dir: p.wf.Dir}
	first := NewRun(NewRunID(), p.wf.Dir, "", outer, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	if err := p.store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	p.drain()
	p.expect(first.ID, Delivered, "in")

	calls := p.service.calls()
	id := p.goOn(GoOn{Run: first.ID, Step: "in"})
	p.drain()
	p.expect(id, Waiting, "in")
	// The inner run does not exist yet, so nobody can name its address.
	gates, err := p.store.WaitingGates()
	if err != nil || len(gates) != 1 || strings.Contains(gates[0].Text, id) || !strings.Contains(gates[0].Text, "/shop/{run} ({run} is the id of each run that the step starts)") {
		t.Fatalf("the person reads %+v, %v", gates, err)
	}
	p.say(id, AnswerAllow)
	p.runner.broken = map[string]int{"push": 1}
	p.drain()
	gates, err = p.store.WaitingGates()
	if err != nil || len(gates) != 1 || gates[0].Run == id || p.get(gates[0].Run).State != "push" {
		t.Fatalf("got the gates %+v, %v", gates, err)
	}
	if got := p.service.calls() - calls; got != 1 {
		t.Fatalf("the service got %d calls", got)
	}
	p.say(gates[0].Run, AnswerAllow)
	p.drain()
	p.expect(id, Delivered, "in")
	if got := p.service.calls() - calls; got != 3 {
		t.Fatalf("the service got %d calls", got)
	}
}

// One yes holds for each visit of the step in the run.
func TestALaterVisitIsNotAskedForAgain(t *testing.T) {
	push := Step{ID: "push", Grants: []Grant{{Connection: "a", Acts: []string{"push"}, On: []string{"o/r"}}}, Secrets: map[string]string{"k": "K"}}
	e := func(event string) Entry { return Entry{Event: event, Step: "push"} }
	r := Run{From: &From{}, repeats: true, own: []Entry{e(EventAllow), e(EventStepStart), e(EventStepEnd)}}
	if r.held(push) {
		t.Error("a visit after one that ended is held")
	}
	r.own = append(r.own, e(EventStepStart))
	if !r.held(push) {
		t.Error("a visit whose launch broke off is not held")
	}
}

// question returns what a person reads at the one run that waits.
func (p *pushed) question() string {
	p.t.Helper()
	gates, err := p.store.WaitingGates()
	if err != nil || len(gates) != 1 {
		p.t.Fatalf("got the gates %+v, %v", gates, err)
	}
	return gates[0].Text
}

// The grants of a workflow step are the most that the steps inside it may
// have. No call is made with them, so the question names those of the steps
// inside, each of them once.
func TestTheGrantsOfAWorkflowStepAreNoCallOfItsOwn(t *testing.T) {
	p := newPushed(t)
	inner := p.wf.Topology
	outer := Topology{Schema: SchemaV1, Name: "outer", Entry: "in", Steps: []Step{{ID: "in", Kind: KindWorkflow, Workflow: "shop",
		Inputs: map[string]Binding{"question": {Take: Take{Input: "question"}}}, Grants: inner.Steps[1].Grants,
		Inner: &InnerWorkflow{Topology: inner, Dir: p.wf.Dir}, On: map[string]string{"done": TerminalDeliver}}}}
	if err := outer.checkInside(outer.Steps[0]); err != nil {
		t.Fatal(err)
	}
	p.wf.Topology = outer
	first := NewRun(NewRunID(), p.wf.Dir, "", outer, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	if err := p.store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	p.drain()
	p.expect(first.ID, Delivered, "in")
	id := p.goOn(GoOn{Run: first.ID, Step: "in"})
	p.drain()
	p.expect(id, Waiting, "in")
	if text := p.question(); strings.Contains(text, id) || strings.Count(text, "POST on /shop/{run} (") != 1 {
		t.Fatalf("the person reads %s", text)
	}
}

// A step with a key can send it to each host that it may read from, so the
// person reads these too, with the value of a memory in place of its name.
func TestTheQuestionNamesTheHostsOfAStepWithAKey(t *testing.T) {
	p := newPushed(t)
	digest, err := p.store.Artifacts.Put([]byte(`{"hosts": ["docs.example.org"]}`))
	if err != nil {
		t.Fatal(err)
	}
	top := p.wf.Topology
	top.Memory = map[string]MemoryDecl{"repo": {}}
	top.Steps = slices.Clone(top.Steps[:2])
	s := &top.Steps[0]
	s.Takes = append(slices.Clone(s.Takes), Take{Memory: "repo"})
	s.Secrets = map[string]string{"search": "BRAVE_API_KEY"}
	s.Grants = []Grant{{Hosts: []string{"{memory:repo/hosts}", "api.example.org"}}}
	top.Steps[1].On = map[string]string{"done": TerminalDeliver}
	outer := Topology{Schema: SchemaV1, Name: "outer", Entry: "write", Memory: map[string]MemoryDecl{"mine": {}}, Steps: []Step{{ID: "write", Kind: KindWorkflow, Workflow: "shop",
		Inputs: map[string]Binding{"question": {Take: Take{Input: "question"}}}, Memory: map[string]string{"repo": "mine"},
		Inner: &InnerWorkflow{Topology: top, Dir: p.wf.Dir}, On: map[string]string{"done": TerminalDeliver}}}}
	p.kernel.Runner = &grantsRunner{}
	for memory, w := range map[string]Topology{"repo": top, "mine": outer} {
		p.wf.Topology = w
		first := NewRun(NewRunID(), p.wf.Dir, "", w, []byte(`{"question": "why?", "today": "2027-01-31"}`))
		first.Memory = map[string]BoundMemory{memory: {Artifact: "shop", Revision: 1, Digest: digest}}
		if err := p.store.CreateRun(first); err != nil {
			t.Fatal(err)
		}
		p.drain()
		p.expect(first.ID, Delivered, w.Steps[len(w.Steps)-1].ID)
		id := p.goOn(GoOn{Run: first.ID, Step: "write"})
		p.drain()
		p.expect(id, Waiting, "write")
		if text := p.question(); !strings.Contains(text, "it holds BRAVE_API_KEY itself and may reach api.example.org, docs.example.org") {
			t.Fatalf("%s: the person reads %s", w.Name, text)
		}
		p.say(id, AnswerAbandon)
	}
	// A memory that lists no host.
	if digest, err = p.store.Artifacts.Put([]byte(`{"hosts": []}`)); err != nil {
		t.Fatal(err)
	}
	s.Grants = s.Grants[:1:1]
	s.Grants[0].Hosts = []string{"{memory:repo/hosts}"}
	p.wf.Topology = top
	first := NewRun(NewRunID(), p.wf.Dir, "", top, []byte(`{"question": "why?", "today": "2027-01-31"}`))
	first.Memory = map[string]BoundMemory{"repo": {Artifact: "shop", Revision: 2, Digest: digest}}
	if err := p.store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	p.drain()
	p.goOn(GoOn{Run: first.ID, Step: "write"})
	p.drain()
	if text := p.question(); !strings.Contains(text, "it holds BRAVE_API_KEY itself.") {
		t.Fatalf("the person reads %s", text)
	}
}

func (p *pushed) reopen() {
	p.open()
	p.serve(serviceConnection(p.service.URL, ""))
}

func TestWhichActsChangeSomething(t *testing.T) {
	for act, want := range map[string]bool{"GET": true, "read": true, "POST": false, "DELETE": false, "push": false, "comment": false, "merge": false, "unheard-of": false} {
		if got := readsOnly(act); got != want {
			t.Errorf("%s only reads: %v", act, got)
		}
	}
	for _, act := range slices.Concat(httpActs, githubActs) {
		if readsOnly(act) != (act == "GET" || act == "read") {
			t.Errorf("%s only reads: %v", act, readsOnly(act))
		}
	}
	reader := Step{Grants: []Grant{{Connection: "a", Acts: []string{"GET"}, On: []string{"*"}}, {Hosts: []string{"*"}}}}
	if got := reader.changesOutside(); len(got) != 0 {
		t.Errorf("a step that only reads changes %v", got)
	}
	inside := Step{Kind: KindWorkflow, Inner: &InnerWorkflow{Topology: Topology{Steps: []Step{reader, {Grants: []Grant{{Connection: "a", Acts: []string{"GET", "push"}, On: []string{"o/r"}}}}}}}}
	if got := inside.changesOutside(); len(got) != 1 || !slices.Equal(got[0].Acts, []string{"push"}) {
		t.Errorf("a workflow with a step that pushes changes %v", got)
	}
}

// A run that a person starts is never held.
func TestAFirstRunIsNotHeld(t *testing.T) {
	if (Run{}).held(Step{Grants: []Grant{{Connection: "a", Acts: []string{"push"}, On: []string{"o/r"}}}}) {
		t.Fatal("a first run waits before a push")
	}
}

// A person who is asked reads which thing the step would change, also when a
// memory names it, for a step and for one inside a workflow step.
func TestTheQuestionNamesTheValueOfAMemory(t *testing.T) {
	p := newPushed(t)
	digest, err := p.store.Artifacts.Put([]byte(`{"name": "shop"}`))
	if err != nil {
		t.Fatal(err)
	}
	top := p.wf.Topology
	top.Memory = map[string]MemoryDecl{"repo": {}}
	top.Steps = slices.Clone(top.Steps[:2])
	push := &top.Steps[1]
	push.Takes = append(slices.Clone(push.Takes), Take{Memory: "repo"})
	push.Grants = []Grant{{Connection: "service", Acts: []string{"POST"}, On: []string{"/{memory:repo/name}/{run}"}}}
	push.On = map[string]string{"done": TerminalDeliver}
	outer := Topology{Schema: SchemaV1, Name: "outer", Entry: "push", Memory: map[string]MemoryDecl{"mine": {}}, Steps: []Step{{ID: "push", Kind: KindWorkflow, Workflow: "shop",
		Inputs: map[string]Binding{"question": {Take: Take{Input: "question"}}}, Memory: map[string]string{"repo": "mine"},
		Inner: &InnerWorkflow{Topology: top, Dir: p.wf.Dir}, On: map[string]string{"done": TerminalDeliver}}}}
	for memory, w := range map[string]Topology{"repo": top, "mine": outer} {
		p.wf.Topology = w
		first := NewRun(NewRunID(), p.wf.Dir, "", w, []byte(`{"question": "why?", "today": "2027-01-31"}`))
		first.Memory = map[string]BoundMemory{memory: {Artifact: "shop", Revision: 1, Digest: digest}}
		if err := p.store.CreateRun(first); err != nil {
			t.Fatal(err)
		}
		p.drain()
		p.expect(first.ID, Delivered, "push")
		id := p.goOn(GoOn{Run: first.ID, Step: "push"})
		p.drain()
		p.expect(id, Waiting, "push")
		gates, err := p.store.WaitingGates()
		if err != nil || len(gates) != 1 || !strings.Contains(gates[0].Text, "POST on /shop/") || strings.Contains(gates[0].Text, "{memory") {
			t.Fatalf("%s: the person reads %+v, %v", w.Name, gates, err)
		}
		p.say(id, AnswerAllow)
		p.drain()
		p.expect(id, Delivered, "push")
	}
}
