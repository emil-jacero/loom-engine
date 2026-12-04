package kernel

import (
	_ "embed"
	"encoding/json"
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
	Schema   string          `json:"schema"`
	Name     string          `json:"name"`
	Entry    string          `json:"entry"`
	Steps    map[string]Step `json:"steps"`
	Feedback Feedback        `json:"feedback"`
	Slots    Slots           `json:"slots"`
	Snapshot *Snapshot       `json:"snapshot"`
}

// ParseManifest validates a loom.workflow/v1 JSON manifest against the
// embedded CUE schema and graph rules and returns its Topology.
func ParseManifest(data []byte) (Topology, error) {
	resolved, err := validateManifestCUE(data)
	if err != nil {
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
		Slots:    raw.Slots,
		Snapshot: raw.Snapshot,
	}

	if err := checkManifestTopology(t); err != nil {
		return Topology{}, err
	}
	if err := checkManifestGraph(t); err != nil {
		return Topology{}, err
	}
	return t, nil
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
	}
	if err := t.Feedback.check(); err != nil {
		return err
	}
	if err := t.Slots.check(); err != nil {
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
