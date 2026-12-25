package view_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

func TestTheGatesThatWaitAreListedOverAllRuns(t *testing.T) {
	a := newAPI(t)
	var none struct{ Gates []view.Gate }
	a.get("/api/gates", &none)
	if none.Gates == nil || len(none.Gates) != 0 {
		t.Fatalf("with no run the list is %+v, want an empty list", none.Gates)
	}
	first := a.scored(`{"severity":"low"}`)
	second := created(t, a.store, choicePlan)
	created(t, a.store, oneStep) // ready, so it waits at no gate

	var got struct{ Gates []view.Gate }
	a.get("/api/gates", &got)
	if len(got.Gates) != 2 {
		t.Fatalf("%d gates, want 2: %+v", len(got.Gates), got.Gates)
	}
	g := got.Gates[0]
	if g.Run != first.ID || g.Workflow != "scoring" || g.Step != "look" || g.Kind != "review" || g.Opened == "" || strings.Join(g.Answers, " ") != "approve again" {
		t.Errorf("the gate that waits longest is %+v", g)
	}
	if g.Title != "Is this score right?" || g.Text != "It goes to the list once you approve it." {
		t.Errorf("the gate does not speak the words of its manifest: %q, %q", g.Title, g.Text)
	}
	if len(g.About) != 1 || g.About[0] != (view.About{Address: "loom:" + first.ID + "/score.json", Revision: 1}) {
		t.Errorf("the gate is about %+v", g.About)
	}
	g = got.Gates[1]
	if g.Run != second.ID || g.Kind != "choice" || g.Title != "choiceplan waits at plan" || g.Text != "Why is the sky blue?" || g.About == nil {
		t.Errorf("a gate with no words of its own is %+v", g)
	}
	if _, err := a.store.AnswerGate(second.ID, kernel.GateAnswer{Method: kernel.MethodViewer, Answer: "approve"}); err != nil {
		t.Fatal(err)
	}
	a.get("/api/gates", &got)
	if len(got.Gates) != 1 || got.Gates[0].Run != first.ID {
		t.Errorf("after an answer the list is %+v", got.Gates)
	}
}

func TestAnArtifactGivesItsRevisionsWithTheirAuthors(t *testing.T) {
	a := newAPI(t)
	r := a.scored(`{"severity":"low"}`)
	var got struct {
		Address, Name, Kind string
		Revisions           []view.Revision
	}
	a.get(scorePath(r), &got)
	if got.Address != "loom:"+r.ID+"/score.json" || got.Name != r.ID+"/score.json" || got.Kind != "advisory-score" || len(got.Revisions) != 1 {
		t.Fatalf("the artifact is %+v", got)
	}
	v := got.Revisions[0]
	if v.Number != 1 || v.MediaType != "application/json" || v.Created == "" || v.Size == nil || *v.Size != 18 || !strings.HasPrefix(v.Digest, "sha256:") {
		t.Errorf("the revision is %+v", v)
	}
	if v.Facts["loom.kind"] != "advisory-score" || v.Facts["loom.why"] != "The score." {
		t.Errorf("the facts are %v", v.Facts)
	}
	if v.Author.Kind != "launch" || v.Author.Name != "run/"+r.ID+"/step/score/visit/1/launch/1" || v.Author.For == nil || v.Author.For.Name != "nightly" {
		t.Errorf("the author is %+v, for %+v", v.Author, v.Author.For)
	}

	digest, _ := a.store.Artifacts.Put([]byte("mine"))
	for range 2 {
		if _, err := a.store.AddPersonRevision(kernel.Revision{Artifact: "notes", Digest: digest, MediaType: "text/plain", Why: "Mine."}); err != nil {
			t.Fatal(err)
		}
	}
	a.get("/api/artifacts/notes", &got) // a plain name works too
	if got.Address != "loom:notes" || len(got.Revisions) != 2 || got.Revisions[0].Number != 1 || got.Revisions[1].Author != kernel.LocalPerson {
		t.Errorf("the artifact of a person is %+v", got)
	}
	a.refuses(a.do("GET", "/api/artifacts/loom:none", ""), http.StatusNotFound)
	a.refuses(a.do("GET", "/api/artifacts/loom:%25zz", ""), http.StatusBadRequest)
}

