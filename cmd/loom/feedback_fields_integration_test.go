//go:build integration

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// These tests start a run of a real module on a local Dagger engine. They
// never serve it, so they call no model.

func realModulesEnv(t *testing.T) {
	t.Helper()
	modules, err := filepath.Abs("../../modules")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_MODULES", modules)
	t.Setenv("LOOM_DAGGER", "dagger")
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
}

func checkDeclaredFields(t *testing.T, module string) {
	t.Helper()
	realModulesEnv(t)
	id := strings.TrimSpace(loom(t, "start", module, "why is the sky blue?"))
	checkFieldsOutput(t, "the fields of "+module, loom(t, "feedback", "fields", id))
}

// The fields of a run are listed: the stub is the real module that declares
// the scopes and the rating that the scenario names.
func TestFeedbackFieldsAreListed(t *testing.T) {
	checkDeclaredFields(t, "stub")
}

func TestFeedbackFieldsOfAnUnknownRunAreRefused(t *testing.T) {
	realModulesEnv(t)
	got := loomFails(t, "feedback", "fields", "r-does-not-exist")
	mustContain(t, "the error", got, "r-does-not-exist")
}

func TestFeedbackFieldsOfAStubRunAreListed(t *testing.T) {
	checkDeclaredFields(t, "stub")
}

// The workflow is the folder workflows/deep-research (change
// migrate-workflows-to-manifests, slice S4). LOOM_MODULES is an empty folder,
// so the name deep-research can only resolve to that folder.
func TestFeedbackFieldsOfADeepResearchRunAreListed(t *testing.T) {
	workflowFoldersEnv(t)
	id := strings.TrimSpace(loom(t, "start", "deep-research", "why is the sky blue?"))
	checkFieldsOutput(t, "the fields of deep-research", loom(t, "feedback", "fields", id))
}
