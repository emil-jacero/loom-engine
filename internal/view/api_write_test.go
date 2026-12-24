package view_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

const asJSON = "application/json"

func TestAProgramWritesRevisionsOfAnArtifact(t *testing.T) {
	a := newAPI(t)
	type answer struct {
		Address  string
		Revision view.Revision
	}
	var got answer
	a.want(a.do("POST", "/api/artifacts/loom:weekly", "<b>1</b>", "Content-Type", "text/html; charset=utf-8"), 201, &got)
	v := got.Revision
	if got.Address != "loom:weekly" || v.Number != 1 || v.Author != kernel.LocalPerson || v.MediaType != "text/html; charset=utf-8" ||
		*v.Size != 8 || v.Facts["loom.maker"] != "person" || v.Facts["loom.why"] == "" {
		t.Errorf("the first revision is %+v", got)
	}
	var second answer
	a.want(a.do("POST", "/api/artifacts/weekly?why="+url.QueryEscape("The numbers of Monday."), "2", "Content-Type", "text/plain",
		"Loom-Author", `{"kind":"program","name":"importer","for":{"kind":"person","name":"local"}}`), 201, &second)
	v = second.Revision
	if v.Number != 2 || v.Author.Kind != "program" || v.Author.Name != "importer" || v.Author.For == nil || v.Facts["loom.maker"] != "program" || v.Facts["loom.why"] != "The numbers of Monday." {
		t.Errorf("the revision of a program is %+v", v)
	}
	// It is there for the next one who asks, and a run can read it.
	var all struct{ Revisions []view.Revision }
	a.get("/api/artifacts/loom:weekly", &all)
	if len(all.Revisions) != 2 || all.Revisions[1].Author.Name != "importer" {
		t.Errorf("read back: %+v", all.Revisions)
	}
	if newest, ok, err := a.store.NewestThatCounts("weekly"); err != nil || !ok || newest.Number != 2 {
		t.Errorf("a memory would bind %+v, %v, %v; want what the program wrote", newest, ok, err)
	}
}

func TestARevisionThatIsNotWellFormedIsRefused(t *testing.T) {
	a := newAPI(t)
	r := a.scored(`{"severity":"low"}`)
	for name, c := range map[string]struct {
		target, body, mediaType, author string
		status                          int
	}{
		"no media type":              {"/api/artifacts/x", "a", "", "", 400},
		"no content":                 {"/api/artifacts/x", "", "text/plain", "", 400},
		"a name with a space":        {"/api/artifacts/loom:a%2520b", "a", "text/plain", "", 400},
		"a name with a slash":        {"/api/artifacts/loom:a%2Fb", "a", "text/plain", "", 400},
		"a number":                   {"/api/artifacts/loom:x@3", "a", "text/plain", "", 400},
		"the artifact of a run":      {scorePath(r), "{}", asJSON, "", 409},
		"a kind with a bad name":     {"/api/artifacts/x?kind=A+B", "{}", asJSON, "", 400},
		"a value outside its field":  {"/api/artifacts/x?kind=advisory-score", `{"severity":"awful"}`, asJSON, "", 400},
		"no JSON for a kind":         {"/api/artifacts/x?kind=advisory-score", "text", "text/plain", "", 400},
		"an author that is a launch": {"/api/artifacts/x", "a", "text/plain", `{"kind":"launch","name":"run/r-1/step/a"}`, 400},
		"an author with no name":     {"/api/artifacts/x", "a", "text/plain", `{"kind":"program"}`, 400},
		"an author that is no JSON":  {"/api/artifacts/x", "a", "text/plain", `importer`, 400},
	} {
		header := []string{}
		if c.mediaType != "" {
			header = append(header, "Content-Type", c.mediaType)
		}
		if c.author != "" {
			header = append(header, "Loom-Author", c.author)
		}
		t.Run(name, func(t *testing.T) {
			b := a
			b.t = t
			t.Log(b.refuses(b.do("POST", c.target, c.body, header...), c.status))
		})
	}
	if revs, _ := a.store.Revisions("x"); len(revs) != 0 {
		t.Errorf("a refused write left %+v", revs)
	}
}

