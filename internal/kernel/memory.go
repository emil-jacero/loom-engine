package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// BoundMemory is what a bound memory of a run holds: one revision of a
// project artifact, resolved when the run is created (assumption A2 of
// add-project-artifacts). The run start record keeps it. A memory with write
// that is bound to a name with no revision that counts holds the name only,
// with a revision of 0 and no digest (assumption A17).
type BoundMemory struct {
	Artifact string `json:"artifact"`
	Revision int    `json:"revision"`
	Digest   string `json:"digest"`
	// MediaType is that of the revision, for a memory that declares one.
	MediaType string `json:"media_type,omitempty"`
}

// Empty reports whether the memory names a project artifact and holds no
// revision of it.
func (m BoundMemory) Empty() bool { return m.Digest == "" }

// BindMemory resolves a memory of a workflow to one revision of a project
// artifact, for a run that is about to be created. A revision of 0 means
// the newest revision that counts (NewestThatCounts). A named revision is
// bound, whoever made it. A memory with write and a revision of 0 binds a
// name with no revision that counts to no revision, so that a step can
// write its first revision through the memory. It refuses a memory that the
// topology does not declare, a name that is no project artifact, a name
// with no revision that counts for a memory without write, a revision that
// does not exist, and a revision that is a pointer, which a step cannot read
// for now. Each error names what it refuses.
func (s *SQLite) BindMemory(t Topology, memory, artifact string, revision int) (BoundMemory, error) {
	decl, ok := t.Memory[memory]
	if !ok {
		declared := "none"
		if len(t.Memory) > 0 {
			declared = strings.Join(slices.Sorted(maps.Keys(t.Memory)), ", ")
		}
		return BoundMemory{}, fmt.Errorf("memory %q: the workflow %s declares no such memory (declared memory: %s)", memory, t.Name, declared)
	}
	if strings.Contains(artifact, "/") {
		return BoundMemory{}, fmt.Errorf("memory %s: %s is an artifact of a run, and a memory takes a project artifact", memory, artifact)
	}
	if err := CheckProjectArtifactName(artifact); err != nil {
		return BoundMemory{}, fmt.Errorf("memory %s: %w", memory, err)
	}
	if revision != 0 {
		revs, err := s.Revisions(artifact)
		if err != nil {
			return BoundMemory{}, err
		}
		if len(revs) == 0 {
			return BoundMemory{}, fmt.Errorf("memory %s: the project artifact %s has no revision", memory, artifact)
		}
		if revision < 1 || revision > len(revs) {
			return BoundMemory{}, fmt.Errorf("memory %s: the project artifact %s has no revision %d (the newest is %d)", memory, artifact, revision, len(revs))
		}
		return s.bindRevision(memory, decl, revs[revision-1])
	}
	rev, found, err := s.NewestThatCounts(artifact)
	if err != nil {
		return BoundMemory{}, err
	}
	switch {
	case found:
		return s.bindRevision(memory, decl, rev)
	case decl.Write:
		return BoundMemory{Artifact: artifact}, nil
	}
	revs, err := s.Revisions(artifact)
	if err != nil {
		return BoundMemory{}, err
	}
	if len(revs) == 0 {
		return BoundMemory{}, fmt.Errorf("memory %s: the project artifact %s has no revision, and only a memory with write takes a new name", memory, artifact)
	}
	return BoundMemory{}, fmt.Errorf("memory %s: the project artifact %s has no revision that counts: a revision counts when a person made it or its run is delivered; name one with %s@<revision>", memory, artifact, artifact)
}

// bindRevision binds a memory to one revision. It refuses a pointer: Loom
// keeps no content of it, so a step has nothing to read. It also refuses a
// revision with another media type than the memory declares, and a file over
// the limit.
func (s *SQLite) bindRevision(memory string, decl MemoryDecl, rev Revision) (BoundMemory, error) {
	if rev.IsPointer() {
		return BoundMemory{}, fmt.Errorf("memory %s: revision %d of the project artifact %s is a pointer (storage kind %s), which a step cannot read for now; name a revision that is a file with %s@<revision>",
			memory, rev.Number, rev.Artifact, rev.StorageKind, rev.Artifact)
	}
	bound := BoundMemory{Artifact: rev.Artifact, Revision: rev.Number, Digest: rev.Digest}
	if decl.MediaType == "" {
		return bound, nil
	}
	if !(Give{MediaType: decl.MediaType}).allows(rev.MediaType) {
		return BoundMemory{}, fmt.Errorf("memory %s: revision %d of the project artifact %s has the media type %q, and the memory takes %q",
			memory, rev.Number, rev.Artifact, rev.MediaType, decl.MediaType)
	}
	bound.MediaType = rev.MediaType
	if !decl.TravelsAsFile() {
		return bound, nil
	}
	info, err := os.Stat(s.Artifacts.Path(rev.Digest))
	if err != nil {
		return BoundMemory{}, fmt.Errorf("memory %s: the project artifact %s@%d: %w", memory, rev.Artifact, rev.Number, err)
	}
	if limit := s.Artifacts.limit(); info.Size() > limit {
		return BoundMemory{}, fmt.Errorf("memory %s: %w", memory, &FileTooLarge{Name: fmt.Sprintf("%s@%d", rev.Artifact, rev.Number), Size: info.Size(), Limit: limit})
	}
	return bound, nil
}

