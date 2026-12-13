//go:build integration

package kernel

import "testing"

// This test is the boundary of the step module sort of the workflow folder
// workflows/tender with the engine (change migrate-workflows-to-manifests,
// slice S2), as cve_integration_test.go is for rate, whose helpers it uses.
// The kernel loads the folder as loom start does, and launches the step sort
// on the local Dagger engine, which calls the function run of ./modules/sort.
// The model is a stand-in behind the proxy: its first reply calls the tool
// answer with the bin cedar and a reason. The reply is canned, so it says
// nothing about the prompt (docs/test-strategy.md).

// Requirement: The model answers through a tool with a schema (tender-workflow).
// Interface sheet: sort exposes run(bundle) and its model tool answer, and
// hides run from the model, as rate does.
func TestTenderSortAnswersThroughTheToolInOneModelCall(t *testing.T) {
	const question = `{"id": "449445-2026", "title": "Ireland: repair of the roof of a school", "text": "The buyer seeks a contractor to repair the roof of a primary school.", "fields": {"country": "IRL", "value-eur": 75000}}`
	const reason = "It is a notice for works."
	env, model := launchWithOneReply(t, "tender", "sort", bundleWithQuestion(t, question),
		standInReply{Tool: "answer", Input: `{"bin": "cedar", "reason": "` + reason + `"}`})

	// One model call is enough: the model is asked once, and the step ends
	// with the outcome done.
	if model.count() != 1 {
		t.Errorf("the model API got %d requests, want 1", model.count())
	}
	if env.Outcome != Done {
		t.Errorf("sort ended as %s, want done: %s", env.Outcome, env.Error)
	}

	// The model sees the functions of the module as tools, without run: the
	// one tool answer, with the two required texts bin and reason.
	mustOfferOnlyTheToolAnswer(t, env, model, "bin", "reason")
}
