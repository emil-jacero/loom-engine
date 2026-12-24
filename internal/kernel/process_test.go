package kernel

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// oneProcess is a workflow whose only step runs a program.
const oneProcess = `{
  "schema": "loom.workflow/v1",
  "name": "one-process",
  "entry": "sort",
  "steps": {
    "sort": {"kind": "process", "module": "./modules/sort",
      "takes": [{"input": "question"}],
      "gives": [{"name": "sorted", "media_type": "application/json"}],
      "on": {"done": "deliver"}}
  }
}`

func TestAProcessStepTakesGivesAndEndsLikeAnAgentStep(t *testing.T) {
	top, err := ParseManifest([]byte(oneProcess))
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, top, map[string][]reply{"sort": {ok(`{"sorted": [1, 2]}`)}})
	r := h.start()
	h.drain()
	h.expect(r.ID, Delivered, "sort")
	want := []string{"loom.run.start sort", "loom.step.start sort", "loom.step.end sort", "loom.run.end sort"}
	if got := h.events(r.ID); !slices.Equal(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
	if b := h.runner.calls[0].bundle; !strings.Contains(b, `"question":"why?"`) {
		t.Errorf("the process did not get what it takes: %s", b)
	}
	revs, err := h.store.RunRevisions(r.ID)
	if err != nil || len(revs) != 1 || revs[0].Artifact != r.ID+"/sorted" {
		t.Errorf("revisions = %v, %v, want the one thing that the step gave", revs, err)
	}

	// A thing that it does not declare fails the launch, as for an agent step.
	h = newHarness(t, top, map[string][]reply{"sort": {ok(`{"other": 1}`)}})
	r = h.start()
	h.drain()
	h.expect(r.ID, Abandoned, "sort")
}

func TestAProcessStepWithToolsOfAModelIsRefused(t *testing.T) {
	bad := strings.Replace(oneProcess, `"takes"`, `"builtin_tools": ["ReadTrace"], "takes"`, 1)
	_, err := ParseManifest([]byte(bad))
	if err == nil || !strings.Contains(err.Error(), "is a process and names builtin_tools") {
		t.Errorf("error = %v, want one that says that a process has no tools of a model", err)
	}
}

// A process gets no address of the model proxy, no key of a provider and no
// --allow-llm. An agent step from the same runner gets all three.
func TestAProcessStepHasNoWayToAModel(t *testing.T) {
	for _, kind := range []string{KindProcess, KindAgent} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("ANTHROPIC_API_KEY", "a-key")
			t.Setenv("ANTHROPIC_BASE_URL", "http://localhost:1")
			t.Setenv("ANTHROPIC_PROFILE", "a-login")
			t.Setenv("OPENAI_API_KEY", "a-key")
			module := t.TempDir()
			if err := os.WriteFile(filepath.Join(module, "run.json"), []byte(`{}`), 0o644); err != nil {
				t.Fatal(err)
			}
			bin, err := filepath.Abs("testdata/fake-dagger.sh")
			if err != nil {
				t.Fatal(err)
			}
			proxy, err := StartModelProxy("127.0.0.1:0", "http://localhost:1", openTestSQLite(t))
			if err != nil {
				t.Fatal(err)
			}
			defer proxy.Close()
			d := Dagger{Bin: bin, Proxy: proxy}
			bundle := []byte(`{"run": "r-1", "step": "sort"}`)
			if _, err := d.Launch(context.Background(), "", Step{ID: "sort", Kind: kind, Module: module}, bundle, Folders{}); err != nil {
				t.Fatal(err)
			}
			env, err := os.ReadFile(filepath.Join(module, "env-run.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if kind == KindProcess && string(env) != "ANTHROPIC_BASE_URL="+noModelURL+"\n" {
				t.Errorf("a process got these settings of a model:\n%s", env)
			}
			if kind == KindAgent && !strings.Contains(string(env), "ANTHROPIC_API_KEY=a-key") {
				t.Errorf("an agent step got only these settings of a model:\n%s", env)
			}

			d, argsFile, _ := recordingDagger(t, "{}")
			d.Proxy = proxy
			if _, err := d.Launch(context.Background(), "", Step{ID: "sort", Kind: kind, Module: "github.com/acme/sort@v1"}, bundle, Folders{}); err != nil {
				t.Fatal(err)
			}
			if got := hasAllowLLMFlag(readRecordedArgs(t, argsFile)); got != (kind == KindAgent) {
				t.Errorf("a remote module of the kind %s got --allow-llm: %v", kind, got)
			}
		})
	}
}
