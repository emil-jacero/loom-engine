package view_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The document of a run that goes on names the run from which it does, the
// visits that it took over, and what was changed. The number of a visit counts
// on, and the replay stands where the kernel stood.
func TestTheDocumentOfARunThatGoesOn(t *testing.T) {
	store := emptyStore(t)
	wf, err := kernel.LoadWorkflow(filepath.Join(repoWorkflows, "stub-list"))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, json.RawMessage(`{"question":"a\nb"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	serveOnce(t, store)
	if _, err := store.Abandon(r.ID, kernel.ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	first := r.State
	next, err := store.GoOnFrom(kernel.GoOn{Run: r.ID, Step: first, Inputs: map[string]string{"question": "c"}}, wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateRun(next); err != nil {
		t.Fatal(err)
	}
	h := view.Server{Store: store, Workflows: repoWorkflows}.Handler()
	d := getDoc(t, h, "/api/runs/"+next.ID)
	want := &view.GoesOnFrom{Run: r.ID, Step: first, Visit: 1}
	if !reflect.DeepEqual(d.Run.GoesOnFrom, want) || !slices.Equal(d.Run.Changed, []string{"input/question"}) || len(d.Taken) != 0 {
		t.Errorf("the run goes on from %+v with %v changed and %v taken", d.Run.GoesOnFrom, d.Run.Changed, d.Taken)
	}
	serveOnce(t, store)
	d = getDoc(t, h, "/api/runs/"+next.ID)
	if len(d.Steps) == 0 || d.Steps[0].Visit != 1 || len(d.Steps[0].Inner) != 1 {
		t.Errorf("the steps are %+v, want one visit with the one inner run of the new question", d.Steps)
	}
	if old := getDoc(t, h, "/api/runs/"+r.ID); old.Run.GoesOnFrom != nil || len(old.Steps[0].Inner) != 2 {
		t.Errorf("the old run shows %+v", old.Run)
	}
}

// planner does the steps of workflows/stub.
type planner struct{ kernel.Runner }

func (planner) Launch(_ context.Context, _ string, s kernel.Step, _ []byte, _ kernel.Folders) ([]byte, error) {
	return []byte(map[string]string{
		"scope":    `{"outcome": "done", "output": {"angles": []}, "artifacts": [{"name": "plan.md", "media_type": "text/markdown", "content": "# P", "why": "."}]}`,
		"research": `{"outcome": "done", "output": {"findings": []}}`,
		"write":    `{"outcome": "done", "output": {"title": "T"}}`,
	}[s.ID]), nil
}

func TestTheVisitsThatARunTookOver(t *testing.T) {
	store := emptyStore(t)
	wf, err := kernel.LoadWorkflow(filepath.Join(repoWorkflows, "stub"))
	if err != nil {
		t.Fatal(err)
	}
	k := kernel.Kernel{Store: store, Runner: planner{}, Artifacts: store.Artifacts}
	do := func(run, answer string) {
		t.Helper()
		if err := k.Serve(context.Background(), 0, true); err != nil {
			t.Fatal(err)
		}
		if answer == "" {
			return
		}
		if _, err := store.AnswerGate(run, kernel.GateAnswer{Method: kernel.MethodCommand, Answer: answer}); err != nil {
			t.Fatal(err)
		}
	}
	old := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, json.RawMessage(`{"question":"why?"}`))
	if err := store.CreateRun(old); err != nil {
		t.Fatal(err)
	}
	do(old.ID, "revise")
	do(old.ID, "approve")
	do(old.ID, "")
	next, err := store.GoOnFrom(kernel.GoOn{Run: old.ID, Step: "plan"}, wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateRun(next); err != nil {
		t.Fatal(err)
	}
	h := view.Server{Store: store, Workflows: repoWorkflows}.Handler()
	d := getDoc(t, h, "/api/runs/"+next.ID)
	want := []view.Taken{{"scope", "agent", 1, old.ID, "done"}, {"plan", "gate", 1, old.ID, "revise"}, {"scope", "agent", 2, old.ID, "done"}}
	if !reflect.DeepEqual(d.Taken, want) {
		t.Errorf("taken is %+v, want %+v", d.Taken, want)
	}
	if len(d.Steps) != 1 || d.Steps[0].ID != "plan" || d.Steps[0].Visit != 2 || d.Steps[0].Status != "waiting" {
		t.Errorf("the steps are %+v, want the gate that waits, visit 2", d.Steps)
	}
	// The plan that the gate shows was made by the old run.
	if status, raw := fetch(t, h, "/api/runs/"+next.ID+"/artifacts/plan.md"); status != 200 || string(raw) != "# P" {
		t.Errorf("the plan: %d %s", status, raw)
	}
	do(next.ID, "revise")
	do(next.ID, "approve")
	do(next.ID, "")

	// The replay stands where the run stood after each entry.
	run, _, err := store.Get(next.ID)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := store.Journal(next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := view.Fold(run, entries).Run; got.Status != string(run.Status) || got.State != run.State {
		t.Errorf("the replay ends %s at %s, and the run is %s at %s", got.Status, got.State, run.Status, run.State)
	}
	if got := view.Fold(run, entries[:1]).Run; got.Status != "waiting" || got.State != "plan" {
		t.Errorf("the replay begins %s at %s, want waiting at plan", got.Status, got.State)
	}
}

// A run that waits before a step which may change something outside shows that
// as a waiting gate, and the page answers it as any other.
func TestTheDocumentOfARunThatWaitsBeforeAStep(t *testing.T) {
	store := emptyStore(t)
	module := filepath.Join(repoWorkflows, "stub", "modules", "write")
	top := kernel.Topology{Schema: kernel.SchemaV1, Name: "shop", Entry: "write", Steps: []kernel.Step{{ID: "write", Kind: kernel.KindAgent, Module: module,
		Takes: []kernel.Take{}, Gives: []kernel.Give{{Name: "title", MediaType: "application/json"}}, On: map[string]string{"done": kernel.TerminalDeliver},
		Grants: []kernel.Grant{{Connection: "git", Acts: []string{"read", "push"}, On: []string{"o/shop#loom/{run}"}}}}}}
	wf := kernel.LoadedWorkflow{Topology: top, Dir: t.TempDir()}
	k := kernel.Kernel{Store: store, Runner: planner{}, Artifacts: store.Artifacts}
	serve := func() {
		t.Helper()
		if err := k.Serve(context.Background(), 0, true); err != nil {
			t.Fatal(err)
		}
	}
	first := kernel.NewRun(kernel.NewRunID(), wf.Dir, "", top, json.RawMessage(`{"question":"?"}`))
	if err := store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	serve()
	next, err := store.GoOnFrom(kernel.GoOn{Run: first.ID, Step: "write"}, wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateRun(next); err != nil {
		t.Fatal(err)
	}
	serve()

	h := view.Server{Store: store, Workflows: repoWorkflows}.Handler()
	d := getDoc(t, h, "/api/runs/"+next.ID)
	if d.Run.Status != string(kernel.Waiting) || d.Run.State != "write" || len(d.Steps) != 1 {
		t.Fatalf("the run shows %+v with %+v", d.Run, d.Steps)
	}
	s := d.Steps[0]
	if s.Kind != kernel.KindGate || s.Visit != 1 || !slices.Equal(s.Answers, []string{"allow", "abandon"}) || !strings.Contains(s.Text, "push on o/shop#loom/"+next.ID) {
		t.Errorf("the gate shows %+v", s)
	}
	if _, err := store.AnswerGate(next.ID, kernel.GateAnswer{Method: kernel.MethodViewer, Answer: "allow", Comment: "I looked"}); err != nil {
		t.Fatal(err)
	}
	if d = getDoc(t, h, "/api/runs/"+next.ID); d.Run.Status != string(kernel.Ready) || len(d.Steps) != 0 || !saidYes(d.Asked) {
		t.Errorf("after the yes the run shows %+v with %+v", d.Run, d.Steps)
	}
	serve()
	if d = getDoc(t, h, "/api/runs/"+next.ID); d.Run.Status != string(kernel.Delivered) || len(d.Steps) != 1 || d.Steps[0].Visit != 1 || d.Asked != nil || !saidYes(d.Steps[0].Launches[0].Asked) {
		t.Errorf("at the end the run shows %+v with %+v", d.Run, d.Steps)
	}

	// A run that ended at the question shows that nobody allowed it.
	if next, err = store.GoOnFrom(kernel.GoOn{Run: first.ID, Step: "write"}, wf); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateRun(next); err != nil {
		t.Fatal(err)
	}
	serve()
	if _, err := store.AnswerGate(next.ID, kernel.GateAnswer{Method: kernel.MethodViewer, Answer: "abandon"}); err != nil {
		t.Fatal(err)
	}
	if d = getDoc(t, h, "/api/runs/"+next.ID); d.Run.Status != string(kernel.Abandoned) || d.Run.State != "write" || d.Asked == nil || d.Asked.Step != "write" || d.Asked.Answer != "" {
		t.Errorf("the run that ended at the question shows %+v with %+v", d.Run, d.Asked)
	}
}

func saidYes(a *view.Asked) bool {
	return a != nil && a.Step == "write" && a.Answer == "allow" && a.Method == kernel.MethodViewer && a.Comment == "I looked"
}

// failsOnce breaks its first launch off, after which planner goes on.
type failsOnce struct {
	planner
	broke bool
}

func (f *failsOnce) Launch(ctx context.Context, run string, s kernel.Step, raw []byte, folders kernel.Folders) ([]byte, error) {
	if !f.broke {
		f.broke = true
		return nil, errors.New("the launch broke off")
	}
	return f.planner.Launch(ctx, run, s, raw, folders)
}

// The wait after a launch that broke off is a waiting gate in the same visit,
// beside the launch that shows why.
func TestTheDocumentOfARunThatWaitsAfterABrokenLaunch(t *testing.T) {
	store := emptyStore(t)
	top := kernel.Topology{Schema: kernel.SchemaV1, Name: "shop", Entry: "write", Steps: []kernel.Step{{ID: "write", Kind: kernel.KindAgent,
		Module: filepath.Join(repoWorkflows, "stub", "modules", "write"), Secrets: map[string]string{"key": "SHOP_KEY"},
		Takes: []kernel.Take{}, Gives: []kernel.Give{{Name: "title", MediaType: "application/json"}}, On: map[string]string{"done": kernel.TerminalDeliver}}}}
	wf := kernel.LoadedWorkflow{Topology: top, Dir: t.TempDir()}
	run := kernel.NewRun(kernel.NewRunID(), wf.Dir, "", top, json.RawMessage(`{"question":"?"}`))
	serve := func(runner kernel.Runner) {
		t.Helper()
		k := kernel.Kernel{Store: store, Runner: runner, Artifacts: store.Artifacts}
		if err := k.Serve(context.Background(), 0, true); err != nil {
			t.Fatal(err)
		}
	}
	create := func() {
		t.Helper()
		if err := store.CreateRun(run); err != nil {
			t.Fatal(err)
		}
	}
	create()
	serve(planner{})
	var err error
	if run, err = store.GoOnFrom(kernel.GoOn{Run: run.ID, Step: "write"}, wf); err != nil {
		t.Fatal(err)
	}
	create()
	allow := func() {
		t.Helper()
		if _, err := store.AnswerGate(run.ID, kernel.GateAnswer{Method: kernel.MethodViewer, Answer: "allow"}); err != nil {
			t.Fatal(err)
		}
	}
	h := view.Server{Store: store, Workflows: repoWorkflows}.Handler()
	serve(planner{})
	allow()
	serve(&failsOnce{})
	d := getDoc(t, h, "/api/runs/"+run.ID)
	if d.Run.Status != string(kernel.Waiting) || len(d.Steps) != 2 {
		t.Fatalf("the run shows %+v with %+v", d.Run, d.Steps)
	}
	if s := d.Steps[1]; s.Kind != kernel.KindGate || s.Visit != 1 || !strings.Contains(s.Text, "SHOP_KEY") {
		t.Errorf("the gate shows %+v", s)
	}
	allow()
	serve(planner{})
	if d = getDoc(t, h, "/api/runs/"+run.ID); d.Run.Status != string(kernel.Delivered) || len(d.Steps) != 1 || len(d.Steps[0].Launches) != 2 {
		t.Errorf("at the end the run shows %+v with %+v", d.Run, d.Steps)
	}
}
