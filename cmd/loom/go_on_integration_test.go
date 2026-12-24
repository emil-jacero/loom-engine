//go:build integration

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The stub goes on from each of its steps on the engine of Loom, with a
// change of each kind, and the report says what the change made of it.
func TestTheStubGoesOnFromEachOfItsSteps(t *testing.T) {
	stubManifestEnv(t)
	old := startRun(t, "stub", "why is the sky blue?")
	loom(t, "serve", "--drain")
	loom(t, "answer", old, "revise", "--comment", "narrower")
	loom(t, "serve", "--drain")
	loom(t, "answer", old, "approve")
	loom(t, "serve", "--drain")
	if got := statusOf(t, old); got != "delivered" {
		t.Fatalf("the run is %s\n%s", got, loom(t, "status", old))
	}
	before := loom(t, "status", old)

	better, err := json.Marshal([]map[string]string{{"question": "A better question", "why": "it is better"}})
	if err != nil {
		t.Fatal(err)
	}
	angles := filepath.Join(t.TempDir(), "angles.json")
	if err := os.WriteFile(angles, better, 0o644); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for step, change := range map[string][]string{
		"scope":    {"--comment", "plan=wider"},
		"plan":     nil,
		"research": {"--thing", "scope/angles=" + angles},
		"write":    {"--input", "question=how is the sky blue?"},
	} {
		ids[step] = strings.TrimSpace(loom(t, append([]string{"go-on", old, step}, change...)...))
	}
	loom(t, "serve", "--drain")
	for _, step := range []string{"scope", "plan"} {
		loom(t, "answer", ids[step], "approve")
	}
	loom(t, "serve", "--drain")
	for step, want := range map[string]struct{ launched, artifact, text string }{
		"scope":    {"scope research write", "plan.md", "wider"},
		"plan":     {"research write", "report.md", "why is the sky blue?"},
		"research": {"research write", "report.md", "A better question"},
		"write":    {"write", "report.md", "how is the sky blue?"},
	} {
		status := loom(t, "status", ids[step])
		var launched []string
		for line := range strings.Lines(status) {
			if _, name, ok := strings.Cut(line, " loom.step.start "); ok {
				launched = append(launched, strings.TrimSpace(name))
			}
		}
		if got := strings.Join(launched, " "); got != want.launched || statusOf(t, ids[step]) != "delivered" {
			t.Errorf("from %s: launched %q, want %q\n%s", step, got, want.launched, status)
		}
		if got := loom(t, "artifact", "show", ids[step]+"/"+want.artifact); !strings.Contains(got, want.text) {
			t.Errorf("from %s: %s does not hold %q:\n%s", step, want.artifact, want.text, got)
		}
	}
	if after := loom(t, "status", old); after != before {
		t.Errorf("the old run has changed:\n%s", after)
	}
}
