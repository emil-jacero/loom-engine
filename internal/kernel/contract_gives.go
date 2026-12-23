package kernel

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Handed returns the things that a step handed over in its envelope, as the
// artifacts to store: each member of the output, which is data, and each
// artifact, which is a file. An error means that the step handed over a thing
// that its gives do not declare, or with another media type, or with a value
// that does not fit a field of its kind, so the launch failed. The error names
// the thing. Each thing gets its kind and the values of its fields.
//
// A step with no gives is one of a run that was stored before steps declared
// them. It may hand over anything, and its output becomes no artifact.
func Handed(env Envelope, s Step, kinds map[string]KindDecl) ([]Artifact, error) {
	if s.Gives == nil {
		return env.Artifacts, nil
	}
	var things []Artifact
	if hasValue(env.Output) {
		data := members(env.Output)
		if data == nil {
			return nil, errors.New("envelope: the output is no JSON object, and each member of the output is a thing that the step gives")
		}
		for _, name := range slices.Sorted(maps.Keys(data)) {
			if slices.ContainsFunc(env.Artifacts, func(a Artifact) bool { return a.Name == name }) {
				return nil, fmt.Errorf("envelope: %q is a member of the output and an artifact too, and a name stands for one thing", name)
			}
			things = append(things, Artifact{Name: name, MediaType: JSONMediaType, Content: string(bytes.TrimSpace(data[name])),
				Why: fmt.Sprintf("The data %s that the step %s gave.", name, s.ID), Data: true})
		}
	}
	things = append(things, env.Artifacts...)
	for i, a := range things {
		g, ok := s.give(a.Name)
		if !ok {
			return nil, fmt.Errorf("envelope: the step %q handed over %q, which its gives do not declare (it gives: %s)", s.ID, a.Name, s.giveNames())
		}
		if !g.allows(a.MediaType) {
			return nil, fmt.Errorf("envelope: the step %q handed over %q with the media type %q, and its gives declare %q", s.ID, a.Name, a.MediaType, g.MediaType)
		}
		values, err := kinds[g.Kind].ReadFields([]byte(a.Content))
		if err != nil {
			return nil, fmt.Errorf("envelope: the step %q handed over %q of the kind %s: %w", s.ID, a.Name, g.Kind, err)
		}
		things[i].Kind, things[i].Fields = g.Kind, values
	}
	return things, nil
}
