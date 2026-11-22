//go:build integration

package kernel

import (
	"context"
	"path/filepath"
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
	_, err := Dagger{}.Launch(ctx, stubModule(t), Step{Function: "no-such-function"}, []byte(`{}`))
	if err == nil {
		t.Fatal("a call to a missing function returned no error")
	}
}
