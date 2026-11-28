package main

import (
	"context"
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

// pageMethodFor is a page of the fake page module at the gate review, in the
// form of assumption A13.
func pageMethodFor(module, input string) string {
	return `{"kind": "annotate", "module": "` + module + `", "function": "page",
		"inputs": ["` + input + `"], "results": {"approve": "approve", "feedback": "revise"}}`
}

// The gate lists the command line, the page of the fake page module, and a
// second page whose module is not there. loom open uses the first page.
var pageMethods = commandMethod + ", " + pageMethodFor("fakepage", "report.md") + ", " + pageMethodFor("nopage", "report.md")

// pageTopology writes report.md and notes.md, then waits at the gate review
// with the methods given.
func pageTopology(methods string) string {
	return `{
  "name": "review-flow",
  "steps": [
    {"id": "write", "kind": "agent", "function": "write"},
    {"id": "review", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
     "jumps": [{"on": "revise", "to": "write"}], "methods": [` + methods + `]},
    {"id": "publish", "kind": "agent", "function": "publish"}
  ],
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

// newPageWorld starts a run of pageTopology(methods) and serves it to the
// gate. The fake page module sends the posts given, a JSON list of
// pagePost, when loom open starts it.
func newPageWorld(t *testing.T, methods, posts string) pageWorld {
	t.Helper()
	w := servedPageWorld(t, pageTopology(methods), posts)
	w.stillWaits(t)
	return w
}

// servedPageWorld starts a run of the topology, which writes report.md and
// notes.md, and serves it until no step is ready. The fake page module
// sends the posts given, a JSON list of pagePost, when a command starts it.
func servedPageWorld(t *testing.T, topology, posts string) pageWorld {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../internal/kernel/testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	modules := t.TempDir()
	module := filepath.Join(modules, "stub")
	page := filepath.Join(modules, "fakepage")
	for _, dir := range []string{module, page} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := `{"outcome": "done", "output": {"title": "T"}, "artifacts": [
		{"name": "report.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(reportText) + `},
		{"name": "notes.md", "why": "The stand-in returns it.", "media_type": "text/markdown", "content": ` + jsonString(notesText) + `}]}`
	files := map[string]string{
		filepath.Join(module, "workflow.json"): topology,
		filepath.Join(module, "write.json"):    write,
		filepath.Join(module, "publish.json"):  `{"outcome": "done", "output": {"title": "T"}}`,
		filepath.Join(page, "page.json"):       `{"posts": ` + posts + `}`,
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LOOM_HOME", t.TempDir())
	t.Setenv("LOOM_MODULES", modules)
	t.Setenv("LOOM_DAGGER", bin)
	t.Setenv(fakeScriptEnv, script)
	t.Setenv("LOOM_PROXY_ADDR", "127.0.0.1:0")

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	return pageWorld{gateWorld: gateWorld{run: id}, page: page}
}

func (w pageWorld) calls(t *testing.T) []pageCall {
	t.Helper()
	return readLines[pageCall](t, filepath.Join(w.page, "page-calls.jsonl"))
}

func (w pageWorld) posts(t *testing.T) []postRecord {
	t.Helper()
	return readLines[postRecord](t, filepath.Join(w.page, "page-posts.jsonl"))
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
	w := newPageWorld(t, pageMethods, posts(result("approve", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("feedback", "two remarks",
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
	w := newPageWorld(t, pageMethods, posts(result("approve", "the plan misses pricing")))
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
	w := newPageWorld(t, pageMethods, posts(result("approve", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("none", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("approve", "")))
	loom(t, "answer", w.run, "approve")
	loom(t, "serve", "--drain")
	if got := loom(t, "status", w.run); !strings.Contains(got, "delivered") {
		t.Fatalf("the run is not delivered:\n%s", got)
	}
	got := openFails(t, w.run)
	mustContain(t, "the error", got, "not waiting for an answer")
	w.noPageStarted(t)
}

// Scenario: A gate with no page is refused.
func TestOpenGateWithNoPageIsRefused(t *testing.T) {
	w := newPageWorld(t, commandMethod, posts(result("approve", "")))
	got := openFails(t, w.run)
	mustContain(t, "the error", got, "command")
	w.noPageStarted(t)
	w.stillWaits(t)
}

// Scenario: An input that no step delivered is refused.
func TestOpenInputThatNoStepDeliveredIsRefused(t *testing.T) {
	w := newPageWorld(t, pageMethodFor("fakepage", "plan.md"), posts(result("approve", "")))
	got := openFails(t, w.run)
	mustContain(t, "the error", got, "plan.md")
	w.noPageStarted(t)
	w.stillWaits(t)
}

// Scenario: A module that is not there is refused.
func TestOpenModuleThatIsNotThereIsRefused(t *testing.T) {
	w := newPageWorld(t, pageMethodFor("nopage", "report.md"), posts(result("approve", "")))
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
	w := newPageWorld(t, pageMethods, posts(forged, result("none", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("approve", ""),
		result("feedback", "a late remark", pageComment("report.md", "gamma three", "too late"))))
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
	w := newPageWorld(t, pageMethods, posts(`{"raw": "this is not JSON"}`, result("approve", "")))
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
	w := newPageWorld(t, pageMethods, posts(`{"method": "GET"}`, result("approve", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("later", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("feedback", "two remarks",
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
	w := newPageWorld(t, pageMethods, posts())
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
	w := newPageWorld(t, pageMethods, posts(result("approve", "")))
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
	w := newPageWorld(t, pageMethods, posts(result("none", "")))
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
