//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// This test is the boundary of the recall module with the engine: the step
// distill of the real module reads, through the three snapshot tools, a
// snapshot folder that the kernel's own code wrote (assumption A19 of the
// change add-recall). The replies are canned, so they say nothing about the
// prompt (docs/test-strategy.md).

// learnFromTopology is the workflow to learn from: one gate, so that a run
// of it waits and can hold a comment of a person.
const learnFromTopology = `{"name": "deep-research", "steps": [
	{"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve"}]}`

// toolResults returns the text of each tool result in the messages of a
// request, in their order.
func toolResults(t *testing.T, r standInRequest) []string {
	t.Helper()
	var messages []struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(r.Body["messages"], &messages); err != nil {
		t.Fatal(err)
	}
	var results []string
	for _, m := range messages {
		var blocks []struct {
			Type    string          `json:"type"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(m.Content, &blocks) != nil {
			continue // a content that is one text holds no tool result
		}
		for _, b := range blocks {
			if b.Type != "tool_result" {
				continue
			}
			var text string
			if json.Unmarshal(b.Content, &text) == nil {
				results = append(results, text)
				continue
			}
			var parts []struct{ Text string }
			if err := json.Unmarshal(b.Content, &parts); err != nil {
				t.Fatalf("a tool result is no text and no list of texts: %s", b.Content)
			}
			var all strings.Builder
			for _, p := range parts {
				all.WriteString(p.Text)
			}
			results = append(results, all.String())
		}
	}
	return results
}

// Scenarios of the requirement "The step distill runs on a local Dagger
// engine": the model is offered the three tools and no other, each tool
// reads the folder that the kernel wrote, and the step returns the draft.
// Done when: the integration case launches distill of the real module with
// a folder that the kernel wrote, each request to the stand-in lists the
// tools files, read and search and no other, each of the three tool results
// holds content of the folder, and the envelope holds lessons.json with the
// slot recall and review.md.
//
// The store holds one run of the workflow deep-research with one comment of
// a person on its gate. The recall run binds the slot recall to a new name
// and freezes that workflow, as loom start does. The kernel builds the
// bundle and writes the snapshot folder with its own code. The stand-in
// calls files, read and search once each, and then replies with a new
// lesson that names the one new record.
func TestDistillReadsTheSnapshotFolderThatTheKernelWrote(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	dir := t.TempDir()
	store, err := OpenSQLite(filepath.Join(dir, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// The run to learn from, and its one comment.
	topo, err := ParseTopology([]byte(learnFromTopology))
	if err != nil {
		t.Fatal(err)
	}
	from := NewRun(NewRunID(), "modules/toy", "0a", topo, []byte(`{"question": "why is the sky blue?"}`))
	if err := store.CreateRun(from); err != nil {
		t.Fatal(err)
	}
	const comment = "Name the primary source of each claim."
	ids, err := store.AddFeedback([]FeedbackRow{{Run: from.ID, Step: "plan", Kind: FeedbackComment,
		Value: json.RawMessage(fmt.Sprintf("%q", comment)), Author: Author{Kind: AuthorPerson}}})
	if err != nil {
		t.Fatal(err)
	}
	record := ids[0]

	// The recall run, created as loom start creates it.
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	lesson := `{"observed": "The report named no source for its claims.", "why": "A reader cannot check a claim with no source.",
		"scope": "Each report of deep-research.", "records": [%q], "text": "Name the primary source of each claim.",
		"expects": "Each claim of the report has a link to its primary source."}`
	reply := fmt.Sprintf(`{"decisions": [], "new_lessons": [`+lesson+`], "links": [], "set_aside": []}`, record)
	model := newModelStandIn(t,
		standInReply{Tool: "files"},
		standInReply{Tool: "read", Input: `{"path": "snapshot.json"}`},
		standInReply{Tool: "search", Input: fmt.Sprintf(`{"text": %q}`, record)},
		standInReply{Text: reply},
	)
	proxy, err := StartModelProxy("", model.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	module, err := filepath.Abs("../../modules/recall")
	if err != nil {
		t.Fatal(err)
	}
	runner := Dagger{Proxy: proxy}
	recall, digest, err := runner.Workflow(ctx, module)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := store.FillSlot(recall, "recall", "deep-research-lessons", 0)
	if err != nil {
		t.Fatal(err)
	}
	bound := map[string]FilledSlot{"recall": slot}
	frozen, found, err := store.Freeze("deep-research", bound)
	if err != nil || !found {
		t.Fatalf("the store froze no snapshot of deep-research: found %v, %v", found, err)
	}
	run := NewRun(NewRunID(), module, digest, recall, []byte(`{"question": "deep-research"}`))
	run.Slots, run.Snapshot = bound, &frozen
	if err := store.CreateRun(run); err != nil {
		t.Fatal(err)
	}

	// The kernel's own code builds the bundle and writes the folder.
	step, ok := recall.Step(run.State)
	if !ok || step.ID != "distill" {
		t.Fatalf("the recall run is at %q, want the step distill", run.State)
	}
	bundle, err := store.Bundle(run)
	if err != nil {
		t.Fatal(err)
	}
	k := &Kernel{Store: store}
	folder, remove, err := k.snapshotFolder(run, step)
	if err != nil {
		t.Fatal(err)
	}
	defer remove()
	frozenFile, err := os.ReadFile(filepath.Join(folder, "snapshot.json"))
	if err != nil {
		t.Fatal(err)
	}
	// A line of the frozen file that the kernel wrote: the workflow, as the
	// fixed form of the file writes it.
	frozenLine := `"workflow": "deep-research"`
	if !strings.Contains(string(frozenFile), frozenLine) {
		t.Fatalf("the frozen file that the kernel wrote holds no line %s:\n%s", frozenLine, frozenFile)
	}

	out, err := runner.Launch(ctx, module, step, bundle, folder)
	if err != nil {
		t.Fatal(err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}

	// Scenario: The step returns the draft.
	if env.Outcome != Done {
		t.Errorf("distill ended as %s, want done: %s", env.Outcome, env.Error)
	}

	// Scenario: The model is offered the three tools and no other.
	if model.count() < 4 {
		t.Errorf("the model API got %d requests, want at least 4: three tool calls and the reply", model.count())
	}
	for i := range model.count() {
		r := model.request(t, i)
		if got := string(r.Body["model"]); got != `"claude-opus-5-5"` {
			t.Errorf("request %d names the model %s, want claude-opus-5-5", i, got)
		}
		names := r.tools(t)
		slices.Sort(names)
		if want := []string{"files", "read", "search"}; !slices.Equal(names, want) {
			t.Errorf("request %d lists the tools %v, want %v and no other", i, names, want)
		}
	}

	// Scenario: Each tool reads the folder that the kernel wrote. The request
	// after the three calls holds their three results, in their order.
	var results []string
	if model.count() >= 4 {
		results = toolResults(t, model.request(t, 3))
	}
	if len(results) != 3 {
		t.Errorf("request 4 holds %d tool results, want the results of files, read and search:\n%q", len(results), results)
	} else {
		if !strings.Contains(results[0], "snapshot.json") || !strings.Contains(results[0], "journals/"+from.ID+".jsonl") {
			t.Errorf("the result of files lists no snapshot.json and no journals/%s.jsonl:\n%s", from.ID, results[0])
		}
		if !strings.Contains(results[1], frozenLine) || !strings.Contains(results[1], comment) {
			t.Errorf("the result of read holds no text of the frozen file (%s, %q):\n%s", frozenLine, comment, results[1])
		}
		if !strings.Contains(results[2], "snapshot.json") {
			t.Errorf("the result of search names no place in snapshot.json for the record %s:\n%s", record, results[2])
		}
	}

	// Scenario: The step returns the draft: lessons.json through the slot
	// recall, review.md, a why for each, and the conversation.
	byName := map[string]Artifact{}
	for _, a := range env.Artifacts {
		byName[a.Name] = a
	}
	lessons, ok := byName["lessons.json"]
	switch {
	case !ok:
		t.Errorf("the envelope holds no lessons.json: %+v", env.Artifacts)
	case lessons.Slot != "recall":
		t.Errorf("lessons.json goes through the slot %q, want recall", lessons.Slot)
	case strings.TrimSpace(lessons.Why) == "":
		t.Errorf("lessons.json has no why")
	case !strings.Contains(lessons.Content, comment) || !strings.Contains(lessons.Content, record):
		t.Errorf("lessons.json does not hold the new lesson with the record %s:\n%s", record, lessons.Content)
	}
	review, ok := byName["review.md"]
	switch {
	case !ok:
		t.Errorf("the envelope holds no review.md: %+v", env.Artifacts)
	case review.Slot != "":
		t.Errorf("review.md goes through the slot %q, want none", review.Slot)
	case strings.TrimSpace(review.Why) == "":
		t.Errorf("review.md has no why")
	}
	if len(env.Conversations) != 1 {
		t.Errorf("the envelope holds %d conversations, want 1", len(env.Conversations))
	} else if c := string(env.Conversations[0]); !strings.Contains(c, `"kind": "tool_call"`) || !strings.Contains(c, `"kind": "tool_result"`) {
		t.Errorf("the conversation holds no tool call and no tool result: %s", c)
	}
}
