package kernel

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fakeModule is a directory the stand-in CLI answers from.
func fakeModule(t *testing.T, files map[string]string) (Dagger, string) {
	t.Helper()
	bin, err := filepath.Abs("testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Dagger{Bin: bin}, dir
}

func TestLaunchPassesTheBundleAsAFile(t *testing.T) {
	d, module := fakeModule(t, map[string]string{"scope.json": `{"outcome": "done", "output": {}}`})
	bundle := `{"run": "r-1", "padding": "` + strings.Repeat("x", 200_000) + `"}` // more than one argument can hold

	out, err := d.Launch(context.Background(), module, Step{Function: "scope"}, []byte(bundle))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseEnvelope(out); err != nil {
		t.Errorf("the output does not parse: %v", err)
	}
	seen, err := os.ReadFile(filepath.Join(module, "bundle-scope.json"))
	if err != nil || string(seen) != bundle {
		t.Errorf("the function saw %d bytes (err %v), want the %d bytes of the bundle", len(seen), err, len(bundle))
	}
}

func TestLaunchNamesSecretsByTheirEnvironmentVariable(t *testing.T) {
	d, module := fakeModule(t, map[string]string{"research.json": `{"outcome": "limit"}`})
	step := Step{Function: "research", Secrets: map[string]string{"search_key": "BRAVE_API_KEY"}}
	if _, err := d.Launch(context.Background(), module, step, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile(filepath.Join(module, "calls.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(log), "--search-key env://BRAVE_API_KEY") {
		t.Errorf("the call was %q, want the secret named by its variable and no value", log)
	}
}

func TestANonZeroExitIsAFailedLaunch(t *testing.T) {
	d, module := fakeModule(t, nil)
	_, err := d.Launch(context.Background(), module, Step{Function: "fail"}, []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("err is %v, want an error that holds the text on stderr", err)
	}
}

// A step must not outlive its launch: a timeout ends the whole process group.
func TestATimeoutEndsTheProcessGroup(t *testing.T) {
	d, module := fakeModule(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := d.Launch(ctx, module, Step{Function: "hang"}, []byte(`{}`))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err is %v, want the deadline", err)
	}
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("the launch returned after %s", took)
	}

	raw, err := os.ReadFile(filepath.Join(module, "child.pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("the step's child process %d outlived the launch", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWorkflowReturnsTheTopologyAndADigest(t *testing.T) {
	d, module := fakeModule(t, map[string]string{"workflow.json": toy})
	top, digest, err := d.Workflow(context.Background(), module)
	if err != nil {
		t.Fatal(err)
	}
	if top.Name != "toy" || len(top.Steps) != 3 || len(digest) != 64 {
		t.Errorf("got %q with %d steps and digest %q", top.Name, len(top.Steps), digest)
	}
}

func TestDirDigestFollowsTheSource(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	digest := func() string {
		t.Helper()
		d, err := DirDigest(dir)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	write("src/main.py", "a")
	first := digest()
	write("sdk/generated.py", "x")
	write("src/__pycache__/main.pyc", "x")
	write(".venv/lib.py", "x")
	if digest() != first {
		t.Errorf("generated files changed the digest")
	}
	write("src/main.py", "b")
	if digest() == first {
		t.Errorf("a change of the source did not change the digest")
	}
}
