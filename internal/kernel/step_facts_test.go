package kernel

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

// The tests of slice S5 of the change artifact-model: an artifact in the
// envelope of a step may hold facts. The kernel writes them with the
// revision, in the transaction of the end record, and the end record holds
// them. A fact that breaks a rule, or a value that is no text, makes the
// envelope invalid, so the launch fails and no revision is added.

// factsEnvelope is a done envelope whose one artifact report.md holds this
// JSON text as its field facts. An empty text gives no field facts.
func factsEnvelope(facts string) string {
	return `{"outcome": "done", "output": {"title": "sky"}, "artifacts": [` + reportWith(facts) + `]}`
}

// reportWith is the artifact report.md with this JSON text as its field
// facts, and with no field facts when the text is empty.
func reportWith(facts string) string {
	a := `{"name": "report.md", "media_type": "text/markdown", "content": "# Report\n", "why": "The report of the run."`
	if facts != "" {
		a += `, "facts": ` + facts
	}
	return a + "}"
}

// sourcesWith is the artifact sources.md, with facts as reportWith has them.
func sourcesWith(facts string) string {
	a := `{"name": "sources.md", "media_type": "text/markdown", "content": "# Sources\n", "why": "The sources of the report."`
	if facts != "" {
		a += `, "facts": ` + facts
	}
	return a + "}"
}

// mustRefuseEnvelopeFact parses src, wants it refused, and wants the reason to name
// the artifact report.md and the fact.
func mustRefuseEnvelopeFact(t *testing.T, src, fact string) {
	t.Helper()
	_, err := ParseEnvelope([]byte(src))
	if err == nil {
		t.Fatalf("ParseEnvelope accepted %s", src)
	}
	if !strings.Contains(err.Error(), "report.md") || !strings.Contains(err.Error(), fact) {
		t.Errorf("the reason does not name the artifact report.md and the fact %s: %v", fact, err)
	}
}

func TestParseEnvelopeKeepsTheFactsOfAnArtifact(t *testing.T) {
	// Scenario: A fact of a step is a fact of the revision
	// Fails when: ParseEnvelope drops the field facts of an artifact, or gives other facts than topic with the value sky.
	env, err := ParseEnvelope([]byte(factsEnvelope(`{"topic": "sky"}`)))
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"topic": "sky"}; !maps.Equal(env.Artifacts[0].Facts, want) {
		t.Errorf("report.md has the facts %v, want %v", env.Artifacts[0].Facts, want)
	}
}

