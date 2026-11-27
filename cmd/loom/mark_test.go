package main

import (
	"strings"
	"testing"
)

// The tests of the mark (design.md, A18) run the commands through
// run(ctx, args, out) on a real SQLite file, with the fake page of
// fakepage_test.go. The page shows reportText, which holds "gamma three"
// and "alpha one" once, and "omega nine" not at all.

// hasMark reports whether a line of loom feedback list shows the mark of a
// quote that the kernel did not find: the mark, and its reason.
func hasMark(line string) bool {
	return strings.Contains(line, "failed") && strings.Contains(line, "not in the artifact")
}

// noMark fails the test when a line of loom feedback list shows a mark.
func noMark(t *testing.T, what, line string) {
	t.Helper()
	if strings.Contains(line, "failed") || strings.Contains(line, "not in the artifact") {
		t.Errorf("%s shows a mark: %s", what, line)
	}
}

// Scenario: A page result with one quote that is not found saves every record.
// Done when: a canned page result with one quote that is not in the
// artifact saves every record, and loom feedback list shows that one with
// its mark.
func TestOpenPageResultWithOneQuoteThatIsNotFoundSavesEveryRecord(t *testing.T) {
	w := newPageWorld(t, pageMethods, posts(result("feedback", "three remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("report.md", "omega nine", "this passage is gone"),
		pageComment("report.md", "alpha one", "needs a source"))))
	openSucceeds(t, w.run)

	list := loom(t, "feedback", "list", w.run)
	comments := commentLines(list)
	if len(comments) != 3 {
		t.Fatalf("the list has %d comments, want 3:\n%s", len(comments), list)
	}
	mustContain(t, "the first comment", comments[0], "gamma three", "too thin")
	mustContain(t, "the second comment", comments[1], "omega nine", "this passage is gone")
	mustContain(t, "the third comment", comments[2], "alpha one", "needs a source")
	noMark(t, "the first comment", comments[0])
	if !hasMark(comments[1]) {
		t.Errorf("the second comment shows no mark that its quote is not in the artifact: %s", comments[1])
	}
	noMark(t, "the third comment", comments[2])
	w.noLongerWaits(t)
}

// Scenario: A marked comment is listed with its mark.
func TestFeedbackListShowsAMarkedCommentWithItsMark(t *testing.T) {
	w := newPageWorld(t, pageMethods, posts(result("feedback", "one remark",
		pageComment("report.md", "omega nine", "this passage is gone"))))
	openSucceeds(t, w.run)

	list := loom(t, "feedback", "list", w.run)
	comments := commentLines(list)
	if len(comments) != 1 {
		t.Fatalf("the list has %d comments, want 1:\n%s", len(comments), list)
	}
	mustContain(t, "the comment", comments[0], "report.md", "omega nine", "this passage is gone")
	if !hasMark(comments[0]) {
		t.Errorf("the comment shows no mark that its quote is not in the artifact: %s", comments[0])
	}
}

// Scenario: A record with no mark is listed as before. One comment comes
// from the page and one from the command line, each on a quote that is in
// the artifact once.
func TestFeedbackListShowsACommentWithNoMarkAsBefore(t *testing.T) {
	w := newPageWorld(t, pageMethods, posts(result("feedback", "one remark",
		pageComment("report.md", "gamma three", "too thin"))))
	openSucceeds(t, w.run)
	loom(t, "feedback", "comment", w.run, "report.md", "--quote", "alpha one", "needs a source")

	list := loom(t, "feedback", "list", w.run)
	comments := commentLines(list)
	if len(comments) != 2 {
		t.Fatalf("the list has %d comments, want 2:\n%s", len(comments), list)
	}
	mustContain(t, "the comment of the page", comments[0], "gamma three", "too thin")
	mustContain(t, "the comment of the command line", comments[1], "alpha one", "needs a source")
	noMark(t, "the comment of the page", comments[0])
	noMark(t, "the comment of the command line", comments[1])
}

// Scenario: A file cannot set the mark. The file holds a valid accept
// first, so a partial import would show in the list. The quote of the
// marked record is in the report once, so only the mark refuses it.
func TestFeedbackImportOfARecordWithTheMarkIsRefused(t *testing.T) {
	w := newFeedbackWorld(t)
	before := loom(t, "feedback", "list", w.run)
	file := writeFile(t, `{"records": [
		{"target": {"artifact": "report.md"}, "kind": "accept", `+personAuthor+`},
		{"target": {"artifact": "report.md", "selector": {"quote": "gamma three"}}, "kind": "comment",
		 "value": "x", "failed": "quote \"gamma three\" is not in the artifact", `+personAuthor+`}
	]}`)
	got := loomFails(t, "feedback", "import", w.run, file)
	mustContain(t, "the error", got, "only the kernel")
	if after := loom(t, "feedback", "list", w.run); after != before {
		t.Errorf("a refused import changed the list:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
