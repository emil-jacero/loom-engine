package kernel

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// The tests of slice S4 of the change slot-to-memory: a run made before the
// rename keeps its bound memory. Before the rename, the kernel wrote what a
// run bound under the key slots of its run start record, and the journal
// keeps that record for good. A test builds such a run by writing its run
// start record in that old form, as a kernel before the rename wrote it.

// The two revisions of team-lessons in these tests, as a person wrote them.
const (
	oldLessonsOne = `{"lessons":[{"id":"lesson-1","text":"Name the source of each claim."}]}`
	oldLessonsTwo = `{"lessons":[{"id":"lesson-2","text":"Prefer a primary source to a summary of it."}]}`
)

// gatedManifest reads the memory recall, without write. Its step write
// comes after the gate plan.
const gatedManifest = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "write", "revise": "scope"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  },
  "memory": {"recall": {"description": "Lessons."}}
}`

// gatedWriteManifest is gatedManifest with write on the memory recall, as
// a run of recall binds it: its step write writes the next revision.
const gatedWriteManifest = `{
  "schema": "loom.workflow/v1",
  "name": "deep-research",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "max_visits": 3, "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "revise"], "on": {"approve": "write", "revise": "scope"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  },
  "memory": {"recall": {"description": "Lessons.", "write": true}}
}`

// byPersonIn adds a revision of a project artifact that a person made, with
// this content, and returns its digest.
func byPersonIn(t *testing.T, store *SQLite, artifact, content string) string {
	t.Helper()
	digest, err := store.Artifacts.Put([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddPersonRevision(Revision{Artifact: artifact, Digest: digest, MediaType: "application/json", Why: "a person wrote it"}); err != nil {
		t.Fatal(err)
	}
	return digest
}

// moveKey returns a JSON object with its top-level key from renamed to
// the key to, as a kernel before the rename wrote it.
func moveKey(t *testing.T, text []byte, from, to string) []byte {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(text, &m); err != nil {
		t.Fatal(err)
	}
	if v, ok := m[from]; ok {
		delete(m, from)
		m[to] = v
	}
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// setRunStart rewrites the body of the run start record of a run in the
// journal: set gives each named key its JSON value, and a nil value removes
// the key. It writes the record as a kernel of another version wrote it.
func setRunStart(t *testing.T, store *SQLite, runID string, set map[string]json.RawMessage) {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.Unmarshal(runStartEntry(t, store, runID).Body, &body); err != nil {
		t.Fatal(err)
	}
	for k, v := range set {
		if v == nil {
			delete(body, k)
			continue
		}
		body[k] = v
	}
	text, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	res, err := store.db.Exec(`UPDATE journal SET body = ? WHERE run_id = ? AND event = ?`, string(text), runID, EventRunStart)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("wrote %d run start records (err %v), want 1", n, err)
	}
}

// asOldRun rewrites the run start record and the stored topology of a run
// in the form of a kernel before the rename: the bound memory and the
// declared memory each under the key slots.
func asOldRun(t *testing.T, store *SQLite, r Run) {
	t.Helper()
	entry := runStartEntry(t, store, r.ID)
	var body map[string]json.RawMessage
	if err := json.Unmarshal(entry.Body, &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["memory"]; !ok {
		t.Fatalf("the run start record of %s holds no key memory to move: %s", r.ID, entry.Body)
	}
	setRunStart(t, store, r.ID, map[string]json.RawMessage{"memory": nil, "slots": body["memory"]})
	topo, err := json.Marshal(r.Topology)
	if err != nil {
		t.Fatal(err)
	}
	storeTopology(t, store, r.ID, string(moveKey(t, topo, "memory", "slots")))
}

// boundJSON is the JSON of one bound memory as a run start record holds it.
func boundJSON(t *testing.T, m map[string]BoundMemory) json.RawMessage {
	t.Helper()
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// launchBundle returns the bundle that the kernel handed the last launch of
// the module, as a JSON object.
func launchBundle(t *testing.T, h *harness, module string) map[string]json.RawMessage {
	t.Helper()
	for i := len(h.runner.calls) - 1; i >= 0; i-- {
		if h.runner.calls[i].function != module {
			continue
		}
		var b map[string]json.RawMessage
		if err := json.Unmarshal([]byte(h.runner.calls[i].bundle), &b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	t.Fatalf("no launch of %s: %+v", module, h.runner.calls)
	return nil
}

// bundledMemory is a bound memory in a bundle.
type bundledMemory struct {
	Artifact string `json:"artifact"`
	Revision int    `json:"revision"`
	Digest   string `json:"digest"`
	Content  string `json:"content"`
}

// memoryOfBundle returns the field memory of a bundle, and whether the
// bundle holds it.
func memoryOfBundle(t *testing.T, b map[string]json.RawMessage) (map[string]bundledMemory, bool) {
	t.Helper()
	raw, ok := b["memory"]
	if !ok {
		return nil, false
	}
	var m map[string]bundledMemory
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("the field memory of the bundle is no map of memories: %v\n%s", err, raw)
	}
	return m, true
}

// waitingOldRun creates a run of the manifest that binds the memory recall
// to revision 1 of team-lessons, serves it to its gate plan, and then
// rewrites it as a run made before the rename. It returns the digest of
// revision 1.
func waitingOldRun(t *testing.T, h *harness) (Run, string) {
	t.Helper()
	digest := byPersonIn(t, h.store, "team-lessons", oldLessonsOne)
	top := h.runner.top
	bound, err := h.store.BindMemory(top, "recall", "team-lessons", 0)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRun(NewRunID(), "module", "digest", top, []byte(`{"question": "why is the sky blue?"}`))
	r.Memory = map[string]BoundMemory{"recall": bound}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	h.expect(r.ID, Waiting, "plan")
	asOldRun(t, h.store, r)
	return r, digest
}

func TestAWaitingRunWhoseStartRecordHoldsSlotsGoesOnWithItsMemory(t *testing.T) {
	// Scenario: A waiting run made before the rename goes on
	// Fails when: the kernel reads the bound memory of a run only from the
	// key memory of its run start record, so the step after the gate gets a
	// bundle with no field memory, or one without the content of revision 1.
	top := topology(t, gatedManifest)
	h := newHarness(t, top, map[string][]reply{
		"scope": {ok(`{"plan": "the plan"}`)},
		"write": {ok(`{"report": "the report"}`)},
	})
	r, digest := waitingOldRun(t, h)

	h.answer(r.ID, "approve", "")
	h.drain()

	got, present := memoryOfBundle(t, launchBundle(t, h, "write"))
	want := map[string]bundledMemory{"recall": {Artifact: "team-lessons", Revision: 1, Digest: digest, Content: oldLessonsOne}}
	if !present || !reflect.DeepEqual(got, want) {
		t.Errorf("the bundle of write holds the memory %+v (field present: %v), want %+v", got, present, want)
	}
}

func TestAWaitingRunWhoseStartRecordHoldsSlotsWritesThroughItsMemory(t *testing.T) {
	// Scenario: A waiting run made before the rename goes on
	// Fails when: the kernel reads the bound memory of a run only from the
	// key memory of its run start record, so the write check finds the
	// memory recall unbound, refuses lessons.json after the gate is
	// answered, and the run adds no revision of team-lessons.
	top := topology(t, gatedWriteManifest)
	h := newHarness(t, top, map[string][]reply{
		"scope": {ok(`{"plan": "the plan"}`)},
		"write": {writesLessons(t)},
	})
	r, _ := waitingOldRun(t, h)

	h.answer(r.ID, "approve", "")
	h.drain()

	revs, err := h.store.Revisions("team-lessons")
	if err != nil {
		t.Fatal(err)
	}
	got := h.get(r.ID)
	if len(revs) != 2 || revs[1].Run != r.ID || got.Status != Delivered {
		t.Errorf("the run is %s at %s with %d revisions of team-lessons, want delivered with 2, the second by the run\njournal: %v\nretries: %v",
			got.Status, got.State, len(revs), h.events(r.ID), retryReasons(t, h.store, r.ID))
	}
}

// keysOfStart holds the two keys of a run start record that a test of the
// rule sets, each as a JSON value or nil for no key.
type keysOfStart struct {
	memory, slots json.RawMessage
}

func TestTheBundleReadsTheBoundMemoryFromMemoryOrElseSlots(t *testing.T) {
	// Scenario: A waiting run made before the rename goes on
	// Fails when: the bundle takes the bound memory from slots although the
	// run start record holds memory, merges the two keys, misses slots when
	// the record holds no memory, or gives a run with neither key a memory.
	store := openTestSQLite(t)
	one := byPersonIn(t, store, "team-lessons", oldLessonsOne)
	two := byPersonIn(t, store, "team-lessons", oldLessonsTwo)
	recallOne := boundJSON(t, map[string]BoundMemory{"recall": {Artifact: "team-lessons", Revision: 1, Digest: one}})
	recallTwo := boundJSON(t, map[string]BoundMemory{"recall": {Artifact: "team-lessons", Revision: 2, Digest: two}})
	notesOne := boundJSON(t, map[string]BoundMemory{"notes": {Artifact: "team-lessons", Revision: 1, Digest: one}})
	wantOne := map[string]bundledMemory{"recall": {Artifact: "team-lessons", Revision: 1, Digest: one, Content: oldLessonsOne}}
	wantTwo := map[string]bundledMemory{"recall": {Artifact: "team-lessons", Revision: 2, Digest: two, Content: oldLessonsTwo}}

	for _, c := range []struct {
		name string
		keys keysOfStart
		want map[string]bundledMemory // nil: the bundle holds no field memory
	}{
		{"only memory", keysOfStart{memory: recallOne}, wantOne},
		{"only slots", keysOfStart{slots: recallOne}, wantOne},
		{"both, memory wins", keysOfStart{memory: recallTwo, slots: notesOne}, wantTwo},
		{"an empty memory and slots, the empty memory wins", keysOfStart{memory: json.RawMessage(`{}`), slots: recallOne}, nil},
		{"neither", keysOfStart{}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := NewRun(NewRunID(), "module", "digest", topology(t, gatedManifest), []byte(`{"question": "why?"}`))
			if err := store.CreateRun(r); err != nil {
				t.Fatal(err)
			}
			setRunStart(t, store, r.ID, map[string]json.RawMessage{"memory": c.keys.memory, "slots": c.keys.slots})
			text, err := store.Bundle(r)
			if err != nil {
				t.Fatal(err)
			}
			var b map[string]json.RawMessage
			if err := json.Unmarshal(text, &b); err != nil {
				t.Fatal(err)
			}

			got, present := memoryOfBundle(t, b)

			switch {
			case c.want == nil && present:
				t.Errorf("the bundle holds the memory %+v, want no field memory", got)
			case c.want != nil && !reflect.DeepEqual(got, c.want):
				t.Errorf("the bundle holds the memory %+v (field present: %v), want %+v", got, present, c.want)
			}
		})
	}
}

// frozenRunsOf freezes the snapshot of deep-research in the store and
// returns each run of its frozen file by its id, as JSON objects.
func frozenRunsOf(t *testing.T, store *SQLite) map[string]map[string]json.RawMessage {
	t.Helper()
	ref, found, err := store.Freeze("deep-research", nil)
	if err != nil || !found {
		t.Fatalf("Freeze: found %v, err %v", found, err)
	}
	text, err := os.ReadFile(store.Artifacts.Path(ref.Digest))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Runs []map[string]json.RawMessage `json:"runs"`
	}
	if err := json.Unmarshal(text, &f); err != nil {
		t.Fatalf("the frozen file is no JSON object with runs: %v\n%s", err, text)
	}
	runs := map[string]map[string]json.RawMessage{}
	for _, r := range f.Runs {
		var id string
		if err := json.Unmarshal(r["id"], &id); err != nil {
			t.Fatal(err)
		}
		runs[id] = r
	}
	return runs
}

// mustListUnderMemory checks that a run of a frozen file lists this bound
// memory under the key memory, and holds no key slots.
func mustListUnderMemory(t *testing.T, run map[string]json.RawMessage, want map[string]BoundMemory) {
	t.Helper()
	if _, ok := run["slots"]; ok {
		t.Errorf("the run is listed with the key slots: %s", run["slots"])
	}
	raw, ok := run["memory"]
	if !ok {
		t.Fatalf("the run is listed with no key memory: %v", run)
	}
	var got map[string]BoundMemory
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("the key memory of the run is no map of memories: %v\n%s", err, raw)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the run is listed with the memory %+v, want %+v", got, want)
	}
}

// startedRun creates a run of deep-research and rewrites the two keys of
// its run start record.
func startedRun(t *testing.T, store *SQLite, keys keysOfStart) string {
	t.Helper()
	r := NewRun(NewRunID(), "module", "digest", topology(t, gatedManifest), []byte(`{"question": "why?"}`))
	if err := store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	setRunStart(t, store, r.ID, map[string]json.RawMessage{"memory": keys.memory, "slots": keys.slots})
	return r.ID
}

func TestASnapshotListsTheBoundMemoryOfAnOldRun(t *testing.T) {
	// Scenario: A snapshot lists the bound memory of an old run
	// Fails when: the frozen file lists a run whose run start record holds
	// slots with no bound memory, or lists it under the key slots.
	store := openTestSQLite(t)
	digest := byPersonIn(t, store, "team-lessons", oldLessonsOne)
	recall := map[string]BoundMemory{"recall": {Artifact: "team-lessons", Revision: 1, Digest: digest}}
	old := startedRun(t, store, keysOfStart{slots: boundJSON(t, recall)})

	runs := frozenRunsOf(t, store)

	mustListUnderMemory(t, runs[old], recall)
}

func TestAFrozenFileListsTheBoundMemoryOfEveryRunUnderMemory(t *testing.T) {
	// Scenario: A snapshot lists the bound memory of an old run
	// Fails when: the frozen file lists a run under the key slots, takes
	// slots although the run start record holds memory, merges the two
	// keys, or gives a run with neither key a memory.
	store := openTestSQLite(t)
	one := byPersonIn(t, store, "team-lessons", oldLessonsOne)
	two := byPersonIn(t, store, "team-lessons", oldLessonsTwo)
	recallOne := map[string]BoundMemory{"recall": {Artifact: "team-lessons", Revision: 1, Digest: one}}
	recallTwo := map[string]BoundMemory{"recall": {Artifact: "team-lessons", Revision: 2, Digest: two}}
	notesOne := map[string]BoundMemory{"notes": {Artifact: "team-lessons", Revision: 1, Digest: one}}

	cases := []struct {
		name string
		keys keysOfStart
		want map[string]BoundMemory
	}{
		{"only memory", keysOfStart{memory: boundJSON(t, recallOne)}, recallOne},
		{"only slots", keysOfStart{slots: boundJSON(t, recallOne)}, recallOne},
		{"both, memory wins", keysOfStart{memory: boundJSON(t, recallTwo), slots: boundJSON(t, notesOne)}, recallTwo},
		{"an empty memory and slots, the empty memory wins", keysOfStart{memory: json.RawMessage(`{}`), slots: boundJSON(t, recallOne)}, map[string]BoundMemory{}},
		{"neither", keysOfStart{}, map[string]BoundMemory{}},
	}
	ids := make([]string, len(cases))
	for i, c := range cases {
		ids[i] = startedRun(t, store, c.keys)
	}

	runs := frozenRunsOf(t, store)

	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mustListUnderMemory(t, runs[ids[i]], c.want)
		})
	}
}

func TestANewRunIsWrittenWithTheKeyMemory(t *testing.T) {
	// Scenario: A new run is written with the new key
	// Fails when: the run start record of a new run holds the key slots, or
	// a run that binds the memory recall holds it under no key memory.
	// Guard: S1 writes the key memory; this test keeps the rule.
	store := openTestSQLite(t)
	digest := byPersonIn(t, store, "team-lessons", oldLessonsOne)
	recall := map[string]BoundMemory{"recall": {Artifact: "team-lessons", Revision: 1, Digest: digest}}

	for _, c := range []struct {
		name  string
		bound map[string]BoundMemory
	}{
		{"a run that binds the memory recall", recall},
		{"a run that binds no memory", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := NewRun(NewRunID(), "module", "digest", topology(t, gatedManifest), []byte(`{"question": "why?"}`))
			r.Memory = c.bound
			if err := store.CreateRun(r); err != nil {
				t.Fatal(err)
			}

			var body map[string]json.RawMessage
			if err := json.Unmarshal(runStartEntry(t, store, r.ID).Body, &body); err != nil {
				t.Fatal(err)
			}

			if _, ok := body["slots"]; ok {
				t.Errorf("the run start record holds the key slots: %s", body["slots"])
			}
			if c.bound == nil {
				return
			}
			var got map[string]BoundMemory
			if raw, ok := body["memory"]; ok {
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatal(err)
				}
			}
			if !reflect.DeepEqual(got, c.bound) {
				t.Errorf("the run start record holds the memory %+v under memory, want %+v", got, c.bound)
			}
		})
	}
}
