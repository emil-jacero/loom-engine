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

// This test is the boundary of the step module distill of the workflow
// folder workflows/recall with the engine: the step distill reads, through
// the three snapshot tools, a snapshot folder that the kernel's own code
// wrote (assumption A19 of the change add-recall), and the model gives its
// reply as calls of the six reply tools of the module (design V1). The
// kernel loads the folder as loom start does, and launches the step on the
// local Dagger engine, which calls the function run of ./modules/distill
// (change migrate-workflows-to-manifests, slice S3). The replies are canned,
// so they say nothing about the prompt (docs/test-strategy.md).

// learnFromTopology is the workflow to learn from: one gate, so that a run
// of it waits and can hold a comment of a person.
const learnFromTopology = `{"schema": "loom.workflow/v1", "name": "deep-research", "entry": "plan", "steps": {
	"plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "deliver"}}}}`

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

// replyTool is one reply tool of the recall module as the spec
// recall-workflow states it: its name as Dagger shows it to the model, the
// arguments that a call must give, and the ones that it may leave out.
type replyTool struct {
	name     string
	required []string
	optional []string
}

var replyTools = []replyTool{
	{"keep", []string{"lesson"}, nil},
	{"change", []string{"lesson", "reason"}, []string{"observed", "why", "scope", "text", "expects"}},
	{"drop", []string{"lesson", "reason"}, nil},
	{"newLesson", []string{"observed", "why", "scope", "records", "text", "expects"}, []string{"id"}},
	{"link", []string{"record", "lesson"}, nil},
	{"setAside", []string{"record", "reason"}, nil},
}

// toolSchema is the input schema of a tool in a request to the model API.
type toolSchema struct {
	Properties map[string]struct {
		Type  string `json:"type"`
		Items struct {
			Type string `json:"type"`
		} `json:"items"`
	} `json:"properties"`
	Required []string `json:"required"`
}

// toolSchemas returns the input schema of each tool of a request, by the
// name of the tool.
func toolSchemas(t *testing.T, r standInRequest) map[string]toolSchema {
	t.Helper()
	var tools []struct {
		Name        string     `json:"name"`
		InputSchema toolSchema `json:"input_schema"`
	}
	if raw, ok := r.Body["tools"]; ok {
		if err := json.Unmarshal(raw, &tools); err != nil {
			t.Fatal(err)
		}
	}
	schemas := map[string]toolSchema{}
	for _, tool := range tools {
		schemas[tool.Name] = tool.InputSchema
	}
	return schemas
}

// replyToolFaults returns what is wrong with the schemas of the reply tools
// in a request: a tool that is missing, arguments other than the ones of the
// spec, required arguments other than the ones of the spec, and an argument
// of another type. records is a list of texts, and every other argument is
// a text.
func replyToolFaults(t *testing.T, r standInRequest) []string {
	t.Helper()
	schemas := toolSchemas(t, r)
	var faults []string
	for _, tool := range replyTools {
		schema, ok := schemas[tool.name]
		if !ok {
			faults = append(faults, fmt.Sprintf("the request lists no tool %s", tool.name))
			continue
		}
		var arguments []string
		for name := range schema.Properties {
			arguments = append(arguments, name)
		}
		slices.Sort(arguments)
		want := slices.Sorted(slices.Values(slices.Concat(tool.required, tool.optional)))
		if !slices.Equal(arguments, want) {
			faults = append(faults, fmt.Sprintf("the schema of %s names the arguments %v, want %v", tool.name, arguments, want))
		}
		required := slices.Sorted(slices.Values(schema.Required))
		if want := slices.Sorted(slices.Values(tool.required)); !slices.Equal(required, want) {
			faults = append(faults, fmt.Sprintf("the schema of %s requires %v, want %v and no other argument", tool.name, required, want))
		}
		for name, property := range schema.Properties {
			switch {
			case name == "records" && (property.Type != "array" || property.Items.Type != "string"):
				faults = append(faults, fmt.Sprintf("the argument records of %s is a %q of %q, want an array of string", tool.name, property.Type, property.Items.Type))
			case name != "records" && property.Type != "string":
				faults = append(faults, fmt.Sprintf("the argument %s of %s has the type %q, want string", name, tool.name, property.Type))
			}
		}
	}
	slices.Sort(faults)
	return faults
}

