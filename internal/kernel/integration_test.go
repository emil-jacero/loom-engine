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

// These tests call a real `dagger api call` on the stub module. They need a
// local Dagger engine: go test -tags integration ./...

func stubModule(t *testing.T) string {
	t.Helper()
	module, err := filepath.Abs("../../modules/stub")
	if err != nil {
		t.Fatal(err)
	}
	return module
}

func TestDaggerRunsTheStubToDelivered(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	runner, module := Dagger{}, stubModule(t)

	top, digest, err := runner.Workflow(ctx, module)
	if err != nil {
		t.Fatal(err)
	}
	if top.Name != "deep-research" || len(top.Steps) != 4 || len(digest) != 64 {
		t.Fatalf("got %q with %d steps and digest %q", top.Name, len(top.Steps), digest)
	}

	dir := t.TempDir()
	store, err := OpenSQLite(filepath.Join(dir, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	k := &Kernel{Store: store, Runner: runner, Artifacts: Artifacts{Dir: filepath.Join(dir, "artifacts")}, Timeout: 2 * time.Minute}

	r := NewRun(NewRunID(), module, digest, top, []byte(`{"question": "Why is the sky blue?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}
	if err := store.Answer(r.ID, "revise", "narrower"); err != nil {
		t.Fatal(err)
	}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}
	if err := store.Answer(r.ID, "approve", ""); err != nil {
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

// A function that does not exist is a failed launch, with Dagger's own error.
func TestDaggerReportsAFailedCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err := Dagger{}.Launch(ctx, stubModule(t), Step{Function: "no-such-function"}, []byte(`{}`), "")
	if err == nil {
		t.Fatal("a call to a missing function returned no error")
	}
}

// probe launches the stub's probe function, which asks the model one
// question. The model is a stand-in, and the engine reaches it only through
// the proxy on the Docker bridge.
func probe(t *testing.T, builtin []string, replies ...standInReply) (*modelStandIn, Envelope, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t, replies...)
	proxy, err := StartModelProxy("", model.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	step := Step{Function: "probe", BuiltinTools: builtin}
	out, err := Dagger{Proxy: proxy}.Launch(ctx, stubModule(t), step, []byte(`{"input": {"question": "hi"}}`), "")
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
