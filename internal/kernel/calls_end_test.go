package kernel

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The tests of the call recorder for streamed replies and for calls that
// fail (slice S3): each call goes through the proxy's HTTP interface to a
// stand-in model API on httptest, and the proxy records it in a real SQLite
// store in a temp folder. The streams are written by hand in the format of
// the Anthropic Messages API.

// streamRequest is plainRequest with a streamed reply.
const streamRequest = `{"model":"claude-opus-5-5","max_tokens":1024,"stream":true,"messages":[{"role":"user","content":"Why is the sky blue?"}]}`

// redactedData is the opaque data of a redacted thinking block. It must
// never show up as the text of a thinking item.
const redactedData = "EmwKAhgBEgy3va3pzixRedactedThinkingData"

// fullReply is a JSON reply that holds a thinking block, a redacted
// thinking block, a text block and a call to a module's own tool.
const fullReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",` +
	`"content":[{"type":"thinking","thinking":"The sky scatters blue light most.","signature":"sig-1"},` +
	`{"type":"redacted_thinking","data":"` + redactedData + `"},` +
	`{"type":"text","text":"Rayleigh scattering."},` +
	`{"type":"tool_use","id":"toolu_1","name":"search","input":{"q":"rayleigh"}}],` +
	`"stop_reason":"tool_use","stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":34}}`

// sse is one server-sent event as the Messages API writes it.
func sse(name, data string) string {
	return "event: " + name + "\ndata: " + data + "\n\n"
}

// fullStream is fullReply as a stream of events, with its deltas split as
// the real API splits them, a ping, and a signature delta that is no text.
// The usage of message_start holds the input tokens, and message_delta
// gives the output tokens at the end.
var fullStream = []string{
	sse("message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":1}}}`),
	sse("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`),
	sse("ping", `{"type": "ping"}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"The sky scatters "}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"blue light most."}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"sig-1"}}`),
	sse("content_block_stop", `{"type":"content_block_stop","index":0}`),
	sse("content_block_start", `{"type":"content_block_start","index":1,"content_block":{"type":"redacted_thinking","data":"`+redactedData+`"}}`),
	sse("content_block_stop", `{"type":"content_block_stop","index":1}`),
	sse("content_block_start", `{"type":"content_block_start","index":2,"content_block":{"type":"text","text":""}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":2,"delta":{"type":"text_delta","text":"Rayleigh "}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":2,"delta":{"type":"text_delta","text":"scattering."}}`),
	sse("content_block_stop", `{"type":"content_block_stop","index":2}`),
	sse("content_block_start", `{"type":"content_block_start","index":3,"content_block":{"type":"tool_use","id":"toolu_1","name":"search","input":{}}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":3,"delta":{"type":"input_json_delta","partial_json":""}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":3,"delta":{"type":"input_json_delta","partial_json":"{\"q\":"}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":3,"delta":{"type":"input_json_delta","partial_json":"\"rayleigh\"}"}}`),
	sse("content_block_stop", `{"type":"content_block_stop","index":3}`),
	sse("message_delta", `{"type":"message_delta","delta":{"stop_reason":"tool_use","stop_sequence":null},"usage":{"output_tokens":34}}`),
	sse("message_stop", `{"type":"message_stop"}`),
}

