package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// innerSchema is the table of the inner runs. It has one row for each inner
// run that a visit of a workflow step wants, from the moment the kernel opens
// the visit. run is empty until the inner run is started, and is set in the
// transaction that creates it. So a row stands for one start, however often
// the kernel begins again.
const innerSchema = `
CREATE TABLE IF NOT EXISTS inner_runs (
	parent TEXT NOT NULL,
	step   TEXT NOT NULL,
	visit  INTEGER NOT NULL,
	item   INTEGER NOT NULL,
	input  TEXT NOT NULL,
	run    TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (parent, step, visit, item)
);
CREATE INDEX IF NOT EXISTS inner_runs_run ON inner_runs (run);
`

// EventInnerRunStart records in the journal of the outer run that an inner
// run was started, in the transaction that creates it.
const EventInnerRunStart = "loom.inner_run.start"

// Parent is the visit of a workflow step that started an inner run. A run
// that a person or a program started has none.
type Parent struct {
	Run   string `json:"run"`
	Step  string `json:"step"`
	Visit int    `json:"visit"`
}

// InnerRun is one inner run of a visit of a workflow step. Run is empty, and
// Status and State too, while it waits for its start.
type InnerRun struct {
	Parent
	Item   int
	Input  json.RawMessage
	Run    string
	Status Status
	State  string
}

const innerRead = `SELECT i.parent, i.step, i.visit, i.item, i.input, i.run, COALESCE(r.status, ''), COALESCE(r.state, '')
	FROM inner_runs i LEFT JOIN runs r ON r.id = i.run `

type querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func readInnerRuns(q querier, where string, args ...any) ([]InnerRun, error) {
	rows, err := q.Query(innerRead+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InnerRun
	for rows.Next() {
		var r InnerRun
		var input string
		if err := rows.Scan(&r.Parent.Run, &r.Step, &r.Visit, &r.Item, &input, &r.Run, &r.Status, &r.State); err != nil {
			return nil, err
		}
		r.Input = json.RawMessage(input)
		out = append(out, r)
	}
	return out, rows.Err()
}

// InnerRuns returns the inner runs of a run, of every visit of every workflow
// step, in the order in which they were wanted.
func (s *SQLite) InnerRuns(run string) ([]InnerRun, error) {
	return readInnerRuns(s.db, `WHERE i.parent = ? ORDER BY i.rowid`, run)
}

// ReadParent returns the visit of a workflow step that started the run of the
// entries, or nil for a run that is no inner run.
func ReadParent(entries []Entry) *Parent {
	var attrs struct {
		Parent *Parent `json:"parent"`
	}
	if e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventRunStart }); ok {
		json.Unmarshal(e.Attrs, &attrs) //nolint:errcheck // a start entry that does not read names no parent
	}
	return attrs.Parent
}

// AllInner returns each inner run of the store that has started, by its id.
func (s *SQLite) AllInner() (map[string]InnerRun, error) {
	runs, err := readInnerRuns(s.db, `WHERE i.run <> ''`)
	if err != nil {
		return nil, err
	}
	out := make(map[string]InnerRun, len(runs))
	for _, r := range runs {
		out[r.Run] = r
	}
	return out, nil
}

// innerOfVisit returns the inner runs of the visit that the run is in.
func innerOfVisit(q querier, r Run) ([]InnerRun, error) {
	return readInnerRuns(q, `WHERE i.parent = ? AND i.step = ? AND i.visit = ? ORDER BY i.item`, r.ID, r.State, r.Visits[r.State])
}

// openInner counts the inner runs that are at work and those that wait for
// their start.
func countInner(runs []InnerRun) (open, waiting int) {
	for _, r := range runs {
		switch {
		case r.Run == "":
			waiting++
		case !r.Status.Final():
			open++
		}
	}
	return open, waiting
}

