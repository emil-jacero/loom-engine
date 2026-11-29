//go:build integration

package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These tests start a run of the real module modules/choice on a local
// Dagger engine. They never serve it, as in
// feedback_fields_integration_test.go, so no step is launched and no model
// is called.

// choiceQuestion is a question of the form that the choice workflow takes:
// one JSON object with a question text and lettered options.
const choiceQuestion = `{"question": "Where does the list of runs live?", "options": {"a": "In the store.", "b": "In a file of its own.", "c": "In memory."}}`

// startChoiceRun starts a run of the choice workflow and returns its id. It
// fails the test when loom start prints no run id.
func startChoiceRun(t *testing.T, args ...string) string {
	t.Helper()
	id := startRun(t, append(append([]string{"choice"}, args...), choiceQuestion)...)
	if !strings.HasPrefix(id, "r-") {
		t.Fatalf("loom start of choice printed no run id: %q", id)
	}
	return id
}

// tokens splits a line into its words, so that a single letter is found as
// a value and not as a part of a word.
func tokens(line string) []string {
	return regexp.MustCompile(`[A-Za-z0-9_.-]+`).FindAllString(line, -1)
}

// Scenario: A run of the choice workflow starts.
// Done when: on a local engine, loom start modules/choice creates a run, and
// loom status shows the workflow choice.
func TestChoiceWorkflowRunStarts(t *testing.T) {
	realModulesEnv(t)
	id := startChoiceRun(t)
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
	if !slices.Contains(tokens(line), "choice") {
		t.Errorf("loom status does not show the run %s with the workflow choice: %q", id, line)
	}
}

// Scenario: The field of the letter is listed.
// Done when: loom feedback fields lists the field choice of answer.json with
// its four letters.
func TestChoiceWorkflowFieldOfTheLetterIsListed(t *testing.T) {
	realModulesEnv(t)
	id := startChoiceRun(t)
	got := loom(t, "feedback", "fields", id)
	art := strings.Index(got, "answer.json")
	if art < 0 {
		t.Fatalf("loom feedback fields does not name answer.json:\n%s", got)
	}
	var field string
	for l := range strings.SplitSeq(got[art+len("answer.json"):], "\n") {
		if slices.Contains(tokens(l), "choice") {
			field = l
			break
		}
	}
	if field == "" {
		t.Fatalf("loom feedback fields names no field choice under answer.json:\n%s", got)
	}
	var letters []string
	for _, w := range tokens(field) {
		if len(w) == 1 {
			letters = append(letters, w)
		}
	}
	slices.Sort(letters)
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(letters, want) {
		t.Errorf("the field choice has the values %v, want %v: %q", letters, want, field)
	}
}

// Scenario: A run binds the slot recall.
// Done when: a run started with --slot recall=<name> names the slot.
func TestChoiceWorkflowRunBindsTheSlotRecall(t *testing.T) {
	realModulesEnv(t)
	byPerson(t, "team-lessons", firstTeamLessons, "The first lessons.")
	id := startChoiceRun(t, "--slot", "recall=team-lessons")
	mustNameRevision(t, slotLine(t, id, "team-lessons"), "1", firstTeamLessonsDigest)
}
