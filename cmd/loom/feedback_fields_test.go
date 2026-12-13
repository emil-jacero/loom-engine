package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const noFeedbackTopology = `{
  "schema": "loom.workflow/v1",
  "name": "plain",
  "entry": "write",
  "steps": {"write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}}
}`

var fieldScopes = [][2]string{
	{"sources", "Which sources the report uses, and how it cites them."},
	{"style", "How the report is written and laid out."},
	{"coverage", "Which parts of the question the report answers, and which it misses."},
}

// checkFieldsOutput checks that the output names each scope followed by its own
// description, and that overall (scale 1 to 5, pass mark 4) and useful (thumbs)
// come after report.md and before the next artifact. It pins no layout.
func checkFieldsOutput(t *testing.T, what, got string) {
	t.Helper()
	for _, s := range fieldScopes {
		at := strings.Index(got, s[0])
		if at < 0 {
			t.Errorf("%s does not name the scope %q:\n%s", what, s[0], got)
			continue
		}
		rest := got[at+len(s[0]):]
		d := strings.Index(rest, s[1])
		if d < 0 {
			t.Errorf("%s has no description %q after the scope %q:\n%s", what, s[1], s[0], got)
			continue
		}
		for _, other := range fieldScopes {
			if other[0] != s[0] && strings.Contains(rest[:d], other[0]) {
				t.Errorf("%s: the description of %q does not follow it directly:\n%s", what, s[0], got)
			}
		}
	}
	art := strings.Index(got, "report.md")
	if art < 0 {
		t.Errorf("%s does not name report.md:\n%s", what, got)
		return
	}
	under := got[art+len("report.md"):]
	if n := strings.Index(under, "advisories.json"); n >= 0 {
		under = under[:n]
	}
	o := strings.Index(under, "overall")
	u := strings.Index(under, "useful")
	if o < 0 || u < 0 {
		t.Errorf("%s does not list overall and useful under report.md:\n%s", what, got)
		return
	}
	seg := under[o+len("overall"):]
	if u > o {
		seg = under[o+len("overall") : u]
	}
	for _, p := range []string{"1", "5", "4"} {
		if !strings.Contains(seg, p) {
			t.Errorf("%s: overall has no %q in its scale or pass mark:\n%s", what, p, got)
		}
	}
	if !strings.Contains(under[u:], "thumbs") {
		t.Errorf("%s: useful is not shown as thumbs:\n%s", what, got)
	}
}

// fieldsEnv sets up the workflow folder stub, with the manifest given, for
// the stand-in for dagger.
func fieldsEnv(t *testing.T, manifest string) {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	writeFakeWorkflow(t, filepath.Join(root, "stub"), manifest, fakeModules{"write": {}})
}

// No real workflow folder lacks a feedback block, so this scenario runs on a
// workflow folder of the test.
func TestFeedbackFieldsOfARunWithNoBlockSaySo(t *testing.T) {
	fieldsEnv(t, noFeedbackTopology)
	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	mustContain(t, "the fields", loom(t, "feedback", "fields", id), "no feedback fields")
}