func TestTheKindOfAnArtifactStays(t *testing.T) {
	a := newAPI(t)
	a.scored(`{"severity":"low"}`) // a run that declares the fields of the kind
	a.want(a.do("POST", "/api/artifacts/mine?kind=advisory-score", `{"severity":"critical","cvss":9.8}`, "Content-Type", asJSON), 201, nil)
	a.want(a.do("POST", "/api/artifacts/mine", `{"severity":"important"}`, "Content-Type", asJSON), 201, nil)
	a.refuses(a.do("POST", "/api/artifacts/mine?kind=report", `{}`, "Content-Type", asJSON), 409)
	revs, _ := a.store.Revisions("mine")
	if len(revs) != 2 || revs[1].Kind != "advisory-score" {
		t.Fatalf("the revisions are %+v", revs)
	}
	values, _ := a.store.FieldValues("mine", 2)
	if len(values) != 1 || values[0].Value != "important" || *values[0].Rank != 2 {
		t.Errorf("the values of the second revision are %+v", values)
	}
}

func record(address string, revision int, more string) string {
	return fmt.Sprintf(`{"target":{"artifact":%q,"revision":%d%s}`, address, revision, more)
}

func TestAPersonGivesFeedbackOverTheAPI(t *testing.T) {
	a := newAPI(t)
	r := a.scored(`{"severity":"low","cvss":3.1}`)
	address := "loom:" + r.ID + "/score.json"
	give := func(body string) view.Feedback {
		t.Helper()
		var f view.Feedback
		a.want(a.do("POST", "/api/feedback", body, "Content-Type", asJSON), 201, &f)
		return f
	}
	c := give(record(address, 1, `},"kind":"comment","value":"Is <this> right?","author":{"kind":"program","name":"x"}`))
	if c.ID == "" || string(c.Value) != `"Is \u003cthis\u003e right?"` && string(c.Value) != `"Is <this> right?"` || c.Author != kernel.LocalPerson || c.Created == "" {
		t.Errorf("the comment is %+v", c)
	}
	f := give(record(address, 1, `,"selector":{"field":"severity"}},"kind":"correction","value":"important","reason":"It is on the edge."`))
	if f.Target.Revision != 1 || f.Target.Artifact != address || f.Target.Selector == nil || f.Target.Selector.Field != "severity" || f.Reason == "" {
		t.Errorf("the correction is %+v", f)
	}
	give(record(address, 1, `,"selector":{"field":"cvss"}},"kind":"correction","value":"7.5","reason":"x"`))
	give(record(address, 1, `,"selector":{"quote":"low"}},"kind":"comment","value":"here"`))
	var all struct{ Feedback []view.Feedback }
	a.get("/api/feedback?artifact="+address, &all)
	if len(all.Feedback) != 4 || all.Feedback[1].ID != f.ID {
		t.Errorf("the records are %+v", all.Feedback)
	}
	// It is a record of the run, as one of loom feedback, so that a workflow
	// that learns from the run reads it.
	if rows, _ := a.store.Feedback(r.ID); len(rows) != 4 || rows[1].Step != "score" {
		t.Errorf("the records of the run are %+v", rows)
	}
	revs, _ := a.store.Revisions(r.ID + "/score.json")
	if len(revs) != 1 {
		t.Error("a correction changed the artifact")
	}
}

