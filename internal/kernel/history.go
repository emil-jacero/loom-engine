package kernel

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// EventChange records one thing that a person changed when a run went on from
// a step of an earlier one (Change). It comes right after the start record.
const EventChange = "loom.change"

// takenSchema is the table of what a run takes over from earlier runs. Each
// row points at an entry in the journal of the run that did the visit: the end
// of a step or the answer at a gate. counts holds how often each step had been
// entered when that visit began, with the visit itself. A change that an
// earlier run made before it went on is taken over too, with visit 0.
const takenSchema = `
CREATE TABLE IF NOT EXISTS taken_visits (
	run      TEXT NOT NULL,
	seq      INTEGER NOT NULL,
	from_run TEXT NOT NULL,
	step     TEXT NOT NULL,
	visit    INTEGER NOT NULL,
	counts   TEXT NOT NULL,
	PRIMARY KEY (run, seq)
);
`

// takenRow is one row of the table taken_visits.
type takenRow struct {
	seq     int64
	fromRun string
	step    string
	visit   int
	counts  map[string]int
}

// Visit is one visit of a step or a gate, as a run has it: its own, or one
// that it took over.
type Visit struct {
	Step   string
	Number int
	// Run is the run that did the visit.
	Run string
	// End is the number of the entry that ended the visit, in the journal of
	// Run, and 0 for the visit that the run is in or in which it ended.
	End int64
	// Result is the outcome of a step or the answer at a gate.
	Result string
	// counts holds how often each step had been entered when the visit began.
	counts map[string]int
}

// takenRows returns the rows for the visits that a run which goes on from the
// visit at takes over, and for the changes that were made before that visit.
func takenRows(visits []Visit, at Visit, history []Entry) []takenRow {
	var rows []takenRow
	for _, v := range visits {
		if v.End != 0 {
			rows = append(rows, takenRow{v.End, v.Run, v.Step, v.Number, v.counts})
		}
	}
	for _, e := range history {
		if e.Event == EventChange && e.Step != "" && (at.End == 0 || e.Seq < at.End) {
			rows = append(rows, takenRow{seq: e.Seq, fromRun: e.RunID, step: e.Step})
		}
	}
	return rows
}