// NewestThatCounts returns the newest revision of an artifact that counts:
// one that a person or a program made, or one whose run is delivered (assumption A15 of
// add-project-artifacts). The bool is false when no revision counts.
func (s *SQLite) NewestThatCounts(artifact string) (Revision, bool, error) {
	var v Revision
	err := s.db.QueryRow(`SELECT v.artifact, v.number, v.digest, v.media_type, v.maker, v.run, v.step, v.why, v.time
		FROM revisions v LEFT JOIN runs r ON v.maker = ? AND r.id = v.run
		WHERE v.artifact = ? AND (v.maker <> ? OR r.status = ?)
		ORDER BY v.number DESC LIMIT 1`, MakerRun, artifact, MakerRun, Delivered).
		Scan(&v.Artifact, &v.Number, &v.Digest, &v.MediaType, &v.Maker, &v.Run, &v.Step, &v.Why, &v.Time)
	if errors.Is(err, sql.ErrNoRows) {
		return Revision{}, false, nil
	}
	if err != nil {
		return Revision{}, false, err
	}
	if err := readRevisionFacts(s.db, &v); err != nil {
		return Revision{}, false, err
	}
	return v, true, nil
}

// CheckMemoryWrites refuses an artifact of an envelope that names, in its
// field memory, a memory that the workflow does not declare with write, or
// that the run did not bind (assumption A16 of add-project-artifacts). An
// error means that the envelope is not valid, so the launch failed. The
// error names the memory.
func CheckMemoryWrites(arts []Artifact, t Topology, bound map[string]BoundMemory) error {
	for _, a := range arts {
		if a.Memory == "" {
			continue
		}
		decl, ok := t.Memory[a.Memory]
		switch {
		case !ok:
			return fmt.Errorf("envelope: artifact %q names the memory %q, which the workflow %s does not declare", a.Name, a.Memory, t.Name)
		case !decl.Write:
			return fmt.Errorf("envelope: artifact %q names the memory %s, which the workflow %s declares without write", a.Name, a.Memory, t.Name)
		}
		if decl.MediaType == "" && a.path != "" {
			return fmt.Errorf("envelope: artifact %q is a file and names the memory %s, which the workflow %s declares with no media_type, so it takes text only", a.Name, a.Memory, t.Name)
		}
		if decl.MediaType != "" && !(Give{MediaType: decl.MediaType}).allows(a.MediaType) {
			return fmt.Errorf("envelope: artifact %q has the media type %q and names the memory %s, which takes %q", a.Name, a.MediaType, a.Memory, decl.MediaType)
		}
		if _, ok := bound[a.Memory]; !ok {
			return fmt.Errorf("envelope: artifact %q names the memory %s, which the run did not bind", a.Name, a.Memory)
		}
	}
	return nil
}

// The names of the artifacts of a run that say what the run took in at its
// start. They belong to Loom.
const (
	QuestionName = "question"
	PromptName   = "prompt"
	SnapshotName = "snapshot"
)

// namesOfARunStart holds the three names, in the order in which a run lists
// what it took in.
var namesOfARunStart = []string{QuestionName, PromptName, SnapshotName}

// CheckLoomNames refuses an artifact of an envelope that has one of the names
// of Loom and names no memory, so that no step adds a revision to what its
// run took in. An artifact that is written through a memory may have the
// name, because its revision is one of a project artifact. An error means
// that the envelope is not valid, so the launch failed.
func CheckLoomNames(arts []Artifact) error {
	for _, a := range arts {
		if a.Memory == "" && slices.Contains(namesOfARunStart, a.Name) {
			return fmt.Errorf("envelope: artifact %q: the name %s of an artifact of a run belongs to Loom; choose another name", a.Name, a.Name)
		}
	}
	return nil
}

// ReadBoundMemory returns what each bound memory of a run holds, by memory
// name, from the run start record in its journal (boundMemoryOfStart). A
// run with no bound memory returns none.
func ReadBoundMemory(entries []Entry) (map[string]BoundMemory, error) {
	for _, e := range entries {
		if e.Event != EventRunStart {
			continue
		}
		bound, err := boundMemoryOfStart(e.Body)
		if err != nil {
			return nil, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		return bound, nil
	}
	return nil, nil
}

// boundMemoryOfStart reads the bound memory from the body of a run start
// record. A kernel before the rename of slot to memory wrote it under the
// key slots, and the journal keeps that record for good. So a body that
// holds the key memory, even an empty one, gives the memory of that key,
// and a body with no key memory gives the memory of its key slots. The two
// keys are never merged. A body with neither key gives none. CreateRun
// writes the key memory only.
func boundMemoryOfStart(body []byte) (map[string]BoundMemory, error) {
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(body, &keys); err != nil {
		return nil, err
	}
	key := "memory"
	raw, ok := keys[key]
	if !ok {
		key = "slots"
		if raw, ok = keys[key]; !ok {
			return nil, nil
		}
	}
	var bound map[string]BoundMemory
	if err := json.Unmarshal(raw, &bound); err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	return bound, nil
}
