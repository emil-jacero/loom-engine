package kernel

import (
	"maps"
	"slices"
	"testing"
)

// The store tests of slice S6 of the change artifact-model: RunRevisions
// returns each revision that a step of a run wrote, in the order of the
// writes, with its facts. Each test runs the kernel loop with the fake
// runner on a real SQLite file in a temporary folder.

// sourcesJSON is the artifact sources.json, a source file of the report.
const sourcesJSON = `{"name": "sources.json", "media_type": "application/json", "content": "[\"https://example.org/sky\"]", "why": "The sources of the report."}`

// twicePlanManifest has a step scope that writes plan.md, and a gate that
// can send the run back to it.
const twicePlanManifest = `{
  "schema": "loom.workflow/v1",
  "name": "twice",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "write", "revise": "scope"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// planReply is a done envelope of the step scope with plan.md.
func planReply(content string) reply {
	return withArtifacts(`{"name": "plan.md", "media_type": "text/markdown", "content": "` + content + `", "why": "The plan for the question."}`)
}

// runRevisions returns the revisions that the run wrote.
func runRevisions(t *testing.T, h *harness, runID string) []Revision {
	t.Helper()
	revs, err := h.store.RunRevisions(runID)
	if err != nil {
		t.Fatal(err)
	}
	return revs
}

// revisionKey is the part of a revision that the tests of the list compare.
type revisionKey struct {
	Artifact  string
	Number    int
	Step      string
	MediaType string
}

func keysOf(revs []Revision) []revisionKey {
	var keys []revisionKey
	for _, v := range revs {
		keys = append(keys, revisionKey{v.Artifact, v.Number, v.Step, v.MediaType})
	}
	return keys
}

func mustHoldRevisions(t *testing.T, got []Revision, want []revisionKey) {
	t.Helper()
	if keys := keysOf(got); !slices.Equal(keys, want) {
		t.Errorf("RunRevisions gives\n%+v\nwant\n%+v", keys, want)
	}
}

func TestRunRevisionsHoldsTheRevisionsThatAStepWrote(t *testing.T) {
	// Scenario: The revisions that a run wrote
	// Fails when: RunRevisions of a run whose step write returned report.md and sources.json does not give revision 1 of each, report.md first, with the step write and its media type.
	h, r := factsRun(t, withArtifacts(reportWith(""), sourcesJSON))

	revs := runRevisions(t, h, r.ID)

	mustHoldRevisions(t, revs, []revisionKey{
		{r.ID + "/report.md", 1, "write", "text/markdown"},
		{r.ID + "/sources.json", 1, "write", "application/json"},
	})
}

func TestRunRevisionsHoldsAPlanThatIsWrittenTwiceTwice(t *testing.T) {
	// Scenario: A plan that is written twice has two lines
	// Fails when: RunRevisions of a run whose step scope returned plan.md twice does not give revision 1 and then revision 2 of <run>/plan.md.
	h := newHarness(t, topology(t, twicePlanManifest), map[string][]reply{
		"scope": {planReply("# Plan one"), planReply("# Plan two")},
	})
	r := h.start()
	h.drain()
	h.answer(r.ID, "revise", "narrower")
	h.drain()

	revs := runRevisions(t, h, r.ID)

	mustHoldRevisions(t, revs, []revisionKey{
		{r.ID + "/plan.md", 1, "scope", "text/markdown"},
		{r.ID + "/plan.md", 2, "scope", "text/markdown"},
	})
}

func TestRunRevisionsHoldsARevisionThatTheRunWroteToAProjectArtifact(t *testing.T) {
	// Scenario: A revision that a run wrote to a project artifact
	// Fails when: RunRevisions of a run whose step scope wrote revision 3 of team-lessons through its memory does not give revision 3 with the step scope, or also gives revisions 1 and 2, which a person wrote.
	h, r := writeRun(t, "team-lessons", 2, throughMemory(lessonsThrough))

	revs := runRevisions(t, h, r.ID)

	mustHoldRevisions(t, revs, []revisionKey{{"team-lessons", 3, "scope", "application/json"}})
}

func TestRunRevisionsHoldsNoRevisionOfAnotherRun(t *testing.T) {
	// Scenario: The revisions that a run wrote (another run writes the same name)
	// Fails when: RunRevisions of one run gives the revision of report.md that another run wrote.
	h := newHarness(t, topology(t, factsManifest), map[string][]reply{"write": {withArtifacts(reportWith(""))}})
	one := h.start()
	h.start()
	h.drain()

	revs := runRevisions(t, h, one.ID)

	mustHoldRevisions(t, revs, []revisionKey{{one.ID + "/report.md", 1, "write", "text/markdown"}})
}

func TestRunRevisionsHoldsTheFactsOfEachRevision(t *testing.T) {
	// Scenario: The revisions that a run wrote (with the facts, as the interface sheet says)
	// Fails when: the revision of report.md that RunRevisions gives lacks the fact topic with the value sky that the step set.
	h, r := factsRun(t, withArtifacts(reportWith(`{"topic": "sky"}`)))

	revs := runRevisions(t, h, r.ID)

	if len(revs) != 1 {
		t.Fatalf("RunRevisions gives %d revisions, want 1: %+v", len(revs), revs)
	}
	if want := map[string]string{"topic": "sky"}; !maps.Equal(revs[0].Facts, want) {
		t.Errorf("the revision of report.md has the facts %v, want %v", revs[0].Facts, want)
	}
}

func TestRunRevisionsOfARunThatWroteNothingIsEmpty(t *testing.T) {
	// Scenario: A run with no artifact
	// Fails when: RunRevisions of a run whose step returned no artifact fails, or gives a revision.
	h, r := factsRun(t, withArtifacts())

	revs := runRevisions(t, h, r.ID)

	if len(revs) != 0 {
		t.Errorf("RunRevisions gives %+v, want none", revs)
	}
}
