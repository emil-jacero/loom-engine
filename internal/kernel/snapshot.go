package kernel

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// SnapshotRef names what a run froze when it was created: the workflow that
// it learns from, and the digest of its frozen file in the artifact folder
// (docs/snapshots.md). The run start record holds it in its attributes.
type SnapshotRef struct {
	Workflow string `json:"workflow"`
	Digest   string `json:"digest"`
}

// FrozenFile is the one file of a snapshot that the kernel stores: the runs
// of one workflow, the feedback records of those runs, and the revisions of
// each project artifact that the new run bound to a memory (ADR 0008 point 6,
// docs/snapshots.md, stage 3). It holds no time of its own and names no run that reads
// it, so two runs that freeze the same content name the same digest.
type FrozenFile struct {
	Workflow string `json:"workflow"`
	// Runs lists the runs of the workflow in the order of their creation.
	Runs []FrozenRun `json:"runs"`
	// Feedback lists the feedback records of those runs in the order of the
	// store.
	Feedback []FrozenRecord `json:"feedback"`
	// Revisions lists every revision of each bound project artifact, oldest
	// first, by the name of the project artifact.
	Revisions map[string][]FrozenRevision `json:"revisions"`
}

// FrozenRun is one run in a frozen file, with its state at the freeze.
// JournalEnd is the number of its last journal record then: the journal of
// a run only grows, so the records up to that number are frozen with no
// copy. Memory holds what each memory that the run bound holds, by memory
// name; the frozen file keeps it under the key memory.
type FrozenRun struct {
	ID           string                 `json:"id"`
	Status       Status                 `json:"status"`
	ModuleDigest string                 `json:"module_digest"`
	Input        json.RawMessage        `json:"input"`
	Created      string                 `json:"created"`
	Memory       map[string]BoundMemory `json:"memory"`
	JournalEnd   int64                  `json:"journal_end"`
}

// FrozenRecord is one feedback record in a frozen file: the record in the
// JSON format of a feedback record, with its id, its time, and the run and
// the step that it belongs to. A record on an artifact names it in its
// target as sha256:<digest>, the name of the file in the artifact folder. A
// record on a gate names the run and the gate in its target.
type FrozenRecord struct {
	ID   string `json:"id"`
	Time string `json:"time"`
	Run  string `json:"run"`
	Step string `json:"step"`
	FeedbackRecord
}

// FrozenRevision is one revision of a project artifact in a frozen file.
// Maker is the word person, or <run>/<step> for a revision that a step of a
// run wrote (Revision.MakerName).
type FrozenRevision struct {
	Revision int    `json:"revision"`
	Digest   string `json:"digest"`
	Maker    string `json:"maker"`
	Time     string `json:"time"`
	Why      string `json:"why"`
	// StorageKind is set for a pointer only, so that a frozen file with no
	// pointer keeps the bytes that its stored digest names.
	StorageKind string `json:"storage_kind,omitempty"`
}

// digestPrefix starts the name of an artifact in the target of a frozen
// feedback record, before its digest.
const digestPrefix = "sha256:"

// Bytes returns the frozen file in its fixed form: one JSON object with the
// fields in the order of the types, the keys of each object by name sorted,
// an indent of two spaces, and <, > and & as they were written. The same
// content gives the same bytes.
func (f FrozenFile) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return nil, fmt.Errorf("frozen file of %s: %w", f.Workflow, err)
	}
	return buf.Bytes(), nil
}

// Freeze freezes the snapshot of a run that is about to be created: it
// selects what the frozen file holds, in one read of the store, and stores
// the file under its digest in the artifact folder. It returns what the run
// start record names. The bool is false when no run in the store has the
// workflow name, and then no file is stored. bound holds the memory that the
// new run binds. Freeze changes no row, and the run that is about to be
// created is not in the file. The caller creates the run after it (principle
// 4): a file that no run names harms nothing.
func (s *SQLite) Freeze(workflow string, bound map[string]BoundMemory) (SnapshotRef, bool, error) {
	f, err := s.frozenFile(workflow, bound)
	if err != nil {
		return SnapshotRef{}, false, err
	}
	if len(f.Runs) == 0 {
		return SnapshotRef{}, false, nil
	}
	content, err := f.Bytes()
	if err != nil {
		return SnapshotRef{}, false, err
	}
	digest, err := s.Artifacts.Put(content)
	if err != nil {
		return SnapshotRef{}, false, err
	}
	return SnapshotRef{Workflow: workflow, Digest: digest}, true, nil
}

