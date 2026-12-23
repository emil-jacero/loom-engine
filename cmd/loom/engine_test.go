package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Point 7 of the plan: a run on the open engine says so, and it still does
// when a later launch ran on the closed one.
func TestARunSaysThatItsNetworkWasNotClosed(t *testing.T) {
	root := fakeWorkflowsEnv(t)
	research := filepath.Join(root, "research")
	writeFakeWorkflow(t, research, researchTopology, fakeModules{"scope": {"run.json": plan(firstPlan, firstWhy)}, "write": {}})
	id := atGate(t, research, "why is the sky blue?")
	if got := loom(t, "status", id); !strings.Contains(got, "\nnetwork   open: the network was not closed") {
		t.Fatalf("loom status does not say that the network was open:\n%s", got)
	}

	store, err := kernel.OpenSQLite(filepath.Join(env("LOOM_HOME", ""), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	closed := kernel.EngineUse{Network: kernel.NetworkClosed, Engine: "container://loom-engine"}
	for range 2 { // the same engine again is no news
		if err := store.EngineUsed(id, "write", closed); err != nil {
			t.Fatal(err)
		}
	}
	got := loom(t, "status", id)
	if !strings.Contains(got, "\nnetwork   open: the network was not closed") {
		t.Errorf("a later closed launch hides the open one:\n%s", got)
	}
	if n := strings.Count(got, "loom.engine"); n != 2 {
		t.Errorf("the journal has %d entries of an engine, want 2:\n%s", n, got)
	}
}

func TestTheChoiceOfTheEngineIsChecked(t *testing.T) {
	for name, value := range map[string]string{"LOOM_ENGINE": "ajar", "LOOM_ENGINE_NAME": "Two Words", "LOOM_ENGINE_HOSTS": "https://quay.io"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("LOOM_ENGINE", "closed")
			t.Setenv(name, value)
			if _, err := newRunner(nil); err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), value) {
				t.Errorf("got %v", err)
			}
		})
	}
	t.Setenv("LOOM_ENGINE", "closed")
	t.Setenv("LOOM_ENGINE_HOSTS", " quay.io, registry.example.org ")
	runner, err := newRunner(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(runner.Closed.MoreHosts, " "); got != "quay.io registry.example.org" {
		t.Errorf("the hosts are %q", got)
	}
}

// It holds for a page as for a step: openPage and startProxy both call this.
func TestThePersonHearsOfAnUnexpectedNetwork(t *testing.T) {
	for _, c := range []struct{ engine, dagger, want string }{
		{"open", "", "is not closed"},
		{"closed", "container://mine", "DAGGER_ENGINE is container://mine, and Loom does not use it"},
		{"closed", "", ""},
	} {
		t.Setenv("LOOM_ENGINE", c.engine)
		t.Setenv("DAGGER_ENGINE", c.dagger)
		runner, err := newRunner(nil)
		if err != nil {
			t.Fatal(err)
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		before := os.Stderr
		os.Stderr, engineSaid = w, sync.Once{}
		sayEngine(runner)
		sayEngine(runner)
		os.Stderr, engineSaid = before, sync.Once{}
		w.Close()
		said, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(said), "\n") != min(1, len(c.want)) || !strings.Contains(string(said), c.want) {
			t.Errorf("LOOM_ENGINE=%s DAGGER_ENGINE=%s: said %q", c.engine, c.dagger, said)
		}
	}
}
