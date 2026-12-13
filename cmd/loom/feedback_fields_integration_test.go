//go:build integration

package main

import (
	"strings"
	"testing"
)

// These tests start a run of a real workflow folder of the repo. They never
// serve it, so they call no model.

func checkDeclaredFields(t *testing.T, workflow string) {
	t.Helper()
	workflowFoldersEnv(t)
	id := strings.TrimSpace(loom(t, "start", workflow, "why is the sky blue?"))
	checkFieldsOutput(t, "the fields of "+workflow, loom(t, "feedback", "fields", id))
}

// The fields of a run are listed: workflows/stub is the real workflow
// folder that declares the scopes and the rating that the scenario names.
func TestFeedbackFieldsAreListed(t *testing.T) {
	checkDeclaredFields(t, "stub")
}

func TestFeedbackFieldsOfAnUnknownRunAreRefused(t *testing.T) {
	workflowFoldersEnv(t)
	got := loomFails(t, "feedback", "fields", "r-does-not-exist")
	mustContain(t, "the error", got, "r-does-not-exist")
}

func TestFeedbackFieldsOfAStubRunAreListed(t *testing.T) {
	checkDeclaredFields(t, "stub")
}

// The workflow is the folder workflows/deep-research (change
// migrate-workflows-to-manifests, slice S4).
func TestFeedbackFieldsOfADeepResearchRunAreListed(t *testing.T) {
	workflowFoldersEnv(t)
	id := strings.TrimSpace(loom(t, "start", "deep-research", "why is the sky blue?"))
	checkFieldsOutput(t, "the fields of deep-research", loom(t, "feedback", "fields", id))
}