func TestParseEnvelopeTakesAnArtifactWithNoFacts(t *testing.T) {
	// Scenario: An artifact with no facts is valid
	// Fails when: ParseEnvelope refuses an artifact with no field facts, or one with an empty object as its facts.
	for name, facts := range map[string]string{"no field facts": "", "an empty object": "{}"} {
		if _, err := ParseEnvelope([]byte(factsEnvelope(facts))); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParseEnvelopeRefusesAFactNameOfTheKernel(t *testing.T) {
	// Scenario: A fact name of the kernel fails the launch
	// Fails when: ParseEnvelope takes an artifact with the fact loom.maker, or its reason does not name report.md and loom.maker.
	mustRefuseEnvelopeFact(t, factsEnvelope(`{"loom.maker": "me"}`), "loom.maker")
}

func TestParseEnvelopeTakesANameThatOnlyLooksLikeOneOfTheKernel(t *testing.T) {
	// Scenario: A fact name of the kernel fails the launch (the edge inside the rule)
	// Fails when: ParseEnvelope refuses the names loom-maker and loomy, which do not start with loom., or drops them.
	want := map[string]string{"loom-maker": "me", "loomy": "yes"}
	env, err := ParseEnvelope([]byte(factsEnvelope(`{"loom-maker": "me", "loomy": "yes"}`)))
	if err != nil {
		t.Fatalf("ParseEnvelope refused names that do not start with loom.: %v", err)
	}
	if !maps.Equal(env.Artifacts[0].Facts, want) {
		t.Errorf("report.md has the facts %v, want %v", env.Artifacts[0].Facts, want)
	}
}

func TestParseEnvelopeRefusesAFactValueThatIsNoText(t *testing.T) {
	// Scenario: A fact value that is no text fails the launch
	// Fails when: ParseEnvelope takes a fact year whose value is a number, a boolean, null, a list or an object, or its reason does not name report.md and year.
	for name, value := range map[string]string{
		"a number":   `2026`,
		"a boolean":  `true`,
		"null":       `null`,
		"a list":     `["2026"]`,
		"an object":  `{"value": "2026"}`,
		"a fraction": `2026.5`,
	} {
		t.Run(name, func(t *testing.T) {
			mustRefuseEnvelopeFact(t, factsEnvelope(`{"year": `+value+`}`), "year")
		})
	}
}

func TestParseEnvelopeTakesAFactValueThatIsText(t *testing.T) {
	// Scenario: A fact value that is no text fails the launch (the edge inside the rule)
	// Fails when: ParseEnvelope refuses the fact year with the text "2026", or keeps another value than 2026.
	env, err := ParseEnvelope([]byte(factsEnvelope(`{"year": "2026"}`)))
	if err != nil {
		t.Fatalf("ParseEnvelope refused a value that is text: %v", err)
	}
	if got := env.Artifacts[0].Facts["year"]; got != "2026" {
		t.Errorf("the fact year is %q, want 2026", got)
	}
}

func TestParseEnvelopeRefusesAFactThatBreaksARule(t *testing.T) {
	// Scenario: none of its own: the requirement "A step sets facts on an
	// artifact that it returns" says that a fact that breaks the rule of a
	// fact name or of a fact value makes the envelope invalid.
	// Fails when: ParseEnvelope takes a fact that CheckFacts refuses, or its reason does not name report.md and the fact.
	for name, c := range map[string]struct{ facts, fact string }{
		"a name with a capital":      {`{"Topic": "sky"}`, "Topic"},
		"an empty value":             {`{"topic": ""}`, "topic"},
		"a value of two lines":       {`{"topic": "sky\nsea"}`, "topic"},
		"a value of 1001 characters": {`{"topic": "` + strings.Repeat("a", 1001) + `"}`, "topic"},
	} {
		t.Run(name, func(t *testing.T) {
			mustRefuseEnvelopeFact(t, factsEnvelope(c.facts), c.fact)
		})
	}
}

// factsManifest has one step, write, that goes on to deliver.
const factsManifest = `{
  "schema": "loom.workflow/v1",
  "name": "facts",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// factsRun runs factsManifest, whose step write gives these replies, until
// no run is ready.
func factsRun(t *testing.T, replies ...reply) (*harness, Run) {
	t.Helper()
	h := newHarness(t, topology(t, factsManifest), map[string][]reply{"write": replies})
	r := h.start()
	h.drain()
	return h, r
}

// withArtifacts is the done envelope of a launch with these artifacts, each
// a JSON object.
func withArtifacts(arts ...string) reply {
	return reply{out: `{"outcome": "done", "output": {"title": "sky"}, "artifacts": [` + strings.Join(arts, ", ") + `]}`}
}

// endRecordArtifacts returns the artifacts of the end record of the step
// write, by name, each as the JSON object that the journal holds.
func endRecordArtifacts(t *testing.T, h *harness, runID string) map[string]map[string]any {
	t.Helper()
	entries, err := h.store.Journal(runID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for _, e := range entries {
		if e.Event != EventStepEnd || e.Step != "write" {
			continue
		}
		var body struct {
			Artifacts []map[string]any `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			t.Fatal(err)
		}
		for _, a := range body.Artifacts {
			name, _ := a["name"].(string)
			out[name] = a
		}
	}
	return out
}

// kernelFactNames are the names of the facts that the kernel sets on a
// revision that a step returned, sorted.
var kernelFactNames = []string{"loom.digest", "loom.maker", "loom.media_type", "loom.run", "loom.step", "loom.storage_kind", "loom.time", "loom.why"}

func TestAFactOfAStepIsAFactOfTheRevision(t *testing.T) {
	// Scenario: A fact of a step is a fact of the revision
	// Fails when: the revision of report.md that the step write returned with the facts {"topic": "sky"} has no fact topic, or another value than sky.
	h, r := factsRun(t, withArtifacts(reportWith(`{"topic": "sky"}`)))

	revs := revisionsOf(t, h, r.ID+"/report.md")

	if len(revs) != 1 {
		t.Fatalf("report.md has %d revisions, want 1\nretries: %v", len(revs), retryReasons(t, h.store, r.ID))
	}
	if want := map[string]string{"topic": "sky"}; !maps.Equal(revs[0].Facts, want) {
		t.Errorf("revision 1 of report.md has the facts %v, want %v", revs[0].Facts, want)
	}
}

func TestAnArtifactWithNoFactsAddsARevisionWithTheFactsOfTheKernelOnly(t *testing.T) {
	// Scenario: An artifact with no facts is valid
	// Fails when: an artifact with no field facts fails the launch, adds no revision, or adds one with a fact other than those of the kernel.
	h, r := factsRun(t, withArtifacts(reportWith("")))

	revs := revisionsOf(t, h, r.ID+"/report.md")

	if len(revs) != 1 {
		t.Fatalf("report.md has %d revisions, want 1\nretries: %v", len(revs), retryReasons(t, h.store, r.ID))
	}
	if got := slices.Sorted(maps.Keys(revs[0].AllFacts())); !slices.Equal(got, kernelFactNames) {
		t.Errorf("revision 1 of report.md has the facts %v, want those of the kernel only, %v", got, kernelFactNames)
	}
}

