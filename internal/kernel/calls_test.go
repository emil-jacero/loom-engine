package kernel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The tests of the call recorder (design.md, Seam map): a model call goes
// through the proxy's HTTP interface to a stand-in model API on httptest,
// and the proxy records it in a real SQLite store in a temp folder.

const (
	callRun  = "r-0ca11e"
	callStep = "scope"
)

// thinkingReply is a JSON reply that holds a thinking block, a text block
// and a call to a module's own tool, which the proxy never refuses.
const thinkingReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",` +
	`"content":[{"type":"thinking","thinking":"The sky scatters blue light most.","signature":"sig-1"},` +
	`{"type":"text","text":"Rayleigh scattering."},` +
	`{"type":"tool_use","id":"toolu_1","name":"search","input":{"q":"rayleigh"}}],` +
	`"stop_reason":"tool_use","stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":34}}`

// plainRequest is a model call that holds none of Dagger's tools.
const plainRequest = `{"model":"claude-opus-5-5","max_tokens":1024,"stream":false,"messages":[{"role":"user","content":"Why is the sky blue?"}]}`

// recordingModel stands in for the model API. It answers every call with one
// JSON reply and the given headers, keeps the raw bytes of each request, and
// runs arrived, when set, as each call reaches it.
type recordingModel struct {
	*httptest.Server
	reply   string
	header  map[string]string
	arrived func()

	mu      sync.Mutex
	bodies  [][]byte
	headers []http.Header
}

func newRecordingModel(t *testing.T, reply string, header map[string]string) *recordingModel {
	t.Helper()
	m := &recordingModel{reply: reply, header: header}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		m.mu.Lock()
		m.bodies = append(m.bodies, raw)
		m.headers = append(m.headers, r.Header.Clone())
		arrived := m.arrived
		m.mu.Unlock()
		if arrived != nil {
			arrived()
		}
		for k, v := range m.header {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, m.reply) //nolint:errcheck
	}))
	t.Cleanup(m.Close)
	return m
}

// received returns the bytes of call i as the model API got them.
func (m *recordingModel) received(t *testing.T, i int) []byte {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if i >= len(m.bodies) {
		t.Fatalf("the model API got %d calls, want call %d", len(m.bodies), i)
	}
	return m.bodies[i]
}

