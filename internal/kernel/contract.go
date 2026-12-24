package kernel

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The contract of a step: what it takes in and what it gives out. A step gets
// only what its takes name, and hands over only what its gives name.

// The inputs of a run that a step can take.
const (
	InputQuestion = "question"
	InputPrompt   = "prompt"
	// InputToday is the day on which the run started, as 2027-01-31. Loom
	// writes it, so every step of a run sees one day, and a run that goes on
	// can keep it.
	InputToday = "today"
)

var runInputs = []string{InputQuestion, InputPrompt, InputToday}

// boundInputs are the inputs that a workflow step binds for its inner run. An
// inner run gets the day of its outer run by itself.
var boundInputs = []string{InputQuestion, InputPrompt}

// Today returns the day of a time as the input today holds it.
func Today(t time.Time) string { return t.Local().Format(time.DateOnly) }

// Take is one entry of the takes of a step. It names one source: an input of
// the run, a memory, the answer of a gate, or a thing that a step gives, by
// the id of the step and the name in its gives.
type Take struct {
	Input  string `json:"input,omitempty"`
	Memory string `json:"memory,omitempty"`
	Answer string `json:"answer,omitempty"`
	Step   string `json:"step,omitempty"`
	Name   string `json:"name,omitempty"`
}

// Give is one entry of the gives of a step: a thing that the step hands over.
// A thing is a member of the output, which is data, or an artifact of the
// envelope, which is a file. A name that ends in /* stands for every name
// below that folder. A media type may be type/* or */*. Kind is optional, and
// the kernel writes it on the revision as the fact loom.kind.
type Give struct {
	Name      string `json:"name"`
	Kind      string `json:"kind,omitempty"`
	MediaType string `json:"media_type"`
}

// JSONMediaType is the media type of a member of the output of a step.
const JSONMediaType = "application/json"

// String names the source of a take for a person.
func (t Take) String() string {
	switch {
	case t.Input != "":
		return fmt.Sprintf("the input %q", t.Input)
	case t.Memory != "":
		return fmt.Sprintf("the memory %q", t.Memory)
	case t.Answer != "":
		return fmt.Sprintf("the answer of %q", t.Answer)
	}
	return fmt.Sprintf("%q of the step %q", t.Name, t.Step)
}

// check refuses an entry that does not name exactly one source.
func (t Take) check() error {
	sources := 0
	for _, s := range []string{t.Input, t.Memory, t.Answer, t.Step} {
		if s != "" {
			sources++
		}
	}
	if sources != 1 {
		return errors.New("names no source or more than one: it names one input, one memory, one answer (the id of a gate), or one step with the name of what it gives")
	}
	if (t.Step != "") != (t.Name != "") {
		return errors.New("names a step and the name of what it gives together, or neither")
	}
	return nil
}

// mediaTypePattern is the form of the media type of a give: a type and a
// subtype in lowercase with no parameter, where the subtype or both may be *.
var mediaTypePattern = regexp.MustCompile(`^(\*/\*|[a-z0-9][a-z0-9!#$&^_.+-]*/(\*|[a-z0-9][a-z0-9!#$&^_.+-]*))$`)

// check refuses a give whose name, kind or media type breaks its rule.
func (g Give) check() error {
	folder, pattern := strings.CutSuffix(g.Name, "/*")
	switch {
	case strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.Name) != g.Name || strings.ContainsAny(g.Name, "\r\n"):
		return errors.New("a name is one line of text, with no space at its start or end")
	case strings.Contains(folder, "*") || (pattern && folder == ""):
		return errors.New("a * in a name stands at its end only, after a folder, as in sources/*")
	case !mediaTypePattern.MatchString(g.MediaType):
		return fmt.Errorf("the media type %q has not the form type/subtype, in lowercase and with no parameter", g.MediaType)
	}
	if g.Kind != "" {
		if err := checkName(g.Kind); err != nil {
			return fmt.Errorf("the kind %q %w", g.Kind, err)
		}
	}
	return nil
}

// matches reports whether the give stands for a thing of this name.
func (g Give) matches(name string) bool {
	if folder, ok := strings.CutSuffix(g.Name, "*"); ok {
		return strings.HasPrefix(name, folder) && len(name) > len(folder)
	}
	return g.Name == name
}

// allows reports whether the give allows this media type. A parameter of the
// media type, such as a charset, does not count.
func (g Give) allows(mediaType string) bool {
	base, _, _ := strings.Cut(mediaType, ";")
	base = strings.ToLower(strings.TrimSpace(base))
	if kind, ok := strings.CutSuffix(g.MediaType, "*"); ok && kind != "*/" {
		return strings.HasPrefix(base, kind)
	}
	return g.MediaType == "*/*" || g.MediaType == base
}

// checkGives refuses a give with one of the three names that belong to Loom:
// a launch that hands it over always fails (CheckLoomNames). A file that is
// written through a memory may have such a name, so a workflow with a memory
// with write may give it.
func checkGives(t Topology) error {
	for _, m := range t.Memory {
		if m.Write {
			return nil
		}
	}
	for _, s := range t.Steps {
		for _, g := range s.Gives {
			if slices.Contains(namesOfARunStart, g.Name) {
				return fmt.Errorf("manifest: step %q gives %q, and the name %s of an artifact of a run belongs to Loom; choose another name", s.ID, g.Name, g.Name)
			}
		}
	}
	return nil
}

