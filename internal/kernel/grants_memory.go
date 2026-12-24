package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// A grant may read a value of a memory, so that a person says once, in the
// artifact that they bind to a run, which repo a step may read or which hosts
// it may reach (ADR 0046). {memory:repo/hosts} is the value at the JSON
// Pointer /hosts in the memory repo. The kernel puts the values in before the
// step is launched, so the gateway sees a grant like any other.

// memoryValue is the place of a value in a grant.
var memoryValue = regexp.MustCompile(`\{memory:([^/{}]+)((?:/[^/{}]+)+)\}`)

// memoryValueStart begins each entry that means to be one.
const memoryValueStart = "{memory"

// wholeMemoryValue reports whether an entry is one value of a memory and
// nothing else, as an entry of hosts has to be.
func wholeMemoryValue(entry string) bool {
	return memoryValue.FindString(entry) == entry && entry != ""
}

// memoriesOf returns the memories that the grants read, each once.
func memoriesOf(grants []Grant) []string {
	var names []string
	for _, g := range grants {
		for _, entry := range slices.Concat(g.On, g.Hosts) {
			for _, m := range memoryValue.FindAllStringSubmatch(entry, -1) {
				if !slices.Contains(names, m[1]) {
					names = append(names, m[1])
				}
			}
		}
	}
	return names
}

// checkGrantMemory refuses a grant that reads a memory in a way that could
// not work, or that could widen what the step may do: a memory that a step
// can write would let a model choose what it may reach.
func checkGrantMemory(t Topology) error {
	for _, s := range t.Steps {
		for _, g := range s.Grants {
			for _, entry := range slices.Concat(g.On, g.Hosts) {
				if strings.Contains(memoryValue.ReplaceAllString(entry, ""), memoryValueStart) {
					return fmt.Errorf("manifest: step %q: the grant entry %q names no value of a memory: write {memory:<name>/<field>}", s.ID, entry)
				}
			}
		}
		for _, name := range memoriesOf(s.Grants) {
			m, ok := t.Memory[name]
			switch {
			case !ok:
				return fmt.Errorf("manifest: step %q has a grant that reads the memory %q, which the workflow does not declare (declared memory: %s)", s.ID, name, namesOr(t.Memory, "none"))
			case m.Write:
				return fmt.Errorf("manifest: step %q has a grant that reads the memory %q, which a step can write: a step would choose what it may reach", s.ID, name)
			case m.TravelsAsFile():
				return fmt.Errorf("manifest: step %q has a grant that reads the memory %q, which is a file and no JSON", s.ID, name)
			case s.launched() && !slices.Contains(s.Takes, Take{Memory: name}):
				return fmt.Errorf("manifest: step %q has a grant that reads the memory %q, and does not take it: add {\"memory\": %q} to takes", s.ID, name, name)
			}
		}
	}
	return nil
}

// withMemory returns the grants with the values of the memories in them. read
// returns the content of a memory. A grant whose hosts are all left out by the
// memory is gone, and the step then has no way to a host.
func withMemory(grants []Grant, read func(memory string) (string, error)) ([]Grant, error) {
	if len(memoriesOf(grants)) == 0 {
		return grants, nil
	}
	contents := map[string]any{}
	value := func(memory, pointer string) (any, error) {
		content, ok := contents[memory]
		if !ok {
			text, err := read(memory)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal([]byte(text), &content); err != nil {
				return nil, fmt.Errorf("the memory %q is no JSON: %w", memory, err)
			}
			contents[memory] = content
		}
		return at(content, pointer), nil
	}
	var out []Grant
	for _, g := range grants {
		on := slices.Clone(g.On)
		for i, entry := range on {
			for _, m := range memoryValue.FindAllStringSubmatch(entry, -1) {
				v, err := value(m[1], m[2])
				if err != nil {
					return nil, err
				}
				text, ok := v.(string)
				if !ok || !plainThing(text) {
					return nil, fmt.Errorf("the memory %q has no plain name at %s, which a grant for the connection %q reads: it is a text with no space and none of * # { }", m[1], m[2], g.Connection)
				}
				on[i] = strings.ReplaceAll(on[i], m[0], text)
			}
		}
		g.On = on
		if len(g.Hosts) > 0 {
			var hosts []string
			for _, entry := range g.Hosts {
				m := memoryValue.FindStringSubmatch(entry)
				if m == nil {
					hosts = append(hosts, entry)
					continue
				}
				v, err := value(m[1], m[2])
				if err != nil {
					return nil, err
				}
				named, err := hostList(v)
				if err != nil {
					return nil, fmt.Errorf("the memory %q at %s: %w", m[1], m[2], err)
				}
				hosts = append(hosts, named...)
			}
			if g.Hosts = hosts; len(hosts) == 0 {
				continue
			}
		}
		out = append(out, g)
	}
	return out, nil
}

