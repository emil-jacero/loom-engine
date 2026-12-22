package kernel

import (
	"encoding/json"
	"strings"
	"testing"
)

// The tests of slice S2 of the change slot-to-memory: an artifact of an
// envelope that names a memory in its field memory adds the next revision
// of the project artifact that the run bound to that memory, and the end
// record of the step names the memory.

// writeManifest declares the memory recall with write and the memory
// reference without it. Its one step scope goes on to deliver.
const writeManifest = `{
  "schema": "loom.workflow/v1",
  "name": "writes",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  },
  "memory": {
    "recall": {"description": "The lessons that a run reads and writes.", "write": true},
    "reference": {"description": "A text that a run only reads."}
  }
}`

// The content and the why of the artifact that the step writes through the
// memory recall.
const (
	writtenLessons = `{"lessons":[{"id":"lesson-1","text":"Name the source of each figure."}],"links":[],"set_aside":[]}`
	writtenWhy     = "Distilled from the feedback on the run about the sky."
)

// throughMemory is the done envelope of a launch whose artifacts are given
// as JSON objects. The envelope is written as a step writes it, so the
// field memory is the one of the wire, whatever the Go names are.
func throughMemory(arts ...string) reply {
	return reply{out: `{"outcome": "done", "output": {"draft": "lessons"}, "artifacts": [` + strings.Join(arts, ", ") + `]}`}
}

// lessonsThrough is lessons.json, written through the memory recall.
const lessonsThrough = `{"name": "lessons.json", "media_type": "application/json", "content": ` +
	`"{\"lessons\":[{\"id\":\"lesson-1\",\"text\":\"Name the source of each figure.\"}],\"links\":[],\"set_aside\":[]}", ` +
	`"why": "Distilled from the feedback on the run about the sky.", "memory": "recall"}`

// reviewOwn is review.md, an artifact of the run's own, with no memory.
const reviewOwn = `{"name": "review.md", "media_type": "text/markdown", "content": "# Review\n", ` +
	`"why": "The review text of the draft."}`

// writeRun creates a run of writeManifest whose memory recall is bound to
// the project artifact name, at its newest revision that counts, and
// drains the kernel. scope returns lessons, then done.
func writeRun(t *testing.T, name string, before int, lessons reply) (*harness, Run) {
	t.Helper()
	top := topology(t, writeManifest)
	h := newHarness(t, top, map[string][]reply{"scope": {lessons}})
	for i := 1; i <= before; i++ {
		digest, err := h.kernel.Artifacts.Put([]byte("revision " + string(rune('0'+i))))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.store.AddPersonRevision(Revision{Artifact: name, Digest: digest, MediaType: "application/json", Why: "a person wrote it"}); err != nil {
			t.Fatal(err)
		}
	}
	bound, err := h.store.BindMemory(top, "recall", name, 0)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRun(NewRunID(), "module", "digest", top, []byte(`{"question": "why is the sky blue?"}`))
	r.Memory = map[string]BoundMemory{"recall": bound}
	if err := h.store.CreateRun(r); err != nil {
		t.Fatal(err)
	}
	h.drain()
	return h, r
}

// revisionsOf returns the revisions of an artifact.
func revisionsOf(t *testing.T, h *harness, artifact string) []Revision {
	t.Helper()
	revs, err := h.store.Revisions(artifact)
	if err != nil {
		t.Fatal(err)
	}
	return revs
}

func TestAStepWritesTheNextRevisionThroughItsMemory(t *testing.T) {
	// Scenario: A step writes the next revision
	// Fails when: an artifact that names the memory recall in its field
	// memory adds no revision 3 of team-lessons with the run, the step
	// scope and the why of the artifact, or adds a revision of the run's
	// own lessons.json in its place.
	h, r := writeRun(t, "team-lessons", 2, throughMemory(lessonsThrough))
	digest, err := h.kernel.Artifacts.Put([]byte(writtenLessons))
	if err != nil {
		t.Fatal(err)
	}

	revs := revisionsOf(t, h, "team-lessons")
	own := revisionsOf(t, h, r.ID+"/lessons.json")

	if len(revs) != 3 {
		t.Fatalf("team-lessons has %d revisions, want 3; the run's own lessons.json has %d\njournal: %v\nretries: %v",
			len(revs), len(own), h.events(r.ID), retryReasons(t, h.store, r.ID))
	}
	got := revs[2]
	if got.Number != 3 || got.Maker != MakerRun || got.Run != r.ID || got.Step != "scope" || got.Why != writtenWhy || got.Digest != digest {
		t.Errorf("revision 3 is %+v, want number 3 by the run %s, step scope, why %q, digest %s", got, r.ID, writtenWhy, digest)
	}
	if len(own) != 0 {
		t.Errorf("the run's own lessons.json has %d revisions, want none", len(own))
	}
}

func TestTheFirstWriteThroughAMemoryMakesTheProjectArtifact(t *testing.T) {
	// Scenario: The first write makes the project artifact
	// Fails when: a write through the memory recall, bound to a name with
	// no revision, makes no project artifact new-lessons with revision 1.
	h, r := writeRun(t, "new-lessons", 0, throughMemory(lessonsThrough))

	revs := revisionsOf(t, h, "new-lessons")

	if len(revs) != 1 || revs[0].Number != 1 || revs[0].Run != r.ID {
		t.Errorf("new-lessons has the revisions %+v, want revision 1 by the run %s\nretries: %v", revs, r.ID, retryReasons(t, h.store, r.ID))
	}
}

