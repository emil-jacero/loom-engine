package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

func TestStatusSaysWhatARunCost(t *testing.T) {
	// Fails when: a person cannot see what a run cost, or sees a cost for a run that called no model
	store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	r := kernel.NewRun(kernel.NewRunID(), "module", "digest", kernel.Topology{Name: "toy", Entry: "a", Steps: []kernel.Step{{ID: "a", Kind: kernel.KindAgent, Module: "m"}}}, []byte(`{"question": "why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	show := func() string {
		var out bytes.Buffer
		if err := status(store, kernel.Artifacts{Dir: t.TempDir()}, []string{r.ID}, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if got := show(); strings.Contains(got, "cost") {
		t.Errorf("before a model call:\n%s", got)
	}
	if err := store.CallStart(kernel.ModelCallStart{Run: r.ID, Step: "a", Call: "c-1", Model: "m"}, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if got := show(); !strings.Contains(got, "cost      $0.0000 for 0 model calls so far, and 1 model call at work\n") {
		t.Errorf("while the first call is under way:\n%s", got)
	}
}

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
	// Loom was killed in the middle of the fifth, and the sixth ended.
	for _, call := range []string{"o-5", "o-6"} {
		c := kernel.OutsideCall{Call: call, Actor: kernel.Actor{Kind: kernel.ActorProgram, Name: "x\ny\x1b[31m"}, Method: "POST", Path: "/act"}
		if err := store.OutsideStart(c); err != nil {
			t.Fatal(err)
		}
		if c.Outcome = kernel.OutsidePassed; call == "o-6" {
			if err := store.OutsideEnd(c, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	out.Reset()
	if err := calls(store, []string{"--last", "3"}, &out); err != nil {
		t.Fatal(err)
	}
	lines = strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "o-4") || !strings.Contains(lines[2], "o-6") || strings.Contains(out.String(), "\x1b") ||
		!strings.HasSuffix(lines[1], "o-5  program x\uFFFDy\uFFFD[31m: no end: POST /act: it may have gone out, and what came of it is not recorded") {
		t.Errorf("got\n%s", out.String())
	}
	for _, args := range [][]string{{"--last", "0"}, {"r-1"}, {"--newest"}} {
		if err := calls(store, args, &out); err == nil {
			t.Errorf("%v is taken", args)
		}
	}
}
