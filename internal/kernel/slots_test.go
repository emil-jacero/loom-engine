package kernel

import (
	"strings"
	"testing"
)

// slotsTopology wraps a slots block in a minimal valid topology.
func slotsTopology(block string) []byte {
	return []byte(`{"name":"toy","steps":[{"id":"a","kind":"agent","function":"f"}],"slots":` + block + `}`)
}

func TestParseTopologyReadsADeclaredSlot(t *testing.T) {
	topo, err := ParseTopology(slotsTopology(`{"recall":{"description":"Lessons from feedback on earlier runs."}}`))
	if err != nil {
		t.Fatalf("refused a well-formed slots block: %v", err)
	}
	if len(topo.Slots) != 1 {
		t.Fatalf("read %d slots, want 1: %+v", len(topo.Slots), topo.Slots)
	}
	got, ok := topo.Slots["recall"]
	if !ok {
		t.Fatalf("no slot recall in %+v", topo.Slots)
	}
	if got.Description != "Lessons from feedback on earlier runs." {
		t.Errorf("description read as %q", got.Description)
	}
	if got.Write {
		t.Errorf("slot recall read as written, and the block does not set write")
	}
}

// Guard: a topology with no slots block parses as before and declares no slot.
func TestParseTopologyAcceptsNoSlotsBlock(t *testing.T) {
	src := `{"name":"toy","steps":[{"id":"a","kind":"agent","function":"f"}]}`
	topo, err := ParseTopology([]byte(src))
	if err != nil {
		t.Fatalf("refused a topology with no slots block: %v", err)
	}
	if len(topo.Slots) != 0 {
		t.Errorf("declares slots %+v, want none", topo.Slots)
	}
}

func TestParseTopologyReadsASlotMarkedAsWritten(t *testing.T) {
	block := `{"recall":{"description":"Lessons from feedback on earlier runs.","write":true},"notes":{"description":"Notes that a step reads.","write":false}}`
	topo, err := ParseTopology(slotsTopology(block))
	if err != nil {
		t.Fatalf("refused a slot marked as written: %v", err)
	}
	if s := topo.Slots["recall"]; !s.Write || s.Description != "Lessons from feedback on earlier runs." {
		t.Errorf("recall read as %+v, want written, with its description", s)
	}
	if s, ok := topo.Slots["notes"]; !ok || s.Write {
		t.Errorf("notes read as %+v (declared %v), want declared and not written", s, ok)
	}
}

func refusesSlots(t *testing.T, block, slot string) {
	t.Helper()
	topo, err := ParseTopology(slotsTopology(block))
	if err == nil {
		t.Fatalf("accepted %s", block)
	}
	if !strings.Contains(err.Error(), slot) {
		t.Errorf("error %q does not name the slot %q", err, slot)
	}
	if topo.Name != "" || len(topo.Steps) != 0 || topo.Slots != nil {
		t.Errorf("returned a topology with the error: %+v", topo)
	}
}

func TestParseTopologyRefusesASlotWithNoDescription(t *testing.T) {
	refusesSlots(t, `{"recall":{"description":""}}`, "recall")
}

func TestParseTopologyRefusesASlotWithABlankDescription(t *testing.T) {
	refusesSlots(t, `{"recall":{"description":"   "}}`, "recall")
}

func TestParseTopologyRefusesASlotWithNoDescriptionField(t *testing.T) {
	refusesSlots(t, `{"recall":{"write":true}}`, "recall")
}

func TestParseTopologyRefusesASlotNameThatBreaksTheRule(t *testing.T) {
	refusesSlots(t, `{"Recall Set":{"description":"Lessons from feedback on earlier runs."}}`, "Recall Set")
}

// The name rule of the spec: lowercase letters, digits and hyphens, a letter
// or a digit first, at most 64 characters.
func TestParseTopologySlotNameRule(t *testing.T) {
	long64 := "a" + strings.Repeat("b", 63)
	long65 := "a" + strings.Repeat("b", 64)
	for _, name := range []string{"recall", "team-lessons", "1st-set", "a", "r2-d2", long64} {
		block := `{"` + name + `":{"description":"A slot."}}`
		if _, err := ParseTopology(slotsTopology(block)); err != nil {
			t.Errorf("refused the slot name %q, which keeps the rule: %v", name, err)
		}
	}
	for _, name := range []string{"Recall", "recall set", "recall_set", "-recall", "recall.md", "team/lessons", long65} {
		t.Run(name, func(t *testing.T) {
			refusesSlots(t, `{"`+name+`":{"description":"A slot."}}`, name)
		})
	}
}