func TestTheEndRecordHoldsTheFactsOfAnArtifact(t *testing.T) {
	// Scenario: The end record holds the facts
	// Fails when: the artifact report.md in the end record of the step write holds no field facts, or other facts than topic with the value sky.
	h, r := factsRun(t, withArtifacts(reportWith(`{"topic": "sky"}`)))

	report, ok := endRecordArtifacts(t, h, r.ID)["report.md"]

	if !ok {
		t.Fatalf("the end record of write holds no report.md\nretries: %v", retryReasons(t, h.store, r.ID))
	}
	facts, _ := report["facts"].(map[string]any)
	if len(facts) != 1 || facts["topic"] != "sky" {
		t.Errorf("the end record holds report.md as %v, want the facts {\"topic\": \"sky\"}", report)
	}
}

func TestTheEndRecordHoldsNoFactsForAnArtifactWithNone(t *testing.T) {
	// Scenario: The end record holds the facts (an artifact with none, as the interface sheet says)
	// Fails when: the end record of the step write gives sources.md, which has no facts, a field facts.
	h, r := factsRun(t, withArtifacts(reportWith(`{"topic": "sky"}`), sourcesWith("")))

	sources, ok := endRecordArtifacts(t, h, r.ID)["sources.md"]

	_, facts := sources["facts"]
	if !ok || facts {
		t.Errorf("the end record holds sources.md as %v (found %v), want it with no field facts", sources, ok)
	}
}

// mustFailTheLaunch wants the step write of r to have failed its launch
// with a reason that names report.md and the fact, and wants no revision of
// report.md.
func mustFailTheLaunch(t *testing.T, h *harness, r Run, fact string) {
	t.Helper()
	reasons := retryReasons(t, h.store, r.ID)
	if len(reasons) == 0 {
		t.Fatalf("the launch did not fail; journal: %v", h.events(r.ID))
	}
	if !strings.Contains(reasons[0], "report.md") || !strings.Contains(reasons[0], fact) {
		t.Errorf("the reason does not name report.md and the fact %s: %q", fact, reasons[0])
	}
	if revs := revisionsOf(t, h, r.ID+"/report.md"); len(revs) != 0 {
		t.Errorf("report.md has %d revisions, want none", len(revs))
	}
}

func TestAFactNameOfTheKernelFailsTheLaunch(t *testing.T) {
	// Scenario: A fact name of the kernel fails the launch
	// Fails when: a launch that returns report.md with the fact loom.maker does not fail, its reason does not name report.md and loom.maker, or a revision of report.md is added.
	bad := withArtifacts(reportWith(`{"loom.maker": "me"}`))
	h, r := factsRun(t, bad, bad)
	mustFailTheLaunch(t, h, r, "loom.maker")
}

func TestAFactValueThatIsNoTextFailsTheLaunch(t *testing.T) {
	// Scenario: A fact value that is no text fails the launch
	// Fails when: a launch that returns report.md with the facts {"year": 2026} does not fail, its reason does not name report.md and year, or a revision of report.md is added.
	bad := withArtifacts(reportWith(`{"year": 2026}`))
	h, r := factsRun(t, bad, bad)
	mustFailTheLaunch(t, h, r, "year")
}

func TestEachRevisionOfAStepHasItsOwnFacts(t *testing.T) {
	// Scenario: Each revision of a step has its own facts
	// Fails when: the fact topic of report.md, the first artifact, is missing from its revision, or also shows on the revision of sources.md, which has no facts.
	h, r := factsRun(t, withArtifacts(reportWith(`{"topic": "sky"}`), sourcesWith("")))

	report := revisionsOf(t, h, r.ID+"/report.md")
	sources := revisionsOf(t, h, r.ID+"/sources.md")

	if len(report) != 1 || len(sources) != 1 {
		t.Fatalf("report.md has %d revisions and sources.md %d, want 1 each\nretries: %v", len(report), len(sources), retryReasons(t, h.store, r.ID))
	}
	if want := map[string]string{"topic": "sky"}; !maps.Equal(report[0].Facts, want) {
		t.Errorf("the revision of report.md has the facts %v, want %v", report[0].Facts, want)
	}
	if len(sources[0].Facts) != 0 {
		t.Errorf("the revision of sources.md has the facts %v, want none", sources[0].Facts)
	}
}
