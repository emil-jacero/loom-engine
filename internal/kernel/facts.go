package kernel

import (
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A fact is a name and a value that belong to one revision of an artifact.
// The kernel sets the facts whose names start with FactPrefix. A step or a
// person sets the others.

// FactPrefix starts the name of every fact that the kernel sets.
const FactPrefix = "loom."

// The facts of the kernel that the store keeps in the table facts. The other
// facts of the kernel are read from the table of revisions.
const (
	factStorageKind = FactPrefix + "storage_kind"
	factPlace       = FactPrefix + "place"
	factSource      = FactPrefix + "source"
)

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
// name. Each character other than a letter, a digit, a hyphen, a dot, an
// underscore, a tilde and a slash is written in the percent form of a URI,
// as a percent sign and two uppercase hex digits for each byte.
func Address(name string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.WriteString("loom:")
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '-', c == '.', c == '_', c == '~', c == '/':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

// RevisionZeroError is the error of the text @0: no artifact has a revision 0.
type RevisionZeroError struct{ Name string }

func (e *RevisionZeroError) Error() string {
	return fmt.Sprintf("artifact %s: no revision 0", e.Name)
}

// ParseArtifactRef reads what a person typed: a name or an address, each
// with or without the number of a revision after @. The revision is 0 when
// none is given. An @ that is not followed by digits only is part of the
// name. In an address, the percent form is turned back into its characters,
// so an escaped @ is part of the name. A name is taken as it is.
//
// The address is read before the number: one with no name or with a broken
// percent form is refused as such, whatever number follows it.
//
// The text @0 is no revision. It fails with a *RevisionZeroError that
// holds the name, so that a caller can tell it from a text with no @ and
// say what the newest revision is.
func ParseArtifactRef(text string) (name string, revision int, err error) {
	rest, isAddress := strings.CutPrefix(text, "loom:")
	number := ""
	if i := strings.LastIndex(rest, "@"); i >= 0 && strings.Trim(rest[i+1:], "0123456789") == "" && i+1 < len(rest) {
		rest, number = rest[:i], rest[i+1:]
	}
	name = rest
	if isAddress {
		if rest == "" {
			return "", 0, fmt.Errorf("address %q names no artifact", text)
		}
		name, err = url.PathUnescape(rest)
		if err != nil {
			return "", 0, fmt.Errorf("address %q: a broken percent form: a percent sign is followed by two hex digits", text)
		}
	}
	if number == "" {
		return name, 0, nil
	}
	revision, err = strconv.Atoi(number)
	if err != nil {
		return "", 0, fmt.Errorf("artifact %s: no revision %s", rest, number)
	}
	if revision < 1 {
		return "", 0, &RevisionZeroError{Name: name}
	}
	return name, revision, nil
}
