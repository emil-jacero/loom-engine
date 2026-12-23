package kernel

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"
)

// keysSchema holds the key of each start that had one. A store that was made
// before keys gets the table, empty.
const keysSchema = `
CREATE TABLE IF NOT EXISTS run_keys (
	key TEXT PRIMARY KEY,
	run TEXT NOT NULL
);
`

// maxKey is the most characters the key of a start may have.
const maxKey = 200

// CheckStartKey refuses the key of a start that is too long. An empty key is
// no key.
func CheckStartKey(key string) error {
	if n := utf8.RuneCountInString(key); n > maxKey {
		return fmt.Errorf("the key has %d characters, and a key has at most %d", n, maxKey)
	}
	return nil
}

// KeyTakenError is the error of CreateRun for a run whose key an earlier run
// has. It names that run, and nothing was written.
type KeyTakenError struct{ Run string }

func (e *KeyTakenError) Error() string { return "the key of this start is that of the run " + e.Run }

// takeKey writes the key of a run, or fails with a *KeyTakenError.
func takeKey(tx *sql.Tx, key, run string) error {
	var first string
	err := tx.QueryRow(`SELECT run FROM run_keys WHERE key = ?`, key).Scan(&first)
	if err == nil {
		return &KeyTakenError{Run: first}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = tx.Exec(`INSERT INTO run_keys (key, run) VALUES (?, ?)`, key, run)
	return err
}

// RunOfKey returns the run that was started with the key.
func (s *SQLite) RunOfKey(key string) (Run, bool, error) {
	var id string
	err := s.db.QueryRow(`SELECT run FROM run_keys WHERE key = ?`, key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, false, nil
	}
	if err != nil {
		return Run{}, false, err
	}
	return s.Get(id)
}

// outsideKinds are the kinds of an actor that may act from outside of Loom. A
// launch is not one: only the kernel names a launch.
var outsideKinds = []string{ActorPerson, ActorAutomation, ActorLiveData, ActorProgram}

// maxActorName is the most characters the name of an actor may have.
const maxActorName = 200

// CheckOutside refuses an actor that a program names for itself over the web
// API when it is not one that acts from outside, or has no name. For, when it
// is there, is the start of the chain, so it has no For of its own.
func (a Actor) CheckOutside() error {
	if err := a.checkOutside(); err != nil {
		return err
	}
	if a.For == nil {
		return nil
	}
	if a.For.For != nil {
		return errors.New("the actor in for is the start of the chain, and has no for of its own")
	}
	if err := a.For.checkOutside(); err != nil {
		return fmt.Errorf("for: %w", err)
	}
	return nil
}

func (a Actor) checkOutside() error {
	if !slices.Contains(outsideKinds, a.Kind) {
		return fmt.Errorf("the kind of an actor is one of person, automation, live-data and program, not %q", a.Kind)
	}
	if n := utf8.RuneCountInString(a.Name); n == 0 || n > maxActorName {
		return fmt.Errorf("the name of an actor has 1 to %d characters, not %d", maxActorName, n)
	}
	return nil
}

// Starters returns who started each run, by run.
func (s *SQLite) Starters() (map[string]Actor, error) {
	// The start record is the first entry of a run, so the index finds it.
	rows, err := s.db.Query(`SELECT r.id, COALESCE((SELECT json_extract(j.attrs, '$.started_by') FROM journal j
		WHERE j.run_id = r.id ORDER BY j.seq LIMIT 1), '') FROM runs r`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	starters := map[string]Actor{}
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		by := LocalPerson
		if raw != "" {
			if by, err = readActor(raw); err != nil {
				return nil, fmt.Errorf("run %s: started by: %w", id, err)
			}
		}
		starters[id] = by
	}
	return starters, rows.Err()
}