// earlyStream is the part of a stream that arrived before the model API
// closed it: a text block that has started, and no message_stop.
var earlyStream = []string{
	sse("message_start", `{"type":"message_start","message":{"id":"msg_2","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":1}}}`),
	sse("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`),
	sse("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Rayleigh "}}`),
}

// overloaded is the error body of a model API that is overloaded.
const overloaded = `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`

// scriptedModel stands in for the model API with one fixed answer to every
// call: a status, a content type and a body written in parts, each part
// flushed on its own. With abort set, it closes the connection after the
// last part, so the reply has no end.
func scriptedModel(t *testing.T, status int, contentType string, parts []string, abort bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.ReadAll(r.Body) //nolint:errcheck
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("request-id", "req_scripted")
		w.WriteHeader(status)
		for _, part := range parts {
			io.WriteString(w, part) //nolint:errcheck
			w.(http.Flusher).Flush()
		}
		if abort {
			panic(http.ErrAbortHandler)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// closedAddress is the address of a model API that refuses the connection.
func closedAddress(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := "http://" + ln.Addr().String()
	ln.Close()
	return addr
}

// awaitEnd returns the one loom.model_call.end entry of callRun. It waits a
// short while for it, so a recorder that writes the entry just after the
// step got its answer is not failed for that.
func awaitEnd(t *testing.T, store *SQLite) Entry {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		entries, err := store.Journal(callRun)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Event == EventModelCallEnd {
				return only(t, store, callRun, EventModelCallEnd)
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return only(t, store, callRun, EventModelCallEnd)
}

// endKeys returns the attrs of an end entry by key, to tell an absent key
// from an empty value.
func endKeys(t *testing.T, e Entry) map[string]json.RawMessage {
	t.Helper()
	return decode[map[string]json.RawMessage](t, e.Attrs)
}

// thinkingItems returns the items of the thinking list of an end entry by
// key.
func thinkingItems(t *testing.T, e Entry) []map[string]json.RawMessage {
	t.Helper()
	return decode[struct {
		Thinking []map[string]json.RawMessage `json:"thinking"`
	}](t, e.Body).Thinking
}

// callCase is one way a model call can end, with the status that its end
// entry must give. run makes the call in store through a launch of callRun
// at callStep, and returns the bytes that the model API sent, or nil when it
// sent none.
type callCase struct {
	name   string
	status string
	run    func(t *testing.T, store *SQLite) []byte
}

func streamCall(parts []string, abort bool) func(t *testing.T, store *SQLite) []byte {
	return func(t *testing.T, store *SQLite) []byte {
		model := scriptedModel(t, http.StatusOK, "text/event-stream", parts, abort)
		post(t, recordedLaunch(t, model.URL, store).URL+"/v1/messages", streamRequest)
		return []byte(strings.Join(parts, ""))
	}
}

func refusedCall(stream string) func(t *testing.T, store *SQLite) []byte {
	return func(t *testing.T, store *SQLite) []byte {
		model := newModelStandIn(t, standInReply{Tool: "DangEval"})
		post(t, recordedLaunch(t, model.URL, store).URL+"/v1/messages", `{"model":"claude-opus-5-5","stream":`+stream+`,"messages":[]}`)
		return nil
	}
}

var callCases = []callCase{
	{"a JSON reply", "ok", func(t *testing.T, store *SQLite) []byte {
		model := newRecordingModel(t, thinkingReply, nil)
		post(t, recordedLaunch(t, model.URL, store).URL+"/v1/messages", plainRequest)
		return []byte(thinkingReply)
	}},
	{"a stream that ends with message_stop", "ok", streamCall(fullStream, false)},
	{"an error reply", "error", func(t *testing.T, store *SQLite) []byte {
		model := scriptedModel(t, 529, "application/json", []string{overloaded}, false)
		post(t, recordedLaunch(t, model.URL, store).URL+"/v1/messages", plainRequest)
		return []byte(overloaded)
	}},
	{"a model API that refuses the connection", "error", func(t *testing.T, store *SQLite) []byte {
		post(t, recordedLaunch(t, closedAddress(t), store).URL+"/v1/messages", plainRequest)
		return nil
	}},
	{"a refused tool in a JSON reply", "refused", refusedCall("false")},
	{"a refused tool in a stream", "refused", refusedCall("true")},
	{"a stream that the model API breaks off", "cut", streamCall(earlyStream, true)},
	{"a stream that ends before message_stop", "cut", streamCall(earlyStream, false)},
}

func caseNamed(t *testing.T, name string) callCase {
	t.Helper()
	for _, c := range callCases {
		if c.name == name {
			return c
		}
	}
	t.Fatalf("no call case %q", name)
	return callCase{}
}

func TestRedactedThinkingIsMarked(t *testing.T) {
	for name, run := range map[string]func(t *testing.T, store *SQLite){
		"in a JSON reply": func(t *testing.T, store *SQLite) {
			model := newRecordingModel(t, fullReply, nil)
			send(t, recordedLaunch(t, model.URL, store), plainRequest, nil)
		},
		"in a stream": func(t *testing.T, store *SQLite) {
			streamCall(fullStream, false)(t, store)
		},
	} {
		t.Run(name, func(t *testing.T) {
			// Scenario: Redacted thinking is marked
			// Fails when: a redacted thinking block is left out of the thinking list, is not marked redacted: true, or its item carries a text (its data or any other)
			store := callStore(t)
			run(t, store)
			items := thinkingItems(t, awaitEnd(t, store))
			if len(items) != 2 {
				t.Fatalf("the thinking list holds %d items, want the thinking block and the redacted one", len(items))
			}
			redacted := items[1]
			if string(redacted["redacted"]) != "true" {
				t.Errorf("the second thinking item is %v, want it marked redacted: true", redacted)
			}
			if text, ok := redacted["text"]; ok && string(text) != `""` {
				t.Errorf("the redacted thinking item holds the text %s, want no text", text)
			}
		})
	}
}

func TestARedactedThinkingItemHoldsNoneOfItsData(t *testing.T) {
	// Scenario: Redacted thinking is marked
	// Fails when: the item of a redacted thinking block keeps its opaque data under any key, or the data is kept anywhere else in the content of the end entry, as if it were thinking that a person could read
	store := callStore(t)
	model := newRecordingModel(t, fullReply, nil)
	send(t, recordedLaunch(t, model.URL, store), plainRequest, nil)
	e := awaitEnd(t, store)
	marked := false
	for _, item := range thinkingItems(t, e) {
		marked = marked || string(item["redacted"]) == "true"
	}
	if !marked {
		t.Fatalf("the thinking list holds no item marked redacted, so the test cannot see where its data went:\n%s", e.Body)
	}
	if bytes.Contains(e.Body, []byte(redactedData)) {
		t.Fatalf("the content of the end entry holds the data of the redacted block:\n%s", e.Body)
	}
}

func TestTheThinkingOfAReplyKeepsItsOrderWithRedactedThinking(t *testing.T) {
	// Scenario: Redacted thinking is marked
	// Fails when: a thinking block next to a redacted one loses its text, is marked redacted itself, or the two items swap places
	store := callStore(t)
	model := newRecordingModel(t, fullReply, nil)
	send(t, recordedLaunch(t, model.URL, store), plainRequest, nil)
	b := decode[endBody](t, awaitEnd(t, store).Body)
	if len(b.Thinking) != 2 || b.Thinking[0].Text != "The sky scatters blue light most." || b.Thinking[0].Redacted || !b.Thinking[1].Redacted {
		t.Fatalf("the thinking list is %+v, want the thinking block, then the redacted one", b.Thinking)
	}
}

func TestAStreamedReplyGivesTheSameEntry(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: a streamed reply gives other thinking, text, tool calls, stop reason or usage in its end entry than the same reply given as one JSON object
	jsonStore, streamStore := callStore(t), callStore(t)
	model := newRecordingModel(t, fullReply, nil)
	send(t, recordedLaunch(t, model.URL, jsonStore), plainRequest, nil)
	streamCall(fullStream, false)(t, streamStore)

	fromJSON, fromStream := awaitEnd(t, jsonStore), awaitEnd(t, streamStore)
	if !jsonEqual(t, fromStream.Body, string(fromJSON.Body)) {
		t.Errorf("the content of the end entries differs:\nJSON   %s\nstream %s", fromJSON.Body, fromStream.Body)
	}
	j, s := decode[endAttrs](t, fromJSON.Attrs), decode[endAttrs](t, fromStream.Attrs)
	if s.StopReason != j.StopReason {
		t.Errorf("the stream gives the stop reason %q, the JSON reply %q", s.StopReason, j.StopReason)
	}
	if !jsonEqual(t, s.Usage, string(j.Usage)) {
		t.Errorf("the stream gives the usage %s, the JSON reply %s", s.Usage, j.Usage)
	}
}

func TestAStreamedReplyIsPutTogetherFromItsEvents(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the end entry of a stream does not join the deltas of each block (thinking, text, tool input), takes the signature delta as thinking, or does not lay the usage of message_delta over that of message_start
	store := callStore(t)
	streamCall(fullStream, false)(t, store)
	e := awaitEnd(t, store)
	wantBody := `{"thinking":[{"text":"The sky scatters blue light most."},{"redacted":true}],` +
		`"text":["Rayleigh scattering."],` +
		`"tool_calls":[{"id":"toolu_1","name":"search","input":{"q":"rayleigh"}}]}`
	b := decode[endBody](t, e.Body)
	got, _ := json.Marshal(b)
	want := decode[endBody](t, json.RawMessage(wantBody))
	wantJSON, _ := json.Marshal(want)
	if !jsonEqual(t, got, string(wantJSON)) {
		t.Errorf("the content of the stream's end entry is %s, want %s", e.Body, wantBody)
	}
	a := decode[endAttrs](t, e.Attrs)
	if a.StopReason != "tool_use" {
		t.Errorf("stop_reason is %q, want tool_use", a.StopReason)
	}
	if !jsonEqual(t, a.Usage, `{"input_tokens":12,"output_tokens":34}`) {
		t.Errorf("usage is %s, want {\"input_tokens\":12,\"output_tokens\":34}", a.Usage)
	}
}

func TestTheStoredReplyOfAStreamIsTheStreamText(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the stored reply of a stream is the reply put together as JSON, or the events re-encoded, and not the stream text byte for byte as it arrived
	store := callStore(t)
	sent := streamCall(fullStream, false)(t, store)
	a := decode[endAttrs](t, awaitEnd(t, store).Attrs)
	if a.Reply == nil || a.Reply.Digest != sha256Hex(sent) || a.Reply.Size != int64(len(sent)) {
		t.Fatalf("the end entry names the reply %+v, want digest %s and size %d of the stream text", a.Reply, sha256Hex(sent), len(sent))
	}
	if stored := storedBody(t, store, a.Reply); !bytes.Equal(stored, sent) {
		t.Fatalf("the stored reply is\n%s\nwant the stream text as it arrived:\n%s", stored, sent)
	}
}

func TestAnErrorReplyIsRecorded(t *testing.T) {
	for _, stream := range []string{"false", "true"} {
		t.Run("stream "+stream, func(t *testing.T) {
			// Scenario: An error reply is recorded
			// Fails when: an error reply (529, also to a call that asked for a stream) gives another status than error, another HTTP status than 529, or a reply digest that is not of its error body
			store := callStore(t)
			model := scriptedModel(t, 529, "application/json", []string{overloaded}, false)
			request := strings.Replace(plainRequest, `"stream":false`, `"stream":`+stream, 1)
			post(t, recordedLaunch(t, model.URL, store).URL+"/v1/messages", request)
			a := decode[endAttrs](t, awaitEnd(t, store).Attrs)
			if a.Status != "error" {
				t.Errorf("the end entry gives the status %q, want error", a.Status)
			}
			if a.HTTPStatus != 529 {
				t.Errorf("the end entry gives the HTTP status %d, want 529", a.HTTPStatus)
			}
			if a.Reply == nil || a.Reply.Digest != sha256Hex([]byte(overloaded)) {
				t.Fatalf("the end entry names the reply %+v, want the digest %s of the error body", a.Reply, sha256Hex([]byte(overloaded)))
			}
			if stored := storedBody(t, store, a.Reply); string(stored) != overloaded {
				t.Fatalf("the stored reply is %s, want the error body %s", stored, overloaded)
			}
		})
	}
}

func TestAModelAPIThatCannotBeReachedIsRecorded(t *testing.T) {
	// Scenario: A model API that cannot be reached is recorded
	// Fails when: a call to a model API that refuses the connection gives another status than error, or its end entry names a reply body
	store := callStore(t)
	status, _, _ := post(t, recordedLaunch(t, closedAddress(t), store).URL+"/v1/messages", plainRequest)
	if status != http.StatusBadGateway {
		t.Fatalf("the step got the status %d, want 502: the test needs the model API unreachable", status)
	}
	e := awaitEnd(t, store)
	if a := decode[endAttrs](t, e.Attrs); a.Status != "error" {
		t.Errorf("the end entry gives the status %q, want error", a.Status)
	}
	if reply, ok := endKeys(t, e)["reply"]; ok {
		t.Errorf("the end entry names the reply %s, want no reply body", reply)
	}
}

func TestARefusedToolCallIsRecorded(t *testing.T) {
	for _, name := range []string{"a refused tool in a JSON reply", "a refused tool in a stream"} {
		t.Run(name, func(t *testing.T) {
			// Scenario: A refused tool call is recorded
			// Fails when: a reply that calls a tool the step does not allow gives another status than refused (also when the proxy itself breaks off the stream), or its end entry does not name DangEval as refused_tool
			store := callStore(t)
			caseNamed(t, name).run(t, store)
			e := awaitEnd(t, store)
			if a := decode[endAttrs](t, e.Attrs); a.Status != "refused" {
				t.Errorf("the end entry gives the status %q, want refused", a.Status)
			}
			if tool := endKeys(t, e)["refused_tool"]; string(tool) != `"DangEval"` {
				t.Errorf("the end entry gives refused_tool %s, want \"DangEval\"", tool)
			}
		})
	}
}

func TestAStreamThatEndsEarlyIsRecorded(t *testing.T) {
	for _, name := range []string{"a stream that the model API breaks off", "a stream that ends before message_stop"} {
		t.Run(name, func(t *testing.T) {
			// Scenario: A stream that ends early is recorded
			// Fails when: a stream that ends before its message_stop event (broken off, or closed cleanly) gives another status than cut, or its stored reply is not the events that arrived
			store := callStore(t)
			sent := caseNamed(t, name).run(t, store)
			a := decode[endAttrs](t, awaitEnd(t, store).Attrs)
			if a.Status != "cut" {
				t.Errorf("the end entry gives the status %q, want cut", a.Status)
			}
			if a.Reply == nil {
				t.Fatal("the end entry names no reply, want the events that arrived")
			}
			if stored := storedBody(t, store, a.Reply); !bytes.Equal(stored, sent) {
				t.Fatalf("the stored reply is\n%s\nwant the events that arrived:\n%s", stored, sent)
			}
		})
	}
}

func TestEveryCallEndsWithAnEndEntryOfItsStatus(t *testing.T) {
	for _, c := range callCases {
		t.Run(c.name, func(t *testing.T) {
			// Scenario: Done when: a JSON reply and a stream of the same content give equal end entries, and each failed call has an end entry with its status
			// Fails when: a way a call can end leaves its start entry with no end entry of the same call id, or with more than one, or with an end entry of another status than its own
			store := callStore(t)
			c.run(t, store)
			awaitEnd(t, store)
			start := decode[startAttrs](t, only(t, store, callRun, EventModelCallStart).Attrs)
			end := decode[endAttrs](t, only(t, store, callRun, EventModelCallEnd).Attrs)
			if end.Call == "" || end.Call != start.Call {
				t.Errorf("the end entry names the call %q, want %q of its start entry", end.Call, start.Call)
			}
			if end.Status != c.status {
				t.Errorf("the end entry gives the status %q, want %s", end.Status, c.status)
			}
		})
	}
}

func TestOnlyErrorAndCutEntriesGiveAnErrorText(t *testing.T) {
	for _, c := range callCases {
		t.Run(c.name, func(t *testing.T) {
			// Scenario: Done when: a JSON reply and a stream of the same content give equal end entries, and each failed call has an end entry with its status
			// Fails when: an end entry of status error or cut gives no short error text, or one of status ok or refused gives one
			store := callStore(t)
			c.run(t, store)
			e := awaitEnd(t, store)
			raw, has := endKeys(t, e)["error"]
			want := c.status == "error" || c.status == "cut"
			if want {
				var text string
				if !has || json.Unmarshal(raw, &text) != nil || text == "" {
					t.Fatalf("the end entry of a %s call gives the error %s, want a short text", c.status, raw)
				}
				return
			}
			if has {
				t.Fatalf("the end entry of a %s call gives the error %s, want none", c.status, raw)
			}
		})
	}
}

func TestOnlyARefusedEntryNamesARefusedTool(t *testing.T) {
	for _, c := range callCases {
		if c.status == "refused" {
			continue // TestARefusedToolCallIsRecorded holds the other side
		}
		t.Run(c.name, func(t *testing.T) {
			// Scenario: A refused tool call is recorded
			// Fails when: an end entry of status ok, error or cut names a refused_tool
			store := callStore(t)
			c.run(t, store)
			if tool, ok := endKeys(t, awaitEnd(t, store))["refused_tool"]; ok {
				t.Fatalf("the end entry of a %s call names the refused tool %s, want none", c.status, tool)
			}
		})
	}
}

// bodyCopies counts the copies of a body in the body table. No interface of
// the store counts them, and the scenario is about what the store holds.
func bodyCopies(t *testing.T, store *SQLite, digest string) int {
	t.Helper()
	var n int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM bodies WHERE digest = ?`, digest).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTheSameBodyIsKeptOnce(t *testing.T) {
	// Scenario: The same body is kept once
	// Guard: S1 built the body table with INSERT OR IGNORE under the digest, so this holds before S3
	// Fails when: a request body sent a second time is stored as a second copy, makes the second call fail, or the second start entry names another digest than the first
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	send(t, l, plainRequest, nil)
	send(t, l, plainRequest, nil)

	entries, err := store.Journal(callRun)
	if err != nil {
		t.Fatal(err)
	}
	var digests []string
	for _, e := range entries {
		if e.Event == EventModelCallStart {
			a := decode[startAttrs](t, e.Attrs)
			if a.Request == nil {
				t.Fatal("a start entry names no request")
			}
			digests = append(digests, a.Request.Digest)
		}
	}
	want := sha256Hex([]byte(plainRequest))
	if len(digests) != 2 || digests[0] != want || digests[1] != want {
		t.Fatalf("the start entries name the requests %v, want two of %s", digests, want)
	}
	if n := bodyCopies(t, store, want); n != 1 {
		t.Fatalf("the store holds %d copies of the request body, want 1", n)
	}
}

