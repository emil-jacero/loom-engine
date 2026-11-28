package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// FilledSlot is what a filled slot of a run holds: one revision of a project
// artifact, resolved when the run is created (assumption A2 of
// add-project-artifacts). The run start record keeps it. A slot with write
// that is bound to a name with no revision that counts holds the name only,
// with a revision of 0 and no digest (assumption A17).
type FilledSlot struct {
	Artifact string `json:"artifact"`
	Revision int    `json:"revision"`
	Digest   string `json:"digest"`
}

// Empty reports whether the slot names a project artifact and holds no
// revision of it.
func (f FilledSlot) Empty() bool { return f.Digest == "" }

// FillSlot resolves the slot of a workflow to one revision of a project
// artifact, for a run that is about to be created. A revision of 0 means
// the newest revision that counts (NewestThatCounts). A named revision is
// bound, whoever made it. A slot with write and a revision of 0 binds a
// name with no revision that counts to no revision, so that a step can
// write its first revision through the slot. It refuses a slot that the
// topology does not declare, a name that is no project artifact, a name
// with no revision that counts for a slot without write, and a revision
// that does not exist. Each error names what it refuses.
func (s *SQLite) FillSlot(t Topology, slot, artifact string, revision int) (FilledSlot, error) {
	decl, ok := t.Slots[slot]
	if !ok {
		declared := "none"
		if len(t.Slots) > 0 {
			declared = strings.Join(slices.Sorted(maps.Keys(t.Slots)), ", ")
		}
		return FilledSlot{}, fmt.Errorf("slot %q: the workflow %s declares no such slot (slots: %s)", slot, t.Name, declared)
	}
	if strings.Contains(artifact, "/") {
		return FilledSlot{}, fmt.Errorf("slot %s: %s is an artifact of a run, and a slot takes a project artifact", slot, artifact)
	}
	if err := CheckProjectArtifactName(artifact); err != nil {
		return FilledSlot{}, fmt.Errorf("slot %s: %w", slot, err)
	}
	if revision != 0 {
		revs, err := s.Revisions(artifact)
		if err != nil {
			return FilledSlot{}, err
		}
		if len(revs) == 0 {
			return FilledSlot{}, fmt.Errorf("slot %s: the project artifact %s has no revision", slot, artifact)
		}
		if revision < 1 || revision > len(revs) {
			return FilledSlot{}, fmt.Errorf("slot %s: the project artifact %s has no revision %d (the newest is %d)", slot, artifact, revision, len(revs))
		}
		rev := revs[revision-1]
		return FilledSlot{Artifact: artifact, Revision: rev.Number, Digest: rev.Digest}, nil
	}
	rev, found, err := s.NewestThatCounts(artifact)
	if err != nil {
		return FilledSlot{}, err
	}
	switch {
	case found:
		return FilledSlot{Artifact: artifact, Revision: rev.Number, Digest: rev.Digest}, nil
	case decl.Write:
		return FilledSlot{Artifact: artifact}, nil
	}
	revs, err := s.Revisions(artifact)
	if err != nil {
		return FilledSlot{}, err
	}
	if len(revs) == 0 {
		return FilledSlot{}, fmt.Errorf("slot %s: the project artifact %s has no revision, and only a slot with write takes a new name", slot, artifact)
	}
	return FilledSlot{}, fmt.Errorf("slot %s: the project artifact %s has no revision that counts: a revision counts when a person made it or its run is delivered; name one with %s@<revision>", slot, artifact, artifact)
}

// NewestThatCounts returns the newest revision of an artifact that counts:
// one that a person made, or one whose run is delivered (assumption A15 of
// add-project-artifacts). The bool is false when no revision counts.
func (s *SQLite) NewestThatCounts(artifact string) (Revision, bool, error) {
	var v Revision
	err := s.db.QueryRow(`SELECT v.artifact, v.number, v.digest, v.media_type, v.maker, v.run, v.step, v.why, v.time
		FROM revisions v LEFT JOIN runs r ON v.maker = ? AND r.id = v.run
		WHERE v.artifact = ? AND (v.maker = ? OR r.status = ?)
		ORDER BY v.number DESC LIMIT 1`, MakerRun, artifact, MakerPerson, Delivered).
		Scan(&v.Artifact, &v.Number, &v.Digest, &v.MediaType, &v.Maker, &v.Run, &v.Step, &v.Why, &v.Time)
	if errors.Is(err, sql.ErrNoRows) {
		return Revision{}, false, nil
	}
	if err != nil {
		return Revision{}, false, err
	}
	return v, true, nil
}

// CheckSlotWrites refuses an artifact of an envelope that names a slot that
// the workflow does not declare with write, or that the run did not bind
// (assumption A16 of add-project-artifacts). An error means that the
// envelope is not valid, so the launch failed. The error names the slot.
func CheckSlotWrites(arts []Artifact, t Topology, bound map[string]FilledSlot) error {
	for _, a := range arts {
		if a.Slot == "" {
			continue
		}
		decl, ok := t.Slots[a.Slot]
		switch {
		case !ok:
			return fmt.Errorf("envelope: artifact %q names the slot %q, which the workflow %s does not declare", a.Name, a.Slot, t.Name)
		case !decl.Write:
			return fmt.Errorf("envelope: artifact %q names the slot %s, which the workflow %s declares without write", a.Name, a.Slot, t.Name)
		}
		if _, ok := bound[a.Slot]; !ok {
			return fmt.Errorf("envelope: artifact %q names the slot %s, which the run did not bind", a.Name, a.Slot)
		}
	}
	return nil
}

// FilledSlots returns what each filled slot of a run holds, by slot name,
// from the run start record in its journal. A run with no filled slot
// returns none.
func FilledSlots(entries []Entry) (map[string]FilledSlot, error) {
	for _, e := range entries {
		if e.Event != EventRunStart {
			continue
		}
		var body struct {
			Slots map[string]FilledSlot `json:"slots"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		return body.Slots, nil
	}
	return nil, nil
}
