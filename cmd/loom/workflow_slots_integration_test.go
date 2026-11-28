//go:build integration

package main

import (
	"strings"
	"testing"
)

// These tests start a run of a real workflow module on a local Dagger
// engine, with the slot recall bound to a project artifact that a person
// made. They never serve the run, as in feedback_fields_integration_test.go,
// so no step is launched and no model is called.

// checkRecallSlot makes revision 1 of the project artifact team-lessons by
// hand, starts a run of a real module with --slot recall=team-lessons, and
// checks that loom status of the run names the slot recall.
func checkRecallSlot(t *testing.T, module string) {
	t.Helper()
	realModulesEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startRun(t, module, "--slot", "recall=team-lessons", "why is the sky blue?")
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of %s printed no run id: %q", module, id)
	}
	mustContain(t, "the slot line of "+module, slotLine(t, id, "team-lessons"), "recall")
}

// Scenario: A run of the stub workflow takes the slot.
// Done when: loom start of the stub workflow with --slot recall=<project
// artifact> creates the run, and loom status <run> names the slot.
func TestWorkflowStubRunTakesTheSlotRecall(t *testing.T) {
	checkRecallSlot(t, "stub")
}

// Scenario: A run of the deep-research workflow takes the slot.
// Done when: loom start of the deep-research workflow with --slot
// recall=<project artifact> creates the run, and loom status <run> names the
// slot.
func TestWorkflowResearchRunTakesTheSlotRecall(t *testing.T) {
	checkRecallSlot(t, "research")
}