func TestDifferentBodiesAreKeptApart(t *testing.T) {
	// Scenario: The same body is kept once
	// Guard: S1 keeps each body under the digest of its own bytes, so this holds before S3
	// Fails when: two calls with different request bodies share one digest or one stored copy, so one body reads back as the other
	store := callStore(t)
	model := newRecordingModel(t, thinkingReply, nil)
	l := recordedLaunch(t, model.URL, store)
	other := strings.Replace(plainRequest, "Why is the sky blue?", "Why is the sea blue?", 1)
	send(t, l, plainRequest, nil)
	send(t, l, other, nil)

	for _, body := range []string{plainRequest, other} {
		digest := sha256Hex([]byte(body))
		if n := bodyCopies(t, store, digest); n != 1 {
			t.Errorf("the store holds %d copies of the body %s, want 1", n, body)
			continue
		}
		if back := storedBody(t, store, &bodyRef{Digest: digest}); string(back) != body {
			t.Errorf("the body %s reads back as %s", digest, back)
		}
	}
}

// The cap on a streamed reply (fix round 1, F8). No scenario names the cap;
// these tests serve the requirement "The kernel records the reply of a model
// call". The JSON path keeps at most maxModelBody bytes of a reply, the
// first ones; a stream past the cap is kept the same way, and still gets its
// end entry. The test lowers maxModelBody to smallCap for its own run, so
// the stream is only a few KiB.