func TestTheContentOfARevisionIsAnsweredByteForByte(t *testing.T) {
	a := newAPI(t)
	for _, text := range []string{"<script>one</script>", "<b>two</b>"} {
		digest, _ := a.store.Artifacts.Put([]byte(text))
		if _, err := a.store.AddPersonRevision(kernel.Revision{Artifact: "page", Digest: digest, MediaType: "text/html; charset=utf-8", Why: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	read := func(target string, header ...string) (*http.Response, string) {
		resp := a.do("GET", target, "", header...)
		raw, _ := io.ReadAll(resp.Body)
		return resp, string(raw)
	}
	resp, raw := read("/api/artifacts/loom:page/content?revision=1")
	if resp.StatusCode != 200 || raw != "<script>one</script>" || resp.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("revision 1: %d %q as %q", resp.StatusCode, raw, resp.Header.Get("Content-Type"))
	}
	// A page that a model wrote must not run in the origin of the API.
	if h := resp.Header; h.Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(h.Get("Content-Security-Policy"), "sandbox;") {
		t.Errorf("a browser may run the content: %v", h)
	}
	if _, raw := read("/api/artifacts/loom:page/content"); raw != "<b>two</b>" {
		t.Errorf("with no revision the content is %q, want the newest", raw)
	}
	if resp, raw := read("/api/artifacts/loom:page/content", "Range", "bytes=3-5"); resp.StatusCode != http.StatusPartialContent || raw != "two" {
		t.Errorf("a part: %d %q", resp.StatusCode, raw)
	}
	a.refuses(a.do("GET", "/api/artifacts/loom:page/content", "", "Range", "bytes=900-"), http.StatusRequestedRangeNotSatisfiable)
	a.refuses(a.do("GET", "/api/artifacts/loom:page/content", "", "If-Match", `"other"`), http.StatusPreconditionFailed)
	for _, n := range []string{"0", "3", "-1"} {
		a.refuses(a.do("GET", "/api/artifacts/loom:page/content?revision="+n, ""), http.StatusNotFound)
	}
	a.refuses(a.do("GET", "/api/artifacts/loom:page/content?revision=x", ""), http.StatusBadRequest)

	revs, _ := a.store.Revisions("page")
	if err := os.Remove(a.store.Artifacts.Path(revs[1].Digest)); err != nil {
		t.Fatal(err)
	}
	a.refuses(a.do("GET", "/api/artifacts/loom:page/content", ""), http.StatusNotFound)
}

func TestTheFeedbackOnAnArtifactIsListed(t *testing.T) {
	a := newAPI(t)
	r := a.scored(`{"severity":"low"}`)
	other := a.scored(`{"severity":"low"}`) // the same bytes, in another run
	revs, _ := a.store.Revisions(r.ID + "/score.json")
	give := func(run string, value string) {
		t.Helper()
		if _, err := a.store.AddFeedback([]kernel.FeedbackRow{{Run: run, Step: "score", Digest: revs[0].Digest, Kind: kernel.FeedbackComment,
			Value: []byte(value), Selector: []byte(`{"quote":"low"}`), Author: kernel.Author{Kind: kernel.AuthorPerson}}}); err != nil {
			t.Fatal(err)
		}
	}
	give(r.ID, `"first"`)
	give(other.ID, `"of the other"`)
	give(r.ID, `"second"`)
	var got struct{ Feedback []view.Feedback }
	a.get("/api/feedback?artifact=loom:"+r.ID+"/score.json", &got)
	if len(got.Feedback) != 2 || string(got.Feedback[0].Value) != `"first"` || string(got.Feedback[1].Value) != `"second"` {
		t.Fatalf("the records are %+v", got.Feedback)
	}
	f := got.Feedback[0]
	if f.ID == "" || f.Kind != "comment" || f.Author != kernel.LocalPerson || f.Created == "" || f.Target.Revision != 1 ||
		f.Target.Artifact != "loom:"+r.ID+"/score.json" || f.Target.Selector == nil || f.Target.Selector.Quote != "low" {
		t.Errorf("the record is %+v", f)
	}
	a.refuses(a.do("GET", "/api/feedback", ""), http.StatusBadRequest)
	a.refuses(a.do("GET", "/api/feedback?artifact=loom:none", ""), http.StatusNotFound)
}

func TestACallThatDoesNotExistIsRefusedInJSON(t *testing.T) {
	a := newAPI(t)
	a.refuses(a.do("GET", "/api/nothing", ""), http.StatusNotFound)
	resp := a.do("GET", "/api/gates", "", "Origin", "http://evil.example")
	a.refuses(resp, http.StatusForbidden)
}

// scorer gives one envelope for each step of workflows/advisories.
type scorer struct{ kernel.Runner }

func (scorer) Launch(_ context.Context, _ string, s kernel.Step, _ []byte, _ kernel.Folders) ([]byte, error) {
	return []byte(map[string]string{
		"match": `{"outcome": "done", "output": {"match": {}, "says": "s"}}`,
		"score": `{"outcome": "done", "output": {"score": {}, "said": []}}`,
		"file": `{"outcome": "ask", "output": {"says": "s", "asks": {"title": "t", "text": "x"}}, "artifacts": [
			{"name": "question.txt", "media_type": "text/plain", "content": "q", "why": "t"},
			{"name": "score.json", "media_type": "application/json", "content": "{\"severity\": \"low\", \"package\": \"p\", \"advisory\": \"a\", \"affects\": \"s\", \"why\": \"w\"}", "why": "t", "memory": "score"}]}`,
	}[s.ID]), nil
}

// Scenario: Which revision counts
// Scenario: Nothing counts yet
// Scenario: The journal of a run cannot be read
func TestAnArtifactSaysWhichRevisionCounts(t *testing.T) {
	// Fails when: a program cannot tell a draft from what later runs read, or a broken journal hides the revisions
	path := filepath.Join(t.TempDir(), "loom.db")
	store, err := kernel.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a := api{t, store, view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()}
	wf, err := kernel.LoadWorkflow(filepath.Join(repoWorkflows, "advisories"))
	if err != nil {
		t.Fatal(err)
	}
	k := kernel.Kernel{Store: store, Runner: scorer{}, Artifacts: store.Artifacts}
	serve := func(r kernel.Run) {
		t.Helper()
		if err := store.CreateRun(r); err != nil {
			t.Fatal(err)
		}
		if err := k.Serve(t.Context(), 0, true); err != nil {
			t.Fatal(err)
		}
	}
	counts := func(when, address, want string, revisions int) {
		t.Helper()
		var got struct {
			Counts    json.RawMessage
			Revisions []view.Revision
		}
		a.get(pathOf(address), &got)
		if string(got.Counts) != want || len(got.Revisions) != revisions {
			t.Errorf("%s: %q counts of %d revisions, want %q of %d", when, string(got.Counts), len(got.Revisions), want, revisions)
		}
	}

	first := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "{}"}`))
	first.Memory = map[string]kernel.BoundMemory{"score": {Artifact: "score-1"}}
	serve(first)
	counts("the draft waits", "loom:score-1", "null", 1)
	counts("an artifact of a run", "loom:"+first.ID+"/question.txt", "", 1)
	if _, err := store.Abandon(first.ID, kernel.ByCLI, ""); err != nil {
		t.Fatal(err)
	}
	next, err := store.GoOnFrom(kernel.GoOn{Run: first.ID, Step: "check"}, wf)
	if err != nil {
		t.Fatal(err)
	}
	serve(next)
	if _, err := store.AnswerGate(next.ID, kernel.GateAnswer{Method: kernel.MethodCommand, Answer: "approve"}); err != nil {
		t.Fatal(err)
	}
	counts("a person approved it", "loom:score-1", "1", 1)
	second := kernel.NewRun(kernel.NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "{}"}`))
	second.Memory = map[string]kernel.BoundMemory{"score": {Artifact: "score-1", Revision: 1}}
	serve(second)
	counts("a newer draft waits", "loom:score-1", "1", 2)

	spoiledStepEnd(t, path, first.ID, 1, `{`)
	counts("the journal cannot be read", "loom:score-1", "", 2)
}
