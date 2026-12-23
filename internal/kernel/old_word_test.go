package kernel

import (
	"strings"
	"testing"
)

// The tests of slice S3 of the change slot-to-memory: the old word slot is
// refused with the new one. A manifest that holds the key slots, and an
// artifact of an envelope that holds the field slot, each fail with an error
// that names the old word and memory. The words are checked, not the whole
// line.

// slotsManifest declares the memory recall under the old key slots.
const slotsManifest = `{
  "schema": "loom.workflow/v1",
  "name": "old-word",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  },
  "slots": {"recall": {"description": "The lessons from feedback on earlier runs."}}
}`

// bothKeysManifest declares the memory recall under the key memory and the
// old key slots.
const bothKeysManifest = `{
  "schema": "loom.workflow/v1",
  "name": "old-word",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  },
  "memory": {"recall": {"description": "The lessons from feedback on earlier runs."}},
  "slots": {"recall": {"description": "The lessons from feedback on earlier runs."}}
}`

// memoryNamedSlotsManifest declares, under the key memory, a memory whose
// name is slots. The name follows the name rule, and the manifest holds no
// key slots.
const memoryNamedSlotsManifest = `{
  "schema": "loom.workflow/v1",
  "name": "old-word",
  "entry": "scope",
  "steps": {
    "scope": {"kind": "agent", "module": "./modules/scope", "on": {"done": "deliver"}}
  },
  "memory": {"slots": {"description": "A memory whose name is the old word."}}
}`

func TestAManifestWithTheKeySlotsIsRefusedWithTheNewKey(t *testing.T) {
	// Scenario: A manifest with slots is refused
	// Fails when: ParseManifest takes a manifest that holds the key slots,
	// alone or beside the key memory, or refuses it with an error that
	// does not name both slots and memory (such as the schema's own
	// "field not allowed").
	for name, src := range map[string]string{
		"the key slots alone":         slotsManifest,
		"the key slots beside memory": bothKeysManifest,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseManifest([]byte(src))

			if err == nil {
				t.Fatal("the manifest with the key slots is taken")
			}
			if !strings.Contains(err.Error(), "slots") || !strings.Contains(err.Error(), "memory") {
				t.Errorf("the error %q does not say that slots is now memory", err)
			}
		})
	}
}

func TestAManifestWithTheKeyMemoryIsTaken(t *testing.T) {
	// Scenario: A manifest with slots is refused (guard: the other side of
	// the edge; a manifest that declares its memory under the key memory,
	// also a memory whose name is slots, is taken today and stays taken)
	// Fails when: the refusal of the key slots also refuses the key memory,
	// or refuses a memory whose name is slots, as a search for the text
	// "slots" in the manifest would.
	for name, src := range map[string]string{
		"the memory recall":    writeManifest,
		"a memory named slots": memoryNamedSlotsManifest,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseManifest([]byte(src))

			if err != nil {
				t.Errorf("the manifest with the key memory is refused: %v", err)
			}
		})
	}
}

func TestParseEnvelopeRefusesAnArtifactWithTheFieldSlot(t *testing.T) {
	// Scenario: An envelope with the field slot fails the launch
	// Fails when: ParseEnvelope takes an artifact that holds the field
	// slot (alone, empty, or beside the field memory) and so lets it pass
	// as an artifact of the run's own, or refuses it with an error that
	// does not name both slot and memory.
	for name, src := range map[string]string{
		"the field slot": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "lessons.json", "media_type": "application/json", "content": "{}", "why": "Distilled.", "slot": "recall"}]}`,
		"an empty field slot": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "lessons.json", "media_type": "application/json", "content": "{}", "why": "Distilled.", "slot": ""}]}`,
		"the field slot beside memory": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "lessons.json", "media_type": "application/json", "content": "{}", "why": "Distilled.", "memory": "recall", "slot": "recall"}]}`,
		"the field slot on the second artifact": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "review.md", "media_type": "text/markdown", "content": "# Review\n", "why": "The review text."},
			{"name": "lessons.json", "media_type": "application/json", "content": "{}", "why": "Distilled.", "slot": "recall"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseEnvelope([]byte(src))

			if err == nil {
				t.Fatal("the envelope with an artifact that holds the field slot is taken")
			}
			if !strings.Contains(err.Error(), "slot") || !strings.Contains(err.Error(), "memory") {
				t.Errorf("the error %q does not say that slot is now memory", err)
			}
		})
	}
}

func TestParseEnvelopeTakesAnArtifactWithTheFieldMemory(t *testing.T) {
	// Scenario: An envelope with the field slot fails the launch (guard:
	// the other side of the edge; an artifact with the field memory, or
	// with the word slot only in its name or content, is taken today and
	// stays taken)
	// Fails when: the refusal of the field slot also refuses the field
	// memory, or refuses an artifact whose name or content holds the word
	// slot, as a search for the text "slot" in the envelope would.
	for name, src := range map[string]string{
		"the field memory": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "lessons.json", "media_type": "application/json", "content": "{}", "why": "Distilled.", "memory": "recall"}]}`,
		"the word slot in the name and the content": `{"outcome": "done", "output": {}, "artifacts": [
			{"name": "slot.md", "media_type": "text/markdown", "content": "{\"slot\": \"recall\"}", "why": "A text about the slot of a page."}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseEnvelope([]byte(src))

			if err != nil {
				t.Errorf("the envelope is refused: %v", err)
			}
		})
	}
}

// lessonsThroughSlot is lessons.json, written through the memory recall
// with the old field slot in place of memory.
const lessonsThroughSlot = `{"name": "lessons.json", "media_type": "application/json", "content": ` +
	`"{\"lessons\":[{\"id\":\"lesson-1\",\"text\":\"Name the source of each figure.\"}],\"links\":[],\"set_aside\":[]}", ` +
	`"why": "Distilled from the feedback on the run about the sky.", "slot": "recall"}`

func TestAnArtifactWithTheFieldSlotFailsTheLaunch(t *testing.T) {
	// Scenario: An envelope with the field slot fails the launch
	// Fails when: a step of a run that bound the memory recall, with
	// write, to team-lessons returns lessons.json with the old field slot,
	// and the kernel counts no failed launch, or the reason does not name
	// slot and memory, or a revision is added: revision 3 of team-lessons,
	// or a revision of the run's own lessons.json, as the parser that
	// ignores the field gives today.
	h, r := writeRun(t, "team-lessons", 2, throughMemory(lessonsThroughSlot))

	reasons := retryReasons(t, h.store, r.ID)
	revs := revisionsOf(t, h, "team-lessons")
	own := revisionsOf(t, h, r.ID+"/lessons.json")

	if len(reasons) == 0 {
		t.Fatalf("the launch is not counted as failed\njournal: %v\nteam-lessons has %d revisions, the run's own lessons.json %d",
			h.events(r.ID), len(revs), len(own))
	}
	if !strings.Contains(reasons[0], "slot") || !strings.Contains(reasons[0], "memory") {
		t.Errorf("the reason %q does not say that slot is now memory", reasons[0])
	}
	if len(revs) != 2 || len(own) != 0 {
		t.Errorf("team-lessons has %d revisions, want 2; the run's own lessons.json has %d, want none", len(revs), len(own))
	}
}
