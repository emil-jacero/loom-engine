package view_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
	"github.com/emil-jacero/loom-engine/internal/manifesttest"
	"github.com/emil-jacero/loom-engine/internal/view"
)

// The tests of the viewer server (design.md, Seam map): the HTTP API through
// httptest, against a temp loom.db filled through the kernel's store, and
// here through the kernel's model proxy too.

const oneStep = `{
  "schema": "loom.workflow/v1",
  "name": "one",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  }
}`

// modelReply is the stand-in model API's JSON reply: a thinking block and a
// text block.
const modelReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",` +
	`"content":[{"type":"thinking","thinking":"The sky scatters blue light most.","signature":"sig-1"},` +
	`{"type":"text","text":"Rayleigh scattering."}],` +
	`"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":34}}`

// deliveredWithACall fills a new store through the kernel: a run of one
// step whose one launch makes one JSON model call through the model proxy
// and ends as done, so the run is delivered.
func deliveredWithACall(t *testing.T) (*kernel.SQLite, string) {
	t.Helper()
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) //nolint:errcheck
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("request-id", "req_1")
		io.WriteString(w, modelReply) //nolint:errcheck
	}))
	t.Cleanup(model.Close)

	store, err := kernel.OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	top, err := kernel.ParseManifest([]byte(manifesttest.Declare(oneStep, nil)))
	if err != nil {
		t.Fatal(err)
	}
	r := kernel.NewRun(kernel.NewRunID(), "workflows/one", "digest", top, json.RawMessage(`{"question":"Why is the sky blue?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	if err := store.Begin(r, []byte(`{"run":"`+r.ID+`","step":"scope"}`)); err != nil {
		t.Fatal(err)
	}

	proxy, err := kernel.StartModelProxy("127.0.0.1:0", model.URL, store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { proxy.Close() })
	launch, err := proxy.Open(nil, r.ID, "scope")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(launch.URL+"/v1/messages", "application/json",
		strings.NewReader(`{"model":"claude-opus-5-5","max_tokens":1024,"stream":false,"messages":[{"role":"user","content":"Why is the sky blue?"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body) //nolint:errcheck
	resp.Body.Close()
	launch.Close()

	state, status, visits := kernel.Next(r.Topology, r.State, r.Visits, string(kernel.Done))
	rec := kernel.Record{Outcome: kernel.Done, Output: json.RawMessage(`{"answer":"Rayleigh scattering."}`)}
	if err := store.Finish(r, rec, state, status, visits); err != nil {
		t.Fatal(err)
	}
	return store, r.ID
}

func TestTheViewerServesARunWithItsCall(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Fails when: GET /api/runs/{id} does not answer the view document of the run, or leaves out its step, its launch, its model call, or the thinking or the text of that call
	store, id := deliveredWithACall(t)
	// The guard serves only the Host it listens on: the server learns the
	// address of the test listener before it starts.
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = view.Server{Store: store, Workflows: t.TempDir(), Addr: srv.Listener.Addr().String()}.Handler()
	srv.Start()
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/api/runs/" + id)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs/%s: status %d, %s", id, resp.StatusCode, raw)
	}
	var got doc
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	if got.Run.ID != id || got.Run.Status != "delivered" {
		t.Errorf("the document shows the run %q as %q, want %s as delivered", got.Run.ID, got.Run.Status, id)
	}
	if len(got.Steps) != 1 || got.Steps[0].ID != "scope" || len(got.Steps[0].Launches) != 1 || len(got.Steps[0].Launches[0].Calls) != 1 {
		t.Fatalf("the document does not show the one call of the one launch of scope: %s", raw)
	}
	c := got.Steps[0].Launches[0].Calls[0]
	if len(c.Thinking) != 1 || c.Thinking[0].Text != "The sky scatters blue light most." {
		t.Errorf("the call shows the thinking %+v, want the thinking of the reply", c.Thinking)
	}
	if !slices.Equal(c.Text, []string{"Rayleigh scattering."}) {
		t.Errorf("the call shows the text %q, want [Rayleigh scattering.]", c.Text)
	}
}
