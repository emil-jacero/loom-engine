package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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

// Artifact is a file a step hands over, inline. Each one adds a revision.
// Why says why this revision was written, and it is required. Slot names the
// slot that the artifact is written through: the revision is then one of the
// project artifact that the run bound to that slot, and not one of the run's
// own artifact. CheckSlotWrites checks the slot.
type Artifact struct {
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Content   string `json:"content"`
	Why       string `json:"why"`
	Slot      string `json:"slot,omitempty"`
	// Memory is a compile-only stub of slice S2 of slot-to-memory: the
	// kernel does not read it yet.
	Memory string `json:"memory,omitempty"`
}

// ParseEnvelope checks what a launch printed. An error means the launch
// failed (principle 2). It is not an outcome. An artifact with a why that is
// empty or only spaces makes the envelope invalid.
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
	for _, a := range e.Artifacts {
		if strings.TrimSpace(a.Why) == "" {
			return Envelope{}, fmt.Errorf("envelope: artifact %q has no why", a.Name)
		}
	}
	return e, nil
}

func hasValue(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && !bytes.Equal(t, []byte("null"))
}
