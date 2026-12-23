package kernel

import "database/sql"

// fieldsSchema holds the values of the fields of a kind, beside the facts of
// a revision. A store that was made before kinds gets the table, empty.
const fieldsSchema = `
CREATE TABLE IF NOT EXISTS field_values (
	artifact TEXT NOT NULL,
	number   INTEGER NOT NULL,
	name     TEXT NOT NULL,
	type     TEXT NOT NULL,
	value    TEXT NOT NULL,
	rank     REAL,
	PRIMARY KEY (artifact, number, name)
);
`

// insertFields writes the values of the fields of one revision.
func insertFields(tx *sql.Tx, artifact string, number int, values []FieldValue) error {
	for _, v := range values {
		if _, err := tx.Exec(`INSERT INTO field_values (artifact, number, name, type, value, rank) VALUES (?, ?, ?, ?, ?, ?)`,
			artifact, number, v.Name, v.Type, v.Value, v.Rank); err != nil {
			return err
		}
	}
	return nil
}

// FieldValues returns the values of the fields of one revision, sorted by
// name. It opens no artifact. A revision of no kind, or of a kind with no
// declared field, has none.
func (s *SQLite) FieldValues(artifact string, number int) ([]FieldValue, error) {
	rows, err := s.db.Query(`SELECT name, type, value, rank FROM field_values WHERE artifact = ? AND number = ? ORDER BY name`, artifact, number)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var values []FieldValue
	for rows.Next() {
		var v FieldValue
		if err := rows.Scan(&v.Name, &v.Type, &v.Value, &v.Rank); err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, rows.Err()
}
