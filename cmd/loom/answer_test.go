package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// answerTopology writes the report, then waits at a gate that shows it.
const answerTopology = `{
  "name": "review-flow",
  "steps": [
    {"id": "write", "kind": "agent", "function": "write"},
    {"id": "review", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
     "jumps": [{"on": "revise", "to": "write"}]},
    {"id": "publish", "kind": "agent", "function": "publish"}
  ],
  "feedback": {
    "scopes": {"style": "How the report is written and laid out."},
    "artifacts": {"report.md": {}}
  }
}`

// gateWorld is a run that waits at the gate "review", on a real SQLite file
// under LOOM_HOME. The stand-in for dagger answers from files.
type gateWorld struct {
	run string
}

func newGateWorld(t *testing.T) gateWorld {
	t.Helper()
	bin, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	modules := t.TempDir()
	module := filepath.Join(modules, "stub")
	if err := os.Mkdir(module, 0o755); err != nil {
		t.Fatal(err)
	}
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `}]}`
	files := map[string]string{
		"workflow.json": answerTopology,
		"write.json":    write,
		"publish.json":  `{"outcome": "done", "output": {"title": "T"}}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_MODULES", modules)
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	if got := loom(t, "status", id); !strings.Contains(got, "waiting") {
		t.Fatalf("the run does not wait at the gate:\n%s", got)
	}
	return gateWorld{run: id}
}

func (w gateWorld) stillWaits(t *testing.T) {
	t.Helper()
	if got := loom(t, "status", w.run); !strings.Contains(got, "waiting") || !strings.Contains(got, "review") {
		t.Errorf("the run does not wait at the gate review:\n%s", got)
	}
}

// answerLines returns the lines of the run's list that hold a record of kind answer.
func answerLines(list string) []string {
	var out []string
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, "  answer  ") {
			out = append(out, l)
		}
	}
	return out
}

// Scenario: A declared answer moves the run on.
// Guard: loom answer does this today; the test keeps it while --feedback is added.
func TestAnswerDeclaredAnswerMovesTheRunOn(t *testing.T) {
	w := newGateWorld(t)
	got := loom(t, "answer", w.run, "approve")
	status := loom(t, "status", w.run)
	if strings.Contains(status, "waiting") {
		t.Errorf("the run still waits after the answer:\n%s", status)
	}
	var state string
	for _, l := range strings.Split(status, "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == "status" {
			state = f[1]
		}
	}
	if state == "" {
		t.Fatalf("no status line in:\n%s", status)
	}
	want := w.run + ": " + state + " at publish"
	if strings.TrimSpace(got) != want {
		t.Errorf("the output is %q, want %q", strings.TrimSpace(got), want)
	}
}

// Scenario: An answer that the gate does not declare is refused.
// Guard: loom answer does this today; the test keeps it while --feedback is added.
func TestAnswerUndeclaredAnswerIsRefused(t *testing.T) {
	w := newGateWorld(t)
	got := loomFails(t, "answer", w.run, "maybe")
	mustContain(t, "the error", got, "approve", "revise")
	w.stillWaits(t)
}

// Scenario: A run that is not waiting is refused.
// Guard: loom answer does this today; the test keeps it while --feedback is added.
func TestAnswerToARunThatIsNotWaitingIsRefused(t *testing.T) {
	w := newGateWorld(t)
	loom(t, "answer", w.run, "approve")
	loom(t, "serve", "--drain")
	if got := loom(t, "status", w.run); !strings.Contains(got, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", got)
	}
	got := loomFails(t, "answer", w.run, "approve")
	mustContain(t, "the error", got, "not waiting for an answer")
}

// Scenario: An unknown run is refused.
// Guard: loom answer does this today; the test keeps it while --feedback is added.
func TestAnswerToAnUnknownRunIsRefused(t *testing.T) {
	newGateWorld(t)
	got := loomFails(t, "answer", "r-nope", "approve")
	mustContain(t, "the error", got, "r-nope")
}

// Scenario: An answer shows in the run's feedback.
func TestAnswerShowsInTheRunsFeedback(t *testing.T) {
	w := newGateWorld(t)
	loom(t, "answer", w.run, "revise", "--comment", "the plan misses pricing")
	lines := answerLines(loom(t, "feedback", "list", w.run))
	if len(lines) != 1 {
		t.Fatalf("the list has %d records of kind answer, want 1", len(lines))
	}
	mustContain(t, "the answer record", lines[0], "gate review", "revise", "the plan misses pricing")
}

// Scenario: An answer and its records are saved together.
func TestAnswerWithAFileSavesTheAnswerAndTheRecords(t *testing.T) {
	w := newGateWorld(t)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md", "selector": {"quote": "gamma three"}}, "kind": "comment", "value": "first remark", `+personAuthor+`},
		{"target": {"artifact": "report.md"}, "kind": "comment", "value": "second remark", `+personAuthor+`}
	]}`)
	got := loom(t, "answer", w.run, "revise", "--feedback", file)
	if strings.Contains(got, "waiting at review") {
		t.Errorf("the run still waits at the gate:\n%s", got)
	}
	list := loom(t, "feedback", "list", w.run)
	if n := len(answerLines(list)); n != 1 {
		t.Errorf("the list has %d records of kind answer, want 1:\n%s", n, list)
	}
	mustContain(t, "the list", list, "revise", "first remark", "second remark", "gamma three")
	if n := strings.Count(list, "  comment  "); n != 2 {
		t.Errorf("the list has %d comments, want 2:\n%s", n, list)
	}
	if status := loom(t, "status", w.run); strings.Contains(status, "waiting") {
		t.Errorf("the run still waits:\n%s", status)
	}
}

