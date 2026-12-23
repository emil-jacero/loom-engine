package kernel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// contractManifest is a workflow whose steps declare what they take in and
// give out. write takes the answer of the gate plan and the findings of
// research, as in the plan of the work.
const contractManifest = `{
  "schema": "loom.workflow/v1",
  "name": "declared",
  "entry": "scope",
  "memory": {"recall": {"description": "The lessons."}},
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"},
      "takes": [{"input": "question"}, {"memory": "recall"}, {"answer": "plan"}, {"step": "scope", "name": "angles"}],
      "gives": [{"name": "angles", "media_type": "application/json"}, {"name": "plan.md", "media_type": "text/markdown"}]},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "research", "revise": "scope"}},
    "research": {"kind": "agent", "module": "./modules/research", "on": {"done": "write"},
      "takes": [{"input": "question"}, {"step": "scope", "name": "angles"}],
      "gives": [{"name": "findings", "media_type": "application/json"}, {"name": "sources/*", "media_type": "text/*"}]},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"},
      "takes": [{"answer": "plan"}, {"step": "research", "name": "findings"}],
      "gives": [{"name": "report.md", "kind": "report", "media_type": "text/markdown"}]}
  }
}`

func TestAManifestWithTakesAndGivesIsRead(t *testing.T) {
	top := topology(t, contractManifest)
	write, _ := top.Step("write")
	if want := []Take{{Answer: "plan"}, {Step: "research", Name: "findings"}}; !reflect.DeepEqual(write.Takes, want) {
		t.Errorf("write takes %v, want %v", write.Takes, want)
	}
	if want := []Give{{Name: "report.md", Kind: "report", MediaType: "text/markdown"}}; !reflect.DeepEqual(write.Gives, want) {
		t.Errorf("write gives %v, want %v", write.Gives, want)
	}
}

// Each case is the good manifest with one mistake. The error names the step
// and the wrong name.
func TestAWrongTakeOrGiveIsRefused(t *testing.T) {
	const takesOfWrite = `"takes": [{"answer": "plan"}, {"step": "research", "name": "findings"}]`
	const givesOfWrite = `"gives": [{"name": "report.md", "kind": "report", "media_type": "text/markdown"}]`
	takes := func(entries string) [2]string { return [2]string{takesOfWrite, `"takes": [` + entries + `]`} }
	gives := func(entries string) [2]string { return [2]string{givesOfWrite, `"gives": [` + entries + `]`} }
	for name, c := range map[string]struct {
		edit [2]string
		want []string
	}{
		"a misspelled name": {takes(`{"step": "research", "name": "findngs"}`), []string{`"write"`, `"findngs"`, "findings, sources/*"}},
		"an unknown step":   {takes(`{"step": "reserch", "name": "findings"}`), []string{`"write"`, `"reserch"`}},
		"a gate as a step":  {takes(`{"step": "plan", "name": "answer"}`), []string{`"write"`, `"plan"`}},
		"an unknown input":  {takes(`{"input": "topic"}`), []string{`"write"`, `"topic"`, "question, prompt"}},
		"an unknown memory": {takes(`{"memory": "lessons"}`), []string{`"write"`, `"lessons"`, "recall"}},
		"an unknown gate":   {takes(`{"answer": "review"}`), []string{`"write"`, `"review"`}},
		"a step as a gate":  {takes(`{"answer": "research"}`), []string{`"write"`, `"research"`}},
		"a step that runs later": {[2]string{`{"step": "scope", "name": "angles"}],
      "gives": [{"name": "findings"`, `{"step": "write", "name": "report.md"}],
      "gives": [{"name": "findings"`}, []string{`"research"`, `"write"`, "never runs before"}},
		"a step that runs once, itself": {takes(`{"step": "write", "name": "report.md"}`), []string{`"write"`, "never runs before"}},
		"a name with no step":           {takes(`{"name": "findings"}`), []string{`"write"`, "entry 1 of takes"}},
		"a step with no name":           {takes(`{"step": "research"}`), []string{`"write"`, "entry 1 of takes"}},
		"two sources in one entry":      {takes(`{"input": "question", "memory": "recall"}`), []string{`"write"`, "entry 1 of takes"}},
		"an empty entry":                {takes(`{}`), []string{`"write"`, "entry 1 of takes"}},
		"a take twice":                  {takes(`{"input": "question"}, {"input": "question"}`), []string{`"write"`, `"question"`, "twice"}},
		"a give twice":                  {gives(`{"name": "a", "media_type": "text/plain"}, {"name": "a", "media_type": "text/html"}`), []string{`"write"`, `"a"`, "twice"}},
		"a give with no media type":     {gives(`{"name": "report.md"}`), []string{`"write"`, `"report.md"`, "media type"}},
		"a media type of one word":      {gives(`{"name": "report.md", "media_type": "markdown"}`), []string{`"write"`, `"markdown"`}},
		"a star inside a name":          {gives(`{"name": "sour*es/a", "media_type": "text/plain"}`), []string{`"write"`, `"sour*es/a"`}},
		"a star alone":                  {gives(`{"name": "*", "media_type": "text/plain"}`), []string{`"write"`, `"*"`}},
		"a kind with a space":           {gives(`{"name": "report.md", "kind": "my report", "media_type": "text/markdown"}`), []string{`"write"`, `"my report"`}},
		"takes on a gate":               {[2]string{`{"kind": "gate",`, `{"kind": "gate", "takes": [],`}, []string{`"plan"`, "gate"}},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.Replace(contractManifest, c.edit[0], c.edit[1], 1)
			if src == contractManifest {
				t.Fatal("the edit changed nothing")
			}
			_, err := ParseManifest([]byte(src))
			if err == nil {
				t.Fatal("the manifest was accepted")
			}
			for _, want := range c.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the error %q does not hold %q", err, want)
				}
			}
		})
	}
}