// smallCap is the cap on a body that the test of a stream past the cap sets.
const smallCap = 4 << 10

// padEvent is a server-sent event of one comment line of padding: a stream
// may hold it, and no parser of events reads it. With its line ends it is
// 1 KiB long.
var padEvent = ": " + strings.Repeat("x", 1<<10-4) + "\n\n"

// longStream writes fullStream with padding events after message_start, so
// that the whole stream is longer than maxModelBody, to w and returns its
// length.
func longStream(w io.Writer) (int64, error) {
	var n int64
	write := func(s string) error {
		k, err := io.WriteString(w, s)
		n += int64(k)
		return err
	}
	if err := write(fullStream[0]); err != nil {
		return n, err
	}
	for range maxModelBody/int64(len(padEvent)) + 2 {
		if err := write(padEvent); err != nil {
			return n, err
		}
	}
	for _, e := range fullStream[1:] {
		if err := write(e); err != nil {
			return n, err
		}
	}
	return n, nil
}

// longStreamModel stands in for a model API that answers every call with
// longStream.
func longStreamModel(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) //nolint:errcheck
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		longStream(w) //nolint:errcheck // the proxy has gone away
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sendDiscarding makes one model call through the launch and reads the
// reply to its end without keeping it.
func sendDiscarding(t *testing.T, l *ProxyLaunch, body string) {
	t.Helper()
	resp, err := http.Post(l.URL+"/v1/messages", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck // a broken reply is the proxy's to record
}

func TestAStreamPastTheCapKeepsOnlyTheCapOfItsBytes(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the proxy keeps the whole of a streamed reply longer than maxModelBody as its reply body, where the JSON path keeps only the first maxModelBody bytes, or the call gets no end entry
	was := maxModelBody
	t.Cleanup(func() { maxModelBody = was }) // the last cleanup: after the proxy has closed
	maxModelBody = smallCap
	store := callStore(t)
	sendDiscarding(t, recordedLaunch(t, longStreamModel(t).URL, store), streamRequest)

	a := decode[endAttrs](t, awaitEnd(t, store).Attrs)
	if a.Reply == nil || a.Reply.Size != maxModelBody {
		t.Fatalf("the end entry names the reply %+v, want the first %d bytes of the stream", a.Reply, maxModelBody)
	}
	first := sha256.New()
	longStream(&capped{w: first, left: maxModelBody}) //nolint:errcheck // capped ends the write at the cap
	if want := hex.EncodeToString(first.Sum(nil)); a.Reply.Digest != want {
		t.Fatalf("the stored reply has the digest %s, want %s of the first %d bytes of the stream", a.Reply.Digest, want, maxModelBody)
	}
}

// capped passes on the first left bytes written to it, and refuses the rest.
type capped struct {
	w    io.Writer
	left int64
}

func (c *capped) Write(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, io.ErrShortWrite
	}
	if int64(len(p)) > c.left {
		n, _ := c.w.Write(p[:c.left])
		c.left -= int64(n)
		return n, io.ErrShortWrite
	}
	n, err := c.w.Write(p)
	c.left -= int64(n)
	return n, err
}

