//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A run of workflows/recall on a day with no new comment and no new
// correction, from its start to its end: the kernel launches the real step
// distill and follows the real manifest. The stand-in for the model counts
// the requests.
func TestARecallRunWithNothingNewIsDeliveredAndLeavesTheLessons(t *testing.T) {
	// Scenario: A run with nothing new is delivered
	// Fails when: such a run ends as abandoned, waits at the gate review, asks the model, or writes a revision of the lessons
	dir := t.TempDir()
	store, err := OpenSQLite(filepath.Join(dir, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// The run to learn from, and its one comment, which the lessons name.
	topo, err := parseManifest([]byte(learnFromTopology))
	if err != nil {
		t.Fatal(err)
	}
	from := NewRun(NewRunID(), "workflows/toy", "0a", topo, []byte(`{"question": "why is the sky blue?"}`))
	if err := store.CreateRun(from); err != nil {
		t.Fatal(err)
	}
	ids, err := store.AddFeedback([]FeedbackRow{
		{Run: from.ID, Step: "plan", Kind: FeedbackComment, Value: json.RawMessage(`"A shorter plan."`), Author: Author{Kind: AuthorPerson}},
	})
	if err != nil {
		t.Fatal(err)
	}
	digest, err := store.Artifacts.Put(fmt.Appendf(nil, `{"lessons": [], "links": [], "set_aside": [{"record": %q, "reason": "It fits one plan only."}]}`, ids[0]))
	if err != nil {
		t.Fatal(err)
	}
	const name = "deep-research-lessons"
	if _, err := store.AddPersonRevision(Revision{Artifact: name, Digest: digest, MediaType: "application/json", Why: "The first lessons."}); err != nil {
		t.Fatal(err)
	}

	// The recall run, created as loom start creates it.
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t, standInReply{Text: "nobody asks"})
	wfDir, err := filepath.Abs("../../workflows/recall")
	if err != nil {
		t.Fatal(err)
	}
	wf, err := LoadWorkflow(wfDir)
	if err != nil {
		t.Fatal(err)
	}
	runner := testRunner(t, model.URL, store)
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	memory, err := store.BindMemory(wf.Topology, "recall", name, 0)
	if err != nil {
		t.Fatal(err)
	}
	bound := map[string]BoundMemory{"recall": memory}
	frozen, found, err := store.Freeze("deep-research", bound)
	if err != nil || !found {
		t.Fatalf("the store froze no snapshot of deep-research: found %v, %v", found, err)
	}
	run := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "deep-research"}`))
	run.Memory, run.Snapshot, run.Modules = bound, &frozen, wf.Modules
	if err := store.CreateRun(run); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	k := &Kernel{Store: store, Runner: runner, Artifacts: store.Artifacts}
	if err := k.Serve(ctx, 0, true); err != nil {
		t.Fatal(err)
	}

	ended, _, err := store.Get(run.ID)
	if err != nil || ended.Status != Delivered {
		entries, _ := store.Journal(run.ID)
		for _, e := range entries {
			if e.Event != "loom.outside_call" {
				t.Logf("%s %s %s %s", e.Event, e.Step, e.Attrs, e.Body)
			}
		}
		t.Fatalf("the run is %s at %s, want delivered (%v)", ended.Status, ended.State, err)
	}
	if n := model.count(); n != 0 {
		t.Errorf("the run made %d requests of a model, want none", n)
	}
	revisions, err := store.Revisions(name)
	if err != nil || len(revisions) != 1 || revisions[0].Digest != digest {
		t.Errorf("the lessons have the revisions %+v, want the one that was there (%v)", revisions, err)
	}
	says, err := store.RunRevisions(run.ID)
	if err != nil || len(says) != 1 {
		t.Fatalf("the run gave %+v, want the one sentence says (%v)", says, err)
	}
	text, err := os.ReadFile(store.Artifacts.Path(says[0].Digest))
	if want := `"No comment and no correction of the workflow deep-research is new, so deep-research-lessons stays as it is."`; err != nil || string(text) != want {
		t.Errorf("the run says %s, want %s (%v)", text, want, err)
	}
}
