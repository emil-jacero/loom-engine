package main

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The tests of loom review run the commands through run(ctx, args, out) on
// a real SQLite file, with the fake page of fakepage_test.go. The run is
// delivered: the step write delivers report.md and notes.md, the gate
// review is answered on the command line, and publish ends the run.

// artifactPageFor is a page of a module on an artifact, in the form of
// assumption A13: no inputs and no results. module is the module reference
// as the manifest names it.
func artifactPageFor(module string) string {
	return `{"kind": "annotate", "module": "` + module + `", "function": "page"}`
}

// reviewMethods lists the command line, the page of the fake page module,
// and a second page on the module nopage. loom review uses the first
// page.
var reviewMethods = commandMethod + ", " + artifactPageFor("./modules/fakepage") + ", " + artifactPageFor("./modules/nopage")

// reviewTopology is pageTopology with a gate that has no list, and with the
// methods given on report.md. notes.md has no list. plan.md has a page, and
// no step delivers it.
func reviewTopology(reportMethods string) string {
	return `{
  "schema": "loom.workflow/v1",
  "name": "review-flow",
  "entry": "write",
  "steps": {
    "write": {"kind": "agent", "module": "./modules/write", "max_visits": 3, "on": {"done": "review"}},
    "review": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "publish", "revise": "write"}},
    "publish": {"kind": "agent", "module": "./modules/publish", "on": {"done": "deliver"}}
  },
  "feedback": {
    "scopes": {"style": "How the report is written and laid out."},
    "artifacts": {
      "report.md": {"methods": [` + reportMethods + `]},
      "notes.md": {},
      "plan.md": {"methods": [` + artifactPageFor("./modules/fakepage") + `]}
    }
  }
}`
}

// newReviewWorld is a delivered run of reviewTopology(reportMethods). The
// fake page sends the posts given when loom review starts it.
func newReviewWorld(t *testing.T, reportMethods, posts string) pageWorld {
	t.Helper()
	w := servedPageWorld(t, reviewTopology(reportMethods), posts)
	w.stillWaits(t)
	loom(t, "answer", w.run, "approve")
	loom(t, "serve", "--drain")
	if statusOf(t, w.run) != "delivered" {
		t.Fatalf("the run is not delivered:\n%s", loom(t, "status", w.run))
	}
	return w
}

// loomReview runs loom review on an artifact of the run, with a time limit,
// and returns what it printed and its error. A loom with no command review
// fails the test here, so that no test passes on the text of the usage.
func loomReview(t *testing.T, id, artifact string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out syncBuffer
	err := run(ctx, []string{"review", id, artifact}, &out)
	if err != nil && strings.Contains(err.Error(), `unknown command "review"`) {
		t.Fatalf("loom review is not a command: %v", firstLine(err.Error()))
	}
	return out.String(), err
}

// reviewSucceeds runs loom review, which must succeed.
func reviewSucceeds(t *testing.T, id, artifact string) string {
	t.Helper()
	out, err := loomReview(t, id, artifact)
	if err != nil {
		t.Fatalf("loom review %s %s: %v\nprinted:\n%s", id, artifact, err, out)
	}
	return out
}

// reviewFails runs loom review, which the kernel must refuse, and returns
// the error text.
func reviewFails(t *testing.T, id, artifact string) string {
	t.Helper()
	out, err := loomReview(t, id, artifact)
	if err == nil {
		t.Fatalf("loom review %s %s succeeded, and printed:\n%s", id, artifact, out)
	}
	return err.Error()
}

// recordIDs are the ids of feedback records in a text.
var recordIDs = regexp.MustCompile(`\bf-\d+\b`)

// kindLines returns the lines of the run's list that hold a record of the kind.
func kindLines(list, kind string) []string {
	var out []string
	for _, l := range strings.Split(list, "\n") {
		if strings.Contains(l, "  "+kind+"  ") {
			out = append(out, l)
		}
	}
	return out
}

// Scenario: An approve stores an accept.
func TestReviewApproveStoresAnAccept(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("approve", "")))
	got := reviewSucceeds(t, w.run, "report.md")
	call := w.onlyCall(t)

	mustContain(t, "the output", got, "page: http://127.0.0.1:"+call.HostPort())
	ids := recordIDs.FindAllString(got, -1)
	if len(ids) != 1 {
		t.Fatalf("the command printed %d record ids, want 1:\n%s", len(ids), got)
	}
	list := loom(t, "feedback", "list", w.run)
	accepts := kindLines(list, "accept")
	if len(accepts) != 1 {
		t.Fatalf("the list has %d records of kind accept, want 1:\n%s", len(accepts), list)
	}
	mustContain(t, "the accept record", accepts[0], ids[0], "report.md", "by person")
	if comments := commentLines(list); len(comments) != 0 {
		t.Errorf("an approve with no comment stored %d comments:\n%s", len(comments), list)
	}
}