// callStore opens a new store in a temp folder.
func callStore(t *testing.T) *SQLite {
	t.Helper()
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// recordedLaunch starts a proxy that records into store and opens a launch
// of callRun at callStep that allows none of Dagger's tools.
func recordedLaunch(t *testing.T, upstream string, store *SQLite) *ProxyLaunch {
	t.Helper()
	p, err := StartModelProxy("127.0.0.1:0", upstream, store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	l, err := p.Open(nil, callRun, callStep)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// send makes one model call through the launch, with the given headers, and
// returns the status and the bytes the step got.
func send(t *testing.T, l *ProxyLaunch, body string, header map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, l.URL+"/v1/messages", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, got
}

type bodyRef struct {
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// startAttrs are the attrs of a loom.model_call.start entry (design.md,
// Interface sheet).
type startAttrs struct {
	Call    string   `json:"call"`
	Model   string   `json:"model"`
	Stream  *bool    `json:"stream"`
	Request *bodyRef `json:"request"`
}

// endAttrs are the attrs of a loom.model_call.end entry.
type endAttrs struct {
	Call       string          `json:"call"`
	Status     string          `json:"status"`
	HTTPStatus int             `json:"http_status"`
	RequestID  string          `json:"request_id"`
	StopReason string          `json:"stop_reason"`
	DurationMS *int64          `json:"duration_ms"`
	Usage      json.RawMessage `json:"usage"`
	Reply      *bodyRef        `json:"reply"`
}

// endBody is the body of a loom.model_call.end entry.
type endBody struct {
	Thinking []struct {
		Text     string `json:"text"`
		Redacted bool   `json:"redacted"`
	} `json:"thinking"`
	Text      []string `json:"text"`
	ToolCalls []struct {
		ID    string          `json:"id"`
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	} `json:"tool_calls"`
}

// only returns the one entry of event in the journal of run, and fails the
// test when there is not exactly one.
func only(t *testing.T, store *SQLite, run, event string) Entry {
	t.Helper()
	entries, err := store.Journal(run)
	if err != nil {
		t.Fatal(err)
	}
	var found []Entry
	for _, e := range entries {
		if e.Event == event {
			found = append(found, e)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the journal of %s holds %d %s entries, want 1", run, len(found), event)
	}
	return found[0]
}

func decode[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return v
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// storedBody reads a body back from the store by its digest.
func storedBody(t *testing.T, store *SQLite, ref *bodyRef) []byte {
	t.Helper()
	if ref == nil || ref.Digest == "" {
		t.Fatal("the entry names no body")
	}
	body, ok, err := store.Body(ref.Digest)
	if err != nil || !ok {
		t.Fatalf("the body %s: found %v, error %v", ref.Digest, ok, err)
	}
	return body
}

func TestAModelCallHasAStartEntryBeforeTheModelAPISeesIt(t *testing.T) {
	// Scenario: A model call has a start entry before the model API sees it
	// Fails when: the start entry is written only after the call has gone out to the model API, or not at all
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	var seen []Entry
	model.arrived = func() {
		entries, err := store.Journal(callRun)
		if err != nil {
			t.Error(err)
		}
		seen = entries
	}
	l := recordedLaunch(t, model.URL, store)

	send(t, l, plainRequest, nil)
	model.received(t, 0)
	starts := 0
	for _, e := range seen {
		if e.Event == "loom.model_call.start" {
			starts++
		}
	}
	if starts != 1 {
		t.Fatalf("when the call reached the model API the journal held %d loom.model_call.start entries, want 1 (it held %d entries)", starts, len(seen))
	}
}

func TestTheStartEntryNamesTheRunTheStepTheModelAndTheDigest(t *testing.T) {
	// Scenario: A model call has a start entry before the model API sees it
	// Fails when: the start entry names another run or step than the launch's, lacks the call id or the model, or gives a digest or size that is not of the bytes the model API got
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)

	send(t, l, plainRequest, nil)
	sent := model.received(t, 0)
	e := only(t, store, callRun, "loom.model_call.start")
	a := decode[startAttrs](t, e.Attrs)
	if e.RunID != callRun || e.Step != callStep {
		t.Errorf("the start entry names run %q and step %q, want %q and %q", e.RunID, e.Step, callRun, callStep)
	}
	if a.Call == "" {
		t.Error("the start entry has no call id")
	}
	if a.Model != "claude-opus-5-5" {
		t.Errorf("the start entry names the model %q, want claude-opus-5-5", a.Model)
	}
	if a.Stream == nil || *a.Stream {
		t.Errorf("the start entry gives stream %v, want false", a.Stream)
	}
	if a.Request == nil || a.Request.Digest != sha256Hex(sent) || a.Request.Size != int64(len(sent)) {
		t.Errorf("the start entry names the request %+v, want digest %s and size %d", a.Request, sha256Hex(sent), len(sent))
	}
}

func TestTheStoredRequestIsTheOneTheModelSaw(t *testing.T) {
	// Scenario: The stored request is the one the model saw
	// Fails when: the recorder stores the request as Dagger sent it, before the tools that the step does not allow are taken out
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	request := strings.Replace(daggerRequest, `"stream":true`, `"stream":false`, 1)

	send(t, l, request, nil)
	sent := model.received(t, 0)
	a := decode[startAttrs](t, only(t, store, callRun, "loom.model_call.start").Attrs)
	stored := storedBody(t, store, a.Request)
	if bytes.Contains(stored, []byte("DangEval")) || bytes.Contains(stored, []byte("ReadLogs")) {
		t.Fatalf("the stored request holds a tool that the step does not allow:\n%s", stored)
	}
	if !bytes.Equal(stored, sent) {
		t.Fatalf("the stored request is not the body that reached the model API:\nstored %s\nsent   %s", stored, sent)
	}
}

// secretHeaders are the headers of a model call whose values must never be
// stored: the key in both of its forms, and a header of no secret meaning.
var secretHeaders = map[string]string{
	"x-api-key":      "sk-ant-the-key-of-the-header",
	"Authorization":  "Bearer sk-ant-the-token-of-the-header",
	"anthropic-beta": "beta-value-of-the-header",
}

func TestNoHeaderIsStored(t *testing.T) {
	// Scenario: No header is stored
	// Fails when: the value of a request header (the key in x-api-key or Authorization, or any other header) is kept in a journal entry or a stored body
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)

	send(t, l, plainRequest, secretHeaders)
	start := decode[startAttrs](t, only(t, store, callRun, "loom.model_call.start").Attrs)
	end := decode[endAttrs](t, only(t, store, callRun, "loom.model_call.end").Attrs)
	stored := map[string][]byte{
		"the stored request": storedBody(t, store, start.Request),
		"the stored reply":   storedBody(t, store, end.Reply),
	}
	entries, err := store.Journal(callRun)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		stored["the entry "+e.Event] = append(append([]byte{}, e.Attrs...), e.Body...)
	}
	for name, value := range secretHeaders {
		for where, b := range stored {
			if bytes.Contains(b, []byte(value)) {
				t.Errorf("%s holds the value of the header %s", where, name)
			}
		}
	}
}

func TestTheBodyIsStoredAsSentWhileTheKeyStillReachesTheModel(t *testing.T) {
	// Scenario: No header is stored
	// Fails when: the recorder keeps the key from the model API too, or scrubs key-like text out of the request body so the stored request is not what the model saw
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	request := `{"model":"claude-opus-5-5","stream":false,"messages":[{"role":"user","content":"My text holds sk-ant-in-the-body."}]}`

	send(t, l, request, map[string]string{"x-api-key": "sk-ant-the-key-of-the-header"})
	model.mu.Lock()
	got := model.headers[0].Get("X-Api-Key")
	model.mu.Unlock()
	if got != "sk-ant-the-key-of-the-header" {
		t.Fatalf("the model API got the key %q, want the key of the call", got)
	}
	a := decode[startAttrs](t, only(t, store, callRun, "loom.model_call.start").Attrs)
	if stored := storedBody(t, store, a.Request); string(stored) != request {
		t.Fatalf("the stored request is %s, want the body as sent:\n%s", stored, request)
	}
}

func TestThinkingIsKeptApartFromTheAnswer(t *testing.T) {
	// Scenario: Thinking is kept apart from the answer
	// Fails when: the end entry puts the thinking in the text list, or the text or the tool call in another list than its own, or gives another status than ok
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)

	send(t, l, plainRequest, nil)
	e := only(t, store, callRun, "loom.model_call.end")
	a := decode[endAttrs](t, e.Attrs)
	b := decode[endBody](t, e.Body)
	if a.Status != "ok" {
		t.Errorf("the end entry gives the status %q, want ok", a.Status)
	}
	if len(b.Thinking) != 1 || b.Thinking[0].Text != "The sky scatters blue light most." || b.Thinking[0].Redacted {
		t.Errorf("the thinking list is %+v, want the one thinking block", b.Thinking)
	}
	if len(b.Text) != 1 || b.Text[0] != "Rayleigh scattering." {
		t.Errorf("the text list is %q, want [Rayleigh scattering.]", b.Text)
	}
	if len(b.ToolCalls) != 1 || b.ToolCalls[0].ID != "toolu_1" || b.ToolCalls[0].Name != "search" ||
		!jsonEqual(t, b.ToolCalls[0].Input, `{"q":"rayleigh"}`) {
		t.Errorf("the tool call list is %+v, want the call toolu_1 of search with {\"q\":\"rayleigh\"}", b.ToolCalls)
	}
}

func TestTheEndEntryNamesTheCallOfItsStartEntry(t *testing.T) {
	// Scenario: Thinking is kept apart from the answer
	// Fails when: the end entry names no call id, or another call id than its start entry
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)

	send(t, l, plainRequest, nil)
	start := decode[startAttrs](t, only(t, store, callRun, "loom.model_call.start").Attrs)
	end := only(t, store, callRun, "loom.model_call.end")
	if a := decode[endAttrs](t, end.Attrs); a.Call == "" || a.Call != start.Call {
		t.Fatalf("the end entry names the call %q, want %q of its start entry", a.Call, start.Call)
	}
	if end.Step != callStep {
		t.Fatalf("the end entry names the step %q, want %q", end.Step, callStep)
	}
}

func TestTheEndEntryHoldsTheStatusStopReasonUsageAndReplyOfTheCall(t *testing.T) {
	// Scenario: Thinking is kept apart from the answer
	// Fails when: the end entry lacks the HTTP status, the stop reason, the usage, the duration or the digest and size of the reply the step got, or the stored reply is not those bytes
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)

	status, got := send(t, l, plainRequest, nil)
	if status != http.StatusOK {
		t.Fatalf("the step got the status %d", status)
	}
	a := decode[endAttrs](t, only(t, store, callRun, "loom.model_call.end").Attrs)
	if a.HTTPStatus != 200 {
		t.Errorf("http_status is %d, want 200", a.HTTPStatus)
	}
	if a.StopReason != "tool_use" {
		t.Errorf("stop_reason is %q, want tool_use", a.StopReason)
	}
	if !jsonEqual(t, a.Usage, `{"input_tokens":12,"output_tokens":34}`) {
		t.Errorf("usage is %s, want the usage of the reply", a.Usage)
	}
	if a.DurationMS == nil || *a.DurationMS < 0 {
		t.Errorf("duration_ms is %v, want a duration", a.DurationMS)
	}
	if a.Reply == nil || a.Reply.Digest != sha256Hex(got) || a.Reply.Size != int64(len(got)) {
		t.Fatalf("the end entry names the reply %+v, want digest %s and size %d", a.Reply, sha256Hex(got), len(got))
	}
	if stored := storedBody(t, store, a.Reply); !bytes.Equal(stored, got) {
		t.Fatalf("the stored reply is %s, want the reply the step got:\n%s", stored, got)
	}
}

