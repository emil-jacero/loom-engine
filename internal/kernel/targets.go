package kernel

import (
	"database/sql"
	"errors"
)

// targetsSchema holds the revision that a feedback record is about. The
// table of feedback names the digest of an artifact only. A store that was
// made before targets gets the table, empty.
const targetsSchema = `
CREATE TABLE IF NOT EXISTS feedback_targets (
	id       TEXT PRIMARY KEY,
	artifact TEXT NOT NULL,
	number   INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS feedback_targets_artifact ON feedback_targets (artifact);
`

// ArtifactAt names one revision of an artifact.
type ArtifactAt struct {
	Artifact string
	Revision int
}

// insertTarget writes the revision that a record is about, and returns it. A
// row that names no artifact gets the newest revision with its digest that
// its step wrote. In a run that goes on from an earlier one, that can be what
// the earlier run gave, or what a person put in its place. A record on a gate, or one whose revision the store does
// not hold, has none.
func insertTarget(tx *sql.Tx, id string, r FeedbackRow) (ArtifactAt, bool, error) {
	if r.Digest == "" {
		return ArtifactAt{}, false, nil
	}
	at := ArtifactAt{r.Artifact, r.Revision}
	if at.Artifact == "" {
		err := tx.QueryRow(`SELECT artifact, number FROM revisions WHERE digest = ?1 AND step = ?3
			AND (run = ?2 OR run IN (SELECT from_run FROM taken_visits WHERE run = ?2))
			OR digest = ?1 AND run = '' AND substr(artifact, 1, length(?2) + 1) = ?2 || '/' ORDER BY run = ?2 DESC, seq DESC LIMIT 1`,
			r.Digest, r.Run, r.Step).Scan(&at.Artifact, &at.Revision)
		if errors.Is(err, sql.ErrNoRows) {
			return ArtifactAt{}, false, nil
		}
		if err != nil {
			return ArtifactAt{}, false, err
		}
	}
	_, err := tx.Exec(`INSERT INTO feedback_targets (id, artifact, number) VALUES (?, ?, ?)`, id, at.Artifact, at.Revision)
	return at, err == nil, err
}

// FeedbackOn returns the records about any revision of an artifact, in the
// order in which they were stored, each with its Artifact and Revision. A
// record from before targets is found by its run, its step and its digest.
func (s *SQLite) FeedbackOn(artifact string) ([]FeedbackRow, error) {
	const byDigest = `FROM revisions v WHERE v.artifact = ?1 AND v.digest = f.artifact_digest AND v.run = f.run AND v.step = f.step`
	rows, err := s.db.Query(`SELECT f.id, COALESCE(t.number, (SELECT MAX(v.number) `+byDigest+`))
		FROM feedback f LEFT JOIN feedback_targets t ON t.id = f.id
		WHERE t.artifact = ?1 OR (t.id IS NULL AND f.artifact_digest <> '' AND EXISTS (SELECT 1 `+byDigest+`))
		ORDER BY f.seq`, artifact)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	numbers := map[string]int{}
	var ids []any
	for rows.Next() {
		var id string
		var number int
		if err := rows.Scan(&id, &number); err != nil {
			return nil, err
		}
		numbers[id] = number
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	out := make([]FeedbackRow, 0, len(ids))
	for _, id := range ids {
		found, err := s.db.Query(`SELECT `+feedbackColumns+` FROM feedback WHERE id = ?`, id)
		if err != nil {
			return nil, err
		}
		records, err := scanFeedback(found)
		if err != nil {
			return nil, err
		}
		for _, r := range records {
			r.Artifact, r.Revision = artifact, numbers[r.ID]
			out = append(out, r)
		}
	}
	return out, nil
}
