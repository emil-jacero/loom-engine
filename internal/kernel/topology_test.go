package kernel

import (
	"slices"
	"strings"
	"testing"
)

// feedbackTopology wraps a feedback block in a minimal valid topology.
func feedbackTopology(block string) []byte {
	return []byte(`{"name":"toy","steps":[{"id":"a","kind":"agent","function":"f"}],"feedback":` + block + `}`)
}

const goodScopes = `"scopes":{"sources":"Which sources the report uses.","style":"How the report is written."}`

func TestParseTopologyReadsAWellFormedFeedbackBlock(t *testing.T) {
	block := `{` + goodScopes + `,"artifacts":{"report.md":{"ratings":{"overall":{"scale":[1,5],"pass":4},"useful":"thumbs"}},"data.json":{"items":{"path":"advisories","key":"id","fields":{"severity":["LOW","HIGH"]}}}}}`
	topo, err := ParseTopology(feedbackTopology(block))
	if err != nil {
		t.Fatalf("refused a well-formed block: %v", err)
	}
	fb := topo.Feedback
	if fb.Scopes["sources"] != "Which sources the report uses." || fb.Scopes["style"] != "How the report is written." {
		t.Errorf("scopes read as %v", fb.Scopes)
	}
	r := fb.Artifacts["report.md"].Ratings
	if o := r["overall"]; o.Scale != [2]int{1, 5} || o.Pass != 4 || o.Thumbs {
		t.Errorf("overall read as %+v, want scale 1 to 5, pass 4", o)
	}
	if u := r["useful"]; !u.Thumbs {
		t.Errorf("useful read as %+v, want thumbs", u)
	}
	got := fb.Artifacts["data.json"].Items.Fields["severity"]
	if !slices.Equal(got, []string{"LOW", "HIGH"}) {
		t.Errorf("severity read as %v, want LOW and HIGH", got)
	}
}

// Guard: a topology with no block starts as before.
func TestParseTopologyAcceptsNoFeedbackBlock(t *testing.T) {
	src := `{"name":"toy","steps":[{"id":"a","kind":"agent","function":"f"}]}`
	if _, err := ParseTopology([]byte(src)); err != nil {
		t.Errorf("refused a topology with no feedback block: %v", err)
	}
}

func refuses(t *testing.T, block, part string) {
	t.Helper()
	topo, err := ParseTopology(feedbackTopology(block))
	if err == nil {
		t.Fatalf("accepted %s", block)
	}
	if !strings.Contains(err.Error(), part) {
		t.Errorf("error %q does not name %q", err, part)
	}
	if topo.Name != "" || len(topo.Steps) != 0 {
		t.Errorf("returned a topology with the error: %+v", topo)
	}
}

func TestParseTopologyRefusesAScopeWithNoDescription(t *testing.T) {
	refuses(t, `{"scopes":{"style":"How it is written.","sources":""}}`, "sources")
}

func TestParseTopologyRefusesAPassMarkOutsideItsScale(t *testing.T) {
	refuses(t, `{`+goodScopes+`,"artifacts":{"report.md":{"ratings":{"overall":{"scale":[1,5],"pass":7}}}}}`, "overall")
}

func TestParseTopologyRefusesARatingThatIsNeitherAScaleNorThumbs(t *testing.T) {
	refuses(t, `{`+goodScopes+`,"artifacts":{"report.md":{"ratings":{"quality":"stars"}}}}`, "quality")
}

func TestParseTopologyRefusesACorrectableFieldWithNoAllowedValue(t *testing.T) {
	refuses(t, `{`+goodScopes+`,"artifacts":{"data.json":{"items":{"path":"advisories","key":"id","fields":{"severity":[]}}}}}`, "severity")
}
