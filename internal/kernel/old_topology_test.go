package kernel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// The tests of slice S6 of the change slot-to-memory: a run stored before
// the rename keeps the memory that its topology declares. Before the
// rename, the kernel copied the topology onto the run with the key slots in
// place of memory, so the runs table holds such topologies. A test builds a
// run made before the rename by writing its stored topology in that old
// form, as a kernel before the rename wrote it.

// lessonsMemory is the declared memory of every topology of these tests,
// as a reader must return it.
var lessonsMemory = map[string]MemoryDecl{
	"recall": {Description: "Lessons.", Write: true},
}

// oldTopology is the stored form of a one-step topology as a kernel before
// the rename wrote it into the runs table: the steps as a list, and the
// declared memory under the key slots.
const oldTopology = `{"schema":"loom.workflow/v1","name":"recall","entry":"distill",` +
	`"steps":[{"id":"distill","kind":"agent","module":"./modules/distill","on":{"done":"deliver"}}],` +
	`"slots":{"recall":{"description":"Lessons.","write":true}}}`

// oneStep is the manifest of a run whose stored topology a test replaces.
// It declares no memory, so the stored text alone decides what a read of
// the run declares.
const oneStep = `{
  "schema": "loom.workflow/v1",
  "name": "recall",
  "entry": "distill",
  "steps": {
    "distill": {"kind": "agent", "module": "./modules/distill", "on": {"done": "deliver"}}
  }
}`

// storeTopology writes the text of a run's stored topology in the runs
// table, as a kernel of another version wrote it.
func storeTopology(t *testing.T, store *SQLite, runID, text string) {
	t.Helper()
	res, err := store.db.Exec(`UPDATE runs SET topology = ? WHERE id = ?`, text, runID)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("wrote the topology of %d runs (err %v), want 1", n, err)
	}
}

