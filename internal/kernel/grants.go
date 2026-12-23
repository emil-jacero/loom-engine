package kernel

import (
	"errors"
	"slices"
	"strings"
)

// Grant is one leave of a step: through a connection, for the acts, on the
// things; or to read from the hosts, with no credential. A manifest declares
// the grants of a step before a run starts, and nothing widens them.
type Grant struct {
	Connection string   `json:"connection,omitempty"`
	Acts       []string `json:"acts,omitempty"`
	On         []string `json:"on,omitempty"`
	Hosts      []string `json:"hosts,omitempty"`
}

// covers reports whether the grant allows the act. The caller has checked
// that the grant is for the connection of the call.
func (g Grant) covers(a Act) bool {
	return slices.Contains(g.Acts, a.Name) && coversThing(g.On, a.On)
}

// coversThing reports whether one of the patterns covers the thing.
func coversThing(patterns []string, on string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool { return patternCovers(p, on) })
}

// patternCovers reports whether a pattern covers a thing. A pattern covers
// the thing that it names, with every part of it: owner/repo also covers
// owner/repo#main. A pattern that ends in * covers each thing that begins
// with what stands before the *.
func patternCovers(pattern, on string) bool {
	if start, ok := strings.CutSuffix(pattern, "*"); ok {
		return strings.HasPrefix(on, start)
	}
	return on == pattern || strings.HasPrefix(on, pattern+"#")
}

// checkPattern refuses a pattern that is empty or has a * before its end.
func checkPattern(pattern string) error {
	if strings.TrimSpace(pattern) == "" {
		return errors.New("is empty")
	}
	if i := strings.IndexByte(pattern, '*'); i >= 0 && i != len(pattern)-1 {
		return errors.New("has a * before its end, and a * stands for the rest of a name")
	}
	return nil
}

// runPlaceholder stands for the id of the run in the on of a grant, so that a
// workflow can name a branch of the run.
const runPlaceholder = "{run}"

// forRun returns the grants of a step for one run.
func forRun(grants []Grant, run string) []Grant {
	out := slices.Clone(grants)
	for i, g := range out {
		out[i].On = slices.Clone(g.On)
		for j, on := range g.On {
			out[i].On[j] = strings.ReplaceAll(on, runPlaceholder, run)
		}
	}
	return out
}
