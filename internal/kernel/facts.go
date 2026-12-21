package kernel

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// A fact is a name and a value that belong to one revision of an artifact.
// The kernel sets the facts whose names start with FactPrefix. A step or a
// person sets the others.

// FactPrefix starts the name of every fact that the kernel sets.
const FactPrefix = "loom."

// Limits of a fact.
const (
	maxFactName  = 64
	maxFactValue = 1000
)

// factName is the rule of a name: lowercase letters, digits, dots, hyphens
// and underscores, starting with a letter.
var factName = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)

// CheckFacts checks the facts that a step or a person sets. A name keeps to
// the rule of factName, has at most 64 characters, and does not start with
// loom., which belongs to the kernel. A value is one line of text, is not
// empty and has at most 1000 characters. The error names the first fact
// that breaks a rule, in the order of the sorted names, and says which rule.
func CheckFacts(facts map[string]string) error {
	for _, name := range slices.Sorted(maps.Keys(facts)) {
		value := facts[name]
		switch {
		case strings.HasPrefix(name, FactPrefix):
			return fmt.Errorf("fact %q: names that start with %s belong to the kernel", name, FactPrefix)
		case !factName.MatchString(name):
			return fmt.Errorf("fact %q: a name has lowercase letters, digits, dots, hyphens and underscores, and starts with a letter", name)
		case utf8.RuneCountInString(name) > maxFactName:
			return fmt.Errorf("fact %.80q: a name has at most %d characters", name, maxFactName)
		case value == "":
			return fmt.Errorf("fact %q: the value is empty", name)
		case strings.ContainsAny(value, "\r\n"):
			return fmt.Errorf("fact %q: the value must be one line", name)
		case utf8.RuneCountInString(value) > maxFactValue:
			return fmt.Errorf("fact %q: the value has more than %d characters", name, maxFactValue)
		}
	}
	return nil
}

// Address returns the address of the artifact of this name: loom: and the
// name.
func Address(name string) string {
	return "loom:" + name
}

// ParseArtifactRef reads what a person typed: a name or an address, each
// with or without the number of a revision after @. The revision is 0 when none is given.
func ParseArtifactRef(text string) (name string, revision int, err error) {
	panic("not implemented")
}
