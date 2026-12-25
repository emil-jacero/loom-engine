package kernel

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite" // the driver (ADR 0006)
)

const schema = `
CREATE TABLE IF NOT EXISTS runs (
	id            TEXT PRIMARY KEY,
	workflow      TEXT NOT NULL,
	module        TEXT NOT NULL,
	module_digest TEXT NOT NULL,
	topology      TEXT NOT NULL,
	input         TEXT NOT NULL,
	state         TEXT NOT NULL,
	status        TEXT NOT NULL,
	visits        TEXT NOT NULL,
	launches      INTEGER NOT NULL,
	cut           INTEGER NOT NULL DEFAULT 0,
	created       TEXT NOT NULL,
	updated       TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS journal (
	seq    INTEGER PRIMARY KEY,
	run_id TEXT NOT NULL,
	time   TEXT NOT NULL,
	event  TEXT NOT NULL,
	step   TEXT NOT NULL,
	attrs  TEXT NOT NULL,
	body   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS journal_run ON journal (run_id, seq);
CREATE TABLE IF NOT EXISTS feedback (
	seq             INTEGER PRIMARY KEY,
	id              TEXT NOT NULL UNIQUE,
	time            TEXT NOT NULL,
	run             TEXT NOT NULL,
	step            TEXT NOT NULL,
	artifact_digest TEXT NOT NULL,
	selector        TEXT NOT NULL,
	kind            TEXT NOT NULL,
	scope           TEXT NOT NULL,
	value           TEXT NOT NULL,
	reason          TEXT NOT NULL,
	repeats         TEXT NOT NULL,
	author          TEXT NOT NULL,
	failed          TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS feedback_run ON feedback (run, seq);
CREATE TABLE IF NOT EXISTS revisions (
	seq        INTEGER PRIMARY KEY,
	artifact   TEXT NOT NULL,
	number     INTEGER NOT NULL,
	digest     TEXT NOT NULL,
	media_type TEXT NOT NULL,
	maker      TEXT NOT NULL,
	run        TEXT NOT NULL,
	step       TEXT NOT NULL,
	why        TEXT NOT NULL,
	time       TEXT NOT NULL,
	UNIQUE (artifact, number)
);
CREATE TABLE IF NOT EXISTS facts (
	artifact TEXT NOT NULL,
	number   INTEGER NOT NULL,
	name     TEXT NOT NULL,
	value    TEXT NOT NULL,
	PRIMARY KEY (artifact, number, name)
);
CREATE TABLE IF NOT EXISTS bodies (
	digest TEXT PRIMARY KEY,
	size   INTEGER NOT NULL,
	data   BLOB NOT NULL
);
`

const runColumns = `id, workflow, module, module_digest, topology, input, state, status, visits, launches`

// runRead is what a read of a run takes from its row: runColumns, the number
// of cut launches, and the times the store wrote, which CreateRun sets itself.
// Of a run that waits before a step it takes what the entry of that says.
const runRead = runColumns + `, cut, created, updated, CASE status WHEN '` + string(Waiting) + `' THEN
	(SELECT attrs FROM journal WHERE run_id = runs.id AND event = '` + EventHold + `' AND step = runs.state ORDER BY seq DESC LIMIT 1) END`

// SQLite is the Store on one SQLite file.
type SQLite struct {
	db  *sql.DB
	Now func() time.Time
	// Artifacts is where Bundle reads the content of a bound memory, where
	// loom start stores the question and the prompt, where Freeze stores a
	// frozen file, and where WriteSnapshotFolder reads that file and the
	// artifacts that it points at. OpenSQLite sets it to the
	// folder artifacts beside the SQLite file, as loom lays out its local
	// state.
	Artifacts Artifacts
	// Stop is a failure point that only a test sets. Answer calls it at each
	// point of its save, and an error from it stops the save.
	Stop func() error
}

var _ Store = (*SQLite)(nil)

// OpenSQLite opens the store and creates its tables if they are missing. A
// store that was made before the feedback table had the column failed gets
// it, empty for every record that is there. A store that was made before
// the table of revisions gets it, empty: an artifact of a run that ended
// before then has no revision. A store that was made before the table of
// bodies gets it, empty: a run that ended before then has no model call
// entries. A store that was made before the table of facts gets it, empty:
// a revision that was written before then has only the facts of the kernel.
func OpenSQLite(path string) (*SQLite, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(FULL)")
	q.Set("_txlock", "immediate")
	dsn := (&url.URL{Scheme: "file", Path: abs, RawQuery: q.Encode()}).String()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema + fieldsSchema + authorsSchema + targetsSchema + keysSchema + kindIndex + innerSchema + takenSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("store %s: %w", path, err)
	}
	for _, c := range []struct{ table, name, column string }{
		{"feedback", "failed", "TEXT NOT NULL DEFAULT ''"},
		{"runs", "cut", "INTEGER NOT NULL DEFAULT 0"},
	} {
		if err := addColumn(db, c.table, c.name, c.column); err != nil {
			db.Close()
			return nil, fmt.Errorf("store %s: %w", path, err)
		}
	}
	return &SQLite{db: db, Now: time.Now, Artifacts: Artifacts{Dir: filepath.Join(filepath.Dir(abs), "artifacts")}}, nil
}

