package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emil-jacero/loom-engine/internal/kernel"
)

// writesTopology declares the memory recall with write, and the memory
// reference without it. The step scope runs before a gate, so a run that
// writes through a memory can wait at the gate, be delivered after approve,
// or be abandoned after reject.
const writesTopology = `{
  "schema": "loom.workflow/v1",
  "name": "writes",
  "entry": "scope",
  "memory": {
    "recall": {"description": "The lessons that a run reads and writes.", "write": true},
    "reference": {"description": "A text that a run only reads."}
  },
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "plan"}},
    "plan": {"kind": "gate", "answers": ["approve", "reject"], "on": {"approve": "write"}},
    "write": {"kind": "agent", "module": "./modules/write", "on": {"done": "deliver"}}
  }
}`

// writtenWhy is the why of the artifact that the step writes through a
// memory.
const writtenWhy = "Distilled from the feedback on the run about the sky."

// throughMemory is an envelope with one artifact, lessons.json, that names
// a memory in its field memory. Its content is thirdTeamLessons.
func throughMemory(memory string) string {
	return envelope(art{name: "lessons.json", content: thirdTeamLessons, why: writtenWhy, memory: memory})
}

// writesEnv sets up the workflow folder of writesTopology. Every launch of
// scope returns this envelope, and write returns done. It returns the
// workflow folder.
func writesEnv(t *testing.T, scope string) string {
	t.Helper()
	module, _ := moduleEnv(t, writesTopology, map[string]string{"scope.json": scope, "write.json": done})
	return module
}

// writesOnce sets up writesEnv for a scope that writes through recall on
// its first launch only, and returns done after it.
func writesOnce(t *testing.T, memory string) {
	t.Helper()
	moduleEnv(t, writesTopology, map[string]string{"scope.1.json": throughMemory(memory), "scope.json": done, "write.json": done})
}

// writeThirdRevision makes revisions 1 and 2 of team-lessons by a person,
// then starts a run that binds recall to team-lessons and serves it to its
// gate. Its step scope writes revision 3. It returns the id of the run.
func writeThirdRevision(t *testing.T) string {
	t.Helper()
	writesEnv(t, throughMemory("recall"))
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "waiting")
	listOf(t, "team-lessons", 3)
	return id
}

