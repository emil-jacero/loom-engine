package main

import (
	"context"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// drivenTopology writes a draft, waits until a person or a program has looked
// at it, and writes the report.
const drivenTopology = `{
  "schema": "loom.workflow/v1", "name": "driven", "entry": "draft",
  "steps": {
    "draft": {"kind": "agent", "module": "./modules/draft", "takes": [{"input": "question"}],
      "gives": [{"name": "draft.md", "kind": "draft", "media_type": "text/markdown"}], "on": {"done": "look"}},
    "look": {"kind": "gate", "answers": ["approve", "stop"], "gate_kind": "review", "shows": ["draft.md"],
      "title": "Is the draft good?", "on": {"approve": "write", "stop": "abandon"}},
    "write": {"kind": "agent", "module": "./modules/write", "takes": [{"step": "draft", "name": "draft.md"}],
      "gives": [{"name": "report.md", "kind": "report", "media_type": "text/markdown"}], "on": {"done": "deliver"}}
  }
}`

func drivenEnv(t *testing.T) {
	t.Helper()
	gives := func(name, content string) map[string]string {
		return map[string]string{"run.json": `{"outcome": "done", "output": {}, "artifacts": [{"name": "` + name + `", "why": "The stand-in returns it.",
			"media_type": "text/markdown", "content": ` + jsonString(content) + `}]}`}
	}
	writeFakeWorkflow(t, filepath.Join(fakeWorkflowsEnv(t), "driven"), drivenTopology, fakeModules{
		"draft": gives("draft.md", "A made-up draft."), "write": gives("report.md", "A made-up report."),
	})
}

// startLoom runs a command of loom until the returned function stops it, as an
// interrupt does, and gives its error.
func startLoom(t *testing.T, args ...string) (*syncBuffer, func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	out, ended := &syncBuffer{}, make(chan error, 1)
	go func() { ended <- run(ctx, args, out) }()
	stopped := false
	stop := func() error {
		if stopped {
			return nil
		}
		stopped = true
		cancel()
		select {
		case err := <-ended:
			return err
		case <-time.After(10 * time.Second):
			t.Fatalf("loom %s did not end after the interrupt", args[0])
			return nil
		}
	}
	t.Cleanup(func() { stop() }) //nolint:errcheck // the test looks at the error that it needs
	return out, stop
}

func TestAProgramDrivesLoomUpFromTheStartToTheEnd(t *testing.T) {
	// Fails when: loom up does not run the steps, or does not serve the web
	// API beside them, or examples/drive.py no longer fits that API
	drivenEnv(t)
	addr := freeAddr(t, "127.0.0.1")
	out, stop := startLoom(t, "up", "--addr", addr, "--poll", "20ms")
	eventually(t, 10*time.Second, "loom up prints its URL", func() bool { return strings.Contains(out.String(), "\n") })
	if out.String() != "http://"+addr+"/\n" {
		t.Fatalf("loom up printed %q", out.String())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	drive := func() string {
		t.Helper()
		printed, err := exec.CommandContext(ctx, "python3", "../../examples/drive.py", "--url", "http://"+addr+"/", "--key", "k1", "driven", "Why is the sky blue?").CombinedOutput()
		if err != nil {
			t.Fatalf("the program failed: %v\n%s", err, printed)
		}
		return string(printed)
	}
	first := drive()
	id := strings.Fields(first)[1]
	at := 0
	for _, want := range []string{
		"started " + id + " with the key k1\n",
		"gate: Is the draft good?  (approve, stop)\n--- loom:" + id + "/draft.md@1\nA made-up draft.\n---\nanswered: approve\n",
		"news: the run is delivered at write\n",
		"--- loom:" + id + "/report.md\nA made-up report.\n---\n",
		"the same start again gives " + id + ", which is delivered\n",
	} {
		i := strings.Index(first[at:], want)
		if i < 0 {
			t.Fatalf("after %d characters the program did not print %q:\n%s", at, want, first)
		}
		at += i + len(want)
	}
	// Started again with its key, it goes on with the run, which has ended.
	if again := drive(); !strings.HasPrefix(again, "started "+id+" ") || strings.Contains(again, "news:") {
		t.Errorf("the second time the program printed:\n%s", again)
	}
	if err := stop(); err != nil {
		t.Errorf("loom up ended with %v", err)
	}
	if r := recorded(t, id); r.Status != "delivered" {
		t.Errorf("the run is %s", r.Status)
	}
}

func TestASecondLoopOnOneStoreIsRefused(t *testing.T) {
	// Fails when: a second loop begins, which takes up the running steps of
	// the first and launches them again
	dir := stubEnv(t)
	writeTestFile(t, filepath.Join(dir, "modules", "scope", "run.hang"), "")
	id := startRun(t, "stub", "why is the sky blue?")
	_, stop := startLoom(t, "serve", "--poll", "20ms")
	waitForStatus(t, id, "running", 10*time.Second)

	addr := freeAddr(t, "127.0.0.1")
	for _, args := range [][]string{{"serve", "--drain"}, {"up", "--addr", addr}} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // a loop that begins would not end
		err := run(ctx, args, io.Discard)
		cancel()
		if err == nil || !strings.Contains(err.Error(), "already runs the steps of") {
			t.Errorf("loom %s beside a loop gives %v", args[0], err)
		}
	}
	if r := recorded(t, id); r.Status != "running" {
		t.Errorf("the refused loop left the run %s", r.Status)
	}
	if _, err := net.Dial("tcp", addr); err == nil {
		t.Error("the refused loom up still listens")
	}
	stop() //nolint:errcheck // the launch was cut
	_, stop = startLoom(t, "up", "--addr", addr, "--poll", "20ms")
	eventually(t, 10*time.Second, "loom up takes the place of the loop that ended", func() bool {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	stop() //nolint:errcheck // the launch was cut
}

func TestUpEndsBeforeItTouchesARunWhenItsAddressIsTaken(t *testing.T) {
	stubEnv(t)
	id := startRun(t, "stub", "why is the sky blue?")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	err = run(context.Background(), []string{"up", "--addr", ln.Addr().String()}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "up: cannot listen on "+ln.Addr().String()) {
		t.Errorf("a taken address gives %v", err)
	}
	if r := recorded(t, id); r.Status != "ready" {
		t.Errorf("the run is %s, want ready", r.Status)
	}
	for _, args := range [][]string{{"up", "x"}, {"up", "--drain"}} {
		if err := run(context.Background(), args, io.Discard); err == nil || !strings.Contains(err.Error(), upUsage) {
			t.Errorf("loom %v gives %v", args, err)
		}
	}
}
