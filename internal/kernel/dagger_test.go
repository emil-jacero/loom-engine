package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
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

	out, err := d.Launch(context.Background(), module, Step{Function: "scope"}, []byte(bundle), "")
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
	if _, err := d.Launch(context.Background(), module, step, []byte(`{}`), ""); err != nil {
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
	_, err := d.Launch(context.Background(), module, Step{Function: "fail"}, []byte(`{}`), "")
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
	_, err := d.Launch(ctx, module, Step{Function: "hang"}, []byte(`{}`), "")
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

func TestTheDigestCoversEveryModuleInTheModulesDirectory(t *testing.T) {
	modules, outside := t.TempDir(), t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(modules, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	research := filepath.Join(modules, "research")
	digest := func(d Dagger) string {
		t.Helper()
		digest, err := DirDigest(d.digestDir(research))
		if err != nil {
			t.Fatal(err)
		}
		return digest
	}
	write("research/prompts.py", "a")
	write("tools/prompt.py", "a")

	// Without Modules the digest is the workflow module's own.
	alone := digest(Dagger{})
	// With it, a change in a module that the workflow uses shows.
	all := digest(Dagger{Modules: modules})
	write("tools/prompt.py", "b")
	if digest(Dagger{}) != alone {
		t.Errorf("another module changed the digest of a module that stands alone")
	}
	if digest(Dagger{Modules: modules}) == all || all == alone {
		t.Errorf("a change in another module did not change the digest")
	}

	// A workflow module outside Modules, and Modules itself, keep their own.
	d := Dagger{Modules: modules}
	if got := d.digestDir(outside); got != outside {
		t.Errorf("a module outside Modules is digested as %s", got)
	}
	if got := d.digestDir(modules); got != modules {
		t.Errorf("Modules itself is digested as %s", got)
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

func TestALaunchSendsItsModelCallsToTheProxyOnly(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "the-key")
	t.Setenv("ANTHROPIC_BASE_URL", "http://elsewhere.example")
	t.Setenv("OPENAI_API_KEY", "another-provider")
	t.Setenv("GEMINI_MODEL", "another-model")
	runner, module := fakeModule(t, map[string]string{"scope.json": `{"outcome": "done", "output": {}}`})
	runner.Proxy = startProxy(t, "http://127.0.0.1:1")

	if _, err := runner.Launch(context.Background(), module, Step{Function: "scope"}, []byte(`{}`), ""); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(module, "env-scope.txt"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(string(env))
	if len(lines) != 2 || lines[0] != "ANTHROPIC_API_KEY=the-key" ||
		!strings.HasPrefix(lines[1], "ANTHROPIC_BASE_URL=http://"+runner.Proxy.listener.Addr().String()+"/launch/") {
		t.Fatalf("the launch's model settings are %q", lines)
	}

	// Dagger reads a .env in its working directory, which would go past the
	// proxy. So the launch does not run where the kernel runs.
	cwd, err := os.ReadFile(filepath.Join(module, "cwd-scope.txt"))
	if err != nil {
		t.Fatal(err)
	}
	here, _ := os.Getwd()
	if dir := strings.TrimSpace(string(cwd)); dir == here || !strings.Contains(dir, "loom-launch-") {
		t.Fatalf("the launch ran in %s", dir)
	}
}

func TestWithoutAProxyALaunchGetsNoModelKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "the-key")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "a-token")
	t.Setenv("OPENROUTER_API_KEY", "another-provider")
	runner, module := fakeModule(t, map[string]string{"workflow.json": `{"name": "w", "steps": [{"id": "a", "kind": "agent", "function": "a"}]}`, "a.json": `{}`})

	if _, _, err := runner.Workflow(context.Background(), module); err != nil {
		t.Fatal(err)
	}
	runner.Launch(context.Background(), module, Step{Function: "a"}, []byte(`{}`), "") //nolint:errcheck // only its environment matters
	for _, name := range []string{"env-workflow.txt", "env-a.txt"} {
		if env, err := os.ReadFile(filepath.Join(module, name)); err != nil || strings.TrimSpace(string(env)) != "" {
			t.Fatalf("%s: a call without the proxy got model settings %q (error %v)", name, env, err)
		}
	}
}

func TestWorkflowSettlesEachStepsBuiltinTools(t *testing.T) {
	topology := `{"name": "w", "steps": [
		{"id": "default", "kind": "agent", "function": "f"},
		{"id": "none", "kind": "agent", "function": "f", "builtin_tools": []},
		{"id": "own", "kind": "agent", "function": "f", "builtin_tools": ["ReadTrace"]},
		{"id": "gate", "kind": "gate", "answers": ["ok"], "continue_on": "ok"}]}`
	runner, module := fakeModule(t, map[string]string{"workflow.json": topology})
	runner.BuiltinTools = []string{"ReadLogs"}

	top, _, err := runner.Workflow(context.Background(), module)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"default": {"ReadLogs"}, "none": {}, "own": {"ReadTrace"}, "gate": nil}
	for _, s := range top.Steps {
		if !slices.Equal(s.BuiltinTools, want[s.ID]) {
			t.Errorf("step %s has the tools %v, want %v", s.ID, s.BuiltinTools, want[s.ID])
		}
	}

	// The settled list is what the run stores: a later default changes nothing.
	stored, err := json.Marshal(top)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseTopology(stored)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range again.Steps {
		if !slices.Equal(s.BuiltinTools, want[s.ID]) {
			t.Errorf("stored step %s has the tools %v, want %v", s.ID, s.BuiltinTools, want[s.ID])
		}
	}

	bad := strings.Replace(topology, "ReadTrace", "readTrace", 1)
	runner, module = fakeModule(t, map[string]string{"workflow.json": bad})
	if _, _, err := runner.Workflow(context.Background(), module); err == nil || !strings.Contains(err.Error(), "readTrace") {
		t.Fatalf("a name that is not a tool of Dagger's own gave the error %v", err)
	}
}
