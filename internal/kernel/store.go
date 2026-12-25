package kernel

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
)

// Journal event names (ADR 0006).
const (
	EventRunStart   = "loom.run.start"
	EventStepStart  = "loom.step.start"
	EventStepEnd    = "loom.step.end"
	EventRetry      = "loom.retry"
	EventGateAnswer = "loom.gate.answer"
	EventRunEnd     = "loom.run.end"
	// EventStopRequestStart records a person's stop request of a running
	// run, in the transaction that sets the run to stopping.
	EventStopRequestStart = "loom.stop_request.start"
)

// MaxLaunches is how often a launch of one step may fail before the kernel ends
// the step as invalid (principle 2). A launch that a stop of the kernel cut has
// not failed, and is done again.
const MaxLaunches = 2

// ErrNotReady means a run changed under the kernel: it was not ready when a
// launch was about to be recorded.
var ErrNotReady = errors.New("run is not ready")

// Who asked for the end of a run, in the attr by of its loom.run.end entry.
const (
	ByCLI    = "cli"
	ByViewer = "viewer"
)

// ErrRunNotFound, ErrRunEnded and ErrRunStopping are the refusals of
// Abandon. ErrRunEnded is also wrapped by Begin, Retry and Finish when their
// guard finds the run ended, as when a person abandoned it under the kernel.
var (
	ErrRunNotFound = errors.New("not found")
	ErrRunEnded    = errors.New("has ended")
	// ErrRunStopping is the refusal of an abandon of a stopping run, and is
	// wrapped by Begin, Retry and Finish when their guard finds the run
	// stopping, as when a person asked to stop it under the kernel.
	ErrRunStopping = errors.New("is already stopping")
)

// Run is one row of the runs table: where the run is. What happened is in the
// journal.
type Run struct {
	ID           string
	Workflow     string // the topology's name
	Module       string // the workflow folder
	ModuleDigest string
	Topology     Topology        // copied at start
	Input        json.RawMessage // the question
	State        string          // a step id
	Status       Status
	Visits       map[string]int // times each step was entered
	Launches     int            // launches of the current step: 0, 1 or 2
	// Cut is how many of those launches a stop of the kernel cut. They did not
	// fail, so they do not count against MaxLaunches.
	Cut int
	// Memory holds what each bound memory holds, by memory name. It is set
	// when the run is created, and CreateRun writes it into the run start
	// record. NextReady reads it back from that record, so that the kernel
	// can check and add a write through a memory. Any other read of a run
	// leaves it empty: the bundle and the status read that record
	// (ReadBoundMemory).
	Memory map[string]BoundMemory
	// Snapshot names what the run froze: the workflow that it learns from
	// and the digest of its frozen file. It is set when a run of a workflow
	// with a snapshot is created, after the file is stored, and CreateRun
	// writes it into the run start record. It is nil for a run with no
	// snapshot. Any read of a run leaves it nil: the status and the
	// snapshot folder of a launch read that record (FrozenSnapshot).
	Snapshot *SnapshotRef
	// TookIn holds what the run takes in at its start as artifacts of its
	// own: the question, the prompt and the frozen file of its snapshot.
	// Each content is stored before the run is created, and CreateRun adds
	// each one as a revision of <run>/<name> made by a person. Any read of a
	// run leaves it empty: the store method TookIn reads those revisions.
	TookIn []ArtifactRef
	// StartedBy is who started the run. CreateRun writes it into the run
	// start record, the one person of the computer when it is not set.
	// NextReady reads it back; any other read of a run leaves it empty.
	StartedBy Actor
	// Parent is the visit of a workflow step that started the run. CreateRun
	// writes it into the run start record, and it is nil for a run that is
	// no inner run. Any read of a run leaves it nil: the store method AllInner
	// reads it.
	Parent *Parent
	// From names the visit of an earlier run from which this one goes on, and
	// Changes what a person changed before. GoOnFrom sets both, with the visits
	// that the run takes over, and CreateRun writes them. NextReady reads From
	// back. Any other read of a run leaves them empty: ReadFrom, ReadChanges
	// and Visits read them.
	From    *From
	Changes []Change
	taken   []takenRow
	// repeats says that the run goes on from an earlier one or is inside a run
	// that does, and own is then its journal. NextReady reads both, so that the
	// kernel can hold the run before a step (held).
	repeats bool
	own     []Entry
	// mayDo holds the grants that the entry of a hold names, while the run waits
	// before that step, and mayReach the hosts that a key of the step can go to.
	// Every read of a run sets them.
	mayDo    []Grant
	mayReach []string
	// Key is the key of the start, or empty. CreateRun refuses a second run
	// with the same key (KeyTakenError). Any read of a run leaves it empty.
	Key string
	// Modules holds the resolved reference and digest of each module pinned
	// when a manifest workflow run starts. It is set when the run is created,
	// and CreateRun writes it into the run start record when non-empty.
	Modules map[string]PinnedModule
	// Created and Updated are the times, in RFC 3339, that the store wrote
	// when it created the row and when it last changed it. A read of a run
	// sets them; CreateRun ignores them and writes the time of the store.
	Created string
	Updated string
}