func TestFeedbackThatIsNotWellFormedIsRefused(t *testing.T) {
	a := newAPI(t)
	r := a.scored(`{"severity":"low"}`)
	address := "loom:" + r.ID + "/score.json"
	severity := `,"selector":{"field":"severity"}}`
	for name, c := range map[string]struct {
		body   string
		status int
	}{
		"no words":                    {record(address, 1, `},"kind":"comment","value":" "`), 400},
		"no value":                    {record(address, 1, `},"kind":"comment"`), 400},
		"no revision":                 {record(address, 0, `},"kind":"comment","value":"x"`), 400},
		"an unknown revision":         {record(address, 9, `},"kind":"comment","value":"x"`), 404},
		"an unknown artifact":         {record("loom:none", 1, `},"kind":"comment","value":"x"`), 404},
		"another kind":                {record(address, 1, `},"kind":"rating","value":"up"`), 400},
		"a correction with no reason": {record(address, 1, severity+`,"kind":"correction","value":"low"`), 400},
		"a correction of nothing":     {record(address, 1, `},"kind":"correction","value":"low","reason":"x"`), 400},
		"an undeclared value":         {record(address, 1, severity+`,"kind":"correction","value":"awful","reason":"x"`), 400},
		"an undeclared field":         {record(address, 1, `,"selector":{"field":"color"}},"kind":"correction","value":"low","reason":"x"`), 400},
		"a number that is none":       {record(address, 1, `,"selector":{"field":"cvss"}},"kind":"correction","value":"high","reason":"x"`), 400},
		"a quote that is not there":   {record(address, 1, `,"selector":{"quote":"zzz"}},"kind":"comment","value":"x"`), 400},
		"no JSON":                     {"x", 400},
		"null":                        {"null", 400},
	} {
		t.Run(name, func(t *testing.T) {
			b := a
			b.t = t
			t.Log(b.refuses(b.do("POST", "/api/feedback", c.body, "Content-Type", asJSON), c.status))
		})
	}
	a.refuses(a.do("POST", "/api/feedback", `{}`, "Content-Type", "text/plain"), 400)
	if rows, _ := a.store.FeedbackOn(r.ID + "/score.json"); len(rows) != 0 {
		t.Errorf("a refused record was stored: %+v", rows)
	}
}

// starter is a viewer whose Start creates a run of the workflow scoring, with
// what the request says, as cmd/loom does.
func starter(t *testing.T, addr, token string) (api, http.Handler) {
	store := emptyStore(t)
	h := view.Server{Store: store, Workflows: t.TempDir(), Addr: addr, Token: token, Start: startOver(t, store)}.Handler()
	return api{t, store, h}, h
}

// Each call that changes something is refused with a wrong host, a wrong
// origin, or no token where one is needed, and then changes nothing.
func TestEachCallThatWritesIsGuarded(t *testing.T) {
	calls := []struct{ target, body string }{
		{"/api/runs", `{"workflow":"scoring","key":"k"}`},
		{"/api/artifacts/x", `{}`},
		{"/api/feedback", `{"target":{"artifact":"loom:kept","revision":1},"kind":"comment","value":"x"}`},
	}
	for _, c := range calls {
		for name, g := range map[string]struct {
			addr, token   string
			host          string
			header, value string
			status        int
		}{
			"wrong host":     {loopbackAddr, "", "evil.example", "", "", 403},
			"wrong origin":   {loopbackAddr, "", loopbackAddr, "Origin", "http://evil.example", 403},
			"no token":       {otherAddr, theToken, otherAddr, "", "", 401},
			"a wrong token":  {otherAddr, theToken, otherAddr, "Authorization", "Bearer nope", 401},
			"the right ones": {otherAddr, theToken, otherAddr, "Authorization", "Bearer " + theToken, 201},
		} {
			t.Run(c.target+" "+name, func(t *testing.T) {
				a, h := starter(t, g.addr, g.token)
				digest, _ := a.store.Artifacts.Put([]byte("kept"))
				if _, err := a.store.AddPersonRevision(kernel.Revision{Artifact: "kept", Digest: digest, MediaType: "text/plain", Why: "x"}); err != nil {
					t.Fatal(err)
				}
				before, _ := a.store.LastEntry()
				r := httptest.NewRequest("POST", c.target, strings.NewReader(c.body))
				r.Host = g.host
				r.Header.Set("Content-Type", asJSON)
				if g.header != "" {
					r.Header.Set(g.header, g.value)
				}
				resp := serve(h, r)
				if g.status == 201 {
					a.want(resp, 201, nil)
					return
				}
				a.refuses(resp, g.status)
				if after, _ := a.store.LastEntry(); after != before {
					t.Errorf("a refused call wrote %d entries", after-before)
				}
			})
		}
	}
}

