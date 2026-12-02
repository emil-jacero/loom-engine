package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// feedbackTopology declares the fields of the design's worked example: three
// scopes, the ratings overall (1 to 5, pass mark 4) and useful (thumbs) on
// report.md, and a correctable severity on the items of advisories.json.
const feedbackTopology = `{
  "name": "deep-research",
  "steps": [
    {"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
     "jumps": [{"on": "revise", "to": "plan"}]},
    {"id": "write", "kind": "agent", "function": "write"}
  ],
  "feedback": {
    "scopes": {
      "sources": "Which sources the report uses, and how it cites them.",
      "style": "How the report is written and laid out.",
      "coverage": "Which parts of the question the report answers, and which it misses."
    },
    "artifacts": {
      "report.md": {"ratings": {"overall": {"scale": [1, 5], "pass": 4}, "useful": "thumbs"}},
      "advisories.json": {"items": {"path": "advisories", "key": "id",
        "fields": {"severity": ["LOW", "MEDIUM", "HIGH", "CRITICAL"]}}}
    }
  }
}`

// The report holds "beta" twice and "alpha" once.
const reportText = "# Report\n\nalpha one.\nbeta two.\ngamma three.\nbeta four.\n"

const advisoriesText = `{"advisories": [{"id": "CVE-2026-1234", "severity": "HIGH"}]}`

// feedbackWorld is a delivered run on a real SQLite file under LOOM_HOME.
type feedbackWorld struct {
	run    string
	module string
}

// newFeedbackWorld starts the run through the commands, and drives it to
// delivered. The stand-in for dagger answers from files, so no engine runs.
func newFeedbackWorld(t *testing.T) feedbackWorld {
	t.Helper()
	module := feedbackEnv(t)
	id := startedWaiting(t)
	loom(t, "answer", id, "approve")
	loom(t, "serve", "--drain")
	if got := loom(t, "status", id); !strings.Contains(got, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", got)
	}
	return feedbackWorld{run: id, module: module}
}

// feedbackEnv sets up the stub module and the environment, and returns the
// module folder.
func feedbackEnv(t *testing.T) string {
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
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `},
		{"name": "advisories.json", "why": "The stand-in returns it.", "media_type": "application/json", "content": ` + jsonString(advisoriesText) + `}]}`
	for name, content := range map[string]string{"workflow.json": feedbackTopology, "write.json": write} {
		if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_MODULES", modules)
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

	return module
}

// startedWaiting starts a run and serves it to its waiting gate. Nobody
// answers the gate, so the run holds no feedback record. It needs the
// environment that newFeedbackWorld sets.
func startedWaiting(t *testing.T) string {
	t.Helper()
	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	return id
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '"':
			b.WriteString(`\"`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func digestOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// loomFails runs a command that the kernel must refuse, and returns the error text.
func loomFails(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	err := run(context.Background(), args, &out)
	if err == nil {
		t.Fatalf("loom %s succeeded, and printed:\n%s", strings.Join(args, " "), out.String())
	}
	return err.Error()
}

func mustContain(t *testing.T, what, got string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(got, p) {
			t.Errorf("%s does not contain %q:\n%s", what, p, got)
		}
	}
}

// recordID checks that a command printed one id of the form f-<n>.
func recordID(t *testing.T, printed string) string {
	t.Helper()
	id := strings.TrimSpace(printed)
	if !strings.HasPrefix(id, "f-") || strings.ContainsAny(id, " \n") {
		t.Fatalf("the command did not print one record id: %q", printed)
	}
	return id
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "records.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFeedbackCommentOnAQuoteIsStored(t *testing.T) {
	w := newFeedbackWorld(t)
	id := recordID(t, loom(t, "feedback", "comment", w.run, "report.md", "--quote", "gamma three", "too thin"))
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), id, "gamma three", "too thin", "comment")
}

func TestFeedbackRatingIsStored(t *testing.T) {
	w := newFeedbackWorld(t)
	id := recordID(t, loom(t, "feedback", "rate", w.run, "report.md", "overall", "4"))
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), id, "rating", "overall")
}

func TestFeedbackCorrectionIsStored(t *testing.T) {
	w := newFeedbackWorld(t)
	id := recordID(t, loom(t, "feedback", "correct", w.run, "advisories.json",
		"--item", "CVE-2026-1234", "--field", "severity", "--reason", "needs local access", "MEDIUM"))
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), id, "correction", "CVE-2026-1234", "severity", "MEDIUM")
}

func TestFeedbackAcceptTakesOneCommand(t *testing.T) {
	w := newFeedbackWorld(t)
	id := recordID(t, loom(t, "feedback", "accept", w.run, "report.md"))
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), id, "accept")
}

