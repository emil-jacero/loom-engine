package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The methods of report.md in the toy topology, in the form of assumption
// A13, and the fields of its gate review when it is a review with a page.
// The page module is the module plannotator of the workflow folder.
const (
	commandMethod  = `{"kind": "command"}`
	reviewWithPage = `"gate_kind": "review", "shows": ["report.md"],
		"page": {"module": "./modules/plannotator", "function": "annotate", "results": {"approve": "approve", "feedback": "revise"}}`
	artifactPageMethod = `{"kind": "annotate", "module": "./modules/plannotator", "function": "annotate"}`
)

// methodsTopology is the topology of answerTopology, with the fields given
// on the gate review and a list of methods on report.md. An empty text means
// no fields, a choice, and no list.
func methodsTopology(gateFields, artifactMethods string) string {
	gate := ""
	if gateFields != "" {
		gate = `, ` + gateFields
	}
	artifact := ""
	if artifactMethods != "" {
		artifact = `"methods": [` + artifactMethods + `]`
	}
	return `{
  "schema": "loom.workflow/v1",
  "name": "review-flow",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "max_visits": 3, "on": {"done": "review"}},
    "review": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "publish", "revise": "write"}` + gate + `},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  },
  "feedback": {
    "scopes": {"style": "How the report is written and laid out."},
    "artifacts": {"report.md": {` + artifact + `}}
  }
}`
}

// newMethodsWorld is a run of the topology that waits at the gate review,
// after the step write delivered report.md. It runs on a real SQLite file
// under LOOM_HOME, and the stand-in for dagger answers from files.
func newMethodsWorld(t *testing.T, topology string) gateWorld {
	t.Helper()
	root := fakeWorkflowsEnv(t)
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`
	writeFakeWorkflow(t, filepath.Join(root, "stub"), topology, fakeModules{
		"write":       {"run.json": write},
		"publish":     {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
		"plannotator": {},
	})

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	w := gateWorld{run: id}
	w.stillWaits(t)
	return w
}

// commandWord matches the method name command as a whole word.
var commandWord = regexp.MustCompile(`\bcommand\b`)

// Scenario: An artifact that lists only a page refuses a comment from the
// command line.
func TestMethodsArtifactThatListsOnlyAPageRefusesACommentFromTheCommandLine(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", artifactPageMethod))
	before := loom(t, "feedback", "list", w.run)
	got := loomFails(t, "feedback", "comment", w.run, "report.md", "a remark")
	mustContain(t, "the error", got, "annotate")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused comment changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: An artifact that lists only a page refuses an imported record.
func TestMethodsArtifactThatListsOnlyAPageRefusesAnImportedRecord(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", artifactPageMethod))
	before := loom(t, "feedback", "list", w.run)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md", "selector": {"quote": "gamma three"}}, "kind": "comment", "value": "an imported remark", `+personAuthor+`}
	]}`)
	got := loomFails(t, "feedback", "import", w.run, file)
	mustContain(t, "the error", got, "annotate")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused import changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: An artifact with no list takes a comment from the command line.
// Guard: loom feedback comment does this today; the test keeps it while the
// methods are added.
func TestMethodsArtifactWithNoListTakesACommentFromTheCommandLine(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", ""))
	id := recordID(t, loom(t, "feedback", "comment", w.run, "report.md", "a remark"))
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), id, "a remark")
}

// Scenario: An answer from the command line names the command line. The
// journal record is read through the store's public read of the journal,
// because no command prints the attributes of a journal record.
func TestMethodsAnswerFromTheCommandLineNamesTheCommandLine(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", ""))
	loom(t, "answer", w.run, "approve")

	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entries, err := store.Journal(w.run)
	if err != nil {
		t.Fatal(err)
	}
	var answers []kernel.Entry
	for _, e := range entries {
		if e.Event == kernel.EventGateAnswer {
			answers = append(answers, e)
		}
	}
	if len(answers) != 1 {
		t.Fatalf("the journal has %d answer records, want 1", len(answers))
	}
	var attrs map[string]any
	if err := json.Unmarshal(answers[0].Attrs, &attrs); err != nil {
		t.Fatalf("the attributes of the answer record: %v", err)
	}
	named := false
	for key, v := range attrs {
		if key != "answer" && v == kernel.MethodCommand {
			named = true
		}
	}
	if !named {
		t.Errorf("the attributes of the answer record name no method %q: %s", kernel.MethodCommand, answers[0].Attrs)
	}
}

func TestMethodsWaitingReviewShowsItsKindAndItsMethods(t *testing.T) {
	// Scenario: A waiting gate shows its methods
	// Fails when: loom status of a run that waits at a review gate with a page prints no line "gate      review", or no line "methods   command, viewer, annotate" with the three methods in that order
	w := newMethodsWorld(t, methodsTopology(reviewWithPage, ""))
	got := loom(t, "status", w.run)
	mustHaveLines(t, "loom status", got, "gate      review", "methods   command, viewer, annotate")
}

func TestMethodsWaitingReviewWithNoPageShowsNoPage(t *testing.T) {
	// Scenario: A waiting gate shows its methods
	// Fails when: loom status of a run that waits at a review gate that names no page names the method annotate, which only a review with a page has (design.md, Interface sheet, loom commands), or does not print "gate      review" and "methods   command, viewer"
	w := newMethodsWorld(t, methodsTopology(`"gate_kind": "review", "shows": ["report.md"]`, ""))
	got := loom(t, "status", w.run)
	mustHaveLines(t, "loom status", got, "gate      review", "methods   command, viewer")
}

func TestMethodsGateWithNoListShowsTheCommandLine(t *testing.T) {
	// Scenario: A gate with no list shows the command line
	// Guard: loom status prints this since slice S1.
	// Fails when: loom status of a run that waits at a gate with no gate_kind prints no line "gate      choice", or no line "methods   command, viewer"
	w := newMethodsWorld(t, methodsTopology("", ""))
	got := loom(t, "status", w.run)
	mustHaveLines(t, "loom status", got, "gate      choice", "methods   command, viewer")
}

// mustHaveLines checks that the output holds each line given as a whole line.
func mustHaveLines(t *testing.T, what, got string, lines ...string) {
	t.Helper()
	have := map[string]bool{}
	for l := range strings.SplitSeq(got, "\n") {
		have[strings.TrimRight(l, " ")] = true
	}
	for _, l := range lines {
		if !have[l] {
			t.Errorf("%s prints no line %q:\n%s", what, l, got)
		}
	}
}

// Scenario: An artifact shows its methods. The topology declares one
// artifact, so all of the output after its name is under report.md.
func TestMethodsArtifactShowsItsMethods(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", commandMethod+", "+artifactPageMethod))
	got := loom(t, "feedback", "fields", w.run)
	at := strings.Index(got, "report.md")
	if at < 0 {
		t.Fatalf("the fields do not name report.md:\n%s", got)
	}
	under := got[at+len("report.md"):]
	if !commandWord.MatchString(under) || !strings.Contains(under, "annotate") {
		t.Errorf("the fields do not name the methods command and annotate under report.md:\n%s", got)
	}
}
