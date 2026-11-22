package kernel

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// modelStandIn stands in for the Anthropic Messages API in tests. Reply k
// answers request k, and the last reply answers every later request.
type modelStandIn struct {
	*httptest.Server
	mu       sync.Mutex
	requests []standInRequest
	replies  []standInReply
}

type standInRequest struct {
	Header http.Header
	Body   map[string]json.RawMessage
}

// standInReply is a text, or a call to Tool with Input as its arguments.
// Input is JSON, and an empty Input means no arguments. Stop is the reply's
// stop reason when it is not the usual one: "max_tokens" is a cut-off reply.
type standInReply struct {
	Text  string
	Tool  string
	Input string
	Stop  string
}

func newModelStandIn(t *testing.T, replies ...standInReply) *modelStandIn {
	t.Helper()
	m := &modelStandIn{replies: replies}
	m.Server = httptest.NewServer(http.HandlerFunc(m.serve))
	t.Cleanup(m.Close)
	return m
}

func (m *modelStandIn) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]json.RawMessage
	json.Unmarshal(raw, &body) //nolint:errcheck
	m.mu.Lock()
	n := len(m.requests)
	m.requests = append(m.requests, standInRequest{Header: r.Header.Clone(), Body: body})
	reply := m.replies[min(n, len(m.replies)-1)]
	m.mu.Unlock()

	block := map[string]any{"type": "text", "text": reply.Text}
	stop := "end_turn"
	input := reply.Input
	if input == "" {
		input = "{}"
	}
	if reply.Tool != "" {
		block = map[string]any{"type": "tool_use", "id": fmt.Sprintf("toolu_%d", n), "name": reply.Tool, "input": json.RawMessage(input)}
		stop = "tool_use"
	}
	if reply.Stop != "" {
		stop = reply.Stop
	}
	usage := map[string]int{"input_tokens": 3, "output_tokens": 2}
	message := map[string]any{"id": fmt.Sprintf("msg_%d", n), "type": "message", "role": "assistant", "model": "stand-in",
		"content": []any{block}, "stop_reason": stop, "stop_sequence": nil, "usage": usage}
	if string(body["stream"]) != "true" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(message) //nolint:errcheck
		return
	}

	// A streamed reply: each event is written and flushed on its own, as the
	// real API does.
	start := map[string]any{"type": "text", "text": ""}
	delta := map[string]any{"type": "text_delta", "text": reply.Text}
	if reply.Tool != "" {
		// As the real API streams it: the block starts with an empty input,
		// and the arguments follow as text.
		start = map[string]any{"type": "tool_use", "id": block["id"], "name": reply.Tool, "input": map[string]any{}}
		delta = map[string]any{"type": "input_json_delta", "partial_json": input}
	}
	opening := map[string]any{"id": message["id"], "type": "message", "role": "assistant", "model": "stand-in",
		"content": []any{}, "stop_reason": nil, "stop_sequence": nil, "usage": usage}
	events := []struct {
		name string
		data map[string]any
	}{
		{"message_start", map[string]any{"type": "message_start", "message": opening}},
		{"content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": start}},
		{"content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": delta}},
		{"content_block_stop", map[string]any{"type": "content_block_stop", "index": 0}},
		{"message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": stop, "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 2}}},
		{"message_stop", map[string]any{"type": "message_stop"}},
	}
	w.Header().Set("Content-Type", "text/event-stream")
	for _, e := range events {
		data, _ := json.Marshal(e.data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.name, data)
		w.(http.Flusher).Flush()
	}
}

func (m *modelStandIn) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.requests)
}

// request returns request i as the stand-in received it.
func (m *modelStandIn) request(t *testing.T, i int) standInRequest {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if i >= len(m.requests) {
		t.Fatalf("the model API got %d requests, want request %d", len(m.requests), i)
	}
	return m.requests[i]
}

// tools returns the names of the tools in a request, or nil if it has none.
func (r standInRequest) tools(t *testing.T) []string {
	t.Helper()
	raw, ok := r.Body["tools"]
	if !ok {
		return nil
	}
	var tools []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &tools); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}
