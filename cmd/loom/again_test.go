package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The tests of the second review (design.md, A16, A20 and A21) run the
// commands through run(ctx, args, out) on a real SQLite file, with the fake
// page of fakepage_test.go. reportText holds "gamma three" and "alpha one"
// once, and "omega nine" and "zeta eight" not at all, so a page comment on
// either of the last two is kept and marked.

// handedRecord is one record of the file of --comments, {"records": [...]}
// (A16): a stored record in the record format, with its id.
type handedRecord struct {
	ID     string `json:"id"`
	Target struct {
		Artifact string `json:"artifact"`
		Selector *struct {
			Quote string `json:"quote"`
		} `json:"selector"`
	} `json:"target"`
	Value json.RawMessage `json:"value"`
}

// handed returns the records that the kernel handed a page as the file of
// --comments. A call with no --comments was handed none.
func handed(t *testing.T, call pageCall) []handedRecord {
	t.Helper()
	if call.Comments == "" {
		return nil
	}
	var file struct {
		Records *[]handedRecord `json:"records"`
	}
	if err := json.Unmarshal([]byte(call.CommentsContent), &file); err != nil {
		t.Fatalf("the file of --comments (%s) is not JSON: %v\n%s", call.Comments, err, call.CommentsContent)
	}
	if file.Records == nil {
		t.Fatalf("the file of --comments (%s) holds no list records:\n%s", call.Comments, call.CommentsContent)
	}
	return *file.Records
}

// mustBeHanded fails the test unless a record is the stored comment id,
// with its quote and its text.
func mustBeHanded(t *testing.T, got handedRecord, id, quote, text string) {
	t.Helper()
	if got.ID != id {
		t.Errorf("the handed record has the id %q, want %s", got.ID, id)
	}
	if got.Target.Selector == nil || got.Target.Selector.Quote != quote {
		t.Errorf("the handed record %s has the selector %+v, want the quote %q", id, got.Target.Selector, quote)
	}
	var value string
	if err := json.Unmarshal(got.Value, &value); err != nil || value != text {
		t.Errorf("the handed record %s has the value %s, want %q", id, got.Value, text)
	}
}

// nthCall returns call n of the fake page, counted from 1.
func (w pageWorld) nthCall(t *testing.T, n int) pageCall {
	t.Helper()
	calls := w.calls(t)
	if len(calls) != n {
		t.Fatalf("the fake page was started %d times, want %d: %+v", len(calls), n, calls)
	}
	return calls[n-1]
}

// nextPosts sets the posts that the fake page sends the next time a
// command starts it. The page reads page.json when it starts.
func (w pageWorld) nextPosts(t *testing.T, posts string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(w.page, "page.json"), []byte(`{"posts": `+posts+`}`), 0o644); err != nil {
		t.Fatal(err)
	}
}

// markedID returns the id of the one comment in the run's list that holds
// the quote and the mark.
func markedID(t *testing.T, list, quote string) string {
	t.Helper()
	var ids []string
	for _, l := range commentLines(list) {
		if strings.Contains(l, quote) && hasMark(l) {
			ids = append(ids, strings.Fields(l)[0])
		}
	}
	if len(ids) != 1 {
		t.Fatalf("the list has %d marked comments on %q, want 1:\n%s", len(ids), quote, list)
	}
	return ids[0]
}

// repairComment is a record of kind comment that a page hands in, which
// names an earlier record in repeats.
func repairComment(artifact, quote, text, repeats string) string {
	return `{"target": {"artifact": "` + artifact + `", "selector": {"quote": "` + quote + `"}},
		"kind": "comment", "value": ` + jsonString(text) + `, "repeats": "` + repeats + `", ` + personAuthor + `}`
}

// deliveredWorld is newReviewWorld on a topology of its own.
func deliveredWorld(t *testing.T, topology, posts string) pageWorld {
	t.Helper()
	w := servedPageWorld(t, topology, posts)
	loom(t, "answer", w.run, "approve")
	loom(t, "serve", "--drain")
	if statusOf(t, w.run) != "delivered" {
		t.Fatalf("the run is not delivered:\n%s", loom(t, "status", w.run))
	}
	return w
}

