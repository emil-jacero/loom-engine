package kernel

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// optionalItem is the workflow item with a gate that can be switched off.
var optionalItem = strings.Replace(itemWorkflow, `{"kind": "gate",`, `{"kind": "gate", "optional": true, "when_off": "approve",`, 1)

func TestAGateThatIsOffIsPassedWithItsAnswer(t *testing.T) {
	wf, err := loadList(t, listWorkflow, optionalItem)
	if err != nil {
		t.Fatal(err)
	}
	inner := wf.Topology.Steps[slices.IndexFunc(wf.Topology.Steps, func(s Step) bool { return s.ID == "score" })].Inner.Topology
	if err := inner.SwitchOff("check"); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, inner, map[string][]reply{"rate": {rated("7")}})
	r := h.start()
	h.drain()
	h.expect(r.ID, Delivered, "check")
	want := []string{"loom.run.start rate", "loom.step.start rate", "loom.step.end rate", "loom.gate.answer check", "loom.run.end check"}
	if got := h.events(r.ID); !slices.Equal(got, want) {
		t.Errorf("journal:\n got %v\nwant %v", got, want)
	}
	entries, err := h.store.Journal(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	var said struct {
		Answer, Method string
		GatesOff       []string `json:"gates_off"`
	}
	for _, e := range []Entry{entries[0], entries[3]} {
		if err := json.Unmarshal(e.Attrs, &said); err != nil {
			t.Fatal(err)
		}
	}
	if said.Answer != "approve" || said.Method != MethodOff || !slices.Equal(said.GatesOff, []string{"check"}) {
		t.Errorf("the journal says %+v, want the answer approve by the method off, and the gate at the start", said)
	}
	// Nobody said anything, so there is nothing to learn from.
	var rows int
	if err := h.store.db.QueryRow(`SELECT COUNT(*) FROM feedback`).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("the store holds %d rows of feedback, %v, want none", rows, err)
	}
	// The same workflow with the gate on waits.
	wf, err = loadList(t, listWorkflow, optionalItem)
	if err != nil {
		t.Fatal(err)
	}
	h = newHarness(t, wf.Topology, map[string][]reply{"rate": {rated("7")}, "sort": {ok(`{"sorted": [7]}`)}})
	r = h.start()
	h.drain()
	h.expect(h.inner(r.ID)[0].Run, Waiting, "check")
}

func TestAGateOfAnInnerRunIsSwitchedOffFromTheOuterRun(t *testing.T) {
	wf, err := loadList(t, listWorkflow, optionalItem)
	if err != nil {
		t.Fatal(err)
	}
	if got := wf.Topology.OptionalGates(); !slices.Equal(got, []string{"score/check"}) {
		t.Fatalf("optional gates = %v, want score/check", got)
	}
	if err := wf.Topology.SwitchOff("check"); err == nil || !strings.Contains(err.Error(), "score/check") {
		t.Errorf("error = %v, want one that lists score/check", err)
	}
	if err := wf.Topology.SwitchOff("score/check"); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, wf.Topology, map[string][]reply{"rate": {rated("7")}, "sort": {ok(`{"sorted": [7]}`)}})
	r := h.start()
	h.drain()
	h.expect(r.ID, Delivered, "sort")
}

func TestAManifestWithABadOptionalGateIsRefused(t *testing.T) {
	gate := `"check": {"kind": "gate", "answers": ["approve", "reject"],`
	for name, c := range map[string]struct{ to, want string }{
		"no answer for when it is off": {gate + ` "optional": true,`, "has no when_off"},
		"an answer it does not have":   {gate + ` "optional": true, "when_off": "later",`, "is not one of its answers"},
		"an answer and not optional":   {gate + ` "when_off": "approve",`, "is not optional"},
		"off in the manifest":          {gate + ` "optional": true, "when_off": "approve", "off": true,`, "off"},
		"a required field": {gate + ` "optional": true, "when_off": "approve", "gate_kind": "form", "fields": {"why": {"type": "text", "required": true}},`,
			`its field "why" is required`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseManifest([]byte(strings.Replace(itemWorkflow, gate, c.to, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v\nwant one with %q", err, c.want)
			}
		})
	}
}
