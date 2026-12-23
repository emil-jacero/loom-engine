package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The Start that loom view gives the viewer passes on who starts the run and
// the key of the start. The rules of the call itself are tested beside the
// server (internal/view/api_write_test.go).
func TestViewStartsOnceForOneKeyAndKeepsWhoStarted(t *testing.T) {
	stubEnv(t)
	startView(t)
	body := `{"workflow": "stub", "inputs": {"question": "why?"}, "key": "k", "started_by": {"kind": "program", "name": "demo"}}`
	var first, second struct {
		ID        string
		StartedBy struct{ Kind, Name string } `json:"started_by"`
	}
	status, raw := postStart(t, body)
	if err := json.Unmarshal([]byte(raw), &first); err != nil || status != http.StatusCreated || first.StartedBy.Name != "demo" {
		t.Fatalf("the first start: %d %s", status, raw)
	}
	status, raw = postStart(t, body)
	if err := json.Unmarshal([]byte(raw), &second); err != nil || status != http.StatusOK || second.ID != first.ID {
		t.Fatalf("the second start: %d %s, want 200 and the run %s", status, raw, first.ID)
	}
	mustListNoMoreRuns(t, 1)

	// The question comes from the program too, and not from the person.
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	revs, err := store.Revisions(first.ID + "/question")
	if err != nil || len(revs) != 1 {
		t.Fatalf("the question: %+v, %v", revs, err)
	}
	by, err := store.AuthorOf(revs[0])
	if err != nil || by != (kernel.Actor{Kind: kernel.ActorProgram, Name: "demo"}) || revs[0].Maker != kernel.MakerProgram || revs[0].Why != "The question of the run, as the program demo gave it." {
		t.Errorf("the question is by %+v (%s: %s), %v", by, revs[0].Maker, revs[0].Why, err)
	}
}