// Scenario: The command names each marked comment (loom review).
func TestReviewNamesEachMarkedComment(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "two remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("report.md", "omega nine", "this passage is gone"))))
	got := reviewSucceeds(t, w.run, "report.md")

	id := markedID(t, loom(t, "feedback", "list", w.run), "omega nine")
	mustContain(t, "the output", got, id, "omega nine", "not in the artifact", "loom review "+w.run+" report.md")
}

// Scenario: The command names each marked comment (loom open). The gate
// no longer waits after the answer, so the spec does not say which command
// reviews again: loom review on the artifact or loom open on the run.
func TestOpenNamesEachMarkedComment(t *testing.T) {
	w := newPageWorld(t, pageMethods, posts(result("feedback", "one remark",
		pageComment("report.md", "omega nine", "this passage is gone"))))
	got := openSucceeds(t, w.run)

	id := markedID(t, loom(t, "feedback", "list", w.run), "omega nine")
	mustContain(t, "the output", got, id, "omega nine", "not in the artifact")
	again := regexp.MustCompile(`loom (review ` + regexp.QuoteMeta(w.run) + ` report\.md|open ` + regexp.QuoteMeta(w.run) + `)`)
	if !again.MatchString(got) {
		t.Errorf("the output names no command to review again (loom review %s report.md or loom open %s):\n%s", w.run, w.run, got)
	}
}

// Scenario: The next page is handed the marked comments.
// Done when: a fake page gets the marked comments of the run as a file.
func TestReviewHandsTheNextPageTheMarkedComments(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "two remarks",
		pageComment("report.md", "gamma three", "too thin"),
		pageComment("report.md", "omega nine", "this passage is gone"))))
	reviewSucceeds(t, w.run, "report.md")
	id := markedID(t, loom(t, "feedback", "list", w.run), "omega nine")

	w.nextPosts(t, posts(result("none", "")))
	loomReview(t, w.run, "report.md")
	got := handed(t, w.nthCall(t, 2))
	if len(got) != 1 {
		t.Fatalf("the page was handed %d comments, want the marked one, %s: %+v", len(got), id, got)
	}
	mustBeHanded(t, got[0], id, "omega nine", "this passage is gone")
}

// Requirement: A person is asked to review again. The page of a gate is a
// next page too: a page that loom open starts for report.md is handed the
// marked comment that loom review stored on report.md.
func TestOpenHandsThePageTheMarkedComments(t *testing.T) {
	topology := strings.Replace(pageTopology(pageMethods),
		`"report.md": {}`, `"report.md": {"methods": [`+artifactPageFor("./modules/fakepage")+`]}`, 1)
	w := servedPageWorld(t, topology, posts(result("feedback", "one remark",
		pageComment("report.md", "omega nine", "this passage is gone"))))
	w.stillWaits(t)
	reviewSucceeds(t, w.run, "report.md")
	id := markedID(t, loom(t, "feedback", "list", w.run), "omega nine")

	w.nextPosts(t, posts(result("none", "")))
	loomOpen(t, w.run)
	got := handed(t, w.nthCall(t, 2))
	if len(got) != 1 {
		t.Fatalf("the page of the gate was handed %d comments, want the marked one, %s: %+v", len(got), id, got)
	}
	mustBeHanded(t, got[0], id, "omega nine", "this passage is gone")
}

