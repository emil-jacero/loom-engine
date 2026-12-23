package kernel

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
)

// ErrWriteRefused and ErrWriteConflict are the refusals of WriteRevision: a
// revision that is not well formed, and one that does not fit the artifact
// that is there.
var (
	ErrWriteRefused  = errors.New("revision refused")
	ErrWriteConflict = errors.New("revision does not fit the artifact")
)

// ErrNoRevision means that the store holds no such artifact or revision.
var ErrNoRevision = errors.New("no such revision")

// AddPersonRevision adds the next revision of a project artifact, made by a
// person, with the digest of content already stored, or for a pointer with
// its content id. It takes the artifact, the digest, the media type, the why,
// the facts, the kind, the storage kind, the place and the source of v, and returns the
// revision. A name with no revision gets revision 1. The facts are the ones
// that the person set. All of it is written in one transaction. Content that
// does not fit the fields of its kind is refused with an error that wraps
// ErrWriteRefused.
func (s *SQLite) AddPersonRevision(v Revision) (Revision, error) {
	err := s.tx(func(tx *sql.Tx, now string) (err error) {
		v, err = s.addRevision(tx, now, v, LocalPerson)
		return err
	})
	if err != nil {
		return Revision{}, err
	}
	return v, nil
}

// WriteRevision adds the next revision of a project artifact, written by a
// person or a program outside of any run, with the digest of content already
// stored. The first revision that names a kind sets that of the artifact. A
// later one with no kind keeps it, and one with another kind is refused with
// an error that wraps ErrWriteConflict, as is a write to the artifact of a
// run, which only its run writes. Anything else that is not well formed is an
// error that wraps ErrWriteRefused.
func (s *SQLite) WriteRevision(v Revision, by Actor) (Revision, error) {
	err := s.tx(func(tx *sql.Tx, now string) error {
		if run, _, ok := strings.Cut(v.Artifact, "/"); ok {
			status, err := statusOf(tx, run)
			if err != nil {
				return err
			}
			if status != "" {
				return fmt.Errorf("%w: %s belongs to the run %s, and only that run writes it", ErrWriteConflict, Address(v.Artifact), run)
			}
		}
		if err := CheckProjectArtifactName(v.Artifact); err != nil {
			return fmt.Errorf("%w: %w", ErrWriteRefused, err)
		}
		if v.Kind != "" {
			if err := checkName(v.Kind); err != nil {
				return fmt.Errorf("%w: the kind %q %w", ErrWriteRefused, v.Kind, err)
			}
		}
		kind, err := kindOf(tx, v.Artifact)
		if err != nil {
			return err
		}
		if v.Kind != "" && kind != "" && v.Kind != kind {
			return fmt.Errorf("%w: %s is of the kind %s, and a new revision does not change that", ErrWriteConflict, Address(v.Artifact), kind)
		}
		v, err = s.addRevision(tx, now, v, by)
		return err
	})
	if err != nil {
		return Revision{}, err
	}
	return v, nil
}

// kindOf returns the kind that the artifact got last, and no kind for one that
// has none.
func kindOf(tx *sql.Tx, artifact string) (kind string, err error) {
	err = tx.QueryRow(`SELECT value FROM facts WHERE artifact = ? AND name = ? ORDER BY number DESC LIMIT 1`, artifact, factKind).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return kind, err
}

