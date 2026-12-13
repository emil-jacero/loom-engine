//go:build integration

package main

import (
	"strings"
	"testing"
)

// These tests start a run of a real workflow on a local Dagger engine, with the slot recall bound to a project artifact that a person
// made. They never serve the run, as in feedback_fields_integration_test.go,
// so no step is launched and no model is called.

// checkRecallSlot makes revision 1 of the project artifact team-lessons by
// hand, starts a run of a real workflow with --slot recall=team-lessons, and
// checks that loom status of the run names the slot recall. The caller sets
// the environment that the name of the workflow resolves in.
func checkRecallSlot(t *testing.T, workflow string) {
	t.Helper()
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startRun(t, workflow, "--slot", "recall=team-lessons", "why is the sky blue?")
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
	}
	mustContain(t, "the slot line of "+workflow, slotLine(t, id, "team-lessons"), "recall")
}

// Scenario: A run of the stub workflow takes the slot.
// Done when: loom start of the stub workflow with --slot recall=<project
// artifact> creates the run, and loom status <run> names the slot.
func TestWorkflowStubRunTakesTheSlotRecall(t *testing.T) {
	realModulesEnv(t)
	checkRecallSlot(t, "stub")
}

// Scenario: A run of the deep-research workflow takes the slot.
// Done when: loom start of the deep-research workflow with --slot
// recall=<project artifact> creates the run, and loom status <run> names the
// slot.
//
// The workflow is the folder workflows/deep-research (change
// migrate-workflows-to-manifests, slice S4). LOOM_MODULES is an empty
// folder, so the name deep-research can only resolve to that folder.
func TestWorkflowResearchRunTakesTheSlotRecall(t *testing.T) {
	workflowFoldersEnv(t)
	checkRecallSlot(t, "deep-research")
}
