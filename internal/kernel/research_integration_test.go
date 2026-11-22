//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// These tests are the research module's boundary with the engine. They are
// here because the model stand-in and the proxy are. The replies are canned,
// so they say nothing about the prompts (docs/test-strategy.md).

// launchResearch runs one step of the research module on the real engine,
// with the stand-in as its model.
func launchResearch(t *testing.T, step, bundle string, replies ...standInReply) (*modelStandIn, Envelope) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t, replies...)
	proxy, err := StartModelProxy("", model.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	module, err := filepath.Abs("../../modules/research")
	if err != nil {
		t.Fatal(err)
	}
	runner := Dagger{Proxy: proxy}
	topology, _, err := runner.Workflow(ctx, module)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := topology.Step(step)
	if !ok {
		t.Fatalf("the topology has no step %s", step)
	}
	out, err := runner.Launch(ctx, module, s, []byte(bundle))
	if err != nil {
		t.Fatal(err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}
	return model, env
}

func TestScopeReturnsThePlanItsModelWrote(t *testing.T) {
	plan := `{"angles": [{"question": "What does A cost?", "why": "It is half the request.", "note": "dropped"},
		{"question": "What does B cost?", "why": "It is the other half."}]}`
	model, env := launchResearch(t, "scope", `{"input": {"question": "A or B?"}, "outputs": {}}`,
		standInReply{Text: "```json\n" + plan + "\n```"})

	if env.Outcome != Done {
		t.Fatalf("scope ended as %s: %s", env.Outcome, env.Error)
	}
	want := `{"angles": [{"question": "What does A cost?", "why": "It is half the request."}, {"question": "What does B cost?", "why": "It is the other half."}]}`
	if string(env.Output) != want {
		t.Fatalf("scope's output is %s", env.Output)
	}

	// The request is what the real API will get: the baselines' model and
	// effort, no tool at all, and the request inside the prompt.
	got := model.request(t, 0)
	for field, want := range map[string]string{
		"model":         `"claude-opus-5-5"`,
		"max_tokens":    `16000`,
		"thinking":      `{"display":"summarized","type":"adaptive"}`,
		"output_config": `{"effort":"high"}`,
	} {
		if string(got.Body[field]) != want {
			t.Errorf("the request's %s is %s, want %s", field, got.Body[field], want)
		}
	}
	if names := got.tools(t); names != nil {
		t.Errorf("the model saw the tools %v", names)
	}
	if !strings.Contains(string(got.Body["system"]), "You plan the research") {
		t.Errorf("the system prompt is %s", got.Body["system"])
	}
	var prompts []struct{ Content []struct{ Text string } }
	if err := json.Unmarshal(got.Body["messages"], &prompts); err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 1 || !strings.Contains(prompts[0].Content[0].Text, "<request>\nA or B?\n</request>") {
		t.Errorf("the prompt does not hold the request: %s", got.Body["messages"])
	}

	// The conversation is in the envelope: what was asked and what came back.
	if len(env.Conversations) != 1 {
		t.Fatalf("the envelope has %d conversations", len(env.Conversations))
	}
	var conversation struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content []struct{ Kind, Text string }
		} `json:"messages"`
	}
	if err := json.Unmarshal(env.Conversations[0], &conversation); err != nil {
		t.Fatal(err)
	}
	m := conversation.Messages
	if conversation.Model != "claude-opus-5-5" || len(m) != 2 || m[0].Role != "user" || m[1].Role != "assistant" {
		t.Fatalf("the conversation is %s", env.Conversations[0])
	}
	if !strings.Contains(m[0].Content[0].Text, "A or B?") || !strings.Contains(m[1].Content[0].Text, "What does A cost?") {
		t.Fatalf("the conversation is %s", env.Conversations[0])
	}
}

func TestScopeAsksOnceMoreAndThenEndsAsInvalid(t *testing.T) {
	model, env := launchResearch(t, "scope", `{"input": {"question": "A or B?"}, "outputs": {}}`,
		standInReply{Text: "I would rather not plan this."})

	if env.Outcome != Invalid || !strings.Contains(env.Error, "the reply is not JSON") {
		t.Fatalf("scope ended as %s: %s", env.Outcome, env.Error)
	}
	if model.count() != 2 {
		t.Fatalf("the model was called %d times, want 2", model.count())
	}
	if second := string(model.request(t, 1).Body["messages"]); !strings.Contains(second, "did not pass the check") {
		t.Fatalf("the second call does not hold the errors: %s", second)
	}
}
