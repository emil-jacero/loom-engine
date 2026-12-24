// Package manifesttest helps the tests that need a workflow manifest and are
// not about what its steps take in and give out. Only tests import it.
package manifesttest

import (
	"bytes"
	"encoding/json"
	"path"
	"slices"
	"strings"
)

type object = map[string]any

// Declare returns the manifest with takes and gives for each agent step that
// has none. Such a step gives what the envelopes of its module hand over, and
// takes everything that there is to take: both inputs of a run, each memory,
// and the answer of each gate and the things of each step that can run before
// it. envelopes holds what a stand-in answers for a module, by the last part
// of the path of the module. A text that is no manifest comes back as it is.
func Declare(manifest string, envelopes map[string][]string) string {
	var m object
	if json.Unmarshal([]byte(manifest), &m) != nil {
		return manifest
	}
	steps, ok := m["steps"].(object)
	if !ok {
		return manifest
	}
	var open []object // the steps that get their takes here
	for _, id := range sorted(steps) {
		s, ok := steps[id].(object)
		if !ok || (s["kind"] != "agent" && s["kind"] != "process") {
			continue
		}
		if _, ok := s["gives"]; !ok {
			module, _ := s["module"].(string)
			s["gives"] = given(envelopes[path.Base(module)])
		}
		if _, ok := s["takes"]; !ok {
			open = append(open, s)
		}
	}
	if len(open) == 0 && !changed(manifest, m) {
		return manifest
	}
	for _, s := range open {
		takes := []object{{"input": "question"}, {"input": "prompt"}}
		if memory, ok := m["memory"].(object); ok {
			for _, name := range sorted(memory) {
				takes = append(takes, object{"memory": name})
			}
		}
		for _, id := range sorted(steps) {
			from, ok := steps[id].(object)
			if !ok || !leadsTo(steps, id, s) {
				continue
			}
			if from["kind"] == "gate" {
				takes = append(takes, object{"answer": id})
			}
			for _, name := range names(from["gives"]) {
				takes = append(takes, object{"step": id, "name": name})
			}
		}
		s["takes"] = takes
	}
	out, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	return string(out)
}

// changed reports whether m is another value than the manifest holds.
func changed(manifest string, m object) bool {
	var was object
	if json.Unmarshal([]byte(manifest), &was) != nil {
		return true
	}
	a, _ := json.Marshal(was)
	b, _ := json.Marshal(m)
	return !bytes.Equal(a, b)
}

// given returns the gives of a step whose launches print these envelopes.
func given(envelopes []string) []object {
	types := map[string]string{}
	add := func(name, mediaType string) {
		mediaType, _, _ = strings.Cut(strings.ToLower(mediaType), ";")
		if had, ok := types[name]; (ok && had != mediaType) || !strings.Contains(mediaType, "/") {
			mediaType = "*/*"
		}
		types[name] = mediaType
	}
	for _, text := range envelopes {
		var e struct {
			Output    json.RawMessage `json:"output"`
			Artifacts []struct {
				Name      string `json:"name"`
				MediaType string `json:"media_type"`
			} `json:"artifacts"`
		}
		if json.Unmarshal([]byte(text), &e) != nil {
			continue
		}
		var output object
		if json.Unmarshal(e.Output, &output) == nil {
			for name := range output {
				add(name, "application/json")
			}
		}
		for _, a := range e.Artifacts {
			// The names of Loom cannot be declared, so a step that hands one
			// over does it undeclared.
			if a.Name != "" && a.Name != "question" && a.Name != "prompt" && a.Name != "snapshot" {
				add(a.Name, a.MediaType)
			}
		}
	}
	gives := []object{}
	for _, name := range sorted(types) {
		gives = append(gives, object{"name": name, "media_type": types[name]})
	}
	return gives
}

func names(gives any) []string {
	var out []string
	switch list := gives.(type) {
	case []object:
		for _, g := range list {
			out = append(out, g["name"].(string))
		}
	case []any:
		for _, g := range list {
			if g, ok := g.(object); ok {
				if name, ok := g["name"].(string); ok {
					out = append(out, name)
				}
			}
		}
	}
	return out
}

// leadsTo reports whether a run can go from the step id to the step to.
func leadsTo(steps object, id string, to object) bool {
	seen := map[string]bool{}
	queue := []string{id}
	for len(queue) > 0 {
		s, _ := steps[queue[0]].(object)
		queue = queue[1:]
		on, _ := s["on"].(object)
		for _, target := range on {
			next, _ := target.(string)
			if s, ok := steps[next].(object); ok && !seen[next] {
				if same(s, to) {
					return true
				}
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}

// same reports whether two maps are one and the same map.
func same(a, b object) bool {
	const mark = "\x00mark"
	a[mark] = true
	defer delete(a, mark)
	_, ok := b[mark]
	return ok
}

func sorted[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