func TestFeedbackRefusedRecordStoresNothing(t *testing.T) {
	w := newFeedbackWorld(t)
	loom(t, "feedback", "accept", w.run, "report.md")
	before := loom(t, "feedback", "list", w.run)
	got := loomFails(t, "feedback", "rate", w.run, "report.md", "overall", "2")
	mustContain(t, "the error", got, "reason is needed")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused record changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestFeedbackArtifactTheRunDoesNotHaveIsRefused(t *testing.T) {
	w := newFeedbackWorld(t)
	got := loomFails(t, "feedback", "accept", w.run, "missing.md")
	mustContain(t, "the error", got, "missing.md")
}

func TestFeedbackRecordKeepsItsDigestAndStep(t *testing.T) {
	w := newFeedbackWorld(t)
	loom(t, "feedback", "comment", w.run, "report.md", "a remark")
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), digestOf(reportText), "write", "person")
}

func TestFeedbackOnADeliveredRunLeavesItDelivered(t *testing.T) {
	w := newFeedbackWorld(t)
	before := loom(t, "status", w.run)
	loom(t, "feedback", "comment", w.run, "report.md", "a remark")
	if after := loom(t, "status", w.run); after != before {
		t.Errorf("feedback changed the status of the run:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestFeedbackRepeatsAStoredRecord(t *testing.T) {
	w := newFeedbackWorld(t)
	first := recordID(t, loom(t, "feedback", "comment", w.run, "report.md", "too thin"))
	second := recordID(t, loom(t, "feedback", "comment", w.run, "report.md", "--repeats", first, "still too thin"))
	got := loom(t, "feedback", "list", w.run)
	var line string
	for l := range strings.SplitSeq(got, "\n") {
		if strings.Contains(l, second) && strings.Contains(l, "still too thin") {
			line = l
		}
	}
	if line == "" || !strings.Contains(line, first) {
		t.Errorf("the new record does not show the id that it repeats (%s):\n%s", first, got)
	}
}

func TestFeedbackRepeatsAnIdThatDoesNotExistIsRefused(t *testing.T) {
	w := newFeedbackWorld(t)
	loom(t, "feedback", "accept", w.run, "report.md")
	before := loom(t, "feedback", "list", w.run)
	got := loomFails(t, "feedback", "comment", w.run, "report.md", "--repeats", "f-999", "a remark")
	mustContain(t, "the error", got, "f-999")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused record changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestFeedbackEarlierRecordsStayAsTheyWere(t *testing.T) {
	w := newFeedbackWorld(t)
	loom(t, "feedback", "comment", w.run, "report.md", "first remark")
	before := loom(t, "feedback", "list", w.run)
	loom(t, "feedback", "comment", w.run, "report.md", "second remark")
	after := loom(t, "feedback", "list", w.run)
	mustContain(t, "the list", after, "second remark")
	for line := range strings.SplitSeq(strings.TrimSpace(before), "\n") {
		if !strings.Contains(after, line) {
			t.Errorf("the first record changed: the line %q is not in the later list:\n%s", line, after)
		}
	}
}

func TestFeedbackListIsInTheOrderOfStoring(t *testing.T) {
	w := newFeedbackWorld(t)
	comment := recordID(t, loom(t, "feedback", "comment", w.run, "report.md", "a remark"))
	rating := recordID(t, loom(t, "feedback", "rate", w.run, "report.md", "overall", "5"))
	got := loom(t, "feedback", "list", w.run)
	cLine, rLine := -1, -1
	lines := strings.Split(got, "\n")
	for i, l := range lines {
		if strings.Contains(l, comment) {
			cLine = i
		}
		if strings.Contains(l, rating) {
			rLine = i
		}
	}
	if cLine < 0 || rLine < 0 || cLine >= rLine {
		t.Fatalf("the comment %s is not listed before the rating %s:\n%s", comment, rating, got)
	}
	year := time.Now().UTC().Format("2006")
	mustContain(t, "the comment line", lines[cLine], "comment", "report.md", "person", year)
	mustContain(t, "the rating line", lines[rLine], "rating", "report.md", "person", year)
}

func TestFeedbackListOfARunWithNoRecordsSaysSo(t *testing.T) {
	// An accepted gate answer is a record, so a run that someone answered
	// holds one. This run waits at its gate, unanswered.
	feedbackEnv(t)
	id := startedWaiting(t)
	mustContain(t, "the list", loom(t, "feedback", "list", id), "no feedback")
}

const personAuthor = `"author": {"kind": "person"}`

func TestFeedbackImportOfValidRecordsIsStored(t *testing.T) {
	w := newFeedbackWorld(t)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md", "selector": {"quote": "gamma three"}}, "kind": "comment", "value": "import one", `+personAuthor+`},
		{"target": {"artifact": "report.md"}, "kind": "rating", "value": {"rating": "overall", "value": 5}, `+personAuthor+`},
		{"target": {"artifact": "sha256:`+digestOf(reportText)+`"}, "kind": "accept", `+personAuthor+`}
	]}`)
	printed := strings.Fields(loom(t, "feedback", "import", w.run, file))
	if len(printed) != 3 {
		t.Fatalf("the command printed %d ids, want 3: %q", len(printed), printed)
	}
	list := loom(t, "feedback", "list", w.run)
	for _, id := range printed {
		mustContain(t, "the list", list, id)
	}
}

func TestFeedbackImportWithOneRefusedRecordStoresNone(t *testing.T) {
	w := newFeedbackWorld(t)
	loom(t, "feedback", "accept", w.run, "report.md")
	before := loom(t, "feedback", "list", w.run)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "accept", `+personAuthor+`},
		{"target": {"artifact": "report.md", "selector": {"quote": "not in the report at all"}}, "kind": "comment", "value": "x", `+personAuthor+`},
		{"target": {"artifact": "report.md"}, "kind": "accept", `+personAuthor+`}
	]}`)
	got := loomFails(t, "feedback", "import", w.run, file)
	mustContain(t, "the error", got, "not in the artifact")
	if !regexp.MustCompile(`\b2\b`).MatchString(got) {
		t.Errorf("the error does not name record 2 as a whole number: %s", got)
	}
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused import changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: An artifact that the run does not have comes before an unknown
// kind. The file holds a valid accept first, so a partial import would show
// in the list.
func TestFeedbackImportOfAnUnknownKindOnAMissingArtifactNamesTheArtifact(t *testing.T) {
	w := newFeedbackWorld(t)
	loom(t, "feedback", "accept", w.run, "report.md")
	before := loom(t, "feedback", "list", w.run)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "accept", `+personAuthor+`},
		{"target": {"artifact": "missing.md"}, "kind": "note", "value": "x", `+personAuthor+`}
	]}`)
	got := loomFails(t, "feedback", "import", w.run, file)
	mustContain(t, "the error", got, "missing.md")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused import changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// refusedImportLeavesTheList first proves that import is wired, by importing
// one valid record, and then imports the bad file and checks the list.
func refusedImportLeavesTheList(t *testing.T, bad string) {
	t.Helper()
	w := newFeedbackWorld(t)
	valid := writeFile(t, `{"records": [{"target": {"artifact": "report.md"}, "kind": "accept", `+personAuthor+`}]}`)
	id := strings.TrimSpace(loom(t, "feedback", "import", w.run, valid))
	before := loom(t, "feedback", "list", w.run)
	mustContain(t, "the list", before, id)
	got := loomFails(t, "feedback", "import", w.run, writeFile(t, bad))
	if strings.Contains(got, "not implemented") {
		t.Errorf("the import is not wired: %s", got)
	}
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused import changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestFeedbackImportOfAFileThatIsNotJSONIsRefused(t *testing.T) {
	refusedImportLeavesTheList(t, "this is not json")
}

func TestFeedbackImportOfAFileWithNoListOfRecordsIsRefused(t *testing.T) {
	refusedImportLeavesTheList(t, `{"something": "else"}`)
}

// Scenario: A gate answer in a file is refused. The file holds a valid
// accept first, so a partial import would show in the list.
func TestFeedbackImportOfAGateAnswerIsRefused(t *testing.T) {
	w := newFeedbackWorld(t)
	before := loom(t, "feedback", "list", w.run)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "accept", `+personAuthor+`},
		{"target": {"run": "`+w.run+`", "step": "plan"}, "kind": "answer", "value": "approve", `+personAuthor+`}
	]}`)
	got := loomFails(t, "feedback", "import", w.run, file)
	mustContain(t, "the error", got, "loom answer")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused import changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: A comment on a gate is imported. The run already holds the