// A stream past the cap (fix round 2, F48 and F49). The journal holds what
// the model saw, and the step sees only what the proxy passes on: a stream
// longer than maxModelBody is passed on to the engine only up to the cap and
// then broken off, the call ends with status error, the stored reply body is
// the bytes the engine got, and the end entry holds the content of those
// bytes and of no byte past them. Each test lowers maxModelBody to smallCap
// for its own run, as TestAStreamPastTheCapKeepsOnlyTheCapOfItsBytes does.

// lowerCap sets maxModelBody to smallCap for the rest of the test. Call it
// before the proxy starts, so that its cleanup runs after the proxy has
// closed.
func lowerCap(t *testing.T) {
	t.Helper()
	was := maxModelBody
	t.Cleanup(func() { maxModelBody = was })
	maxModelBody = smallCap
}

// textPastTheCap is a stream whose text block starts with "Rayleigh "
// within the cap, and whose second delta "scattering.", stop reason and
// output usage come after padding that goes past it. Only message_start,
// the start of the text block and its first delta lie within the cap.
func textPastTheCap() []string {
	parts := []string{
		sse("message_start", `{"type":"message_start","message":{"id":"msg_3","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":1}}}`),
		sse("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`),
		sse("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Rayleigh "}}`),
	}
	for range smallCap/len(padEvent) + 2 {
		parts = append(parts, padEvent)
	}
	return append(parts,
		sse("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"scattering."}}`),
		sse("content_block_stop", `{"type":"content_block_stop","index":0}`),
		sse("message_delta", `{"type":"message_delta","delta":{"type":"message_delta","stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":34}}`),
		sse("message_stop", `{"type":"message_stop"}`),
	)
}

