package main

import "testing"

// The command tests of slice S5 of the change artifact-model: loom artifact
// facts shows the facts of a revision that a step returned, those of the
// kernel and those that the step set. Each test runs the command entry with
// the stand-in for dagger, a real store and real files in a temporary
// LOOM_HOME.

// writeTopology has one step, write, that goes on to deliver.
const writeTopology = `{
  "schema": "loom.workflow/v1",
  "name": "write-only",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// runWrite starts a run of writeTopology whose step write returns report.md
// with this JSON text as its field facts, or with no field facts when the
// text is empty, serves the run to its end, and returns its id.
func runWrite(t *testing.T, facts string) string {
	t.Helper()
	report := `{"name": "report.md", "media_type": "text/markdown", "content": "# Report\n", "why": "The report of the run."`
	if facts != "" {
		report += `, "facts": ` + facts
	}
	moduleEnv(t, writeTopology, map[string]string{
		"write.json": `{"outcome": "done", "output": {"title": "sky"}, "artifacts": [` + report + `}]}`,
	})
	return startToGate(t)
}

func TestArtifactFactsShowsTheFactsOfTheKernelOfARevisionThatAStepReturned(t *testing.T) {
	// Scenario: The facts of a revision that a step returned
	// Fails when: loom artifact facts <run>/report.md shows no loom.maker run, no loom.run with the id of the run, or no loom.step write.
	id := runWrite(t, "")
	facts := factsOf(factsLines(t, id+"/report.md"))
	for name, want := range map[string]string{"loom.maker": "run", "loom.run": id, "loom.step": "write"} {
		if facts[name] != want {
			t.Errorf("the fact %s is %q, want %q (all: %v)", name, facts[name], want, facts)
		}
	}
}

func TestArtifactFactsShowsAFactThatAStepSet(t *testing.T) {
	// Scenario: A fact of a step is a fact of the revision
	// Fails when: loom artifact facts <run>/report.md shows no fact topic, or another value than sky, after the step returned report.md with the facts {"topic": "sky"}.
	id := runWrite(t, `{"topic": "sky"}`)
	facts := factsOf(factsLines(t, id+"/report.md"))
	if facts["topic"] != "sky" {
		t.Errorf("the fact topic is %q, want sky (all: %v)", facts["topic"], facts)
	}
}
