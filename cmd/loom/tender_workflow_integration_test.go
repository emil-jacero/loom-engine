//go:build integration

package main

import (
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the real module modules/tender on a local
// Dagger engine. They never serve it, as in cve_workflow_integration_test.go,
// so no step is launched and no model is called.

// tenderQuestion is a question of the form that the tender workflow takes:
// one JSON object with the id, the title, the text and the fields of one
// notice.
const tenderQuestion = `{"id": "449445-2026", "title": "Ireland: repair of the roof of a school", "text": "The buyer seeks a contractor to repair the roof of a primary school.", "fields": {"country": "IRL", "value-eur": 75000}}`

// startTenderRun starts a run of the tender workflow and returns its id. It
// fails the test when loom start prints no run id.
func startTenderRun(t *testing.T, args ...string) string {
	t.Helper()
	id := startRun(t, append(append([]string{"tender"}, args...), tenderQuestion)...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of tender printed no run id: %q", id)
	}
	return id
}

// Scenario: A run of the tender workflow starts.
// Done when: on a local engine, loom start modules/tender creates a run of
// the workflow tender-sort.
func TestTenderWorkflowRunStarts(t *testing.T) {
	realModulesEnv(t)
	id := startTenderRun(t)
	status := loom(t, "status")
	var line string
	for l := range strings.SplitSeq(status, "\n") {
		if strings.HasPrefix(l, id) {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("loom status does not list the run %s:\n%s", id, status)
	}
	if !slices.Contains(tokens(line), "tender-sort") {
		t.Errorf("loom status does not show the run %s with the workflow tender-sort: %q", id, line)
	}
}

// Scenario: The field of the bin is listed.
// Done when: loom feedback fields lists the field bin of bin.json with its
// four values.
func TestTenderWorkflowFieldOfTheBinIsListed(t *testing.T) {
	realModulesEnv(t)
	id := startTenderRun(t)
	got := loom(t, "feedback", "fields", id)
	art := strings.Index(got, "bin.json")
	if art < 0 {
		t.Fatalf("loom feedback fields does not name bin.json:\n%s", got)
	}
	under := got[art+len("bin.json"):]
	// The lines under bin.json end where the next artifact starts.
	if n := strings.Index(under, "\nartifact "); n >= 0 {
		under = under[:n]
	}
	var values []string
	found := false
	for l := range strings.SplitSeq(under, "\n") {
		w := tokens(l)
		at := slices.Index(w, "bin")
		if at < 0 {
			continue
		}
		found = true
		values = w[at+1:]
		break
	}
	if !found {
		t.Fatalf("loom feedback fields names no field bin under bin.json:\n%s", got)
	}
	slices.Sort(values)
	if want := []string{"alder", "birch", "cedar", "maple"}; !slices.Equal(values, want) {
		t.Errorf("the field bin has the values %v, want %v:\n%s", values, want, got)
	}
}

// Scenario: A run binds the slot recall.
// Done when: a run started with --slot recall=<name> names the slot.
//
// The project artifact team-lessons has one revision by a person, which
// counts, so the run binds revision 1 with its digest.
func TestTenderWorkflowRunBindsTheSlotRecall(t *testing.T) {
	realModulesEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startTenderRun(t, "--slot", "recall=team-lessons")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}