// OpenInner writes the start record of a workflow step, with what the step
// got, and one row for each inner run that it wants, by its input. The run is
// then inside.
func (s *SQLite) OpenInner(r Run, bundle []byte, inputs []json.RawMessage) error {
	made, err := s.madeFrom(r, bundle)
	if err != nil {
		return err
	}
	return s.tx(func(tx *sql.Tx, now string) error {
		if err := begin(tx, now, r, bundle, made, Inside); err != nil {
			return err
		}
		for i, input := range inputs {
			_, err := tx.Exec(`INSERT INTO inner_runs (parent, step, visit, item, input) VALUES (?, ?, ?, ?, ?)`,
				r.ID, r.State, r.Visits[r.State], i+1, string(input))
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// NextInside returns the oldest run that is inside and that the kernel can
// move: it has an inner run to start, or every inner run of its visit has
// ended.
func (s *SQLite) NextInside() (Run, bool, error) {
	rows, err := s.db.Query(`SELECT id FROM runs WHERE status = ? ORDER BY rowid`, Inside)
	if err != nil {
		return Run{}, false, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return Run{}, false, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return Run{}, false, err
	}
	for _, id := range ids {
		r, ok, err := s.Get(id)
		if err != nil {
			return Run{}, false, err
		}
		if !ok || r.Status != Inside {
			continue
		}
		runs, err := innerOfVisit(s.db, r)
		if err != nil {
			return Run{}, false, err
		}
		step, _ := r.Topology.Step(r.State)
		if open, waiting := countInner(runs); open == 0 || waiting > 0 && open < step.atOnce() {
			return r, true, nil
		}
	}
	return Run{}, false, nil
}

// StartInner starts inner runs of the visit that the run is in, until as many
// are at work as the step allows or none waits. Each one is created together
// with its place in the row that asked for it and a record in the journal of
// the outer run. It returns every inner run of the visit.
func (s *SQLite) StartInner(outer Run) ([]InnerRun, error) {
	entries, err := s.Journal(outer.ID)
	if err != nil {
		return nil, err
	}
	bound, err := ReadBoundMemory(entries)
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", outer.ID, err)
	}
	if outer.StartedBy, err = readStarter(entries); err != nil {
		return nil, fmt.Errorf("run %s: %w", outer.ID, err)
	}
	step, ok := outer.Topology.Step(outer.State)
	if !ok || step.Inner == nil {
		return nil, fmt.Errorf("run %s: %q is no step that starts a run", outer.ID, outer.State)
	}
	var runs []InnerRun
	err = s.tx(func(tx *sql.Tx, now string) error {
		status, err := statusOf(tx, outer.ID)
		if err != nil {
			return err
		}
		if status != Inside {
			if refused := closedTo(outer.ID, status); refused != nil {
				return refused
			}
			return fmt.Errorf("run %s: is %s, and only a run that is inside starts an inner run", outer.ID, status)
		}
		if runs, err = innerOfVisit(tx, outer); err != nil {
			return err
		}
		open, _ := countInner(runs)
		for i := range runs {
			if open >= step.atOnce() {
				break
			}
			if runs[i].Run != "" {
				continue
			}
			r, err := s.innerRun(tx, outer, step, runs[i], bound)
			if err != nil {
				return err
			}
			if err := createRun(tx, now, r); err != nil {
				return err
			}
			_, err = tx.Exec(`UPDATE inner_runs SET run = ? WHERE parent = ? AND step = ? AND visit = ? AND item = ?`,
				r.ID, outer.ID, step.ID, runs[i].Visit, runs[i].Item)
			if err != nil {
				return err
			}
			err = record(tx, now, outer.ID, EventInnerRunStart, step.ID,
				map[string]any{"run": r.ID, "item": runs[i].Item, "workflow": r.Workflow}, map[string]any{})
			if err != nil {
				return err
			}
			runs[i].Run, runs[i].Status, runs[i].State = r.ID, r.Status, r.State
			if !r.Status.Final() {
				open++
			}
		}
		return nil
	})
	return runs, err
}

// innerRun makes the inner run that a row asks for. Its question and its
// prompt become artifacts of its own, made by the step of the outer run.
func (s *SQLite) innerRun(tx *sql.Tx, outer Run, step Step, row InnerRun, bound map[string]BoundMemory) (Run, error) {
	id, err := freeRunID(tx)
	if err != nil {
		return Run{}, err
	}
	in := step.Inner
	r := NewRun(id, in.Dir, in.Digest, in.Topology, row.Input)
	r.Modules = in.Modules
	r.Parent = &row.Parent
	start := outer.Starter().startOf()
	r.StartedBy = Actor{Kind: ActorLaunch, Name: fmt.Sprintf("run/%s/step/%s/visit/%d/launch/1", outer.ID, step.ID, row.Visit), For: &start}
	for name, from := range step.Memory {
		if m, ok := bound[from]; ok {
			if r.Memory == nil {
				r.Memory = map[string]BoundMemory{}
			}
			r.Memory[name] = m
		}
	}
	var fields map[string]string
	if err := json.Unmarshal(row.Input, &fields); err != nil {
		return Run{}, fmt.Errorf("run %s: item %d of %s: %w", outer.ID, row.Item, step.ID, err)
	}
	for _, name := range boundInputs {
		text, ok := fields[name]
		if !ok {
			continue
		}
		digest, err := s.Artifacts.Put([]byte(text))
		if err != nil {
			return Run{}, err
		}
		r.TookIn = append(r.TookIn, ArtifactRef{Name: name, MediaType: "text/plain", Digest: digest,
			Why: fmt.Sprintf("The %s of the run, as the step %s of the run %s gave it.", name, step.ID, outer.ID)})
	}
	return r, nil
}

// freeRunID returns a new id that no run has. One step can start many runs,
// and an id that is taken would undo them all.
func freeRunID(tx *sql.Tx) (string, error) {
	for {
		id := NewRunID()
		status, err := statusOf(tx, id)
		if err != nil {
			return "", err
		}
		if status == "" {
			return id, nil
		}
	}
}

// abandonInner ends every open inner run of a run that a person abandoned, in
// the transaction that ends the outer run: a ready, waiting or inside one at
// once, with its own inner runs, and a running one by a stop request.
func abandonInner(tx *sql.Tx, now, outer, by, reason string) error {
	runs, err := readInnerRuns(tx, `WHERE i.parent = ? AND i.run <> '' ORDER BY i.rowid`, outer)
	if err != nil {
		return err
	}
	why := "the outer run " + outer + " was abandoned"
	if reason != "" {
		why += ": " + reason
	}
	for _, r := range runs {
		_, err := abandonRun(tx, now, r.Run, by, why)
		if err != nil && !errors.Is(err, ErrRunEnded) && !errors.Is(err, ErrRunStopping) {
			return err
		}
	}
	return nil
}
