package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// FeedbackRecord is one feedback record in the format of the design (assumption A1).
type FeedbackRecord struct {
	Target  Target          `json:"target"`
	Kind    string          `json:"kind"`
	Scope   string          `json:"scope,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
	Reason  string          `json:"reason,omitempty"`
	Repeats string          `json:"repeats,omitempty"`
	Author  Author          `json:"author"`
	// Failed is the mark: the reason why the kernel did not find the
	// record's quote. Only the kernel sets it, for a comment from a page
	// (assumption A18).
	Failed string `json:"failed,omitempty"`
}

// Target is a part of an artifact, or a gate in a run.
type Target struct {
	Artifact string    `json:"artifact,omitempty"`
	Selector *Selector `json:"selector,omitempty"`
	Run      string    `json:"run,omitempty"`
	Step     string    `json:"step,omitempty"`
}

// Selector is a quote with optional context, or an item and a field.
type Selector struct {
	Quote  string `json:"quote,omitempty"`
	Prefix string `json:"prefix,omitempty"`
	Suffix string `json:"suffix,omitempty"`
	Item   string `json:"item,omitempty"`
	Field  string `json:"field,omitempty"`
}

// Author is the kind of the author, and for a model its role, model and run.
type Author struct {
	Kind  string `json:"kind"`
	Role  string `json:"role,omitempty"`
	Model string `json:"model,omitempty"`
	Run   string `json:"run,omitempty"`
}

// Kinds of a feedback record.
const (
	FeedbackComment    = "comment"
	FeedbackRating     = "rating"
	FeedbackCorrection = "correction"
	FeedbackAccept     = "accept"
	FeedbackAnswer     = "answer"
)

// Kinds of an author.
const (
	AuthorPerson = "person"
	AuthorModel  = "model"
)

// CheckRecord refuses a record that the topology and the artifact do not allow.
// It is pure: it reads no store and looks up no run. For a record on an
// artifact, Target.Artifact is the artifact's name in the topology's feedback
// block, and artifact holds its bytes. For a record on a gate, artifact is not
// read. Every error names the part that it refuses, and the same input gives
// the same error. A record that holds the mark is refused, because only the
// kernel sets it.
func CheckRecord(topo Topology, artifact []byte, rec FeedbackRecord) error {
	if rec.Failed != "" {
		return fmt.Errorf("feedback record: only the kernel sets the mark failed")
	}
	return checkRecord(topo, artifact, rec)
}

func checkRecord(topo Topology, artifact []byte, rec FeedbackRecord) error {
	if err := checkKind(rec.Kind); err != nil {
		return err
	}
	if err := checkAuthor(rec.Author); err != nil {
		return err
	}
	if rec.Scope != "" {
		if _, ok := topo.Feedback.Scopes[rec.Scope]; !ok {
			return fmt.Errorf("feedback record: scope %q is not declared (declared: %s)", rec.Scope, listOrNone(sortedKeys(topo.Feedback.Scopes)))
		}
	}
	t := rec.Target
	onGate := t.Run != "" || t.Step != ""
	if onGate && (t.Artifact != "" || t.Selector != nil) {
		return fmt.Errorf("feedback record: target names both a gate and an artifact")
	}
	if onGate {
		return checkGateRecord(topo, rec)
	}
	if t.Artifact == "" {
		return fmt.Errorf("feedback record: target names no artifact and no gate")
	}
	if rec.Kind == FeedbackAnswer {
		return fmt.Errorf("feedback record: kind %q targets a gate, not an artifact", FeedbackAnswer)
	}
	// A rating and an accept target the whole artifact. Their kind is checked
	// before the selector, so that a selector on them is refused for its kind
	// and not for a part that the artifact lacks.
	if t.Selector != nil {
		switch rec.Kind {
		case FeedbackRating:
			return fmt.Errorf("feedback record: a rating targets the whole artifact")
		case FeedbackAccept:
			return fmt.Errorf("feedback record: an accept targets the whole artifact, not a part of it")
		}
	}
	decl := topo.Feedback.Artifacts[t.Artifact]
	if err := checkSelector(decl, artifact, t); err != nil {
		return err
	}
	switch rec.Kind {
	case FeedbackComment:
		return checkComment(rec)
	case FeedbackRating:
		return checkRating(decl, rec)
	case FeedbackCorrection:
		return checkCorrection(decl, rec)
	default:
		return checkAccept(rec)
	}
}

// CheckPageRecord is CheckRecord for a record that a page hands in, with one
// exception (assumption A18). A comment whose quote the kernel does not find
// exactly once is kept with its quote, and the returned record holds the
// mark: Failed says why. Every other fault refuses the record. A mark that
// the page set is not kept: the kernel sets the mark from its own check. Like
// CheckRecord, it is pure.
func CheckPageRecord(topo Topology, artifact []byte, rec FeedbackRecord) (FeedbackRecord, error) {
	rec.Failed = ""
	err := checkRecord(topo, artifact, rec)
	var fault *quoteFault
	if err == nil || rec.Kind != FeedbackComment || !errors.As(err, &fault) {
		return rec, err
	}
	// The quote stopped the check before the comment's text was read.
	if err := checkComment(rec); err != nil {
		return rec, err
	}
	rec.Failed = fault.reason
	return rec, nil
}

// quoteFault is the error for a quote that is not in the artifact exactly
// once. Its reason becomes the mark of a comment from a page.
type quoteFault struct{ reason string }

func (e *quoteFault) Error() string { return "feedback record: " + e.reason }

func checkKind(kind string) error {
	switch kind {
	case FeedbackComment, FeedbackRating, FeedbackCorrection, FeedbackAccept, FeedbackAnswer:
		return nil
	}
	return fmt.Errorf("feedback record: kind %q is not one of comment, rating, correction, accept, answer", kind)
}

func checkAuthor(a Author) error {
	switch a.Kind {
	case "":
		return fmt.Errorf("feedback record: author kind is missing")
	case AuthorPerson:
		return nil
	case AuthorModel:
		var missing []string
		if a.Role == "" {
			missing = append(missing, "role")
		}
		if a.Model == "" {
			missing = append(missing, "model")
		}
		if a.Run == "" {
			missing = append(missing, "run")
		}
		if len(missing) > 0 {
			return fmt.Errorf("feedback record: an author of kind model needs its %s", strings.Join(missing, ", "))
		}
		return nil
	}
	return fmt.Errorf("feedback record: author kind %q is neither person nor model", a.Kind)
}

func checkGateRecord(topo Topology, rec FeedbackRecord) error {
	t := rec.Target
	if t.Run == "" || t.Step == "" {
		return fmt.Errorf("feedback record: a gate target needs a run and a step")
	}
	step, ok := topo.Step(t.Step)
	if !ok || step.Kind != KindGate {
		return fmt.Errorf("feedback record: step %q is not a gate of the run", t.Step)
	}
	switch rec.Kind {
	case FeedbackComment:
		return checkComment(rec)
	case FeedbackAnswer:
	default:
		return fmt.Errorf("feedback record: a record of kind %q targets an artifact, and only an answer or a comment targets a gate", rec.Kind)
	}
	var answer string
	if err := json.Unmarshal(rec.Value, &answer); err != nil || !slices.Contains(step.Answers, answer) {
		return fmt.Errorf("feedback record: the value of an answer to gate %q is one of %s", t.Step, listOrNone(step.Answers))
	}
	return nil
}

// checkSelector finds the part of the artifact that the target names.
func checkSelector(decl FeedbackArtifact, artifact []byte, t Target) error {
	s := t.Selector
	if s == nil {
		return nil
	}
	hasQuote := s.Quote != "" || s.Prefix != "" || s.Suffix != ""
	hasItem := s.Item != "" || s.Field != ""
	switch {
	case hasQuote && hasItem:
		return fmt.Errorf("feedback record: selector names both a quote and an item")
	case hasQuote:
		return checkQuote(artifact, *s)
	case hasItem:
		return checkItem(decl, artifact, t.Artifact, *s)
	}
	return fmt.Errorf("feedback record: selector names neither a quote nor an item")
}

func checkQuote(artifact []byte, s Selector) error {
	if s.Quote == "" {
		return fmt.Errorf("feedback record: selector has a prefix or a suffix and no quote")
	}
	n := countOverlapping(string(artifact), s.Prefix+s.Quote+s.Suffix)
	switch {
	case n == 0:
		return &quoteFault{fmt.Sprintf("quote %q is not in the artifact", s.Quote)}
	case n > 1 && s.Prefix == "" && s.Suffix == "":
		return &quoteFault{fmt.Sprintf("quote %q matches more than once, so it needs a prefix or a suffix", s.Quote)}
	case n > 1:
		return &quoteFault{fmt.Sprintf("quote %q with its prefix and suffix matches more than once", s.Quote)}
	}
	return nil
}

func countOverlapping(text, sub string) int {
	n := 0
	for i := 0; i+len(sub) <= len(text); i++ {
		if strings.HasPrefix(text[i:], sub) {
			n++
		}
	}
	return n
}

func checkItem(decl FeedbackArtifact, artifact []byte, name string, s Selector) error {
	if s.Item == "" || s.Field == "" {
		return fmt.Errorf("feedback record: an item selector needs an item and a field")
	}
	if !decl.Items.declared() {
		return fmt.Errorf("feedback record: item %q is not in artifact %q: the artifact declares no items", s.Item, name)
	}
	// UseNumber keeps a numeric key as the digits the artifact writes, so a
	// key of 7 digits or more does not turn into a float such as 1.2345678e+07.
	var doc any
	dec := json.NewDecoder(bytes.NewReader(artifact))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return fmt.Errorf("feedback record: artifact %q is not JSON, so it has no item %q", name, s.Item)
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("feedback record: artifact %q is not JSON, so it has no item %q", name, s.Item)
	}
	for _, part := range strings.Split(decl.Items.Path, ".") {
		obj, ok := doc.(map[string]any)
		if !ok {
			return fmt.Errorf("feedback record: item %q is not in artifact %q: the artifact has no array at path %q", s.Item, name, decl.Items.Path)
		}
		doc = obj[part]
	}
	list, ok := doc.([]any)
	if !ok {
		return fmt.Errorf("feedback record: item %q is not in artifact %q: the artifact has no array at path %q", s.Item, name, decl.Items.Path)
	}
	n := 0
	var match map[string]any
	for _, it := range list {
		obj, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if id, ok := obj[decl.Items.Key]; ok && fmt.Sprint(id) == s.Item {
			n++
			match = obj
		}
	}
	switch {
	case n == 0:
		return fmt.Errorf("feedback record: item %q is not in artifact %q", s.Item, name)
	case n > 1:
		return fmt.Errorf("feedback record: item %q is in artifact %q more than once", s.Item, name)
	}
	if _, ok := match[s.Field]; !ok {
		return fmt.Errorf("feedback record: item %q of artifact %q has no field %q", s.Item, name, s.Field)
	}
	return nil
}

func checkComment(rec FeedbackRecord) error {
	var text string
	if err := json.Unmarshal(rec.Value, &text); err != nil || strings.TrimSpace(text) == "" {
		return fmt.Errorf("feedback record: a comment needs a text as its value")
	}
	return nil
}

func checkRating(decl FeedbackArtifact, rec FeedbackRecord) error {
	var v struct {
		Rating string          `json:"rating"`
		Value  json.RawMessage `json:"value"`
	}
	dec := json.NewDecoder(bytes.NewReader(rec.Value))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil || v.Rating == "" {
		return fmt.Errorf(`feedback record: the value of a rating is {"rating": <name>, "value": <value>}`)
	}
	r, ok := decl.Ratings[v.Rating]
	if !ok {
		return fmt.Errorf("feedback record: rating %q is not declared for artifact %q (declared: %s)", v.Rating, rec.Target.Artifact, listOrNone(sortedKeys(decl.Ratings)))
	}
	disagrees := false
	reasonNeeded := ""
	if r.Thumbs {
		var word string
		if err := json.Unmarshal(v.Value, &word); err != nil || (word != "up" && word != "down") {
			return fmt.Errorf("feedback record: rating %q takes up or down", v.Rating)
		}
		disagrees = word == "down"
		reasonNeeded = fmt.Sprintf("feedback record: a reason is needed for rating %q of down", v.Rating)
	} else {
		var n int
		if err := json.Unmarshal(v.Value, &n); err != nil || isNull(v.Value) || n < r.Scale[0] || n > r.Scale[1] {
			return fmt.Errorf("feedback record: rating %q takes a whole number from %d to %d", v.Rating, r.Scale[0], r.Scale[1])
		}
		disagrees = n < r.Pass
		reasonNeeded = fmt.Sprintf("feedback record: a reason is needed for rating %q below its pass mark", v.Rating)
	}
	if disagrees && strings.TrimSpace(rec.Reason) == "" {
		return errors.New(reasonNeeded)
	}
	return nil
}

func checkCorrection(decl FeedbackArtifact, rec FeedbackRecord) error {
	s := rec.Target.Selector
	if s == nil {
		return fmt.Errorf("feedback record: a correction names a quote, or an item and a field")
	}
	var value string
	if err := json.Unmarshal(rec.Value, &value); err != nil || isNull(rec.Value) {
		return fmt.Errorf("feedback record: the value of a correction is a string")
	}
	if strings.TrimSpace(rec.Reason) == "" {
		return fmt.Errorf("feedback record: a reason is needed for a correction")
	}
	if s.Item == "" {
		return nil
	}
	allowed, ok := decl.Items.Fields[s.Field]
	if !ok {
		return fmt.Errorf("feedback record: field %q is not declared as correctable for artifact %q", s.Field, rec.Target.Artifact)
	}
	if !slices.Contains(allowed, value) {
		return fmt.Errorf("feedback record: value %q is not allowed for field %q (allowed: %s)", value, s.Field, strings.Join(allowed, ", "))
	}
	return nil
}

// isNull reports whether a JSON value is missing or null. Unmarshal of null
// into an int or a string succeeds and leaves the zero value.
func isNull(raw json.RawMessage) bool {
	v := bytes.TrimSpace(raw)
	return len(v) == 0 || string(v) == "null"
}

func checkAccept(rec FeedbackRecord) error {
	if !isNull(rec.Value) {
		return fmt.Errorf("feedback record: an accept carries no value")
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func listOrNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
