//go:build integration

package main

import "testing"

// The command tests of slice S2 of the change outside-kinds that need the
// real git program: a person adds a git commit to an artifact of a store
// that the Loom of before storage kinds wrote. Each command opens the store
// again.

// addToolToNotes adds the commit of the branch main of a new test repository
// to the artifact notes and returns what the add printed.
func addToolToNotes(t *testing.T) string {
	t.Helper()
	return loom(t, "artifact", "add", "notes", "git+"+toolRepo(t)+"@main", "-m", "Point at the tool.")
}

func TestAGitCommitAddedToAStoreFromBeforeStorageKindsIsAPointer(t *testing.T) {
	// Scenario: A pointer is added to an earlier store
	// Fails when: the add to an artifact with three revisions from before storage kinds fails, is not revision 4 or prints no pointer, or the new revision has another storage kind than git or shows something other than the commit
	storeBeforeKindsEnv(t)
	if got, want := addToolToNotes(t), "loom:notes@4 git "+toolCommitID+"\n"; got != want {
		t.Errorf("loom artifact add printed %q, want %q", got, want)
	}
	lines := factsLines(t, "notes")
	if kind := factsOf(lines)["loom.storage_kind"]; lines[1] != (factLine{"revision", "4"}) || kind != "git" {
		t.Errorf("loom artifact facts notes shows %v with the storage kind %q, want revision 4 with git", lines[1], kind)
	}
	if got := loom(t, "artifact", "show", "notes"); got != toolCommit {
		t.Errorf("loom artifact show notes printed %q, want %q", got, toolCommit)
	}
}

func TestShowOfRevision1IsAsBeforeAfterAPointerIsAddedToAStoreFromBeforeStorageKinds(t *testing.T) {
	// Scenario: A pointer is added to an earlier store
	// Fails when: loom artifact show notes@1 fails or prints anything other than the content of revision 1, before the git commit is added or after
	storeBeforeKindsEnv(t)
	if got := loom(t, "artifact", "show", "notes@1"); got != firstNotes {
		t.Errorf("before the add, loom artifact show notes@1 printed %q, want %q", got, firstNotes)
	}
	addToolToNotes(t)
	if got := loom(t, "artifact", "show", "notes@1"); got != firstNotes {
		t.Errorf("after the add, loom artifact show notes@1 printed %q, want %q", got, firstNotes)
	}
}
