package kernel

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

// kindIndex finds the revisions of a kind without a look at every fact.
const kindIndex = `
CREATE INDEX IF NOT EXISTS facts_value ON facts (name, value);
`

// Rule chooses artifacts by the kind of their newest revision and by the
// fields that the kind declares (seam 4). An empty Kind takes every artifact.
type Rule struct {
	Kind string
	// Where holds what a row must fulfil, all of it.
	Where []FieldIs
	// Sort holds what the rows are sorted by, the first one first. Rows that
	// are alike in all of it are sorted by name.
	Sort []SortBy
}

// FieldIs asks for one value of one field.
type FieldIs struct{ Field, Value string }

// SortBy sorts by one field, or by SortTime.
type SortBy struct {
	Field string
	Down  bool
}

// SortTime sorts by the time at which the revision was written. A kind that
// declares a field of this name is sorted by its field.
const SortTime = "time"

// Listed is one row of a list by rule: the newest revision of an artifact.
type Listed struct {
	Revision Revision
	Author   Actor
	// Fields are the values that the artifact holds.
	Fields []FieldValue
	// Corrections are those of this content, the oldest first: of this revision,
	// and of those right before it that hold the same. They change no value in
	// Fields.
	Corrections []FeedbackRow

	shown map[string]FieldValue
	time  time.Time
}

// ErrRuleRefused is the refusal of ListByRule for a rule that asks for
// something that the kind does not have.
var ErrRuleRefused = errors.New("rule refused")

// ListByRule returns the newest revision of each artifact that the rule
// chooses, and the declaration of the kind. It filters and sorts by the value
// that a person sees: the last correction of the newest content where there
// is one, and else what the artifact holds. A row with no value for a field
// fulfils no Where on it, and stands behind the others in either direction.
func (s *SQLite) ListByRule(rule Rule) ([]Listed, KindDecl, error) {
	refuse := func(format string, args ...any) ([]Listed, KindDecl, error) {
		return nil, KindDecl{}, fmt.Errorf("%w: "+format, append([]any{ErrRuleRefused}, args...)...)
	}
	// One transaction, so that no write comes between the queries. It only
	// reads, and waits for no writer.
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, KindDecl{}, err
	}
	defer tx.Rollback() //nolint:errcheck // it only reads
	var decl KindDecl
	if rule.Kind != "" {
		if decl, err = kindDecl(tx, rule.Kind); err != nil {
			return nil, KindDecl{}, err
		}
	}
	list, err := newestRows(tx, rule.Kind)
	if err != nil {
		return nil, KindDecl{}, err
	}
	if rule.Kind != "" && len(list) == 0 && len(decl.Fields) == 0 {
		// Nobody has declared or written the kind yet, as in a new store.
		return nil, decl, nil
	}
	wants := make([]FieldValue, len(rule.Where))
	for i, w := range rule.Where {
		f, ok := decl.Fields[w.Field]
		if !ok {
			return refuse("the kind %q has no field %q (fields: %s)", rule.Kind, w.Field, listOrNone(sortedKeys(decl.Fields)))
		}
		if wants[i], err = f.readText(w.Value); err != nil {
			return refuse("the field %q %w", w.Field, err)
		}
	}
	for _, by := range rule.Sort {
		if _, ok := decl.Fields[by.Field]; !ok && by.Field != SortTime {
			return refuse("the kind %q has no field %q to sort by (fields: %s, and time)", rule.Kind, by.Field, listOrNone(sortedKeys(decl.Fields)))
		}
	}
	for i := range list {
		s.readMissing(&list[i], decl)
		list[i].show(decl)
	}
	list = slices.DeleteFunc(list, func(l Listed) bool {
		for i, w := range rule.Where {
			if v, ok := l.shown[w.Field]; !ok || v.compare(wants[i]) != 0 {
				return true
			}
		}
		return false
	})
	slices.SortStableFunc(list, func(a, b Listed) int {
		for _, by := range rule.Sort {
			if c := by.compare(decl, a, b); c != 0 {
				return c
			}
		}
		return cmp.Compare(a.Revision.Artifact, b.Revision.Artifact)
	})
	return list, decl, nil
}

// readMissing reads the fields that were not read when the revision was
// written, because no run had declared them then. Content that does not fit
// the declaration gives none.
func (s *SQLite) readMissing(l *Listed, decl KindDecl) {
	if len(l.Fields) >= len(decl.Fields) || l.Revision.IsPointer() {
		return
	}
	content, err := os.ReadFile(s.Artifacts.Path(l.Revision.Digest))
	if err != nil {
		return
	}
	values, err := decl.ReadFields(content)
	if err != nil {
		return
	}
	for _, v := range values {
		if !slices.ContainsFunc(l.Fields, func(f FieldValue) bool { return f.Name == v.Name }) {
			l.Fields = append(l.Fields, v)
		}
	}
	slices.SortFunc(l.Fields, func(a, b FieldValue) int { return cmp.Compare(a.Name, b.Name) })
}

// show finds the value of each field that a person sees, read by the
// declaration of today. A value that does not fit it is none.
func (l *Listed) show(decl KindDecl) {
	l.shown = map[string]FieldValue{}
	set := func(name, text string) {
		if f, ok := decl.Fields[name]; ok {
			if v, err := f.readText(text); err == nil {
				l.shown[name] = v
			} else {
				delete(l.shown, name)
			}
		}
	}
	for _, v := range l.Fields {
		set(v.Name, v.Value)
	}
	for _, c := range l.Corrections {
		var sel Selector
		var value string
		if json.Unmarshal(c.Selector, &sel) == nil && json.Unmarshal(c.Value, &value) == nil {
			set(sel.Field, value)
		}
	}
	l.time, _ = time.Parse(time.RFC3339Nano, l.Revision.Time)
}

