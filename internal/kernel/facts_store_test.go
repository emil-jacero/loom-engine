package kernel

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

// The store tests of slice S1 of the change artifact-model: a revision that
// a person adds keeps the facts that the person set, and shows the facts
// of the kernel. Each test runs on a real SQLite file in a temporary folder.

const (
	notesContent = "# Notes\n\nThe sky is blue.\n"
	notesWhy     = "The first notes."
)

// factsStore opens a fresh store in a temporary folder.
func factsStore(t *testing.T) *SQLite {
	t.Helper()
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// addNotes stores notesContent and adds it as the next revision of notes,
// made by a person, with these facts. It returns the digest.
func addNotes(t *testing.T, store *SQLite, facts map[string]string) string {
	t.Helper()
	digest, err := store.Artifacts.Put([]byte(notesContent))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddPersonRevision(Revision{Artifact: "notes", Digest: digest, MediaType: "text/markdown", Why: notesWhy, Facts: facts}); err != nil {
		t.Fatal(err)
	}
	return digest
}

// onlyRevision returns the one revision of notes.
func onlyRevision(t *testing.T, store *SQLite) Revision {
	t.Helper()
	revs, err := store.Revisions("notes")
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 1 {
		t.Fatalf("notes has %d revisions, want 1", len(revs))
	}
	return revs[0]
}

func TestRevisionOfAPersonHasTheFactsOfTheKernel(t *testing.T) {
	// Scenario: The kernel sets its facts
	// Fails when: a revision that a person added lacks a fact of the kernel, holds a wrong maker or why, or holds loom.run or loom.step
	store := factsStore(t)
	digest := addNotes(t, store, nil)
	all := onlyRevision(t, store).AllFacts()

	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	slices.Sort(names)
	want := []string{"loom.digest", "loom.maker", "loom.media_type", "loom.storage_kind", "loom.time", "loom.why"}
	if !slices.Equal(names, want) {
		t.Fatalf("the facts of the revision are %v, want %v", names, want)
	}
	for name, value := range map[string]string{
		"loom.digest":     digest,
		"loom.maker":      "person",
		"loom.media_type": "text/markdown",
		"loom.why":        notesWhy,
	} {
		if all[name] != value {
			t.Errorf("the fact %s is %q, want %q", name, all[name], value)
		}
	}
	if _, err := time.Parse(time.RFC3339, all["loom.time"]); err != nil {
		t.Errorf("the fact loom.time is %q, which is no time in RFC 3339: %v", all["loom.time"], err)
	}
}

func TestAddPersonRevisionKeepsTheFactsOfThePerson(t *testing.T) {
	// Scenario: An add sets facts
	// Fails when: the facts that a person set are not written with the revision, or Revisions does not return them
	store := factsStore(t)
	addNotes(t, store, map[string]string{"source": "feed", "year": "2026"})
	got := onlyRevision(t, store).Facts
	want := map[string]string{"source": "feed", "year": "2026"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the facts of revision 1 are %v, want %v", got, want)
	}
}

func TestAllFactsHoldsTheFactsOfThePersonBesideThoseOfTheKernel(t *testing.T) {
	// Scenario: An add sets facts
	// Fails when: AllFacts leaves out a fact that a person set
	store := factsStore(t)
	addNotes(t, store, map[string]string{"source": "feed", "year": "2026"})
	all := onlyRevision(t, store).AllFacts()
	if all["source"] != "feed" || all["year"] != "2026" || all["loom.maker"] != "person" {
		t.Errorf("AllFacts is %v, want source feed, year 2026 and loom.maker person among them", all)
	}
}