func insertTaken(tx *sql.Tx, run string, rows []takenRow) error {
	for _, r := range rows {
		counts, err := json.Marshal(r.counts)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO taken_visits (run, seq, from_run, step, visit, counts) VALUES (?, ?, ?, ?, ?, ?)`,
			run, r.seq, r.fromRun, r.step, r.visit, string(counts))
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLite) takenOf(run string) ([]takenRow, error) {
	rows, err := s.db.Query(`SELECT seq, from_run, step, visit, counts FROM taken_visits WHERE run = ? ORDER BY seq`, run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []takenRow
	for rows.Next() {
		var r takenRow
		var counts string
		if err := rows.Scan(&r.seq, &r.fromRun, &r.step, &r.visit, &counts); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(counts), &r.counts); err != nil {
			return nil, fmt.Errorf("run %s: the visit of %s that it took over: %w", run, r.step, err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// History returns what happened to a run as its steps see it: for a run that
// goes on from an earlier one, the ends of the visits that it took over, with
// what a person changed in them, and then its own journal. For any other run
// it is the journal. An entry keeps the id of the run that wrote it.
func (s *SQLite) History(run string) ([]Entry, error) {
	own, err := s.Journal(run)
	if err != nil {
		return nil, err
	}
	taken, err := s.entries(`WHERE seq IN (SELECT seq FROM taken_visits WHERE run = ?) ORDER BY seq`, run)
	if err != nil {
		return nil, err
	}
	all := append(taken, own...)
	for i, e := range all {
		if e.Event != EventChange {
			continue
		}
		if err := applyChange(all[:i], e); err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
	}
	return all, nil
}

// applyChange puts a changed thing or answer in place of the last one. A step
// takes a thing from the last visit that ended as done, and a gate shows that
// of the last visit however it ended, so both get the changed thing. An input
// and a memory need nothing here: the new run holds them itself.
func applyChange(before []Entry, change Entry) error {
	var c Change
	if err := json.Unmarshal(change.Body, &c); err != nil {
		return err
	}
	kind, id, _ := c.source()
	if kind != "step" && kind != "answer" {
		return nil
	}
	found := false
	for i, e := range slices.Backward(before) {
		if e.Step != id {
			continue
		}
		switch {
		case kind == "step" && e.Event == EventStepEnd && c.Thing != nil:
			outcome, err := outcomeOf(e)
			if err != nil {
				return err
			}
			if _, ok := thingOf(e, c.Thing.Name); !ok {
				continue
			}
			body, err := withThing(e.Body, c)
			if err != nil {
				return err
			}
			before[i].Body, found = body, true
			if outcome == Done {
				return nil
			}
		case kind == "answer" && e.Event == EventGateAnswer:
			var err error
			if c.Fields != nil {
				if before[i].Attrs, err = withMember(e.Attrs, "fields", c.Fields); err != nil {
					return err
				}
			}
			if c.Comment != nil {
				if before[i].Body, err = withMember(e.Body, "comment", *c.Comment); err != nil {
					return err
				}
			}
			// The person says it now, and no longer when they answered.
			before[i].Time = change.Time
			return nil
		}
	}
	if found {
		return nil
	}
	return fmt.Errorf("no entry holds %s, which it changes", c.What)
}

// withThing returns the body of a step end with a changed thing in place of
// the one with its name, and in the output too when it is data.
func withThing(raw json.RawMessage, c Change) (json.RawMessage, error) {
	var body struct {
		Output    json.RawMessage   `json:"output"`
		Artifacts []json.RawMessage `json:"artifacts"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	for i, a := range body.Artifacts {
		var ref ArtifactRef
		if err := json.Unmarshal(a, &ref); err != nil {
			return nil, err
		}
		if ref.Name != c.Thing.Name {
			continue
		}
		thing, err := json.Marshal(c.Thing)
		if err != nil {
			return nil, err
		}
		body.Artifacts[i] = thing
	}
	raw, err := withMember(raw, "artifacts", body.Artifacts)
	if err != nil || !c.Thing.Data {
		return raw, err
	}
	output, err := withMember(body.Output, c.Thing.Name, c.Data)
	if err != nil {
		return nil, err
	}
	return withMember(raw, "output", output)
}

// withMember returns a JSON object with one member set.
func withMember(object json.RawMessage, name string, value any) (json.RawMessage, error) {
	all := map[string]json.RawMessage{}
	if err := json.Unmarshal(object, &all); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	all[name] = raw
	return json.Marshal(all)
}

// Visits returns the visits of a run in their order: those that it took over,
// and then its own. The last one has no end when the run is in it or ended in
// it.
func (s *SQLite) Visits(run string) ([]Visit, error) {
	r, ok, err := s.Get(run)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("run %s: %w", run, ErrRunNotFound)
	}
	history, err := s.History(run)
	if err != nil {
		return nil, err
	}
	rows, err := s.takenOf(run)
	if err != nil {
		return nil, err
	}
	bySeq := map[int64]takenRow{}
	for _, row := range rows {
		bySeq[row.seq] = row
	}
	var visits []Visit
	var at Visit // the visit that the run is in after the entry
	status := Ready
	for _, e := range history {
		if row, ok := bySeq[e.Seq]; ok {
			if row.visit > 0 {
				visits = append(visits, Visit{row.step, row.visit, row.fromRun, row.seq, resultOf(e), row.counts})
			}
			continue
		}
		var counts map[string]int
		state := e.Step
		switch e.Event {
		case EventRunStart:
			state, status, counts = StartOf(r.Topology, e)
		case EventStepEnd, EventGateAnswer:
			at.End, at.Result = e.Seq, resultOf(e)
			visits = append(visits, at)
			state, status, counts = Next(r.Topology, e.Step, at.counts, at.Result)
		default:
			continue
		}
		at = Visit{Step: state, Number: counts[state], Run: run, counts: counts}
	}
	if !status.Final() {
		visits = append(visits, at)
	}
	return visits, nil
}

// resultOf returns the outcome of a step end, or the answer at a gate.
func resultOf(e Entry) string {
	var attrs struct {
		Outcome string `json:"outcome"`
		Answer  string `json:"answer"`
	}
	json.Unmarshal(e.Attrs, &attrs) //nolint:errcheck // no result takes no way on, as in the kernel
	if e.Event == EventGateAnswer {
		return attrs.Answer
	}
	return attrs.Outcome
}

// ReadFrom returns from where the run of the entries went on, or nil for a run
// that started at its first step.
func ReadFrom(entries []Entry) *From {
	var attrs struct {
		From *From `json:"goes_on_from"`
	}
	if e, ok := lastEntry(entries, func(e Entry) bool { return e.Event == EventRunStart }); ok {
		json.Unmarshal(e.Attrs, &attrs) //nolint:errcheck // a start entry that does not read names no run
	}
	return attrs.From
}

// TakenThing is one thing that a run took over from an earlier one, or that a
// person put in its place, with the step that gave it.
type TakenThing struct {
	ArtifactAt
	Step      string
	MediaType string
}