// NewRun returns a run that has entered the first step of its topology.
func NewRun(id, module, digest string, t Topology, input json.RawMessage) Run {
	state, status, visits := Next(t, "", nil, "")
	return Run{
		ID: id, Workflow: t.Name, Module: module, ModuleDigest: digest,
		Topology: t, Input: input, State: state, Status: status, Visits: visits,
	}
}

// NewRunID returns a short random id such as r-3fa91c.
func NewRunID() string {
	b := make([]byte, 3)
	rand.Read(b) // never fails (crypto/rand)
	return "r-" + hex.EncodeToString(b)
}

// Record is what the end record of a step holds.
type Record struct {
	Outcome       Outcome
	Output        json.RawMessage
	Conversations []json.RawMessage
	ToolCalls     map[string]int
	Artifacts     []ArtifactRef
	Error         string
}

// MakerRun is the maker of a revision that a step of a run returned.
// MakerProgram is the maker of a revision that a program wrote from outside of
// any run, such as an automation. AuthorOf says which one.
// MakerPerson is the maker of a revision that a person saved in an editor or
// added with a command, and of what a person gave a start, such as the
// question. A person has no name, as the author of a feedback record has
// none.
const (
	MakerRun     = "run"
	MakerPerson  = "person"
	MakerProgram = "program"
)

// The storage kinds of a revision: where its content is. Loom keeps the
// content of a file. A git commit and an OCI artifact are pointers.
const (
	StorageFile = "file"
	StorageGit  = "git"
	StorageOCI  = "oci"
)

// Revision is one state of an artifact (ADR 0011). It never changes. A run's
// own artifact is named <run>/<name>. The numbers of one artifact count from
// 1 with no gap. The digest of a pointer is its content id.
type Revision struct {
	Artifact  string
	Number    int
	Digest    string
	MediaType string
	Maker     string // MakerRun, MakerPerson or MakerProgram
	Run, Step string // the maker, when it is a run
	Why       string
	Time      string // RFC 3339
	// Facts holds the facts that a step or a person set, by name.
	Facts map[string]string
	// StorageKind is file, git or oci. Place and Source are empty for a
	// local file and for a revision that a step returned.
	StorageKind string
	Place       string
	Source      string
	// Kind is the kind that the step declared in its gives, or that the writer
	// named, or empty.
	Kind string
}

// IsPointer reports whether Loom keeps no content of the revision.
func (v Revision) IsPointer() bool {
	return v.StorageKind == StorageGit || v.StorageKind == StorageOCI
}

// AllFacts returns the facts of the kernel, read from the fields of the
// revision, together with Facts.
func (v Revision) AllFacts() map[string]string {
	all := maps.Clone(v.Facts)
	if all == nil {
		all = map[string]string{}
	}
	all[FactPrefix+"digest"] = v.Digest
	all[FactPrefix+"maker"] = v.Maker
	all[FactPrefix+"media_type"] = v.MediaType
	all[FactPrefix+"time"] = v.Time
	all[FactPrefix+"why"] = v.Why
	all[factStorageKind] = cmp.Or(v.StorageKind, StorageFile)
	if v.Place != "" {
		all[factPlace] = v.Place
	}
	if v.Source != "" {
		all[factSource] = v.Source
	}
	if v.Kind != "" {
		all[factKind] = v.Kind
	}
	if v.Maker == MakerRun {
		all[FactPrefix+"run"] = v.Run
		all[FactPrefix+"step"] = v.Step
	}
	return all
}

