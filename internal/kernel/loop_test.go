package kernel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func researchReplies() map[string][]reply {
	return map[string][]reply{
		"scope":    {ok(`{"angles": [{"question": "what?", "why": "because"}]}`)},
		"research": {ok(`{"findings": [{"claim": "c", "url": "https://example.com", "quote": "q"}]}`)},
		"write": {{out: `{"outcome": "done", "output": {"title": "T"},
			"artifacts": [{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": "# T\n"}],
			"conversations": [{"model": "stub", "system": "s", "messages": [{"role": "user", "content": "hi"}]}],
			"tool_calls": {"search": 0, "fetch": 0}}`}},
	}
}

func TestARunIsDeliveredThroughItsGate(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()

	h.drain()
	h.expect(r.ID, Waiting, "plan")
	h.answer(r.ID, "approve", "")
	h.drain()
	h.expect(r.ID, Delivered, "write")

	want := []string{
		"loom.run.start scope",
		"loom.step.start scope", "loom.step.end scope",
		"loom.gate.answer plan",
		"loom.step.start research", "loom.step.end research",
		"loom.step.start write", "loom.step.end write",
		"loom.run.end write",
	}
	if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
}

// Principle 7: a topology with step names of its own runs on the same kernel.
func TestAToyTopologyIsDelivered(t *testing.T) {
	h := newHarness(t, topology(t, toy), map[string][]reply{"first": {ok(`{}`)}, "last": {ok(`{}`)}})
	r := h.start()
	h.drain()
	h.expect(r.ID, Waiting, "check")
	h.answer(r.ID, "yes", "")
	h.drain()
	h.expect(r.ID, Delivered, "omega")
}

// Principle 6: a step gets what the kernel stored, and nothing else.
func TestTheBundleCarriesOutputsAndTheAnswer(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.drain()
	h.answer(r.ID, "revise", "narrower please")
	h.drain()
	h.answer(r.ID, "approve", "")
	h.drain()
	h.expect(r.ID, Delivered, "write")

	var functions []string
	for _, c := range h.runner.calls {
		functions = append(functions, c.function)
	}
	if want := []string{"scope", "scope", "research", "write"}; !reflect.DeepEqual(functions, want) {
		t.Fatalf("launched %v, want %v", functions, want)
	}

	var second struct {
		Run     string                     `json:"run"`
		Step    string                     `json:"step"`
		Input   map[string]string          `json:"input"`
		Outputs map[string]json.RawMessage `json:"outputs"`
		Answer  map[string]string          `json:"answer"`
	}
	if err := json.Unmarshal([]byte(h.runner.calls[1].bundle), &second); err != nil {
		t.Fatal(err)
	}
	if second.Run != r.ID || second.Step != "scope" || second.Input["question"] != "why?" {
		t.Errorf("bundle is for %s at %s with input %v", second.Run, second.Step, second.Input)
	}
	if !strings.Contains(string(second.Outputs["scope"]), "angles") {
		t.Errorf("the second scope launch did not get the first plan: %s", second.Outputs["scope"])
	}
	if second.Answer["answer"] != "revise" || second.Answer["comment"] != "narrower please" || second.Answer["step"] != "plan" {
		t.Errorf("the answer is %v", second.Answer)
	}

	if !strings.Contains(h.runner.calls[3].bundle, `"findings"`) {
		t.Errorf("write did not get the findings: %s", h.runner.calls[3].bundle)
	}
}

func TestBundleIsTheSameFromANewKernel(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.drain()
	h.answer(r.ID, "approve", "")

	before, err := h.store.Bundle(h.get(r.ID))
	if err != nil {
		t.Fatal(err)
	}
	h.open()
	after, err := h.store.Bundle(h.get(r.ID))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("the bundle changed:\n%s\n%s", before, after)
	}
}

// Principle 2: one failed launch is launched again from the same inputs.
func TestAFailedLaunchIsLaunchedAgain(t *testing.T) {
	replies := researchReplies()
	replies["scope"] = []reply{crash, replies["scope"][0]}
	h := newHarness(t, topology(t, research), replies)
	r := h.start()
	h.drain()
	h.expect(r.ID, Waiting, "plan")

	if len(h.runner.calls) != 2 || h.runner.calls[0].bundle != h.runner.calls[1].bundle {
		t.Errorf("want two launches with the same bundle, got %v", h.runner.calls)
	}
	want := []string{
		"loom.run.start scope",
		"loom.step.start scope", "loom.retry scope",
		"loom.step.start scope", "loom.step.end scope",
	}
	if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
}

