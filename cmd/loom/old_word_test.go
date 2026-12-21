package main

import (
	"strings"
	"testing"
)

// The tests of slice S3 of the change slot-to-memory at the commands: loom
// check and loom start refuse a manifest with the key slots, and loom start
// refuses the flag --slot. Each error names the old word and the new one.
// The words are checked, not the whole line.

// slotsTopology is memoryTopology with its memory recall under the old key
// slots.
const slotsTopology = `{
  "schema": "loom.workflow/v1",
  "name": "bound",
  "entry": "scope",
  "slots": {"recall": {"description": "The lessons from feedback on earlier runs."}},
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "research"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve"], "on": {"approve": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// slotsEnv sets up the workflow folder stub with slotsTopology, where every
// step returns done.
func slotsEnv(t *testing.T) {
	t.Helper()
	moduleEnv(t, slotsTopology, map[string]string{"scope.json": done, "research.json": done, "write.json": done})
}

func TestCheckRefusesAManifestWithTheKeySlots(t *testing.T) {
	// Scenario: A manifest with slots is refused
	// Fails when: loom check takes a workflow folder whose manifest holds
	// the key slots, or refuses it with an error that does not name both
	// slots and memory.
	slotsEnv(t)

	_, err := runCheck(t, "stub")

	if err == nil {
		t.Fatal("loom check takes the manifest with the key slots")
	}
	mustContain(t, "the error", err.Error(), "slots", "memory")
}

func TestStartRefusesAManifestWithTheKeySlots(t *testing.T) {
	// Scenario: A manifest with slots is refused
	// Fails when: loom start of a workflow whose manifest holds the key
	// slots creates a run, or fails with an error that does not name both
	// slots and memory.
	slotsEnv(t)

	got := loomFails(t, "start", "stub", "why is the sky blue?")

	mustContain(t, "the error", got, "slots", "memory")
	mustCreateNoRun(t)
}

func TestCheckTakesAManifestWithTheKeyMemory(t *testing.T) {
	// Scenario: A manifest with slots is refused (guard: the other side of
	// the edge; loom check takes the same manifest with the key memory
	// today, and it stays taken)
	// Fails when: the refusal of the key slots also refuses a manifest that
	// declares its memory under the key memory.
	memoryEnv(t)

	out, err := runCheck(t, "stub")

	if err != nil {
		t.Fatalf("loom check refuses the manifest with the key memory: %v", err)
	}
	mustContain(t, "the output of loom check", out, "bound: valid")
}

func TestStartRefusesTheFlagSlot(t *testing.T) {
	// Scenario: The flag --slot is refused
	// Fails when: loom start with --slot recall=team-lessons creates a
	// run, or fails with an error whose first line does not name both
	// --slot and --memory (such as the usage text alone, which names
	// --memory but not --slot).
	for name, args := range map[string][]string{
		"before the question": {"--slot", "recall=team-lessons", "why is the sky blue?"},
		"after the question":  {"why is the sky blue?", "--slot", "recall=team-lessons"},
		"with an equals sign": {"--slot=recall=team-lessons", "why is the sky blue?"},
		"beside a --memory":   {"--memory", "recall=team-lessons", "--slot", "recall=team-lessons", "why is the sky blue?"},
	} {
		t.Run(name, func(t *testing.T) {
			memoryEnv(t)
			teamLessons(t)

			got := loomFails(t, append([]string{"start", "stub"}, args...)...)

			first, _, _ := strings.Cut(got, "\n")
			mustContain(t, "the first line of the error", first, "--slot", "--memory")
			mustCreateNoRun(t)
		})
	}
}

func TestStartTakesTheFlagMemory(t *testing.T) {
	// Scenario: The flag --slot is refused (guard: the other side of the
	// edge; --memory recall=team-lessons creates a run today, and it stays
	// so)
	// Fails when: the refusal of --slot also refuses --memory.
	memoryEnv(t)
	teamLessons(t)

	startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")

	if n := runCount(t); n != 1 {
		t.Errorf("loom status lists %d runs, want the one run", n)
	}
}
