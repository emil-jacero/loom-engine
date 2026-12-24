package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// EventEngine is the journal event that says on which engine the launches of
// a run went from then on. There is one at the first launch, and one more
// each time that it changes.
const EventEngine = "loom.engine"

// The network of an engine.
const (
	NetworkClosed = "closed" // nothing on the engine reaches the outside but through the gateway
	NetworkOpen   = "open"   // a step can reach any address
)

// EngineUse names an engine and says whether its network was closed.
type EngineUse struct {
	Network string `json:"network"`
	Engine  string `json:"engine"`
}

// String says it in one line, for a person.
func (u EngineUse) String() string {
	if u.Network == NetworkClosed {
		return "closed: the steps ran on " + u.Engine + ", with no way out but the gateway"
	}
	return "open: the network was not closed, so a step could reach any address (" + u.Engine + ")"
}

// EngineJournal is where the runner records the engine of a run. *SQLite
// implements it.
type EngineJournal interface {
	EngineUsed(run, step string, u EngineUse) error
	// BeganBeforeEngines says whether a step of the run ended before Loom
	// recorded the engine of a run.
	BeganBeforeEngines(run string) (bool, error)
}

var _ EngineJournal = (*SQLite)(nil)

// EngineUsed records the engine of a launch, when it is not the one that the
// run has on record already.
func (s *SQLite) EngineUsed(run, step string, u EngineUse) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		var last string
		err := tx.QueryRow(`SELECT attrs FROM journal WHERE run_id = ? AND event = ? ORDER BY seq DESC LIMIT 1`, run, EventEngine).Scan(&last)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var before EngineUse
		if err == nil && json.Unmarshal([]byte(last), &before) == nil && before == u {
			return nil
		}
		return record(tx, now, run, EventEngine, step, u, map[string]any{})
	})
}

// BeganBeforeEngines looks for a step that ended before the first entry of an
// engine.
func (s *SQLite) BeganBeforeEngines(run string) (bool, error) {
	var before bool
	err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM journal WHERE run_id = ?1 AND event = ?2
		AND seq < COALESCE((SELECT MIN(seq) FROM journal WHERE run_id = ?1 AND event = ?3), seq + 1))`, run, EventStepEnd, EventEngine).Scan(&before)
	return before, err
}

// ReadEngineUse reads the entry of an engine.
func ReadEngineUse(e Entry) (EngineUse, error) {
	var u EngineUse
	if err := json.Unmarshal(e.Attrs, &u); err != nil {
		return EngineUse{}, fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	return u, nil
}

// engineUse names the engine of this runner.
func (d Dagger) engineUse() EngineUse {
	if d.Closed != nil {
		return EngineUse{Network: NetworkClosed, Engine: d.Closed.Engine.Host()}
	}
	for _, name := range engineVariables {
		if host := os.Getenv(name); host != "" {
			return EngineUse{Network: NetworkOpen, Engine: host}
		}
	}
	return EngineUse{Network: NetworkOpen, Engine: "the engine that Dagger starts"}
}