// storedRun creates a ready run of oneStep and replaces its stored topology
// with text.
func storedRun(t *testing.T, store *SQLite, text string) Run {
	t.Helper()
	r := NewRun(NewRunID(), "module", "digest", topology(t, oneStep), []byte(`{"question": "why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	storeTopology(t, store, r.ID, text)
	return r
}

// readers are the reads of a stored run: the one of a person (Get), the
// list (List), and the one of the kernel before a launch (NextReady).
var readers = map[string]func(t *testing.T, store *SQLite, id string) Run{
	"Get": func(t *testing.T, store *SQLite, id string) Run {
		t.Helper()
		r, ok, err := store.Get(id)
		if err != nil || !ok {
			t.Fatalf("Get(%s): found %v, err %v", id, ok, err)
		}
		return r
	},
	"List": func(t *testing.T, store *SQLite, id string) Run {
		t.Helper()
		runs, err := store.List()
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range runs {
			if r.ID == id {
				return r
			}
		}
		t.Fatalf("List holds no run %s", id)
		return Run{}
	},
	"NextReady": func(t *testing.T, store *SQLite, id string) Run {
		t.Helper()
		r, ok, err := store.NextReady()
		if err != nil || !ok || r.ID != id {
			t.Fatalf("NextReady: run %q, found %v, err %v, want run %s", r.ID, ok, err, id)
		}
		return r
	},
}

func TestAnOldTopologyDeclaresTheMemoryOfItsKeySlots(t *testing.T) {
	// Scenario: A stored topology with the key slots declares its memory
	// Fails when: a read of a run stored before the rename takes only the
	// key memory, so the run declares no memory, or a memory without its
	// description or its write.
	for name, read := range readers {
		t.Run(name, func(t *testing.T) {
			store := openTestSQLite(t)
			r := storedRun(t, store, oldTopology)

			got := read(t, store, r.ID).Topology.Memory

			if !reflect.DeepEqual(got, lessonsMemory) {
				t.Errorf("the run declares the memory %+v, want %+v", got, lessonsMemory)
			}
		})
	}
}

func TestANewTopologyDeclaresTheMemoryOfItsKeyMemory(t *testing.T) {
	// Scenario: A stored topology with the key memory reads as before
	// Fails when: the read of the old key replaces the read of the key
	// memory, so a run stored after the rename declares no memory.
	store := openTestSQLite(t)
	r := storedRun(t, store, strings.Replace(oldTopology, `"slots":`, `"memory":`, 1))

	got := readers["Get"](t, store, r.ID).Topology.Memory

	if !reflect.DeepEqual(got, lessonsMemory) {
		t.Errorf("the run declares the memory %+v, want %+v", got, lessonsMemory)
	}
}

func TestATopologyWithBothKeysDeclaresTheMemoryOfItsKeyMemory(t *testing.T) {
	// Scenario: A stored topology with both keys reads the key memory
	// Fails when: the read takes slots although the topology holds memory,
	// or merges the two keys, so the run declares the memory notes.
	const both = `{"schema":"loom.workflow/v1","name":"recall","entry":"distill",` +
		`"steps":[{"id":"distill","kind":"agent","module":"./modules/distill","on":{"done":"deliver"}}],` +
		`"memory":{"recall":{"description":"Lessons.","write":true}},` +
		`"slots":{"notes":{"description":"Notes."}}}`
	store := openTestSQLite(t)
	r := storedRun(t, store, both)

	got := readers["Get"](t, store, r.ID).Topology.Memory

	if !reflect.DeepEqual(got, lessonsMemory) {
		t.Errorf("the run declares the memory %+v, want %+v", got, lessonsMemory)
	}
}

func TestATopologyWithNeitherKeyDeclaresNoMemory(t *testing.T) {
	// Scenario: A stored topology with neither key declares no memory
	// Fails when: the read of the old key gives a topology with no memory
	// a memory, empty or not.
	neither := strings.Replace(oldTopology, `,"slots":{"recall":{"description":"Lessons.","write":true}}`, ``, 1)
	if strings.Contains(neither, "slots") {
		t.Fatalf("the test topology still holds slots: %s", neither)
	}
	store := openTestSQLite(t)
	r := storedRun(t, store, neither)

	got := readers["Get"](t, store, r.ID).Topology.Memory

	if len(got) != 0 {
		t.Errorf("the run declares the memory %+v, want none", got)
	}
}

func TestAnOldTopologyIsWrittenBackWithTheKeyMemoryOnly(t *testing.T) {
	// Scenario: A topology read from slots is written with the key memory
	// Fails when: a run created from the topology of an old run is stored
	// with no declared memory, or with the key slots.
	store := openTestSQLite(t)
	old := storedRun(t, store, oldTopology)
	r := readers["Get"](t, store, old.ID)
	r.ID = NewRunID()
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}

	var text string
	if err := store.db.QueryRow(`SELECT topology FROM runs WHERE id = ?`, r.ID).Scan(&text); err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &keys); err != nil {
		t.Fatal(err)
	}
	var memory map[string]MemoryDecl
	if raw, ok := keys["memory"]; ok {
		if err := json.Unmarshal(raw, &memory); err != nil {
			t.Fatal(err)
		}
	}

	if _, ok := keys["slots"]; ok || !reflect.DeepEqual(memory, lessonsMemory) {
		t.Errorf("the topology is stored as %s, want the memory %+v under memory and no key slots", text, lessonsMemory)
	}
}

// recallManifest is the recall workflow with no snapshot: distill writes
// the lessons through the memory recall, and the gate review sends the run
// back to distill on revise.
const recallManifest = `{
  "schema": "loom.workflow/v1",
  "name": "recall",
  "entry": "distill",
  "steps": {
    "distill": {"kind": "agent", "module": "./modules/distill", "max_visits": 3, "on": {"done": "review"}},
    "review": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "deliver", "revise": "distill"}}
  },
  "memory": {"recall": {"description": "Lessons.", "write": true}}
}`

// oldRecall is recallManifest in the stored form of a kernel before the
// rename: the steps as a list, and the memory under the key slots.
const oldRecall = `{"schema":"loom.workflow/v1","name":"recall","entry":"distill","steps":[` +
	`{"id":"distill","kind":"agent","module":"./modules/distill","max_visits":3,"on":{"done":"review"}},` +
	`{"id":"review","kind":"gate","answers":["approve","revise"],"on":{"approve":"deliver","revise":"distill"}}],` +
	`"slots":{"recall":{"description":"Lessons.","write":true}}}`

// writesLessons is the envelope of a distill launch: lessons.json, written
// through the memory recall.
func writesLessons(t *testing.T) reply {
	t.Helper()
	out, err := json.Marshal(Envelope{
		Outcome: Done,
		Output:  json.RawMessage(`{"draft": "lessons"}`),
		Artifacts: []Artifact{{
			Name: "lessons.json", MediaType: "application/json",
			Content: `{"lessons":[],"links":[],"set_aside":[]}`,
			Why:     "the lessons of the run", Memory: "recall",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return reply{out: string(out)}
}

func TestAWaitingRunMadeBeforeTheRenameGoesOn(t *testing.T) {
	// Scenario: A waiting run made before the rename goes on
	// Fails when: the kernel reads the stored topology of the run as
	// declaring no memory, so the write check refuses lessons.json after
	// the gate is answered, the launch is retried and the run ends as
	// invalid with no new revision of its lessons.
	top := topology(t, recallManifest)
	h := newHarness(t, top, map[string][]reply{"distill": {writesLessons(t)}})
	bound, err := h.store.BindMemory(top, "recall", "deep-research-lessons", 0)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRun(NewRunID(), "module", "digest", top, []byte(`{"question": "deep-research"}`))
	r.Memory = map[string]BoundMemory{"recall": bound}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(r.ID, Waiting, "review")
	storeTopology(t, h.store, r.ID, oldRecall)

	h.answer(r.ID, "revise", "")
	h.drain()

	revs, err := h.store.Revisions("deep-research-lessons")
	if err != nil {
		t.Fatal(err)
	}
	got := h.get(r.ID)
	if len(revs) != 2 || revs[1].Run != r.ID || got.Status != Waiting || got.State != "review" {
		t.Errorf("the run is %s at %s with %d revisions of its lessons, want waiting at review with 2\njournal: %v\nretries: %v",
			got.Status, got.State, len(revs), h.events(r.ID), retryReasons(t, h.store, r.ID))
	}
}

// retryReasons returns the reason of each retry record of a run, so that a
// failure shows why a launch was refused.
func retryReasons(t *testing.T, store *SQLite, runID string) []string {
	t.Helper()
	entries, err := store.Journal(runID)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.Event != EventRetry {
			continue
		}
		var body struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			t.Fatal(err)
		}
		out = append(out, body.Reason)
	}
	return out
}