func TestAStreamPastTheCapStoresTheBytesTheEngineGot(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the bytes that the engine gets of a stream longer than maxModelBody differ from the stored reply body, as when the proxy passes the whole stream on to the step but keeps only its first maxModelBody bytes
	lowerCap(t)
	store := callStore(t)
	_, got, _ := post(t, recordedLaunch(t, longStreamModel(t).URL, store).URL+"/v1/messages", streamRequest) // the proxy breaks the reply off
	a := decode[endAttrs](t, awaitEnd(t, store).Attrs)
	if a.Reply == nil {
		t.Fatalf("the end entry names no reply, want the %d bytes the engine got", len(got))
	}
	if stored := storedBody(t, store, a.Reply); string(stored) != got {
		t.Fatalf("the stored reply is %d bytes and the engine got %d bytes of the stream, want the same bytes", len(stored), len(got))
	}
}

func TestAStreamPastTheCapEndsAsAnErrorThatNamesTheCap(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the end entry of a stream longer than maxModelBody gives another status than error, or an error text that does not give the cap of maxModelBody bytes, so the record does not say that the reply was broken off at the cap
	lowerCap(t)
	store := callStore(t)
	sendDiscarding(t, recordedLaunch(t, longStreamModel(t).URL, store), streamRequest)
	e := awaitEnd(t, store)
	a := decode[endAttrs](t, e.Attrs)
	var text string
	if raw, ok := endKeys(t, e)["error"]; ok {
		json.Unmarshal(raw, &text) //nolint:errcheck // a text that is no string stays empty
	}
	if a.Status != "error" || !strings.Contains(text, strconv.FormatInt(smallCap, 10)) {
		t.Fatalf("the end entry gives the status %q and the error %q, want error and a text that gives the cap of %d bytes", a.Status, text, smallCap)
	}
}

