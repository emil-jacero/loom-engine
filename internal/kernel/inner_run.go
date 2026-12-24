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
// the bundle of the step: of one run, or with each of one run for every item.
func innerInputs(step Step, raw []byte) ([]json.RawMessage, error) {
	var b bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("bundle: %w", err)
	}
	items := []json.RawMessage{nil}
	if step.Each != nil {
		list, ok, err := b.valueOf(step.Each.Of)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("the list of the items is %s, and there is none", step.Each.Of)
		}
		if items, err = itemsOf(list); err != nil {
			return nil, fmt.Errorf("the list of the items is %s, which %w", step.Each.Of, err)
		}
	}
	inputs := make([]json.RawMessage, 0, len(items))
	for i, item := range items {
		if step.Each != nil && strings.TrimSpace(textOf(item)) == "" {
			return nil, fmt.Errorf("the item %d of %s is empty, and no run is started for it or for the others", i+1, step.Each.Of)
		}
		input, err := b.innerInput(step, item)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

// itemsOf returns the items of a list: the members of a JSON list, or the
// lines of a text that is no JSON list, without the empty ones.
func itemsOf(value json.RawMessage) ([]json.RawMessage, error) {
	var items []json.RawMessage
	if json.Unmarshal(value, &items) == nil && items != nil {
		return items, nil
	}
	var text string
	if json.Unmarshal(value, &text) != nil {
		return nil, errors.New("is no JSON list and no text")
	}
	if json.Unmarshal([]byte(text), &items) == nil && items != nil {
		return items, nil
	}
	items = nil
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			item, err := json.Marshal(line)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
	}
	return items, nil
}

// innerInput returns the input of the inner run for one item. item is nil for
// a step without each.
func (b bundle) innerInput(step Step, item json.RawMessage) (json.RawMessage, error) {
	fields := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(step.Inputs)) {
		if step.Inputs[name].Item {
			fields[name] = textOf(item)
			continue
		}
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
	if today, ok := members(b.Input)[InputToday]; ok {
		fields[InputToday] = textOf(today)
	}
	return json.Marshal(fields)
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
		if file.Content == nil {
			return nil, false, fmt.Errorf("%s is a file and no text", t)
		}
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
			which := ""
			if step.Each != nil {
				which = fmt.Sprintf("item %d (%s): ", r.Item, r.About(step))
			}
			failed = append(failed, fmt.Sprintf("%sthe run %s of the workflow %s ended as %s at %s: %s",
				which, r.Run, step.Inner.Topology.Name, r.Status, r.State, whyEnded(entries)))
			continue
		}
		if delivered[i], err = deliveredThings(entries); err != nil {
			return Envelope{}, err
		}
	}
	if len(failed) > 0 {
		if step.Each != nil {
			failed = slices.Insert(failed, 0, fmt.Sprintf("%d of %d inner runs were not delivered:", len(failed), len(runs)))
		}
		return Envelope{Outcome: Invalid, Error: strings.Join(failed, "\n")}, nil
	}
	if step.Each != nil {
		return k.innerLists(step, runs, delivered)
	}
	env := Envelope{Outcome: Done}
	output := map[string]json.RawMessage{}
	for i, things := range delivered {
		for _, name := range slices.Sorted(maps.Keys(things)) {
			if _, ok := step.give(name); !ok {
				continue
			}
			ref := things[name]
			art := Artifact{Name: name, MediaType: ref.MediaType, Facts: ref.Facts, Why: fmt.Sprintf("The run %s inside this run delivered it: %s", runs[i].Run, ref.Why)}
			if g, _ := step.give(name); !ref.Data && travelsAsFile(g.MediaType) {
				art.path = k.Artifacts.Path(ref.Digest)
				env.Artifacts = append(env.Artifacts, art)
				continue
			}
			content, err := os.ReadFile(k.Artifacts.Path(ref.Digest))
			if err != nil {
				return Envelope{}, fmt.Errorf("run %s: %s: %w", runs[i].Run, name, err)
			}
			if ref.Data {
				output[name] = content
				continue
			}
			art.Content = string(content)
			env.Artifacts = append(env.Artifacts, art)
		}
	}
	var err error
	env.Output, err = json.Marshal(output)
	return env, err
}

// innerLists is what a workflow step with each hands over: for a plain give a
// list with one member for each item, in the order of the items and null
// where the run has none, and for a give below a folder one file for each
// item, with the number of the item as its name.
func (k *Kernel) innerLists(step Step, runs []InnerRun, delivered []map[string]ArtifactRef) (Envelope, error) {
	env := Envelope{Outcome: Done}
	output := map[string][]json.RawMessage{}
	for _, g := range step.Gives {
		name := step.innerName(g)
		if name == g.Name {
			output[name] = make([]json.RawMessage, len(runs))
		}
		for i, r := range runs {
			ref, ok := delivered[i][name]
			if !ok {
				continue
			}
			art := Artifact{Name: fmt.Sprintf("%s/%d", name, r.Item), MediaType: ref.MediaType, Facts: ref.Facts,
				Why: fmt.Sprintf("The run %s for the item %d delivered it: %s", r.Run, r.Item, ref.Why)}
			if name != g.Name && travelsAsFile(g.MediaType) {
				art.path = k.Artifacts.Path(ref.Digest)
				env.Artifacts = append(env.Artifacts, art)
				continue
			}
			content, err := os.ReadFile(k.Artifacts.Path(ref.Digest))
			if err != nil {
				return Envelope{}, fmt.Errorf("run %s: %s: %w", r.Run, name, err)
			}
			if name != g.Name {
				art.Content = string(content)
				env.Artifacts = append(env.Artifacts, art)
				continue
			}
			if !json.Valid(content) {
				return Envelope{Outcome: Invalid, Error: fmt.Sprintf("the run %s delivered %q, which is no JSON", r.Run, name)}, nil
			}
			output[name][i] = content
		}
	}
	var err error
	env.Output, err = json.Marshal(output)
	return env, err
}

// About returns the start of the text of the item that an inner run is for,
// so that a person knows which one it is.
func (r InnerRun) About(step Step) string {
	var fields map[string]string
	json.Unmarshal(r.Input, &fields) //nolint:errcheck // the kernel wrote it, and an empty text is no harm
	for _, name := range boundInputs {
		if !step.Inputs[name].Item {
			continue
		}
		text := []rune(strings.Join(strings.Fields(fields[name]), " "))
		if len(text) > 60 {
			text = append(text[:60], []rune("...")...)
		}
		return string(text)
	}
	return ""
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
