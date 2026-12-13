//go:build integration

package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the workflow folder workflows/tender, as loom
// start does on a local machine (change migrate-workflows-to-manifests, slice
// S2). They never serve it, as in cve_workflow_integration_test.go, whose
// helpers they use, so no step is launched and no model is called. The
// launch of the step sort on the local Dagger engine is tested in
// internal/kernel/tender_integration_test.go.

// tenderQuestion is a question of the form that the tender workflow takes:
// one JSON object with the id, the title, the text and the fields of one
// notice.
const tenderQuestion = `{"id": "449445-2026", "title": "Ireland: repair of the roof of a school", "text": "The buyer seeks a contractor to repair the roof of a primary school.", "fields": {"country": "IRL", "value-eur": 75000}}`

// startTenderRun starts a run of the tender workflow, named as workflow, and
// returns its id. It fails the test when loom start prints no run id.
func startTenderRun(t *testing.T, workflow string, args ...string) string {
	t.Helper()
	id := startRun(t, append(append([]string{workflow}, args...), tenderQuestion)...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of %s printed no run id: %q", workflow, id)
	}
	return id
}

// Done when: loom check tender passes.
// Requirement: The tender workflow declares one step, its bin and its slot.
func TestTenderWorkflowPassesLoomCheck(t *testing.T) {
	workflowFoldersEnv(t)
	t.Setenv("LOOM_DAGGER", filepath.Join(t.TempDir(), "dagger-must-not-run"))
	out, err := runCheck(t, "tender")
	if err != nil {
		t.Fatalf("loom check tender failed: %v", err)
	}
	if !slices.Contains(tokens(out), "tender-sort") {
		t.Errorf("loom check tender does not name the workflow tender-sort: %q", out)
	}
}

// Requirement: The tender workflow declares one step, its bin and its slot.
// workflows/tender/workflow.json is a loom.workflow/v1 manifest named
// tender-sort, with the entry sort, one agent step sort on ./modules/sort
// that goes on done to deliver, no gate, and the slot recall with a
// description.
func TestTenderWorkflowManifestDeclaresOneStepAndTheSlotRecall(t *testing.T) {
	mustBeOneStepManifest(t, "tender", "tender-sort", "sort")
}

// Scenario: A run of the tender workflow starts.
// Done when: on a local engine, loom start workflows/tender and loom start
// tender each create a run, and loom status shows it with the workflow
// tender-sort.
func TestTenderWorkflowRunStarts(t *testing.T) {
	for _, workflow := range []string{"workflows/tender", "tender"} {
		t.Run(strings.ReplaceAll(workflow, "/", "_"), func(t *testing.T) {
			workflowFoldersEnv(t)
			id := startTenderRun(t, workflow)
			line := statusLineOf(t, id)
			if !slices.Contains(tokens(line), "tender-sort") {
				t.Errorf("loom status does not show the run %s with the workflow tender-sort: %q", id, line)
			}
		})
	}
}

// Scenario: The field of the bin is listed.
// Done when: loom feedback fields lists the field bin of bin.json with its
// four values.
func TestTenderWorkflowFieldOfTheBinIsListed(t *testing.T) {
	workflowFoldersEnv(t)
	id := startTenderRun(t, "tender")
	got := loom(t, "feedback", "fields", id)
	values := fieldValues(t, got, "bin.json", "bin")
	if want := []string{"alder", "birch", "cedar", "maple"}; !slices.Equal(values, want) {
		t.Errorf("the field bin has the values %v, want %v:\n%s", values, want, got)
	}
}

// Scenario: A run binds the slot recall.
// Done when: a run started with --slot recall=<name> names the slot with the
// project artifact and its revision.
//
// The project artifact team-lessons has one revision by a person, which
// counts, so the run binds revision 1 with its digest.
func TestTenderWorkflowRunBindsTheSlotRecall(t *testing.T) {
	workflowFoldersEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startTenderRun(t, "tender", "--slot", "recall=team-lessons")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}

// Done when: modules/tender is gone, and dagger.toml names no scope for it.
func TestTenderWorkflowLegacyModuleIsGone(t *testing.T) {
	mustBeGoneWithItsScope(t, "tender")
}