// addRevision writes a revision that no step of a run made, with its facts,
// the values of the fields of its kind and its author. One that names no kind
// keeps the kind of its artifact.
func (s *SQLite) addRevision(tx *sql.Tx, now string, v Revision, by Actor) (Revision, error) {
	v = Revision{Artifact: v.Artifact, Digest: v.Digest, MediaType: v.MediaType, Maker: MakerProgram, Why: v.Why, Kind: v.Kind,
		Facts: v.Facts, StorageKind: cmp.Or(v.StorageKind, StorageFile), Place: v.Place, Source: v.Source}
	if by.Kind == ActorPerson {
		v.Maker = MakerPerson
	}
	if v.Kind == "" {
		var err error
		if v.Kind, err = kindOf(tx, v.Artifact); err != nil {
			return v, err
		}
	}
	var fields []FieldValue
	if v.Kind != "" && v.StorageKind == StorageFile {
		decl, err := kindDecl(tx, v.Kind)
		if err != nil {
			return v, err
		}
		if len(decl.Fields) > 0 {
			content, err := os.ReadFile(s.Artifacts.Path(v.Digest))
			if err != nil {
				return v, err
			}
			if fields, err = decl.ReadFields(content); err != nil {
				return v, fmt.Errorf("%w: it is of the kind %s: %w", ErrWriteRefused, v.Kind, err)
			}
		}
	}
	// A file has no row for its storage kind, as a revision of an earlier
	// store has none.
	rows := maps.Clone(v.Facts)
	if rows == nil {
		rows = map[string]string{}
	}
	if v.StorageKind != StorageFile {
		rows[factStorageKind] = v.StorageKind
	}
	for name, value := range map[string]string{factPlace: v.Place, factSource: v.Source, factKind: v.Kind} {
		if value != "" {
			rows[name] = value
		}
	}
	number, err := insertRevision(tx, now, v, rows)
	if err != nil {
		return v, err
	}
	if err := insertFields(tx, v.Artifact, number, fields); err != nil {
		return v, err
	}
	if by != LocalPerson {
		if err := insertAuthor(tx, v.Artifact, number, by); err != nil {
			return v, err
		}
	}
	v.Number, v.Time = number, now
	if len(v.Facts) == 0 {
		v.Facts = nil
	} else {
		v.Facts = maps.Clone(v.Facts)
	}
	return v, nil
}

// kindDecl returns the declaration of a kind: that of the newest run whose
// workflow declares it. A kind that no run declared has no field.
func kindDecl(q interface {
	Query(query string, args ...any) (*sql.Rows, error)
}, kind string) (KindDecl, error) {
	name, err := json.Marshal(kind)
	if err != nil {
		return KindDecl{}, err
	}
	// instr leaves out most runs before any JSON is read.
	rows, err := q.Query(`SELECT json_extract(topology, '$.kinds') FROM runs
		WHERE instr(topology, ?) > 0 AND json_extract(topology, '$.kinds') IS NOT NULL ORDER BY rowid DESC`, string(name))
	if err != nil {
		return KindDecl{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return KindDecl{}, err
		}
		var kinds map[string]KindDecl
		if err := json.Unmarshal([]byte(raw), &kinds); err != nil {
			return KindDecl{}, fmt.Errorf("the kinds of a run: %w", err)
		}
		if decl, ok := kinds[kind]; ok {
			return decl, nil
		}
	}
	return KindDecl{}, rows.Err()
}

