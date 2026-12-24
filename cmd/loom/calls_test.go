package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

func TestCallsListsWhoAskedForWhomAndWhatCameOfIt(t *testing.T) {
	// Fails when: a person cannot see what a program did outside, sees the call of a step among them, or gets the oldest calls in place of the newest
	store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	by := kernel.Actor{Kind: kernel.ActorAutomation, Name: "new advisories", For: &kernel.LocalPerson}
	for _, c := range []kernel.OutsideCall{
		{Call: "o-1", Actor: by, Method: "GET", Host: "old.example:443", Outcome: kernel.OutsidePassed},
		{Call: "o-2", Run: "r-1", Step: "scope", Actor: by, Method: "GET", Host: "step.example:443", Outcome: kernel.OutsidePassed},
		{Call: "o-3", Actor: by, Method: "GET", Host: "a.example:443", Acts: []kernel.Act{{Name: "read", On: "a.example"}}, HTTPStatus: 200, Received: 12, Outcome: kernel.OutsidePassed},
		{Call: "o-4", Actor: kernel.Actor{Kind: kernel.ActorProgram, Name: "x"}, Method: "POST", Path: "/items", Outcome: kernel.OutsideRefused, Reason: "there is no grant"},
	} {
		if err := store.OutsideEnd(c, nil); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := calls(store, []string{"--last", "2"}, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.HasSuffix(lines[0], "o-3  automation new advisories for person local: passed: read on a.example, 12 bytes, HTTP 200") ||
		!strings.HasSuffix(lines[1], "o-4  program x: refused: POST /items: there is no grant") {
		t.Errorf("got\n%s", out.String())
	}
	for _, args := range [][]string{{"--last", "0"}, {"r-1"}, {"--newest"}} {
		if err := calls(store, args, &out); err == nil {
			t.Errorf("%v is taken", args)
		}
	}
}
