package kernel

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// reasons returns the reason of each failed launch of the run.
func (h *harness) reasons(id string) []string {
	h.t.Helper()
	entries, err := h.store.Journal(id)
	if err != nil {
		h.t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.Event != EventRetry {
			continue
		}
		var body struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			h.t.Fatal(err)
		}
		out = append(out, body.Reason)
	}
	return out
}

// A thing that the step did not declare ends the launch as invalid. The
// second launch ends the step, and nothing of either is stored.
func TestAStepThatGivesTooMuchFailsTheLaunch(t *testing.T) {
	file := func(name, mediaType string) string {
		return `{"name": "` + name + `", "media_type": "` + mediaType + `", "content": "x", "why": "w"}`
	}
	for name, c := range map[string]struct {
		envelope string
		want     []string
	}{
		"data":               {`{"outcome": "done", "output": {"angles": [], "extra": 1}}`, []string{`"scope"`, `"extra"`, "angles, plan.md"}},
		"a file":             {`{"outcome": "done", "output": {}, "artifacts": [` + file("notes.md", "text/markdown") + `]}`, []string{`"scope"`, `"notes.md"`}},
		"another media type": {`{"outcome": "done", "output": {}, "artifacts": [` + file("plan.md", "text/html") + `]}`, []string{`"scope"`, `"plan.md"`, `"text/html"`, `"text/markdown"`}},
		"a file as data":     {`{"outcome": "done", "output": {"plan.md": "x"}}`, []string{`"scope"`, `"plan.md"`, `"application/json"`}},
		"one name for two":   {`{"outcome": "done", "output": {"angles": []}, "artifacts": [` + file("angles", "application/json") + `]}`, []string{`"angles"`, "one thing"}},
		"no object":          {`{"outcome": "done", "output": ["a"]}`, []string{"no JSON object"}},
		"with another end":   {`{"outcome": "limit", "output": null, "artifacts": [` + file("notes.md", "text/markdown") + `]}`, []string{`"notes.md"`}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, topology(t, contractManifest), map[string][]reply{"scope": {{out: c.envelope}}})
			r := h.start()
			h.drain()
			h.expect(r.ID, Abandoned, "scope")
			reasons := h.reasons(r.ID)
			if len(reasons) != MaxLaunches {
				t.Fatalf("the run has the failed launches %q, want %d", reasons, MaxLaunches)
			}
			for _, want := range c.want {
				if !strings.Contains(reasons[0], want) {
					t.Errorf("the reason %q does not hold %q", reasons[0], want)
				}
			}
			if revs, err := h.store.RunRevisions(r.ID); err != nil || len(revs) != 0 {
				t.Errorf("the run stored %v (%v)", revs, err)
			}
		})
	}
}

func TestTheDataOfAStepIsAnArtifact(t *testing.T) {
	h := newHarness(t, topology(t, contractManifest), declaredReplies())
	r := h.start()
	h.drain()
	h.answer(r.ID, "revise", "")
	h.drain()
	h.answer(r.ID, "approve", "")
	h.drain()
	h.expect(r.ID, Delivered, "write")
	revs, err := h.store.RunRevisions(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range revs {
		content, err := os.ReadFile(h.store.Artifacts.Path(v.Digest))
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, strings.TrimPrefix(v.Artifact, r.ID+"/")+" "+v.Step+" "+v.MediaType+" "+strings.TrimSpace(string(content)))
	}
	want := []string{
		`angles scope application/json ["first"]`, "plan.md scope text/markdown # The plan",
		`angles scope application/json ["first"]`, "plan.md scope text/markdown # The plan",
		`findings research application/json ["found"]`, "sources/a.html research text/html <p>a</p>",
		"report.md write text/markdown # R",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the run wrote\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if revs[2].Number != 2 || revs[0].Why != "The data angles that the step scope gave." {
		t.Errorf("the second angles have the number %d, and the first the why %q", revs[2].Number, revs[0].Why)
	}
}

// The names that say what a run took in stay with Loom, for data too. A
// workflow with a memory with write passes the check with such a name.
func TestDataCannotTakeANameOfLoom(t *testing.T) {
	src := strings.Replace(contractManifest, `"gives": [{"name": "angles"`, `"gives": [{"name": "question", "media_type": "application/json"}, {"name": "angles"`, 1)
	src = strings.Replace(src, `"description": "The lessons."`, `"description": "The lessons.", "write": true`, 1)
	h := newHarness(t, topology(t, src), map[string][]reply{"scope": {ok(`{"question": "mine"}`)}})
	r := h.start()
	h.drain()
	h.expect(r.ID, Abandoned, "scope")
	if got := h.reasons(r.ID); !strings.Contains(got[0], "belongs to Loom") {
		t.Errorf("the reason is %q", got[0])
	}
}
