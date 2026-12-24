package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// Scenario: A person at the command line reads the question
// A gate whose workflow says nothing prints nothing more than before.
func TestStatusPrintsWhatAGateAsks(t *testing.T) {
	store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	gate := kernel.Step{ID: "check", Kind: kernel.KindGate, Answers: []string{"approve"}, Title: "Is it right?"}
	for _, id := range []string{"one", "two"} {
		err := store.CreateRun(kernel.Run{ID: id, Workflow: "asks", State: "check", Status: kernel.Waiting,
			Topology: kernel.Topology{Name: "asks", Entry: "check", Steps: []kernel.Step{gate}},
			Input:    json.RawMessage(`{"question": "why is ` + id + ` asked?"}`), Visits: map[string]int{}})
		if err != nil {
			t.Fatal(err)
		}
	}
	silent := gate
	silent.Title = ""
	for _, c := range []struct {
		gate kernel.Step
		want string
	}{
		{gate, "title     Is it right?\ntext      why is two asked?\n"},
		{silent, ""},
	} {
		var out strings.Builder
		if err := printQuestion(store, "two", c.gate, &out); err != nil || out.String() != c.want {
			t.Errorf("status prints %q, %v, want %q", out.String(), err, c.want)
		}
	}
}