// Requirement: A person is asked to review again. A page is handed the
// marked comments of the same artifact name only: the marked comment on
// notes.md is not handed to the page of report.md.
func TestReviewHandsOnlyTheMarkedCommentsOfTheSameArtifact(t *testing.T) {
	topology := strings.Replace(reviewTopology(reviewMethods),
		`"notes.md": {}`, `"notes.md": {"methods": [`+artifactPageFor("./modules/fakepage")+`]}`, 1)
	w := deliveredWorld(t, topology, posts(result("feedback", "one remark",
		pageComment("notes.md", "omega nine", "gone from the notes"))))
	reviewSucceeds(t, w.run, "notes.md")
	w.nextPosts(t, posts(result("feedback", "one remark",
		pageComment("report.md", "zeta eight", "gone from the report"))))
	reviewSucceeds(t, w.run, "report.md")
	id := markedID(t, loom(t, "feedback", "list", w.run), "zeta eight")

	w.nextPosts(t, posts(result("none", "")))
	loomReview(t, w.run, "report.md")
	got := handed(t, w.nthCall(t, 3))
	if len(got) != 1 {
		t.Fatalf("the page of report.md was handed %d comments, want only %s on report.md: %+v", len(got), id, got)
	}
	mustBeHanded(t, got[0], id, "zeta eight", "gone from the report")
}

// Scenario: A repaired comment names the first one.
// Done when: a repaired record names the first one in repeats.
func TestReviewRepairedCommentNamesTheFirstOne(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "one remark",
		pageComment("report.md", "omega nine", "this passage is gone"))))
	reviewSucceeds(t, w.run, "report.md")
	first := markedID(t, loom(t, "feedback", "list", w.run), "omega nine")

	w.nextPosts(t, posts(result("feedback", "one remark",
		repairComment("report.md", "gamma three", "this passage is gone", first))))
	reviewSucceeds(t, w.run, "report.md")

	list := loom(t, "feedback", "list", w.run)
	comments := commentLines(list)
	if len(comments) != 2 {
		t.Fatalf("the list has %d comments, want the first and the repaired one:\n%s", len(comments), list)
	}
	mustContain(t, "the first comment", comments[0], first, "omega nine")
	if !hasMark(comments[0]) {
		t.Errorf("the first comment lost its mark: %s", comments[0])
	}
	mustContain(t, "the repaired comment", comments[1], "gamma three", "repeats="+first)
	noMark(t, "the repaired comment", comments[1])
}

// Scenario: A repaired comment is not handed over again. Two comments are
// marked, and only the first is repaired, so the third page is handed the
// second one only.
func TestReviewRepairedCommentIsNotHandedAgain(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "two remarks",
		pageComment("report.md", "omega nine", "this passage is gone"),
		pageComment("report.md", "zeta eight", "this one too"))))
	reviewSucceeds(t, w.run, "report.md")
	list := loom(t, "feedback", "list", w.run)
	repaired, left := markedID(t, list, "omega nine"), markedID(t, list, "zeta eight")

	w.nextPosts(t, posts(result("feedback", "one remark",
		repairComment("report.md", "gamma three", "this passage is gone", repaired))))
	reviewSucceeds(t, w.run, "report.md")
	w.nextPosts(t, posts(result("none", "")))
	loomReview(t, w.run, "report.md")

	got := handed(t, w.nthCall(t, 3))
	if len(got) != 1 {
		t.Fatalf("the third page was handed %d comments, want only %s, which no record repeats: %+v", len(got), left, got)
	}
	mustBeHanded(t, got[0], left, "zeta eight", "this one too")
}

// Scenario: A page with no marked comment is handed none. The run holds a
// comment on report.md with no mark. A page that is handed none gets no
// --comments, or a file with an empty list.
func TestReviewPageWithNoMarkedCommentIsHandedNone(t *testing.T) {
	w := newReviewWorld(t, reviewMethods, posts(result("feedback", "one remark",
		pageComment("report.md", "gamma three", "too thin"))))
	reviewSucceeds(t, w.run, "report.md")

	w.nextPosts(t, posts(result("none", "")))
	loomReview(t, w.run, "report.md")
	if got := handed(t, w.nthCall(t, 2)); len(got) != 0 {
		t.Errorf("the page was handed %d comments, want none: %+v", len(got), got)
	}
}
