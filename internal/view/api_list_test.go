package view_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

type listing struct {
	Artifacts []view.Listed
	Fields    map[string]kernel.KindField
}

// packages gives the rows of a list by the field package.
func (l listing) packages() string {
	names := make([]string, len(l.Artifacts))
	for i, a := range l.Artifacts {
		names[i], _ = a.Fields["package"].(string)
	}
	return strings.Join(names, " ")
}

func (a api) list(query string) listing {
	a.t.Helper()
	var l listing
	a.get("/api/artifacts?"+query, &l)
	return l
}

func (a api) correct(address string, revision int, field, value string) {
	a.t.Helper()
	body, _ := json.Marshal(map[string]any{"target": map[string]any{"artifact": address, "revision": revision, "selector": map[string]string{"field": field}},
		"kind": "correction", "value": value, "reason": "It is wrong."})
	a.want(a.do("POST", "/api/feedback", string(body), "Content-Type", asJSON), 201, nil)
}

// tenScores stores ten made-up scores, each in a run of its own, the oldest
// first, and returns their addresses by package.
func (a api) tenScores() map[string]string {
	a.t.Helper()
	at := map[string]string{}
	for _, s := range []struct{ name, severity, more string }{
		{"anvil", "low", `,"cvss":2.5,"published":"2026-12-01"`},
		{"brass", "critical", `,"cvss":10,"published":"2026-12-02T08:00:00+01:00"`},
		{"cedar", "moderate", `,"cvss":5.5`},
		{"dune", "important", `,"cvss":9`},
		{"ember", "critical", `,"cvss":9.8,"published":"2026-11-30T23:00:00Z"`},
		{"fjord", "low", ``},
		{"grain", "important", `,"cvss":7.5`},
		{"heron", "moderate", `,"cvss":4.0`},
		{"ivory", "critical", `,"cvss":9.1`},
		{"jetty", "low", `,"cvss":3.1`},
	} {
		r := a.scored(fmt.Sprintf(`{"package":%q,"severity":%q%s}`, s.name, s.severity, s.more))
		at[s.name] = "loom:" + r.ID + "/score.json"
	}
	return at
}

func TestTenScoresAreListedBySeverity(t *testing.T) {
	a := newAPI(t)
	a.tenScores()
	for query, want := range map[string]string{
		"sort=-severity,-time":                       "ivory ember brass grain dune heron cedar jetty fjord anvil",
		"sort=-severity,time":                        "brass ember ivory dune grain cedar heron anvil fjord jetty",
		"sort=severity,package":                      "anvil fjord jetty cedar heron dune grain brass ember ivory",
		"sort=-time":                                 "jetty ivory heron grain fjord ember dune cedar brass anvil",
		"sort=-cvss":                                 "brass ember ivory dune grain cedar heron jetty anvil fjord", // 10 before 9.8, and none last
		"sort=cvss":                                  "anvil jetty heron cedar grain dune ivory ember brass fjord",
		"where=severity:important&sort=-cvss":        "dune grain",
		"where=severity:low&where=cvss:3.10":         "jetty",
		"where=cvss:4":                               "heron",
		"where=package:cedar":                        "cedar",
		"where=published:2026-12-02T07:00:00Z":       "brass",
		"where=severity:low&where=severity:critical": "",
	} {
		if got := a.list("kind=advisory-score&" + query).packages(); got != want {
			t.Errorf("%s:\n got %s\nwant %s", query, got, want)
		}
	}
	l := a.list("kind=advisory-score&where=package:brass")
	if f := l.Fields["severity"]; len(l.Fields) != 4 || f.Type != "one_of" || strings.Join(f.Values, " ") != "low moderate important critical" || f.At != "/severity" {
		t.Errorf("the declaration is %+v", l.Fields)
	}
	row := l.Artifacts[0]
	if row.Kind != "advisory-score" || row.Address != "loom:"+row.Name || row.Fields["cvss"] != 10.0 || row.Corrections == nil {
		t.Errorf("the row is %+v", row)
	}
	if v := row.Revision; v.Number != 1 || !strings.HasPrefix(v.Digest, "sha256:") || v.Size == nil || v.Author.Kind != kernel.ActorLaunch || v.Facts["loom.kind"] != "advisory-score" || v.Facts["loom.step"] != "score" {
		t.Errorf("the revision is %+v", v)
	}
}

func TestAListShowsTheNewestRevisionAndGoesByItsLastCorrection(t *testing.T) {
	a := newAPI(t)
	at := a.tenScores()
	write := func(score string) {
		t.Helper()
		a.want(a.do("POST", "/api/artifacts/mine?kind=advisory-score", score, "Content-Type", asJSON), 201, nil)
	}
	write(`{"package":"mine","severity":"critical"}`)
	a.correct("loom:mine", 1, "severity", "low") // of a revision that is not the newest
	write(`{"package":"mine","severity":"moderate"}`)
	if got := a.list("kind=advisory-score&where=severity:moderate&sort=time").packages(); got != "cedar heron mine" {
		t.Errorf("by the newest revision: %s", got)
	}
	if got := a.list("kind=advisory-score&where=severity:critical&sort=time").packages(); got != "brass ember ivory" {
		t.Errorf("an old revision still counts: %s", got)
	}

	a.correct(at["anvil"], 1, "severity", "important")
	a.correct(at["anvil"], 1, "severity", "critical")
	a.correct(at["anvil"], 1, "cvss", "9.9")
	l := a.list("kind=advisory-score&where=severity:critical&sort=-cvss")
	if l.packages() != "brass anvil ember ivory" {
		t.Errorf("by the last correction: %s", l.packages())
	}
	row := l.Artifacts[1]
	if row.Fields["severity"] != "low" || len(row.Corrections) != 3 || string(row.Corrections[1].Value) != `"critical"` || row.Corrections[1].Target.Revision != 1 {
		t.Errorf("the corrected row is %+v", row)
	}
}

