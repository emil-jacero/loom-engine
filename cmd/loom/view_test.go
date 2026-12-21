package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// The tests of loom view (design.md, Seam map: View command) run the
// command's entry as the binary would, until the test stops it as an
// interrupt does.

// viewDefaultURL is the URL that loom view prints with no flag.
const viewDefaultURL = "http://127.0.0.1:7420/"

// startView runs loom view with args until the test ends, and returns what
// it printed once it has printed its first line.
func startView(t *testing.T, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	out := &syncBuffer{}
	finished := make(chan struct{})
	var runErr error
	go func() {
		defer close(finished)
		defer func() {
			if p := recover(); p != nil {
				runErr = fmt.Errorf("panic: %v", p)
			}
		}()
		runErr = run(ctx, append([]string{"view"}, args...), out)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-finished:
		case <-time.After(10 * time.Second):
			t.Error("loom view did not end after the interrupt")
		}
	})
	deadline := time.After(10 * time.Second)
	for !strings.Contains(out.String(), "\n") {
		select {
		case <-finished:
			t.Fatalf("loom view ended before it printed its URL: %v\n%s", runErr, out.String())
		case <-deadline:
			t.Fatalf("loom view printed no line in 10 seconds: %q", out.String())
		case <-time.After(20 * time.Millisecond):
		}
	}
	return out.String()
}

func TestViewListensOnTheLoopbackAddressByDefault(t *testing.T) {
	// Scenario: The viewer starts on the loopback address
	// Fails when: loom view with no flag prints another line than http://127.0.0.1:7420/, or does not answer the page on 127.0.0.1:7420
	fakeWorkflowsEnv(t)
	printed := startView(t)
	if printed != viewDefaultURL+"\n" {
		t.Fatalf("loom view printed %q, want %q", printed, viewDefaultURL+"\n")
	}
	resp, err := http.Get(viewDefaultURL)
	if err != nil {
		t.Fatalf("GET %s: %v", viewDefaultURL, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200 and the page", viewDefaultURL, resp.StatusCode)
	}
}

// otherAddress returns an IPv4 address of this machine that is not a
// loopback address.
func otherAddress(t *testing.T) string {
	t.Helper()
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
			return n.IP.String()
		}
	}
	t.Skip("this machine has no IPv4 address other than loopback")
	return ""
}

func TestViewIsNotReachableOnAnotherAddressByDefault(t *testing.T) {
	// Scenario: The viewer starts on the loopback address
	// Fails when: loom view with no flag listens on every interface, so another address of the machine reaches it on port 7420
	fakeWorkflowsEnv(t)
	other := otherAddress(t)
	startView(t)
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", "7420"), 2*time.Second)
	if err != nil {
		t.Fatalf("loom view does not listen on 127.0.0.1:7420: %v", err)
	}
	conn.Close()
	if conn, err := net.DialTimeout("tcp", net.JoinHostPort(other, "7420"), 2*time.Second); err == nil {
		conn.Close()
		t.Fatalf("loom view answers on %s:7420, want the loopback address only", other)
	}
}

// stubReply is the stand-in model API's JSON reply to the stub's one model
// call: a thinking block and a text block.
const stubReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",` +
	`"content":[{"type":"thinking","thinking":"The sky scatters blue light most.","signature":"sig-1"},` +
	`{"type":"text","text":"Rayleigh scattering."}],` +
	`"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":34}}`

// viewDoc is the part of the view document that the test reads.
type viewDoc struct {
	Steps []struct {
		ID       string `json:"id"`
		Launches []struct {
			Calls []struct {
				ID       string `json:"id"`
				Thinking []struct {
					Text string `json:"text"`
				} `json:"thinking"`
				Text []string `json:"text"`
			} `json:"calls"`
		} `json:"launches"`
	} `json:"steps"`
}

func TestAStubRunWithOneModelCallIsShownByView(t *testing.T) {
	// Scenario: A delivered run is shown whole
	// Done when: a run of workflows/stub with one JSON model call through the proxy holds both call entries, and GET /api/runs/{id} from loom view returns that call with its thinking and text
	// Fails when: loom serve does not record the call through its proxy in the store, or loom view does not serve that call with its thinking and text
	root := fakeWorkflowsEnv(t)
	calls := 0
	var mu sync.Mutex
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) //nolint:errcheck
		mu.Lock()
		calls++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("request-id", "req_1")
		io.WriteString(w, stubReply) //nolint:errcheck
	}))
	t.Cleanup(model.Close)
	t.Setenv("ANTHROPIC_BASE_URL", model.URL)
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	// The stub's manifest, with a scope module that makes one JSON model
	// call before it answers (fake-dagger.sh, run.model.json).
	writeFakeWorkflow(t, filepath.Join(root, "stub"), topology, fakeModules{
		"scope": {
			"run.json":       `{"outcome": "done", "output": {"angles": [{"question": "what?", "why": "because"}]}}`,
			"run.model.json": `{"model":"claude-opus-5-5","max_tokens":1024,"stream":false,"messages":[{"role":"user","content":"Why is the sky blue?"}]}`,
		},
		"research": {"run.json": `{"outcome": "done", "output": {"findings": []}}`},
		"write":    {"run.json": `{"outcome": "done", "output": {"title": "T"}}`},
	})

	id := strings.TrimSpace(loom(t, "start", "stub", "why is the sky blue?"))
	loom(t, "serve", "--drain")
	mu.Lock()
	n := calls
	mu.Unlock()
	if n != 1 {
		t.Fatalf("the model API got %d calls, want the one call of scope", n)
	}

	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := store.Journal(id)
	store.Close()
	if err != nil {
		t.Fatal(err)
	}
	callOf := map[string]string{}
	for _, e := range entries {
		if e.Event == "loom.model_call.start" || e.Event == "loom.model_call.end" {
			var a struct {
				Call string `json:"call"`
			}
			json.Unmarshal(e.Attrs, &a) //nolint:errcheck
			callOf[e.Event] = a.Call
		}
	}
	start, end := callOf["loom.model_call.start"], callOf["loom.model_call.end"]
	if start == "" || start != end {
		t.Fatalf("the journal of %s holds the call entries %v, want a start and an end entry of one call", id, callOf)
	}

	startView(t)
	resp, err := http.Get(viewDefaultURL + "api/runs/" + id)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/runs/%s: status %d, %s", id, resp.StatusCode, raw)
	}
	var doc viewDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("the view document %s: %v", raw, err)
	}
	for _, s := range doc.Steps {
		for _, l := range s.Launches {
			for _, c := range l.Calls {
				if c.ID == start && len(c.Thinking) == 1 && c.Thinking[0].Text == "The sky scatters blue light most." &&
					len(c.Text) == 1 && c.Text[0] == "Rayleigh scattering." {
					return
				}
			}
		}
	}
	t.Fatalf("the view document of %s does not show the call %s with its thinking and text: %s", id, start, raw)
}