// answer to plan, so the test finds the comment by its id.
func TestFeedbackImportOfACommentOnAGateIsStored(t *testing.T) {
	w := newFeedbackWorld(t)
	file := writeFile(t, `{"records": [
		{"target": {"run": "`+w.run+`", "step": "plan"}, "kind": "comment", "value": "the plan misses the costs", `+personAuthor+`}
	]}`)
	id := recordID(t, loom(t, "feedback", "import", w.run, file))
	list := loom(t, "feedback", "list", w.run)
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, id) {
			mustContain(t, "the comment line", l, "comment", "gate plan")
			return
		}
	}
	t.Fatalf("the list does not show the comment %s:\n%s", id, list)
}

func TestFeedbackIsCheckedByTheTopologyTheRunStartedWith(t *testing.T) {
	w := newFeedbackWorld(t)
	// The module no longer declares any rating.
	bare := `{"name": "deep-research", "steps": [
		{"id": "plan", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
		 "jumps": [{"on": "revise", "to": "plan"}]},
		{"id": "write", "kind": "agent", "function": "write"}]}`
	if err := os.WriteFile(filepath.Join(w.module, "workflow.json"), []byte(bare), 0o644); err != nil {
		t.Fatal(err)
	}
	id := recordID(t, loom(t, "feedback", "rate", w.run, "report.md", "overall", "4"))
	mustContain(t, "the list", loom(t, "feedback", "list", w.run), id, "overall")
}

