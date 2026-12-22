package kernel

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The store tests of slice S2 of the change artifact-model: a store that an
// earlier Loom made, before the table facts, opens and keeps every revision.
// Each test builds its old database from the schema text in
// testdata/schema-before-facts.sql, never from the code of today, fills it
// with three revisions of two artifacts and opens it with OpenSQLite.

// oldRevision is one row of the table revisions of an old store, with the
// values that the store must give back.
type oldRevision struct {
	artifact, digest, mediaType, maker, run, step, why, time string
	number                                                   int
}

// oldRevisions are the three revisions of two artifacts in the old store:
// two of the project artifact notes, made by a person, and one of the
// artifact report.md of the run r-1, made by its step write.
var oldRevisions = []oldRevision{
	{artifact: "notes", number: 1, digest: "1111111111111111111111111111111111111111111111111111111111111111",
		mediaType: "text/markdown", maker: "person", why: "The first notes.", time: "2026-11-30T09:00:00.5Z"},
	{artifact: "notes", number: 2, digest: "2222222222222222222222222222222222222222222222222222222222222222",
		mediaType: "text/markdown", maker: "person", why: "Fix a typo in the notes.", time: "2026-12-01T10:15:00Z"},
	{artifact: "r-1/report.md", number: 1, digest: "3333333333333333333333333333333333333333333333333333333333333333",
		mediaType: "text/markdown", maker: "run", run: "r-1", step: "write", why: "The report of the run.", time: "2026-12-02T11:30:00.25Z"},
}

// buildOldStore writes a SQLite file at path with the schema of before the
// table facts and the rows of oldRevisions, and closes it.
func buildOldStore(t *testing.T, path string) {
	t.Helper()
	schema, err := os.ReadFile(filepath.Join("testdata", "schema-before-facts.sql"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("build the old store: %v", err)
	}
	for _, v := range oldRevisions {
		if _, err := db.Exec(`INSERT INTO revisions (artifact, number, digest, media_type, maker, run, step, why, time)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			v.artifact, v.number, v.digest, v.mediaType, v.maker, v.run, v.step, v.why, v.time); err != nil {
			t.Fatalf("build the old store: %v", err)
		}
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'facts'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the old store holds a table facts (count %d, err %v), want none", n, err)
	}
}

// openOldStore builds an old store in a temporary folder and opens it.
func openOldStore(t *testing.T) *SQLite {
	t.Helper()
	path := filepath.Join(t.TempDir(), "loom.db")
	buildOldStore(t, path)
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("open the old store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// oldRevisionsOf returns the rows of oldRevisions of one artifact, in order.
func oldRevisionsOf(artifact string) []oldRevision {
	var rows []oldRevision
	for _, v := range oldRevisions {
		if v.artifact == artifact {
			rows = append(rows, v)
		}
	}
	return rows
}

func TestOldStoreOpensAndKeepsEveryRevision(t *testing.T) {
	// Scenario: An old store opens and keeps its revisions
	// Fails when: a store made before the table facts does not open, or a revision in it comes back with another number, digest, media type, maker, run, step, time or why, or is lost
	store := openOldStore(t)
	for _, artifact := range []string{"notes", "r-1/report.md"} {
		want := oldRevisionsOf(artifact)
		revs, err := store.Revisions(artifact)
		if err != nil {
			t.Fatalf("Revisions(%q): %v", artifact, err)
		}
		if len(revs) != len(want) {
			t.Fatalf("%s has %d revisions, want %d: %+v", artifact, len(revs), len(want), revs)
		}
		for i, w := range want {
			got := revs[i]
			gotRow := oldRevision{artifact: got.Artifact, number: got.Number, digest: got.Digest, mediaType: got.MediaType,
				maker: got.Maker, run: got.Run, step: got.Step, why: got.Why, time: got.Time}
			if gotRow != w {
				t.Errorf("revision %d of %s is %+v, want %+v", i+1, artifact, gotRow, w)
			}
		}
	}
}

func TestOldStoreRevisionsHaveNoFactOfAPerson(t *testing.T) {
	// Scenario: A revision of an old store shows the facts of the kernel
	// Fails when: a revision of an old store comes back with a fact that no step or person set
	store := openOldStore(t)
	for _, artifact := range []string{"notes", "r-1/report.md"} {
		revs, err := store.Revisions(artifact)
		if err != nil {
			t.Fatalf("Revisions(%q): %v", artifact, err)
		}
		for _, v := range revs {
			if len(v.Facts) != 0 {
				t.Errorf("%s@%d has the facts %v, want none", artifact, v.Number, v.Facts)
			}
		}
	}
}

func TestOldStoreRevisionsShowOnlyTheFactsOfTheKernel(t *testing.T) {
	// Scenario: A revision of an old store shows the facts of the kernel
	// Fails when: AllFacts of a revision of an old store lacks a fact of the kernel, holds a wrong value, holds loom.run or loom.step for a revision of a person, or holds any other fact
	store := openOldStore(t)
	want := map[string]map[string]string{
		"notes": {
			"loom.digest":       "2222222222222222222222222222222222222222222222222222222222222222",
			"loom.maker":        "person",
			"loom.media_type":   "text/markdown",
			"loom.storage_kind": "file",
			"loom.time":         "2026-12-01T10:15:00Z",
			"loom.why":          "Fix a typo in the notes.",
		},
		"r-1/report.md": {
			"loom.digest":       "3333333333333333333333333333333333333333333333333333333333333333",
			"loom.maker":        "run",
			"loom.media_type":   "text/markdown",
			"loom.run":          "r-1",
			"loom.step":         "write",
			"loom.storage_kind": "file",
			"loom.time":         "2026-12-02T11:30:00.25Z",
			"loom.why":          "The report of the run.",
		},
	}
	for artifact, facts := range want {
		revs, err := store.Revisions(artifact)
		if err != nil {
			t.Fatalf("Revisions(%q): %v", artifact, err)
		}
		if len(revs) == 0 {
			t.Fatalf("%s has no revision", artifact)
		}
		if got := revs[len(revs)-1].AllFacts(); !reflect.DeepEqual(got, facts) {
			t.Errorf("the facts of the newest revision of %s are %v, want %v", artifact, got, facts)
		}
	}
}

func TestOldStoreTakesFactsOnANewRevision(t *testing.T) {
	// Scenario: A new revision in an old store takes facts
	// Fails when: a revision that a person adds to an old store does not keep its fact, gets another number than 3, or an earlier revision of the artifact comes back with a fact
	store := openOldStore(t)
	digest, err := store.Artifacts.Put([]byte("# Notes\n\nThe third notes.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddPersonRevision(Revision{Artifact: "notes", Digest: digest, MediaType: "text/markdown", Why: "Add a source.", Facts: map[string]string{"source": "feed"}}); err != nil {
		t.Fatalf("add a revision to the old store: %v", err)
	}
	revs, err := store.Revisions("notes")
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 3 {
		t.Fatalf("notes has %d revisions, want 3: %+v", len(revs), revs)
	}
	if revs[2].Number != 3 || !reflect.DeepEqual(revs[2].Facts, map[string]string{"source": "feed"}) {
		t.Errorf("the new revision is number %d with the facts %v, want number 3 with source feed", revs[2].Number, revs[2].Facts)
	}
	for _, v := range revs[:2] {
		if len(v.Facts) != 0 {
			t.Errorf("notes@%d has the facts %v, want none", v.Number, v.Facts)
		}
	}
}
