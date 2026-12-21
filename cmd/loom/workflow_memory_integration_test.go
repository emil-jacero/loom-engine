//go:build integration

package main

import (
	"strings"
	"testing"
)

// These tests start a run of a real workflow on a local Dagger engine, with
// the memory recall bound to a project artifact that a person made. They
// never serve the run, as in feedback_fields_integration_test.go, so no step
// is launched and no model is called.

// checkRecallMemory makes revision 1 of the project artifact team-lessons by
// hand, starts a run of a real workflow with --memory recall=team-lessons,
// and checks that loom status of the run names the memory recall. The caller
// sets the environment that the name of the workflow resolves in.
func checkRecallMemory(t *testing.T, workflow string) {
	t.Helper()
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startRun(t, workflow, "--memory", "recall=team-lessons", "why is the sky blue?")
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
	}
	mustContain(t, "the memory line of "+workflow, memoryLine(t, id, "team-lessons"), "memory", "recall")
}

// Done when: loom start of the stub workflow with --memory recall=<project
// artifact> creates the run, and loom status <run> names the memory.
func TestWorkflowStubRunTakesTheMemoryRecall(t *testing.T) {
	// Scenario: A run of the stub workflow takes the memory
	// Fails when: loom start stub does not take --memory recall=team-lessons,
	// or loom status names no memory recall.
	workflowFoldersEnv(t)
	checkRecallMemory(t, "stub")
}

// Done when: loom start of the deep-research workflow with --memory
// recall=<project artifact> creates the run, and loom status <run> names the
// memory.
//
// The workflow is the folder workflows/deep-research (change
// migrate-workflows-to-manifests, slice S4).
func TestWorkflowResearchRunTakesTheMemoryRecall(t *testing.T) {
	// Scenario: A run of the deep-research workflow takes the memory
	// Fails when: loom start deep-research does not take --memory
	// recall=team-lessons, or loom status names no memory recall.
	workflowFoldersEnv(t)
	checkRecallMemory(t, "deep-research")
}
