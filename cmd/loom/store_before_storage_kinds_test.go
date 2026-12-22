package main

import (
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// The command tests of slice S2 of the change outside-kinds: loom opens a
// store that the Loom of before storage kinds wrote. Each test fills the
// store in a temporary LOOM_HOME from the dump
// internal/kernel/testdata/store-before-storage-kinds.sql, which the code of
// before the change wrote. A store from before the table facts is tested in
// old_store_test.go.

// The file of revision 1 of notes in the folder of the artifacts, and its
// content. The name is the SHA-256 of the content.
const (
	firstNotesDigest = "f8a04b6a23cbf3d73a67f76b64ca3b2e69b4eef0fe9b129777ca94f34cae09c1"
	firstNotes       = "# Notes\n\nThe sky is blue.\n"
)

// storeBeforeKindsEnv makes a fresh LOOM_HOME with the store of the dump and
// the file of revision 1 of notes, where the Loom of before kept it. The
// store holds three revisions of notes, one of rules and one of
// r-1/report.md.
func storeBeforeKindsEnv(t *testing.T) {
	t.Helper()
	dump, err := os.ReadFile(filepath.Join("..", "..", "internal", "kernel", "testdata", "store-before-storage-kinds.sql"))
	if err != nil {
		t.Fatal(err)
	}
	projectEnv(t)
	home := os.Getenv("LOOM_HOME")
	db, err := sql.Open("sqlite", filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(string(dump)); err != nil {
		t.Fatalf("build the store of before storage kinds: %v", err)
	}
	if err := os.Mkdir(filepath.Join(home, "artifacts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "artifacts", firstNotesDigest), []byte(firstNotes), 0o444); err != nil {
		t.Fatal(err)
	}
}

func TestArtifactFactsOfAStoreFromBeforeStorageKindsShowsTheKindFileAndEveryFact(t *testing.T) {
	// Scenario: A revision of an earlier store has the storage kind file
	// Fails when: loom artifact facts on a store made before storage kinds fails, shows another revision, shows no loom.storage_kind or another value than file, leaves out or changes a fact that the revision had, or shows a fact that it did not have, at any open of the store
	storeBeforeKindsEnv(t)
	tests := []struct {
		arg, address, revision string
		facts                  map[string]string
	}{
		{"notes@1", "loom:notes", "1", map[string]string{
			"loom.digest": firstNotesDigest, "loom.maker": "person", "loom.media_type": "text/markdown",
			"loom.time": "2026-12-10T08:00:00.5Z", "loom.why": "The first notes.", "loom.storage_kind": "file",
			"source": "feed", "year": "2026",
		}},
		{"notes@2", "loom:notes", "2", map[string]string{
			"loom.digest": "662ce164971c41e7a7c751980eb5360af5ac76817b9c70924992e0f3593be18d", "loom.maker": "person", "loom.media_type": "text/markdown",
			"loom.time": "2026-12-11T09:15:00Z", "loom.why": "Say when.", "loom.storage_kind": "file",
		}},
		{"notes", "loom:notes", "3", map[string]string{
			"loom.digest": "f40b3da10acbe28d24eef63dca934fdf99e543b951fc77934158f5a3b8b7f133", "loom.maker": "run", "loom.media_type": "text/markdown",
			"loom.run": "r-1", "loom.step": "write",
			"loom.time": "2026-12-13T11:45:00.25Z", "loom.why": "Say why.", "loom.storage_kind": "file",
			"language": "en",
		}},
		// A person could set the names of the new facts without loom.
		{"rules", "loom:rules", "1", map[string]string{
			"loom.digest": "239759f7520a4838fa437baa97c11da1bbef566860b7373d86b950b17849fb0a", "loom.maker": "person", "loom.media_type": "text/plain",
			"loom.time": "2026-12-12T10:30:00Z", "loom.why": "The rules of the team.", "loom.storage_kind": "file",
			"place": "Oslo", "source": "git+https://example.invalid/rules.git@main", "storage_kind": "git",
		}},
		{"r-1/report.md", "loom:r-1/report.md", "1", map[string]string{
			"loom.digest": "6c04e75051ff905dcd2abc832cddafd36c591f28c1ad132223cd158177f28cfc", "loom.maker": "run", "loom.media_type": "text/markdown",
			"loom.run": "r-1", "loom.step": "write",
			"loom.time": "2026-12-13T11:45:00.25Z", "loom.why": "The report of the run.", "loom.storage_kind": "file",
			"confidence": "high",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			lines := factsLines(t, tt.arg)
			if lines[0] != (factLine{"address", tt.address}) || lines[1] != (factLine{"revision", tt.revision}) {
				t.Errorf("loom artifact facts %s shows %v, want the address %s and the revision %s", tt.arg, lines[:2], tt.address, tt.revision)
			}
			if got := factsOf(lines); !maps.Equal(got, tt.facts) {
				t.Errorf("loom artifact facts %s shows the facts\n%v, want\n%v", tt.arg, got, tt.facts)
			}
		})
	}
}
