package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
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

// Artifact is a file a step hands over. Each one adds a revision. A text
// stands in Content. A file that is no text lies in the folder that the step
// returned, and its artifact has no content (readFolder).
// Why says why this revision was written, and it is required. Memory names
// the memory that the artifact is written through: the revision is then one
// of the project artifact that the run bound to that memory, and not one of
// the run's own artifact. CheckMemoryWrites checks the memory, and
// CheckLoomNames the name of an artifact of the run's own.
type Artifact struct {
	Name      string            `json:"name"`
	MediaType string            `json:"media_type"`
	Content   string            `json:"content"`
	Why       string            `json:"why"`
	Memory    string            `json:"memory,omitempty"`
	Facts     map[string]string `json:"-"` // read from the key facts by ParseEnvelope
	Data      bool              `json:"-"` // a member of the output, set by Handed
	Kind      string            `json:"-"` // the kind that the gives of the step declare, set by Handed
	Fields    []FieldValue      `json:"-"` // the values of the fields of the kind, set by Handed

	noContent bool   // the envelope has no key content for it, set by ParseEnvelope
	path      string // where the file lies that holds its content, for one that is no text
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
	if err := readFacts(data, e.Artifacts); err != nil {
		return Envelope{}, err
	}
	markNoContent(data, e.Artifacts)
	return e, nil
}

// markNoContent marks each artifact that has no key content. It is called on
// data that decoded as an Envelope, and arts is the artifacts of that decoding.
func markNoContent(data []byte, arts []Artifact) {
	var raw struct {
		Artifacts []map[string]json.RawMessage `json:"artifacts"`
	}
	if json.Unmarshal(data, &raw) != nil || len(raw.Artifacts) != len(arts) {
		return
	}
	for i, fields := range raw.Artifacts {
		arts[i].noContent = true
		for key, value := range fields {
			if strings.EqualFold(key, "content") && hasValue(value) {
				arts[i].noContent = false
			}
		}
	}
}

// readFacts reads the key facts of each artifact into its field Facts and
// checks the facts. It reads the raw values, so that a value that is no
// string is refused with a reason that names the artifact and the fact, and
// not with the decoder's own error. The key matches as the decoder matches
// it, without regard to case. It is called on data that decoded as an
// Envelope, and arts is the artifacts of that decoding.
func readFacts(data []byte, arts []Artifact) error {
	var raw struct {
		Artifacts []map[string]json.RawMessage `json:"artifacts"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	for i, fields := range raw.Artifacts {
		if i >= len(arts) {
			break
		}
		for key, text := range fields {
			if !strings.EqualFold(key, "facts") {
				continue
			}
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(text, &obj); err != nil {
				return fmt.Errorf("envelope: artifact %q: facts must be an object that maps a name to a text", arts[i].Name)
			}
			if len(obj) == 0 {
				break
			}
			facts := make(map[string]string, len(obj))
			for _, name := range slices.Sorted(maps.Keys(obj)) {
				var value string
				if err := json.Unmarshal(obj[name], &value); err != nil || bytes.Equal(bytes.TrimSpace(obj[name]), []byte("null")) {
					return fmt.Errorf("envelope: artifact %q: fact %q: the value must be text", arts[i].Name, name)
				}
				facts[name] = value
			}
			if err := CheckFacts(facts); err != nil {
				return fmt.Errorf("envelope: artifact %q: %w", arts[i].Name, err)
			}
			arts[i].Facts = facts
			break
		}
	}
	return nil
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
