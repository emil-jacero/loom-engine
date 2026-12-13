//go:build integration

package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the real module modules/recall on a local
// Dagger engine. They never serve it, as in
// choice_workflow_integration_test.go, so no step is launched and no model
// is called.

// statusLine returns the one line of loom status <run> whose first word is
// the given word, split into its words. It fails the test when there is not
// exactly one.
func statusLine(t *testing.T, id, word string) []string {
	t.Helper()
	var lines [][]string
	for line := range strings.SplitSeq(loom(t, "status", id), "\n") {
		if w := tokens(line); len(w) > 0 && w[0] == word {
			lines = append(lines, w)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("loom status %s prints %d lines that start with %s, want 1:\n%s", id, len(lines), word, loom(t, "status", id))
	}
	return lines[0]
}

// Scenario: A run starts with a new name for its lessons.
// Done when: on a local engine, loom start modules/recall <workflow that
// has a run> --slot recall=<new name> creates a run, and loom status <run>
// shows the workflow recall, the state distill, the slot recall with that
// name and no revision, and the snapshot line with the named workflow.
//
// The workflow to learn from is the real choice workflow, the folder
// workflows/choice: one run of it is started and never served. The store
// under LOOM_HOME is new, so no project artifact has the name new-lessons.
func TestRecallWorkflowRunStartsWithANewNameForItsLessons(t *testing.T) {
	realModulesEnv(t)
	t.Setenv("LOOM_WORKFLOWS", filepath.Join(choiceRepoRoot(t), "workflows"))
	startChoiceRun(t, "choice")

	id := startRun(t, "recall", "choice", "--slot", "recall=new-lessons")
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of recall printed no run id: %q", id)
	}

	if got, want := statusLine(t, id, "workflow"), []string{"workflow", "recall"}; !slices.Equal(got, want) {
		t.Errorf("loom status shows the workflow line %q, want %q", got, want)
	}
	if got, want := statusLine(t, id, "state"), []string{"state", "distill"}; !slices.Equal(got, want) {
		t.Errorf("loom status shows the state line %q, want %q", got, want)
	}

	slot := statusLine(t, id, "slot")
	if !slices.Contains(slot, "recall") || !slices.Contains(slot, "new-lessons") {
		t.Errorf("the slot line does not name the slot recall and the name new-lessons: %q", slot)
	}
	// A bound revision has a digest.
	if slices.Contains(slot, "digest") {
		t.Errorf("the slot line names a revision, want none: %q", slot)
	}
	if !slices.Contains(slot, "no") || !slices.Contains(slot, "revision") {
		t.Errorf("the slot line does not say that new-lessons has no revision: %q", slot)
	}

	snapshot := statusLine(t, id, "snapshot")
	if len(snapshot) < 2 || snapshot[1] != "choice" {
		t.Errorf("the snapshot line does not name the workflow choice: %q", snapshot)
	}
}
