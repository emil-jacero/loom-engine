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
// Why says why this revision was written, and it is required. Memory names
// the memory that the artifact is written through: the revision is then one
// of the project artifact that the run bound to that memory, and not one of
// the run's own artifact. CheckMemoryWrites checks the memory.
type Artifact struct {
	Name      string            `json:"name"`
	MediaType string            `json:"media_type"`
	Content   string            `json:"content"`
	Why       string            `json:"why"`
	Memory    string            `json:"memory,omitempty"`
	Facts     map[string]string `json:"-"` // stub of slice S5: not read yet
}

// ParseEnvelope checks what a launch printed. An error means the launch
// failed (principle 2). It is not an outcome. An artifact with a why that is
// empty or only spaces makes the envelope invalid. So does an artifact that
// holds the field slot, the old name of the field memory, whatever its value:
// the parser would otherwise ignore it and take the artifact as one of the
// run's own.
func ParseEnvelope(data []byte) (Envelope, error) {
	var e Envelope
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&e); err != nil {
		return Envelope{}, fmt.Errorf("envelope: %w", err)
	}
	if dec.More() {
		return Envelope{}, errors.New("envelope: more than one JSON value")
	}
	if name, ok := oldSlotField(data); ok {
		return Envelope{}, fmt.Errorf("envelope: artifact %q holds the field slot, which is now memory; name the memory in the field memory", name)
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

// oldSlotField returns the name of the first artifact that holds the field
// slot. It reads the field names, not the text, so the word slot in a name or
// a content is no field. The names match as the decoder of Artifact matches
// them, without regard to case. It is called on data that decoded as an
// Envelope.
func oldSlotField(data []byte) (string, bool) {
	var raw struct {
		Artifacts []map[string]json.RawMessage `json:"artifacts"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return "", false
	}
	for _, a := range raw.Artifacts {
		for key := range a {
			if strings.EqualFold(key, "slot") {
				var name string
				_ = json.Unmarshal(a["name"], &name)
				return name, true
			}
		}
	}
	return "", false
}

func hasValue(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && !bytes.Equal(t, []byte("null"))
}