// TakenThings returns the newest of each thing that the steps before the start
// of a run gave, for a run that goes on from an earlier one.
func (s *SQLite) TakenThings(run string) ([]TakenThing, error) {
	history, err := s.History(run)
	if err != nil {
		return nil, err
	}
	bound, err := s.boundIn(history)
	if err != nil {
		return nil, err
	}
	var things []TakenThing
	at := map[string]int{}
	for _, e := range history {
		if e.Event != EventStepEnd || e.RunID == run {
			continue
		}
		var body struct {
			Artifacts []ArtifactRef `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		for _, a := range body.Artifacts {
			if a.Revision == 0 {
				continue
			}
			thing := TakenThing{ArtifactAt{cmp.Or(a.Run, e.RunID) + "/" + a.Name, a.Revision}, e.Step, a.MediaType}
			if a.Memory != "" {
				thing.Artifact = bound[e.RunID][a.Memory].Artifact
			}
			key := e.Step + "/" + a.Name
			if i, ok := at[key]; ok {
				things[i] = thing // a later visit gave it again
				continue
			}
			at[key] = len(things)
			things = append(things, thing)
		}
	}
	return things, nil
}

// deliveredLater reports whether a run that is delivered took over the visit
// that wrote the revision of a project artifact, so that it counts as if the
// run that wrote it had ended as the later one did. The revision has to be the
// last thing that its step gave in that run, with nothing of that step changed,
// and the run has to be bound to that artifact. Else nobody said yes to it.
func (s *SQLite) deliveredLater(v Revision) (bool, error) {
	rows, err := s.db.Query(`SELECT DISTINCT t.run FROM taken_visits t JOIN runs r ON r.id = t.run
		WHERE t.from_run = ? AND t.step = ? AND r.status = ?`, v.Run, v.Step, Delivered)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var later []string
	for rows.Next() {
		var run string
		if err := rows.Scan(&run); err != nil {
			return false, err
		}
		later = append(later, run)
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	rows.Close()
	for _, run := range later {
		if ok, err := s.deliveredAsItWas(run, v); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

func (s *SQLite) deliveredAsItWas(run string, v Revision) (bool, error) {
	history, err := s.History(run)
	if err != nil {
		return false, err
	}
	bound, err := s.boundIn(history)
	if err != nil {
		return false, err
	}
	if !slices.ContainsFunc(slices.Collect(maps.Values(bound[run])), func(m BoundMemory) bool { return m.Artifact == v.Artifact }) {
		return false, nil
	}
	var wrote []ArtifactAt // through a memory, in the last visit of the step
	for _, e := range history {
		switch {
		case e.Step != v.Step:
		case e.Event == EventChange:
			var c Change
			if err := json.Unmarshal(e.Body, &c); err != nil {
				return false, fmt.Errorf("journal %d: %w", e.Seq, err)
			}
			if kind, _, _ := c.source(); kind == "step" {
				wrote = nil
			}
		case e.Event == EventStepEnd:
			if wrote, err = writtenIn(e, bound[e.RunID]); err != nil {
				return false, err
			}
		}
	}
	return slices.Contains(wrote, ArtifactAt{v.Artifact, v.Number}), nil
}

// writtenIn returns the revisions of project artifacts that a step end wrote
// through the memory of its run.
func writtenIn(end Entry, bound map[string]BoundMemory) ([]ArtifactAt, error) {
	var body struct {
		Artifacts []ArtifactRef `json:"artifacts"`
	}
	if err := json.Unmarshal(end.Body, &body); err != nil {
		return nil, fmt.Errorf("journal %d: %w", end.Seq, err)
	}
	var wrote []ArtifactAt
	for _, a := range body.Artifacts {
		if a.Memory != "" && a.Revision != 0 {
			wrote = append(wrote, ArtifactAt{bound[a.Memory].Artifact, a.Revision})
		}
	}
	return wrote, nil
}

// StartOf returns where a run stands after its start record: at the entry of
// its workflow, or at the step from which it goes on.
func StartOf(t Topology, start Entry) (string, Status, map[string]int) {
	from := ReadFrom([]Entry{start})
	if from == nil {
		return Next(t, "", nil, "")
	}
	step, _ := t.Step(from.Step)
	return from.Step, entryStatus(step), maps.Clone(from.Visits)
}

// ReadChanges returns what was changed when the run of the entries went on
// from an earlier one.
func ReadChanges(run string, entries []Entry) ([]Change, error) {
	var changes []Change
	for _, e := range entries {
		if e.Event != EventChange || e.RunID != run {
			continue
		}
		var c Change
		if err := json.Unmarshal(e.Body, &c); err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// madeOf returns what the last launch of a visit was made from, and false for
// a visit with no launch or from before a visit recorded it.
func (s *SQLite) madeOf(v Visit) (MadeFrom, bool, error) {
	entries, err := s.Journal(v.Run)
	if err != nil {
		return MadeFrom{}, false, err
	}
	e, ok := lastEntry(entries, func(e Entry) bool {
		return e.Event == EventStepStart && e.Step == v.Step && (v.End == 0 || e.Seq < v.End)
	})
	if !ok {
		return MadeFrom{}, false, nil
	}
	var attrs struct {
		Made *MadeFrom `json:"made_from"`
	}
	if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
		return MadeFrom{}, false, fmt.Errorf("journal %d: %w", e.Seq, err)
	}
	if attrs.Made == nil {
		return MadeFrom{}, false, nil
	}
	return *attrs.Made, true, nil
}