func TestTheEndEntryOfAStreamPastTheCapHoldsOnlyWhatTheEngineGot(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Fails when: the end entry of a stream longer than maxModelBody holds a delta, a stop reason or a usage that came past the cap, which the engine never got, or leaves out the text that came within it
	lowerCap(t)
	store := callStore(t)
	model := scriptedModel(t, http.StatusOK, "text/event-stream", textPastTheCap(), false)
	sendDiscarding(t, recordedLaunch(t, model.URL, store), streamRequest)
	e := awaitEnd(t, store)
	b, a := decode[endBody](t, e.Body), decode[endAttrs](t, e.Attrs)
	if !slices.Equal(b.Text, []string{"Rayleigh "}) || a.StopReason != "" || !jsonEqual(t, a.Usage, `{"input_tokens":12,"output_tokens":1}`) {
		t.Fatalf("the end entry holds the text %q, the stop reason %q and the usage %s, want [\"Rayleigh \"], none and {\"input_tokens\":12,\"output_tokens\":1}: only what came within the cap", b.Text, a.StopReason, a.Usage)
	}
}

func TestAStreamOfExactlyTheCapPassesOnWholeAndEndsOK(t *testing.T) {
	// Scenario: A streamed reply gives the same entry
	// Guard: the proxy passes on and keeps a stream within the cap whole before the fix; this holds the boundary for the fix
	// Fails when: a stream exactly maxModelBody bytes long, which ends within the cap, is broken off, reaches the engine or the store shortened, or ends with another status than ok
	lowerCap(t)
	whole := strings.Join(fullStream, "")
	pad := ": " + strings.Repeat("x", smallCap-len(whole)-4) + "\n\n"
	parts := append([]string{fullStream[0], pad}, fullStream[1:]...)
	sent := strings.Join(parts, "")
	if len(sent) != smallCap {
		t.Fatalf("the stream is %d bytes, want exactly the cap of %d", len(sent), smallCap)
	}
	store := callStore(t)
	model := scriptedModel(t, http.StatusOK, "text/event-stream", parts, false)
	_, got, err := post(t, recordedLaunch(t, model.URL, store).URL+"/v1/messages", streamRequest)
	if err != nil || got != sent {
		t.Fatalf("the engine got %d bytes and the error %v, want the whole stream of %d bytes and no error", len(got), err, len(sent))
	}
	a := decode[endAttrs](t, awaitEnd(t, store).Attrs)
	if a.Status != "ok" || a.Reply == nil || string(storedBody(t, store, a.Reply)) != sent {
		t.Fatalf("the end entry gives the status %q and the reply %+v, want ok and the whole stream of %d bytes", a.Status, a.Reply, len(sent))
	}
}
