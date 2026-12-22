package main

import "testing"

// The command tests of slice S2 of the change run-inputs: the frozen file of
// a run with a snapshot is the artifact <run>/snapshot of the run. They use
// the environment of the snapshot tests, where the workflow recall learns
// from the workflow deep-research. The tests of loom artifact list --run are
// in run_artifacts_test.go.

func TestTheFrozenFileOfARunIsShownByItsAddress(t *testing.T) {
	// Scenario: The frozen file is shown by its address
	// Fails when: loom artifact show loom:<run>/snapshot fails, or prints anything other than the bytes of the frozen file that loom status <run> names, such as its digest or the JSON in another form
	w := snapshotEnv(t)
	commentOn(t, atGate(t, researchModule, skyQuestion), "plan.md", "too broad")
	id := startRun(t, learnModule, "deep-research")
	mustShow(t, "loom:"+id+"/snapshot", w.frozen(t, id).content)
}

func TestTheFactsOfTheSnapshotOfARun(t *testing.T) {
	// Scenario: The frozen file is shown by its address
	// Fails when: loom artifact facts <run>/snapshot shows another digest than loom status <run> prints, another maker than person, another media type than application/json, a run or a step, or a why that does not name the workflow to learn from
	w := snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, "deep-research")
	digest := w.frozen(t, id).mustBeStoredUnderItsDigest(t, w)
	mustBeTakenIn(t, id, "snapshot", "application/json", digest, "deep-research")
}

func TestTheWhyOfASnapshotNamesTheWorkflowToLearnFrom(t *testing.T) {
	// Scenario: The frozen file is shown by its address (the rule: the why names the workflow to learn from, here the workflow of the run itself)
	// Fails when: the why of the snapshot of a run that learns from recall names no workflow, or always the same one
	w := snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	startRun(t, learnModule, "deep-research")
	id := startRun(t, learnModule, "recall")
	digest := w.frozen(t, id).mustBeStoredUnderItsDigest(t, w)
	mustBeTakenIn(t, id, "snapshot", "application/json", digest, "recall")
}

func TestALaterRunHasASnapshotOfItsOwn(t *testing.T) {
	// Scenario: The frozen file is shown by its address (the rule: the frozen file of a run is revision 1 of its own artifact)
	// Fails when: a later run that learns from the same workflow changes what loom artifact show prints for the snapshot of the first run, adds a revision to it, or shows the file of the first run as its own
	w := snapshotEnv(t)
	listed := atGate(t, researchModule, skyQuestion)
	first := startRun(t, learnModule, "deep-research")
	firstFile := w.frozen(t, first).content
	commentOn(t, listed, "plan.md", "too broad")
	second := startRun(t, learnModule, "deep-research")
	secondFile := w.frozen(t, second).content
	if firstFile == secondFile {
		t.Fatal("the two runs froze the same file, and the test needs two")
	}
	mustShow(t, first+"/snapshot", firstFile)
	mustShow(t, second+"/snapshot", secondFile)
	for _, id := range []string{first, second} {
		if got := revisionCount(t, id+"/snapshot"); got != 1 {
			t.Errorf("%s/snapshot has %d revisions, want 1", id, got)
		}
	}
}

func TestARunWithNoSnapshotHasNoSnapshotArtifact(t *testing.T) {
	// Scenario: A run with no snapshot has no such artifact
	// Guard: before the change no run has the artifact.
	// Fails when: a start of a workflow with no snapshot block adds the artifact <run>/snapshot, also when its question is the name of a workflow that has a run, or the error of loom artifact show does not name the artifact
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	for name, question := range map[string]string{
		"a question in words":              skyQuestion,
		"the name of a workflow with runs": "deep-research",
	} {
		t.Run(name, func(t *testing.T) {
			id := startRun(t, researchModule, question)
			mustContain(t, "the error", loomFails(t, "artifact", "show", id+"/snapshot"), id+"/snapshot")
		})
	}
}

func TestAStartThatCannotWriteItsSnapshotAddsNoRun(t *testing.T) {
	// Scenario: The frozen file is shown by its address (the rule: Loom adds the revision together with the run)
	// Fails when: a start whose revision of the snapshot cannot be written succeeds, or leaves the run, its start record or the revision of its question or its prompt in the store
	snapshotEnv(t)
	startRun(t, researchModule, skyQuestion)
	refuseInsert(t, "revisions", `NEW.artifact LIKE '%/snapshot'`)
	mustAddNothing(t, learnModule, "deep-research", "--prompt", sourcesPrompt)
}

func TestAStartThatCannotWriteTheRunAddsNoSnapshot(t *testing.T) {
	// Scenario: The frozen file is shown by its address (the rule: Loom adds the revision together with the run)
	// Guard: a start that cannot write its run adds nothing before the change either.
	// Fails when: a start whose row or start record cannot be written leaves a revision of its snapshot in the store
	for name, table := range map[string]string{"the row of the run": "runs", "the start record": "journal"} {
		t.Run(name, func(t *testing.T) {
			snapshotEnv(t)
			startRun(t, researchModule, skyQuestion)
			refuseInsert(t, table, "1")
			mustAddNothing(t, learnModule, "deep-research", "--prompt", sourcesPrompt)
		})
	}
}

func TestAStepCannotAddToTheSnapshotOfItsRun(t *testing.T) {
	// Scenario: The frozen file is shown by its address (the rule: the frozen file is revision 1, and the name snapshot belongs to Loom also in a run that took in a snapshot)
	// Fails when: a step that returns an artifact named snapshot adds a revision to the snapshot of its run or changes what loom artifact show prints for it, or its launch counts as one that worked
	w := snapshotEnv(t)
	w.setFile(t, learnModule, "distill.json", envelope(art{name: "snapshot", content: "By the step.", why: "The step returns it."}))
	startRun(t, researchModule, skyQuestion)
	id := startRun(t, learnModule, "deep-research")
	loom(t, "serve", "--drain")
	if got := len(retryReasons(t, id)); got != 2 {
		t.Errorf("the run has %d failed launches, want 2", got)
	}
	if got := revisionCount(t, id+"/snapshot"); got != 1 {
		t.Errorf("%s/snapshot has %d revisions, want 1", id, got)
	}
	mustShow(t, id+"/snapshot", w.frozen(t, id).content)
}
