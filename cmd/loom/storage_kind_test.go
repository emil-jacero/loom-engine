package main

import "testing"

// The command tests of slice S1 of the change outside-kinds for a local
// file, which need no program outside Go.

func TestArtifactAddOfALocalFilePrintsOnlyTheAddressWithTheNumber(t *testing.T) {
	// Scenario: Any other text is a local file
	// Fails when: the add of ./notes.md prints a storage kind, a digest or any other text beside loom:notes@1
	projectEnv(t)
	if got := loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy); got != "loom:notes@1\n" {
		t.Errorf("loom artifact add printed %q, want %q", got, "loom:notes@1\n")
	}
}

func TestArtifactFactsOfALocalFileShowsTheStorageKindFile(t *testing.T) {
	// Scenario: A local file has the storage kind file
	// Fails when: loom artifact facts of a local file shows no loom.storage_kind or another value than file, or shows a loom.place or a loom.source
	projectEnv(t)
	loom(t, "artifact", "add", "notes", notesFile(t), "-m", addedNotesWhy)
	facts := factsOf(factsLines(t, "notes"))
	if got := facts["loom.storage_kind"]; got != "file" {
		t.Errorf("the fact loom.storage_kind is %q, want file (facts: %v)", got, facts)
	}
	for _, name := range []string{"loom.place", "loom.source"} {
		if value, ok := facts[name]; ok {
			t.Errorf("loom artifact facts shows %s with the value %q, want no such fact", name, value)
		}
	}
}