func TestAStepWithAnArtifactThroughAMemoryAndOneOfItsOwnAddsOneRevisionForEach(t *testing.T) {
	// Scenario: A step that returns several artifacts adds one revision for each
	// Fails when: lessons.json, which names the memory recall, adds a
	// revision of the run's own lessons.json in place of revision 3 of
	// team-lessons, or review.md, which names no memory, adds no revision
	// 1 of the run's own review.md.
	h, r := writeRun(t, "team-lessons", 2, throughMemory(lessonsThrough, reviewOwn))

	got := map[string]int{
		"team-lessons":         len(revisionsOf(t, h, "team-lessons")),
		r.ID + "/lessons.json": len(revisionsOf(t, h, r.ID+"/lessons.json")),
		r.ID + "/review.md":    len(revisionsOf(t, h, r.ID+"/review.md")),
	}
	want := map[string]int{"team-lessons": 3, r.ID + "/lessons.json": 0, r.ID + "/review.md": 1}

	for name, n := range want {
		if got[name] != n {
			t.Errorf("%s has %d revisions, want %d (all: %v)", name, got[name], n, got)
		}
	}
}

// endArtifacts returns the artifacts of the end record of the step scope,
// by name, each as the JSON object that the journal holds.
func endArtifacts(t *testing.T, h *harness, runID string) map[string]map[string]any {
	t.Helper()
	entries, err := h.store.Journal(runID)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for _, e := range entries {
		if e.Event != EventStepEnd || e.Step != "scope" {
			continue
		}
		var body struct {
			Artifacts []map[string]any `json:"artifacts"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			t.Fatal(err)
		}
		for _, a := range body.Artifacts {
			name, _ := a["name"].(string)
			out[name] = a
		}
	}
	return out
}

func TestTheEndRecordNamesTheMemoryOfAnArtifactWrittenThroughIt(t *testing.T) {
	// Scenario: A step writes the next revision (Done when: the end record
	// names the memory)
	// Fails when: the end record of scope holds lessons.json with no field
	// memory recall, or with the old field slot.
	h, r := writeRun(t, "team-lessons", 2, throughMemory(lessonsThrough, reviewOwn))

	lessons := endArtifacts(t, h, r.ID)["lessons.json"]

	_, slot := lessons["slot"]
	if lessons["memory"] != "recall" || slot {
		t.Errorf("the end record holds lessons.json as %v, want the field memory recall and no field slot", lessons)
	}
}

func TestTheEndRecordNamesNoMemoryForAnArtifactOfTheRunsOwn(t *testing.T) {
	// Scenario: A step that returns several artifacts adds one revision for
	// each (the end record of the artifact of the run's own)
	// Fails when: the end record gives review.md, which names no memory, a
	// field memory or slot, or holds no review.md.
	h, r := writeRun(t, "team-lessons", 2, throughMemory(lessonsThrough, reviewOwn))

	review, ok := endArtifacts(t, h, r.ID)["review.md"]

	_, memory := review["memory"]
	_, slot := review["slot"]
	if !ok || memory || slot {
		t.Errorf("the end record holds review.md as %v (found %v), want it with no field memory and no field slot", review, ok)
	}
}

func TestCheckMemoryWrites(t *testing.T) {
	// Scenario: A memory without write fails the launch; A memory that the
	// run did not bind fails the launch (the rule: an envelope that names
	// any memory but a bound one with write is not valid, on both sides)
	// Fails when: an artifact with no memory, or with the bound memory
	// recall that has write, is refused; or an artifact that names a memory
	// without write, a memory that the run did not bind, or a memory that
	// the workflow does not declare is taken; or the error does not name
	// the memory, says slot, or does not say memory.
	top := topology(t, writeManifest)
	bound := map[string]BoundMemory{
		"recall":    {Artifact: "team-lessons", Revision: 2},
		"reference": {Artifact: "notes", Revision: 1},
	}
	onlyReference := map[string]BoundMemory{"reference": {Artifact: "notes", Revision: 1}}
	tests := []struct {
		name   string
		memory string
		bound  map[string]BoundMemory
		refuse bool
	}{
		{"an artifact with no memory is taken", "", bound, false},
		{"a bound memory with write is taken", "recall", bound, false},
		{"a memory without write is refused", "reference", bound, true},
		{"a memory that the run did not bind is refused", "recall", onlyReference, true},
		{"a memory that the workflow does not declare is refused", "notes", bound, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arts := []Artifact{{Name: "lessons.json", MediaType: "application/json", Content: "{}", Why: writtenWhy, Memory: tt.memory}}

			err := CheckMemoryWrites(arts, top, tt.bound)

			switch {
			case !tt.refuse && err != nil:
				t.Errorf("the artifact is refused: %v", err)
			case tt.refuse && err == nil:
				t.Errorf("the artifact that names the memory %s is taken", tt.memory)
			case tt.refuse && (!strings.Contains(err.Error(), tt.memory) || !strings.Contains(err.Error(), "memory") || strings.Contains(err.Error(), "slot")):
				t.Errorf("the error %q does not name the memory %s in memory words", err, tt.memory)
			}
		})
	}
}
