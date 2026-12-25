//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A run of the real workflow recall writes a draft, and the person ends it at
// its question. They go on from that question and approve the draft there. The
// stand-in for the model gives the lesson.
func TestALessonThatIsApprovedInARunThatGoesOnReachesTheNextRun(t *testing.T) {
	// Scenario: The gate says what it asks
	// Scenario: A person approves the draft in a run that goes on
	// Fails when: the gate review asks in no words of its own, or the next run reads the old lessons after the yes
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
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
	ids, err := store.AddFeedback([]FeedbackRow{
		{Run: from.ID, Step: "plan", Kind: FeedbackComment, Value: json.RawMessage(`"Name the source."`), Author: Author{Kind: AuthorPerson}}})
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t,
		standInReply{Tool: "newLesson", Input: fmt.Sprintf(`{"observed": "No source.", "why": "Nobody can check it.", "scope": "Each report.", "records": [%q], "text": "Name the source.", "expects": "A link."}`, ids[0])},
		standInReply{Text: "I gave my decision."})
	dir, err := filepath.Abs("../../workflows/recall")
	if err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(dir)
	if err != nil {
		t.Fatal(err)
	}
	runner := testRunner(t, model.URL, store)
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	const name = "deep-research-lessons"
	newest := func() BoundMemory {
		t.Helper()
		m, err := store.BindMemory(wf.Topology, "recall", name, 0)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	bound := map[string]BoundMemory{"recall": newest()}
	frozen, found, err := store.Freeze("deep-research", bound)
	if err != nil || !found {
		t.Fatalf("the store froze no snapshot: found %v, %v", found, err)
	}
	first := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "deep-research"}`))
	first.Memory, first.Snapshot, first.Modules = bound, &frozen, wf.Modules
	if err := store.CreateRun(first); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	k := &Kernel{Store: store, Runner: runner, Artifacts: store.Artifacts}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}

	gates, err := store.WaitingGates()
	i := slices.IndexFunc(gates, func(g WaitingGate) bool { return g.Run == first.ID })
	if err != nil || i < 0 {
		t.Fatalf("the gates that wait are %+v, %v, want review of %s among them", gates, err, first.ID)
	}
	if g := gates[i]; g.Title != "deep-research: 1 new lesson. Is that right?" || !strings.Contains(g.Text, `"approve" makes them count`) {
		t.Errorf("the gate asks %q, %q", g.Title, g.Text)
	}
	if _, err := store.Abandon(first.ID, ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	second, err := store.GoOnFrom(GoOn{Run: first.ID, Step: "review"}, wf)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateRun(second); err != nil {
		t.Fatal(err)
	}
	if m := newest(); m.Revision != 0 {
		t.Errorf("before the yes a run gets revision %d, want none", m.Revision)
	}
	if _, err := store.AnswerGate(second.ID, GateAnswer{Method: MethodCommand, Answer: "approve"}); err != nil {
		t.Fatal(err)
	}
	if m := newest(); m.Revision != 1 {
		t.Errorf("after the yes a run gets revision %d, want 1", m.Revision)
	}
	// The first run read no lesson, so a new draft of it would drop this one.
	if _, err := store.GoOnFrom(GoOn{Run: first.ID, Step: "distill"}, wf); err == nil || !strings.Contains(err.Error(), "--memory recall="+name) {
		t.Errorf("to go on from distill gives %v, want a refusal that names --memory recall=%s", err, name)
	}
	if _, err := store.GoOnFrom(GoOn{Run: first.ID, Step: "distill", Memory: map[string]BoundMemory{"recall": newest()}}, wf); err != nil {
		t.Errorf("to go on from distill with the newest lessons: %v", err)
	}
}
