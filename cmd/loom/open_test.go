package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of loom open run the commands through run(ctx, args, out) on a
// real SQLite file. The stand-in for dagger is this test binary (TestMain):
// it answers the workflow module from files, and it is the fake page that
// posts a canned result to the kernel's listener.

// notesText is a second artifact of the run, which no page shows.
const notesText = "# Notes\n\ndelta five.\n"

// reviewGateFor is the fields of the gate review as a review that shows the
// artifact given, with the page of a module (gate-link, design.md, Interface
// sheet, Manifest validation). module is the module reference as the
// manifest names it.
func reviewGateFor(module, shows string) string {
	return `"gate_kind": "review", "shows": ["` + shows + `"],
		"page": {"module": "` + module + `", "function": "page", "results": {"approve": "approve", "feedback": "revise"}}`
}

// pageGate is the review that shows report.md with the page of the fake
// page module.
var pageGate = reviewGateFor("./modules/fakepage", "report.md")

// pageTopology writes report.md and notes.md, then waits at the gate review
// with the fields given. An empty text gives a choice.
func pageTopology(gateFields string) string {
	if gateFields != "" {
		gateFields = ",\n     " + gateFields
	}
	return `{
  "schema": "loom.workflow/v1",
  "name": "review-flow",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "max_visits": 3, "on": {"done": "review"}},
    "review": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "publish", "revise": "write"}` + gateFields + `},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  },
  "feedback": {
    "scopes": {"style": "How the report is written and laid out."},
    "artifacts": {"report.md": {}, "notes.md": {}}
  }
}`
}

// pageWorld is a run that waits at the gate review. page is the folder of
// the fake page module.
type pageWorld struct {
	gateWorld
	page string
}

// newPageWorld starts a run of pageTopology(gateFields) and serves it to the
// gate. The fake page module sends the posts given, a JSON list of
// pagePost, when loom open starts it.
func newPageWorld(t *testing.T, gateFields, posts string) pageWorld {
	t.Helper()
	w := servedPageWorld(t, pageTopology(gateFields), posts)
	w.stillWaits(t)
	return w
}