// retryReasons returns the reason of each failed launch of a run, from its
// journal. No command prints the reason, so the test reads the journal
// through the store that loom uses.
func retryReasons(t *testing.T, id string) []string {
	t.Helper()
	store, err := kernel.OpenSQLite(filepath.Join(os.Getenv("LOOM_HOME"), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entries, err := store.Journal(id)
	if err != nil {
		t.Fatal(err)
	}
	var reasons []string
	for _, e := range entries {
		if e.Event != kernel.EventRetry {
			continue
		}
		var body struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			t.Fatal(err)
		}
		reasons = append(reasons, body.Reason)
	}
	return reasons
}

// mustAddNoRunArtifact checks that the run has no own artifact lessons.json.
func mustAddNoRunArtifact(t *testing.T, id string) {
	t.Helper()
	if out, err := loomResult("artifact", "list", id+"/lessons.json"); err == nil {
		t.Errorf("the run has its own artifact lessons.json:\n%s", out)
	}
}

// The run bound recall to team-lessons, which has two revisions by a
// person.
func TestMemoryStepWritesTheNextRevision(t *testing.T) {
	// Scenario: A step writes the next revision
	// Fails when: lessons.json, which names the memory recall in its field
	// memory, adds no revision 3 of team-lessons with the run, the step
	// scope and its why, or adds the run's own lessons.json.
	writesEnv(t, throughMemory("recall"))
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	line := listOf(t, "team-lessons", 3)[2]
	if revisionNumber(line) != "3" {
		t.Errorf("the third line is not revision 3: %q", line)
	}
	mustContain(t, "revision 3", line, id+"/scope", writtenWhy, digestOf(thirdTeamLessons))
	if got := loom(t, "artifact", "show", "team-lessons@3"); got != thirdTeamLessons {
		t.Errorf("revision 3 is %q, want %q", got, thirdTeamLessons)
	}
	mustAddNoRunArtifact(t, id)
}

// new-lessons has no revision when the run binds it.
func TestMemoryFirstWriteMakesTheProjectArtifact(t *testing.T) {
	// Scenario: The first write makes the project artifact
	// Fails when: a write through the memory recall makes no project
	// artifact new-lessons with revision 1.
	writesEnv(t, throughMemory("recall"))
	id := startRun(t, "stub", "--memory", "recall=new-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	line := listOf(t, "new-lessons", 1)[0]
	if revisionNumber(line) != "1" {
		t.Errorf("the revision is not 1: %q", line)
	}
	mustContain(t, "revision 1", line, id+"/scope", writtenWhy)
	if got := loom(t, "artifact", "show", "new-lessons"); got != thirdTeamLessons {
		t.Errorf("revision 1 is %q, want %q", got, thirdTeamLessons)
	}
}

// The memory recall of the bundle names new-lessons, and holds no
// revision, no digest and no content: each is absent or empty. Guard: the
// bundle is S1's, and holds before the field memory of the envelope.
func TestMemoryBoundToANewNameIsEmptyForTheStep(t *testing.T) {
	// Scenario: A memory that is bound to a new name is empty for the step
	// Fails when: the memory recall of the bundle does not name
	// new-lessons, or holds a revision, a digest or a content.
	module := writesEnv(t, throughMemory("recall"))
	startRun(t, "stub", "--memory", "recall=new-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	memory := keptMemory(t, module, "scope")
	if memory["artifact"] != "new-lessons" {
		t.Errorf("the memory recall of the bundle names %v, want new-lessons: %v", memory["artifact"], memory)
	}
	for _, field := range []string{"revision", "digest", "content"} {
		switch v := memory[field]; v {
		case nil, float64(0), "":
		default:
			t.Errorf("the memory recall of the bundle holds the %s %v, want none: %v", field, v, memory)
		}
	}
}

// The run that wrote revision 3 is approved at its gate and delivered.
func TestMemoryRevisionOfADeliveredRunCounts(t *testing.T) {
	// Scenario: The revision of a delivered run counts
	// Fails when: a run started with --memory recall=team-lessons after the
	// delivery does not bind revision 3.
	writer := writeThirdRevision(t)
	loom(t, "answer", writer, "approve")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", writer), "delivered")
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sea blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "3", digestOf(thirdTeamLessons))
}

func TestMemoryRevisionOfARunThatWaitsAtAGateDoesNotCount(t *testing.T) {
	// Scenario: The revision of a run that waits at a gate does not count
	// Fails when: --memory recall=team-lessons binds revision 3 of the run
	// that waits, in place of revision 2.
	writeThirdRevision(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sea blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

// The answer reject at the gate abandons the run that wrote revision 3.
func TestMemoryRevisionOfAnAbandonedRunDoesNotCount(t *testing.T) {
	// Scenario: The revision of a run that ended in another way does not count
	// Fails when: --memory recall=team-lessons binds revision 3 of the
	// abandoned run, in place of revision 2.
	writer := writeThirdRevision(t)
	loom(t, "answer", writer, "reject")
	mustContain(t, "the status", loom(t, "status", writer), "abandoned")
	id := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sea blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "2", secondTeamLessonsDigest)
}

func TestMemoryNamedRevisionIsBoundWhoeverMadeIt(t *testing.T) {
	// Scenario: A named revision is bound, whoever made it
	// Fails when: --memory recall=team-lessons@3 is refused because the run
	// that wrote revision 3 waits, or binds another revision.
	writeThirdRevision(t)
	id := startRun(t, "stub", "--memory", "recall=team-lessons@3", "why is the sea blue?")
	mustNameRevision(t, memoryLine(t, id, "team-lessons"), "3", digestOf(thirdTeamLessons))
}

// A run binds recall to fresh-lessons, writes its only revision, and waits
// at the gate. A second run binds the memory reference, which has no write,
// to that name.
func TestMemoryNameWithNoRevisionThatCountsIsRefused(t *testing.T) {
	// Scenario: A name with no revision that counts is refused
	// Fails when: --memory reference=fresh-lessons starts a run although its
	// only revision is of a run that waits, or the error does not name
	// fresh-lessons.
	writesEnv(t, throughMemory("recall"))
	startRun(t, "stub", "--memory", "recall=fresh-lessons", "why is the sky blue?")
	loom(t, "serve", "--drain")
	listOf(t, "fresh-lessons", 1)
	got := loomFails(t, "start", "stub", "--memory", "reference=fresh-lessons", "why is the sea blue?")
	mustContain(t, "the error", got, "fresh-lessons")
	if n := runCount(t); n != 1 {
		t.Errorf("loom status lists %d runs, want the writing run only", n)
	}
}

// The run binds the memory reference, so only the missing write makes the
// envelope invalid. The second launch returns done.
func TestMemoryWithoutWriteFailsTheLaunch(t *testing.T) {
	// Scenario: A memory without write fails the launch
	// Fails when: an artifact that names the memory reference, declared
	// without write, in its field memory does not count as a failed launch
	// whose reason names reference, or adds a revision.
	writesOnce(t, "reference")
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "reference=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "loom.retry scope")
	reasons := retryReasons(t, id)
	if len(reasons) != 1 {
		t.Fatalf("the run has %d failed launches, want 1: %q", len(reasons), reasons)
	}
	mustContain(t, "the reason of the failed launch", reasons[0], "reference")
	listOf(t, "team-lessons", 2)
	mustAddNoRunArtifact(t, id)
}

// The step names recall, which has write, and the run bound only
// reference. The second launch returns done.
func TestMemoryThatTheRunDidNotBindFailsTheLaunch(t *testing.T) {
	// Scenario: A memory that the run did not bind fails the launch
	// Fails when: an artifact that names the memory recall in its field
	// memory, for which the run has no flag, does not count as a failed
	// launch, or adds a revision.
	writesOnce(t, "recall")
	teamLessons(t)
	id := startRun(t, "stub", "--memory", "reference=team-lessons@1", "why is the sky blue?")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", id), "loom.retry scope")
	listOf(t, "team-lessons", 2)
	mustAddNoRunArtifact(t, id)
	list := loom(t, "artifact", "list")
	projectArtifactLine(t, list, "team-lessons")
	if lines := strings.Split(strings.TrimSpace(list), "\n"); len(lines) != 2 {
		t.Errorf("loom artifact list prints more than team-lessons:\n%s", list)
	}
}

// Guard: the refusal is S1's, at the start, before any envelope.
func TestMemoryNewNameForAMemoryWithoutWriteIsRefused(t *testing.T) {
	// Scenario: A new name for a memory without write is refused
	// Fails when: loom start with --memory reference=fresh-lessons, a name
	// with no revision for a memory without write, creates a run or fails
	// with an error that does not name fresh-lessons.
	writesEnv(t, throughMemory("recall"))
	got := loomFails(t, "start", "stub", "--memory", "reference=fresh-lessons", "why is the sky blue?")
	mustContain(t, "the error", got, "fresh-lessons")
	mustCreateNoRun(t)
}

// The requirement of loom artifact edit: it opens the newest revision that
// counts (task 6.4). A run wrote revision 3 and waits at its gate, so the
// editor is handed revision 2. The editor keeps a copy of the file.
func TestArtifactEditOpensTheNewestRevisionThatCounts(t *testing.T) {
	writeThirdRevision(t)
	handed := filepath.Join(t.TempDir(), "handed")
	setEditor(t, "cp \"$file\" "+shellQuoted(handed))
	loom(t, "artifact", "edit", "team-lessons", "-m", "Nothing to change.")
	b, err := os.ReadFile(handed)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != secondTeamLessons(t) {
		t.Errorf("the editor was handed %q, want revision 2 %q", got, secondTeamLessons(t))
	}
	listOf(t, "team-lessons", 3)
}

// A step that returns an artifact for a bound memory with write adds the
// next revision, and a run that is started with the name alone binds that
// revision only after the writing run is delivered. The run started before
// the delivery also writes, as revision 4, and waits, so revision 4 does
// not count. The launch that fails for a memory without write is
// TestMemoryWithoutWriteFailsTheLaunch.
func TestMemoryAnotherRunReadsTheRevisionOnlyAfterTheDelivery(t *testing.T) {
	// Scenario: Another run reads the revision only after the delivery
	// Fails when: the run that writes through the memory recall adds no
	// revision 3, or a run started with the name alone binds revision 3
	// before the writer is delivered, or not after.
	writer := writeThirdRevision(t)
	mustContain(t, "revision 3", listOf(t, "team-lessons", 3)[2], writer+"/scope", writtenWhy)
	before := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the sea blue?")
	mustNameRevision(t, memoryLine(t, before, "team-lessons"), "2", secondTeamLessonsDigest)
	loom(t, "answer", writer, "approve")
	loom(t, "serve", "--drain")
	mustContain(t, "the status", loom(t, "status", writer), "delivered")
	listOf(t, "team-lessons", 4)
	after := startRun(t, "stub", "--memory", "recall=team-lessons", "why is the grass green?")
	mustNameRevision(t, memoryLine(t, after, "team-lessons"), "3", digestOf(thirdTeamLessons))
}