// Scenarios of the requirement "The step distill runs on a local Dagger
// engine": the model is offered the snapshot tools, the reply tools and no
// other, each snapshot tool reads the folder that the kernel wrote, and the
// step returns the draft. Scenario of the requirement "The reply of the
// distiller has a schema through the reply tools": the request holds the
// schema of each reply tool.
// Done when: the integration case launches distill of workflows/recall with
// a folder that the kernel wrote, each request to the stand-in lists the
// tools files, read and search, the six reply tools and no other, each of
// the three tool results of the snapshot tools holds content of the folder,
// and the envelope holds lessons.json with the memory recall and review.md.
//
// The store holds one run of the workflow deep-research with two comments
// of a person on its gate. The recall run binds the memory recall to a new
// name and freezes that workflow, as loom start does. The kernel builds the
// bundle and writes the snapshot folder with its own code. The stand-in
// calls files, read and search once each. It then gives its reply as two
// calls of reply tools, a new lesson that names the first new record and
// the second new record set aside, and ends with a text.
func TestDistillReadsTheSnapshotFolderThatTheKernelWrote(t *testing.T) {
	// Scenario: The model is offered the snapshot tools, the reply tools and no other
	// Scenario: Each tool reads the folder that the kernel wrote
	// Scenario: The step returns the draft
	// Fails when: the kernel cannot bind the memory recall of workflows/recall
	// (BindMemory, the key memory of its workflow.json), or the step does not
	// find the bound project artifact under the bundle field memory and ends
	// as invalid with no model call and no draft.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	dir := t.TempDir()
	store, err := OpenSQLite(filepath.Join(dir, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// The run to learn from, and its one comment.
	topo, err := parseManifest([]byte(learnFromTopology))
	if err != nil {
		t.Fatal(err)
	}
	from := NewRun(NewRunID(), "workflows/toy", "0a", topo, []byte(`{"question": "why is the sky blue?"}`))
	if err := store.CreateRun(from); err != nil {
		t.Fatal(err)
	}
	const comment = "Name the primary source of each claim."
	const second = "I would like a shorter plan this time."
	ids, err := store.AddFeedback([]FeedbackRow{
		{Run: from.ID, Step: "plan", Kind: FeedbackComment, Value: json.RawMessage(fmt.Sprintf("%q", comment)), Author: Author{Kind: AuthorPerson}},
		{Run: from.ID, Step: "plan", Kind: FeedbackComment, Value: json.RawMessage(fmt.Sprintf("%q", second)), Author: Author{Kind: AuthorPerson}},
	})
	if err != nil {
		t.Fatal(err)
	}
	record, aside := ids[0], ids[1]

	// The recall run, created as loom start creates it.
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	const lessonText = "Give each claim a link to its primary source."
	const asideReason = "It asks for a shorter plan once, and no other record asks for it."
	lesson := fmt.Sprintf(`{"observed": "The report named no source for its claims.", "why": "A reader cannot check a claim with no source.",
		"scope": "Each report of deep-research.", "records": [%q], "text": %q,
		"expects": "Each claim of the report has a link to its primary source."}`, record, lessonText)
	// The reply is two calls of reply tools, one in each model call: the
	// stand-in gives one content block for each request. The text ends the
	// reply, and answers every later request.
	model := newModelStandIn(t,
		standInReply{Tool: "files"},
		standInReply{Tool: "read", Input: `{"path": "snapshot.json"}`},
		standInReply{Tool: "search", Input: fmt.Sprintf(`{"text": %q}`, record)},
		standInReply{Tool: "newLesson", Input: lesson},
		standInReply{Tool: "setAside", Input: fmt.Sprintf(`{"record": %q, "reason": %q}`, aside, asideReason)},
		standInReply{Text: "I gave my decisions with the reply tools."},
	)
	proxy, err := StartModelProxy("", model.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	wfDir, err := filepath.Abs("../../workflows/recall")
	if err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatalf("the workflow folder workflows/recall does not load: %v", err)
	}
	runner := Dagger{Proxy: proxy}
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	module, digest, recall := wf.Dir, wf.Digest, wf.Topology
	memory, err := store.BindMemory(recall, "recall", "deep-research-lessons", 0)
	if err != nil {
		t.Fatal(err)
	}
	bound := map[string]BoundMemory{"recall": memory}
	frozen, found, err := store.Freeze("deep-research", bound)
	if err != nil || !found {
		t.Fatalf("the store froze no snapshot of deep-research: found %v, %v", found, err)
	}
	run := NewRun(NewRunID(), module, digest, recall, []byte(`{"question": "deep-research"}`))
	run.Memory, run.Snapshot, run.Modules = bound, &frozen, wf.Modules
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

	// Scenario: The model is offered the snapshot tools, the reply tools and
	// no other. Scenario: The request holds the schema of each reply tool.
	if model.count() < 5 {
		t.Errorf("the model API got %d requests, want at least 5: three calls of snapshot tools and two calls of reply tools", model.count())
	}
	faulty := false
	for i := range model.count() {
		r := model.request(t, i)
		if got := string(r.Body["model"]); got != `"claude-opus-5-5"` {
			t.Errorf("request %d names the model %s, want claude-opus-5-5", i, got)
		}
		names := r.tools(t)
		slices.Sort(names)
		want := []string{"change", "drop", "files", "keep", "link", "newLesson", "read", "search", "setAside"}
		if !slices.Equal(names, want) {
			t.Errorf("request %d lists the tools %v, want %v and no other", i, names, want)
		}
		// Dagger sends the same tools with each request, so the faults of
		// the first request that has any stand for the rest.
		if faults := replyToolFaults(t, r); len(faults) > 0 && !faulty {
			faulty = true
			t.Errorf("request %d holds a reply tool with a schema other than the one of the spec:\n%s", i, strings.Join(faults, "\n"))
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

	// Scenario: The step returns the draft: lessons.json through the memory
	// recall, review.md, a why for each, and the conversation.
	// Fails when: lessons.json names no memory recall in its field memory,
	// or review.md names a memory.
	byName := map[string]Artifact{}
	for _, a := range env.Artifacts {
		byName[a.Name] = a
	}
	lessons, ok := byName["lessons.json"]
	switch {
	case !ok:
		t.Errorf("the envelope holds no lessons.json: %+v", env.Artifacts)
	case lessons.Memory != "recall":
		t.Errorf("lessons.json goes through the memory %q, want recall", lessons.Memory)
	case strings.TrimSpace(lessons.Why) == "":
		t.Errorf("lessons.json has no why")
	default:
		// The next revision holds what the two calls gave: the new lesson
		// with its record, and the second record set aside with its reason.
		var content struct {
			Lessons []struct {
				Records []string `json:"records"`
				Text    string   `json:"text"`
			} `json:"lessons"`
			SetAside []struct {
				Record string `json:"record"`
				Reason string `json:"reason"`
			} `json:"set_aside"`
		}
		if err := json.Unmarshal([]byte(lessons.Content), &content); err != nil {
			t.Errorf("lessons.json is not JSON in the form of the recall artifact: %v\n%s", err, lessons.Content)
			break
		}
		if len(content.Lessons) != 1 || content.Lessons[0].Text != lessonText || !slices.Equal(content.Lessons[0].Records, []string{record}) {
			t.Errorf("lessons.json does not hold the one new lesson of the call of newLesson, with the record %s:\n%s", record, lessons.Content)
		}
		if len(content.SetAside) != 1 || content.SetAside[0].Record != aside || content.SetAside[0].Reason != asideReason {
			t.Errorf("lessons.json does not hold the record %s set aside by the call of setAside, with its reason:\n%s", aside, lessons.Content)
		}
	}
	review, ok := byName["review.md"]
	switch {
	case !ok:
		t.Errorf("the envelope holds no review.md: %+v", env.Artifacts)
	case review.Memory != "":
		t.Errorf("review.md goes through the memory %q, want none", review.Memory)
	case strings.TrimSpace(review.Why) == "":
		t.Errorf("review.md has no why")
	}
	if len(env.Conversations) != 1 {
		t.Errorf("the envelope holds %d conversations, want 1", len(env.Conversations))
	} else if c := string(env.Conversations[0]); !strings.Contains(c, `"kind": "tool_call"`) || !strings.Contains(c, `"kind": "tool_result"`) {
		t.Errorf("the conversation holds no tool call and no tool result: %s", c)
	}
}