// The names question, prompt and snapshot belong to Loom, so a launch that
// hands one over always fails. Only a file through a memory may have one.
func TestAGiveWithANameOfLoomIsRefused(t *testing.T) {
	for _, name := range []string{"question", "prompt", "snapshot"} {
		src := strings.Replace(contractManifest, `"name": "report.md"`, `"name": "`+name+`"`, 1)
		if _, err := ParseManifest([]byte(src)); err == nil || !strings.Contains(err.Error(), `"write"`) || !strings.Contains(err.Error(), `"`+name+`"`) {
			t.Errorf("a step gives %s, and the error is %v", name, err)
		}
		if _, err := ParseManifest([]byte(strings.Replace(src, `"description": "The lessons."`, `"description": "The lessons.", "write": true`, 1))); err != nil {
			t.Errorf("a workflow with a memory with write gives %s, and the error is %v", name, err)
		}
	}
}

// A run keeps its topology as JSON. An empty list must not come back as no
// list, because a step with no list is one of an old run, which gets every
// output.
func TestAnEmptyListOfTakesSurvivesTheStore(t *testing.T) {
	for _, s := range []Step{{ID: "a", Kind: KindAgent, Takes: []Take{}, Gives: []Give{}}, {ID: "a", Kind: KindAgent}} {
		data, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		var back Step
		if err := json.Unmarshal(data, &back); err != nil {
			t.Fatal(err)
		}
		if (back.Takes == nil) != (s.Takes == nil) || (back.Gives == nil) != (s.Gives == nil) {
			t.Errorf("%s came back as %+v", data, back)
		}
	}
}

func TestAGiveMatchesNamesAndMediaTypes(t *testing.T) {
	s := Step{Gives: []Give{{Name: "sources/*", MediaType: "text/*"}, {Name: "sources/web/*", MediaType: "*/*"}, {Name: "sources/index.json", MediaType: "application/json"}}}
	for name, want := range map[string]string{
		"sources/a.html": "sources/*", "sources/web/a.pdf": "sources/web/*", "sources/index.json": "sources/index.json",
		"sources/": "", "sources": "", "other": "",
	} {
		if got, _ := s.give(name); got.Name != want {
			t.Errorf("%q is matched by %q, want %q", name, got.Name, want)
		}
	}
	for _, c := range []struct {
		declared, given string
		want            bool
	}{
		{"text/markdown", "text/markdown", true}, {"text/markdown", "Text/Markdown; charset=utf-8", true}, {"text/markdown", "text/html", false},
		{"text/*", "text/html", true}, {"text/*", "application/json", false}, {"*/*", "application/pdf", true}, {"text/markdown", "", false},
	} {
		if got := (Give{MediaType: c.declared}).allows(c.given); got != c.want {
			t.Errorf("%q allows %q: %v, want %v", c.declared, c.given, got, c.want)
		}
	}
}
