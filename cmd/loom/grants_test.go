package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const grantTopology = `{
  "schema": "loom.workflow/v1",
  "name": "granted",
  "entry": "ship",
  "steps": {
    "ship": {"kind": "agent", "module": "./modules/ship", "on": {"done": "deliver"},
      "grants": [{"connection": "forge", "acts": ["GET"], "on": ["/items"]}]}
  }
}`

// A run whose step needs a connection that the person has not made, or that
// does not allow what the step asks for, does not start.
func TestStartRefusesAGrantThatNoConnectionCovers(t *testing.T) {
	module, _ := moduleEnv(t, grantTopology, map[string]string{"ship.json": done})
	path := filepath.Join(t.TempDir(), "connections.json")
	t.Setenv("LOOM_CONNECTIONS", path)
	for _, c := range []struct{ file, want string }{
		{``, `step ship needs the connection "forge", and the file of connections ` + path + ` holds none`},
		{`{"connections": {"other": {"connector": "http", "url": "https://a.example", "credential": "env://K", "acts": ["GET"]}}}`, `needs the connection "forge", which the file of connections does not have`},
		{`{"connections": {"forge": {"connector": "http", "url": "https://a.example", "credential": "env://K", "acts": ["POST"]}}}`, "asks for the act GET"},
		{`{"connections": {"forge": {"connector": "http", "url": "https://a.example", "credential": "env://K", "acts": ["GET"], "workflows": ["else"]}}}`, "not for the workflow granted"},
		{`{"connections": {"forge": {"connector": "http", "url": "https://a.example", "credential": "env://K", "acts": ["GET"], "on": ["/other"]}}}`, `asks for "/items" at the connection "forge", which allows only /other`},
	} {
		if c.file != "" {
			writeTestFile(t, path, c.file)
		}
		_, err := loomResult("start", module, "?")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("got %v, want %q", err, c.want)
		}
	}
	if out, err := loomResult("status"); err != nil || strings.Count(out, "\n") != 1 {
		t.Fatalf("a refused start made a run: %s, %v", out, err)
	}
	writeTestFile(t, path, `{"connections": {"forge": {"connector": "http", "url": "https://a.example", "credential": "env://K", "acts": ["GET"]}}}`)
	if out, err := loomResult("start", module, "?"); err != nil {
		t.Fatalf("got %s, %v", out, err)
	}
	// loom check reads no file of the person.
	t.Setenv("LOOM_CONNECTIONS", filepath.Join(t.TempDir(), "none.json"))
	if out, err := loomResult("check", module); err != nil {
		t.Fatalf("got %s, %v", out, err)
	}
}
