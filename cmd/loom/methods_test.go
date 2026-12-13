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

// The methods of the toy topology, in the form of assumption A13. The page
// module is the module plannotator of the workflow folder.
const (
	commandMethod  = `{"kind": "command"}`
	gatePageMethod = `{"kind": "annotate", "module": "./modules/plannotator", "function": "annotate",
		"inputs": ["report.md"], "results": {"approve": "approve", "feedback": "revise"}}`
	artifactPageMethod = `{"kind": "annotate", "module": "./modules/plannotator", "function": "annotate"}`
)

// methodsTopology is the topology of answerTopology, with a list of methods
// on the gate review and on report.md. An empty list text means no list.
func methodsTopology(gateMethods, artifactMethods string) string {
	gate := ""
	if gateMethods != "" {
		gate = `, "methods": [` + gateMethods + `]`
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

// Scenario: A gate with no list takes an answer from the command line.
// Done when: loom answer is accepted at a gate with no list.
// Guard: loom answer does this today; the test keeps it while the methods are added.
func TestMethodsGateWithNoListTakesAnAnswerFromTheCommandLine(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", ""))
	got := loom(t, "answer", w.run, "approve")
	if strings.Contains(got, "waiting") {
		t.Errorf("the answer printed a waiting run:\n%s", got)
	}
	if status := loom(t, "status", w.run); strings.Contains(status, "waiting") {
		t.Errorf("the run still waits after the answer:\n%s", status)
	}
}

// Scenario: A gate that lists only a page refuses the command line.
// Done when: loom answer is refused at a toy gate that lists only a page.
func TestMethodsGateThatListsOnlyAPageRefusesTheCommandLine(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology(gatePageMethod, ""))
	got := loomFails(t, "answer", w.run, "approve")
	mustContain(t, "the error", got, "annotate")
	w.stillWaits(t)
	if n := len(answerLines(loom(t, "feedback", "list", w.run))); n != 0 {
		t.Errorf("the refused answer stored %d records of kind answer, want 0", n)
	}
}

// Scenario: A gate that does not list the command line refuses the answer
// (gate-answers).
func TestAnswerAtAGateThatDoesNotListTheCommandLineIsRefused(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology(gatePageMethod, ""))
	got := loomFails(t, "answer", w.run, "approve")
	mustContain(t, "the error", got, "command line", "annotate")
	w.stillWaits(t)
}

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

// Scenario: A waiting gate shows its methods. The two names stand on one
// line, so a stray word elsewhere in the output does not count.
func TestMethodsWaitingGateShowsItsMethods(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology(commandMethod+", "+gatePageMethod, ""))
	got := loom(t, "status", w.run)
	for line := range strings.SplitSeq(got, "\n") {
		if commandWord.MatchString(line) && strings.Contains(line, "annotate") {
			return
		}
	}
	t.Errorf("the status names the methods command and annotate on no line:\n%s", got)
}

// Scenario: A gate with no list shows the command line.
func TestMethodsGateWithNoListShowsTheCommandLine(t *testing.T) {
	w := newMethodsWorld(t, methodsTopology("", ""))
	got := loom(t, "status", w.run)
	if !commandWord.MatchString(got) {
		t.Errorf("the status does not name the method command:\n%s", got)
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
