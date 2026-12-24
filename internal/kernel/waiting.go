package kernel

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

// WaitingGate is a gate at which a run waits, as a list over all runs shows
// it. Title and Text are what the manifest says, and else a sentence that
// names the workflow and the step, and the question of the run.
type WaitingGate struct {
	Run      string
	Workflow string
	Step     Step
	Title    string
	Text     string
	// About holds the revisions that a review shows, in the order of its
	// shows. It is empty for a gate that shows nothing.
	About []ArtifactAt
	// Opened is when the run began to wait.
	Opened string
}

// WaitingGates returns the gates that wait for an answer, over all runs, the
// one that has waited longest first.
func (s *SQLite) WaitingGates() ([]WaitingGate, error) {
	rows, err := s.db.Query(`SELECT `+runRead+` FROM runs WHERE status = ? ORDER BY updated, rowid`, Waiting)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	gates := make([]WaitingGate, 0, len(runs))
	for _, r := range runs {
		step, _ := r.Topology.Step(r.State)
		g := WaitingGate{Run: r.ID, Workflow: r.Workflow, Step: step, Title: step.Title, Text: step.Text, Opened: r.Updated}
		if g.Title == "" {
			g.Title = r.Workflow + " waits at " + step.ID
		}
		if g.Text == "" {
			var input struct {
				Question string `json:"question"`
			}
			// An input with no question leaves the text empty.
			json.Unmarshal(r.Input, &input) //nolint:errcheck
			g.Text = input.Question
		}
		if shows := step.GateShows(); len(shows) > 0 {
			entries, err := s.History(r.ID)
			if err != nil {
				return nil, err
			}
			bound, err := s.boundIn(entries)
			if err != nil {
				return nil, err
			}
			if g.About, err = shownRevisions(shows, entries, bound); err != nil {
				return nil, fmt.Errorf("run %s: %w", r.ID, err)
			}
		}
		gates = append(gates, g)
	}
	return gates, nil
}

// shownRevisions returns the newest revision that the run delivered of each
// name: of its own artifact, or of the project artifact that it wrote through
// a memory. A name that no step delivered is left out. What a run took over
// from an earlier one is an artifact of that run. bound holds the memory of
// each run that has an entry, by run and name.
func shownRevisions(names []string, entries []Entry, bound map[string]map[string]BoundMemory) ([]ArtifactAt, error) {
	newest := map[string]ArtifactAt{}
	for _, e := range entries {
		if e.Event != EventStepEnd {
			continue
		}
		var body struct {
			Artifacts []ArtifactRef `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		for _, a := range body.Artifacts {
			if a.Revision == 0 || !slices.Contains(names, a.Name) {
				continue
			}
			at := ArtifactAt{cmp.Or(a.Run, e.RunID) + "/" + a.Name, a.Revision}
			if a.Memory != "" {
				at.Artifact = bound[e.RunID][a.Memory].Artifact
			}
			newest[a.Name] = at
		}
	}
	var shown []ArtifactAt
	for _, name := range names {
		if at, ok := newest[name]; ok {
			shown = append(shown, at)
		}
	}
	return shown, nil
}

// boundIn returns the bound memory of each run that wrote one of the entries,
// by run and name.
func (s *SQLite) boundIn(entries []Entry) (map[string]map[string]BoundMemory, error) {
	bound := map[string]map[string]BoundMemory{}
	for _, e := range entries {
		if _, ok := bound[e.RunID]; ok {
			continue
		}
		own, err := s.Journal(e.RunID)
		if err != nil {
			return nil, err
		}
		if bound[e.RunID], err = ReadBoundMemory(own); err != nil {
			return nil, err
		}
	}
	return bound, nil
}