// give returns the entry of the gives of the step that stands for a thing of
// this name. An entry with the very name comes before one with a *, and of
// those the one with the longest folder.
func (s Step) give(name string) (Give, bool) {
	var best Give
	found := false
	for _, g := range s.Gives {
		if g.Name == name {
			return g, true
		}
		if g.matches(name) && len(g.Name) > len(best.Name) {
			best, found = g, true
		}
	}
	return best, found
}

// giveNames lists the names of the gives of a step, for an error.
func (s Step) giveNames() string {
	if len(s.Gives) == 0 {
		return "nothing"
	}
	names := make([]string, len(s.Gives))
	for i, g := range s.Gives {
		names[i] = g.Name
	}
	return strings.Join(names, ", ")
}

// checkContract refuses a step with a module and no takes or no gives, a gate with
// either, and an entry that is not well formed by itself. It names the step.
// A stored run is not checked: its steps may be from before the declarations.
func (s Step) checkContract() error {
	if s.Kind == KindWorkflow {
		return s.checkInner()
	}
	if !s.launched() {
		if s.Takes != nil || s.Gives != nil {
			return fmt.Errorf("topology: step %q is of the kind %q and has no takes and no gives: a gate says what it shows and which answers and fields it gives", s.ID, s.Kind)
		}
		return nil
	}
	if s.Takes == nil {
		return fmt.Errorf("topology: step %q declares no takes: a step gets only what its takes name, and a step that needs nothing declares an empty list", s.ID)
	}
	if s.Gives == nil {
		return fmt.Errorf("topology: step %q declares no gives: a step hands over only what its gives name, and a step that hands over nothing declares an empty list", s.ID)
	}
	for i, take := range s.Takes {
		if err := take.check(); err != nil {
			return fmt.Errorf("topology: step %q: entry %d of takes %w", s.ID, i+1, err)
		}
		if slices.Contains(s.Takes[:i], take) {
			return fmt.Errorf("topology: step %q takes %s twice", s.ID, take)
		}
	}
	return checkGiveList(s)
}

// checkGiveList refuses an entry of the gives of a step that is not well
// formed by itself, and a name that is given twice.
func checkGiveList(s Step) error {
	for i, give := range s.Gives {
		if err := give.check(); err != nil {
			return fmt.Errorf("topology: step %q gives %q: %w", s.ID, give.Name, err)
		}
		if slices.ContainsFunc(s.Gives[:i], func(g Give) bool { return g.Name == give.Name }) {
			return fmt.Errorf("topology: step %q gives %q twice", s.ID, give.Name)
		}
	}
	return nil
}

// checkTakes refuses each take of a step that nothing in the workflow gives:
// an input that no run has, a memory that is not declared, the answer of a
// step that is no gate, and a name that the named step does not give. It also
// refuses to take from a step or a gate that never runs before the taker. The
// error names the step and the name. It is called on a topology whose graph
// is checked.
func checkTakes(t Topology) error {
	before := map[string]map[string]bool{}
	runsBefore := func(from, to string) bool {
		if before[from] == nil {
			before[from] = t.after(from)
		}
		return before[from][to]
	}
	for _, s := range t.Steps {
		for _, take := range s.sources() {
			refuse := func(format string, args ...any) error {
				return fmt.Errorf("manifest: step %q takes %s, and "+format, append([]any{s.ID, take}, args...)...)
			}
			switch {
			case take.Input != "":
				if !slices.Contains(runInputs, take.Input) {
					return refuse("a run has no such input (inputs: %s)", strings.Join(runInputs, ", "))
				}
			case take.Memory != "":
				if _, ok := t.Memory[take.Memory]; !ok {
					return refuse("the workflow declares no such memory (declared memory: %s)", namesOr(t.Memory, "none"))
				}
			case take.Answer != "":
				gate, ok := t.Step(take.Answer)
				if !ok || gate.Kind != KindGate {
					return refuse("the workflow has no gate %q", take.Answer)
				}
				if !runsBefore(take.Answer, s.ID) {
					return refuse("the gate %q never comes before the step %q", take.Answer, s.ID)
				}
			default:
				giver, ok := t.Step(take.Step)
				if !ok || giver.Kind == KindGate {
					return refuse("the workflow has no step %q that gives anything", take.Step)
				}
				if !slices.ContainsFunc(giver.Gives, func(g Give) bool { return g.Name == take.Name }) {
					return refuse("that step gives no %q (it gives: %s)", take.Name, giver.giveNames())
				}
				if !runsBefore(take.Step, s.ID) {
					return refuse("the step %q never runs before the step %q", take.Step, s.ID)
				}
			}
		}
	}
	return nil
}

// after returns the steps that a run can reach after the step id. The step
// itself is among them only when a cycle leads back to it.
func (t Topology) after(id string) map[string]bool {
	seen := map[string]bool{}
	queue := []string{id}
	for len(queue) > 0 {
		step, _ := t.Step(queue[0])
		queue = queue[1:]
		for _, target := range step.On {
			if _, ok := t.Step(target); ok && !seen[target] {
				seen[target] = true
				queue = append(queue, target)
			}
		}
	}
	return seen
}

// namesOr lists the sorted keys of m, or returns none when m is empty.
func namesOr[V any](m map[string]V, none string) string {
	if len(m) == 0 {
		return none
	}
	return strings.Join(slices.Sorted(maps.Keys(m)), ", ")
}
