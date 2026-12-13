package kernel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// The list of methods of a gate and of an artifact (design.md, A13 and A14).
// A run keeps its topology as the JSON of the parsed Topology, so these tests
// read the list back through that JSON, in the form that A13 gives.

// gateTopology puts a gate after an agent step named "scope".
func gateTopology(gate string) []byte {
	return manifestOf(`{"id":"scope","kind":"agent","module":"./modules/f","max_visits":3},` + gate)
}

// planGate is the gate of A13 with the given list of methods.
func planGate(methods string) string {
	return `{"id":"plan","kind":"gate","answers":["approve","revise"],` +
		`"on":{"approve":"deliver","revise":"scope"},"methods":` + methods + `}`
}

const goodGateMethods = `[{"kind":"command"},` +
	`{"kind":"annotate","module":"plannotator","function":"annotate",` +
	`"inputs":["plan.md"],"results":{"approve":"approve","feedback":"revise"}}]`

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
	topo, err := ParseManifest(src)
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

func TestParseManifestReadsTheMethodsOfAGate(t *testing.T) {
	topo, err := ParseManifest(gateTopology(planGate(goodGateMethods)))
	if err != nil {
		t.Fatalf("refused a well-formed list: %v", err)
	}
	steps, _ := reread(t, topo)["steps"].([]any)
	if len(steps) != 2 {
		t.Fatalf("read %d steps, want 2", len(steps))
	}
	var gate map[string]any
	for _, s := range steps {
		if step, _ := s.(map[string]any); step["id"] == "plan" {
			gate = step
		}
	}
	if got, want := gate["methods"], generic(t, goodGateMethods); !reflect.DeepEqual(got, want) {
		t.Errorf("methods of the gate read as %v, want %v", got, want)
	}
}

// Guard: a gate with no list of methods starts as before.
func TestParseManifestAcceptsAGateWithNoMethods(t *testing.T) {
	gate := `{"id":"plan","kind":"gate","answers":["approve","revise"],"on":{"approve":"deliver","revise":"scope"}}`
	if _, err := ParseManifest(gateTopology(gate)); err != nil {
		t.Errorf("refused a gate with no list of methods: %v", err)
	}
}

func TestParseManifestRefusesAnUnknownKindOfMethod(t *testing.T) {
	refusesTopology(t, gateTopology(planGate(`[{"kind":"form"}]`)), "form")
}

func TestParseManifestRefusesAnEmptyListOfMethods(t *testing.T) {
	refusesTopology(t, gateTopology(planGate(`[]`)), "plan")
}

func TestParseManifestRefusesAPageWithNoModule(t *testing.T) {
	methods := `[{"kind":"annotate","function":"annotate","inputs":["plan.md"],"results":{"approve":"approve","feedback":"revise"}}]`
	refusesTopology(t, gateTopology(planGate(methods)), "module")
}

func TestParseManifestRefusesAResultThatMapsToAnUndeclaredAnswer(t *testing.T) {
	methods := `[{"kind":"annotate","module":"plannotator","function":"annotate","inputs":["plan.md"],"results":{"approve":"approve","feedback":"reject"}}]`
	refusesTopology(t, gateTopology(planGate(methods)), "reject")
}

// Scenario: A page with two inputs is refused: the error says that a page
// takes one input.
// A workflow manifest is the only form of a topology once the legacy list
// goes, so the error of the manifest check must say what the scenario says.
// The schema check alone reports only the field that breaks it.
func TestParseManifestRefusesAPageWithTwoInputs(t *testing.T) {
	methods := `[{"kind":"annotate","module":"plannotator","function":"annotate","inputs":["plan.md","notes.md"],"results":{"approve":"approve","feedback":"revise"}}]`
	refusesTopology(t, gateTopology(planGate(methods)), "one input")
}

// Scenario: A command method that names a module is refused: the error says
// that the method command names no module.
// A workflow manifest is the only form of a topology once the legacy list
// goes, so the error of the manifest check must say what the scenario says.
// The schema check alone reports only the field that breaks it.
func TestParseManifestRefusesACommandMethodThatNamesAModule(t *testing.T) {
	refusesTopology(t, gateTopology(planGate(`[{"kind":"command","module":"plannotator"}]`)), "names no module")
}

// Scenario: A page input with no name is refused: the error says that the
// input has no name.
// A workflow manifest is the only form of a topology once the legacy list
// goes, so the error of the manifest check must say what the scenario says.
// The schema check alone reports only the field that breaks it.
func TestParseManifestRefusesAPageInputWithNoName(t *testing.T) {
	methods := `[{"kind":"annotate","module":"plannotator","function":"annotate","inputs":[""],"results":{"approve":"approve","feedback":"revise"}}]`
	refusesTopology(t, gateTopology(planGate(methods)), "no name")
}

// Scenario: A page result with an unknown key is refused.
func TestParseManifestRefusesAPageResultWithAnUnknownKey(t *testing.T) {
	methods := `[{"kind":"annotate","module":"plannotator","function":"annotate","inputs":["plan.md"],"results":{"approve":"approve","feedback":"revise","later":"revise"}}]`
	refusesTopology(t, gateTopology(planGate(methods)), "later")
}

func TestParseManifestRefusesAListOfMethodsOnAnAgentStep(t *testing.T) {
	src := manifestOf(`{"id":"gather","kind":"agent","module":"./modules/f","methods":[{"kind":"command"}]}`)
	refusesTopology(t, src, "gather")
}

// The rules of A14 that no scenario names, for the Done when line of S1. A
// page with no function is no longer refused: a workflow manifest defaults
// it to annotate (TestParseManifestDefaultsGateAnnotateFunction).

func TestParseManifestRefusesAPageAtAGateWithNoResultForFeedback(t *testing.T) {
	methods := `[{"kind":"annotate","module":"plannotator","function":"annotate","inputs":["plan.md"],"results":{"approve":"approve"}}]`
	refusesTopology(t, gateTopology(planGate(methods)), "feedback")
}

func TestParseManifestRefusesTheCommandLineListedTwice(t *testing.T) {
	refusesTopology(t, gateTopology(planGate(`[{"kind":"command"},{"kind":"command"}]`)), "command")
}

// The methods of an artifact in the feedback block.

const goodArtifactMethods = `[{"kind":"command"},{"kind":"annotate","module":"plannotator","function":"annotate"}]`

func TestParseManifestReadsTheMethodsOfAnArtifact(t *testing.T) {
	block := `{"artifacts":{"report.md":{"ratings":{"overall":{"scale":[1,5],"pass":4},"useful":"thumbs"},"methods":` + goodArtifactMethods + `}}}`
	topo, err := ParseManifest(feedbackTopology(block))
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
