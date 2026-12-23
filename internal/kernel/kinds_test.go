package kernel

import (
	"fmt"
	"strings"
	"testing"
)

// scoreManifest has one step that gives a score of the kind advisory-score.
const scoreManifest = `{
  "schema": "loom.workflow/v1", "name": "score", "entry": "rate",
  "kinds": {"advisory-score": {"fields": {
    "severity": {"type": "one_of", "at": "/ratings/0/severity", "values": ["low", "moderate", "important", "critical"]},
    "cvss": {"type": "number", "at": "/cvss"},
    "published": {"type": "time", "at": "/published"},
    "title": {"type": "text", "at": "/a~1b/~0title"}
  }}},
  "steps": {"rate": {"kind": "agent", "module": "./modules/rate", "on": {"done": "deliver"},
    "takes": [], "gives": [{"name": "score.json", "kind": "advisory-score", "media_type": "application/json"}]}}
}`

func scored(content string) map[string][]reply {
	return map[string][]reply{"rate": {{out: fmt.Sprintf(`{"outcome": "done", "output": {}, "artifacts": [
		{"name": "score.json", "media_type": "application/json", "content": %q, "why": "The score.", "facts": {"topic": "cve"}}]}`, content)}}}
}

func TestARevisionKeepsItsKindAndTheValuesOfItsFields(t *testing.T) {
	h := newHarness(t, topology(t, scoreManifest), scored(`{"ratings": [{"severity": "important"}], "cvss": 7.50, "published": "2026-12-23", "a/b": {"~title": "A flaw"}}`))
	r := h.start()
	h.drain()
	h.expect(r.ID, Delivered, "rate")
	revs, err := h.store.Revisions(r.ID + "/score.json")
	if err != nil || len(revs) != 1 {
		t.Fatalf("the revisions are %v (%v)", revs, err)
	}
	if got := revs[0].AllFacts()["loom.kind"]; got != "advisory-score" {
		t.Errorf("the fact loom.kind is %q", got)
	}
	if len(revs[0].Facts) != 1 || revs[0].Facts["topic"] != "cve" {
		t.Errorf("the facts of the step are %v", revs[0].Facts)
	}
	values, err := h.store.FieldValues(r.ID+"/score.json", 1)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range values {
		rank := "none"
		if v.Rank != nil {
			rank = fmt.Sprintf("%.1f", *v.Rank)
		}
		got = append(got, v.Name+" "+v.Type+" "+v.Value+" "+rank)
	}
	want := "cvss number 7.50 7.5, published time 2026-12-23 1797984000.0, severity one_of important 2.0, title text A flaw none"
	if strings.Join(got, ", ") != want {
		t.Errorf("the values are\n%s\nwant\n%s", strings.Join(got, ", "), want)
	}
}

func TestAValueThatIsNotThereIsLeftOut(t *testing.T) {
	h := newHarness(t, topology(t, scoreManifest), scored(`{"ratings": [], "cvss": null}`))
	r := h.start()
	h.drain()
	h.expect(r.ID, Delivered, "rate")
	if values, err := h.store.FieldValues(r.ID+"/score.json", 1); err != nil || len(values) != 0 {
		t.Errorf("the values are %v (%v), want none", values, err)
	}
}

func TestAValueThatDoesNotFitItsFieldFailsTheLaunch(t *testing.T) {
	for content, want := range map[string]string{
		`{"ratings": [{"severity": "urgent"}]}`: `"severity"`,
		`{"cvss": "7.5"}`:                       `"cvss"`,
		`{"published": "yesterday"}`:            `"published"`,
		`{"a/b": {"~title": 3}}`:                `"title"`,
		`no json`:                               "no JSON",
	} {
		h := newHarness(t, topology(t, scoreManifest), scored(content))
		r := h.start()
		h.drain()
		h.expect(r.ID, Abandoned, "rate")
		if got := h.reasons(r.ID)[0]; !strings.Contains(got, want) || !strings.Contains(got, `"score.json"`) {
			t.Errorf("%s: the reason is %q, want it to name score.json and %s", content, got, want)
		}
	}
}

func TestAWrongKindIsRefused(t *testing.T) {
	const cvss = `"cvss": {"type": "number", "at": "/cvss"}`
	for name, c := range map[string]struct{ old, new, want string }{
		"no step gives it":      {`"kind": "advisory-score"`, `"kind": "advisory-scoer"`, `"advisory-score"`},
		"no JSON":               {`"kind": "advisory-score", "media_type": "application/json"`, `"kind": "advisory-score", "media_type": "text/markdown"`, `"score.json"`},
		"an unknown type":       {cvss, `"cvss": {"type": "decimal", "at": "/cvss"}`, "decimal"},
		"no place":              {cvss, `"cvss": {"type": "number"}`, "cvss"},
		"a place with no slash": {cvss, `"cvss": {"type": "number", "at": "cvss"}`, `"cvss"`},
		"a place with a bad ~":  {cvss, `"cvss": {"type": "number", "at": "/cv~2ss"}`, `"/cv~2ss"`},
		"values on a number":    {cvss, `"cvss": {"type": "number", "at": "/cvss", "values": ["1"]}`, `"cvss"`},
		"a pick with no value":  {cvss, `"cvss": {"type": "one_of", "at": "/cvss"}`, `"cvss"`},
		"a value twice":         {`"low", "moderate"`, `"low", "low"`, `"low"`},
		"a name with a space":   {`"cvss":`, `"the cvss":`, `"the cvss"`},
	} {
		src := strings.Replace(scoreManifest, c.old, c.new, 1)
		if src == scoreManifest {
			t.Fatalf("%s: the edit changed nothing", name)
		}
		if _, err := ParseManifest([]byte(src)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: the error is %v, want it to name %s", name, err, c.want)
		}
	}
}
