//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"os/exec"
	"testing"
	"time"
)

// Point 4 of the plan, with a real step in its container and a real git: a
// run that pushed goes on from before the push, and nothing reaches the
// service until a person allows it.
func TestARunThatPushedGoesOnAndPushesOnlyWhenAllowed(t *testing.T) {
	t.Setenv("STANDIN_KEY", standInKey)
	service, repo := gitService(t)
	t.Setenv("LOOM_CONNECTIONS", writeConnections(t, serviceConnection(service.URL, `, "user": "x-access-token"`)))
	store := callStore(t)
	module := repoPath(t, "test/modules/outside")
	step := func(id, next, script string, grants ...Grant) Step {
		config, err := json.Marshal(map[string]any{"module_reads": "", "script": script, "dagger_api": false, "look_for": []string{"", ""}, "ask_for": []string{}})
		if err != nil {
			t.Fatal(err)
		}
		return Step{ID: id, Kind: KindAgent, Module: module, Config: config, Grants: grants, Takes: []Take{},
			Gives: []Give{{Name: "printed", MediaType: "application/json"}, {Name: "exit", MediaType: "application/json"}, {Name: "found", MediaType: "application/json"}},
			On:    map[string]string{"done": next}}
	}
	top := Topology{Schema: SchemaV1, Name: "toy", Entry: "write", Steps: []Step{
		step("write", "ship", "echo written"),
		step("ship", TerminalDeliver, `set -e
git clone -q "$LOOM_CONNECTION_SERVICE/shop.git" /work
cd /work
git config user.email a.step.of.loom && git config user.name step
git commit -q --allow-empty -m "a report"
git push -q origin HEAD:main && echo pushed
`, Grant{Connection: "service", Acts: []string{"GET", "POST"}, On: []string{"/shop.git/*"}})}}
	wf := LoadedWorkflow{Topology: top, Dir: module}
	first := NewRun(NewRunID(), wf.Dir, "", top, []byte(`{"question": "?"}`))
	if err := store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	k := &Kernel{Store: store, Runner: testRunner(t, "", store), Artifacts: store.Artifacts, Timeout: 4 * time.Minute}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	// serve works until there is nothing to do, and says how the run stands,
	// how many commits the repo has and how many calls the service got.
	serve := func(run string, status Status, commits string) int {
		t.Helper()
		if err := k.Serve(ctx, 0, true); err != nil {
			t.Fatal(err)
		}
		r, _, err := store.Get(run)
		if err != nil || r.Status != status {
			entries, _ := store.Journal(run)
			for _, e := range entries {
				t.Logf("%s %s %s %s", e.Event, e.Step, e.Attrs, e.Body)
			}
			t.Fatalf("the run is %s at %s, want %s (%v)", r.Status, r.State, status, err)
		}
		count, err := exec.Command("git", "-C", repo, "rev-list", "--count", "main").Output()
		if err != nil || string(count) != commits+"\n" {
			t.Fatalf("the repo has %q commits, want %s (%v)", count, commits, err)
		}
		t.Logf("%s: %s at %s; the repo has %s commits, and the service got %d calls", run, r.Status, r.State, commits, service.calls())
		return service.calls()
	}
	calls := serve(first.ID, Delivered, "1")

	next, err := store.GoOnFrom(GoOn{Run: first.ID, Step: "write"}, wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateRun(next); err != nil {
		t.Fatal(err)
	}
	if after := serve(next.ID, Waiting, "1"); after != calls {
		t.Fatalf("the service got %d calls before anybody allowed it", after-calls)
	}
	if _, err := store.AnswerGate(next.ID, GateAnswer{Method: MethodCommand, Answer: AnswerAllow}); err != nil {
		t.Fatal(err)
	}
	serve(next.ID, Delivered, "2")
}
