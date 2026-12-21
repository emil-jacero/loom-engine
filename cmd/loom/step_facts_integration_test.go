//go:build integration

package main

import (
	"strings"
	"testing"
)

// The integration test of slice S5 of the change artifact-model: the step
// write of the real stub workflow sets the fact workflow on report.md. It
// runs workflows/stub on a local Dagger engine and calls no model.

func TestTheReportOfAStubRunHasTheFactWorkflow(t *testing.T) {
	// Scenario: The report of a stub run has the fact
	// Fails when: after a run of workflows/stub ends, loom artifact facts <run>/report.md shows no fact workflow, or another value than stub.
	stubManifestEnv(t)
	id := strings.TrimSpace(loom(t, "start", "stub", "Why is the sky blue?"))
	loom(t, "serve", "--drain")
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	if status := loom(t, "status", id); !strings.Contains(status, "status    delivered") {
		t.Fatalf("the run did not end as delivered:\n%s", status)
	}

	facts := factsOf(factsLines(t, id+"/report.md"))

	if facts["workflow"] != "stub" {
		t.Errorf("the fact workflow is %q, want stub (all: %v)", facts["workflow"], facts)
	}
}