func TestASecondStartWithTheSameKeyGivesTheFirstRun(t *testing.T) {
	a, _ := starter(t, loopbackAddr, "")
	start := func(body string, status int) view.RunRow {
		t.Helper()
		var row view.RunRow
		a.want(a.do("POST", "/api/runs", body, "Content-Type", asJSON), status, &row)
		return row
	}
	body := `{"workflow":"scoring","inputs":{"question":"curl"},"key":"nightly/2026-12-23","started_by":{"kind":"automation","name":"nightly@3","for":{"kind":"person","name":"local"}}}`
	first := start(body, 201)
	if first.ID == "" || first.Status != "ready" || first.State != "score" || first.StartedBy.Kind != "automation" || first.StartedBy.Name != "nightly@3" || first.StartedBy.For == nil {
		t.Fatalf("the run is %+v", first)
	}
	if again := start(body, 200); again.ID != first.ID {
		t.Errorf("the second start gives the run %s, want %s", again.ID, first.ID)
	}
	// The key alone decides, also when the workflow is gone by then.
	if again := start(`{"workflow":"gone","key":"nightly/2026-12-23"}`, 200); again.ID != first.ID {
		t.Errorf("another start with the key gives %s", again.ID)
	}
	other := start(`{"workflow":"scoring","question":"zlib","key":"nightly/2026-12-24"}`, 201)
	noKey := start(`{"workflow":"scoring","question":"zlib"}`, 201)
	start(`{"workflow":"scoring","question":"zlib"}`, 201) // with no key each start is a new run
	if noKey.StartedBy != kernel.LocalPerson {
		t.Errorf("a start that names no one is of %+v", noKey.StartedBy)
	}
	var rows []view.RunRow
	a.get("/api/runs", &rows)
	if len(rows) != 4 || rows[3].ID != first.ID || rows[3].StartedBy.Name != "nightly@3" || rows[2].ID != other.ID || rows[2].StartedBy != kernel.LocalPerson {
		t.Errorf("the runs are %+v", rows)
	}
	var doc view.Doc
	a.get("/api/runs/"+first.ID, &doc)
	if doc.Run.StartedBy.Name != "nightly@3" || doc.Run.Input.Question != "curl" {
		t.Errorf("the run says %+v", doc.Run)
	}
}

func TestStartsWithOneKeyAtTheSameTimeStartOneRun(t *testing.T) {
	a, _ := starter(t, loopbackAddr, "")
	const n = 20
	ids := make(chan string, n)
	created := make(chan bool, n)
	for range n {
		go func() {
			resp := a.do("POST", "/api/runs", `{"workflow":"scoring","key":"one"}`, "Content-Type", asJSON)
			var row view.RunRow
			json.NewDecoder(resp.Body).Decode(&row) //nolint:errcheck // an empty id fails the test
			created <- resp.StatusCode == 201
			ids <- row.ID
		}()
	}
	seen, first := map[string]bool{}, 0
	for range n {
		seen[<-ids] = true
		if <-created {
			first++
		}
	}
	runs, _ := a.store.List()
	if len(runs) != 1 || len(seen) != 1 || first != 1 || seen[""] {
		t.Errorf("%d runs, answers %v, %d of them said that they created it", len(runs), seen, first)
	}
}

func TestAStartThatIsNotWellFormedIsRefusedAndKeepsNoKey(t *testing.T) {
	a, _ := starter(t, loopbackAddr, "")
	for _, body := range []string{
		`{"workflow":"gone","key":"k"}`,
		`{"workflow":"scoring","key":"k","inputs":{"color":"red"}}`,
		`{"workflow":"scoring","key":"k","question":"a","inputs":{"question":"b"}}`,
		`{"workflow":"scoring","key":"k","started_by":{"kind":"launch","name":"run/r-1"}}`,
		`{"workflow":"scoring","key":"k","started_by":{"kind":"program","name":""}}`,
		`{"workflow":"scoring","key":"k","started_by":{"kind":"program","name":"a","for":{"kind":"person","name":"local","for":{"kind":"person","name":"b"}}}}`,
		`{"workflow":"scoring","key":"` + strings.Repeat("k", 201) + `"}`,
		`{"workflow":"scoring","keys":"k"}`,
	} {
		t.Log(a.refuses(a.do("POST", "/api/runs", body, "Content-Type", asJSON), 400))
	}
	if runs, _ := a.store.List(); len(runs) != 0 {
		t.Fatalf("a refused start left %d runs", len(runs))
	}
	a.want(a.do("POST", "/api/runs", `{"workflow":"scoring","key":"k"}`, "Content-Type", asJSON), 201, nil)
}

