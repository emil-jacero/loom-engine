package view_test

import (
	"encoding/json"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

func TestAStepShowsTheSentenceThatItEndedWith(t *testing.T) {
	// Scenario: A step that ended with a sentence shows it
	// Fails when: the document leaves out the text says of the output of a step, or gives one for an output whose says is no text
	const topology = `{"schema": "loom.workflow/v1", "name": "w", "entry": "match", "steps": {
		"match": {"kind": "agent", "module": "m", "on": {"done": "deliver", "escalate": "deliver"}}}}`
	for _, c := range []struct{ name, output, want string }{
		{"a text", `{"says": "Nothing is new."}`, "Nothing is new."},
		{"no says", `{"title": "T"}`, ""},
		{"says is no text", `{"says": {"a": 1}}`, ""},
		{"no output", `null`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRun(t, topology, deliveredRun, "match", kernel.Delivered)
			j := &journal{}
			runStart(j, "match")
			launchStart(j, "match", "1")
			j.add("loom.step.end", "match", `{"outcome":"escalate"}`, `{"output":`+c.output+`}`)
			j.add("loom.run.end", "match", `{"status":"delivered"}`, `{}`)
			_, raw := foldWhole(t, r, j.entries)
			var got struct {
				Steps []struct{ Outcome, Says string }
			}
			if err := json.Unmarshal([]byte(raw), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Steps) != 1 || got.Steps[0].Outcome != "escalate" || got.Steps[0].Says != c.want {
				t.Errorf("the document shows %+v, want one step that ended as escalate and says %q", got.Steps, c.want)
			}
		})
	}
}