// servedPageWorld starts a run of the topology, which writes report.md and
// notes.md, and serves it until no step is ready. The workflow folder holds
// the fake page module fakepage, which sends the posts given, a JSON list of
// pagePost, when a command starts it, and the module nopage, which is no
// page.
func servedPageWorld(t *testing.T, topology, posts string) pageWorld {
	t.Helper()
	root := pageWorkflowsEnv(t)
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `},
		{"name": "notes.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(notesText) + `}]}`
	writeFakeWorkflow(t, filepath.Join(root, "stub"), topology, fakeModules{
		"write":    {"run.json": write},
		"publish":  {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
		"fakepage": {"page.json": `{"posts": ` + posts + `}`},
		"nopage":   {},
	})

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	return pageWorld{gateWorld: gateWorld{run: id}, page: moduleOf(root, "stub", "fakepage")}
}

func (w pageWorld) calls(t *testing.T) []pageCall {
	t.Helper()
	return readLines[pageCall](t, filepath.Join(w.page, "page-calls.jsonl"))
}

func (w pageWorld) posts(t *testing.T) []postRecord {
	t.Helper()
	return readLines[postRecord](t, filepath.Join(w.page, "page-posts.jsonl"))
}

// holdTheStoreUntilPosts lets loom open save its result only after the fake
// page has written down the answers to n posts. loom open ends the page as
// soon as the first good result is saved, and without this the page may be
// gone before it has sent its last post or written down the answer. The lock
// ends at the latest 4 seconds after the first answer, because loom open
// waits 5 seconds for the store.
func (w pageWorld) holdTheStoreUntilPosts(t *testing.T, n int) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(os.Getenv("LOOM_HOME"), "loom.db")+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	lock, err := db.Begin()
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	free := make(chan struct{})
	t.Cleanup(func() { <-free })
	go func() {
		defer close(free)
		defer db.Close()
		defer lock.Rollback() //nolint:errcheck // it wrote nothing
		end, first := time.Now().Add(time.Minute), true
		for ; time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			sent, _ := os.ReadFile(filepath.Join(w.page, "page-posts.jsonl"))
			answers := strings.Count(string(sent), "\n")
			if answers >= n {
				return
			}
			if answers > 0 && first {
				end, first = time.Now().Add(4*time.Second), false
			}
		}
	}()
}

// onlyCall returns the one call of the fake page.
func (w pageWorld) onlyCall(t *testing.T) pageCall {
	t.Helper()
	calls := w.calls(t)
	if len(calls) != 1 {
		t.Fatalf("the fake page was started %d times, want 1: %+v", len(calls), calls)
	}
	return calls[0]
}

func (w pageWorld) noPageStarted(t *testing.T) {
	t.Helper()
	if calls := w.calls(t); len(calls) != 0 {
		t.Errorf("a refused loom open started the page %d times: %+v", len(calls), calls)
	}
}

// loomOpen runs loom open on the run, with a time limit, and returns what it
// printed and its error. A loom with no command open fails the test here, so
// that no test passes on the text of the usage.
func loomOpen(t *testing.T, id string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out syncBuffer
	err := run(ctx, []string{"open", id}, &out)
	if err != nil && strings.Contains(err.Error(), `unknown command "open"`) {
		t.Fatalf("loom open is not a command: %v", firstLine(err.Error()))
	}
	return out.String(), err
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// openSucceeds runs loom open, which must succeed.
func openSucceeds(t *testing.T, id string) string {
	t.Helper()
	out, err := loomOpen(t, id)
	if err != nil {
		t.Fatalf("loom open %s: %v\nprinted:\n%s", id, err, out)
	}
	return out
}

// openFails runs loom open, which the kernel must refuse, and returns the error text.
func openFails(t *testing.T, id string) string {
	t.Helper()
	out, err := loomOpen(t, id)
	if err == nil {
		t.Fatalf("loom open %s succeeded, and printed:\n%s", id, out)
	}
	return err.Error()
}

// statusOf returns the value of the status line of loom status.
func statusOf(t *testing.T, id string) string {
	t.Helper()
	got := loom(t, "status", id)
	for l := range strings.SplitSeq(got, "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == "status" {
			return f[1]
		}
	}
	t.Fatalf("no status line in:\n%s", got)
	return ""
}

func (w pageWorld) noLongerWaits(t *testing.T) {
	t.Helper()
	if got := loom(t, "status", w.run); strings.Contains(got, "waiting") {
		t.Errorf("the run still waits after the page's result:\n%s", got)
	}
}

// result is the body of one post: a page result with its records.
func result(name, comment string, records ...string) string {
	return `{"body": {"result": "` + name + `", "comment": ` + jsonString(comment) +
		`, "records": [` + strings.Join(records, ", ") + `]}}`
}

// pageComment is a record of kind comment that a page hands in.
func pageComment(artifact, quote, text string) string {
	return `{"target": {"artifact": "` + artifact + `", "selector": {"quote": "` + quote + `"}},
		"kind": "comment", "value": ` + jsonString(text) + `, ` + personAuthor + `}`
}

func posts(p ...string) string { return "[" + strings.Join(p, ", ") + "]" }

// commentLines returns the lines of the run's list that hold a record of kind comment.
func commentLines(list string) []string {
	var out []string
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, "  comment  ") {
			out = append(out, l)
		}
	}
	return out
}

// Scenario: An approve on the page moves the run on. The page also stops
// when its result is saved ("A page ends with its command").
func TestOpenApproveOnThePageMovesTheRunOn(t *testing.T) {
	// Scenario: An approve on the page moves the run on
	// Fails when: loom open on a run that waits at a review gate with a page does not print the page's address and the run's new status and state, the run still waits, or the page still answers after its result is saved
	w := newPageWorld(t, pageGate, posts(result("approve", "")))
	got := openSucceeds(t, w.run)
	call := w.onlyCall(t)

	mustContain(t, "the output", got, "page: http://127.0.0.1:"+call.HostPort())
	w.noLongerWaits(t)
	want := w.run + ": " + statusOf(t, w.run) + " at publish"
	mustContain(t, "the output", got, want)
	if answers("127.0.0.1:" + call.HostPort()) {
		t.Errorf("the page at port %s still answers after its result was saved", call.HostPort())
	}
}

// Scenario: Feedback on the page gives the mapped answer and stores the
// comments.
// Done when: loom open on a run that waits at a toy gate saves the answer
// and the records of a canned result.
func TestOpenFeedbackOnThePageGivesTheMappedAnswerAndStoresTheComments(t *testing.T) {
	// Scenario: Feedback on the page gives the mapped answer and stores the comments
	// Fails when: the result feedback of the page of a review does not store one record of kind answer with the mapped answer revise and the two comments on report.md, or the run still waits
	w := newPageWorld(t, pageGate, posts(result("feedback", "two remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("report.md", "alpha one", "needs a source"))))
	openSucceeds(t, w.run)

	list := loom(t, "feedback", "list", w.run)
	answer := answerLines(list)
	if len(answer) != 1 {
		t.Fatalf("the list has %d records of kind answer, want 1:\n%s", len(answer), list)
	}
	mustContain(t, "the answer record", answer[0], "gate review", "revise")
	comments := commentLines(list)
	if len(comments) != 2 {
		t.Fatalf("the list has %d comments, want 2:\n%s", len(comments), list)
	}
	mustContain(t, "the first comment", comments[0], "report.md", "gamma three", "too thin")
	mustContain(t, "the second comment", comments[1], "report.md", "alpha one", "needs a source")
	w.noLongerWaits(t)
}

// Scenario: The text of the page is the answer's comment.
func TestOpenTextOfThePageIsTheAnswersComment(t *testing.T) {
	// Scenario: The text of the page is the answer's comment
	// Fails when: the record of kind answer of a page's result does not hold the text of the result
	w := newPageWorld(t, pageGate, posts(result("approve", "the plan misses pricing")))
	openSucceeds(t, w.run)
	answer := answerLines(loom(t, "feedback", "list", w.run))
	if len(answer) != 1 {
		t.Fatalf("the list has %d records of kind answer, want 1", len(answer))
	}
	mustContain(t, "the answer record", answer[0], "approve", "the plan misses pricing")
}

// Scenario: An answer from a page records its method. The journal record is
// read through the store's public read of the journal, because no command
// prints the attributes of a journal record.
func TestOpenAnswerFromAPageRecordsItsMethod(t *testing.T) {
	// Scenario: An answer from a page records its method
	// Fails when: the journal record of an answer through loom open at a review does not name the method annotate
	w := newPageWorld(t, pageGate, posts(result("approve", "")))
	openSucceeds(t, w.run)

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
	if attrs["method"] != kernel.MethodAnnotate {
		t.Errorf("the answer record names the method %v, want %q: %s", attrs["method"], kernel.MethodAnnotate, answers[0].Attrs)
	}
}

// Scenario: A page that is closed with no decision stores nothing. The spec
// does not say whether the command then succeeds, so the test reads its
// output and its error together.
func TestOpenPageClosedWithNoDecisionStoresNothing(t *testing.T) {
	// Scenario: A page that is closed with no decision stores nothing
	// Fails when: a result none of the page of a review does not say that no answer was given, moves the run on, or changes the feedback list
	w := newPageWorld(t, pageGate, posts(result("none", "")))
	before := loom(t, "feedback", "list", w.run)
	out, err := loomOpen(t, w.run)
	said := out
	if err != nil {
		said += "\n" + err.Error()
	}
	w.onlyCall(t)
	mustContain(t, "what the command said", said, "no answer")
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a page with no decision changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: A run that is not waiting is refused.
func TestOpenRunThatIsNotWaitingIsRefused(t *testing.T) {
	// Scenario: A run that is not waiting is refused
	// Fails when: loom open on a delivered run of a workflow with a review gate starts a page or does not say that the run is not waiting for an answer
	w := newPageWorld(t, pageGate, posts(result("approve", "")))
	loom(t, "answer", w.run, "approve")
	loom(t, "serve", "--drain")
	if got := loom(t, "status", w.run); !strings.Contains(got, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", got)
	}
	got := openFails(t, w.run)
	mustContain(t, "the error", got, "not waiting for an answer")
	w.noPageStarted(t)
}

func TestOpenGateWithNoPageIsRefused(t *testing.T) {
	// Scenario: A gate with no page is refused
	// Fails when: loom open on a run that waits at a choice gate, or at a review gate that names no page, starts a page, does not fail with exactly "run <run>: gate review has no page" (design.md, Interface sheet, loom commands), or changes the run
	rows := []struct{ name, gate string }{
		{"a choice", ""},
		{"a review with no page", `"gate_kind": "review", "shows": ["report.md"]`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			w := newPageWorld(t, row.gate, posts(result("approve", "")))
			got := openFails(t, w.run)
			if want := "run " + w.run + ": gate review has no page"; got != want {
				t.Errorf("loom open failed with %q, want %q", got, want)
			}
			w.noPageStarted(t)
			w.stillWaits(t)
		})
	}
}

func TestOpenInputThatNoStepDeliveredIsRefused(t *testing.T) {
	// Scenario: An input that no step delivered is refused
	// Fails when: loom open on a review that shows plan.md, which no step of the run delivered, starts a page, gives an error that does not name plan.md, or changes the run
	w := newPageWorld(t, reviewGateFor("./modules/fakepage", "plan.md"), posts(result("approve", "")))
	got := openFails(t, w.run)
	mustContain(t, "the error", got, "plan.md")
	w.noPageStarted(t)
	w.stillWaits(t)
}

// loom start pins the modules of a workflow folder, so the module nopage
// goes after the start.
func TestOpenModuleThatIsNotThereIsRefused(t *testing.T) {
	// Scenario: A module that is not there is refused
	// Fails when: loom open on a review whose page module is gone from its pinned path starts a page, gives an error that does not name the module nopage, or changes the run
	w := newPageWorld(t, reviewGateFor("./modules/nopage", "report.md"), posts(result("approve", "")))
	if err := os.RemoveAll(filepath.Join(filepath.Dir(w.page), "nopage")); err != nil {
		t.Fatal(err)
	}
	got := openFails(t, w.run)
	mustContain(t, "the error", got, "nopage")
	w.noPageStarted(t)
	w.stillWaits(t)
}

// Scenario: A result with a wrong token is not saved. The page first posts
// an approve with another token, then a result with no decision and its own
// token, so that the command ends. Assumption A16 says that the listener
// answers 403 to a wrong token.
func TestOpenResultWithAWrongTokenIsNotSaved(t *testing.T) {
	forged := `{"token": "not-the-page-token", "body": {"result": "approve", "comment": "forged",
		"records": [` + pageComment("report.md", "gamma three", "a forged remark") + `]}}`
	w := newPageWorld(t, pageGate, posts(forged, result("none", "")))
	before := loom(t, "feedback", "list", w.run)
	loomOpen(t, w.run)

	sent := w.posts(t)
	if len(sent) == 0 {
		t.Fatalf("the fake page sent no result")
	}
	if sent[0].Status != 403 {
		t.Errorf("the listener answered the wrong token with %d (%s), want 403", sent[0].Status, sent[0].Error)
	}
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a result with a wrong token changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: A second result is refused. The page hands in approve, then
// feedback with a comment, both with its own token.
func TestOpenSecondResultIsRefused(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(result("approve", ""),
		result("feedback", "a late remark", pageComment("report.md", "gamma three", "too late"))))
	w.holdTheStoreUntilPosts(t, 2)
	openSucceeds(t, w.run)

	sent := w.posts(t)
	if len(sent) != 2 {
		t.Fatalf("the fake page sent %d results, want 2: %+v", len(sent), sent)
	}
	if sent[1].Status != 409 {
		t.Errorf("the listener answered the second result with %d (%s), want 409", sent[1].Status, sent[1].Error)
	}
	w.noLongerWaits(t)
	list := loom(t, "feedback", "list", w.run)
	answer := answerLines(list)
	if len(answer) != 1 {
		t.Fatalf("the list has %d records of kind answer, want 1:\n%s", len(answer), list)
	}
	mustContain(t, "the answer record", answer[0], "gate review", "approve")
	if comments := commentLines(list); len(comments) != 0 {
		t.Errorf("the second result saved %d comments, want none:\n%s", len(comments), list)
	}
}

// Scenario: A body that is not JSON is refused. The page then hands in
// approve.
func TestOpenBodyThatIsNotJSONIsRefused(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(`{"raw": "this is not JSON"}`, result("approve", "")))
	w.holdTheStoreUntilPosts(t, 2)
	openSucceeds(t, w.run)

	sent := w.posts(t)
	if len(sent) != 2 {
		t.Fatalf("the fake page sent %d requests, want 2: %+v", len(sent), sent)
	}
	if sent[0].Status != 400 {
		t.Errorf("the listener answered a body that is not JSON with %d (%s), want 400", sent[0].Status, sent[0].Error)
	}
	w.noLongerWaits(t)
	mustContain(t, "the answer record", strings.Join(answerLines(loom(t, "feedback", "list", w.run)), "\n"), "gate review", "approve")
}

// Scenario: A request that is not a POST is refused. The page then hands
// in approve.
func TestOpenRequestThatIsNotAPostIsRefused(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(`{"method": "GET"}`, result("approve", "")))
	w.holdTheStoreUntilPosts(t, 2)
	openSucceeds(t, w.run)

	sent := w.posts(t)
	if len(sent) != 2 {
		t.Fatalf("the fake page sent %d requests, want 2: %+v", len(sent), sent)
	}
	if sent[0].Status != 405 {
		t.Errorf("the listener answered a GET with %d (%s), want 405", sent[0].Status, sent[0].Error)
	}
	w.noLongerWaits(t)
	mustContain(t, "the answer record", strings.Join(answerLines(loom(t, "feedback", "list", w.run)), "\n"), "gate review", "approve")
}

// Scenario: An unknown result is refused.
func TestOpenUnknownResultIsRefused(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(result("later", "")))
	before := loom(t, "feedback", "list", w.run)
	got := openFails(t, w.run)
	w.onlyCall(t)
	mustContain(t, "the error", got, "later")
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("an unknown result changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: A refused record saves nothing. The run has notes.md, and the
// page shows report.md only.
func TestOpenRefusedRecordSavesNothing(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(result("feedback", "two remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("notes.md", "delta five", "not on the page"))))
	before := loom(t, "feedback", "list", w.run)
	got := openFails(t, w.run)
	w.onlyCall(t)
	mustContain(t, "the error", got, "record 2", "notes.md")
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused record changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: An interrupted command stores nothing. The fake page sends no
// result. The test cancels the command's context once it has printed the
// page's address, as an interrupt does.
func TestOpenInterruptedCommandStoresNothing(t *testing.T) {
	// Scenario: An interrupted command stores nothing
	// Fails when: an interrupt of loom open at a review leaves the page answering, moves the run on, or changes the feedback list
	w := newPageWorld(t, pageGate, posts())
	before := loom(t, "feedback", "list", w.run)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out syncBuffer
	done := make(chan error, 1)
	go func() { done <- run(ctx, []string{"open", w.run}, &out) }()

	deadline := time.After(time.Minute)
	for !strings.Contains(out.String(), "page: http://") {
		select {
		case err := <-done:
			if err != nil && strings.Contains(err.Error(), `unknown command "open"`) {
				t.Fatalf("loom open is not a command: %v", firstLine(err.Error()))
			}
			t.Fatalf("loom open ended before the page sent a result: %v\nprinted:\n%s", err, out.String())
		case <-deadline:
			t.Fatalf("loom open printed no page address in a minute:\n%s", out.String())
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatalf("loom open did not end within 30 seconds of the interrupt")
	}

	call := w.onlyCall(t)
	if answers("127.0.0.1:" + call.HostPort()) {
		t.Errorf("the page at port %s still answers after the interrupt", call.HostPort())
	}
	w.stillWaits(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("an interrupted command changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Requirement: The kernel starts a page through Dagger. The page function
// gets the arguments of the contract of the kind annotate (A16): the input
// artifact as a file, its name, the listener as a service and its port, the
// page's token, and `up --ports <host port>:8080`.
func TestOpenHandsThePageTheArtifactTheListenerAndAToken(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(result("approve", "")))
	openSucceeds(t, w.run)
	call := w.onlyCall(t)

	if call.Function != "page" {
		t.Errorf("the kernel called the function %q, want page", call.Function)
	}
	if call.ArtifactContent != reportText {
		t.Errorf("the file of --artifact (%q) holds %q, want the report %q", call.Artifact, call.ArtifactContent, reportText)
	}
	if call.Name != "report.md" {
		t.Errorf("--name is %q, want report.md", call.Name)
	}
	if call.CallbackPort == "" || call.Callback != "tcp://127.0.0.1:"+call.CallbackPort {
		t.Errorf("--callback is %q and --callback-port is %q, want tcp://127.0.0.1:<port> and that port", call.Callback, call.CallbackPort)
	}
	if call.Token == "" {
		t.Errorf("the page got no --token: %q", call.Args)
	}
	if !call.Up || call.HostPort() == "" || !strings.HasSuffix(call.Ports, ":8080") {
		t.Errorf("the call does not end with up --ports <host port>:8080: %q", call.Args)
	}
}

// Requirement: A page hands in its result with a token. Each page gets a
// token of its own.
func TestOpenGivesEachPageATokenOfItsOwn(t *testing.T) {
	w := newPageWorld(t, pageGate, posts(result("none", "")))
	loomOpen(t, w.run)
	loomOpen(t, w.run)
	calls := w.calls(t)
	if len(calls) != 2 {
		t.Fatalf("the fake page was started %d times, want 2", len(calls))
	}
	if calls[0].Token == "" || calls[0].Token == calls[1].Token {
		t.Errorf("two pages got the tokens %q and %q, want two different ones", calls[0].Token, calls[1].Token)
	}
}
