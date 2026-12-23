package kernel

import (
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// The store tests of slice S2 of the change outside-kinds: a store that the
// Loom of before storage kinds wrote opens and keeps every revision. Each
// test fills its database from testdata/store-before-storage-kinds.sql, a
// dump of a store that the code of before the change wrote. The store has the
// table facts, and no row for a storage kind. A store from before the table
// facts is tested in old_store_facts_test.go.

// revisionsBeforeKinds are the five revisions of the dump, by artifact, with
// the storage kind that each must have now. The facts of rules have the names
// of the new facts of the kernel without loom., as a person could set them.
var revisionsBeforeKinds = map[string][]Revision{
	"notes": {
		{Artifact: "notes", Number: 1, Digest: "f8a04b6a23cbf3d73a67f76b64ca3b2e69b4eef0fe9b129777ca94f34cae09c1",
			MediaType: "text/markdown", Maker: "person", Why: "The first notes.", Time: "2026-12-10T08:00:00.5Z",
			Facts: map[string]string{"source": "feed", "year": "2026"}, StorageKind: "file"},
		{Artifact: "notes", Number: 2, Digest: "662ce164971c41e7a7c751980eb5360af5ac76817b9c70924992e0f3593be18d",
			MediaType: "text/markdown", Maker: "person", Why: "Say when.", Time: "2026-12-11T09:15:00Z", StorageKind: "file"},
		{Artifact: "notes", Number: 3, Digest: "f40b3da10acbe28d24eef63dca934fdf99e543b951fc77934158f5a3b8b7f133",
			MediaType: "text/markdown", Maker: "run", Run: "r-1", Step: "write", Why: "Say why.", Time: "2026-12-13T11:45:00.25Z",
			Facts: map[string]string{"language": "en"}, StorageKind: "file"},
	},
	"rules": {
		{Artifact: "rules", Number: 1, Digest: "239759f7520a4838fa437baa97c11da1bbef566860b7373d86b950b17849fb0a",
			MediaType: "text/plain", Maker: "person", Why: "The rules of the team.", Time: "2026-12-12T10:30:00Z",
			Facts:       map[string]string{"place": "Oslo", "source": "git+https://example.invalid/rules.git@main", "storage_kind": "git"},
			StorageKind: "file"},
	},
	"r-1/report.md": {
		{Artifact: "r-1/report.md", Number: 1, Digest: "6c04e75051ff905dcd2abc832cddafd36c591f28c1ad132223cd158177f28cfc",
			MediaType: "text/markdown", Maker: "run", Run: "r-1", Step: "write", Why: "The report of the run.", Time: "2026-12-13T11:45:00.25Z",
			Facts: map[string]string{"confidence": "high"}, StorageKind: "file"},
	},
}

// storeBeforeKinds fills a SQLite file in a temporary folder with the dump
// and returns its path.
func storeBeforeKinds(t *testing.T) string {
	t.Helper()
	dump, err := os.ReadFile(filepath.Join("testdata", "store-before-storage-kinds.sql"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "loom.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(string(dump)); err != nil {
		t.Fatalf("build the store of before storage kinds: %v", err)
	}
	return path
}

// openAt opens the store at path. The caller closes it.
func openAt(t *testing.T, path string) *SQLite {
	t.Helper()
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("open the store of before storage kinds: %v", err)
	}
	return store
}

// equalRevision reports whether two revisions are equal in every field. No
// facts and an empty map of facts are equal.
func equalRevision(a, b Revision) bool {
	return a.Artifact == b.Artifact && a.Number == b.Number && a.Digest == b.Digest && a.MediaType == b.MediaType &&
		a.Maker == b.Maker && a.Run == b.Run && a.Step == b.Step && a.Why == b.Why && a.Time == b.Time &&
		maps.Equal(a.Facts, b.Facts) && a.StorageKind == b.StorageKind && a.Place == b.Place && a.Source == b.Source
}

// wantRevisions fails the test when got is not want, revision by revision.
func wantRevisions(t *testing.T, what string, got, want []Revision) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: got %d revisions, want %d: %+v", what, len(got), len(want), got)
		return
	}
	for i := range want {
		if !equalRevision(got[i], want[i]) {
			t.Errorf("%s: got\n%+v, want\n%+v", what, got[i], want[i])
		}
	}
}

