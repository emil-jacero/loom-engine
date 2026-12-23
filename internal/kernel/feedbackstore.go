package kernel

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

// FeedbackRow is a stored feedback record. Run and Step say where the record
// came from. Digest is the artifact's digest, or empty for a record on a gate.
// The store sets ID and Time. A caller never does.
type FeedbackRow struct {
	ID       string
	Time     string
	Run      string
	Step     string
	Digest   string
	Selector json.RawMessage
	Kind     string
	Scope    string
	Value    json.RawMessage
	Reason   string
	Repeats  string
	Author   Author
	// Artifact and Revision name the revision that a record with a digest is
	// about. A caller that knows them sets both. Of the reads, only
	// FeedbackOn fills them in.
	Artifact string
	Revision int
	// Failed is the mark of a comment from a page whose quote the kernel
	// did not find, with the reason. It is empty for every other record.
	Failed string
}

// RefusedRow is the error for a row that names no stored record in its
// repeats field. AddFeedback and Answer both return it. Index counts
// the rows of the call from 1. For Answer, it counts the rows of the
// feedback file.
type RefusedRow struct {
	Index int
	Err   error
}

func (e *RefusedRow) Error() string { return fmt.Sprintf("record %d: %v", e.Index, e.Err) }
func (e *RefusedRow) Unwrap() error { return e.Err }

// AddFeedback appends rows in one transaction and returns their ids. It
// refuses a row whose Repeats names no stored record, and then it stores no
// row at all. It only inserts: no statement of the kernel updates or deletes
// a feedback row.
func (s *SQLite) AddFeedback(rows []FeedbackRow) ([]string, error) {
	var ids []string
	err := s.tx(func(tx *sql.Tx, now string) (err error) {
		ids, err = insertFeedback(tx, now, rows, nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// insertFeedback appends rows in the transaction tx and returns their ids.
// It calls after, when it is not nil, once after each insert, and an error
// from it stops the insert.
func insertFeedback(tx *sql.Tx, now string, rows []FeedbackRow, after func() error) ([]string, error) {
	ids := make([]string, 0, len(rows))
	var last int64
	if err := tx.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM feedback`).Scan(&last); err != nil {
		return nil, err
	}
	for i, r := range rows {
		if r.Repeats != "" {
			var found int
			err := tx.QueryRow(`SELECT COUNT(*) FROM feedback WHERE id = ?`, r.Repeats).Scan(&found)
			if err != nil {
				return nil, err
			}
			if found == 0 {
				return nil, &RefusedRow{Index: i + 1, Err: fmt.Errorf("repeats %q names no stored record", r.Repeats)}
			}
		}
		author, err := json.Marshal(r.Author)
		if err != nil {
			return nil, err
		}
		last++
		id := fmt.Sprintf("f-%d", last)
		_, err = tx.Exec(`INSERT INTO feedback (seq, id, time, run, step, artifact_digest, selector, kind, scope, value, reason, repeats, author, failed)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			last, id, now, r.Run, r.Step, r.Digest, jsonOrNull(r.Selector), r.Kind, r.Scope,
			jsonOrNull(r.Value), r.Reason, r.Repeats, string(author), r.Failed)
		if err != nil {
			return nil, err
		}
		at, onArtifact, err := insertTarget(tx, id, r)
		if err != nil {
			return nil, err
		}
		if onArtifact {
			if err := tell(tx, now, NewsFeedback, r.Step, FeedbackNews{Address(at.Artifact), at.Revision, id}); err != nil {
				return nil, err
			}
		}
		ids = append(ids, id)
		if after != nil {
			if err := after(); err != nil {
				return nil, err
			}
		}
	}
	return ids, nil
}

func jsonOrNull(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "null"
	}
	return string(raw)
}

// feedbackColumns are the columns of a stored feedback record, in the order
// in which scanFeedback reads them.
const feedbackColumns = `id, time, run, step, artifact_digest, selector, kind, scope, value, reason, repeats, author, failed`

// Feedback returns the records of a run in the order in which they were stored.
func (s *SQLite) Feedback(run string) ([]FeedbackRow, error) {
	rows, err := s.db.Query(`SELECT `+feedbackColumns+` FROM feedback WHERE run = ? ORDER BY seq`, run)
	if err != nil {
		return nil, err
	}
	return scanFeedback(rows)
}

// scanFeedback reads the rows of a query for feedbackColumns, and closes
// them.
func scanFeedback(rows *sql.Rows) ([]FeedbackRow, error) {
	defer rows.Close()
	var out []FeedbackRow
	for rows.Next() {
		r, err := scanFeedbackRow(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// scanFeedbackRow reads one row of feedbackColumns.
func scanFeedbackRow(scan func(...any) error) (FeedbackRow, error) {
	var r FeedbackRow
	var selector, value, author string
	err := scan(&r.ID, &r.Time, &r.Run, &r.Step, &r.Digest, &selector, &r.Kind, &r.Scope,
		&value, &r.Reason, &r.Repeats, &author, &r.Failed)
	if err != nil {
		return FeedbackRow{}, err
	}
	r.Selector, r.Value = json.RawMessage(selector), json.RawMessage(value)
	if err := json.Unmarshal([]byte(author), &r.Author); err != nil {
		return FeedbackRow{}, fmt.Errorf("feedback %s: author: %w", r.ID, err)
	}
	return r, nil
}
