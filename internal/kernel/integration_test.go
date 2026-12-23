//go:build integration

package kernel

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// These tests call a real `dagger api call` on the workflow folder
// workflows/stub and on the test modules under test/modules. They need a
// local Dagger engine: go test -tags integration ./...

// repoPath returns the absolute path of a folder of the repo.
func repoPath(t *testing.T, rel string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("../..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// Scenario: workflows/stub passes loom check and delivers a run across three
// step modules. The kernel loads the folder as loom start does, and each of
// scope, research and write runs as its own Dagger module.
// Guard: the kernel runs workflows/stub today; the test moves off modules/stub.
func TestDaggerRunsTheStubToDelivered(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	runner := Dagger{}
	wf, err := LoadWorkflow(repoPath(t, "workflows/stub"))
	if err != nil {
		t.Fatal(err)
	}
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	if wf.Topology.Name != "deep-research" || len(wf.Topology.Steps) != 4 || len(wf.Digest) != 64 {
		t.Fatalf("got %q with %d steps and digest %q", wf.Topology.Name, len(wf.Topology.Steps), wf.Digest)
	}

	dir := t.TempDir()
	store, err := OpenSQLite(filepath.Join(dir, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	k := &Kernel{Store: store, Runner: runner, Artifacts: Artifacts{Dir: filepath.Join(dir, "artifacts")}, Timeout: 2 * time.Minute}

	r := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "Why is the sky blue?"}`))
	r.Modules = wf.Modules
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "revise", Comment: "narrower"}); err != nil {
		t.Fatal(err)
	}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "approve"}); err != nil {
		t.Fatal(err)
	}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}

	got, _, err := store.Get(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != Delivered {
		entries, _ := store.Journal(r.ID)
		for _, e := range entries {
			t.Logf("%d %s %s %s", e.Seq, e.Event, e.Step, e.Attrs)
		}
		t.Fatalf("the run is %s at %s, want delivered", got.Status, got.State)
	}
}

// A module with no function run is a failed launch, with Dagger's own
// error. The page module test/modules/stub-page has the function annotate
// and no function run.
// Guard: a failed call is a failed launch today.
func TestDaggerReportsAFailedCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	step := Step{ID: "page", Kind: KindAgent, Module: repoPath(t, "test/modules/stub-page")}
	_, err := Dagger{}.Launch(ctx, step.Module, step, []byte(`{}`), "")
	if err == nil {
		t.Fatal("a call to a missing function returned no error")
	}
}

// probe launches the function run of the test module test/modules/probe,
// which asks the model one question. The model is a stand-in, and the engine
// reaches it only through the proxy on the Docker bridge.
func probe(t *testing.T, builtin []string, replies ...standInReply) (*modelStandIn, Envelope, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t, replies...)
	proxy, err := StartModelProxy("", model.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	step := Step{ID: "probe", Kind: KindAgent, Module: repoPath(t, "test/modules/probe"), BuiltinTools: builtin}
	out, err := Dagger{Proxy: proxy}.Launch(ctx, step.Module, step, []byte(`{"input": {"question": "hi"}}`), "")
	if err != nil {
		return model, Envelope{}, err
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}
	return model, env, nil
}

func TestAStepsModelSeesNoneOfDaggersToolsByDefault(t *testing.T) {
	model, env, err := probe(t, nil, standInReply{Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(env.Output), `"reply": "hello"`) {
		t.Fatalf("the step got %s", env.Output)
	}
	got := model.request(t, 0)
	if names := got.tools(t); names != nil {
		t.Fatalf("the model saw the tools %v", names)
	}
	if got.Header.Get("X-Api-Key") != "a-key-for-the-stand-in" {
		t.Fatal("the model key did not reach the model API")
	}
}

func TestAStepCanUseTheToolsItsTopologyNames(t *testing.T) {
	model, env, err := probe(t, []string{"ListServices"}, standInReply{Tool: "ListServices"}, standInReply{Text: "done"})
	if err != nil {
		t.Fatal(err)
	}
	if names := model.request(t, 0).tools(t); !slices.Equal(names, []string{"ListServices"}) {
		t.Fatalf("the model saw the tools %v, want only ListServices", names)
	}
	// Dagger ran the tool and sent its result back in the second call.
	if out := string(env.Output); !strings.Contains(out, `"calls": ["ListServices"]`) || !strings.Contains(out, `"reply": "done"`) {
		t.Fatalf("the step got %s", out)
	}
	if second := string(model.request(t, 1).Body["messages"]); !strings.Contains(second, "tool_result") {
		t.Fatalf("the second call holds no tool result: %s", second)
	}
}

func TestACallToAHiddenToolFailsTheLaunch(t *testing.T) {
	// The model was not shown ListServices and calls it by name. Dagger
	// would run it, so the proxy must not let the call through.
	model, _, err := probe(t, nil, standInReply{Tool: "ListServices"})
	if err == nil || !strings.Contains(err.Error(), "the model called ListServices, which this step does not allow") {
		t.Fatalf("the launch gave the error %v", err)
	}
	t.Logf("Dagger made %d model calls before it gave up", model.count())
}