// addColumn adds a column to a table of an earlier store that lacks it.
func addColumn(db *sql.DB, table, name, column string) error {
	has := func() (bool, error) {
		var n int
		err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, name).Scan(&n)
		return n > 0, err
	}
	if ok, err := has(); err != nil || ok {
		return err
	}
	_, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + name + ` ` + column)
	if err != nil {
		// Another process may have opened the store at the same time.
		if ok, _ := has(); ok {
			return nil
		}
	}
	return err
}

// Close closes the SQLite file.
func (s *SQLite) Close() error { return s.db.Close() }

func (s *SQLite) now() string {
	return s.Now().UTC().Format(time.RFC3339Nano)
}

func (s *SQLite) tx(fn func(tx *sql.Tx, now string) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx, s.now()); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// record appends one journal row. attrs and body are marshalled as JSON.
func record(tx *sql.Tx, now, runID, event, step string, attrs, body any) error {
	a, err := json.Marshal(attrs)
	if err != nil {
		return err
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO journal (run_id, time, event, step, attrs, body) VALUES (?, ?, ?, ?, ?, ?)`,
		runID, now, event, step, string(a), string(b))
	return err
}

type scanner interface{ Scan(dest ...any) error }

// readStoredTopology reads the topology that the runs table holds for a run.
// A kernel before the rename of slot to memory stored the declared memory
// under the key slots, so a topology with no key memory declares the memory
// of its key slots. With the key memory, slots is ignored. CreateRun writes
// the key memory only, so a run made from a topology read here is stored in
// the new form.
func readStoredTopology(data []byte) (Topology, error) {
	var t Topology
	if err := json.Unmarshal(data, &t); err != nil {
		return Topology{}, err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return Topology{}, err
	}
	if _, ok := keys["memory"]; ok {
		return t, nil
	}
	if slots, ok := keys["slots"]; ok {
		if err := json.Unmarshal(slots, &t.Memory); err != nil {
			return Topology{}, fmt.Errorf("slots: %w", err)
		}
	}
	return t, nil
}

func scanRun(row scanner) (Run, error) {
	var r Run
	var topology, input, visits string
	var hold sql.NullString
	err := row.Scan(&r.ID, &r.Workflow, &r.Module, &r.ModuleDigest, &topology, &input,
		&r.State, &r.Status, &visits, &r.Launches, &r.Cut, &r.Created, &r.Updated, &hold)
	if err != nil {
		return Run{}, err
	}
	if hold.Valid {
		var attrs struct {
			Grants []Grant  `json:"grants"`
			Hosts  []string `json:"hosts"`
		}
		if err := json.Unmarshal([]byte(hold.String), &attrs); err != nil {
			return Run{}, fmt.Errorf("run %s: %s: %w", r.ID, EventHold, err)
		}
		r.mayDo, r.mayReach = attrs.Grants, attrs.Hosts
	}
	if r.Topology, err = readStoredTopology([]byte(topology)); err != nil {
		return Run{}, fmt.Errorf("run %s: topology: %w", r.ID, err)
	}
	if err := json.Unmarshal([]byte(visits), &r.Visits); err != nil {
		return Run{}, fmt.Errorf("run %s: visits: %w", r.ID, err)
	}
	r.Input = json.RawMessage(input)
	return r, nil
}

func (s *SQLite) CreateRun(r Run) error {
	return s.tx(func(tx *sql.Tx, now string) error { return createRun(tx, now, r) })
}

// createRun is CreateRun in the transaction tx, which the start of an inner
// run shares with the outer run.
func createRun(tx *sql.Tx, now string, r Run) error {
	topology, err := json.Marshal(r.Topology)
	if err != nil {
		return err
	}
	visits, err := json.Marshal(r.Visits)
	if err != nil {
		return err
	}
	if r.Key != "" {
		if err := takeKey(tx, r.Key, r.ID); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`INSERT INTO runs (`+runColumns+`, created, updated) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.Workflow, r.Module, r.ModuleDigest, string(topology), string(r.Input),
		r.State, r.Status, string(visits), r.Launches, now, now)
	if err != nil {
		return err
	}
	for _, a := range r.TookIn {
		v := Revision{Artifact: r.ID + "/" + a.Name, Digest: a.Digest, MediaType: a.MediaType, Maker: MakerPerson, Why: a.Why}
		switch {
		case r.Parent != nil:
			v.Maker, v.Run, v.Step = MakerRun, r.Parent.Run, r.Parent.Step
		case r.Starter().Kind != ActorPerson:
			v.Maker = MakerProgram
		}
		number, err := insertRevision(tx, now, v, a.Facts)
		if err != nil {
			return err
		}
		if r.Starter() != LocalPerson {
			if err := insertAuthor(tx, v.Artifact, number, r.Starter()); err != nil {
				return err
			}
		}
	}
	body := map[string]any{"input": r.Input, "topology": r.Topology}
	if len(r.Memory) > 0 {
		body["memory"] = r.Memory
	}
	if len(r.Modules) > 0 {
		body["modules"] = r.Modules
	}
	attrs := map[string]any{"workflow": r.Workflow, "module": r.Module, "module_digest": r.ModuleDigest, "started_by": r.Starter()}
	if r.Snapshot != nil {
		attrs["snapshot"] = r.Snapshot
	}
	if r.Parent != nil {
		attrs["parent"] = r.Parent
	}
	if r.From != nil {
		attrs["goes_on_from"] = r.From
	}
	if off := r.Topology.GatesOff(); off != nil {
		attrs["gates_off"] = off
	}
	if err := record(tx, now, r.ID, EventRunStart, r.State, attrs, body); err != nil {
		return err
	}
	if err := insertTaken(tx, r.ID, r.taken); err != nil {
		return err
	}
	if err := insertChanges(tx, now, r); err != nil {
		return err
	}
	return tellRun(tx, now, r.ID)
}