// storedRevisions returns the revisions of an artifact.
func storedRevisions(t *testing.T, store *SQLite, artifact string) []Revision {
	t.Helper()
	revs, err := store.Revisions(artifact)
	if err != nil {
		t.Fatalf("Revisions(%q): %v", artifact, err)
	}
	return revs
}

func TestAStoreFromBeforeStorageKindsKeepsEveryRevisionAtEachOpen(t *testing.T) {
	// Scenario: A revision of an earlier store has the storage kind file
	// Fails when: the first or the second open of a store made before storage kinds fails, loses or renumbers a revision, changes its digest, media type, maker, time, why or facts, or gives it another storage kind than file, a place or a source
	path := storeBeforeKinds(t)
	for _, open := range []string{"the first open", "the second open"} {
		store := openAt(t, path)
		for artifact, want := range revisionsBeforeKinds {
			wantRevisions(t, "the revisions of "+artifact+" at "+open, storedRevisions(t, store, artifact), want)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheListsOfAStoreFromBeforeStorageKindsHoldEveryRevision(t *testing.T) {
	// Scenario: A revision of an earlier store has the storage kind file
	// Fails when: the list of the project artifacts or the list of what a run wrote leaves out a revision of a store made before storage kinds, or shows one with other facts or with another storage kind than file
	store := openAt(t, storeBeforeKinds(t))
	defer store.Close()
	notes, rules, report := revisionsBeforeKinds["notes"], revisionsBeforeKinds["rules"], revisionsBeforeKinds["r-1/report.md"]
	project, err := store.ProjectArtifacts()
	if err != nil {
		t.Fatal(err)
	}
	wantRevisions(t, "the project artifacts", project, []Revision{notes[2], rules[0]})
	wrote, err := store.RunRevisions("r-1")
	if err != nil {
		t.Fatal(err)
	}
	wantRevisions(t, "what the run r-1 wrote", wrote, []Revision{report[0], notes[2]})
}

func TestAPointerAddedToAStoreFromBeforeStorageKindsIsTheNextRevision(t *testing.T) {
	// Scenario: A pointer is added to an earlier store
	// Fails when: a git commit that is added to an artifact of a store made before storage kinds is not its next revision, is no pointer, or loses its content id, its place or its source, now or after the store is opened again
	path := storeBeforeKinds(t)
	store := openAt(t, path)
	added := addPointerTo(t, store, "notes")
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = openAt(t, path)
	defer store.Close()
	for what, got := range map[string]Revision{"the added revision": added, "the newest revision after a new open": newestOf(t, store, "notes")} {
		if got.Number != 4 || !got.IsPointer() || got.StorageKind != "git" || got.Digest != pointerID || got.Place != pointerPlace || got.Source != pointerSource {
			t.Errorf("%s is %+v, want the pointer number 4 of the kind git with the digest %s, the place %s and the source %s", what, got, pointerID, pointerPlace, pointerSource)
		}
	}
}

func TestAPointerAddedToAStoreFromBeforeStorageKindsChangesNoEarlierRevision(t *testing.T) {
	// Scenario: A pointer is added to an earlier store
	// Fails when: the add of a git commit to a store made before storage kinds removes, renumbers or changes a revision that was there, or makes it a pointer
	store := openAt(t, storeBeforeKinds(t))
	defer store.Close()
	addPointerTo(t, store, "notes")
	revs := storedRevisions(t, store, "notes")
	if len(revs) != 4 {
		t.Fatalf("notes has %d revisions after the add, want 4: %+v", len(revs), revs)
	}
	wantRevisions(t, "the earlier revisions of notes", revs[:3], revisionsBeforeKinds["notes"])
	for _, artifact := range []string{"rules", "r-1/report.md"} {
		wantRevisions(t, "the revisions of "+artifact, storedRevisions(t, store, artifact), revisionsBeforeKinds[artifact])
	}
}

// addPointerTo adds a git commit as the next revision of an artifact and
// returns what the store returned.
func addPointerTo(t *testing.T, store *SQLite, artifact string) Revision {
	t.Helper()
	added, err := store.AddPersonRevision(Revision{
		Artifact: artifact, Digest: pointerID, MediaType: "text/x-git-commit", Why: "Point at the tool.",
		StorageKind: "git", Place: pointerPlace, Source: pointerSource,
	})
	if err != nil {
		t.Fatalf("add a pointer to the store of before storage kinds: %v", err)
	}
	return added
}
