package kernel

import (
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
)

// The loop tests of slice S1 of the change run-inputs: the names question,
// prompt and snapshot of a run belong to Loom, so an envelope with an
// artifact that has one of them and names no memory is not valid. Each test
// runs the kernel loop with the fake runner on a real SQLite file. The runs
// here took in no artifact: the store made them with no question, prompt or
// snapshot to add. The runs that took in some are in
// cmd/loom/run_inputs_test.go.

// loomNames are the three names that belong to Loom.
var loomNames = []string{"question", "prompt", "snapshot"}

// byStepText is the content of each artifact of named.
const byStepText = "By the step."

// named is an artifact with this name that names no memory.
func named(name string) string {
	return `{"name": "` + name + `", "media_type": "text/plain", "content": "` + byStepText + `", "why": "The step returns it."}`
}

// namedThrough is an artifact with this name that names the memory recall.
func namedThrough(name string) string {
	return strings.TrimSuffix(named(name), "}") + `, "memory": "recall"}`
}

func TestAnArtifactWithANameOfLoomFailsTheLaunch(t *testing.T) {
	// Scenario: A step that returns one of the names fails the launch
	// Fails when: the kernel takes an envelope with an artifact named question, prompt or snapshot that names no memory, or the reason of the failed launch does not name the artifact or does not say that the name belongs to Loom
	for _, name := range loomNames {
		t.Run(name, func(t *testing.T) {
			h, r := factsRun(t, withArtifacts(reportWith(""), named(name)), withArtifacts(reportWith("")))

			reasons := retryReasons(t, h.store, r.ID)

			if len(reasons) != 1 {
				t.Fatalf("the run has the failed launches %q, want one\njournal: %v", reasons, h.events(r.ID))
			}
			for _, part := range []string{name, "belongs to Loom"} {
				if !strings.Contains(reasons[0], part) {
					t.Errorf("the reason %q does not hold %q", reasons[0], part)
				}
			}
			h.expect(r.ID, Delivered, "write")
		})
	}
}

func TestAnEnvelopeWithANameOfLoomStoresNoArtifact(t *testing.T) {
	// Scenario: A step that returns one of the names fails the launch
	// Fails when: an envelope with report.md and then an artifact named question, prompt or snapshot adds a revision of either one, or leaves the content of the named one in the artifact folder
	for _, name := range loomNames {
		t.Run(name, func(t *testing.T) {
			h, r := factsRun(t, withArtifacts(reportWith(""), named(name)), withArtifacts())

			for _, artifact := range []string{name, "report.md"} {
				if revs := revisionsOf(t, h, r.ID+"/"+artifact); len(revs) != 0 {
					t.Errorf("%s has %d revisions, want none", artifact, len(revs))
				}
			}
			path := h.kernel.Artifacts.Path(sha256Hex([]byte(byStepText)))
			if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the content of %s is stored at %s (err %v), want no such file", name, path, err)
			}
		})
	}
}

func TestASecondEnvelopeWithANameOfLoomEndsTheStepAsInvalid(t *testing.T) {
	// Scenario: A step that returns one of the names fails the launch (the rule: the launch fails as for every envelope that is not valid)
	// Fails when: a step that returns an artifact named question, prompt or snapshot twice is launched a third time, or does not end as invalid with its run abandoned
	for _, name := range loomNames {
		t.Run(name, func(t *testing.T) {
			h, r := factsRun(t, withArtifacts(named(name)))

			h.expect(r.ID, Abandoned, "write")
			want := []string{
				"loom.run.start write",
				"loom.step.start write", "loom.retry write",
				"loom.step.start write", "loom.retry write",
				"loom.step.end write", "loom.run.end write",
			}
			if got := h.events(r.ID); !reflect.DeepEqual(got, want) {
				t.Errorf("journal:\n got %v\nwant %v", got, want)
			}
		})
	}
}

func TestANameThatOnlyLooksLikeOneOfLoomIsFree(t *testing.T) {
	// Scenario: A name with an ending is free (the edge outside the rule: the three names match exactly)
	// Guard: a step could return these names before the change too.
	// Fails when: the kernel refuses an artifact named question.md, prompt.txt or snapshot.json, or a name that differs from one of the three by a capital letter or by one letter more
	for _, name := range []string{"question.md", "prompt.txt", "snapshot.json", "Question", "PROMPT", "snapshots", "my-question"} {
		t.Run(name, func(t *testing.T) {
			h, r := factsRun(t, withArtifacts(named(name)))

			revs := revisionsOf(t, h, r.ID+"/"+name)

			if len(revs) != 1 || revs[0].Number != 1 || revs[0].Run != r.ID || revs[0].Step != "write" {
				t.Errorf("%s has the revisions %+v, want revision 1 by the step write\nretries: %q", name, revs, retryReasons(t, h.store, r.ID))
			}
		})
	}
}

func TestAnArtifactThroughAMemoryMayHaveANameOfLoom(t *testing.T) {
	// Scenario: An artifact that is written through a memory may have the name
	// Guard: a write through a memory could have these names before the change too.
	// Fails when: an artifact named question, prompt or snapshot that names the memory recall fails the launch, adds no revision 3 of team-lessons, or adds a revision of the run's own artifact of that name
	for _, name := range loomNames {
		t.Run(name, func(t *testing.T) {
			h, r := writeRun(t, "team-lessons", 2, throughMemory(namedThrough(name)))

			revs := revisionsOf(t, h, "team-lessons")

			if len(revs) != 3 || revs[2].Run != r.ID || revs[2].Digest != sha256Hex([]byte(byStepText)) {
				t.Errorf("team-lessons has the revisions %+v, want revision 3 by the run %s\nretries: %q", revs, r.ID, retryReasons(t, h.store, r.ID))
			}
			if own := revisionsOf(t, h, r.ID+"/"+name); len(own) != 0 {
				t.Errorf("the run's own %s has %d revisions, want none", name, len(own))
			}
		})
	}
}

func TestAMemoryFreesTheNameOfItsOwnArtifactOnly(t *testing.T) {
	// Scenario: A step that returns one of the names fails the launch (the edge beside an artifact of the same name that names a memory)
	// Fails when: an envelope with a snapshot written through the memory recall and a second snapshot that names no memory is taken, or adds revision 3 of team-lessons
	h, r := writeRun(t, "team-lessons", 2, throughMemory(namedThrough("snapshot"), named("snapshot")))

	h.expect(r.ID, Abandoned, "scope")
	if revs := revisionsOf(t, h, "team-lessons"); len(revs) != 2 {
		t.Errorf("team-lessons has %d revisions, want the 2 of before the run", len(revs))
	}
}