func TestAKnownKeyGivesItsRunWhateverTheStartAsksFor(t *testing.T) {
	a, _ := starter(t, loopbackAddr, "")
	a.want(a.do("POST", "/api/runs", `{"workflow":"scoring","key":"k"}`, "Content-Type", asJSON), 201, nil)
	for _, body := range []string{
		`{"workflow":"../elsewhere","key":"k"}`,
		`{"workflow":"scoring","key":"k","inputs":{"color":"red"}}`,
		`{"workflow":"scoring","key":"k","started_by":{"kind":"launch","name":"x"}}`,
	} {
		a.want(a.do("POST", "/api/runs", body, "Content-Type", asJSON), 200, nil)
	}
	if runs, _ := a.store.List(); len(runs) != 1 {
		t.Errorf("the store holds %d runs", len(runs))
	}
}

func TestTheKindStaysAlsoAfterARevisionWithNone(t *testing.T) {
	a := newAPI(t)
	a.want(a.do("POST", "/api/artifacts/mine", "x", "Content-Type", "text/plain"), 201, nil)
	a.want(a.do("POST", "/api/artifacts/mine?kind=note", "y", "Content-Type", "text/plain"), 201, nil)
	digest, err := a.store.Artifacts.Put([]byte("z"))
	if err != nil {
		t.Fatal(err)
	}
	// As loom artifact add writes it.
	v, err := a.store.AddPersonRevision(kernel.Revision{Artifact: "mine", Digest: digest, MediaType: "text/plain", Why: "z"})
	if err != nil || v.Kind != "note" {
		t.Errorf("the added revision is %+v, %v", v, err)
	}
	a.refuses(a.do("POST", "/api/artifacts/mine?kind=report", "w", "Content-Type", "text/plain"), 409)
}

func TestFeedbackKeepsToTheMethodsThatTheWorkflowLists(t *testing.T) {
	// ADR 0009, point 6: the workflow declares how a person gives feedback.
	a := newAPI(t)
	const both = `{"methods": [{"kind": "command"}, {"kind": "viewer"}]}`
	for methods, status := range map[string]int{
		both:                                 201,
		`{"methods": [{"kind": "command"}]}`: 400,
		`{}`:                                 400, // No list allows the command line only.
	} {
		listed := strings.Replace(scoring, both, methods, 1)
		r := a.scoredBy(listed, `{"severity":"low"}`)
		a.want(a.do("POST", "/api/feedback", record("loom:"+r.ID+"/score.json", 1, `},"kind":"comment","value":"x"`), "Content-Type", asJSON), status, nil)
		if rows, _ := a.store.Feedback(r.ID); (len(rows) == 1) != (status == 201) {
			t.Errorf("%s: the run has %d records", methods, len(rows))
		}
	}
}

func TestAnAnswerThatNamesItsGateNeverLandsOnAnother(t *testing.T) {
	h, a, run := answerOnLoopback(t)
	gates := httptest.NewRequest("GET", "/api/gates", nil)
	gates.Host = loopbackAddr
	_, raw := answer(serve(h, gates))
	var waiting struct{ Gates []struct{ Opened string } }
	if err := json.Unmarshal([]byte(raw), &waiting); err != nil || len(waiting.Gates) != 1 {
		t.Fatalf("the gates that wait: %s, %v", raw, err)
	}
	late := serve(h, postAnswerOf(run, `{"answer":"approve","opened":"2026-01-01T00:00:00Z"}`))
	if status, raw := answer(late); status != http.StatusConflict {
		t.Errorf("an answer to a gate that has closed gives %d: %s", status, raw)
	}
	if r := storedOf(t, a.store, run).run; r.Status != kernel.Waiting {
		t.Errorf("the refused answer moved the run: it is %s", r.Status)
	}
	mustMoveOn(t, serve(h, postAnswerOf(run, `{"answer":"approve","opened":"`+waiting.Gates[0].Opened+`"}`)))
}