// refusedAnswerSavesNothing answers with a bad file. The command must name
// the refusal, the run must still wait, and the list must not change.
func refusedAnswerSavesNothing(t *testing.T, bad string, want ...string) {
	t.Helper()
	w := newGateWorld(t)
	before := loom(t, "feedback", "list", w.run)
	got := loomFails(t, "answer", w.run, "revise", "--feedback", writeFile(t, bad))
	mustContain(t, "the error", got, want...)
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused answer changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if n := len(answerLines(before)); n != 0 {
		t.Errorf("the list held an answer before the refused one")
	}
}

// Scenario: A refused record saves nothing. The second record names a quote
// that is not in the artifact.
func TestAnswerWithARefusedRecordSavesNothing(t *testing.T) {
	refusedAnswerSavesNothing(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "comment", "value": "fine", `+personAuthor+`},
		{"target": {"artifact": "report.md", "selector": {"quote": "not in the report at all"}}, "kind": "comment", "value": "x", `+personAuthor+`}
	]}`, "record 2", "not in the artifact")
}

// Scenario: A refused record saves nothing, when the store refuses it. The
// record repeats an id that no stored record has.
func TestAnswerWithARecordThatRepeatsAnUnknownIdSavesNothing(t *testing.T) {
	refusedAnswerSavesNothing(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "comment", "value": "fine", "repeats": "f-999", `+personAuthor+`}
	]}`, "f-999")
}

// Scenario: A gate answer in the file is refused. The record answers the
// gate at which the run waits, with an answer that the gate declares, so
// only its kind is wrong.
func TestAnswerWithAGateAnswerInTheFileSavesNothing(t *testing.T) {
	w := newGateWorld(t)
	before := loom(t, "feedback", "list", w.run)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "comment", "value": "fine", `+personAuthor+`},
		{"target": {"run": "`+w.run+`", "step": "review"}, "kind": "answer", "value": "approve", `+personAuthor+`}
	]}`)
	got := loomFails(t, "answer", w.run, "revise", "--feedback", file)
	mustContain(t, "the error", got, "loom answer")
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused answer changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