// Requirement: A person reviews an artifact of a run on a page. An approve
// is stored as an accept together with the comments of the result.
func TestReviewApproveStoresTheCommentsWithTheAccept(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("approve", "one remark",
		pageComment("report.md", "gamma three", "too thin"))))
	got := reviewSucceeds(t, w.run, "report.md")

	if ids := recordIDs.FindAllString(got, -1); len(ids) != 2 {
		t.Errorf("the command printed %d record ids, want 2:\n%s", len(ids), got)
	}
	list := loom(t, "feedback", "list", w.run)
	if accepts := kindLines(list, "accept"); len(accepts) != 1 {
		t.Errorf("the list has %d records of kind accept, want 1:\n%s", len(accepts), list)
	}
	comments := commentLines(list)
	if len(comments) != 1 {
		t.Fatalf("the list has %d comments, want 1:\n%s", len(comments), list)
	}
	mustContain(t, "the comment", comments[0], "report.md", "gamma three", "too thin")
}

// Requirement: A person reviews an artifact of a run on a page. The page
// is the first method of the kind annotate on the artifact, and it gets
// that artifact by the contract of the kind annotate (A16).
func TestReviewHandsTheFirstPageTheArtifact(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("none", "")))
	loomReview(t, w.run, "report.md")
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
	if call.Token == "" {
		t.Errorf("the page got no --token: %q", call.Args)
	}
	if !call.Up || !strings.HasSuffix(call.Ports, ":8080") {
		t.Errorf("the call does not end with up --ports <host port>:8080: %q", call.Args)
	}
}

// Scenario: Feedback stores the comments.
func TestReviewFeedbackStoresTheComments(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "two remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("report.md", "alpha one", "needs a source"))))
	got := reviewSucceeds(t, w.run, "report.md")

	if ids := recordIDs.FindAllString(got, -1); len(ids) != 2 {
		t.Errorf("the command printed %d record ids, want 2:\n%s", len(ids), got)
	}
	list := loom(t, "feedback", "list", w.run)
	comments := commentLines(list)
	if len(comments) != 2 {
		t.Fatalf("the list has %d comments, want 2:\n%s", len(comments), list)
	}
	mustContain(t, "the first comment", comments[0], "report.md", "gamma three", "too thin")
	mustContain(t, "the second comment", comments[1], "report.md", "alpha one", "needs a source")
	if accepts := kindLines(list, "accept"); len(accepts) != 0 {
		t.Errorf("a feedback result stored %d records of kind accept:\n%s", len(accepts), list)
	}
}

// Scenario: A delivered run stays delivered.
// Done when: loom review on a delivered run stores the records of a canned
// result, and the run's status, state and journal are the same as before.
// loom status prints the status, the state and every journal record, so
// its whole output must not change.
func TestReviewDeliveredRunStaysDelivered(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "two remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("report.md", "alpha one", "needs a source"))))
	before := loom(t, "status", w.run)
	reviewSucceeds(t, w.run, "report.md")

	if comments := commentLines(loom(t, "feedback", "list", w.run)); len(comments) != 2 {
		t.Errorf("the list has %d comments after the review, want 2", len(comments))
	}
	if after := loom(t, "status", w.run); after != before {
		t.Errorf("loom review changed the run:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	mustContain(t, "the status", loom(t, "status", w.run), "status    delivered")
}

// Scenario: A closed page stores nothing. The spec does not say whether
// the command then succeeds, so the test reads its output and its error
// together.
func TestReviewClosedPageStoresNothing(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("none", "")))
	before := loom(t, "feedback", "list", w.run)
	out, err := loomReview(t, w.run, "report.md")
	said := out
	if err != nil {
		said += "\n" + err.Error()
	}
	w.onlyCall(t)
	mustContain(t, "what the command said", said, "no feedback")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a closed page changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: An artifact with no page is refused. report.md lists only the
// command line. notes.md has no list, which allows the command line only.
func TestReviewArtifactWithNoPageIsRefused(t *testing.T) {
	w := newReviewWorld(t, commandMethod, posts(result("approve", "")))
	before := loom(t, "feedback", "list", w.run)
	for _, artifact := range []string{"report.md", "notes.md"} {
		got := reviewFails(t, w.run, artifact)
		if !commandWord.MatchString(got) {
			t.Errorf("the error of %s does not name the allowed method command: %s", artifact, got)
		}
	}
	w.noPageStarted(t)
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused review changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Scenario: An artifact that the run does not have is refused. plan.md is
// declared with a page, so only the missing delivery refuses it.
func TestReviewArtifactThatTheRunDoesNotHaveIsRefused(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("approve", "")))
	got := reviewFails(t, w.run, "plan.md")
	mustContain(t, "the error", got, "plan.md")
	w.noPageStarted(t)
}
