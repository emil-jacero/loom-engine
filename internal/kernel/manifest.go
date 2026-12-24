package kernel

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	cuejson "cuelang.org/go/encoding/json"
)

//go:embed schema/workflow.cue
var workflowSchema []byte

type rawManifest struct {
	Schema   string                `json:"schema"`
	Name     string                `json:"name"`
	Entry    string                `json:"entry"`
	Steps    map[string]Step       `json:"steps"`
	Feedback Feedback              `json:"feedback"`
	Memory   map[string]MemoryDecl `json:"memory"`
	Snapshot *Snapshot             `json:"snapshot"`
	Kinds    map[string]KindDecl   `json:"kinds"`
}

// ParseManifest validates a loom.workflow/v1 JSON manifest against the
// embedded CUE schema and graph rules and returns its Topology.
//
// A workflow whose steps are a list is the legacy form of a topology. The
// kernel refuses it and names the form. When the schema refuses a manifest, a
// gate whose form breaks a rule of the gate kinds, and a list of methods of
// an artifact that breaks a rule of the methods, get the message of that
// rule, which says more than the schema's own text. A list of methods on a
// gate is refused with a message that says that a gate declares its
// gate_kind.
//
// A manifest that holds the key slots, the old name of the key memory, is
// refused with an error that names both keys, also when it holds the key
// memory as well. A memory whose name is slots is a name, not the key, and is
// taken.
func ParseManifest(data []byte) (Topology, error) {
	if hasLegacySteps(data) {
		return Topology{}, errors.New("manifest: the steps are a list, which is the legacy form of a topology; a workflow is a loom.workflow/v1 manifest whose steps are a map of step ids")
	}
	if hasOldSlotsKey(data) {
		return Topology{}, errors.New("manifest: the key slots is now memory; declare the memory of the workflow under the key memory")
	}
	resolved, err := validateManifestCUE(data)
	if err != nil {
		if hint := formError(data); hint != nil {
			return Topology{}, hint
		}
		return Topology{}, err
	}

	var raw rawManifest
	if err := json.Unmarshal(resolved, &raw); err != nil {
		return Topology{}, fmt.Errorf("manifest: %w", err)
	}

	steps := make([]Step, 0, len(raw.Steps))
	for _, id := range slices.Sorted(maps.Keys(raw.Steps)) {
		s := raw.Steps[id]
		s.ID = id
		steps = append(steps, s)
	}

	t := Topology{
		Schema:   raw.Schema,
		Name:     raw.Name,
		Entry:    raw.Entry,
		Steps:    steps,
		Feedback: raw.Feedback,
		Memory:   raw.Memory,
		Snapshot: raw.Snapshot,
		Kinds:    raw.Kinds,
	}

	if err := checkManifestTopology(t); err != nil {
		return Topology{}, err
	}
	if err := checkManifestGraph(t); err != nil {
		return Topology{}, err
	}
	if err := checkGives(t); err != nil {
		return Topology{}, err
	}
	if err := checkTakes(t); err != nil {
		return Topology{}, err
	}
	if err := checkFiles(t); err != nil {
		return Topology{}, err
	}
	if err := checkKinds(t); err != nil {
		return Topology{}, err
	}
	if err := checkGrantMemory(t); err != nil {
		return Topology{}, err
	}
	return t, nil
}

// hasLegacySteps reports whether the JSON has a "steps" member that is a list.
func hasLegacySteps(data []byte) bool {
	var raw struct {
		Steps json.RawMessage `json:"steps"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return false
	}
	steps := bytes.TrimSpace(raw.Steps)
	return len(steps) > 0 && steps[0] == '['
}

// hasOldSlotsKey reports whether the JSON is an object with a top-level member
// slots. A manifest that is no JSON object is left to the schema.
func hasOldSlotsKey(data []byte) bool {
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return false
	}
	_, ok := raw["slots"]
	return ok
}

// formError runs the Go checks of the gate forms, of the takes and gives of
// each step and of the methods of feedback artifacts on a manifest that the
// schema refused. It returns nil when the manifest cannot be read loosely or
// when none of them breaks a rule. A page or an annotate method with no function is read as
// the schema reads it, with the function annotate.
func formError(data []byte) error {
	var raw struct {
		Steps    map[string]Step `json:"steps"`
		Feedback Feedback        `json:"feedback"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	defaulted := func(methods []Method) []Method {
		out := slices.Clone(methods)
		for i := range out {
			if out[i].Kind == MethodAnnotate && out[i].Function == "" {
				out[i].Function = MethodAnnotate
			}
		}
		return out
	}
	for _, id := range slices.Sorted(maps.Keys(raw.Steps)) {
		s := raw.Steps[id]
		s.ID = id
		if s.Page != nil && s.Page.Function == "" {
			page := *s.Page
			page.Function = MethodAnnotate
			s.Page = &page
		}
		if err := s.check(); err != nil {
			return fmt.Errorf("manifest: %w", err)
		}
		if err := s.checkContract(); err != nil {
			return fmt.Errorf("manifest: %w", err)
		}
		if err := s.checkGrants(); err != nil {
			return fmt.Errorf("manifest: %w", err)
		}
	}
	for _, art := range slices.Sorted(maps.Keys(raw.Feedback.Artifacts)) {
		a := raw.Feedback.Artifacts[art]
		if a.Methods == nil {
			continue
		}
		if err := checkMethods(defaulted(a.Methods)); err != nil {
			return fmt.Errorf("manifest: feedback methods of %q: %w", art, err)
		}
	}
	return nil
}

func validateManifestCUE(data []byte) ([]byte, error) {
	expr, err := cuejson.Extract("workflow.json", data)
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}

	ctx := cuecontext.New()
	schemaVal := ctx.CompileBytes(workflowSchema, cue.Filename("workflow.cue"))
	if err := schemaVal.Err(); err != nil {
		return nil, fmt.Errorf("manifest: compile embedded schema: %w", err)
	}
	def := schemaVal.LookupPath(cue.ParsePath("#Workflow"))
	if err := def.Err(); err != nil {
		return nil, fmt.Errorf("manifest: schema definition #Workflow: %w", err)
	}

	val := ctx.BuildExpr(expr)
	if err := val.Err(); err != nil {
		return nil, fmt.Errorf("manifest: %s", formatCUEError(err))
	}

	unified := def.Unify(val)
	if err := unified.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("manifest: %s", formatCUEError(err))
	}

	resolved, err := unified.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	return resolved, nil
}