func TestTheRequestIDIsRecorded(t *testing.T) {
	// Scenario: The request id is recorded
	// Fails when: the end entry leaves out the request-id header of the reply, or takes the id from elsewhere (such as the message id of the body)
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, map[string]string{"request-id": "req_1"})
	l := recordedLaunch(t, model.URL, store)

	send(t, l, plainRequest, nil)
	if a := decode[endAttrs](t, only(t, store, callRun, "loom.model_call.end").Attrs); a.RequestID != "req_1" {
		t.Fatalf("the end entry holds the request id %q, want req_1", a.RequestID)
	}
}

func TestABodyReadsBackUnchanged(t *testing.T) {
	// Scenario: A body reads back unchanged
	// Fails when: a body read back by its digest is re-encoded, still compressed, or cut short, so it differs from the bytes that reached the model API
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	// Spaces, escapes and characters that a JSON encoder would write
	// otherwise, and a size past one block of compression.
	request := `{"model":"claude-opus-5-5",  "stream":false, "messages":[{"role":"user","content":"a <b> & \u00e9 ü\n"}],` +
		` "metadata":{"user_id":"` + strings.Repeat("0123456789abcdef", 1<<14) + `"}}`

	send(t, l, request, nil)
	sent := model.received(t, 0)
	if string(sent) != request {
		t.Fatalf("the proxy changed a request with no tools of Dagger's; the test needs it unchanged")
	}
	a := decode[startAttrs](t, only(t, store, callRun, "loom.model_call.start").Attrs)
	if back := storedBody(t, store, a.Request); !bytes.Equal(back, sent) {
		t.Fatalf("the body read back has %d bytes and differs from the %d bytes that reached the model API", len(back), len(sent))
	}
}

