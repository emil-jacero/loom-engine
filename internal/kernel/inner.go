package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A workflow step starts a run inside the run: an inner run of another
// workflow. This file holds what a manifest says about it and the checks of
// that. The store of the inner runs is in inner_store.go, and what the kernel
// does with them in inner_run.go.

// Binding is what an input of an inner run gets: one source, as an entry of
// takes names it, or the item of each that the run is for.
type Binding struct {
	Take
	Item bool `json:"item,omitempty"`
}

// Each is the list of a workflow step that starts one inner run for every
// item. Limit is how many of those runs may be open at the same time. A run
// that waits at a gate is open.
type Each struct {
	Of    Take `json:"of"`
	Limit int  `json:"limit"`
}

// atOnce is how many inner runs of a visit may be open at the same time.
func (s Step) atOnce() int {
	if s.Each != nil {
		return s.Each.Limit
	}
	return 1
}

// innerName returns the name that a give of the step has in the inner
// workflow. With each, a give below a folder stands for one file of each run.
func (s Step) innerName(g Give) string {
	if s.Each == nil {
		return g.Name
	}
	return strings.TrimSuffix(g.Name, "/*")
}

// InnerWorkflow is the workflow of a workflow step, as it was when the outer
// run started. It is part of the stored topology, so that every inner run of
// the run starts from the same workflow, whatever happens to its folder.
type InnerWorkflow struct {
	Dir      string                  `json:"dir"`
	Digest   string                  `json:"digest"`
	Topology Topology                `json:"topology"`
	Modules  map[string]PinnedModule `json:"modules,omitempty"`
}

// sources returns what the step gets from the run: its takes, and for a
// workflow step its list, what it binds to the inputs of the inner run, and
// the day when a step inside takes it.
func (s Step) sources() []Take {
	if s.Asks != nil {
		return []Take{*s.Asks}
	}
	if s.Kind != KindWorkflow {
		return s.Takes
	}
	takes := []Take{}
	if s.Each != nil {
		takes = append(takes, s.Each.Of)
	}
	for _, name := range slices.Sorted(maps.Keys(s.Inputs)) {
		if b := s.Inputs[name]; !b.Item && !slices.Contains(takes, b.Take) {
			takes = append(takes, b.Take)
		}
	}
	today := Take{Input: InputToday}
	if s.Inner != nil && !slices.Contains(takes, today) &&
		slices.ContainsFunc(s.Inner.Topology.Steps, func(in Step) bool { return slices.Contains(in.sources(), today) }) {
		takes = append(takes, today)
	}
	return takes
}

// checkInner refuses a workflow step whose fields are not well formed by
// themselves. It names the step. What needs the inner workflow is checked by
// checkInside.
func (s Step) checkInner() error {
	if s.Kind != KindWorkflow {
		return nil
	}
	refuse := func(format string, args ...any) error {
		return fmt.Errorf("topology: step %q "+format, append([]any{s.ID}, args...)...)
	}
	if strings.TrimSpace(s.Workflow) == "" {
		return refuse("is a workflow step and names no workflow: workflow is the name of a workflow whose folder lies beside this one")
	}
	if s.Takes != nil {
		return refuse("is a workflow step and has takes: it says under inputs what the question and the prompt of the inner run are")
	}
	if s.Gives == nil {
		return refuse("declares no gives: a step hands over only what its gives name, and a step that hands over nothing declares an empty list")
	}
	if _, ok := s.Inputs[InputQuestion]; !ok {
		return refuse("binds no question: a run needs one, so inputs has a question")
	}
	usesItem := false
	for _, name := range slices.Sorted(maps.Keys(s.Inputs)) {
		if name == InputToday {
			return refuse("binds the input %q, and an inner run gets the day of its outer run by itself", name)
		}
		if !slices.Contains(boundInputs, name) {
			return refuse("binds the input %q, and a run has no such input (inputs: %s)", name, strings.Join(boundInputs, ", "))
		}
		if err := s.Inputs[name].check(); err != nil {
			return refuse("binds the input %q, which %w", name, err)
		}
		usesItem = usesItem || s.Inputs[name].Item
	}
	if err := checkGiveList(s); err != nil {
		return err
	}
	if s.Each == nil {
		if usesItem {
			return refuse("binds an item and has no each, which names the list of the items")
		}
		return nil
	}
	if err := s.Each.check(); err != nil {
		return refuse("has an each, which %w", err)
	}
	if !usesItem {
		return refuse("has an each and binds no item, so every one of its runs would be the same: an input is {\"item\": true}")
	}
	for _, g := range s.Gives {
		if !strings.HasSuffix(g.Name, "/*") && g.MediaType != JSONMediaType {
			return refuse("has an each and gives %q with the media type %q: a thing of all its runs is a list, with the media type %s, "+
				"or a file for each run, with the name %s/*", g.Name, g.MediaType, JSONMediaType, g.Name)
		}
	}
	return nil
}

