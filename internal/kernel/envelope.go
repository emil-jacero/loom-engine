package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Envelope is what every step returns. It has no Dagger-specific field, so
// another runner can produce the same JSON.
type Envelope struct {
	Outcome       Outcome           `json:"outcome"`
	Output        json.RawMessage   `json:"output"`
	Artifacts     []Artifact        `json:"artifacts"`
	Conversations []json.RawMessage `json:"conversations"`
	ToolCalls     map[string]int    `json:"tool_calls"`
	Error         string            `json:"error"`
}

// Artifact is a file a step hands over, inline.
type Artifact struct {
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Content   string `json:"content"`
}

// ParseEnvelope checks what a launch printed. An error means the launch
// failed (ADR 0003). It is not an outcome.
func ParseEnvelope(data []byte) (Envelope, error) {
	var e Envelope
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&e); err != nil {
		return Envelope{}, fmt.Errorf("envelope: %w", err)
	}
	if dec.More() {
		return Envelope{}, errors.New("envelope: more than one JSON value")
	}
	if !e.Outcome.valid() {
		return Envelope{}, fmt.Errorf("envelope: unknown outcome %q", e.Outcome)
	}
	if e.Outcome == Done && !hasValue(e.Output) {
		return Envelope{}, errors.New("envelope: outcome done without an output")
	}
	return e, nil
}

func hasValue(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && !bytes.Equal(t, []byte("null"))
}