func formatCUEError(err error) string {
	details := strings.TrimSpace(cueerrors.Details(err, nil))
	if details != "" {
		return details
	}
	return err.Error()
}

func checkManifestTopology(t Topology) error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("manifest: name is empty")
	}
	for _, s := range t.Steps {
		if err := s.check(); err != nil {
			return err
		}
		if err := s.checkBuiltinTools(); err != nil {
			return err
		}
		if err := s.checkContract(); err != nil {
			return err
		}
		if err := s.checkGrants(); err != nil {
			return err
		}
	}
	if err := t.Feedback.check(); err != nil {
		return err
	}
	if err := checkMemory(t.Memory); err != nil {
		return err
	}
	if err := t.Snapshot.check(); err != nil {
		return err
	}
	for _, s := range t.Steps {
		if err := s.checkSnapshot(t.Snapshot != nil); err != nil {
			return err
		}
	}
	return nil
}

func checkManifestGraph(t Topology) error {
	stepByID := make(map[string]Step, len(t.Steps))
	for _, s := range t.Steps {
		stepByID[s.ID] = s
	}

	if _, ok := stepByID[t.Entry]; !ok {
		return fmt.Errorf("manifest: entry step %q does not exist", t.Entry)
	}

	for _, s := range t.Steps {
		for _, key := range slices.Sorted(maps.Keys(s.On)) {
			target := s.On[key]
			if target == TerminalDeliver || target == TerminalAbandon {
				continue
			}
			if _, ok := stepByID[target]; !ok {
				return fmt.Errorf("manifest: step %q transition %q targets unknown step %q", s.ID, key, target)
			}
		}
	}

	reachable := make(map[string]bool, len(t.Steps))
	queue := []string{t.Entry}
	reachable[t.Entry] = true
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		step := stepByID[id]
		for _, key := range slices.Sorted(maps.Keys(step.On)) {
			target := step.On[key]
			if _, ok := stepByID[target]; !ok || reachable[target] {
				continue
			}
			reachable[target] = true
			queue = append(queue, target)
		}
	}
	for _, s := range t.Steps {
		if !reachable[s.ID] {
			return fmt.Errorf("manifest: step %q is unreachable from entry %q", s.ID, t.Entry)
		}
	}

	// A cycle without any step setting max_visits > 0 exists if and only if
	// the subgraph of steps with max_visits == 0 contains a directed cycle.
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	color := make(map[string]int, len(t.Steps))
	var stack []string
	var findCycle func(id string) []string
	findCycle = func(id string) []string {
		color[id] = visiting
		stack = append(stack, id)
		step := stepByID[id]
		for _, key := range slices.Sorted(maps.Keys(step.On)) {
			target := step.On[key]
			next, ok := stepByID[target]
			if !ok || next.MaxVisits > 0 {
				continue
			}
			switch color[target] {
			case visiting:
				idx := slices.Index(stack, target)
				cycle := append([]string{}, stack[idx:]...)
				cycle = append(cycle, target)
				return cycle
			case unvisited:
				if cycle := findCycle(target); cycle != nil {
					return cycle
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[id] = visited
		return nil
	}

	for _, s := range t.Steps {
		if s.MaxVisits > 0 || color[s.ID] != unvisited {
			continue
		}
		if cycle := findCycle(s.ID); cycle != nil {
			return fmt.Errorf("manifest: uncapped cycle without max_visits: %s", strings.Join(cycle, " -> "))
		}
	}

	return nil
}