// check refuses an each with no list and one with no limit.
func (e Each) check() error {
	if err := e.Of.check(); err != nil {
		return err
	}
	if e.Of.Memory != "" || e.Of.Answer != "" {
		return errors.New("takes its list from a memory or an answer: a list is an input of the run or a thing that a step gives")
	}
	if err := e.Of.checkOneThing(); err != nil {
		return err
	}
	if e.Limit < 1 {
		return errors.New("has no limit: limit is how many of the runs may be open at the same time, 1 or more")
	}
	return nil
}

// check refuses a binding that does not name one source of one thing.
func (b Binding) check() error {
	if b.Item {
		if b.Take != (Take{}) {
			return errors.New("names an item and a source, and it takes one of the two")
		}
		return nil
	}
	if err := b.Take.check(); err != nil {
		return err
	}
	return b.Take.checkOneThing()
}

// checkOneThing refuses a take that cannot stand for one text.
func (t Take) checkOneThing() error {
	if t.Memory != "" {
		return errors.New("names a memory: a memory of the inner workflow is bound under memory")
	}
	if strings.HasSuffix(t.Name, "/*") {
		return fmt.Errorf("names every thing below %q, and it takes one thing", strings.TrimSuffix(t.Name, "/*"))
	}
	return nil
}

// checkInside holds a workflow step against the workflow that it starts: a
// thing that the inner workflow does not give, a memory that one of the two
// does not have, a grant that the step does not have, and an inner workflow
// that reads a snapshot are refused. The error names the step and the thing.
func (t Topology) checkInside(s Step) error {
	inner := s.Inner.Topology
	refuse := func(format string, args ...any) error {
		return fmt.Errorf("workflow: step %q starts the workflow %q, "+format, append([]any{s.ID, inner.Name}, args...)...)
	}
	if inner.Snapshot != nil {
		return refuse("which reads a snapshot, and such a workflow cannot run inside another one yet")
	}
	for _, g := range s.Gives {
		if s.Each != nil && !strings.HasSuffix(g.Name, "/*") && len(t.Kinds[g.Kind].Fields) > 0 {
			return refuse("and gives %q with the kind %q, which has fields: with each it is a list, and a list has no fields. A file for each run, %s/*, has them", g.Name, g.Kind, g.Name)
		}
		g.Name = s.innerName(g)
		if err := givesInside(inner, g); err != nil {
			return refuse("and %w", err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(s.Memory)) {
		in, ok := inner.Memory[name]
		if !ok {
			return refuse("which declares no memory %q (declared memory: %s)", name, namesOr(inner.Memory, "none"))
		}
		out, ok := t.Memory[s.Memory[name]]
		if !ok {
			return refuse("and binds its memory %q to %q, which this workflow does not declare (declared memory: %s)", name, s.Memory[name], namesOr(t.Memory, "none"))
		}
		if !in.reads(out) {
			return refuse("whose memory %q takes %s, and this workflow declares %q for %s", name, in.takesWhat(), s.Memory[name], out.takesWhat())
		}
		if in.Write && !out.reads(in) {
			return refuse("which writes %s to its memory %q, and this workflow declares %q for %s", in.takesWhat(), name, s.Memory[name], out.takesWhat())
		}
		if in.Write && s.Each != nil {
			return refuse("which writes to its memory %q, for every item of a list: each run starts from the same revision, so only what the last one writes would count", name)
		}
		if in.Write && !out.Write {
			return refuse("which writes to its memory %q, and this workflow declares %q without write", name, s.Memory[name])
		}
	}
	for _, in := range inner.Steps {
		grants, err := asOuterGrants(in.Grants, s.Memory)
		if err != nil {
			return refuse("whose step %q %w", in.ID, err)
		}
		if err := grantsWithin(grants, s.Grants); err != nil {
			return refuse("whose step %q %w: an inner run has at most the grants of the step that starts it", in.ID, err)
		}
	}
	return nil
}

// givesInside refuses a give of a workflow step that no step of the inner
// workflow gives.
func givesInside(inner Topology, g Give) error {
	other := ""
	var all []string
	for _, s := range inner.Steps {
		for _, in := range s.Gives {
			if in.Name != g.Name {
				all = append(all, in.Name)
				continue
			}
			if g.allows(in.MediaType) || in.allows(g.MediaType) {
				if travelsAsFile(g.MediaType) != travelsAsFile(in.MediaType) {
					return fmt.Errorf("gives %q with the media type %q, which is %q there: one of them is a file and the other a text, so give it the same media type", g.Name, g.MediaType, in.MediaType)
				}
				return nil
			}
			other = in.MediaType
		}
	}
	if other != "" {
		return fmt.Errorf("gives %q with the media type %q, which has the media type %q there", g.Name, g.MediaType, other)
	}
	slices.Sort(all)
	return fmt.Errorf("gives %q, which no step there gives (they give: %s)", g.Name, strings.Join(slices.Compact(all), ", "))
}

// grantsWithin refuses the first thing that the inner grants allow and the
// outer ones do not.
//
// {run} in the grants of a workflow step stands for the run inside that uses
// the grant, because the step itself reaches nothing. So the two are compared
// as they are written.
func grantsWithin(inner, outer []Grant) error {
	for _, g := range inner {
		for _, host := range g.Hosts {
			if !slices.ContainsFunc(outer, func(o Grant) bool { return slices.Contains(o.Hosts, host) }) {
				return fmt.Errorf("may read from the host %q, and this step may not", host)
			}
		}
		for _, act := range g.Acts {
			for _, on := range g.On {
				if !slices.ContainsFunc(outer, func(o Grant) bool {
					return o.Connection == g.Connection && slices.Contains(o.Acts, act) && coversPattern(o.On, on)
				}) {
					return fmt.Errorf("may do the act %s on %q through the connection %q, and this step may not", act, on, g.Connection)
				}
			}
		}
	}
	return nil
}

// coversPattern reports whether one of the patterns covers everything that
// the pattern on covers.
func coversPattern(patterns []string, on string) bool {
	start, open := strings.CutSuffix(on, "*")
	return slices.ContainsFunc(patterns, func(p string) bool {
		if !open {
			return patternCovers(p, on)
		}
		if limit, ok := strings.CutSuffix(p, "*"); ok {
			return strings.HasPrefix(start, limit)
		}
		return strings.HasPrefix(start, p+"#")
	})
}

// codeDigest returns the digest of the code of a local module: of its folder
// and of each local package that its pyproject.toml names.
func codeDigest(module string) (string, error) {
	deps, err := pyprojectLocalPathDeps(module)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, dir := range append([]string{module}, deps...) {
		digest, err := DirDigest(dir)
		if err != nil {
			return "", err
		}
		fmt.Fprintln(h, digest)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// moduleChanged says that the module of a step of an inner run is not the one
// that it was when the outer run started. Loom keeps no copy of a local
// module. So without this check two items of one list could get two versions
// of one program, and nobody would see it.
func (s Step) moduleChanged() error {
	if s.ModuleDigest == "" {
		return nil
	}
	now, err := codeDigest(s.Module)
	if err != nil {
		return fmt.Errorf("the module of the step cannot be read as it was when the outer run started: %w", err)
	}
	if now != s.ModuleDigest {
		return fmt.Errorf("the module %s has changed since the outer run started, and every inner run gets the same program: start the outer run again", s.Module)
	}
	return nil
}

// UnboundMemory returns a line for each memory of an inner workflow that its
// workflow step does not bind: the inner runs start without it.
func (t Topology) UnboundMemory() []string {
	var out []string
	for _, s := range t.Steps {
		if s.Inner == nil {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(s.Inner.Topology.Memory)) {
			if _, ok := s.Memory[name]; !ok {
				out = append(out, fmt.Sprintf("step %q does not bind the memory %q of the workflow %q, so its runs start without it", s.ID, name, s.Inner.Topology.Name))
			}
		}
	}
	return out
}

// findWorkflow returns the folder of the workflow with this name beside the
// workflow folder dir: the folder with that name, as loom start finds it, or
// else the one folder whose workflow.json has the name.
func findWorkflow(dir, name string) (string, error) {
	root := filepath.Dir(dir)
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	var found, known []string
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(root, e.Name(), "workflow.json"))
		if err != nil {
			continue
		}
		if e.Name() == name {
			return filepath.Join(root, name), nil
		}
		var m struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(data, &m) != nil {
			continue // it is not the workflow that is asked for, or loom check says so there
		}
		known = append(known, e.Name())
		if m.Name == name {
			found = append(found, e.Name())
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("there is no workflow %q beside it in %s (folders: %s)", name, root, strings.Join(known, ", "))
	case 1:
		return filepath.Join(root, found[0]), nil
	}
	return "", fmt.Errorf("the folders %s in %s all hold a workflow with the name %q: name the folder", strings.Join(found, " and "), root, name)
}
