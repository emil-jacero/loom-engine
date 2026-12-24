package kernel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"slices"
)

// bundleFile is a file of an earlier step in the bundle: its media type and
// its content as text. One that is no text has no content here: Path is its
// place in the folder that the step gets, and Digest that of its bytes.
type bundleFile struct {
	MediaType string  `json:"media_type"`
	Content   *string `json:"content,omitempty"`
	Path      string  `json:"path,omitempty"`
	Digest    string  `json:"digest,omitempty"`
}

// takeInto fills the bundle of a step that declares its takes: with what the
// takes name, and with nothing else. A thing that is not there yet, such as
// the answer of a gate that nobody has answered, is left out. The things of a
// step are those of its last visit that ended as done.
func (s *SQLite) takeInto(b *bundle, r Run, step Step, entries []Entry) error {
	var input map[string]json.RawMessage
	if err := json.Unmarshal(r.Input, &input); err != nil {
		return fmt.Errorf("run %s: input: %w", r.ID, err)
	}
	bound, err := ReadBoundMemory(entries)
	if err != nil {
		return err
	}
	taken := map[string]json.RawMessage{}
	outputs := map[string]map[string]json.RawMessage{}
	var newest int64 // the seq of the answer in b.Answer
	for _, take := range step.Takes {
		switch {
		case take.Input != "":
			if value, ok := input[take.Input]; ok {
				taken[take.Input] = value
			}
		case take.Memory != "":
			m, ok := bound[take.Memory]
			if !ok {
				continue
			}
			if b.Memory == nil {
				b.Memory = map[string]bundleMemory{}
			}
			if b.Memory[take.Memory], err = s.readMemory(r.ID, take.Memory, m, r.Topology.Memory[take.Memory]); err != nil {
				return err
			}
		case take.Answer != "":
			e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventGateAnswer && e.Step == take.Answer })
			if !ok {
				continue
			}
			answer, err := readAnswer(e)
			if err != nil {
				return err
			}
			if b.Answers == nil {
				b.Answers = map[string]*bundleAnswer{}
			}
			b.Answers[take.Answer] = answer
			if e.Seq > newest {
				newest, b.Answer = e.Seq, answer
			}
		default:
			if err := s.takeThings(b, outputs, r.Topology, take, entries); err != nil {
				return err
			}
		}
	}
	for id, things := range outputs {
		if b.Outputs[id], err = json.Marshal(things); err != nil {
			return err
		}
	}
	b.Input, err = json.Marshal(taken)
	return err
}

// takeThings puts what the take names of the last done visit of its step into
// the bundle: a file into its files, and a member of the output into outputs,
// by step and name. A name that ends in /* takes everything below that folder.
func (s *SQLite) takeThings(b *bundle, outputs map[string]map[string]json.RawMessage, t Topology, take Take, entries []Entry) error {
	var failed error
	e, ok := lastEntry(entries, func(e Entry) bool {
		if e.Event != EventStepEnd || e.Step != take.Step {
			return false
		}
		outcome, err := outcomeOf(e)
		if err != nil {
			failed = err
		}
		return outcome == Done
	})
	if failed != nil || !ok {
		return failed
	}
	var body struct {
		Output    json.RawMessage `json:"output"`
		Artifacts []ArtifactRef   `json:"artifacts"`
	}
	if err := json.Unmarshal(e.Body, &body); err != nil {
		return fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	named := Give{Name: take.Name}
	for name, value := range members(body.Output) {
		if !named.matches(name) {
			continue
		}
		if outputs[take.Step] == nil {
			outputs[take.Step] = map[string]json.RawMessage{}
		}
		outputs[take.Step][name] = value
	}
	for _, a := range body.Artifacts {
		if a.Data || !named.matches(a.Name) {
			continue
		}
		file := bundleFile{MediaType: a.MediaType}
		if t.takesFile(take) {
			file.Path, file.Digest = path.Join("steps", take.Step, a.Name), a.Digest
		} else {
			content, err := os.ReadFile(s.Artifacts.Path(a.Digest))
			if err != nil {
				return fmt.Errorf("run %s: %s of the step %s: %w", b.Run, a.Name, take.Step, err)
			}
			text := string(content)
			file.Content = &text
		}
		if b.Files == nil {
			b.Files = map[string]map[string]bundleFile{}
		}
		if b.Files[take.Step] == nil {
			b.Files[take.Step] = map[string]bundleFile{}
		}
		b.Files[take.Step][a.Name] = file
	}
	return nil
}

// members returns the members of an output that is a JSON object, and none
// for any other output.
func members(output json.RawMessage) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	if !bytes.HasPrefix(bytes.TrimSpace(output), []byte("{")) || json.Unmarshal(output, &m) != nil {
		return nil
	}
	return m
}

// lastEntry returns the last entry of the journal that is wanted.
func lastEntry(entries []Entry, wanted func(Entry) bool) (Entry, bool) {
	for _, e := range slices.Backward(entries) {
		if wanted(e) {
			return e, true
		}
	}
	return Entry{}, false
}

// outcomeOf reads the outcome of the end record of a step.
func outcomeOf(e Entry) (Outcome, error) {
	var attrs struct {
		Outcome Outcome `json:"outcome"`
	}
	if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
		return "", fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	return attrs.Outcome, nil
}

// readAnswer reads the record of an answer at a gate.
func readAnswer(e Entry) (*bundleAnswer, error) {
	var attrs struct {
		Answer string                     `json:"answer"`
		Fields map[string]json.RawMessage `json:"fields"`
	}
	var body struct {
		Comment string `json:"comment"`
	}
	if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
		return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	if err := json.Unmarshal(e.Body, &body); err != nil {
		return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	return &bundleAnswer{Step: e.Step, Answer: attrs.Answer, Comment: body.Comment, Fields: attrs.Fields}, nil
}

// readMemory returns a bound memory with the content of its revision. A
// memory that is bound to no revision holds the name only, and one that is a
// file its place in the folder that the step gets.
func (s *SQLite) readMemory(run, name string, m BoundMemory, decl MemoryDecl) (bundleMemory, error) {
	if m.Empty() {
		return bundleMemory{BoundMemory: m, Content: new(string)}, nil
	}
	if decl.TravelsAsFile() {
		return bundleMemory{BoundMemory: m, Path: path.Join("memory", name)}, nil
	}
	content, err := os.ReadFile(s.Artifacts.Path(m.Digest))
	if err != nil {
		return bundleMemory{}, fmt.Errorf("run %s: memory %s: %s@%d: %w", run, name, m.Artifact, m.Revision, err)
	}
	text := string(content)
	return bundleMemory{BoundMemory: m, Content: &text}, nil
}
