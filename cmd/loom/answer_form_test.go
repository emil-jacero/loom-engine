package main

import (
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The tests of loom answer --field at a form gate, and of the answer that
// loom view gives the viewer at a form (gate-link, slice S5; design.md,
// Interface sheet, loom commands and Viewer server). Each runs loom through
// run() on a temp LOOM_HOME, with the stand-in for dagger that answers from
// files and keeps the bundle of each call in the module folder.

// formTopology writes a draft, then waits at the form decide, whose answer
// go leads to publish. The form has a required number budget, an optional
// pick model of small and large, an optional text note and an optional
// boolean rush.
const formTopology = `{
  "schema": "loom.workflow/v1",
  "name": "budget-flow",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "decide"}},
    "decide": {"kind": "gate", "gate_kind": "form", "answers": ["go", "stop"], "on": {"go": "publish", "stop": "abandon"},
      "fields": {
        "budget": {"type": "number", "required": true},
        "model": {"type": "one_of", "values": ["small", "large"]},
        "note": {"type": "text"},
        "rush": {"type": "boolean"}}},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  }
}`

// formWorld is a run that waits at the form decide, and the workflow folder
// of the run, where the stand-in keeps the bundle of publish.
type formWorld struct {
	run, dir string
}

func newFormWorld(t *testing.T) formWorld {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	dir := filepath.Join(root, "budget")
	writeFakeWorkflow(t, dir, formTopology, fakeModules{
		"write":   {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
		"publish": {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
	})
	id := strings.TrimSpace(loom(t, "start", "budget", "how much may we spend?"))
	loom(t, "serve", "--drain")
	w := formWorld{run: id, dir: dir}
	if got := recorded(t, id); got.Status != "waiting" || got.State != "decide" {
		t.Fatalf("the run is %s at %s, want it to wait at the form decide", got.Status, got.State)
	}
	return w
}

// answerOfPublish returns the answer in the bundle that publish was handed.
func (w formWorld) answerOfPublish(t *testing.T) map[string]any {
	t.Helper()
	bundle := keptBundle(t, w.dir, "publish")
	a, ok := bundle["answer"].(map[string]any)
	if !ok {
		t.Fatalf("the bundle of publish holds no answer: %v", bundle)
	}
	return a
}

// refused runs loom answer with the arguments after the run, checks that it
// fails with an error that holds each part, and that the run's row, its
// journal and its feedback records are the same as before.
func (w formWorld) refused(t *testing.T, args []string, parts ...string) {
	t.Helper()
	before := recorded(t, w.run)
	feedback := loom(t, "feedback", "list", w.run)
	got := loomFails(t, append([]string{"answer", w.run}, args...)...)
	mustContain(t, "the error of loom answer "+strings.Join(args, " "), got, parts...)
	if after := recorded(t, w.run); !reflect.DeepEqual(after, before) {
		t.Errorf("the run changed:\nbefore %+v\nafter  %+v", before, after)
	}
	if after := loom(t, "feedback", "list", w.run); after != feedback {
		t.Errorf("the feedback records changed:\nbefore %s\nafter  %s", feedback, after)
	}
}

// --- The Done when line of the slice ---

func TestAnswerWithTheRequiredFieldMovesTheFormOnAndTheNextBundleHoldsIt(t *testing.T) {
	// Scenario: Done when of S5
	// Done when: a run that waits at a form with a required number field moves on after loom answer <run> go --field budget=5, the bundle of its next step holds the field budget with the number 5, and the same answer with no budget is refused with nothing written
	// Fails when: loom answer <run> go --field budget=5 at the form decide fails, does not print the run as ready at publish, or the bundle of publish holds another answer than go at decide, or other fields than exactly budget with the number 5 (as the text "5")
	w := newFormWorld(t)
	got := loom(t, "answer", w.run, "go", "--field", "budget=5")
	if want := w.run + ": ready at publish"; strings.TrimSpace(got) != want {
		t.Errorf("loom answer printed %q, want %q", strings.TrimSpace(got), want)
	}
	loom(t, "serve", "--drain")
	a := w.answerOfPublish(t)
	if a["answer"] != "go" || a["step"] != "decide" {
		t.Errorf("the bundle of publish holds the answer %v, want go at decide", a)
	}
	if want := map[string]any{"budget": float64(5)}; !reflect.DeepEqual(a["fields"], want) {
		t.Errorf("the bundle of publish holds the fields %#v, want %v", a["fields"], want)
	}
}

func TestAnswerReadsAFieldFlagWithAnEqualsSignAlike(t *testing.T) {
	// Scenario: A field flag with an equals sign is read alike
	// Guard: loom answer reads --field=<name>=<value> since S5; the owner kept it at verify (F211).
	// Fails when: loom answer <run> go --field=budget=5 at the form decide fails, does not print the run as ready at publish, or the bundle of publish holds other fields than exactly budget with the number 5, as when the flag is read as the field "budget=5" or the value "=5"
	w := newFormWorld(t)
	got := loom(t, "answer", w.run, "go", "--field=budget=5")
	if want := w.run + ": ready at publish"; strings.TrimSpace(got) != want {
		t.Errorf("loom answer printed %q, want %q", strings.TrimSpace(got), want)
	}
	loom(t, "serve", "--drain")
	if want := map[string]any{"budget": float64(5)}; !reflect.DeepEqual(w.answerOfPublish(t)["fields"], want) {
		t.Errorf("the bundle of publish holds the fields %#v, want %v", w.answerOfPublish(t)["fields"], want)
	}
}

func TestAnswerWithNoRequiredFieldIsRefusedWithNothingWritten(t *testing.T) {
	// Done when: a run that waits at a form with a required number field moves on after loom answer <run> go --field budget=5, the bundle of its next step holds the field budget with the number 5, and the same answer with no budget is refused with nothing written
	// Scenario: A missing required field is refused
	// Fails when: loom answer <run> go with no --field, or with only the optional model, at the form decide succeeds, gives an error that does not name budget, or changes the run's row, its journal or its feedback records
	rows := []struct {
		name string
		args []string
	}{
		{"no field", []string{"go"}},
		{"only the optional model", []string{"go", "--field", "model=small"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newFormWorld(t)
			w.refused(t, row.args, "budget")
		})
	}
}

// --- The fields of the command line ---

func TestAnswerTakesTheFieldsOfAFormFromTheCommandLine(t *testing.T) {
	// Scenario: A form takes its fields from the command line
	// Fails when: loom answer <run> go --field budget=5 --field model=large at the form decide fails, leaves the run waiting, or the bundle of publish holds other fields than exactly budget with the number 5 and model with large
	w := newFormWorld(t)
	got := loom(t, "answer", w.run, "go", "--field", "budget=5", "--field", "model=large")
	mustContain(t, "the output of loom answer", got, w.run+": ready at publish")
	loom(t, "serve", "--drain")
	want := map[string]any{"budget": float64(5), "model": "large"}
	if a := w.answerOfPublish(t); !reflect.DeepEqual(a["fields"], want) {
		t.Errorf("the bundle of publish holds the fields %#v, want %v", a["fields"], want)
	}
}

func TestAnswerReadsEachFieldValueByTheTypeOfItsField(t *testing.T) {
	// Scenario: A form takes its fields from the command line
	// Fails when: loom answer reads a --field value by another rule than the type of its field: a number for number (5, 2.5, 0), true or false for boolean, the text as it is for text and one_of (a note of digits stays the text "5", a note with a space and an equals sign stays whole); or the bundle of publish holds other fields than the ones given
	rows := []struct {
		name  string
		flags []string
		want  map[string]any
	}{
		{"a decimal budget", []string{"budget=2.5"}, map[string]any{"budget": 2.5}},
		{"a budget of zero", []string{"budget=0"}, map[string]any{"budget": float64(0)}},
		{"rush true", []string{"budget=5", "rush=true"}, map[string]any{"budget": float64(5), "rush": true}},
		{"rush false", []string{"budget=5", "rush=false"}, map[string]any{"budget": float64(5), "rush": false}},
		{"a note of digits", []string{"budget=5", "note=5"}, map[string]any{"budget": float64(5), "note": "5"}},
		{"a note with a space and an equals sign", []string{"budget=5", "note=keep it cheap=yes"},
			map[string]any{"budget": float64(5), "note": "keep it cheap=yes"}},
		{"the pick small", []string{"budget=5", "model=small"}, map[string]any{"budget": float64(5), "model": "small"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newFormWorld(t)
			args := []string{"answer", w.run, "go"}
			for _, f := range row.flags {
				args = append(args, "--field", f)
			}
			mustContain(t, "the output of loom answer", loom(t, args...), w.run+": ready at publish")
			loom(t, "serve", "--drain")
			if a := w.answerOfPublish(t); !reflect.DeepEqual(a["fields"], row.want) {
				t.Errorf("the bundle of publish holds the fields %#v, want %v", a["fields"], row.want)
			}
		})
	}
}

// --- The refusals of the command line ---

func TestAnswerRefusesAFieldValueThatDoesNotReadAsItsType(t *testing.T) {
	// Scenario: A field value that does not read as its type is refused
	// Fails when: loom answer <run> go with a --field value that does not read as its field's type (budget=five, budget= with no value, rush=yes) succeeds, gives an error that does not name the field and its type, or changes the run's row, journal or feedback records
	rows := []struct {
		name  string
		flag  string
		parts []string
	}{
		{"budget=five", "budget=five", []string{"budget", "number"}},
		{"budget with an empty value", "budget=", []string{"budget", "number"}},
		{"rush=yes", "rush=yes", []string{"rush", "boolean"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newFormWorld(t)
			args := []string{"go", "--field", row.flag}
			if !strings.HasPrefix(row.flag, "budget") {
				args = append(args, "--field", "budget=5")
			}
			w.refused(t, args, row.parts...)
		})
	}
}

func TestAnswerRefusesAFieldFlagWithNoValue(t *testing.T) {
	// Scenario: A field flag with no value is refused
	// Fails when: loom answer <run> go --field budget at the form decide succeeds, gives an error that does not say "a field takes <name>=<value>", or changes the run's row, journal or feedback records
	w := newFormWorld(t)
	w.refused(t, []string{"go", "--field", "budget"}, "a field takes <name>=<value>")
}

func TestAnswerRefusesAFieldThatTheFormDoesNotDeclare(t *testing.T) {
	// Scenario: A field that the form does not declare is refused
	// Fails when: loom answer <run> go --field budget=5 --field colour=red at the form decide succeeds, gives an error that does not name colour, or changes the run's row, journal or feedback records
	w := newFormWorld(t)
	w.refused(t, []string{"go", "--field", "budget=5", "--field", "colour=red"}, "colour")
}

func TestAnswerRefusesAFieldAtAChoice(t *testing.T) {
	// Scenario: Fields at a choice are refused
	// Fails when: loom answer <run> approve --field budget=5 at the choice review succeeds, gives an error that does not say "only a form takes fields" (as a usage error does), or the run no longer waits at review
	w := newGateWorld(t)
	got := loomFails(t, "answer", w.run, "approve", "--field", "budget=5")
	mustContain(t, "the error of loom answer", got, "only a form takes fields")
	w.stillWaits(t)
}

// --- The answer of the viewer at a form ---

func TestViewRefusesAFormAnswerWithABadFieldAndChangesNothing(t *testing.T) {
	// Scenario: A form answer with a bad field is refused
	// Fails when: the answer go with the field budget holding the text five, through loom view to the form decide, is answered with another status than 400, with a message that does not name budget, or changes the run's row or journal
	w := newFormWorld(t)
	startView(t)
	before := recorded(t, w.run)
	status, raw := postAnswer(t, w.run, `{"answer": "go", "fields": {"budget": "five"}}`)
	if status != http.StatusBadRequest || !strings.Contains(raw, "budget") {
		t.Fatalf("a form answer with budget five: status %d with %q, want 400 with a message that names budget", status, strings.TrimSpace(raw))
	}
	if got := recorded(t, w.run); !reflect.DeepEqual(got, before) {
		t.Errorf("the waiting run changed:\nbefore %+v\nafter  %+v", before, got)
	}
}

func TestViewAnswersAFormWithItsFieldsAndTheNextBundleHoldsThem(t *testing.T) {
	// Scenario: A form answer with a bad field is refused
	// Fails when: the answer go with the fields budget 5 and model large, through loom view to the form decide, is not answered 200 with the run ready at publish, or the bundle of publish holds other fields than exactly budget 5 and model large
	w := newFormWorld(t)
	startView(t)
	status, raw := postAnswer(t, w.run, `{"answer": "go", "fields": {"budget": 5, "model": "large"}}`)
	if status != http.StatusOK || !strings.Contains(raw, `"publish"`) {
		t.Fatalf("a form answer with budget 5: status %d with %q, want 200 with the state publish", status, strings.TrimSpace(raw))
	}
	loom(t, "serve", "--drain")
	want := map[string]any{"budget": float64(5), "model": "large"}
	if a := w.answerOfPublish(t); !reflect.DeepEqual(a["fields"], want) {
		t.Errorf("the bundle of publish holds the fields %#v, want %v", a["fields"], want)
	}
}
