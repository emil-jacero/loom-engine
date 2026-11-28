package kernel

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// FilledSlot is what a filled slot of a run holds: one revision of a project
// artifact, resolved when the run is created (assumption A2 of
// add-project-artifacts). The run start record keeps it.
type FilledSlot struct {
	Artifact string `json:"artifact"`
	Revision int    `json:"revision"`
	Digest   string `json:"digest"`
}

// FillSlot resolves the slot of a workflow to one revision of a project
// artifact, for a run that is about to be created. A revision of 0 means
// the newest revision. It refuses a slot that the topology does not
// declare, a name that is no project artifact, a project artifact with no
// revision and a revision that does not exist. Each error names what it
// refuses.
func (s *SQLite) FillSlot(t Topology, slot, artifact string, revision int) (FilledSlot, error) {
	if _, ok := t.Slots[slot]; !ok {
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
	revs, err := s.Revisions(artifact)
	if err != nil {
		return FilledSlot{}, err
	}
	if len(revs) == 0 {
		return FilledSlot{}, fmt.Errorf("slot %s: the project artifact %s has no revision", slot, artifact)
	}
	rev := revs[len(revs)-1]
	if revision != 0 {
		if revision < 1 || revision > len(revs) {
			return FilledSlot{}, fmt.Errorf("slot %s: the project artifact %s has no revision %d (the newest is %d)", slot, artifact, revision, len(revs))
		}
		rev = revs[revision-1]
	}
	return FilledSlot{Artifact: artifact, Revision: rev.Number, Digest: rev.Digest}, nil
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