// MakerName names the maker of the revision in one word: person, or
// <run>/<step> for a revision that a step of a run wrote.
func (v Revision) MakerName() string {
	if v.Maker == MakerRun {
		return v.Run + "/" + v.Step
	}
	return v.Maker
}

// Entry is one row of the journal.
type Entry struct {
	Seq   int64
	RunID string
	Time  string
	Event string
	Step  string
	Attrs json.RawMessage
	Body  json.RawMessage
}

// Store holds the runs and the journal. Begin, Retry, Finish, Answer,
// Abandon and EndStopped are one transaction each, so a change of state and its record land
// together (principle 4).
type Store interface {
	// CreateRun writes the run's row and its start record, which holds what
	// each bound memory holds, the pinned module references and digests of a
	// manifest workflow run, and for a run with a snapshot the workflow that
	// it learns from and the digest of its frozen file. In the same
	// transaction it adds a revision for each artifact that the run takes in.
	CreateRun(Run) error
	// Requeue runs once at startup. A run found running had an open launch
	// when the kernel stopped. That launch has failed, and the run is ready
	// again. A run found stopping got a stop request that no kernel acted
	// on, and it ends as abandoned as EndStopped ends it, with no launch.
	Requeue() error
	// NextReady returns the oldest ready run, with its bound memory. It
	// passes over the runs whose ids are in skip.
	NextReady(skip ...string) (Run, bool, error)
	// Bundle builds the step's input from the store alone.
	Bundle(Run) ([]byte, error)
	// WriteSnapshotFolder writes the snapshot of the run as a folder at
	// dir, from the frozen file that the run start record names. The kernel
	// calls it for each launch of a step that names a snapshot argument.
	WriteSnapshotFolder(run Run, dir string) error
	// Begin writes the start record, sets the status to running and counts
	// the launch.
	Begin(run Run, bundle []byte) error
	// OpenInner writes the start record of a workflow step and what each of
	// its inner runs gets, and sets the status to inside.
	OpenInner(run Run, bundle []byte, inputs []json.RawMessage) error
	// NextInside returns the oldest run that is inside and has something to
	// do: an inner run to start, or the step to end.
	NextInside() (Run, bool, error)
	// StartInner starts the inner runs of the current visit that may start
	// now, each exactly once, and returns every inner run of the visit.
	StartInner(run Run) ([]InnerRun, error)
	// Journal returns the records of a run in order.
	Journal(run string) ([]Entry, error)
	// Retry records why a launch failed and makes the run ready again.
	Retry(run Run, reason string) error
	// CutLaunch does the same for a launch that the stop of this kernel cut.
	CutLaunch(run Run) error
	// Finish writes the end record, adds a revision for each artifact of the
	// step, of the run's own artifact or of the project artifact of the
	// memory it names, and moves the run to its next state.
	Finish(run Run, rec Record, state string, status Status, visits map[string]int) error
	// AnswerGate records the answer of a gate through the method that gave
	// it, and applies Next to it. It returns the ids of the rows given.
	AnswerGate(run string, a GateAnswer) ([]string, error)
	// PassGate writes the answer of the gate that is switched off and at
	// which the run stands, and applies Next to it.
	PassGate(run Run) error
	// Hold makes a ready run that goes on from an earlier one wait before the
	// step at which it stands, because the step may change something outside.
	Hold(run Run) error
	// Abandon ends a ready, waiting or inside run as abandoned at a person's
	// request, with an end record that names who asked and the reason, ends
	// its inner runs in the same way, and
	// gives a running run a stop request, which sets it to stopping. It
	// returns the run's new status.
	Abandon(run, by, reason string) (Status, error)
	// EndStopped ends a stopping run as abandoned, with an end record that
	// names who asked and the reason of its stop request.
	EndStopped(run string) error
	// Get returns one run. The loop reads the status of a run with it
	// during the run's launch.
	Get(id string) (Run, bool, error)
}
