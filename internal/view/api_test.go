package view_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// What the tests of the web API share: a store with a made-up workflow that
// scores something and asks a person to look at the score, and calls to the
// API over that store.

// scoring gives a score of the kind advisory-score, and a gate shows it.
const scoring = `{
  "schema": "loom.workflow/v1",
  "name": "scoring",
  "entry": "score",
  "steps": {
    "score": {"kind": "agent", "module": "./modules/score", "takes": [{"input": "question"}],
      "gives": [{"name": "score.json", "kind": "advisory-score", "media_type": "application/json"}],
      "on": {"done": "look"}},
    "look": {"kind": "gate", "answers": ["approve", "again"], "gate_kind": "review", "shows": ["score.json"],
      "title": "Is this score right?", "text": "It goes to the list once you approve it.",
      "on": {"approve": "deliver", "again": "abandon"}}
  },
  "feedback": {"artifacts": {"score.json": {"methods": [{"kind": "command"}, {"kind": "viewer"}]}}},
  "kinds": {"advisory-score": {"fields": {
    "severity": {"type": "one_of", "at": "/severity", "values": ["low", "moderate", "important", "critical"]},
    "package": {"type": "text", "at": "/package"},
    "cvss": {"type": "number", "at": "/cvss"},
    "published": {"type": "time", "at": "/published"}
  }}}
}`

type api struct {
	t     *testing.T
	store *kernel.SQLite
	h     http.Handler
}

func newAPI(t *testing.T) api {
	store := emptyStore(t)
	return api{t, store, view.Server{Store: store, Workflows: t.TempDir(), Addr: loopbackAddr}.Handler()}
}

// do sends one request as a program on this computer does, with no Origin.
func (a api) do(method, target, body string, header ...string) *http.Response {
	a.t.Helper()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = loopbackAddr
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	return serve(a.h, r)
}

func (a api) get(target string, into any) {
	a.t.Helper()
	a.want(a.do("GET", target, ""), http.StatusOK, into)
}

func (a api) want(resp *http.Response, status int, into any) {
	a.t.Helper()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != status {
		a.t.Fatalf("status %d, want %d: %s", resp.StatusCode, status, raw)
	}
	if into == nil {
		return
	}
	if err := json.Unmarshal(raw, into); err != nil {
		a.t.Fatalf("no JSON: %v: %s", err, raw)
	}
}

// refuses checks the status of a refusal, and that it says why.
func (a api) refuses(resp *http.Response, status int) string {
	a.t.Helper()
	var got struct{ Error string }
	a.want(resp, status, &got)
	if got.Error == "" {
		a.t.Error("the refusal says nothing")
	}
	return got.Error
}

// scored runs the workflow scoring up to its gate, with the score that the
// step hands over.
func (a api) scored(score string) kernel.Run {
	a.t.Helper()
	return a.scoredBy(scoring, score)
}

// scoredBy is scored for another manifest with the step score.
func (a api) scoredBy(manifest, score string) kernel.Run {
	a.t.Helper()
	r := created(a.t, a.store, manifest)
	r.StartedBy = kernel.Actor{Kind: kernel.ActorAutomation, Name: "nightly"}
	begun(a.t, a.store, r)
	digest, err := a.store.Artifacts.Put([]byte(score))
	if err != nil {
		a.t.Fatal(err)
	}
	fields, err := r.Topology.Kinds["advisory-score"].ReadFields([]byte(score))
	if err != nil {
		a.t.Fatal(err)
	}
	state, status, visits := kernel.Next(r.Topology, r.State, r.Visits, "done")
	err = a.store.Finish(r, kernel.Record{Outcome: kernel.Done, Output: json.RawMessage(`{}`), Artifacts: []kernel.ArtifactRef{{
		Name: "score.json", MediaType: "application/json", Digest: digest, Why: "The score.", Kind: "advisory-score", Fields: fields,
	}}}, state, status, visits)
	if err != nil {
		a.t.Fatal(err)
	}
	return r
}

func scorePath(r kernel.Run) string { return pathOf("loom:" + r.ID + "/score.json") }

func pathOf(address string) string { return "/api/artifacts/" + url.PathEscape(address) }

// startOver is a Start that creates a run of the workflow scoring, with who
// starts it and the key that the request gives, as the one of cmd/loom does.
func startOver(t *testing.T, store *kernel.SQLite) func(context.Context, view.StartRequest) (string, error) {
	top, err := kernel.ParseManifest([]byte(scoring))
	if err != nil {
		t.Fatal(err)
	}
	return func(_ context.Context, req view.StartRequest) (string, error) {
		if req.Workflow != "scoring" {
			return "", errors.New("no workflow " + req.Workflow)
		}
		input, _ := json.Marshal(map[string]string{"question": req.Question})
		r := kernel.NewRun(kernel.NewRunID(), "workflows/scoring", "digest", top, input)
		r.Key = req.Key
		if req.StartedBy != nil {
			r.StartedBy = *req.StartedBy
		}
		return r.ID, store.CreateRun(r)
	}
}
