package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const topology = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "research", "revise": "scope"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// loom runs one command as the binary would, and returns what it printed.
func loom(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(context.Background(), args, &out); err != nil {
		t.Fatalf("loom %s: %v", strings.Join(args, " "), err)
	}
	return out.String()
}

// The four commands deliver a canned report through a subprocess. A stand-in
// for the dagger CLI answers from files, so the test needs no engine.
func TestTheCommandsDeliverAReport(t *testing.T) {
	root := fakeWorkflowsEnv(t)
	writeFakeWorkflow(t, filepath.Join(root, "stub"), topology, fakeModules{
		"scope":    {"run.json": `{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`},
		"research": {"run.json": `{"outcome": "done", "output": {"findings": []}}`},
		"write": {"run.json": `{"outcome": "done", "output": {"title": "T"},
			"artifacts": [{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": "# The canned report\n"}]}`},
	})

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	if got := loom(t, "status", id); !strings.Contains(got, "waiting") || !strings.Contains(got, "approve, revise") || !strings.Contains(got, "what?") {
		t.Fatalf("status at the gate does not show the plan and the answers:\n%s", got)
	}

	// A new process answers and serves: nothing is held between commands.
	loom(t, "answer", id, "revise", "--comment", "narrower")
	loom(t, "serve", "--drain")
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")

	status := loom(t, "status", id)
	if !strings.Contains(status, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", status)
	}
	var report string
	for line := range strings.SplitSeq(status, "\n") {
		if strings.HasPrefix(line, "artifact  report.md") {
			report = line[strings.LastIndex(line, " ")+1:]
		}
	}
	content, err := os.ReadFile(report)
	if err != nil || string(content) != "# The canned report\n" {
		t.Errorf("the report at %q is %q (err %v)", report, content, err)
	}
	if list := loom(t, "status"); !strings.Contains(list, id) || !strings.Contains(list, "delivered") {
		t.Errorf("the list does not show the run:\n%s", list)
	}

	seen, err := os.ReadFile(filepath.Join(moduleOf(root, "stub", "scope"), "bundle-run.json"))
	if err != nil || !strings.Contains(string(seen), `"comment":"narrower"`) {
		t.Errorf("the second scope launch did not get the comment: %s (err %v)", seen, err)
	}
}
