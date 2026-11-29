package kernel

import (
	"strings"
	"testing"
)

// The description of the snapshot block in these tests.
const snapshotDescription = "The feedback on the runs of one workflow."

const snapshotBlock = `"snapshot":{"description":"` + snapshotDescription + `"}`

// A gate that names no snapshot argument.
const plainGate = `{"id":"review","kind":"gate","answers":["approve","revise"],"continue_on":"approve"}`

// snapshotTopology builds a topology from its steps and from the other
// members of its top level, such as a snapshot block.
func snapshotTopology(steps string, members ...string) []byte {
	src := `{"name":"toy","steps":[` + steps + `]`
	for _, m := range members {
		src += `,` + m
	}
	return []byte(src + `}`)
}

// distillStep is an agent step with the id distill. It names the snapshot
// argument when the name is not empty.
func distillStep(argument string) string {
	if argument == "" {
		return `{"id":"distill","kind":"agent","function":"read_feedback"}`
	}
	return `{"id":"distill","kind":"agent","function":"read_feedback","snapshot":"` + argument + `"}`
}

// snapshotOf returns the snapshot argument that the step with the id names.
func snapshotOf(t *testing.T, topo Topology, id string) string {
	t.Helper()
	s, ok := topo.Step(id)
	if !ok {
		t.Fatalf("no step %q in %+v", id, topo.Steps)
	}
	return s.Snapshot
}

// refusesSnapshot checks that ParseTopology refuses the topology with an
// error that names each part, and returns no topology with the error.
func refusesSnapshot(t *testing.T, src []byte, parts ...string) {
	t.Helper()
	topo, err := ParseTopology(src)
	if err == nil {
		t.Fatalf("accepted %s", src)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not name %q", err, part)
		}
	}
	if topo.Name != "" || len(topo.Steps) != 0 || topo.Snapshot != nil {
		t.Errorf("returned a topology with the error: %+v", topo)
	}
}

// Scenario: A workflow with a snapshot block starts.
func TestParseTopologyReadsASnapshotBlockAndAStepThatNamesAnArgument(t *testing.T) {
	steps := distillStep("records") + `,{"id":"write","kind":"agent","function":"write_lessons"},` + plainGate
	topo, err := ParseTopology(snapshotTopology(steps, snapshotBlock))
	if err != nil {
		t.Fatalf("refused a well-formed snapshot declaration: %v", err)
	}
	if topo.Snapshot == nil {
		t.Fatalf("read no snapshot block, and the topology declares one")
	}
	if topo.Snapshot.Description != snapshotDescription {
		t.Errorf("description read as %q, want %q", topo.Snapshot.Description, snapshotDescription)
	}
	if got := snapshotOf(t, topo, "distill"); got != "records" {
		t.Errorf("step distill names the snapshot argument %q, want %q", got, "records")
	}
	if got := snapshotOf(t, topo, "write"); got != "" {
		t.Errorf("step write names the snapshot argument %q, and it names none", got)
	}
	if got := snapshotOf(t, topo, "review"); got != "" {
		t.Errorf("gate review names the snapshot argument %q, and it names none", got)
	}
}

// Scenario: A workflow with a snapshot block starts. A block that no step
// reads is allowed (assumption A1 of the design).
func TestParseTopologyAcceptsASnapshotBlockThatNoStepReads(t *testing.T) {
	topo, err := ParseTopology(snapshotTopology(distillStep(""), snapshotBlock))
	if err != nil {
		t.Fatalf("refused a snapshot block that no step reads: %v", err)
	}
	if topo.Snapshot == nil {
		t.Fatalf("read no snapshot block, and the topology declares one")
	}
	if topo.Snapshot.Description != snapshotDescription {
		t.Errorf("description read as %q, want %q", topo.Snapshot.Description, snapshotDescription)
	}
	if got := snapshotOf(t, topo, "distill"); got != "" {
		t.Errorf("step distill names the snapshot argument %q, and it names none", got)
	}
}

// Guard, scenario: A workflow with no snapshot block starts as before.
func TestParseTopologyAcceptsNoSnapshotBlock(t *testing.T) {
	steps := `{"id":"search","kind":"agent","function":"search","secrets":{"api_key":"ANTHROPIC_API_KEY"}},` + plainGate
	topo, err := ParseTopology(snapshotTopology(steps, `"slots":{"recall":{"description":"Lessons from feedback on earlier runs."}}`))
	if err != nil {
		t.Fatalf("refused a topology with no snapshot block: %v", err)
	}
	if topo.Snapshot != nil {
		t.Errorf("declares the snapshot %+v, want none", *topo.Snapshot)
	}
	if len(topo.Steps) != 2 {
		t.Fatalf("read %d steps, want 2: %+v", len(topo.Steps), topo.Steps)
	}
	for _, s := range topo.Steps {
		if s.Snapshot != "" {
			t.Errorf("step %q names the snapshot argument %q, and it names none", s.ID, s.Snapshot)
		}
	}
	if got := topo.Steps[0].Secrets["api_key"]; got != "ANTHROPIC_API_KEY" {
		t.Errorf("secret api_key of step search read as %q, want ANTHROPIC_API_KEY", got)
	}
}

