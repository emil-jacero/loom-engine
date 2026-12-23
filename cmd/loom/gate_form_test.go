package main

import (
	"testing"
)

// The tests of a form gate through loom check and loom start (gate-link,
// slice S5; design.md, Interface sheet, Manifest validation). Each writes the
// workflow gates of gatesManifest with the fields of its gate sign-off, and
// runs loom check and loom start through run() on a temp LOOM_HOME, with a
// LOOM_DAGGER that does not exist. No other word of the manifest is form,
// fields, when, date, model or values, so an error that names one of them
// names it for the gate.

// formFields is the fields of the form of the scenario "A form with fields
// starts a run": a required number budget and a pick model of small and
// large.
const formFields = `"fields": {"budget": {"type": "number", "required": true},
	"model": {"type": "one_of", "values": ["small", "large"]}}`

// --- The forms that loom check and loom start take ---

func TestCheckAndStartTakeAFormWithFields(t *testing.T) {
	// Scenario: A form with fields starts a run
	// Fails when: loom check or loom start refuses a gate of the gate_kind form with well-formed fields (the scenario's required number budget and pick model of small and large; a field of each type text, number, boolean and one_of; a field with "required": false; a form with one field), or loom start creates no run
	rows := []struct{ name, gate string }{
		{"the budget and the model of the scenario", `"gate_kind": "form", ` + formFields},
		{"a field of each type", `"gate_kind": "form", "fields": {
			"note": {"type": "text"},
			"budget": {"type": "number", "required": true},
			"rush": {"type": "boolean", "required": false},
			"model": {"type": "one_of", "required": true, "values": ["small", "large"]}}`},
		{"a form of one optional text", `"gate_kind": "form", "fields": {"note": {"type": "text"}}`},
		{"a pick of one value", `"gate_kind": "form", "fields": {"model": {"type": "one_of", "values": ["small"]}}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			if out, err := runCheck(t, "gates"); err != nil {
				t.Fatalf("loom check refused the form %s: %v\n%s", row.gate, err, out)
			}
			startsARun(t, "gates", "why is the sky blue?")
		})
	}
}

// --- The forms that loom check and loom start refuse ---

func TestCheckAndStartRefuseFieldsOnAGateThatIsNotAForm(t *testing.T) {
	// Scenario: Fields on a choice are refused
	// Fails when: loom check or loom start takes fields on a gate with no gate_kind, on a choice or on a review, gives an error that does not name the gate sign-off or does not say "only a form takes fields", or loom start creates a run
	budget := `"fields": {"budget": {"type": "number", "required": true}}`
	rows := []struct{ name, gate string }{
		{"a gate with no kind", budget},
		{"a choice", `"gate_kind": "choice", ` + budget},
		{"a review", `"gate_kind": "review", "shows": ["plan.md"], ` + budget},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			mustRefuseTheGate(t, row.gate, "sign-off", "only a form takes fields")
		})
	}
}

func TestCheckAndStartRefuseAFormWithNoField(t *testing.T) {
	// Scenario: A form with no field is refused
	// Fails when: loom check or loom start takes a gate of the gate_kind form that declares no fields or an empty map of fields, gives an error that does not name the gate sign-off and its field (as when form is refused as an unknown kind), or loom start creates a run
	rows := []struct{ name, gate string }{
		{"no fields", `"gate_kind": "form"`},
		{"an empty map of fields", `"gate_kind": "form", "fields": {}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			mustRefuseTheGate(t, row.gate, "sign-off", "field")
		})
	}
}

func TestCheckAndStartRefuseAFieldOfAnUnknownType(t *testing.T) {
	// Scenario: A field of an unknown type is refused
	// Fails when: loom check or loom start takes a form whose field when is of the type date, gives an error that does not name the gate sign-off, the field when and the type date, or loom start creates a run
	gate := `"gate_kind": "form", "fields": {"budget": {"type": "number"}, "when": {"type": "date"}}`
	gatesEnv(t, gate)
	mustRefuseTheGate(t, gate, "sign-off", "when", "date")
}

func TestCheckAndStartRefuseAPickWithNoValues(t *testing.T) {
	// Scenario: A pick with no values is refused
	// Fails when: loom check or loom start takes a form whose field model is of the type one_of with no values or an empty list of values, gives an error that does not name the gate sign-off, the field model and its values, or loom start creates a run
	rows := []struct{ name, gate string }{
		{"no values", `"gate_kind": "form", "fields": {"model": {"type": "one_of"}}`},
		{"an empty list of values", `"gate_kind": "form", "fields": {"model": {"type": "one_of", "values": []}}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			mustRefuseTheGate(t, row.gate, "sign-off", "model", "values")
		})
	}
}

func TestCheckAndStartRefuseValuesOnAFieldThatIsNoPick(t *testing.T) {
	// Scenario: Values on a number field are refused
	// Guard: the topology check refuses it since S5; the owner kept it at verify (F287).
	// Fails when: loom check or loom start takes values on a field that is not a one_of (the scenario's number budget with the values 1 and 2, a text, a boolean, or a number with an empty list of values), gives an error that does not name the gate sign-off and the field or does not say "only a one_of has values", or loom start creates a run
	// The other side of the rule, a one_of with values and a field of each
	// other type with no values, is taken in TestCheckAndStartTakeAFormWithFields.
	rows := []struct{ name, gate, field string }{
		{"the number budget of the scenario", `"gate_kind": "form", "fields": {"budget": {"type": "number", "values": ["1", "2"]}}`, "budget"},
		{"a text", `"gate_kind": "form", "fields": {"note": {"type": "text", "values": ["1", "2"]}}`, "note"},
		{"a boolean", `"gate_kind": "form", "fields": {"rush": {"type": "boolean", "values": ["1", "2"]}}`, "rush"},
		{"a number with an empty list of values", `"gate_kind": "form", "fields": {"budget": {"type": "number", "values": []}}`, "budget"},
		{"beside a well-formed pick", `"gate_kind": "form", "fields": {"budget": {"type": "number", "values": ["1", "2"]},
			"model": {"type": "one_of", "values": ["small", "large"]}}`, "budget"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			mustRefuseTheGate(t, row.gate, "sign-off", row.field, "only a one_of has values")
		})
	}
}

// mustRefuseTheGate checks that loom check and loom start refuse the
// workflow gates with an error that holds each part, and that loom start
// creates no run.
func mustRefuseTheGate(t *testing.T, gate string, parts ...string) {
	t.Helper()
	_, err := runCheck(t, "gates")
	if err == nil {
		t.Fatalf("loom check took the gate %s", gate)
	}
	mustContain(t, "the error of loom check", err.Error(), parts...)
	got := loomFails(t, "start", "gates", "why is the sky blue?")
	mustContain(t, "the error of loom start", got, parts...)
	mustCreateNoRun(t)
}

func TestCheckAndStartRefuseAFieldNameMadeOnlyOfBlanks(t *testing.T) {
	// Scenario: A field name made only of blanks is refused
	// Guard: the topology check refuses it since S5; the owner kept it at verify (F213).
	// Fails when: loom check or loom start takes a form that declares a field whose name is "  ", alone or beside a well-formed field, gives an error that does not name the gate sign-off, or loom start creates a run
	rows := []struct{ name, gate string }{
		{"the only field", `"gate_kind": "form", "fields": {"  ": {"type": "text"}}`},
		{"beside a well-formed field", `"gate_kind": "form", "fields": {"budget": {"type": "number"}, "  ": {"type": "text"}}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			gatesEnv(t, row.gate)
			mustRefuseTheGate(t, row.gate, "sign-off")
		})
	}
}
