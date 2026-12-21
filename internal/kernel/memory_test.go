package kernel

import (
	"strings"
	"testing"
)

// memoryTopology wraps a memory block in a minimal valid topology.
func memoryTopology(block string) []byte {
	return manifestOf(`{"id":"a","kind":"agent","module":"./modules/f"}`, `"memory":`+block)
}

func TestParseManifestReadsADeclaredMemory(t *testing.T) {
	// Scenario: A workflow with a declared memory starts
	// Fails when: the kernel does not read the key memory of a manifest, so
	// a memory block is refused or the topology declares no memory recall.
	topo, err := ParseManifest(memoryTopology(`{"recall":{"description":"Lessons from feedback on earlier runs."}}`))
	if err != nil {
		t.Fatalf("refused a well-formed memory block: %v", err)
	}
	if len(topo.Memory) != 1 {
		t.Fatalf("read %d memories, want 1: %+v", len(topo.Memory), topo.Memory)
	}
	got, ok := topo.Memory["recall"]
	if !ok {
		t.Fatalf("no memory recall in %+v", topo.Memory)
	}
	if got.Description != "Lessons from feedback on earlier runs." {
		t.Errorf("description read as %q", got.Description)
	}
	if got.Write {
		t.Errorf("memory recall read as written, and the block does not set write")
	}
}

func TestParseManifestAcceptsNoMemoryBlock(t *testing.T) {
	// Scenario: A workflow with no memory block starts
	// Fails when: a topology with no memory block is refused, or declares a
	// memory.
	// Guard: a topology with no memory block parses as before.
	topo, err := ParseManifest(manifestOf(`{"id":"a","kind":"agent","module":"./modules/f"}`))
	if err != nil {
		t.Fatalf("refused a topology with no memory block: %v", err)
	}
	if len(topo.Memory) != 0 {
		t.Errorf("declares memory %+v, want none", topo.Memory)
	}
}

func TestParseManifestReadsAMemoryMarkedAsWritten(t *testing.T) {
	// Scenario: A memory that is marked as written is taken
	// Fails when: the kernel refuses a memory with write, or does not read
	// write from the key memory of a manifest.
	block := `{"recall":{"description":"Lessons from feedback on earlier runs.","write":true},"notes":{"description":"Notes that a step reads.","write":false}}`
	topo, err := ParseManifest(memoryTopology(block))
	if err != nil {
		t.Fatalf("refused a memory marked as written: %v", err)
	}
	if s := topo.Memory["recall"]; !s.Write || s.Description != "Lessons from feedback on earlier runs." {
		t.Errorf("recall read as %+v, want written, with its description", s)
	}
	if s, ok := topo.Memory["notes"]; !ok || s.Write {
		t.Errorf("notes read as %+v (declared %v), want declared and not written", s, ok)
	}
}

// refusesMemory checks that a memory block is refused with an error that
// names the memory, and that no topology comes with the error. The error
// says memory: the other errors of the block stay, with memory in their
// text (interface sheet, Manifest).
func refusesMemory(t *testing.T, block, memory string) {
	t.Helper()
	topo, err := ParseManifest(memoryTopology(block))
	if err == nil {
		t.Fatalf("accepted %s", block)
	}
	if !strings.Contains(err.Error(), memory) {
		t.Errorf("error %q does not name the memory %q", err, memory)
	}
	if !strings.Contains(err.Error(), "memory") {
		t.Errorf("error %q does not say memory", err)
	}
	if topo.Name != "" || len(topo.Steps) != 0 || topo.Memory != nil {
		t.Errorf("returned a topology with the error: %+v", topo)
	}
}

func TestParseManifestRefusesAMemoryWithNoDescription(t *testing.T) {
	// Scenario: A memory with no description is refused
	// Fails when: a memory with an empty description is refused with an
	// error that does not name the memory recall, or is taken.
	refusesMemory(t, `{"recall":{"description":""}}`, "recall")
}

func TestParseManifestRefusesAMemoryWithABlankDescription(t *testing.T) {
	// Scenario: A memory with no description is refused
	// Fails when: a description of blanks only counts as a description, or
	// the error does not name the memory recall.
	refusesMemory(t, `{"recall":{"description":"   "}}`, "recall")
}

func TestParseManifestRefusesAMemoryWithNoDescriptionField(t *testing.T) {
	// Scenario: A memory with no description is refused
	// Fails when: a memory with no field description is taken, or the error
	// does not name the memory recall.
	refusesMemory(t, `{"recall":{"write":true}}`, "recall")
}

func TestParseManifestRefusesAMemoryNameThatBreaksTheRule(t *testing.T) {
	// Scenario: A memory name that breaks the rule is refused
	// Fails when: the memory name Recall Set is taken, or the error does not
	// name it.
	refusesMemory(t, `{"Recall Set":{"description":"Lessons from feedback on earlier runs."}}`, "Recall Set")
}

// The name rule of the spec: lowercase letters, digits and hyphens, a letter
// or a digit first, at most 64 characters. Each edge has a name in the rule
// and a name just out of it.
func TestParseManifestMemoryNameRule(t *testing.T) {
	// Scenario: A memory name that breaks the rule is refused
	// Fails when: a name in the rule is refused (64 characters, a digit
	// first, a hyphen inside), or a name out of it is taken (65 characters,
	// an uppercase letter, a blank, an underscore, a hyphen first, a dot, a
	// slash).
	long64 := "a" + strings.Repeat("b", 63)
	long65 := "a" + strings.Repeat("b", 64)
	for _, name := range []string{"recall", "team-lessons", "1st-set", "a", "r2-d2", long64} {
		block := `{"` + name + `":{"description":"A memory."}}`
		if _, err := ParseManifest(memoryTopology(block)); err != nil {
			t.Errorf("refused the memory name %q, which keeps the rule: %v", name, err)
		}
	}
	for _, name := range []string{"Recall", "recall set", "recall_set", "-recall", "recall.md", "team/lessons", long65} {
		t.Run(name, func(t *testing.T) {
			refusesMemory(t, `{"`+name+`":{"description":"A memory."}}`, name)
		})
	}
}