// Scenario: A block with no description is refused.
func TestParseTopologyRefusesASnapshotBlockWithNoDescription(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep(""), `"snapshot":{"description":""}`), "snapshot")
}

func TestParseTopologyRefusesASnapshotBlockWithABlankDescription(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep(""), `"snapshot":{"description":"   "}`), "snapshot")
}

func TestParseTopologyRefusesASnapshotBlockWithNoDescriptionField(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep(""), `"snapshot":{}`), "snapshot")
}

// Scenario: A step that names an argument with no block is refused.
func TestParseTopologyRefusesAStepThatNamesASnapshotArgumentWithNoBlock(t *testing.T) {
	steps := `{"id":"write","kind":"agent","function":"write_lessons"},` + distillStep("records")
	refusesSnapshot(t, snapshotTopology(steps), "distill")
}

// Scenario: An argument name that breaks the rule is refused.
func TestParseTopologyRefusesASnapshotArgumentNameThatBreaksTheRule(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep("Records Folder"), snapshotBlock), "distill")
}

// The rule of the spec: lowercase letters, digits and underscores, a letter
// first, at most 64 characters.
func TestParseTopologySnapshotArgumentNameRule(t *testing.T) {
	long64 := "a" + strings.Repeat("b", 63)
	long65 := "a" + strings.Repeat("b", 64)
	for _, name := range []string{"records", "records_folder", "a", "r2", "feedback_2026", long64} {
		topo, err := ParseTopology(snapshotTopology(distillStep(name), snapshotBlock))
		if err != nil {
			t.Errorf("refused the argument name %q, which keeps the rule: %v", name, err)
			continue
		}
		if got := snapshotOf(t, topo, "distill"); got != name {
			t.Errorf("step distill names the snapshot argument %q, want %q", got, name)
		}
	}
	for _, name := range []string{"Records", "records folder", "records-folder", "2records", "_records", "records.d", "records/all", "récords", long65} {
		t.Run(name, func(t *testing.T) {
			refusesSnapshot(t, snapshotTopology(distillStep(name), snapshotBlock), "distill")
		})
	}
}

// Scenario: A gate that names an argument is refused.
func TestParseTopologyRefusesAGateThatNamesASnapshotArgument(t *testing.T) {
	gate := `{"id":"review","kind":"gate","answers":["approve","revise"],"continue_on":"approve","snapshot":"records"}`
	refusesSnapshot(t, snapshotTopology(distillStep("records")+`,`+gate, snapshotBlock), "review")
}

// Scenario: An argument that the step already uses is refused.
func TestParseTopologyRefusesTheSnapshotArgumentBundle(t *testing.T) {
	refusesSnapshot(t, snapshotTopology(distillStep("bundle"), snapshotBlock), "distill", "bundle")
}

// Scenario: An argument that the step already uses is refused.
func TestParseTopologyRefusesASnapshotArgumentThatIsASecretOfTheStep(t *testing.T) {
	step := `{"id":"distill","kind":"agent","function":"read_feedback","secrets":{"api_key":"ANTHROPIC_API_KEY","search_key":"BRAVE_API_KEY"},"snapshot":"search_key"}`
	refusesSnapshot(t, snapshotTopology(step, snapshotBlock), "distill", "search_key")
}

// Scenario: An argument that the step already uses is refused. The rule
// looks at the secrets of the same step only: a snapshot argument beside
// other secrets, and a secret of that name on another step, are allowed.
func TestParseTopologyAcceptsASnapshotArgumentThatNoSecretOfTheStepUses(t *testing.T) {
	steps := `{"id":"fetch","kind":"agent","function":"fetch","secrets":{"records":"RECORDS_TOKEN"}},` +
		`{"id":"distill","kind":"agent","function":"read_feedback","secrets":{"api_key":"ANTHROPIC_API_KEY"},"snapshot":"records"}`
	topo, err := ParseTopology(snapshotTopology(steps, snapshotBlock))
	if err != nil {
		t.Fatalf("refused a snapshot argument that no secret of its step uses: %v", err)
	}
	if got := snapshotOf(t, topo, "distill"); got != "records" {
		t.Errorf("step distill names the snapshot argument %q, want %q", got, "records")
	}
	if got := snapshotOf(t, topo, "fetch"); got != "" {
		t.Errorf("step fetch names the snapshot argument %q, and it names none", got)
	}
}
