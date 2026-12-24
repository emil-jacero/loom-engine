package kernel

import (
	"strings"
	"testing"
)

// asksWorkflow is a workflow whose gate asks with the words of a step.
const asksWorkflow = `{
  "schema": "loom.workflow/v1",
  "name": "asks",
  "entry": "look",
  "steps": {
    "look": {"kind": "process", "module": "./modules/look", "max_visits": 3,
      "takes": [{"input": "question"}, {"answer": "check"}],
      "gives": [{"name": "asks", "media_type": "application/json"}],
      "on": {"done": "deliver", "ask": "check"}},
    "check": {"kind": "gate", "answers": ["approve", "send back"], "title": "Is it right?",
      "asks": {"step": "look", "name": "asks"},
      "on": {"approve": "deliver", "send back": "look"}}
  }
}`

func TestAGateAsksWithTheWordsOfAStep(t *testing.T) {
	top, err := ParseManifest([]byte(asksWorkflow))
	if err != nil {
		t.Fatal(err)
	}
	asking := func(output string) reply { return reply{out: `{"outcome": "ask", "output": ` + output + `}`} }
	h := newHarness(t, top, map[string][]reply{"look": {
		asking(`{"asks": {"title": "openssl: is critical right?", "text": "It affects the gateway."}}`),
		asking(`{"asks": {"text": "Only a text."}}`),
		asking(`{"asks": "no object"}`),
	}})
	r := h.start()
	for _, want := range []struct{ title, text string }{
		{"openssl: is critical right?", "It affects the gateway."},
		{"Is it right?", "Only a text."}, // the words of the newest visit, and else those of the workflow
		{"Is it right?", "why?"},
	} {
		h.drain()
		gates, err := h.store.WaitingGates()
		if err != nil || len(gates) != 1 {
			t.Fatalf("the gates that wait are %+v, %v, want one", gates, err)
		}
		if gates[0].Title != want.title || gates[0].Text != want.text {
			t.Errorf("the gate asks %q, %q, want %q, %q", gates[0].Title, gates[0].Text, want.title, want.text)
		}
		h.answer(r.ID, "send back", "")
	}
}

func TestAManifestWithABadAsksIsRefused(t *testing.T) {
	const good = `"asks": {"step": "look", "name": "asks"}`
	for name, c := range map[string]struct{ from, to, want string }{
		"a step that is not there":  {good, `"asks": {"step": "read", "name": "asks"}`, `no step "read"`},
		"a thing that nobody gives": {good, `"asks": {"step": "look", "name": "words"}`, `gives no "words"`},
		"no name":                   {good, `"asks": {"step": "look"}`, "asks"},
		"an input":                  {good, `"asks": {"input": "question"}`, "asks"},
		"on a step that is no gate": {`"max_visits": 3,`, `"max_visits": 3, ` + good + `,`, "asks"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseManifest([]byte(strings.Replace(asksWorkflow, c.from, c.to, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v\nwant one with %q", err, c.want)
			}
		})
	}
}
