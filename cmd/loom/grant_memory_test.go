package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

const memoryGrantTopology = `{
  "schema": "loom.workflow/v1",
  "name": "granted",
  "entry": "ship",
  "memory": {"repo": {"description": "What a person says about the repo."}},
  "steps": {
    "ship": {"kind": "agent", "module": "./modules/ship", "takes": [{"memory": "repo"}], "gives": [], "on": {"done": "deliver"},
      "grants": [{"connection": "forge", "acts": ["read"], "on": ["{memory:repo/repo}"]}]}
  }
}`

// A start says at once when a grant reads a memory that is not bound, or that
// names what the connection does not allow.
func TestStartChecksAGrantThatReadsAMemory(t *testing.T) {
	workDir(t)
	module, _ := moduleEnv(t, memoryGrantTopology, map[string]string{"ship.json": done})
	path := filepath.Join(t.TempDir(), "connections.json")
	t.Setenv("LOOM_CONNECTIONS", path)
	writeTestFile(t, path, `{"connections": {"forge": {"connector": "github", "credential": "env://K", "acts": ["read"], "on": ["me/*"]}}}`)
	loom(t, "artifact", "add", "mine", workFile(t, "mine.json", []byte(`{"repo": "me/shop"}`)), "-m", "My repo.")
	loom(t, "artifact", "add", "theirs", workFile(t, "theirs.json", []byte(`{"repo": "you/shop"}`)), "-m", "Their repo.")
	loom(t, "artifact", "add", "all", workFile(t, "all.json", []byte(`{"repo": "me/*"}`)), "-m", "All of my repos.")
	loom(t, "artifact", "add", "branch", workFile(t, "branch.json", []byte(`{"repo": "me/shop#main"}`)), "-m", "A branch.")
	loom(t, "artifact", "add", "owner", workFile(t, "owner.json", []byte(`{"repo": "me"}`)), "-m", "No repo.")
	loom(t, "artifact", "add", "deeper", workFile(t, "deeper.json", []byte(`{"repo": "me/shop/api"}`)), "-m", "A folder.")
	loom(t, "artifact", "add", "above", workFile(t, "above.json", []byte(`{"repo": "me/.."}`)), "-m", "A way up.")
	for _, c := range []struct{ memory, want string }{
		{"", "give --memory repo=<name>"},
		{"repo=theirs", `asks for "you/shop" at the connection "forge", which allows only me/*`},
		{"repo=all", "/repo"},
		{"repo=branch", "/repo"},
		{"repo=owner", "a repo is written owner/name"},
		{"repo=deeper", "a repo is written owner/name"},
		{"repo=above", "a repo is written owner/name"},
		{"repo=mine", ""},
	} {
		args := []string{"start", module, "?"}
		if c.memory != "" {
			args = append(args, "--memory", c.memory)
		}
		_, err := loomResult(args...)
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: got %v, want %q", c.memory, err, c.want)
		}
	}
}

// What a run or a program wrote gives no step a way to anywhere, also when a
// person binds it: it may be the word of a model.
func TestAGrantReadsOnlyWhatAPersonWrote(t *testing.T) {
	writeThirdRevision(t)
	home := os.Getenv("LOOM_HOME")
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	artifacts := kernel.Artifacts{Dir: filepath.Join(home, "artifacts")}
	digest, err := artifacts.Put([]byte(`{"repo": "me/shop"}`))
	if err != nil {
		t.Fatal(err)
	}
	program, err := store.WriteRevision(kernel.Revision{Artifact: "synced", Digest: digest, MediaType: "application/json", Why: "Synced."}, kernel.Actor{Kind: kernel.ActorProgram, Name: "sync"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		who   string
		bound kernel.BoundMemory
		want  string
	}{
		{"a person", kernel.BoundMemory{Artifact: "team-lessons", Revision: 2, Digest: digest}, ""},
		{"a run", kernel.BoundMemory{Artifact: "team-lessons", Revision: 3, Digest: digest}, "no person made team-lessons@3"},
		{"a program", kernel.BoundMemory{Artifact: "synced", Revision: program.Number, Digest: digest}, "no person made synced@1"},
		{"nobody yet", kernel.BoundMemory{Artifact: "new"}, "bound to nothing"},
	} {
		_, err := grantMemory(store, artifacts, map[string]kernel.BoundMemory{"repo": c.bound})("repo")
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("what %s wrote: got %v, want %q", c.who, err, c.want)
		}
	}
}

// A run that goes on works the grants out anew from the memory that it is
// bound to, by the rule of a start.
func TestARunThatGoesOnChecksAGrantThatReadsAMemory(t *testing.T) {
	workDir(t)
	module, _ := moduleEnv(t, memoryGrantTopology, map[string]string{"ship.json": done})
	path := filepath.Join(t.TempDir(), "connections.json")
	t.Setenv("LOOM_CONNECTIONS", path)
	allow := func(on string) {
		writeTestFile(t, path, `{"connections": {"forge": {"connector": "github", "credential": "env://K", "acts": ["read"], "on": ["`+on+`"]}}}`)
	}
	allow("me/*")
	for name, repo := range map[string]string{"mine": "me/shop", "other": "me/other", "theirs": "you/shop", "all": "me/*"} {
		loom(t, "artifact", "add", name, workFile(t, name+".json", []byte(`{"repo": "`+repo+`"}`)), "-m", "A repo.")
	}
	home := os.Getenv("LOOM_HOME")
	store, err := kernel.OpenSQLite(filepath.Join(home, "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	digest, err := store.Artifacts.Put([]byte(`{"repo": "me/shop"}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.WriteRevision(kernel.Revision{Artifact: "synced", Digest: digest, MediaType: "application/json", Why: "Synced."}, kernel.Actor{Kind: kernel.ActorProgram, Name: "sync"}); err != nil {
		t.Fatal(err)
	}
	store.Close()

	old := strings.TrimSpace(loom(t, "start", module, "?", "--memory", "repo=mine"))
	loom(t, "abandon", old)
	runs := runCount(t)
	goOnFails(t, `asks for "you/shop" at the connection "forge"`, "go-on", old, "ship", "--memory", "repo=theirs")
	goOnFails(t, "/repo", "go-on", old, "ship", "--memory", "repo=all")
	goOnFails(t, "no person made synced@1", "go-on", old, "ship", "--memory", "repo=synced")
	allow("me/other") // since the old run started, the person has taken me/shop away
	goOnFails(t, `asks for "me/shop" at the connection "forge"`, "go-on", old, "ship")
	if got := runCount(t); got != runs {
		t.Errorf("the store holds %d runs, want %d as before", got, runs)
	}
	loom(t, "go-on", old, "ship", "--memory", "repo=other")
	allow("me/*")
	loom(t, "go-on", old, "ship")
}