// Scenario: The same content again
func TestACorrectionStaysWhileTheContentIsTheSame(t *testing.T) {
	a := newAPI(t)
	// A run that goes on with nothing changed writes the same score again.
	write := func(score string) {
		t.Helper()
		a.want(a.do("POST", "/api/artifacts/mine?kind=advisory-score", score, "Content-Type", asJSON), 201, nil)
	}
	a.scored(`{"package":"other","severity":"moderate"}`)
	low := `{"package":"mine","severity":"low"}`
	write(low)
	a.correct("loom:mine", 1, "severity", "critical")
	write(`{"package":"mine","severity":"low","cvss":1}`)
	if l := a.list("kind=advisory-score&where=package:mine"); len(l.Artifacts[0].Corrections) != 0 {
		t.Errorf("the correction of other content is shown: %+v", l.Artifacts[0])
	}
	write(low)
	if l := a.list("kind=advisory-score&where=package:mine"); len(l.Artifacts[0].Corrections) != 0 {
		t.Errorf("a correction is back after other content came in between: %+v", l.Artifacts[0])
	}
	a.correct("loom:mine", 3, "severity", "important")
	write(low)
	write(low)
	a.correct("loom:mine", 4, "severity", "critical")
	l := a.list("kind=advisory-score&where=severity:critical")
	if l.packages() != "mine" {
		t.Fatalf("the list by the correction holds %q, want mine", l.packages())
	}
	row := l.Artifacts[0]
	if row.Revision.Number != 5 || row.Fields["severity"] != "low" || len(row.Corrections) != 2 ||
		row.Corrections[0].Target.Revision != 3 || row.Corrections[1].Target.Revision != 4 {
		t.Errorf("the row is %+v, want revision 5 with the corrections of 3 and 4", row)
	}
}

func TestAListOfNoKindHoldsEveryArtifact(t *testing.T) {
	a := newAPI(t)
	if raw := a.list(""); raw.Artifacts == nil || raw.Fields == nil {
		t.Errorf("an empty store gives %+v", raw)
	}
	a.scored(`{"severity":"low"}`)
	a.want(a.do("POST", "/api/artifacts/notes", "x", "Content-Type", "text/plain"), 201, nil)
	l := a.list("sort=-time")
	if len(l.Artifacts) < 2 || l.Artifacts[0].Name != "notes" || l.Artifacts[0].Kind != "" {
		t.Errorf("the list of all is %+v", l.Artifacts)
	}
	if l := a.list("kind=unheard-of&sort=time"); len(l.Artifacts) != 0 || l.Artifacts == nil {
		t.Errorf("an unknown kind gives %+v", l.Artifacts)
	}
}

func TestARuleThatAsksForWhatTheKindDoesNotHaveIsRefused(t *testing.T) {
	a := newAPI(t)
	a.scored(`{"severity":"low"}`)
	for _, query := range []string{"where=color:red", "where=severity", "where=time:2026-12-01", "sort=color", "sort=-severity,color",
		"where=severity:awful", "where=cvss:high", "where=cvss:NaN", "where=published:soon"} {
		t.Log(a.refuses(a.do("GET", "/api/artifacts?kind=advisory-score&"+query, ""), 400))
	}
	t.Log(a.refuses(a.do("GET", "/api/artifacts?where="+url.QueryEscape("severity:low"), ""), 400))
}

func TestAScoreFromBeforeAnyRunDeclaredItsKindIsListedByItsFields(t *testing.T) {
	a := newAPI(t)
	if l := a.list("kind=advisory-score&where=severity:low&sort=-severity,-time"); l.Artifacts == nil || len(l.Artifacts) != 0 {
		t.Fatalf("a new store lists %+v, want an empty list", l.Artifacts)
	}
	for name, score := range map[string]string{"early": `{"package":"early","severity":"critical"}`, "broken": "no JSON"} {
		a.want(a.do("POST", "/api/artifacts/"+name+"?kind=advisory-score", score, "Content-Type", asJSON), 201, nil)
	}
	a.scored(`{"package":"later","severity":"low"}`)
	l := a.list("kind=advisory-score&sort=-severity")
	if l.packages() != "early later " || l.Artifacts[0].Fields["severity"] != "critical" || l.Artifacts[2].Name != "broken" {
		t.Errorf("the list is %+v", l.Artifacts)
	}
	if got := a.list("kind=advisory-score&where=severity:critical").packages(); got != "early" {
		t.Errorf("by severity: %s", got)
	}
}
