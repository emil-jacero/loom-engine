package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// authorsSchema holds who wrote a revision, in the form of an actor, beside
// the maker of the table of revisions. A store that was made before authors
// gets the table, empty.
const authorsSchema = `
CREATE TABLE IF NOT EXISTS revision_authors (
	artifact TEXT NOT NULL,
	number   INTEGER NOT NULL,
	author   TEXT NOT NULL,
	PRIMARY KEY (artifact, number)
);
`

// insertAuthor writes who wrote one revision.
func insertAuthor(tx *sql.Tx, artifact string, number int, by Actor) error {
	author, err := json.Marshal(by)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO revision_authors (artifact, number, author) VALUES (?, ?, ?)`, artifact, number, string(author))
	return err
}

// AuthorOf returns who wrote the revision.
func (s *SQLite) AuthorOf(v Revision) (Actor, error) {
	var author string
	err := s.db.QueryRow(`SELECT author FROM revision_authors WHERE artifact = ? AND number = ?`, v.Artifact, v.Number).Scan(&author)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Actor{}, err
	}
	return v.author(author)
}

// author reads who wrote the revision from the row of the store, which is
// empty when there is none. A revision from before the store kept that is
// resolved from its maker: a step of a run, whose visit and launch are then
// not known, or the one person of the computer.
func (v Revision) author(row string) (Actor, error) {
	if row == "" {
		if v.Maker != MakerRun {
			return LocalPerson, nil
		}
		start := LocalPerson
		return Actor{Kind: ActorLaunch, Name: "run/" + v.Run + "/step/" + v.Step, For: &start}, nil
	}
	by, err := readActor(row)
	if err != nil {
		return Actor{}, fmt.Errorf("artifact %s@%d: author: %w", v.Artifact, v.Number, err)
	}
	return by, nil
}