// plainThing reports whether a value names one thing and nothing more. With
// one of these signs it would cover more than the one thing, or a part of it.
func plainThing(text string) bool {
	return text != "" && !strings.ContainsAny(text, "*#{} \t\r\n")
}

// hostList reads a list of hosts. A value that is not there is an empty one.
func hostList(v any) ([]string, error) {
	if v == nil {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, errors.New("a list of hosts was expected, such as [\"pypi.org\"]")
	}
	var hosts []string
	for _, item := range list {
		host, ok := item.(string)
		if !ok {
			return nil, errors.New("a host is a text, such as \"pypi.org\"")
		}
		if err := CheckHost(host); err != nil {
			return nil, fmt.Errorf("the host %q %w", host, err)
		}
		hosts = append(hosts, host)
	}
	return hosts, nil
}

// GrantsWithMemory returns the topology with the values of the bound memories
// in the grants of its steps, so that they can be checked before a run
// starts. read returns the content of a memory of this workflow. The memory of
// an inner workflow is the one that its step binds to it.
func (t Topology) GrantsWithMemory(read func(memory string) (string, error)) (Topology, error) {
	t.Steps = slices.Clone(t.Steps)
	for i, s := range t.Steps {
		grants, err := withMemory(s.Grants, read)
		if err != nil {
			return Topology{}, fmt.Errorf("the grants of the step %s: %w", s.ID, err)
		}
		t.Steps[i].Grants = grants
		if s.Inner == nil {
			continue
		}
		inner := *s.Inner
		inner.Topology, err = inner.Topology.GrantsWithMemory(func(memory string) (string, error) {
			outer, ok := s.Memory[memory]
			if !ok {
				return "", fmt.Errorf("the step %s binds no memory %q of the inner workflow", s.ID, memory)
			}
			return read(outer)
		})
		if err != nil {
			return Topology{}, fmt.Errorf("step %s: %w", s.ID, err)
		}
		t.Steps[i].Inner = &inner
	}
	return t, nil
}

// grantsFromBundle returns the step with the values of its memories in its
// grants. The step takes these memories, so its bundle holds them.
func (s Step) grantsFromBundle(raw []byte) (Step, error) {
	if len(memoriesOf(s.Grants)) == 0 {
		return s, nil
	}
	var b struct {
		Memory map[string]bundleMemory `json:"memory"`
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return s, fmt.Errorf("bundle: %w", err)
	}
	var err error
	s.Grants, err = withMemory(s.Grants, func(memory string) (string, error) {
		m, ok := b.Memory[memory]
		if !ok || m.Content == nil {
			return "", fmt.Errorf("the memory %q is bound to nothing", memory)
		}
		return *m.Content, nil
	})
	return s, err
}

// asOuterGrants returns the grants of a step of an inner workflow as the
// outer workflow would write them: with the names that its own memories have.
func asOuterGrants(grants []Grant, bound map[string]string) ([]Grant, error) {
	for _, name := range memoriesOf(grants) {
		if bound[name] == "" {
			return nil, fmt.Errorf("has a grant that reads its memory %q, which this step does not bind", name)
		}
	}
	rename := func(entries []string) []string {
		out := slices.Clone(entries)
		for i, entry := range out {
			out[i] = memoryValue.ReplaceAllStringFunc(entry, func(v string) string {
				m := memoryValue.FindStringSubmatch(v)
				return "{memory:" + bound[m[1]] + m[2] + "}"
			})
		}
		return out
	}
	out := slices.Clone(grants)
	for i := range out {
		out[i].On, out[i].Hosts = rename(out[i].On), rename(out[i].Hosts)
	}
	return out, nil
}
