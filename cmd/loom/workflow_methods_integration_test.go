//go:build integration

package main

import (
	"strings"
	"testing"
)

// These tests run the real workflow modules on a local Dagger engine. The
// stub calls no model, so a run of it may be served up to its plan gate. A
// run of the deep-research workflow is only started, as in
// feedback_fields_integration_test.go: its first step calls a model.

// stubRunAtPlanGate starts a run of the real stub module and serves it until
// it waits at the gate plan. It returns the output of loom status.
func stubRunAtPlanGate(t *testing.T) string {
	t.Helper()
	realModulesEnv(t)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")
	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	got := loom(t, "status", id)
	if !strings.Contains(got, "status    waiting") || !strings.Contains(got, "state     plan") {
		t.Fatalf("the run of the stub does not wait at the gate plan:\n%s", got)
	}
	return got
}

// underArtifact returns the lines that loom feedback fields prints under one
// artifact: from its own line to the next artifact.
func underArtifact(t *testing.T, fields, name string) string {
	t.Helper()
	head := "artifact " + name + "\n"
	at := strings.Index(fields, head)
	if at < 0 {
		t.Fatalf("the fields do not name the artifact %s:\n%s", name, fields)
	}
	rest := fields[at+len(head):]
	if next := strings.Index(rest, "\nartifact "); next >= 0 {
		rest = rest[:next]
	}
	return rest
}

// checkReportMethods starts a run of a real workflow and checks that its
// fields name the methods command and annotate under report.md, on one line.
// The caller sets the environment that the name of the workflow resolves in.
func checkReportMethods(t *testing.T, module string) {
	t.Helper()
	id := strings.TrimSpace(loom(t, "start", module, "why is the sky blue?"))
	fields := loom(t, "feedback", "fields", id)
	for line := range strings.SplitSeq(underArtifact(t, fields, "report.md"), "\n") {
		if commandWord.MatchString(line) && strings.Contains(line, "annotate") {
			return
		}
	}
	t.Errorf("the fields of %s do not name the methods command and annotate under report.md:\n%s", module, fields)
}

// Scenario: A run of the stub workflow shows the methods of its plan gate.
// Done when: loom status names the methods command and annotate for that gate.
func TestWorkflowStubPlanGateShowsItsMethods(t *testing.T) {
	got := stubRunAtPlanGate(t)
	for line := range strings.SplitSeq(got, "\n") {
		if strings.HasPrefix(line, "methods") && commandWord.MatchString(line) && strings.Contains(line, "annotate") {
			return
		}
	}
	t.Errorf("the status of the stub's plan gate names the methods command and annotate on no line:\n%s", got)
}

// Scenario: A run of the stub workflow lists its plan.
// Done when: a run of the stub workflow that waits at its plan gate lists the
// artifact plan.md.
func TestWorkflowStubRunListsItsPlan(t *testing.T) {
	got := stubRunAtPlanGate(t)
	for line := range strings.SplitSeq(got, "\n") {
		if strings.HasPrefix(line, "artifact  plan.md ") {
			return
		}
	}
	t.Errorf("the status of the stub's plan gate lists no artifact plan.md:\n%s", got)
}

// Scenario: A run of the stub workflow shows the methods of its report.
func TestWorkflowStubReportShowsItsMethods(t *testing.T) {
	realModulesEnv(t)
	checkReportMethods(t, "stub")
}

// Scenario: A run of the deep-research workflow shows the methods of its
// report.
//
// The workflow is the folder workflows/deep-research (change
// migrate-workflows-to-manifests, slice S4). LOOM_MODULES is an empty
// folder, so the name deep-research can only resolve to that folder.
func TestWorkflowResearchReportShowsItsMethods(t *testing.T) {
	workflowFoldersEnv(t)
	checkReportMethods(t, "deep-research")
}