// frozenFile reads what a frozen file holds in one transaction, so that the
// runs, their feedback records and the revisions are of one moment: every
// run of the workflow in any status, each with its status, its module
// digest, its input, its bound memory and the number of its last journal record,
// the feedback records of those runs in the order of the store, and every
// revision of each project artifact in bound, whoever made it. It changes
// no row.
func (s *SQLite) frozenFile(workflow string, bound map[string]BoundMemory) (FrozenFile, error) {
	f := FrozenFile{
		Workflow:  workflow,
		Runs:      []FrozenRun{},
		Feedback:  []FrozenRecord{},
		Revisions: map[string][]FrozenRevision{},
	}
	for _, m := range bound {
		f.Revisions[m.Artifact] = []FrozenRevision{}
	}
	err := s.tx(func(tx *sql.Tx, _ string) error {
		var err error
		if f.Runs, err = frozenRuns(tx, workflow); err != nil {
			return err
		}
		if f.Feedback, err = frozenFeedback(tx, workflow); err != nil {
			return err
		}
		for _, name := range slices.Sorted(maps.Keys(f.Revisions)) {
			revs, err := revisions(tx, name)
			if err != nil {
				return err
			}
			for _, v := range revs {
				listed := FrozenRevision{Revision: v.Number, Digest: v.Digest, Maker: v.MakerName(), Time: v.Time, Why: v.Why}
				if v.IsPointer() {
					listed.StorageKind = v.StorageKind
				}
				f.Revisions[name] = append(f.Revisions[name], listed)
			}
		}
		return nil
	})
	if err != nil {
		return FrozenFile{}, err
	}
	return f, nil
}

