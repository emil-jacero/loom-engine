package kernel

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// A draft is a revision of a project artifact that a run wrote through a
// memory. It counts for other runs when its run is delivered. A run that goes
// on takes drafts over, so it can also be a later run in which a person says
// yes to them. This file says when such a yes counts, and refuses to go on to a
// question whose yes would change nothing or would be about something else.

// draft is a draft as a run has it that took it over, or that wrote it.
type draft struct {
	step, name string // the step that gave it, and its name there
	at         ArtifactAt
	memory     string // the memory through which it was written
	base       int    // the revision that the run which wrote it read there
	// answered says that a person let it stand at a gate after it was written, and
	// sentBack that they did not, the last time that they were asked.
	answered, sentBack bool
	// spoiled says that a yes to it would be, or was, about something else:
	// something that the gate asked about was changed, or the run in which the
	// person answered was bound to another artifact.
	spoiled bool
	// changed says that another content was put in its place.
	changed bool
	// pending are the changes since it was written.
	pending []Change
}

// concerns reports whether a yes to the draft at the gate says something about
// the changed thing: it came from the same step, or the gate shows it or asks
// with it.
func (d draft) concerns(gate Step, c Change) bool {
	kind, step, thing := c.source()
	return kind == "step" && (step == d.step || slices.Contains(gate.GateShows(), thing) ||
		gate.Asks != nil && gate.Asks.Step == step && gate.Asks.Name == thing)
}

// draftsIn walks through the entries of a run, with those that it took over as
// the journal holds them, and returns the last draft of each thing. givers
// names the step that gave each thing last, which is the one that a gate shows.
func draftsIn(t Topology, entries []Entry, bound map[string]map[string]BoundMemory) (drafts []*draft, givers map[string]string, err error) {
	givers = map[string]string{}
	for _, e := range entries {
		switch e.Event {
		case EventStepEnd:
			var body struct {
				Artifacts []ArtifactRef `json:"artifacts"`
			}
			if err := json.Unmarshal(e.Body, &body); err != nil {
				return nil, nil, fmt.Errorf("journal %d: %w", e.Seq, err)
			}
			for _, a := range body.Artifacts {
				if a.Revision == 0 {
					continue // data, which no memory holds
				}
				givers[a.Name] = e.Step
				drafts = slices.DeleteFunc(drafts, func(d *draft) bool { return d.step == e.Step && d.name == a.Name })
				if a.Memory != "" {
					m := bound[e.RunID][a.Memory]
					drafts = append(drafts, &draft{step: e.Step, name: a.Name, at: ArtifactAt{m.Artifact, a.Revision}, memory: a.Memory, base: m.Revision})
				}
			}
		case EventChange:
			var c Change
			if err := json.Unmarshal(e.Body, &c); err != nil {
				return nil, nil, fmt.Errorf("journal %d: %w", e.Seq, err)
			}
			for _, d := range drafts {
				d.changed = d.changed || c.What == "step/"+d.step+"/"+d.name
				d.pending = append(d.pending, c)
			}
		case EventGateAnswer:
			gate, _ := t.Step(e.Step)
			for _, d := range drafts {
				if d.answered && !gate.asksAbout(d.step, givers) {
					continue
				}
				d.sentBack = t.sendsBack(gate, resultOf(e), d.step)
				d.answered = !d.sentBack
				d.spoiled = !bindsTo(bound[e.RunID], d.at.Artifact) ||
					slices.ContainsFunc(d.pending, func(c Change) bool { return d.concerns(gate, c) })
			}
		}
	}
	return drafts, givers, nil
}

// asksAbout reports whether the gate shows something that came last from the
// step, or asks with the words of it.
func (s Step) asksAbout(step string, givers map[string]string) bool {
	return s.Asks != nil && s.Asks.Step == step ||
		slices.ContainsFunc(s.GateShows(), func(name string) bool { return givers[name] == step })
}

// sendsBack reports whether an answer at a gate asks for another draft: it can
// lead to the step again, and another answer of the gate cannot.
func (t Topology) sendsBack(gate Step, answer, step string) bool {
	again := func(answer string) bool { return gate.On[answer] == step || t.after(gate.On[answer])[step] }
	return again(answer) && slices.ContainsFunc(gate.Answers, func(other string) bool { return !again(other) })
}

func bindsTo(memory map[string]BoundMemory, artifact string) bool {
	return slices.ContainsFunc(slices.Collect(maps.Values(memory)), func(m BoundMemory) bool { return m.Artifact == artifact })
}

// counts reports whether a revision counts: a person or a program made it, its
// run is delivered, or a delivered run took it over as it was.
func (s *SQLite) counts(v Revision) (bool, error) {
	if v.Maker != MakerRun {
		return true, nil
	}
	r, ok, err := s.Get(v.Run)
	if err != nil || ok && r.Status == Delivered {
		return ok, err
	}
	rows, err := s.db.Query(`SELECT DISTINCT t.run FROM taken_visits t JOIN runs r ON r.id = t.run
		WHERE t.from_run = ? AND t.step = ? AND r.status = ?`, v.Run, v.Step, Delivered)
	if err != nil {
		return false, err
	}
	later, err := scanTexts(rows)
	if err != nil {
		return false, err
	}
	for _, run := range later {
		if ok, err := s.deliveredBy(run, v); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

func scanTexts(rows *sql.Rows) ([]string, error) {
	defer rows.Close()
	var out []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, err
		}
		out = append(out, text)
	}
	return out, rows.Err()
}