// conversation is what the step's envelope holds inline for its one model
// call.
const conversation = `{"model":"claude-opus-5-5","system":"You are the scope step.","tools":[],` +
	`"messages":[{"role":"user","content":"Why is the sky blue?"},{"role":"assistant","content":"Rayleigh scattering."}],` +
	`"usage":{"input":12,"output":34,"cache_read":0,"cache_write":0}}`

// stepWithACall writes a module folder that the stand-in for dagger
// (testdata/fake-dagger.sh) answers: the step makes one model call through
// the proxy, then returns an envelope that ends as done with the
// conversation inline. It returns a kernel on store that runs it.
func stepWithACall(t *testing.T, store *SQLite, upstream string) (*Kernel, Run) {
	t.Helper()
	return stepWithACallThrough(t, store, store, upstream)
}

// stepWithACallThrough is stepWithACall with a proxy that records the
// step's model calls in calls, a journal that may refuse a write.
func stepWithACallThrough(t *testing.T, store *SQLite, calls CallJournal, upstream string) (*Kernel, Run) {
	t.Helper()
	bin, err := filepath.Abs("testdata/fake-dagger.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	module := filepath.Join(dir, "modules", "scope")
	files := map[string]string{
		"workflow.json": string(manifestOf(`{"id": "scope", "kind": "agent", "module": "./modules/scope",
			"takes": [{"input": "question"}], "gives": [{"name": "answer", "media_type": "application/json"}]}`)),
		"modules/scope/dagger-module.toml": "name = \"scope\"\n",
		"modules/scope/run.json":           `{"outcome": "done", "output": {"answer": "Rayleigh scattering."}, "conversations": [` + conversation + `]}`,
		"modules/scope/run.model.json":     plainRequest,
	}
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wf, err := LoadWorkflow(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANTHROPIC_API_KEY", "a-key-for-the-stand-in")
	p, err := StartModelProxy("127.0.0.1:0", upstream, calls)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })

	r := NewRun(NewRunID(), wf.Dir, wf.Digest, wf.Topology, []byte(`{"question": "Why is the sky blue?"}`))
	r.Modules = wf.Modules
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	k := &Kernel{Store: store, Runner: Dagger{Bin: bin, Proxy: p}, Artifacts: Artifacts{Dir: filepath.Join(t.TempDir(), "artifacts")}}
	return k, r
}