// GiveFeedback stores a comment or a correction of a person on one revision
// of any artifact, and returns the stored record. A correction names a field
// that the kind of the revision declares, or a quote, and has a reason. The
// record of a run's artifact belongs to the run, as one of loom feedback
// does, so a workflow that learns from feedback reads it. An unknown revision
// is an error that wraps ErrNoRevision, and a record that is not well formed
// one that wraps ErrFeedbackRefused.
func (s *SQLite) GiveFeedback(at ArtifactAt, rec FeedbackRecord) (FeedbackRow, error) {
	refuse := func(format string, args ...any) (FeedbackRow, error) {
		return FeedbackRow{}, fmt.Errorf("%w: "+format, append([]any{ErrFeedbackRefused}, args...)...)
	}
	revs, err := s.Revisions(at.Artifact)
	if err != nil {
		return FeedbackRow{}, err
	}
	if len(revs) == 0 {
		return FeedbackRow{}, fmt.Errorf("%w: there is no artifact %s", ErrNoRevision, Address(at.Artifact))
	}
	if at.Revision == 0 {
		return refuse("it names no revision, and a record is about one revision")
	}
	if at.Revision < 1 || at.Revision > len(revs) {
		return FeedbackRow{}, fmt.Errorf("%w: %s has no revision %d (the newest is %d)", ErrNoRevision, Address(at.Artifact), at.Revision, len(revs))
	}
	v := revs[at.Revision-1]
	if run, name, ok := strings.Cut(at.Artifact, "/"); ok {
		r, _, err := s.Get(run)
		if err != nil {
			return FeedbackRow{}, err
		}
		// The workflow says how a person gives feedback on it (ADR 0009).
		if methods := r.Topology.Feedback.Artifacts[name].Methods; !AllowsMethod(methods, MethodViewer) {
			return refuse("artifact %s does not allow the web API, which is %s (methods: %s)", name, MethodName(MethodViewer), strings.Join(MethodKinds(methods), ", "))
		}
	}
	sel := rec.Target.Selector
	if sel != nil && *sel == (Selector{}) {
		sel = nil
	}
	var value string
	if err := json.Unmarshal(rec.Value, &value); err != nil || isNull(rec.Value) {
		return refuse("its value is a text")
	}
	switch rec.Kind {
	case FeedbackComment:
		if strings.TrimSpace(value) == "" {
			return refuse("a comment needs words")
		}
	case FeedbackCorrection:
		if sel == nil {
			return refuse("a correction names the field or the quote that it corrects")
		}
		if strings.TrimSpace(rec.Reason) == "" {
			return refuse("a correction needs a reason")
		}
	default:
		return refuse("%q is no kind of feedback that this call takes: it is %s or %s", rec.Kind, FeedbackComment, FeedbackCorrection)
	}
	if sel != nil {
		switch {
		case sel.Item != "":
			return refuse("an item of a list is corrected with loom feedback correct")
		case sel.Field != "" && (sel.Quote != "" || sel.Prefix != "" || sel.Suffix != ""):
			return refuse("it names both a field and a quote")
		case sel.Field != "":
			decl, err := kindDecl(s.db, v.Kind)
			if err != nil {
				return FeedbackRow{}, err
			}
			f, ok := decl.Fields[sel.Field]
			if !ok {
				return refuse("the kind %q has no field %q (fields: %s)", v.Kind, sel.Field, listOrNone(sortedKeys(decl.Fields)))
			}
			if rec.Kind == FeedbackCorrection {
				if _, err := f.readText(value); err != nil {
					return refuse("the field %q %w", sel.Field, err)
				}
			}
		case v.IsPointer():
			return refuse("Loom keeps no content of %s@%d, so a quote cannot be found in it", Address(at.Artifact), at.Revision)
		default:
			content, err := os.ReadFile(s.Artifacts.Path(v.Digest))
			if err != nil {
				return FeedbackRow{}, err
			}
			if err := checkQuote(content, *sel); err != nil {
				return refuse("%w", err)
			}
		}
	}
	row := FeedbackRow{Run: v.Run, Step: v.Step, Digest: v.Digest, Artifact: at.Artifact, Revision: at.Revision,
		Kind: rec.Kind, Value: plainJSON(value), Reason: rec.Reason, Author: Author{Kind: AuthorPerson}}
	if sel != nil {
		row.Selector = plainJSON(sel)
	}
	ids, err := s.AddFeedback([]FeedbackRow{row})
	if err != nil {
		return FeedbackRow{}, err
	}
	stored, err := s.db.Query(`SELECT `+feedbackColumns+` FROM feedback WHERE id = ?`, ids[0])
	if err != nil {
		return FeedbackRow{}, err
	}
	rows, err := scanFeedback(stored)
	if err != nil {
		return FeedbackRow{}, err
	}
	rows[0].Artifact, rows[0].Revision = at.Artifact, at.Revision
	return rows[0], nil
}

// ErrFeedbackRefused is the refusal of GiveFeedback for a record that is not
// well formed.
var ErrFeedbackRefused = errors.New("feedback refused")

// plainJSON writes v, which always can be written, with <, > and & as they
// are, as the records of the command line hold them.
func plainJSON(v any) json.RawMessage {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(v) //nolint:errcheck // a text and a selector can always be written
	return json.RawMessage(strings.TrimRight(b.String(), "\n"))
}

// readText reads a value that a person gave as text, as a correction does.
func (f KindField) readText(text string) (FieldValue, error) {
	if f.Type != FieldNumber {
		return f.read(text)
	}
	var n json.Number
	if err := json.Unmarshal([]byte(text), &n); err != nil {
		return FieldValue{}, fmt.Errorf("is no number: %s", text)
	}
	return f.read(n)
}