// deliveredBy reports whether a delivered run had the revision as a draft that
// it took over, and nobody changed what the person said yes to.
func (s *SQLite) deliveredBy(run string, v Revision) (bool, error) {
	r, _, err := s.Get(run)
	if err != nil {
		return false, err
	}
	entries, err := s.wholeJournal(run)
	if err != nil {
		return false, err
	}
	bound, err := s.boundIn(entries)
	if err != nil {
		return false, err
	}
	drafts, _, err := draftsIn(r.Topology, entries, bound)
	return slices.ContainsFunc(drafts, func(d *draft) bool {
		return d.step == v.Step && d.at == ArtifactAt{v.Artifact, v.Number} && !d.changed && !d.spoiled && !d.sentBack &&
			(d.answered || bindsTo(bound[run], v.Artifact))
	}), err
}

// question is a draft that a gate asks about in a run that goes on.
type question struct {
	*draft
	gate Step
}

// questions returns the drafts that a run which goes on from a step took over
// and that a gate asks about before their step runs again. counting are the
// others that no later run gets yet.
//
// A gate asks about a draft when it shows something that came last from the
// step of the draft. A draft that nobody let stand since it was written is
// the matter of the next gate, whatever that one shows: a step in between can
// have made a page of it.
func (s *SQLite) questions(t Topology, from string, taken []takenRow) (asked []question, open []*draft, err error) {
	entries, err := s.takenEntries(taken)
	if err != nil {
		return nil, nil, err
	}
	bound, err := s.boundIn(entries)
	if err != nil {
		return nil, nil, err
	}
	drafts, givers, err := draftsIn(t, entries, bound)
	if err != nil {
		return nil, nil, err
	}
	// Of several drafts of one artifact, only the newest can be what later runs get.
	newest := map[string]int{}
	for _, d := range drafts {
		newest[d.at.Artifact] = max(newest[d.at.Artifact], d.at.Revision)
	}
	for _, d := range drafts {
		if d.at.Revision != newest[d.at.Artifact] {
			continue
		}
		counts := false
		if revs, err := s.Revisions(d.at.Artifact); err != nil {
			return nil, nil, err
		} else if d.at.Revision <= len(revs) {
			if counts, err = s.counts(revs[d.at.Revision-1]); err != nil {
				return nil, nil, err
			}
		}
		gates := t.gatesBefore(from, d.step)
		i := slices.IndexFunc(gates, func(g Step) bool { return g.asksAbout(d.step, givers) })
		if i < 0 && len(gates) > 0 && !d.answered && !counts {
			i = 0
		}
		switch {
		case i >= 0:
			asked = append(asked, question{d, gates[i]})
		case !counts:
			open = append(open, d)
		}
	}
	return asked, open, nil
}

// gatesBefore returns the gates at which a person can be asked in a run that
// goes on from a step, before it comes to the step until: the nearest first.
func (t Topology) gatesBefore(from, until string) []Step {
	var gates []Step
	seen, queue := map[string]bool{until: true}, []string{from}
	for len(queue) > 0 {
		step, ok := t.Step(queue[0])
		queue = queue[1:]
		if !ok || seen[step.ID] {
			continue
		}
		seen[step.ID] = true
		// Whoever goes on from a gate that was off wants to answer it.
		if step.Kind == KindGate && (!step.Off || step.ID == from) {
			gates = append(gates, step)
		}
		for _, result := range slices.Sorted(maps.Keys(step.On)) {
			queue = append(queue, step.On[result])
		}
	}
	return gates
}

// cannotAsk says why nobody can answer the question any more, whatever is
// changed now, or nil.
func (s *SQLite) cannotAsk(run string, t Topology, q question) error {
	refuse := func(why string, args ...any) error {
		return fmt.Errorf("run %s: %w: a yes at the gate %s would be one to %s@%d, which the step %s wrote, "+why,
			append([]any{run, ErrCannotGoOn, q.gate.ID, q.at.Artifact, q.at.Revision, q.step}, args...)...)
	}
	newest, _, err := s.NewestThatCounts(q.at.Artifact)
	step, _ := t.Step(q.step)
	reads := slices.Contains(step.Takes, Take{Memory: q.memory})
	help := func() string {
		from, start := "go on from "+q.step, "start a new run"
		if reads {
			from += fmt.Sprintf(" with --memory %s=%s", q.memory, q.at.Artifact)
		}
		if t.Snapshot != nil {
			start = "give new feedback and then start a new run"
		}
		return fmt.Sprintf("To change %s by hand: loom artifact edit %s. For another draft, %s, or %s", q.at.Artifact, q.at.Artifact, from, start)
	}
	switch {
	case err != nil:
		return err
	case newest.Number > q.at.Revision:
		return refuse("and @%d is newer and counts already, so it would change nothing. %s", newest.Number, help())
	case reads && newest.Number > q.base && newest.Number != q.at.Revision:
		return refuse("and %s@%d counts by now, from which that draft does not start, so a yes could take away what it holds. %s", q.at.Artifact, newest.Number, help())
	case q.changed || q.spoiled || slices.ContainsFunc(q.pending, func(c Change) bool { return q.concerns(q.gate, c) }):
		return refuse("and an earlier run changed what the gate asks about, so it would not count. Go on from %s", q.step)
	}
	return nil
}

