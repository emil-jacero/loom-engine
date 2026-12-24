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
