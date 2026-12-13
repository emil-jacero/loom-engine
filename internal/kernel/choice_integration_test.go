//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// This test is the boundary of the step module decide of the workflow folder
// workflows/choice with the engine (change migrate-workflows-to-manifests,
// slice S1). The kernel loads the folder as loom start does, and launches the
// step decide on the local Dagger engine, which calls the function run of
// ./modules/decide. The model is a stand-in behind the proxy: its first reply
// calls the tool answer with an offered letter and a reason. The reply is
// canned, so it says nothing about the prompt (docs/test-strategy.md).

// choiceBundle returns the sample bundle of the kernel tests with a choice
// question, one JSON object with a question text and lettered options, as
// its question.
func choiceBundle(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../cmd/loom/testdata/sample-bundle.json")
	if err != nil {
		t.Fatal(err)
	}
	var bundle map[string]any
	if err := json.Unmarshal(raw, &bundle); err != nil {
		t.Fatal(err)
	}
	bundle["input"] = map[string]any{"question": `{"question": "Where does the list of runs live?", "options": {"a": "In the store.", "b": "In a file of its own.", "c": "In memory."}}`}
	out, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Requirement: The model answers through a tool with a schema.
// Scenario: The role offers the tool answer.
// Scenario: One model call is enough.
func TestChoiceDecideAnswersThroughTheToolInOneModelCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	dir, err := filepath.Abs("../../workflows/choice")
	if err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(dir)
	if err != nil {
		t.Fatalf("the workflow folder workflows/choice does not load: %v", err)
	}

	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	const reason = "The kernel keeps every run in its store."
	model := newModelStandIn(t, standInReply{Tool: "answer", Input: `{"choice": "a", "reason": "` + reason + `"}`})
	proxy, err := StartModelProxy("", model.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	runner := Dagger{Proxy: proxy}
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	step, ok := wf.Topology.Step("decide")
	if !ok {
		t.Fatalf("the choice workflow has no step decide: %+v", wf.Topology.Steps)
	}

	out, err := runner.Launch(ctx, wf.Dir, step, choiceBundle(t), "")
	if err != nil {
		t.Fatalf("the launch of decide failed: %v", err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}

	// Scenario: One model call is enough. The model is asked once, and the
	// step ends with the outcome done.
	if model.count() != 1 {
		t.Errorf("the model API got %d requests, want 1", model.count())
	}
	if env.Outcome != Done {
		t.Errorf("decide ended as %s, want done: %s", env.Outcome, env.Error)
	}

	// Scenario: The role offers the tool answer. The model sees the functions
	// of the module as tools, without run: the one tool answer, whose two
	// arguments choice and reason are required texts.
	if model.count() > 0 {
		r := model.request(t, 0)
		if names := r.tools(t); !slices.Equal(names, []string{"answer"}) {
			t.Errorf("the model saw the tools %v, want only answer", names)
		}
		schema, ok := toolSchemas(t, r)["answer"]
		if ok {
			for _, arg := range []string{"choice", "reason"} {
				if schema.Properties[arg].Type != "string" {
					t.Errorf("the argument %s of answer has the type %q, want string", arg, schema.Properties[arg].Type)
				}
			}
			required := slices.Sorted(slices.Values(schema.Required))
			if !slices.Equal(required, []string{"choice", "reason"}) {
				t.Errorf("answer requires the arguments %v, want choice and reason", required)
			}
		}
	}

	// The record of the conversation names the tool answer.
	if len(env.Conversations) != 1 {
		t.Fatalf("the envelope holds %d conversations, want 1", len(env.Conversations))
	}
	var record struct {
		Tools []string `json:"tools"`
	}
	if err := json.Unmarshal(env.Conversations[0], &record); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(record.Tools, []string{"answer"}) {
		t.Errorf("the record of the conversation names the tools %v, want answer", record.Tools)
	}
}