// checkRewrites refuses a run that goes on when a step in it would write the
// next revision of a project artifact from an older one than the newest that
// counts: a yes to it could take away what a person approved in between. When
// the newest is a draft that a gate asks about again, sending that back is what
// leads to the step.
func (s *SQLite) checkRewrites(r Run, asked []question) error {
	reached := r.Topology.after(r.From.Step)
	reached[r.From.Step] = true
	for _, step := range r.Topology.Steps {
		for _, take := range step.Takes {
			m := r.Memory[take.Memory]
			if !reached[step.ID] || !r.Topology.Memory[take.Memory].Write || m.Artifact == "" {
				continue
			}
			newest, _, err := s.NewestThatCounts(m.Artifact)
			if err != nil {
				return err
			}
			if newest.Number <= m.Revision || slices.ContainsFunc(asked, func(q question) bool { return q.at == ArtifactAt{m.Artifact, newest.Number} }) {
				continue
			}
			// The manifest does not say which step writes through a memory. A step
			// only reads it when others wrote the artifact, and this one never did.
			revs, err := s.Revisions(m.Artifact)
			if err != nil {
				return err
			}
			wrote := func(v Revision) bool { return v.Step == step.ID }
			others := func(v Revision) bool { return v.Step != "" && v.Step != step.ID }
			if slices.ContainsFunc(revs, others) && !slices.ContainsFunc(revs, wrote) {
				continue
			}
			return fmt.Errorf("run %s: %w: the step %s would write %s anew from @%d, and @%d counts by now, so a yes could take away what that one holds. Start from the newest one, with --memory %s=%s",
				r.From.Run, ErrCannotGoOn, step.ID, m.Artifact, m.Revision, newest.Number, take.Memory, m.Artifact)
		}
	}
	return nil
}

// checkDrafts refuses a run that goes on when a yes in it would not count,
// would be about something else than the person sees, or could take away what
// they approved before.
func (s *SQLite) checkDrafts(r Run) error {
	asked, open, err := s.questions(r.Topology, r.From.Step, r.taken)
	if err != nil {
		return err
	}
	for _, q := range asked {
		if err := s.cannotAsk(r.From.Run, r.Topology, q); err != nil {
			return err
		}
		for _, c := range r.Changes {
			if q.concerns(q.gate, c) {
				return fmt.Errorf("run %s: %w: a yes at the gate %s would be one to %s@%d, which the step %s wrote and which stays as it is, and not to a changed %s. Say at the gate what has to be different, or go on from %s",
					r.From.Run, ErrCannotGoOn, q.gate.ID, q.at.Artifact, q.at.Revision, q.step, c.What, q.step)
			}
		}
		if !bindsTo(r.Memory, q.at.Artifact) {
			return fmt.Errorf("run %s: %w: a yes at the gate %s would be one to %s@%d, which the step %s wrote, and the new run would not be bound to %s any more. Go on from %s",
				r.From.Run, ErrCannotGoOn, q.gate.ID, q.at.Artifact, q.at.Revision, q.step, q.at.Artifact, q.step)
		}
	}
	for _, d := range open {
		for _, c := range r.Changes {
			if c.What == "step/"+d.step+"/"+d.name {
				return fmt.Errorf("run %s: %w: %s@%d, which the step %s wrote, does not count for other runs yet, and with a changed %s it never would. Go on from %s",
					r.From.Run, ErrCannotGoOn, d.at.Artifact, d.at.Revision, d.step, c.What, d.step)
			}
		}
	}
	return s.checkRewrites(r, asked)
}

// takenEntries returns the entries at which the rows point, as the journal
// holds them.
func (s *SQLite) takenEntries(rows []takenRow) ([]Entry, error) {
	journals := map[string][]Entry{}
	var out []Entry
	for _, row := range rows {
		if _, ok := journals[row.fromRun]; !ok {
			journal, err := s.Journal(row.fromRun)
			if err != nil {
				return nil, err
			}
			journals[row.fromRun] = journal
		}
		if i := slices.IndexFunc(journals[row.fromRun], func(e Entry) bool { return e.Seq == row.seq }); i >= 0 {
			out = append(out, journals[row.fromRun][i])
		}
	}
	slices.SortFunc(out, func(a, b Entry) int { return cmp.Compare(a.Seq, b.Seq) })
	return out, nil
}