// choiceTopology declares the field choice on the items of answer.json, as
// the choice workflow does (modules/choice/src/choice/__init__.py).
const choiceTopology = `{
  "name": "choice",
  "steps": [{"id": "decide", "kind": "agent", "function": "decide"}],
  "feedback": {"artifacts": {"answer.json": {"items": {"path": "answers", "key": "id",
    "fields": {"choice": ["a", "b", "c", "d"]}}}}}
}`

const choiceAnswerText = `{"answers": [{"id": "choice", "choice": "a", "reason": "The first option fits."}]}`

// Scenario: The shared file of records is imported. The file is the one that
// the eval script writes and its tests share, so the kernel and the script
// agree on its form.
func TestFeedbackImportOfTheSharedChoiceRecordsIsStored(t *testing.T) {
	module := feedbackEnv(t)
	decide := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "answer.json", "why": "The stand-in returns it.", "media_type": "application/json", "content": ` + jsonString(choiceAnswerText) + `}]}`
	for name, content := range map[string]string{"workflow.json": choiceTopology, "decide.json": decide} {
		if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runID := strings.TrimSpace(loom(t, "start", "stub", "which option?"))
	loom(t, "serve", "--drain")
	if got := loom(t, "status", runID); !strings.Contains(got, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", got)
	}

	id := recordID(t, loom(t, "feedback", "import", runID, "testdata/choice-records.json"))

	list := loom(t, "feedback", "list", runID)
	field := regexp.MustCompile(`"field":\s*"choice"`)
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, id) {
			mustContain(t, "the correction line", l, "correction", "answer.json",
				`value="b"`, `reason="Every copy, so that I can go back."`)
			if !field.MatchString(l) {
				t.Errorf("the correction line does not name the field choice:\n%s", l)
			}
			return
		}
	}
	t.Fatalf("the list does not show the correction %s:\n%s", id, list)
}

// cveTopology declares the field severity on the items of rating.json, as the
// CVE workflow does (modules/cve/src/cve/__init__.py, design A4 of the change
// cve-recall-test).
const cveTopology = `{
  "name": "cve-severity",
  "steps": [{"id": "rate", "kind": "agent", "function": "rate"}],
  "feedback": {"artifacts": {"rating.json": {"items": {"path": "ratings", "key": "id",
    "fields": {"severity": ["low", "moderate", "important", "critical"]}}}}}
}`

const cveRatingText = `{"ratings": [{"id": "rating", "severity": "moderate", "reason": "The flaw needs a crafted document."}]}`

// Scenario: The shared file of records is imported. The file is the one that
// the CVE eval script writes and its tests share, so the kernel and the
// script agree on its form.
func TestFeedbackImportOfTheSharedCVERecordsIsStored(t *testing.T) {
	module := feedbackEnv(t)
	rate := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "rating.json", "why": "The stand-in returns it.", "media_type": "application/json", "content": ` + jsonString(cveRatingText) + `}]}`
	for name, content := range map[string]string{"workflow.json": cveTopology, "rate.json": rate} {
		if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runID := strings.TrimSpace(loom(t, "start", "stub", "how severe is this CVE?"))
	loom(t, "serve", "--drain")
	if got := loom(t, "status", runID); !strings.Contains(got, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", got)
	}

	id := recordID(t, loom(t, "feedback", "import", runID, "testdata/cve-records.json"))

	list := loom(t, "feedback", "list", runID)
	field := regexp.MustCompile(`"field":\s*"severity"`)
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, id) {
			mustContain(t, "the correction line", l, "correction", "rating.json", `value="important"`,
				`reason="A remote attacker who sends a crafted document can run code as the user of the parser."`)
			if !field.MatchString(l) {
				t.Errorf("the correction line does not name the field severity:\n%s", l)
			}
			return
		}
	}
	t.Fatalf("the list does not show the correction %s:\n%s", id, list)
}
