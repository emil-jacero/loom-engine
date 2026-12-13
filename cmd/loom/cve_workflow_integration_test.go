//go:build integration

package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the real module modules/cve on a local Dagger
// engine. They never serve it, as in feedback_fields_integration_test.go,
// so no step is launched and no model is called.

// tokens splits a line into its words, so that a single token is found as
// a value and not as a part of a word.
func tokens(line string) []string {
	return regexp.MustCompile(`[A-Za-z0-9_.-]+`).FindAllString(line, -1)
}

// cveQuestion is a question of the form that the CVE workflow takes: one
// JSON object with the id, the title and the text of one CVE.
const cveQuestion = `{"id": "CVE-2026-1234", "title": "libexample: heap overflow in the parser of headers", "text": "A flaw was found in libexample. A crafted header can overflow a buffer on the heap of the parser."}`

// startCVERun starts a run of the CVE workflow and returns its id. It fails
// the test when loom start prints no run id.
func startCVERun(t *testing.T, args ...string) string {
	t.Helper()
	id := startRun(t, append(append([]string{"cve"}, args...), cveQuestion)...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of cve printed no run id: %q", id)
	}
	return id
}

// Scenario: A run of the CVE workflow starts.
// Done when: on a local engine, loom start modules/cve creates a run, and
// loom status shows the workflow cve-severity.
func TestCVEWorkflowRunStarts(t *testing.T) {
	realModulesEnv(t)
	id := startCVERun(t)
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
	if !slices.Contains(tokens(line), "cve-severity") {
		t.Errorf("loom status does not show the run %s with the workflow cve-severity: %q", id, line)
	}
}

// Scenario: The field of the severity is listed.
// Done when: loom feedback fields lists the field severity of rating.json
// with its four values.
func TestCVEWorkflowFieldOfTheSeverityIsListed(t *testing.T) {
	realModulesEnv(t)
	id := startCVERun(t)
	got := loom(t, "feedback", "fields", id)
	art := strings.Index(got, "rating.json")
	if art < 0 {
		t.Fatalf("loom feedback fields does not name rating.json:\n%s", got)
	}
	under := got[art+len("rating.json"):]
	// The lines under rating.json end where the next artifact starts.
	if n := strings.Index(under, "\nartifact "); n >= 0 {
		under = under[:n]
	}
	var values []string
	found := false
	for l := range strings.SplitSeq(under, "\n") {
		w := tokens(l)
		at := slices.Index(w, "severity")
		if at < 0 {
			continue
		}
		found = true
		values = w[at+1:]
		break
	}
	if !found {
		t.Fatalf("loom feedback fields names no field severity under rating.json:\n%s", got)
	}
	slices.Sort(values)
	if want := []string{"critical", "important", "low", "moderate"}; !slices.Equal(values, want) {
		t.Errorf("the field severity has the values %v, want %v:\n%s", values, want, got)
	}
}

// Scenario: A run binds the slot recall.
// Done when: a run started with --slot recall=<name> names the slot.
//
// The project artifact team-lessons has one revision by a person, which
// counts, so the run binds revision 1 with its digest.
func TestCVEWorkflowRunBindsTheSlotRecall(t *testing.T) {
	realModulesEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startCVERun(t, "--slot", "recall=team-lessons")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}
