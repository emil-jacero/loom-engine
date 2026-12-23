package kernel

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// News tells programs outside the kernel that something changed, over all
// runs. Each piece of news is one entry of the journal, written in the
// transaction of the change, so its number is the number of its entry. The
// numbers grow over all runs, and a program that was away reads on after the
// last number that it saw.
//
// An entry of news belongs to no run: its run_id is empty. So the journal of
// a run holds what it held before, and feedback on a delivered run adds
// nothing to it (ADR 0008). A store that was made before news has none of
// what happened until then.
const (
	newsPrefix   = "loom.news."
	NewsRun      = "run"
	NewsGate     = "gate"
	NewsRevision = "revision"
	NewsFeedback = "feedback"
)

// Whether a gate opened or closed, in the news of a gate.
const (
	GateOpen   = "open"
	GateClosed = "closed"
)

// RunNews says that a run began, moved or ended.
type RunNews struct {
	Run      string `json:"run"`
	Workflow string `json:"workflow"`
	Status   Status `json:"status"`
	Step     string `json:"step"`
}

// GateNews says that a gate began to wait, or stopped.
type GateNews struct {
	Run   string `json:"run"`
	Step  string `json:"step"`
	Kind  string `json:"kind"`
	State string `json:"state"`
}

// RevisionNews says that an artifact has a new revision.
type RevisionNews struct {
	Address   string `json:"address"`
	Number    int    `json:"number"`
	Kind      string `json:"kind"`
	MediaType string `json:"media_type"`
}

// FeedbackNews says that a revision has a new record of feedback.
type FeedbackNews struct {
	Address string `json:"address"`
	Number  int    `json:"number"`
	ID      string `json:"id"`
}

// News is one piece of news, as it is read back.
type News struct {
	Number int64
	Name   string // NewsRun, NewsGate, NewsRevision or NewsFeedback
	Fields json.RawMessage
}

// tell writes one piece of news.
func tell(tx *sql.Tx, now, name, step string, fields any) error {
	return record(tx, now, "", newsPrefix+name, step, fields, struct{}{})
}

// tellRun tells where a run is now. Each write that changes the status of a
// run calls it once, after the change, so a run that begins to wait also
// tells that its gate opened.
func tellRun(tx *sql.Tx, now, id string) error {
	r, err := scanRun(tx.QueryRow(`SELECT `+runRead+` FROM runs WHERE id = ?`, id))
	if err != nil {
		return fmt.Errorf("run %s: news: %w", id, err)
	}
	if err := tell(tx, now, NewsRun, r.State, RunNews{r.ID, r.Workflow, r.Status, r.State}); err != nil {
		return err
	}
	if r.Status != Waiting {
		return nil
	}
	return tellGate(tx, now, r, GateOpen)
}

// tellGate tells that the gate at which the run is opened or closed.
func tellGate(tx *sql.Tx, now string, r Run, state string) error {
	step, _ := r.Topology.Step(r.State)
	return tell(tx, now, NewsGate, step.ID, GateNews{r.ID, step.ID, step.GateKindOf(), state})
}

// NewsAfter returns at most limit pieces of news whose number is greater than
// after, in order.
func (s *SQLite) NewsAfter(after int64, limit int) ([]News, error) {
	rows, err := s.db.Query(`SELECT seq, event, attrs FROM journal WHERE run_id = '' AND seq > ? ORDER BY seq LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var news []News
	for rows.Next() {
		var n News
		var event, attrs string
		if err := rows.Scan(&n.Number, &event, &attrs); err != nil {
			return nil, err
		}
		n.Name, n.Fields = strings.TrimPrefix(event, newsPrefix), json.RawMessage(attrs)
		news = append(news, n)
	}
	return news, rows.Err()
}

// LastEntry returns the number of the newest entry of the journal, over all
// runs, and 0 for an empty journal.
func (s *SQLite) LastEntry() (int64, error) {
	var n int64
	err := s.db.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM journal`).Scan(&n)
	return n, err
}