// Principle 2: a second failed launch ends the step as invalid.
func TestTwoFailedLaunchesEndTheStepAsInvalid(t *testing.T) {
	for name, failure := range map[string]reply{
		"a crash":  crash,
		"bad JSON": {out: "Traceback (most recent call last):"},
	} {
		t.Run(name, func(t *testing.T) {
			replies := researchReplies()
			replies["scope"] = []reply{failure}
			h := newHarness(t, topology(t, research), replies)
			r := h.start()
			h.drain()
			h.expect(r.ID, Abandoned, "scope")

			want := []string{
				"loom.run.start scope",
				"loom.step.start scope", "loom.retry scope",
				"loom.step.start scope", "loom.retry scope",
				"loom.step.end scope", "loom.run.end scope",
			}
			if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
				t.Errorf("journal:\n got %v\nwant %v", got, want)
			}
		})
	}
}

// Principle 2: an envelope that says invalid is the step's own answer.
func TestAnInvalidEnvelopeIsNotLaunchedAgain(t *testing.T) {
	replies := researchReplies()
	replies["scope"] = []reply{{out: `{"outcome": "invalid", "error": "the plan failed its check twice"}`}}
	h := newHarness(t, topology(t, research), replies)
	r := h.start()
	h.drain()
	h.expect(r.ID, Abandoned, "scope")
	if len(h.runner.calls) != 1 {
		t.Errorf("launched %d times, want 1", len(h.runner.calls))
	}
}

// Principle 3: a run that has ended never runs again.
func TestAnEndedRunIsNeverPicked(t *testing.T) {
	h := newHarness(t, topology(t, toy), map[string][]reply{"first": {ok(`{}`)}, "last": {ok(`{}`)}})
	r := h.start()
	h.drain()
	h.answer(r.ID, "yes", "")
	h.drain()
	h.expect(r.ID, Delivered, "omega")
	launches := len(h.runner.calls)

	h.open()
	h.drain()
	if len(h.runner.calls) != launches {
		t.Errorf("a delivered run was launched again")
	}
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "yes"}); err == nil {
		t.Errorf("a delivered run accepted an answer")
	}
}

func TestMaxVisitsEndsTheReviseLoop(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	for range 3 {
		h.drain()
		h.expect(r.ID, Waiting, "plan")
		h.answer(r.ID, "revise", "again")
	}
	h.expect(r.ID, Abandoned, "scope")
	if len(h.runner.calls) != 3 {
		t.Errorf("scope was launched %d times, want 3", len(h.runner.calls))
	}
}

func TestAnAnswerMustBeOneOfTheGates(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "approve"}); err == nil {
		t.Errorf("a run that is not at a gate accepted an answer")
	}
	h.drain()
	if _, err := h.store.AnswerGate(r.ID, GateAnswer{Method: MethodCommand, Answer: "maybe"}); err == nil {
		t.Errorf("the gate accepted an answer it does not have")
	}
	h.expect(r.ID, Waiting, "plan")
}

// Principles 5 and 9: the conversation is in the journal unchanged, and the
// report is a file named by its digest.
func TestTheEndRecordHoldsTheConversationAndTheArtifact(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	h.drain()
	h.answer(r.ID, "approve", "")
	h.drain()

	entries, err := h.store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		Conversations []json.RawMessage `json:"conversations"`
		Artifacts     []ArtifactRef     `json:"artifacts"`
	}
	for _, e := range entries {
		if e.Event == EventStepEnd && e.Step == "write" {
			if err := json.Unmarshal(e.Body, &body); err != nil {
				t.Fatal(err)
			}
		}
	}
	const want = `{"model":"stub","system":"s","messages":[{"role":"user","content":"hi"}]}`
	if len(body.Conversations) != 1 || string(body.Conversations[0]) != want {
		t.Errorf("conversations are %s, want %s", body.Conversations, want)
	}
	if len(body.Artifacts) != 1 || body.Artifacts[0].Name != "report.md" {
		t.Fatalf("artifacts are %v", body.Artifacts)
	}
	digest, err := h.kernel.Artifacts.Put([]byte("# T\n"))
	if err != nil || digest != body.Artifacts[0].Digest {
		t.Errorf("the record points to %s, the report's digest is %s (err %v)", body.Artifacts[0].Digest, digest, err)
	}
}

// Rule 4 of the launch rules (docs/milestones/1-mvp/decisions.md): a kernel that finds a run running treats the open launch
// as failed.
func TestARestartCountsTheOpenLaunchAsFailed(t *testing.T) {
	h := newHarness(t, topology(t, research), researchReplies())
	r := h.start()
	bundle, err := h.store.Bundle(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.store.Begin(r, bundle); err != nil { // the kernel dies during this launch
		t.Fatal(err)
	}

	h.open()
	h.drain()
	h.expect(r.ID, Waiting, "plan")
	want := []string{
		"loom.run.start scope",
		"loom.step.start scope", "loom.retry scope",
		"loom.step.start scope", "loom.step.end scope",
	}
	if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
}