// Requeue makes each running run ready again with a loom.retry entry, and
// ends each stopping run as abandoned as EndStopped does, all in one
// transaction.
func (s *SQLite) Requeue() error {
	return s.tx(func(tx *sql.Tx, now string) error {
		rows, err := tx.Query(`SELECT id, state, status, launches FROM runs WHERE status IN (?, ?) ORDER BY rowid`, Running, Stopping)
		if err != nil {
			return err
		}
		type open struct {
			id, state string
			status    Status
			launches  int
		}
		var found []open
		for rows.Next() {
			var o open
			if err := rows.Scan(&o.id, &o.state, &o.status, &o.launches); err != nil {
				rows.Close()
				return err
			}
			found = append(found, o)
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, o := range found {
			if o.status == Stopping {
				if err := endStopped(tx, now, o.id); err != nil {
					return err
				}
				continue
			}
			err := record(tx, now, o.id, EventRetry, o.state,
				map[string]any{"launch": o.launches},
				map[string]any{"reason": reasonCut})
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE runs SET status = ?, cut = cut + 1, updated = ? WHERE id = ?`, Ready, now, o.id); err != nil {
				return err
			}
			if err := tellRun(tx, now, o.id); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *SQLite) NextReady(skip ...string) (Run, bool, error) {
	query := `SELECT ` + runRead + ` FROM runs WHERE status = ?`
	args := []any{Ready}
	if len(skip) > 0 {
		query += ` AND id NOT IN (?` + strings.Repeat(`, ?`, len(skip)-1) + `)`
		for _, id := range skip {
			args = append(args, id)
		}
	}
	row := s.db.QueryRow(query+` ORDER BY rowid LIMIT 1`, args...)
	r, err := scanRun(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, false, nil
	}
	if err != nil {
		return Run{}, false, err
	}
	entries, err := s.Journal(r.ID)
	if err != nil {
		return Run{}, false, err
	}
	if r.Memory, err = ReadBoundMemory(entries); err != nil {
		return Run{}, false, fmt.Errorf("run %s: %w", r.ID, err)
	}
	if r.StartedBy, err = readStarter(entries); err != nil {
		return Run{}, false, fmt.Errorf("run %s: %w", r.ID, err)
	}
	r.From, r.own = ReadFrom(entries), entries
	if r.repeats, err = s.repeats(entries); err != nil {
		return Run{}, false, fmt.Errorf("run %s: %w", r.ID, err)
	}
	return r, true, nil
}

// Get returns one run.
func (s *SQLite) Get(id string) (Run, bool, error) {
	row := s.db.QueryRow(`SELECT `+runRead+` FROM runs WHERE id = ?`, id)
	r, err := scanRun(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, false, nil
	}
	return r, err == nil, err
}

// List returns every run, oldest first.
func (s *SQLite) List() ([]Run, error) {
	rows, err := s.db.Query(`SELECT ` + runRead + ` FROM runs ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// Journal returns a run's records in order.
func (s *SQLite) Journal(runID string) ([]Entry, error) {
	return s.JournalAfter(runID, 0)
}

// JournalAfter returns a run's records whose seq is greater than after, in
// order: the records written since a reader last read up to after. The
// viewer tails the journal of a live run with it.
func (s *SQLite) JournalAfter(runID string, after int64) ([]Entry, error) {
	return s.entries(`WHERE run_id = ? AND seq > ? ORDER BY seq`, runID, after)
}

// entries returns the records of the journal that where selects.
func (s *SQLite) entries(where string, args ...any) ([]Entry, error) {
	rows, err := s.db.Query(`SELECT seq, run_id, time, event, step, attrs, body FROM journal `+where, args...)
	if err != nil {
		return nil, err
	}
	return scanEntries(rows)
}

func scanEntries(rows *sql.Rows) ([]Entry, error) {
	defer rows.Close()
	var entries []Entry
	for rows.Next() {
		var e Entry
		var attrs, body string
		if err := rows.Scan(&e.Seq, &e.RunID, &e.Time, &e.Event, &e.Step, &attrs, &body); err != nil {
			return nil, err
		}
		e.Attrs, e.Body = json.RawMessage(attrs), json.RawMessage(body)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

type bundle struct {
	Run     string                     `json:"run"`
	Step    string                     `json:"step"`
	Input   json.RawMessage            `json:"input"`
	Outputs map[string]json.RawMessage `json:"outputs"`
	Answer  *bundleAnswer              `json:"answer,omitempty"`
	// Answers holds the last answer of each gate that the step takes, by gate,
	// and Files the files that it takes, by step and name. A step of a run
	// from before the takes gets neither.
	Answers map[string]*bundleAnswer         `json:"answers,omitempty"`
	Files   map[string]map[string]bundleFile `json:"files,omitempty"`
	Memory  map[string]bundleMemory          `json:"memory,omitempty"`
	Config  json.RawMessage                  `json:"config,omitempty"`
}

// bundleMemory is a bound memory in the bundle, with the content of its
// revision as it is stored. The kernel neither reads nor checks the content.
// A memory bound to a name with no revision holds the name only, with no
// revision, no digest and no content. One that is a file has its place in the
// folder that the step gets in place of the content.
type bundleMemory struct {
	BoundMemory
	Content *string `json:"content,omitempty"`
	Path    string  `json:"path,omitempty"`
}

type bundleAnswer struct {
	Step    string `json:"step"`
	Answer  string `json:"answer"`
	Comment string `json:"comment"`
	// Fields holds the fields of a form answer, and is left out when the
	// answer has none.
	Fields map[string]json.RawMessage `json:"fields,omitempty"`
}

// Bundle holds what the takes of the current step name, and the step's opaque
// config object when the manifest declares one (takeInto). The kernel builds
// it without knowing the workflow or inspecting config keys (principle 7). The
// bound memory comes from the run start record, so every step reads the
// revision of the run's start (principle 6).
//
// A step with no takes is one of a run that was stored before steps declared
// them. It gets the run's input, the last output of each step that ended as
// done, the last answer at a gate, and the content of each bound memory.
func (s *SQLite) Bundle(r Run) ([]byte, error) {
	entries, err := s.History(r.ID)
	if err != nil {
		return nil, err
	}
	b := bundle{Run: r.ID, Step: r.State, Input: r.Input, Outputs: map[string]json.RawMessage{}}
	step, _ := r.Topology.Step(r.State)
	if cfg := bytes.TrimSpace(step.Config); len(cfg) > 0 && !bytes.Equal(cfg, []byte("null")) {
		b.Config = step.Config
	}
	if step.Kind == KindWorkflow {
		step.Takes = step.sources()
	}
	if step.Takes != nil {
		if err := s.takeInto(&b, r, step, entries); err != nil {
			return nil, err
		}
		return json.Marshal(b)
	}
	bound, err := ReadBoundMemory(entries)
	if err != nil {
		return nil, err
	}
	for name, m := range bound {
		if b.Memory == nil {
			b.Memory = map[string]bundleMemory{}
		}
		if b.Memory[name], err = s.readMemory(r.ID, name, m, MemoryDecl{}); err != nil {
			return nil, err
		}
	}
	for _, e := range entries {
		switch e.Event {
		case EventStepEnd:
			outcome, err := outcomeOf(e)
			if err != nil {
				return nil, err
			}
			if outcome != Done {
				continue
			}
			var body struct {
				Output json.RawMessage `json:"output"`
			}
			if err := json.Unmarshal(e.Body, &body); err != nil {
				return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
			}
			b.Outputs[e.Step] = body.Output
		case EventGateAnswer:
			if b.Answer, err = readAnswer(e); err != nil {
				return nil, err
			}
		}
	}
	return json.Marshal(b)
}

func (s *SQLite) Begin(r Run, bundle []byte) error {
	made, err := s.madeFrom(r, bundle)
	if err != nil {
		return err
	}
	return s.tx(func(tx *sql.Tx, now string) error { return begin(tx, now, r, bundle, made, Running) })
}

// begin is Begin in the transaction tx, for a run whose status becomes to.
func begin(tx *sql.Tx, now string, r Run, bundle []byte, made MadeFrom, to Status) error {
	digest, err := made.Digest()
	if err != nil {
		return err
	}
	res, err := tx.Exec(`UPDATE runs SET status = ?, launches = launches + 1, updated = ? WHERE id = ? AND status = ?`,
		to, now, r.ID, Ready)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		status, err := statusOf(tx, r.ID)
		if err != nil {
			return err
		}
		switch {
		case status.Final():
			return fmt.Errorf("run %s: %w: %w as %s", r.ID, ErrNotReady, ErrRunEnded, status)
		case status == Stopping:
			return fmt.Errorf("run %s: %w: %w", r.ID, ErrNotReady, ErrRunStopping)
		}
		return fmt.Errorf("run %s: %w", r.ID, ErrNotReady)
	}
	launch, err := launches(tx, r.ID)
	if err != nil {
		return err
	}
	attrs := map[string]any{"launch": launch, "made_from": made}
	if digest != "" {
		attrs["digest"] = digest
	}
	if err := record(tx, now, r.ID, EventStepStart, r.State, attrs, json.RawMessage(bundle)); err != nil {
		return err
	}
	return tellRun(tx, now, r.ID)
}

func (s *SQLite) Retry(r Run, reason string) error {
	return s.retry(r, reason, 0)
}

// reasonCut is why a launch that a stop of the kernel cut is done again.
const reasonCut = "the kernel stopped during this launch"

func (s *SQLite) CutLaunch(r Run) error {
	return s.retry(r, reasonCut, 1)
}

// retry makes a running run ready again, and adds cut to its cut launches.
func (s *SQLite) retry(r Run, reason string, cut int) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		launch, err := launches(tx, r.ID)
		if err != nil {
			return err
		}
		res, err := tx.Exec(`UPDATE runs SET status = ?, cut = cut + ?, updated = ? WHERE id = ? AND status = ?`,
			Ready, cut, now, r.ID, Running)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			status, err := statusOf(tx, r.ID)
			if err != nil {
				return err
			}
			if refused := closedTo(r.ID, status); refused != nil {
				return refused
			}
			return fmt.Errorf("run %s: retry: the run is not running", r.ID)
		}
		if err := record(tx, now, r.ID, EventRetry, r.State,
			map[string]any{"launch": launch}, map[string]any{"reason": reason}); err != nil {
			return err
		}
		return tellRun(tx, now, r.ID)
	})
}

func (s *SQLite) Finish(r Run, rec Record, state string, status Status, visits map[string]int) error {
	v, err := json.Marshal(visits)
	if err != nil {
		return err
	}
	return s.tx(func(tx *sql.Tx, now string) error {
		attrs := map[string]any{"outcome": rec.Outcome, "tool_calls": rec.ToolCalls}
		if rec.Error != "" {
			attrs["error"] = rec.Error
		}
		refs, err := addRevisions(tx, now, r, rec.Artifacts)
		if err != nil {
			return err
		}
		body := map[string]any{"output": rec.Output, "conversations": rec.Conversations, "artifacts": refs}
		if err := record(tx, now, r.ID, EventStepEnd, r.State, attrs, body); err != nil {
			return err
		}
		return move(tx, now, r.ID, state, status, string(v), Running, Ready, Inside)
	})
}

// addRevisions adds one revision for each artifact of a step, in the
// transaction of the step's end record, with the facts that the step set: of the run's own artifact
// <run>/<name>, or, for an artifact that names a memory in its field memory,
// of the project artifact that the run bound to that memory (assumption A16
// of add-project-artifacts). It returns the refs with their revision
// numbers, for the end record. The kernel checks the memory before
// (CheckMemoryWrites), so a memory that the run did not bind is an error here.
func addRevisions(tx *sql.Tx, now string, r Run, arts []ArtifactRef) ([]ArtifactRef, error) {
	refs := make([]ArtifactRef, 0, len(arts))
	for _, a := range arts {
		name := r.ID + "/" + a.Name
		if a.Memory != "" {
			m, ok := r.Memory[a.Memory]
			if !ok {
				return nil, fmt.Errorf("run %s: artifact %s names the memory %s, which the run did not bind", r.ID, a.Name, a.Memory)
			}
			name = m.Artifact
		}
		v := Revision{Artifact: name, Digest: a.Digest, MediaType: a.MediaType, Maker: MakerRun, Run: r.ID, Step: r.State, Why: a.Why}
		facts := a.Facts
		if a.Kind != "" {
			facts = maps.Clone(facts)
			if facts == nil {
				facts = map[string]string{}
			}
			facts[factKind] = a.Kind
		}
		var err error
		if a.Revision, err = insertRevision(tx, now, v, facts); err != nil {
			return nil, err
		}
		if err := insertFields(tx, name, a.Revision, a.Fields); err != nil {
			return nil, err
		}
		if err := insertAuthor(tx, name, a.Revision, nextLaunch(r).Actor); err != nil {
			return nil, err
		}
		refs = append(refs, a)
	}
	return refs, nil
}

// insertRevision writes the next revision of the artifact of v, with the
// time now, and the rows of its facts. It takes the artifact, the digest, the
// media type, the maker, the run, the step and the why of v, and returns the
// number of the revision. A name with no revision gets revision 1.
func insertRevision(tx *sql.Tx, now string, v Revision, facts map[string]string) (int, error) {
	var last int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(number), 0) FROM revisions WHERE artifact = ?`, v.Artifact).Scan(&last); err != nil {
		return 0, err
	}
	number := last + 1
	_, err := tx.Exec(`INSERT INTO revisions (artifact, number, digest, media_type, maker, run, step, why, time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.Artifact, number, v.Digest, v.MediaType, v.Maker, v.Run, v.Step, v.Why, now)
	if err != nil {
		return 0, err
	}
	for _, name := range slices.Sorted(maps.Keys(facts)) {
		if _, err := tx.Exec(`INSERT INTO facts (artifact, number, name, value) VALUES (?, ?, ?, ?)`,
			v.Artifact, number, name, facts[name]); err != nil {
			return 0, err
		}
	}
	return number, tell(tx, now, NewsRevision, v.Step, RevisionNews{Address(v.Artifact), number, facts[factKind], v.MediaType})
}

// Revisions returns the revisions of one artifact, oldest first. An artifact
// with no revision returns none.
func (s *SQLite) Revisions(artifact string) ([]Revision, error) {
	return revisions(s.db, artifact)
}

// revisions reads the revisions of one artifact, oldest first, from the
// store or inside a transaction.
func revisions(q interface {
	Query(query string, args ...any) (*sql.Rows, error)
}, artifact string) ([]Revision, error) {
	rows, err := q.Query(`SELECT artifact, number, digest, media_type, maker, run, step, why, time
		FROM revisions WHERE artifact = ? ORDER BY number`, artifact)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var revs []Revision
	for rows.Next() {
		var v Revision
		err := rows.Scan(&v.Artifact, &v.Number, &v.Digest, &v.MediaType, &v.Maker, &v.Run, &v.Step, &v.Why, &v.Time)
		if err != nil {
			return nil, err
		}
		revs = append(revs, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range revs {
		if err := readRevisionFacts(q, &revs[i]); err != nil {
			return nil, err
		}
	}
	return revs, nil
}

// setFact puts one row of the table facts into the revision.
func (v *Revision) setFact(name, value string) {
	switch name {
	case factStorageKind:
		v.StorageKind = value
	case factPlace:
		v.Place = value
	case factSource:
		v.Source = value
	case factKind:
		v.Kind = value
	default:
		if v.Facts == nil {
			v.Facts = map[string]string{}
		}
		v.Facts[name] = value
	}
}

// readRevisionFacts reads the rows of the table facts of one revision into it: the
// storage kind, the place and the source into their fields, and the facts
// that a step or a person set into Facts, which stays nil when there is none.
// A revision with no row for a storage kind is a file.
func readRevisionFacts(q interface {
	Query(query string, args ...any) (*sql.Rows, error)
}, v *Revision) error {
	rows, err := q.Query(`SELECT name, value FROM facts WHERE artifact = ? AND number = ?`, v.Artifact, v.Number)
	if err != nil {
		return err
	}
	defer rows.Close()
	v.StorageKind = StorageFile
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			return err
		}
		v.setFact(name, value)
	}
	return rows.Err()
}

// TookIn returns the revisions of what a run took in at its start as
// artifacts of its own, in the order question, prompt, snapshot, with their
// facts. It holds no memory, which the run start record names. Only a
// revision that a person or an outer run made counts, because a run from before the names
// belonged to Loom may hold an artifact of a step under one of them. A run
// from before the question was an artifact gets none.
func (s *SQLite) TookIn(runID string) ([]Revision, error) {
	var took []Revision
	for _, name := range namesOfARunStart {
		revs, err := s.Revisions(runID + "/" + name)
		if err != nil {
			return nil, err
		}
		for _, v := range revs {
			if v.Maker == MakerPerson || v.Run != runID {
				took = append(took, v)
			}
		}
	}
	return took, nil
}

// RunRevisions returns each revision that a step of the run wrote, in the
// order of the writes, with its facts. It holds the run's own artifacts and
// the revisions of project artifacts that the run wrote, and no revision that
// a person or another run wrote. A run that wrote nothing gets none.
func (s *SQLite) RunRevisions(runID string) ([]Revision, error) {
	rows, err := s.db.Query(`SELECT artifact, number, digest, media_type, maker, run, step, why, time
		FROM revisions WHERE run = ? ORDER BY seq`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var revs []Revision
	for rows.Next() {
		var v Revision
		err := rows.Scan(&v.Artifact, &v.Number, &v.Digest, &v.MediaType, &v.Maker, &v.Run, &v.Step, &v.Why, &v.Time)
		if err != nil {
			return nil, err
		}
		revs = append(revs, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range revs {
		if err := readRevisionFacts(s.db, &revs[i]); err != nil {
			return nil, err
		}
	}
	return revs, nil
}

// ProjectArtifacts returns the newest revision of each project artifact, by
// name, with its facts. A run's own artifact, <run>/<name>, is left out.
func (s *SQLite) ProjectArtifacts() ([]Revision, error) {
	rows, err := s.db.Query(`SELECT r.artifact, r.number, r.digest, r.media_type, r.maker, r.run, r.step, r.why, r.time
		FROM revisions r
		JOIN (SELECT artifact, MAX(number) AS number FROM revisions
			WHERE instr(artifact, '/') = 0 GROUP BY artifact) n
		ON r.artifact = n.artifact AND r.number = n.number
		ORDER BY r.artifact`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var revs []Revision
	for rows.Next() {
		var v Revision
		err := rows.Scan(&v.Artifact, &v.Number, &v.Digest, &v.MediaType, &v.Maker, &v.Run, &v.Step, &v.Why, &v.Time)
		if err != nil {
			return nil, err
		}
		revs = append(revs, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range revs {
		if err := readRevisionFacts(s.db, &revs[i]); err != nil {
			return nil, err
		}
	}
	return revs, nil
}

// Abandon ends an open run for good at a person's request. A ready, waiting
// or inside run ends as abandoned at its state: its row and its loom.run.end
// entry, which names who asked (ByCLI or ByViewer) and the reason when there
// is one, are written in one transaction, and it returns Abandoned. A
// running run gets a stop request: its row becomes stopping and a
// loom.stop_request.start entry, with who asked and the reason, is written
// in one transaction, and it returns Stopping; loom serve ends the run
// (ADR 0028). The state, the visits and the launches of the row stay as
// they are. An unknown run is an error that wraps ErrRunNotFound, an ended
// run one that wraps ErrRunEnded, and a stopping run one that wraps
// ErrRunStopping. A refusal writes nothing.
func (s *SQLite) Abandon(run, by, reason string) (Status, error) {
	var to Status
	err := s.tx(func(tx *sql.Tx, now string) error {
		var err error
		to, err = abandonRun(tx, now, run, by, reason)
		return err
	})
	return to, err
}

// abandonRun is Abandon in the transaction tx. It ends the inner runs of a
// run that ends.
func abandonRun(tx *sql.Tx, now, run, by, reason string) (Status, error) {
	var state string
	var status Status
	err := tx.QueryRow(`SELECT state, status FROM runs WHERE id = ?`, run).Scan(&state, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("run %s: %w", run, ErrRunNotFound)
	}
	if err != nil {
		return "", err
	}
	if err := closedTo(run, status); err != nil {
		return "", err
	}
	if status == Waiting {
		r, err := scanRun(tx.QueryRow(`SELECT `+runRead+` FROM runs WHERE id = ?`, run))
		if err != nil {
			return "", err
		}
		if err := tellGate(tx, now, r, GateClosed); err != nil {
			return "", err
		}
	}
	var to Status
	event := EventRunEnd
	attrs := map[string]any{"by": by}
	switch status {
	case Ready, Waiting, Inside:
		to = Abandoned
		attrs["status"] = Abandoned
	case Running:
		to = Stopping
		event = EventStopRequestStart
	default:
		return "", fmt.Errorf("run %s: is %s, and only a ready, waiting, inside or running run can be abandoned", run, status)
	}
	if reason != "" {
		attrs["reason"] = reason
	}
	res, err := tx.Exec(`UPDATE runs SET status = ?, updated = ? WHERE id = ? AND status = ?`,
		to, now, run, status)
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", fmt.Errorf("run %s: its status changed under the abandon", run)
	}
	if err := record(tx, now, run, event, state, attrs, map[string]any{}); err != nil {
		return "", err
	}
	if err := tellRun(tx, now, run); err != nil {
		return "", err
	}
	if status == Inside {
		err = abandonInner(tx, now, run, by, reason)
	}
	return to, err
}

// EndStopped ends a stopping run as abandoned at its state: its row and its
// loom.run.end entry are written in one transaction. The entry names who
// asked and the reason, copied from the run's newest loom.stop_request.start
// (the reason is left out when the request had none). The state, the visits
// and the launches of the row stay as they are. An unknown run is an error
// that wraps ErrRunNotFound, an ended run one that wraps ErrRunEnded, and an
// open run that is not stopping one that names its status. A refusal writes
// nothing.
func (s *SQLite) EndStopped(run string) error {
	return s.tx(func(tx *sql.Tx, now string) error {
		return endStopped(tx, now, run)
	})
}

// endStopped is EndStopped in the transaction tx, which Requeue shares.
func endStopped(tx *sql.Tx, now, run string) error {
	var state string
	var status Status
	err := tx.QueryRow(`SELECT state, status FROM runs WHERE id = ?`, run).Scan(&state, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("run %s: %w", run, ErrRunNotFound)
	}
	if err != nil {
		return err
	}
	if status.Final() {
		return ended(run, status)
	}
	if status != Stopping {
		return fmt.Errorf("run %s: is %s, and only a stopping run is ended as stopped", run, status)
	}
	attrs := map[string]any{"status": Abandoned}
	var raw string
	err = tx.QueryRow(`SELECT attrs FROM journal WHERE run_id = ? AND event = ? ORDER BY seq DESC LIMIT 1`,
		run, EventStopRequestStart).Scan(&raw)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// A stopping run always has its stop request, written with the
		// status. A journal that lacks it gives no one who asked, and the
		// run still ends.
	case err != nil:
		return err
	default:
		var request struct {
			By     string `json:"by"`
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal([]byte(raw), &request); err != nil {
			return fmt.Errorf("run %s: the stop request: %w", run, err)
		}
		if request.By != "" {
			attrs["by"] = request.By
		}
		if request.Reason != "" {
			attrs["reason"] = request.Reason
		}
	}
	res, err := tx.Exec(`UPDATE runs SET status = ?, updated = ? WHERE id = ? AND status = ?`,
		Abandoned, now, run, Stopping)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return fmt.Errorf("run %s: its status changed under the end of its stop", run)
	}
	if err := record(tx, now, run, EventRunEnd, state, attrs, map[string]any{}); err != nil {
		return err
	}
	return tellRun(tx, now, run)
}

// statusOf returns the status of a run, and "" for a run that the store
// does not hold. A guarded write reads it when its guard fails.
func statusOf(tx *sql.Tx, runID string) (Status, error) {
	var status Status
	err := tx.QueryRow(`SELECT status FROM runs WHERE id = ?`, runID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return status, err
}

// closedTo is the error of a write that finds the run ended or stopping: one
// that wraps ErrRunEnded for a run that has ended, and one that wraps
// ErrRunStopping for a stopping run. It is nil for any other status. A
// guarded write uses it when its guard fails, to tell a run that a person
// ended or stopped under it from any other change.
func closedTo(runID string, status Status) error {
	switch {
	case status.Final():
		return ended(runID, status)
	case status == Stopping:
		return fmt.Errorf("run %s: %w", runID, ErrRunStopping)
	}
	return nil
}

// ended is the error of a write that finds the run ended: it wraps
// ErrRunEnded and names the status the run ended as.
func ended(runID string, status Status) error {
	return fmt.Errorf("run %s: %w as %s", runID, ErrRunEnded, status)
}

// move sets a run's new state in the transaction that holds the record of why.
// A run that has ended also gets its end record.
func move(tx *sql.Tx, now, runID, state string, status Status, visits string, from ...Status) error {
	q := `UPDATE runs SET state = ?, status = ?, visits = ?, launches = 0, cut = 0, updated = ? WHERE id = ? AND status IN (`
	args := []any{state, status, visits, now, runID}
	for i, f := range from {
		if i > 0 {
			q += ", "
		}
		q += "?"
		args = append(args, f)
	}
	res, err := tx.Exec(q+`)`, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		was, err := statusOf(tx, runID)
		if err != nil {
			return err
		}
		if refused := closedTo(runID, was); refused != nil {
			return refused
		}
		return fmt.Errorf("run %s: its status changed under the kernel", runID)
	}
	if status.Final() {
		if err := record(tx, now, runID, EventRunEnd, state, map[string]any{"status": status}, map[string]any{}); err != nil {
			return err
		}
	}
	return tellRun(tx, now, runID)
}

func launches(tx *sql.Tx, runID string) (int, error) {
	var n int
	err := tx.QueryRow(`SELECT launches FROM runs WHERE id = ?`, runID).Scan(&n)
	return n, err
}
