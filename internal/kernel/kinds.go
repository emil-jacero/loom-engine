package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The kinds of a workflow. A kind is said in the gives of a step, and the
// kernel writes it on the revision as the fact loom.kind. The manifest may
// declare fields of a kind: values inside its JSON that the kernel reads when
// it stores a revision, so that a list can be sorted and filtered by them
// without opening an artifact.

// factKind is the fact that holds the kind of a revision.
const factKind = FactPrefix + "kind"

// The types of a field of a kind. text, number and one_of are written as the
// types of a field of a form.
const FieldTime = "time"

// kindFieldTypes are the types that a field of a kind may have.
var kindFieldTypes = []string{FieldText, FieldNumber, FieldTime, FieldOneOf}

// jsonPointer is the form of a JSON Pointer (RFC 6901): empty, or parts that
// each start with a slash, where a ~ stands only in ~0 and ~1.
var jsonPointer = regexp.MustCompile(`^(/([^/~]|~[01])*)*$`)

// KindDecl declares the fields of one kind, by name.
type KindDecl struct {
	Fields map[string]KindField `json:"fields"`
}

// KindField is one field of a kind: its type, the place of its value in the
// JSON of the artifact as a JSON Pointer (RFC 6901), and for a one_of its
// values in the order in which they sort.
type KindField struct {
	Type   string   `json:"type"`
	At     string   `json:"at"`
	Values []string `json:"values,omitempty"`
}

// FieldValue is the value of one field of a revision. Rank is what it sorts
// by: the number of a number, the seconds since 1970 of a time, and the place
// among the declared values of a one_of, counted from 0. A text has no rank
// and sorts by its value.
type FieldValue struct {
	Name  string
	Type  string
	Value string
	Rank  *float64
}

// checkKinds refuses a kind or a field that is not well formed, a kind that no
// step gives, and a kind with fields on a thing that is no JSON.
func checkKinds(t Topology) error {
	for _, kind := range slices.Sorted(maps.Keys(t.Kinds)) {
		if err := checkName(kind); err != nil {
			return fmt.Errorf("manifest: kind %q %w", kind, err)
		}
		if len(t.Kinds[kind].Fields) == 0 {
			return fmt.Errorf("manifest: kind %q declares no field: a kind with no field needs no entry in kinds", kind)
		}
		for _, name := range slices.Sorted(maps.Keys(t.Kinds[kind].Fields)) {
			if err := t.Kinds[kind].Fields[name].check(name); err != nil {
				return fmt.Errorf("manifest: kind %q: field %q %w", kind, name, err)
			}
		}
		given := false
		for _, s := range t.Steps {
			for _, g := range s.Gives {
				if g.Kind != kind {
					continue
				}
				given = true
				if g.MediaType != JSONMediaType && !strings.HasSuffix(g.MediaType, "+json") {
					return fmt.Errorf("manifest: step %q gives %q of the kind %q as %s, and the fields of a kind are read from JSON", s.ID, g.Name, kind, g.MediaType)
				}
			}
		}
		if !given {
			return fmt.Errorf("manifest: kind %q is declared, and no step gives a thing of this kind", kind)
		}
	}
	return nil
}

func (f KindField) check(name string) error {
	// The name goes into a query, such as sort=-severity,-time.
	if !factName.MatchString(name) || len(name) > maxFactName {
		return fmt.Errorf("has a name other than lowercase letters, digits, dots, hyphens and underscores, a letter first, at most %d characters", maxFactName)
	}
	if !slices.Contains(kindFieldTypes, f.Type) {
		return fmt.Errorf("has the unknown type %q (types: %s)", f.Type, strings.Join(kindFieldTypes, ", "))
	}
	if !jsonPointer.MatchString(f.At) {
		return fmt.Errorf("is at %q, and a place is a JSON Pointer such as /ratings/0/severity", f.At)
	}
	if f.Type != FieldOneOf {
		if f.Values != nil {
			return fmt.Errorf("is a %s and declares values, and only a one_of has values", f.Type)
		}
		return nil
	}
	if len(f.Values) == 0 {
		return errors.New("is a one_of and declares no values")
	}
	for i, v := range f.Values {
		if slices.Contains(f.Values[:i], v) {
			return fmt.Errorf("declares the value %q twice", v)
		}
	}
	return nil
}

// ReadFields reads the values of the fields of the kind from the content of
// an artifact, sorted by name. A place that the content does not have, or that
// holds null, gives no value. An error names the field whose value does not
// fit its type.
func (d KindDecl) ReadFields(content []byte) ([]FieldValue, error) {
	if len(d.Fields) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(content))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("the content is no JSON: %w", err)
	}
	var values []FieldValue
	for _, name := range slices.Sorted(maps.Keys(d.Fields)) {
		f := d.Fields[name]
		raw := at(root, f.At)
		if raw == nil {
			continue
		}
		v, err := f.read(raw)
		if err != nil {
			return nil, fmt.Errorf("the field %q at %q %w", name, f.At, err)
		}
		v.Name, v.Type = name, f.Type
		values = append(values, v)
	}
	return values, nil
}

// read turns the JSON value of a field into its text and its rank.
func (f KindField) read(raw any) (FieldValue, error) {
	rank := func(text string, n float64) (FieldValue, error) { return FieldValue{Value: text, Rank: &n}, nil }
	if f.Type == FieldNumber {
		number, ok := raw.(json.Number)
		n, err := strconv.ParseFloat(number.String(), 64)
		if !ok || err != nil || math.IsInf(n, 0) {
			return FieldValue{}, fmt.Errorf("is no number: %v", raw)
		}
		return rank(number.String(), n)
	}
	text, ok := raw.(string)
	if !ok {
		return FieldValue{}, fmt.Errorf("is no text, and a %s is written as one: %v", f.Type, raw)
	}
	switch f.Type {
	case FieldTime:
		t, err := time.Parse(time.RFC3339Nano, text)
		if err != nil {
			if t, err = time.Parse(time.DateOnly, text); err != nil {
				return FieldValue{}, fmt.Errorf("is no time as 2026-12-23T10:00:00Z or 2026-12-23: %q", text)
			}
		}
		return rank(text, float64(t.UnixMicro())/1e6)
	case FieldOneOf:
		i := slices.Index(f.Values, text)
		if i < 0 {
			return FieldValue{}, fmt.Errorf("is %q, and its values are: %s", text, strings.Join(f.Values, ", "))
		}
		return rank(text, float64(i))
	}
	return FieldValue{Value: text}, nil
}

// at returns the value at a JSON Pointer, or nil when there is none.
func at(value any, pointer string) any {
	if pointer == "" {
		return value
	}
	for _, token := range strings.Split(pointer[1:], "/") {
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch v := value.(type) {
		case map[string]any:
			value = v[token]
		case []any:
			i, err := strconv.Atoi(token)
			if err != nil || i < 0 || i >= len(v) || strconv.Itoa(i) != token {
				return nil
			}
			value = v[i]
		default:
			return nil
		}
	}
	return value
}
