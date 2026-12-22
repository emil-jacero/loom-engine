package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The command tests of slice S2 of the change artifact-model: loom opens a
// store that an earlier Loom made, before the table facts, and its artifact
// commands show every revision in it. Each test builds the old store in a
// temporary LOOM_HOME from the schema text in
// internal/kernel/testdata/schema-before-facts.sql, never from the code of
// today, with three revisions of two artifacts.

// oldStoreRow is one row of the table revisions of the old store.
type oldStoreRow struct {
	artifact, digest, mediaType, maker, run, step, why, time string
	number                                                   int
}

// oldStoreRows are two revisions of the project artifact notes, made by a
// person, and one of the artifact report.md of the run r-1, made by its
// step write.
var oldStoreRows = []oldStoreRow{
	{artifact: "notes", number: 1, digest: "1111111111111111111111111111111111111111111111111111111111111111",
		mediaType: "text/markdown", maker: "person", why: "The first notes.", time: "2026-11-30T09:00:00.5Z"},
	{artifact: "notes", number: 2, digest: "2222222222222222222222222222222222222222222222222222222222222222",
		mediaType: "text/markdown", maker: "person", why: "Fix a typo in the notes.", time: "2026-12-01T10:15:00Z"},
	{artifact: "r-1/report.md", number: 1, digest: "3333333333333333333333333333333333333333333333333333333333333333",
		mediaType: "text/markdown", maker: "run", run: "r-1", step: "write", why: "The report of the run.", time: "2026-12-02T11:30:00.25Z"},
}

// oldStoreEnv makes a fresh LOOM_HOME whose loom.db is a store with the
// schema of before the table facts and the rows of oldStoreRows.
func oldStoreEnv(t *testing.T) {
	t.Helper()
	schema, err := os.ReadFile(filepath.Join("..", "..", "internal", "kernel", "testdata", "schema-before-facts.sql"))
	if err != nil {
		t.Fatal(err)
	}
	projectEnv(t)
	db, err := sql.Open("sqlite", filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("build the old store: %v", err)
	}
	for _, v := range oldStoreRows {
		if _, err := db.Exec(`INSERT INTO revisions (artifact, number, digest, media_type, maker, run, step, why, time)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			v.artifact, v.number, v.digest, v.mediaType, v.maker, v.run, v.step, v.why, v.time); err != nil {
			t.Fatalf("build the old store: %v", err)
		}
	}
}

func TestArtifactListOfAnOldStoreShowsEveryRevision(t *testing.T) {
	// Scenario: An old store opens and keeps its revisions
	// Fails when: loom artifact list on a store made before the table facts fails, or shows a revision with another number, time, maker, digest or why than it had, or leaves one out
	oldStoreEnv(t)
	want := map[string][]string{
		"notes": {
			"1 2026-11-30T09:00:00.5Z person 1111111111111111111111111111111111111111111111111111111111111111 The first notes.",
			"2 2026-12-01T10:15:00Z person 2222222222222222222222222222222222222222222222222222222222222222 Fix a typo in the notes.",
		},
		"r-1/report.md": {
			"1 2026-12-02T11:30:00.25Z r-1/write 3333333333333333333333333333333333333333333333333333333333333333 The report of the run.",
		},
	}
	for artifact, rows := range want {
		lines := strings.Split(strings.TrimRight(loom(t, "artifact", "list", artifact), "\n"), "\n")
		var got []string
		for _, line := range lines[1:] {
			got = append(got, strings.Join(strings.Fields(line), " "))
		}
		if !reflect.DeepEqual(got, rows) {
			t.Errorf("loom artifact list %s shows the revisions\n%s\nwant\n%s", artifact, strings.Join(got, "\n"), strings.Join(rows, "\n"))
		}
	}
}

func TestArtifactFactsOfAnOldStoreShowsOnlyTheFactsOfTheKernel(t *testing.T) {
	// Scenario: A revision of an old store shows the facts of the kernel
	// Fails when: loom artifact facts on a store made before the table facts fails, shows another revision than the newest, lacks a fact of the kernel, shows a wrong value, or shows any other fact
	oldStoreEnv(t)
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
	wantRevision := map[string]string{"notes": "2", "r-1/report.md": "1"}
	for artifact, facts := range want {
		lines := factsLines(t, artifact)
		if lines[1] != (factLine{"revision", wantRevision[artifact]}) {
			t.Errorf("loom artifact facts %s shows %v, want revision %s", artifact, lines[1], wantRevision[artifact])
		}
		if got := factsOf(lines); !reflect.DeepEqual(got, facts) {
			t.Errorf("loom artifact facts %s shows the facts %v, want %v", artifact, got, facts)
		}
	}
}

func TestArtifactAddToAnOldStoreTakesAFact(t *testing.T) {
	// Scenario: A new revision in an old store takes facts
	// Fails when: an add with a fact to an artifact of a store made before the table facts fails, is not revision 3, or loom artifact facts of the new revision lacks the fact
	oldStoreEnv(t)
	path := notesFile(t)
	if got := strings.TrimSpace(loom(t, "artifact", "add", "notes", path, "-m", addedNotesWhy, "--fact", "source=feed")); got != "loom:notes@3" {
		t.Fatalf("loom artifact add printed %q, want %q", got, "loom:notes@3")
	}
	lines := factsLines(t, "notes")
	if lines[1] != (factLine{"revision", "3"}) {
		t.Errorf("loom artifact facts notes shows %v, want revision 3", lines[1])
	}
	facts := factsOf(lines)
	if facts["source"] != "feed" || facts["loom.maker"] != "person" || facts["loom.why"] != addedNotesWhy {
		t.Errorf("the facts of notes@3 are %v, want source feed, loom.maker person and loom.why %q among them", facts, addedNotesWhy)
	}
	if got := strings.Count(loom(t, "artifact", "list", "notes"), "\n"); got != 4 {
		t.Errorf("loom artifact list notes prints %d lines, want a header and 3 revisions", got)
	}
}
