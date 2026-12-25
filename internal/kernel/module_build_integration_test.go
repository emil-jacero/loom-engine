//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/enginetest"
)

// Dagger installs the packages of a module once for each way that the module
// is loaded. The installer takes the index of the packages from its cache for
// ten minutes and then asks again. So a launch that loads a module in another
// way than its build did passes at first, and fails when the build is older.
//
// Here distill calls the module snapshot, in a copy that no engine has built
// before, and the index is taken away between the build and the launch.
func TestALaunchNeedsNoPackageIndexAfterItsBuild(t *testing.T) {
	if !onClosedEngine() {
		t.Skip("the steps on the open engine reach the index")
	}
	holdEngineAlone(t) // the index is shared
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	root := newCopy(t, "modules", "workflows/recall")
	// Dagger leaves such a file out when it loads the module on its own, and
	// takes it when another module calls the module.
	ignored := filepath.Join(root, "modules/snapshot/src/snapshot/__pycache__/left.pyc")
	if err := os.MkdirAll(filepath.Dir(ignored), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ignored, []byte("left by a test of the module"), 0o644); err != nil {
		t.Fatal(err)
	}
	// distill gets the client of a second module, which is built beside the
	// first one. That module depends on a third.
	if err := os.CopyFS(filepath.Join(root, "workflows/recall/modules/distill/clients/tools"), os.DirFS(repoPath(t, "workflows/deep-research/modules/research/clients/tools"))); err != nil {
		t.Fatal(err)
	}
	tools, err := os.OpenFile(filepath.Join(root, "modules/tools/dagger-module.toml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer tools.Close()
	if _, err := tools.WriteString("\n[[dependencies]]\nname = \"code-check\"\nsource = \"../code-check\"\n"); err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(filepath.Join(root, "workflows/recall"))
	if err != nil {
		t.Fatal(err)
	}
	store := callStore(t)
	from := NewRun(NewRunID(), "workflows/toy", "0a", Topology{Schema: SchemaV1, Name: "toy", Entry: "plan", Steps: []Step{
		{ID: "plan", Kind: KindGate, Answers: []string{"approve"}, On: map[string]string{"approve": TerminalDeliver}}}}, []byte(`{"question": "?"}`))
	if err := store.CreateRun(from); err != nil {
		t.Fatal(err)
	}
	ids, err := store.AddFeedback([]FeedbackRow{{Run: from.ID, Step: "plan", Kind: FeedbackComment, Value: json.RawMessage(`"Name the source."`), Author: Author{Kind: AuthorPerson}}})
	if err != nil {
		t.Fatal(err)
	}
	model := newModelStandIn(t,
		standInReply{Tool: "files"},
		standInReply{Tool: "setAside", Input: `{"record": "` + ids[0] + `", "reason": "It came once."}`},
		standInReply{Text: "Done."})
	runner := testRunner(t, model.URL, store)
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	memory, err := store.BindMemory(wf.Topology, "recall", "toy-lessons", 0)
	if err != nil {
		t.Fatal(err)
	}
	bound := map[string]BoundMemory{"recall": memory}
	frozen, found, err := store.Freeze("toy", bound)
	if err != nil || !found {
		t.Fatalf("no snapshot of the workflow toy: %v, %v", found, err)
	}
	run := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "toy"}`))
	run.Memory, run.Snapshot, run.Modules = bound, &frozen, wf.Modules
	if err := store.CreateRun(run); err != nil {
		t.Fatal(err)
	}

	step, _ := wf.Topology.Step("distill")
	leave, err := runner.Closed.begin(ctx, launchCaller(ctx, run.ID, step.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err := runner.build(ctx, t.TempDir(), leave, step.Module); err != nil {
		t.Fatal(err)
	}
	if err := leave.end(); err != nil {
		t.Fatal(err)
	}
	dropPackageIndex(t)
	read := len(outsideCalls(t, store, run.ID))
	// The kernel does not build again so soon after the build.
	k := &Kernel{Store: store, Runner: runner, Artifacts: store.Artifacts, Timeout: 4 * time.Minute}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}
	if calls := outsideCalls(t, store, run.ID); len(calls) > read {
		t.Errorf("the launch made %d calls to the outside, such as: %s", len(calls)-read, calls[read])
	}
	if model.count() < 2 {
		t.Errorf("the model got %d requests, so the step did not reach the module that it calls", model.count())
	}
	if after, _, err := store.Get(run.ID); err != nil || after.State != "review" {
		t.Errorf("the run is at %q, want its gate review: %v", after.State, err)
	}
}

// The module of a step can come out of the cache of the engine while one that
// it calls was never built. Then the build of the called module is the first
// that asks for the index, and it has to read it in its own name.
func TestTheBuildOfACalledModuleReadsItsOwnPackages(t *testing.T) {
	if !onClosedEngine() {
		t.Skip("every container of the open engine reaches the index")
	}
	holdEngineAlone(t) // the index is shared
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	module := filepath.Join(newCopy(t, "modules", "workflows/recall"), "workflows/recall/modules/distill")
	store := callStore(t)
	runner := testRunner(t, "", store)
	run := NewRunID()
	leave, err := runner.Closed.begin(ctx, launchCaller(ctx, run, "distill"))
	if err != nil {
		t.Fatal(err)
	}
	// The first part of a build, which was stopped before the second one.
	if err := leave.setBuilding(true); err != nil {
		t.Fatal(err)
	}
	if err := runner.construct(ctx, t.TempDir(), leave, []string{module}); err != nil {
		t.Fatal(err)
	}
	if err := leave.setBuilding(false); err != nil {
		t.Fatal(err)
	}
	if err := leave.end(); err != nil {
		t.Fatal(err)
	}
	dropPackageIndex(t)
	read := len(outsideCalls(t, store, run))
	if leave, err = runner.Closed.begin(ctx, launchCaller(ctx, run, "distill")); err != nil {
		t.Fatal(err)
	}
	if err := runner.build(ctx, t.TempDir(), leave, module); err != nil {
		t.Errorf("the build of the called module: %.300v", err)
	}
	if err := leave.end(); err != nil {
		t.Fatal(err)
	}
	calls := outsideCalls(t, store, run)[read:]
	if len(calls) == 0 {
		t.Error("the build read no package, so this shows nothing")
	}
	for _, call := range calls {
		if call.Outcome == OutsideRefused {
			t.Fatalf("a read of the build was refused: %+v", call)
		}
	}
}

// newCopy copies folders of the repo into a tree that no engine has seen: each
// module in it has a line of its own among its packages.
func newCopy(t *testing.T, folders ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, folder := range folders {
		if err := os.CopyFS(filepath.Join(root, folder), os.DirFS(repoPath(t, folder))); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	line := "\n# " + NewRunID() + "\n"
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.Name() != "dagger-module.toml" {
			return err
		}
		f, err := os.OpenFile(filepath.Join(filepath.Dir(path), "pyproject.toml"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(line)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// dropPackageIndex takes the index of the packages out of the cache of the
// installer. That stands for the ten minutes after which it is too old.
func dropPackageIndex(t *testing.T) {
	t.Helper()
	const list = "find /var/lib/dagger/worker/snapshots/snapshots -maxdepth 4 -type d -path '*/simple-v*/pypi'"
	in := func(script string) string {
		out, err := exec.Command("docker", "exec", enginetest.Name(), "sh", "-c", script).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	if in(list) == "" {
		t.Fatal("the engine holds no index of packages where this test looks, so it shows nothing")
	}
	in(list + " -exec rm -r {} +")
	if left := in(list); left != "" {
		t.Fatalf("the index is still there: %s", left)
	}
}
