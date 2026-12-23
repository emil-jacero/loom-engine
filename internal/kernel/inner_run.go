package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// atOnce is how many inner runs of a visit may be at work at the same time.
func (s Step) atOnce() int { return 1 }

// openInside opens a visit of a workflow step: it works out what each inner
// run gets, and records it. The inner runs are started by moveInside. A step
// whose inputs cannot be made ends as invalid.
func (k *Kernel) openInside(run Run, step Step) (bool, error) {
	bundle, err := k.Store.Bundle(run)
	if err != nil {
		return false, err
	}
	inputs, err := innerInputs(step, bundle)
	if err != nil {
		if begun := k.Store.Begin(run, bundle); begun != nil {
			return k.leaveEnded(run, begun)
		}
		return k.leaveEnded(run, k.finish(run, Record{Outcome: Invalid, Error: err.Error()}))
	}
	return k.leaveEnded(run, k.Store.OpenInner(run, bundle, inputs))
}

// moveInside takes a run that is inside one step further: it starts the inner
// runs that may start, and ends the step when every inner run has ended.
func (k *Kernel) moveInside(run Run) (bool, error) {
	runs, err := k.Store.StartInner(run)
	if err != nil {
		return k.leaveEnded(run, err)
	}
	if open, waiting := countInner(runs); open > 0 || waiting > 0 {
		return true, nil
	}
	step, _ := run.Topology.Step(run.State)
	env, err := k.innerResult(step, runs)
	if err != nil {
		return false, err
	}
	if env.Outcome == Done {
		things, err := Handed(env, step, run.Topology.Kinds)
		if err == nil {
			refs, err := k.Artifacts.PutAll(things)
			if err != nil {
				return false, err
			}
			return k.leaveEnded(run, k.finish(run, Record{Outcome: Done, Output: env.Output, Artifacts: refs}))
		}
		env = Envelope{Outcome: Invalid, Error: strings.TrimPrefix(err.Error(), "envelope: ")}
	}
	return k.leaveEnded(run, k.finish(run, Record{Outcome: env.Outcome, Error: env.Error}))
}

// innerInputs returns the input of each inner run that a visit wants, from
// the bundle of the step.
func innerInputs(step Step, raw []byte) ([]json.RawMessage, error) {
	var b bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("bundle: %w", err)
	}
	fields := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(step.Inputs)) {
		value, ok, err := b.valueOf(step.Inputs[name].Take)
		if err != nil {
			return nil, err
		}
		if !ok {
			if name == InputQuestion {
				return nil, fmt.Errorf("the question of the inner run is %s, and there is none", step.Inputs[name])
			}
			continue // a run has no prompt when nobody gave one
		}
		fields[name] = textOf(value)
	}
	input, err := json.Marshal(fields)
	return []json.RawMessage{input}, err
}

// valueOf returns the thing that a take names from a bundle, as JSON: a file
// and an input are a JSON string.
func (b bundle) valueOf(t Take) (json.RawMessage, bool, error) {
	switch {
	case t.Input != "":
		var input map[string]json.RawMessage
		if err := json.Unmarshal(b.Input, &input); err != nil {
			return nil, false, fmt.Errorf("bundle: input: %w", err)
		}
		value, ok := input[t.Input]
		return value, ok, nil
	case t.Answer != "":
		answer, ok := b.Answers[t.Answer]
		if !ok {
			return nil, false, nil
		}
		value, err := json.Marshal(answer)
		return value, true, err
	}
	if file, ok := b.Files[t.Step][t.Name]; ok {
		value, err := json.Marshal(file.Content)
		return value, true, err
	}
	value, ok := members(b.Outputs[t.Step])[t.Name]
	return value, ok, nil
}

// textOf returns a JSON value as a text: a string as it is, and any other
// value as its JSON with no spaces.
func textOf(value json.RawMessage) string {
	var text string
	if json.Unmarshal(value, &text) == nil {
		return text
	}
	var out bytes.Buffer
	if json.Compact(&out, value) != nil {
		return string(value)
	}
	return out.String()
}

// innerResult is what a workflow step hands over once its inner runs have
// ended: what they delivered, or invalid with a list of those that did not
// deliver.
func (k *Kernel) innerResult(step Step, runs []InnerRun) (Envelope, error) {
	var failed []string
	delivered := make([]map[string]ArtifactRef, len(runs))
	for i, r := range runs {
		entries, err := k.Store.Journal(r.Run)
		if err != nil {
			return Envelope{}, err
		}
		if r.Status != Delivered {
			failed = append(failed, fmt.Sprintf("the run %s of the workflow %s ended as %s at %s: %s",
				r.Run, step.Inner.Topology.Name, r.Status, r.State, whyEnded(entries)))
			continue
		}
		if delivered[i], err = deliveredThings(entries); err != nil {
			return Envelope{}, err
		}
	}
	if len(failed) > 0 {
		return Envelope{Outcome: Invalid, Error: strings.Join(failed, "\n")}, nil
	}
	env := Envelope{Outcome: Done}
	output := map[string]json.RawMessage{}
	for i, things := range delivered {
		for _, name := range slices.Sorted(maps.Keys(things)) {
			if _, ok := step.give(name); !ok {
				continue
			}
			ref := things[name]
			content, err := os.ReadFile(k.Artifacts.Path(ref.Digest))
			if err != nil {
				return Envelope{}, fmt.Errorf("run %s: %s: %w", runs[i].Run, name, err)
			}
			if ref.Data {
				output[name] = content
				continue
			}
			env.Artifacts = append(env.Artifacts, Artifact{Name: name, MediaType: ref.MediaType, Content: string(content),
				Facts: ref.Facts, Why: fmt.Sprintf("The run %s inside this run delivered it: %s", runs[i].Run, ref.Why)})
		}
	}
	var err error
	env.Output, err = json.Marshal(output)
	return env, err
}

// deliveredThings returns what a run delivered, by name: the last thing with
// each name that one of its steps handed over. What a step wrote through a
// memory belongs to a project artifact and is not among them.
func deliveredThings(entries []Entry) (map[string]ArtifactRef, error) {
	things := map[string]ArtifactRef{}
	for _, e := range entries {
		if e.Event != EventStepEnd {
			continue
		}
		var body struct {
			Artifacts []ArtifactRef `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		for _, a := range body.Artifacts {
			if a.Memory == "" {
				things[a.Name] = a
			}
		}
	}
	return things, nil
}

// whyEnded says why a run ended without a delivery, for a person: who
// abandoned it and why, or how its last step ended.
func whyEnded(entries []Entry) string {
	var end struct {
		By     string `json:"by"`
		Reason string `json:"reason"`
	}
	if e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventRunEnd }); ok && json.Unmarshal(e.Attrs, &end) == nil && end.By != "" {
		if end.Reason != "" {
			return "a person ended it: " + end.Reason
		}
		return "a person ended it"
	}
	e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventStepEnd || e.Event == EventGateAnswer })
	if !ok {
		return "it had no step to run"
	}
	var attrs struct {
		Outcome string `json:"outcome"`
		Error   string `json:"error"`
		Answer  string `json:"answer"`
	}
	if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
		return errors.Join(errors.New("its last entry cannot be read"), err).Error()
	}
	switch {
	case e.Event == EventGateAnswer:
		return fmt.Sprintf("the answer at %s was %s", e.Step, attrs.Answer)
	case attrs.Error != "":
		return fmt.Sprintf("%s ended as %s: %s", e.Step, attrs.Outcome, attrs.Error)
	}
	return fmt.Sprintf("%s ended as %s", e.Step, attrs.Outcome)
}