func (v FieldValue) compare(w FieldValue) int {
	if v.Rank != nil && w.Rank != nil {
		return cmp.Compare(*v.Rank, *w.Rank)
	}
	return cmp.Compare(v.Value, w.Value)
}

func (by SortBy) compare(decl KindDecl, a, b Listed) int {
	var c int
	if _, ok := decl.Fields[by.Field]; !ok {
		c = a.time.Compare(b.time)
	} else {
		x, inA := a.shown[by.Field]
		y, inB := b.shown[by.Field]
		switch {
		case !inA && !inB:
			return 0
		case !inA:
			return 1
		case !inB:
			return -1
		}
		c = x.compare(y)
	}
	if by.Down {
		return -c
	}
	return c
}

// newestRows reads the newest revision of each artifact whose newest revision
// is of the kind, sorted by name, or of every artifact for no kind.
func newestRows(tx *sql.Tx, kind string) ([]Listed, error) {
	// Kept once, or SQLite works it out again for each correction.
	newest, args := `WITH newest AS MATERIALIZED (SELECT artifact, MAX(number) AS number FROM revisions GROUP BY artifact) `, []any{}
	if kind != "" {
		newest = `WITH newest AS MATERIALIZED (SELECT f.artifact, f.number FROM facts f WHERE f.name = ? AND f.value = ?
			AND f.number = (SELECT MAX(v.number) FROM revisions v WHERE v.artifact = f.artifact)) `
		args = []any{factKind, kind}
	}
	var list []Listed
	row := map[string]*Listed{}
	each := func(query string, read func(scan func(...any) error) error) error {
		rows, err := tx.Query(newest+query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := read(rows.Scan); err != nil {
				return err
			}
		}
		return rows.Err()
	}
	err := each(`SELECT r.artifact, r.number, r.digest, r.media_type, r.maker, r.run, r.step, r.why, r.time, COALESCE(a.author, '')
		FROM newest n JOIN revisions r USING (artifact, number) LEFT JOIN revision_authors a USING (artifact, number)
		ORDER BY r.artifact`, func(scan func(...any) error) error {
		var l Listed
		var author string
		v := &l.Revision
		err := scan(&v.Artifact, &v.Number, &v.Digest, &v.MediaType, &v.Maker, &v.Run, &v.Step, &v.Why, &v.Time, &author)
		if err != nil {
			return err
		}
		v.StorageKind = StorageFile
		l.Author, err = v.author(author)
		list = append(list, l)
		return err
	})
	if err != nil {
		return nil, err
	}
	for i := range list {
		row[list[i].Revision.Artifact] = &list[i]
	}
	err = each(`SELECT f.artifact, f.name, f.value FROM newest n JOIN facts f USING (artifact, number)`, func(scan func(...any) error) error {
		var artifact, name, value string
		if err := scan(&artifact, &name, &value); err != nil {
			return err
		}
		row[artifact].Revision.setFact(name, value)
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = each(`SELECT f.artifact, f.name, f.type, f.value, f.rank FROM newest n JOIN field_values f USING (artifact, number)
		ORDER BY f.artifact, f.name`, func(scan func(...any) error) error {
		var artifact string
		var v FieldValue
		if err := scan(&artifact, &v.Name, &v.Type, &v.Value, &v.Rank); err != nil {
			return err
		}
		row[artifact].Fields = append(row[artifact].Fields, v)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Each correction, with the artifact and the revision that it is about: of
	// the newest revision, and of those right before it with the same content,
	// as a run that goes on writes it again. One from before targets is found as
	// FeedbackOn finds it.
	args = append(args, FeedbackCorrection)
	err = each(`SELECT n.artifact, about.number, `+qualified("f", feedbackColumns)+` FROM feedback f
		LEFT JOIN feedback_targets t ON t.id = f.id
		JOIN revisions about ON about.seq = COALESCE(
			(SELECT v.seq FROM revisions v WHERE v.artifact = t.artifact AND v.number = t.number),
			(SELECT v.seq FROM revisions v WHERE v.digest = f.artifact_digest AND v.run = f.run AND v.step = f.step ORDER BY v.seq DESC LIMIT 1))
		JOIN newest n ON n.artifact = about.artifact AND NOT EXISTS (SELECT 1 FROM revisions v
			WHERE v.artifact = n.artifact AND v.number > about.number AND v.digest <> about.digest)
		WHERE f.kind = ? AND f.artifact_digest <> '' ORDER BY f.seq`, func(scan func(...any) error) error {
		var at ArtifactAt
		c, err := scanFeedbackRow(func(into ...any) error { return scan(append([]any{&at.Artifact, &at.Revision}, into...)...) })
		if err != nil {
			return err
		}
		c.Artifact, c.Revision = at.Artifact, at.Revision
		row[at.Artifact].Corrections = append(row[at.Artifact].Corrections, c)
		return nil
	})
	return list, err
}

// qualified writes a list of columns with the name of their table before
// each.
func qualified(table, columns string) string {
	names := strings.Split(columns, ",")
	for i, name := range names {
		names[i] = table + "." + strings.TrimSpace(name)
	}
	return strings.Join(names, ", ")
}