func TestTheEndRecordOfAStepStillHoldsItsConversationsInline(t *testing.T) {
	// Scenario: The end record of a step is unchanged
	// Fails when: the loom.step.end record of a step that made model calls no longer holds the step's conversations inline, as the envelope gave them
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	k, r := stepWithACall(t, store, model.URL)

	if err := k.Serve(context.Background(), 0, true); err != nil {
		t.Fatal(err)
	}
	model.received(t, 0)
	end := only(t, store, r.ID, EventStepEnd)
	if a := decode[struct {
		Outcome Outcome `json:"outcome"`
	}](t, end.Attrs); a.Outcome != Done {
		t.Fatalf("the step ended as %q, want done", a.Outcome)
	}
	b := decode[struct {
		Conversations []json.RawMessage `json:"conversations"`
	}](t, end.Body)
	if len(b.Conversations) != 1 || !jsonEqual(t, b.Conversations[0], conversation) {
		t.Fatalf("the end record holds the conversations %s, want the one conversation of the envelope inline", b.Conversations)
	}
}

func TestACallOfADaggerLaunchIsRecordedUnderTheRunAndStepOfItsBundle(t *testing.T) {
	// Scenario: A model call has a start entry before the model API sees it
	// Fails when: Dagger.Launch opens the proxy launch without the run and the step of its bundle, so the call entries name no run or step
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	k, r := stepWithACall(t, store, model.URL)

	if err := k.Serve(context.Background(), 0, true); err != nil {
		t.Fatal(err)
	}
	model.received(t, 0)
	start := only(t, store, r.ID, "loom.model_call.start")
	end := only(t, store, r.ID, "loom.model_call.end")
	if start.Step != "scope" || end.Step != "scope" {
		t.Fatalf("the call entries name the steps %q and %q, want scope", start.Step, end.Step)
	}
}

// jsonEqual reports whether the JSON value got equals the JSON text want.
func jsonEqual(t *testing.T, got json.RawMessage, want string) bool {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("want %s: %v", want, err)
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	return bytes.Equal(gb, wb)
}

// The model of the end entry (fix round 1, F1). No scenario names the model
// of an end entry; decisions.md, "What does the end entry of a call hold?",
// lists it, and these tests serve the requirement "The kernel records the
// reply of a model call".

// endModel returns the model that the end entry of callRun holds, as JSON,
// or "" when it holds none.
func endModel(t *testing.T, store *SQLite) string {
	t.Helper()
	return string(endKeys(t, awaitEnd(t, store))["model"])
}

func TestTheEndEntryOfAJSONReplyHoldsTheModelOfItsCall(t *testing.T) {
	// Scenario: Thinking is kept apart from the answer
	// Fails when: the loom.model_call.end entry of a call with a JSON reply holds no model, or another model than the one its start entry names
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	send(t, recordedLaunch(t, model.URL, store), plainRequest, nil)

	start := decode[startAttrs](t, only(t, store, callRun, EventModelCallStart).Attrs)
	if got := endModel(t, store); got != `"claude-opus-5-5"` || start.Model != "claude-opus-5-5" {
		t.Fatalf("the end entry holds the model %s and the start entry %q, want both claude-opus-5-5", got, start.Model)
	}
}

func TestTheEndEntryOfAStreamHoldsTheModelOfItsCall(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the loom.model_call.end entry of a call with a streamed reply holds no model, or another model than the one its start entry names
	store := callStore(t)
	streamCall(fullStream, false)(t, store)

	start := decode[startAttrs](t, only(t, store, callRun, EventModelCallStart).Attrs)
	if got := endModel(t, store); got != `"claude-opus-5-5"` || start.Model != "claude-opus-5-5" {
		t.Fatalf("the end entry holds the model %s and the start entry %q, want both claude-opus-5-5", got, start.Model)
	}
}
