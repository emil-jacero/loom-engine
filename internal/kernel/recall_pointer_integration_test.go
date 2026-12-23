//go:build integration

package kernel

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// This test is the boundary of slice S6 of the change outside-kinds between
// the kernel, which writes a snapshot folder with a pointer among the
// revisions, and the step distill of workflows/recall, which reads it. It
// proves that both sides use the same field for the storage kind. The setup
// is the one of recall_integration_test.go, with a stand-in for the model.

func TestDistillSkipsAPointerInTheFolderThatTheKernelWrote(t *testing.T) {
	// Scenario: A pointer among the revisions is skipped
	// Scenario: A pointer has no file in the folder
	// Fails when: the kernel writes no folder because revision 2 is a git commit, or the step distill reads the storage kind under another field than the kernel writes and ends as invalid, or the new lesson gets another id than lesson-5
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
	records, err := store.AddFeedback([]FeedbackRow{
		{Run: from.ID, Step: "plan", Kind: FeedbackComment, Value: json.RawMessage(`"Name the primary source of each claim."`), Author: Author{Kind: AuthorPerson}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Revision 1 holds lesson-1 to lesson-4, and revision 2 is a git commit
	// at a place that does not exist.
	const sampleRevision1 = "testdata/sample-snapshot/artifacts/5e8737e08c542990cf698d1e2e5ec230554595001b6c0db8ab90c7730891b0da"
	lessons, err := os.ReadFile(sampleRevision1)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := store.Artifacts.Put(lessons)
	if err != nil {
		t.Fatal(err)
	}
	const name = "deep-research-lessons"
	for _, v := range []Revision{
		{Artifact: name, Digest: digest, MediaType: "application/json", Why: "The first lessons."},
		{Artifact: name, Digest: "c0ffee00aa11bb22cc33dd44ee55ff6677889900", MediaType: "text/x-git-commit", Why: "The lessons of the tool.",
			StorageKind: StorageGit, Place: "file:///no/such/place/tool.git", Source: "git+file:///no/such/place/tool.git@main"},
	} {
		if _, err := store.AddPersonRevision(v); err != nil {
			t.Fatal(err)
		}
	}

	// The recall run on revision 1, created as loom start creates it.
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	model := newModelStandIn(t,
		standInReply{Tool: "keep", Input: `{"lesson": "lesson-1"}`},
		standInReply{Tool: "keep", Input: `{"lesson": "lesson-2"}`},
		standInReply{Tool: "keep", Input: `{"lesson": "lesson-3"}`},
		standInReply{Tool: "keep", Input: `{"lesson": "lesson-4"}`},
		standInReply{Tool: "newLesson", Input: fmt.Sprintf(`{"observed": "The report named no source for its claims.",
			"why": "A reader cannot check a claim with no source.", "scope": "Each report of deep-research.", "records": [%q],
			"text": "Give each claim a link to its primary source.", "expects": "Each claim has a link to its primary source."}`, records[0])},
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
		t.Fatal(err)
	}
	runner := Dagger{Proxy: proxy}
	if err := runner.SettleBuiltinTools(&wf.Topology); err != nil {
		t.Fatal(err)
	}
	memory, err := store.BindMemory(wf.Topology, "recall", name, 1)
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

	step, ok := wf.Topology.Step(run.State)
	if !ok || step.ID != "distill" {
		t.Fatalf("the recall run is at %q, want the step distill", run.State)
	}
	bundle, err := store.Bundle(run)
	if err != nil {
		t.Fatal(err)
	}
	folder, remove, err := (&Kernel{Store: store}).snapshotFolder(run, step)
	if err != nil {
		t.Fatalf("the kernel wrote no snapshot folder: %v", err)
	}
	defer remove()

	out, err := runner.Launch(ctx, wf.Dir, step, bundle, folder)
	if err != nil {
		t.Fatal(err)
	}
	env, err := ParseEnvelope(out)
	if err != nil {
		t.Fatal(err)
	}
	if env.Outcome != Done {
		t.Fatalf("distill ended as %s, want done: %s", env.Outcome, env.Error)
	}
	at := slices.IndexFunc(env.Artifacts, func(a Artifact) bool { return a.Name == "lessons.json" })
	if at < 0 {
		t.Fatalf("the envelope holds no lessons.json: %+v", env.Artifacts)
	}
	var next struct {
		Lessons []struct {
			ID string `json:"id"`
		} `json:"lessons"`
	}
	if err := json.Unmarshal([]byte(env.Artifacts[at].Content), &next); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range next.Lessons {
		ids = append(ids, l.ID)
	}
	if want := []string{"lesson-1", "lesson-2", "lesson-3", "lesson-4", "lesson-5"}; !slices.Equal(ids, want) {
		t.Errorf("lessons.json holds the lessons %v, want %v", ids, want)
	}
}
