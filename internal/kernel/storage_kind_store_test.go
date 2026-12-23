package kernel

import (
	"maps"
	"testing"
)

// The store tests of slice S1 of the change outside-kinds: a revision that a
// person adds keeps its storage kind, its place and its source. Each test
// runs on a real SQLite file in a temporary folder.

const (
	pointerID     = "2024960b9aab31f0d08a189761301cacd76e3c5d"
	pointerPlace  = "file:///srv/tool.git"
	pointerSource = "git+file:///srv/tool.git@main"
)

// addPointer adds a git commit as the next revision of tool, with the fact
// team, and returns what the store returned.
func addPointer(t *testing.T, store *SQLite) Revision {
	t.Helper()
	added, err := store.AddPersonRevision(Revision{
		Artifact: "tool", Digest: pointerID, MediaType: "text/x-git-commit", Why: "The tool.",
		Facts:       map[string]string{"team": "sky"},
		StorageKind: "git", Place: pointerPlace, Source: pointerSource,
	})
	if err != nil {
		t.Fatal(err)
	}
	return added
}

// newestOf returns the newest revision of an artifact, read from the store.
func newestOf(t *testing.T, store *SQLite, artifact string) Revision {
	t.Helper()
	revs, err := store.Revisions(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) == 0 {
		t.Fatalf("%s has no revision", artifact)
	}
	return revs[len(revs)-1]
}

func TestAPointerIsReadBackWithItsContentIDAsItsDigest(t *testing.T) {
	// Scenario: A pointer holds the content id as its digest
	// Fails when: a pointer comes back with another number, digest, media type, maker or why than it was added with, or the add returns another digest or number
	store := factsStore(t)
	added := addPointer(t, store)
	got := newestOf(t, store, "tool")
	for _, rev := range []Revision{added, got} {
		if rev.Number != 1 || rev.Digest != pointerID || rev.MediaType != "text/x-git-commit" || rev.Maker != "person" || rev.Why != "The tool." {
			t.Errorf("the revision is %+v, want number 1, the digest %s, the media type text/x-git-commit, the maker person and the why The tool.", rev, pointerID)
		}
	}
}

func TestAPointerIsReadBackWithItsStorageKindItsPlaceAndItsSource(t *testing.T) {
	// Scenario: A pointer shows its place and its source
	// Fails when: the storage kind, the place or the source is lost or changed, in what the add returns or in what the store reads back
	store := factsStore(t)
	added := addPointer(t, store)
	got := newestOf(t, store, "tool")
	for _, rev := range []Revision{added, got} {
		if rev.StorageKind != "git" || rev.Place != pointerPlace || rev.Source != pointerSource {
			t.Errorf("the revision has the storage kind %q, the place %q and the source %q, want git, %s and %s", rev.StorageKind, rev.Place, rev.Source, pointerPlace, pointerSource)
		}
	}
}

func TestTheFactsOfAPointerHoldOnlyThoseOfThePerson(t *testing.T) {
	// Scenario: A pointer shows its place and its source
	// Fails when: Facts of a pointer holds a fact of the kernel, such as loom.place, beside the one that the person set
	store := factsStore(t)
	addPointer(t, store)
	if got, want := newestOf(t, store, "tool").Facts, map[string]string{"team": "sky"}; !maps.Equal(got, want) {
		t.Errorf("Facts is %v, want %v", got, want)
	}
}

func TestAllFactsOfAPointerSaysWhereItsContentIs(t *testing.T) {
	// Scenario: A pointer shows its place and its source
	// Fails when: AllFacts of a pointer lacks loom.storage_kind, loom.digest, loom.place or loom.source, or holds a wrong value for one
	all := Revision{Artifact: "tool", Number: 1, Digest: pointerID, Maker: MakerPerson,
		StorageKind: "git", Place: pointerPlace, Source: pointerSource}.AllFacts()
	for name, want := range map[string]string{
		"loom.storage_kind": "git",
		"loom.digest":       pointerID,
		"loom.place":        pointerPlace,
		"loom.source":       pointerSource,
	} {
		if got := all[name]; got != want {
			t.Errorf("the fact %s is %q, want %q", name, got, want)
		}
	}
}

func TestALocalFileIsReadBackWithTheStorageKindFile(t *testing.T) {
	// Scenario: A local file has the storage kind file
	// Fails when: a revision that was added with no storage kind, or with the kind file, comes back with another kind, with a place or a source, or with a fact loom.place or loom.source
	for name, kind := range map[string]string{"added with no kind": "", "added with the kind file": "file"} {
		t.Run(name, func(t *testing.T) {
			store := factsStore(t)
			if _, err := store.AddPersonRevision(Revision{Artifact: "notes", Digest: digestOfNotes, MediaType: "text/markdown", Why: notesWhy, StorageKind: kind}); err != nil {
				t.Fatal(err)
			}
			got := onlyRevision(t, store)
			if got.StorageKind != "file" || got.Place != "" || got.Source != "" {
				t.Errorf("the revision has the storage kind %q, the place %q and the source %q, want file and no other", got.StorageKind, got.Place, got.Source)
			}
			all := got.AllFacts()
			_, place := all["loom.place"]
			_, source := all["loom.source"]
			if all["loom.storage_kind"] != "file" || place || source {
				t.Errorf("AllFacts is %v, want loom.storage_kind file, no loom.place and no loom.source", all)
			}
		})
	}
}

// digestOfNotes stands for the digest of a file that is already stored.
const digestOfNotes = "1111111111111111111111111111111111111111111111111111111111111111"

func TestOnlyAGitCommitAndAnOCIArtifactArePointers(t *testing.T) {
	// Scenario: A pointer holds the content id as its digest
	// Fails when: a revision of the kind git or oci is no pointer, or one of the kind file is
	for kind, want := range map[string]bool{"git": true, "oci": true, "file": false} {
		if got := (Revision{StorageKind: kind}).IsPointer(); got != want {
			t.Errorf("IsPointer of the storage kind %s is %v, want %v", kind, got, want)
		}
	}
}
