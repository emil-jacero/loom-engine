package kernel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// The list of methods of an artifact (design.md, A14). A gate lists no
// methods since gate-link: it declares its gate kind (review_gate_test.go).
// A run keeps its topology as the JSON of the parsed Topology, so these tests
// read the list back through that JSON, in the form that A13 gives.

// reread returns the parsed topology as the generic JSON a run keeps.
func reread(t *testing.T, topo Topology) map[string]any {
	t.Helper()
	data, err := json.Marshal(topo)
	if err != nil {
		t.Fatalf("marshal topology: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal topology: %v", err)
	}
	return out
}

func generic(t *testing.T, src string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(src), &v); err != nil {
		t.Fatalf("bad literal %s: %v", src, err)
	}
	return v
}

func refusesTopology(t *testing.T, src []byte, part string) {
	t.Helper()
	topo, err := parseManifest(src)
	if err == nil {
		t.Fatalf("accepted %s", src)
	}
	if !strings.Contains(err.Error(), part) {
		t.Errorf("error %q does not name %q", err, part)
	}
	if topo.Name != "" || len(topo.Steps) != 0 {
		t.Errorf("returned a topology with the error: %+v", topo)
	}
}

// The methods of an artifact in the feedback block.

const goodArtifactMethods = `[{"kind":"command"},{"kind":"annotate","module":"plannotator","function":"annotate"}]`

func TestParseManifestReadsTheMethodsOfAnArtifact(t *testing.T) {
	block := `{"artifacts":{"report.md":{"ratings":{"overall":{"scale":[1,5],"pass":4},"useful":"thumbs"},"methods":` + goodArtifactMethods + `}}}`
	topo, err := parseManifest(feedbackTopology(block))
	if err != nil {
		t.Fatalf("refused a well-formed list: %v", err)
	}
	if r := topo.Feedback.Artifacts["report.md"].Ratings["overall"]; r.Scale != [2]int{1, 5} || r.Pass != 4 {
		t.Errorf("overall read as %+v, want scale 1 to 5, pass 4", r)
	}
	fb, _ := reread(t, topo)["feedback"].(map[string]any)
	arts, _ := fb["artifacts"].(map[string]any)
	report, _ := arts["report.md"].(map[string]any)
	if got, want := report["methods"], generic(t, goodArtifactMethods); !reflect.DeepEqual(got, want) {
		t.Errorf("methods of report.md read as %v, want %v", got, want)
	}
}

func TestParseManifestRefusesAResultOnTheMethodOfAnArtifact(t *testing.T) {
	block := `{"artifacts":{"report.md":{"methods":[{"kind":"annotate","module":"plannotator","function":"annotate","results":{"approve":"approve"}}]}}}`
	refusesTopology(t, feedbackTopology(block), "report.md")
}

// Guard of the sentence of the requirement "A workflow declares the methods
// of an artifact" (spec gate-methods): "A method of the kind annotate on an
// artifact names a module and an optional function". The function may be
// left out, the module may not.
func TestParseManifestRefusesAPageOfAnArtifactWithNoModule(t *testing.T) {
	block := `{"artifacts":{"report.md":{"methods":[{"kind":"annotate","function":"annotate"}]}}}`
	refusesTopology(t, feedbackTopology(block), "no module")
}

func TestParseManifestRefusesAnInputOnTheMethodOfAnArtifact(t *testing.T) {
	block := `{"artifacts":{"report.md":{"methods":[{"kind":"annotate","module":"plannotator","function":"annotate","inputs":["report.md"]}]}}}`
	refusesTopology(t, feedbackTopology(block), "report.md")
}
