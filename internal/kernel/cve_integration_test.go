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

// This test is the boundary of the step module rate of the workflow folder
// workflows/cve with the engine (change migrate-workflows-to-manifests, slice
// S2). The kernel loads the folder as loom start does, and launches the step
// rate on the local Dagger engine, which calls the function run of
// ./modules/rate. The model is a stand-in behind the proxy: its first reply
// calls the tool answer with the severity moderate and a reason. The reply is
// canned, so it says nothing about the prompt (docs/test-strategy.md).
//
// The helpers bundleWithQuestion, launchWithOneReply and
// mustOfferOnlyTheToolAnswer serve the tender test too.

// bundleWithQuestion returns the sample bundle of the kernel tests with the
// question as the question of the run.
func bundleWithQuestion(t *testing.T, question string) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../cmd/loom/testdata/sample-bundle.json")
	if err != nil {
		t.Fatal(err)
	}
	var bundle map[string]any
	if err := json.Unmarshal(raw, &bundle); err != nil {
		t.Fatal(err)
	}
	bundle["input"] = map[string]any{"question": question}
	out, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// launchWithOneReply loads the workflow folder workflows/<folder>, and
// launches its step on the local Dagger engine with the bundle. The model
// stand-in gives one reply. It returns the envelope of the step and the
// stand-in.
func launchWithOneReply(t *testing.T, folder, stepID string, bundle []byte, reply standInReply) (Envelope, *modelStandIn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	dir, err := filepath.Abs(filepath.Join("../../workflows", folder))
	if err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(dir)
	if err != nil {
		t.Fatalf("the workflow folder workflows/%s does not load: %v", folder, err)
	}

	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t, reply)
	proxy, err := StartModelProxy("", model.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { proxy.Close() })
	runner := Dagger{Proxy: proxy}
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	step, ok := wf.Topology.Step(stepID)
	if !ok {
		t.Fatalf("the workflow workflows/%s has no step %s: %+v", folder, stepID, wf.Topology.Steps)
	}

	out, err := runner.Launch(ctx, wf.Dir, step, bundle, "")
	if err != nil {
		t.Fatalf("the launch of %s failed: %v", stepID, err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}
	return env, model
}

// mustOfferOnlyTheToolAnswer checks the scenario "The role offers the tool
// answer": the model sees the functions of the module as tools, without run,
// which leaves the one tool answer, whose arguments are required texts; and
// the record of the conversation names the tool answer.
func mustOfferOnlyTheToolAnswer(t *testing.T, env Envelope, model *modelStandIn, args ...string) {
	t.Helper()
	if model.count() > 0 {
		r := model.request(t, 0)
		if names := r.tools(t); !slices.Equal(names, []string{"answer"}) {
			t.Errorf("the model saw the tools %v, want only answer", names)
		}
		if schema, ok := toolSchemas(t, r)["answer"]; ok {
			for _, arg := range args {
				if schema.Properties[arg].Type != "string" {
					t.Errorf("the argument %s of answer has the type %q, want string", arg, schema.Properties[arg].Type)
				}
			}
			required := slices.Sorted(slices.Values(schema.Required))
			if want := slices.Sorted(slices.Values(args)); !slices.Equal(required, want) {
				t.Errorf("answer requires the arguments %v, want %v", required, want)
			}
		}
	}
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

// Requirement: The model answers through a tool with a schema.
// Scenario: The role offers the tool answer.
// Scenario: One model call is enough.
func TestCVERateAnswersThroughTheToolInOneModelCall(t *testing.T) {
	const question = `{"id": "CVE-2026-1234", "title": "libexample: heap overflow in the parser of headers", "text": "A flaw was found in libexample. A crafted header can overflow a buffer on the heap of the parser."}`
	const reason = "A crafted header can crash the parser, but the attacker needs a server of their own."
	env, model := launchWithOneReply(t, "cve", "rate", bundleWithQuestion(t, question),
		standInReply{Tool: "answer", Input: `{"severity": "moderate", "reason": "` + reason + `"}`})

	// Scenario: One model call is enough. The model is asked once, and the
	// step ends with the outcome done.
	if model.count() != 1 {
		t.Errorf("the model API got %d requests, want 1", model.count())
	}
	if env.Outcome != Done {
		t.Errorf("rate ended as %s, want done: %s", env.Outcome, env.Error)
	}

	// Scenario: The role offers the tool answer, with the two required texts
	// severity and reason.
	mustOfferOnlyTheToolAnswer(t, env, model, "severity", "reason")
}