// frozenRuns returns the runs of one workflow in the order of their
// creation. The bound memory of a run comes from its run start record, as
// boundMemoryOfStart reads it, so a run made before the rename of slot to
// memory is listed with its bound memory under the key memory too.
func frozenRuns(tx *sql.Tx, workflow string) ([]FrozenRun, error) {
	rows, err := tx.Query(`SELECT r.id, r.status, r.module_digest, r.input, r.created,
			COALESCE((SELECT MAX(j.seq) FROM journal j WHERE j.run_id = r.id), 0),
			COALESCE((SELECT j.body FROM journal j WHERE j.run_id = r.id AND j.event = ? ORDER BY j.seq LIMIT 1), '{}')
		FROM runs r WHERE r.workflow = ? ORDER BY r.rowid`, EventRunStart, workflow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []FrozenRun{}
	for rows.Next() {
		var r FrozenRun
		var input, start string
		if err := rows.Scan(&r.ID, &r.Status, &r.ModuleDigest, &input, &r.Created, &r.JournalEnd, &start); err != nil {
			return nil, err
		}
		r.Input = json.RawMessage(input)
		if r.Memory, err = boundMemoryOfStart([]byte(start)); err != nil {
			return nil, fmt.Errorf("run %s: run start record: %w", r.ID, err)
		}
		if r.Memory == nil {
			r.Memory = map[string]BoundMemory{}
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// frozenFeedback returns the feedback records of the runs of one workflow,
// in the order of the store, each in the JSON format of a feedback record.
func frozenFeedback(tx *sql.Tx, workflow string) ([]FrozenRecord, error) {
	rows, err := tx.Query(`SELECT `+feedbackColumns+` FROM feedback
		WHERE run IN (SELECT id FROM runs WHERE workflow = ?) ORDER BY seq`, workflow)
	if err != nil {
		return nil, err
	}
	stored, err := scanFeedback(rows)
	if err != nil {
		return nil, err
	}
	records := make([]FrozenRecord, 0, len(stored))
	for _, r := range stored {
		rec := FrozenRecord{ID: r.ID, Time: r.Time, Run: r.Run, Step: r.Step, FeedbackRecord: FeedbackRecord{
			Kind: r.Kind, Scope: r.Scope, Reason: r.Reason, Repeats: r.Repeats, Author: r.Author, Failed: r.Failed,
		}}
		if !isNull(r.Value) {
			rec.Value = r.Value
		}
		if r.Digest == "" {
			rec.Target = Target{Run: r.Run, Step: r.Step}
		} else {
			rec.Target = Target{Artifact: digestPrefix + r.Digest}
			if !isNull(r.Selector) {
				rec.Target.Selector = &Selector{}
				if err := json.Unmarshal(r.Selector, rec.Target.Selector); err != nil {
					return nil, fmt.Errorf("feedback %s: selector: %w", r.ID, err)
				}
			}
		}
		records = append(records, rec)
	}
	return records, nil
}

// FrozenSnapshot returns what a run froze, from the run start record in its
// journal. The bool is false for a run with no snapshot.
func FrozenSnapshot(entries []Entry) (SnapshotRef, bool, error) {
	for _, e := range entries {
		if e.Event != EventRunStart {
			continue
		}
		var attrs struct {
			Snapshot *SnapshotRef `json:"snapshot"`
		}
		if err := json.Unmarshal(e.Attrs, &attrs); err != nil {
			return SnapshotRef{}, false, fmt.Errorf("journal %d: %w", e.Seq, err)
		}
		if attrs.Snapshot == nil {
			return SnapshotRef{}, false, nil
		}
		return *attrs.Snapshot, true, nil
	}
	return SnapshotRef{}, false, nil
}

// The names of what a snapshot folder holds (docs/snapshots.md, stage 5).
const (
	snapshotFile       = "snapshot.json" // the frozen file
	snapshotJournals   = "journals"      // <run id>.jsonl for each listed run
	snapshotArtifacts  = "artifacts"     // <digest> for each artifact pointed at
	snapshotJournalExt = ".jsonl"
)

// WriteSnapshotFolder writes the snapshot of a run as a folder at dir, for
// one launch of a step that names a snapshot argument. The folder holds the
// frozen file as snapshot.json, journals/<run id>.jsonl for each listed run
// with its journal records up to journal_end, and artifacts/<digest> with a
// copy of each artifact that a listed feedback record or a listed revision
// points at. A revision that is a pointer has no file. Every file is a file of its own: the function of a step runs
// in a container, which gets the folder and not what a link points at.
//
// All of it comes from the frozen file that the run start record of the run
// names, so every launch of the run gets the same content (principle 6): a
// journal only grows and an artifact never changes, and nothing here reads
// the feedback table. It is an error when the run froze no snapshot, and
// when a file that the frozen file points at is missing. Nothing in the
// artifact folder is changed (principle 9).
func (s *SQLite) WriteSnapshotFolder(r Run, dir string) error {
	entries, err := s.Journal(r.ID)
	if err != nil {
		return err
	}
	ref, ok, err := FrozenSnapshot(entries)
	if err != nil {
		return fmt.Errorf("run %s: %w", r.ID, err)
	}
	if !ok {
		return fmt.Errorf("run %s: step %s reads a snapshot, and the run start record names none", r.ID, r.State)
	}
	if err := s.writeSnapshotFolder(ref, dir); err != nil {
		return fmt.Errorf("run %s: snapshot %s: %w", r.ID, ref.Digest, err)
	}
	return nil
}

func (s *SQLite) writeSnapshotFolder(ref SnapshotRef, dir string) error {
	content, err := os.ReadFile(s.Artifacts.Path(ref.Digest))
	if err != nil {
		return fmt.Errorf("frozen file: %w", err)
	}
	var f FrozenFile
	if err := json.Unmarshal(content, &f); err != nil {
		return fmt.Errorf("frozen file: %w", err)
	}
	for _, sub := range []string{snapshotJournals, snapshotArtifacts} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, snapshotFile), content, 0o600); err != nil {
		return err
	}
	for _, run := range f.Runs {
		if err := checkFileName(run.ID); err != nil {
			return fmt.Errorf("frozen file: run %w", err)
		}
		path := filepath.Join(dir, snapshotJournals, run.ID+snapshotJournalExt)
		if err := s.writeJournal(run.ID, run.JournalEnd, path); err != nil {
			return fmt.Errorf("journal of %s: %w", run.ID, err)
		}
	}
	digests, err := f.artifacts()
	if err != nil {
		return fmt.Errorf("frozen file: %w", err)
	}
	for _, digest := range digests {
		if err := copyFile(s.Artifacts.Path(digest), filepath.Join(dir, snapshotArtifacts, digest)); err != nil {
			return fmt.Errorf("artifact: %w", err)
		}
	}
	return nil
}

// artifacts returns the digest of each artifact that a feedback record or a
// revision in the frozen file points at, once each, sorted. A record on a
// gate points at none, and neither does a revision that is a pointer.
func (f FrozenFile) artifacts() ([]string, error) {
	found := map[string]bool{}
	for _, rec := range f.Feedback {
		if rec.Target.Artifact == "" {
			continue
		}
		digest, ok := strings.CutPrefix(rec.Target.Artifact, digestPrefix)
		if !ok {
			return nil, fmt.Errorf("feedback %s points at the artifact %q, which is not %s<digest>", rec.ID, rec.Target.Artifact, digestPrefix)
		}
		if err := checkFileName(digest); err != nil {
			return nil, fmt.Errorf("feedback %s: artifact %w", rec.ID, err)
		}
		found[digest] = true
	}
	for name, revs := range f.Revisions {
		for _, v := range revs {
			if v.StorageKind != "" {
				continue
			}
			if err := checkFileName(v.Digest); err != nil {
				return nil, fmt.Errorf("%s@%d: artifact %w", name, v.Revision, err)
			}
			found[v.Digest] = true
		}
	}
	return slices.Sorted(maps.Keys(found)), nil
}

// checkFileName refuses a name from a frozen file that is not the name of
// one file in a folder, so that no file is written outside the snapshot
// folder.
func checkFileName(name string) error {
	if name == "." || !filepath.IsLocal(name) || name != filepath.Base(name) {
		return fmt.Errorf("%q is not the name of a file", name)
	}
	return nil
}

// writeJournal writes the journal records of one run up to the record end,
// in the order of the journal, as one JSON object on each line with seq,
// time, event, step, attrs and body. The attributes and the body are the
// text that the store holds: the kernel does not read them here, and it
// does not write them in another form. A run with no record up to end gets
// an empty file.
func (s *SQLite) writeJournal(runID string, end int64, path string) (err error) {
	rows, err := s.db.Query(`SELECT seq, time, event, step, attrs, body FROM journal
		WHERE run_id = ? AND seq <= ? ORDER BY seq`, runID, end)
	if err != nil {
		return err
	}
	defer rows.Close()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := file.Close(); err == nil {
			err = cerr
		}
	}()
	w := bufio.NewWriter(file)
	for rows.Next() {
		var head struct {
			Seq   int64  `json:"seq"`
			Time  string `json:"time"`
			Event string `json:"event"`
			Step  string `json:"step"`
		}
		var attrs, body sql.RawBytes
		if err := rows.Scan(&head.Seq, &head.Time, &head.Event, &head.Step, &attrs, &body); err != nil {
			return err
		}
		line, err := json.Marshal(head)
		if err != nil {
			return err
		}
		w.Write(line[:len(line)-1]) // the object stays open for the two fields that follow
		w.WriteString(`,"attrs":`)
		w.Write(attrs)
		w.WriteString(`,"body":`)
		w.Write(body)
		w.WriteString("}\n")
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return w.Flush() // the first error of a write, if one failed
}

// copyFile writes a file of its own at to, with the content of the file at
// from. It reads no content.
func copyFile(from, to string) (err error) {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := dst.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = io.Copy(dst, src)
	return err
}
