package main

import (
	"context"
	"io"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The test of the wiring of loom serve --poll into the watch of a launch
// (run-actions, slice S3, task 3.3): run() on a temp LOOM_HOME, with the
// stand-in for dagger hanging in the step scope of stub until loom serve
// kills it. The kernel loop tests prove the watch with Kernel.Poll set by
// hand; only a test through loom serve shows that --poll sets it.

// waitForStatus reads the run's status every 20ms until it is want, and
// returns how long that took, or fails the test after limit.
func waitForStatus(t *testing.T, id, want string, limit time.Duration) time.Duration {
	t.Helper()
	start := time.Now()
	for {
		got := recorded(t, id).Status
		if got == want {
			return time.Since(start)
		}
		if time.Since(start) > limit {
			var events []string
			for _, e := range recorded(t, id).Journal {
				events = append(events, e.Event)
			}
			t.Fatalf("the run is %s after %s, want %s\njournal: %v", got, limit, want, events)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestLoomServeCutsTheLaunchOfAStoppingRunWithinAboutItsPoll(t *testing.T) {
	// Scenario: A running step is cut
	// Fails when: loom serve --poll 200ms does not watch the run during its launch (as when --poll does not reach the watch of the kernel), so a run that loom abandon stopped with the reason wrong question does not end as abandoned within about one poll interval, or its loom.run.end entry is not exactly status abandoned, by cli and reason wrong question
	dir := stubEnv(t)
	writeTestFile(t, filepath.Join(dir, "modules", "scope", "run.hang"), "")
	id := startRun(t, "stub", "why is the sky blue?")

	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- run(ctx, []string{"serve", "--poll", "200ms"}, io.Discard) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-served:
		case <-time.After(10 * time.Second):
			t.Errorf("loom serve did not end within 10s of its cancel")
		}
	})

	waitForStatus(t, id, "running", 10*time.Second)
	loom(t, "abandon", id, "--reason", "wrong question")
	took := waitForStatus(t, id, "abandoned", 5*time.Second)
	if took > 2*time.Second {
		t.Errorf("the stopping run ended %s after the stop request, want within about one poll interval of 200ms", took)
	}

	want := map[string]any{"status": "abandoned", "by": "cli", "reason": "wrong question"}
	if got := oneEndAttrs(t, id); !reflect.DeepEqual(got, want) {
		t.Errorf("the loom.run.end entry has the attrs %v, want %v", got, want)
	}
}
