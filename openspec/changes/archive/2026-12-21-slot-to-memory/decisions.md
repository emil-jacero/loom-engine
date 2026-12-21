# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### What are the Go names after the rename?

> Topology.Memory (map of MemoryDecl), BoundMemory for FilledSlot, ReadBoundMemory for FilledSlots, BindMemory for FillSlot, CheckMemoryWrites for CheckSlotWrites, ArtifactRef.Memory and Artifact.Memory; slots.go becomes memory.go, and each slots test file a memory test file

**Doubt:** Renaming test files breaks the test lock's view of which tests existed before, so the build must read the renames as moves.

### How is the spec workflow-slots renamed?

> Remove every requirement of workflow-slots, add each, in memory words, to a new capability workflow-memory, and set retire_capabilities: true

**Doubt:** Every requirement is written out again, so a word changed by mistake in the copy changes a rule unseen.

### How is the rename cut into slices?

> S1 tracer: memory through a run: the manifest key memory, the flag --memory, the run start record and the bundle field memory, the Python readers, every workflow.json and the Go names (manifest, start, store, Python; depends on none). S2 writes through memory: the envelope and end record field memory, the recall step writes it (envelope, store, Python; S1). S3 old names refused with the new name: slots, --slot and the envelope field slot (manifest, start, envelope; S1, S2). S4 old records read: the run start record key slots, a snapshot of old runs, an old frozen file in the recall step (store, snapshot, Python; S1). S5 docs and glossary in memory words (text only; S1).

**Doubt:** S1 touches every workflow and module at once, so it is large for a tracer.

### Where is an old record with the key slots read?

> In the three readers that exist: the kernel's reader of the run start record (used by launches, the bundle, status and freeze), the store's read of a run's stored topology (readStoredTopology in scanRun), and the recall step's reader of a frozen file

**Doubt:** The rule is now written in three places, two in Go and one in Python, so a change of it must be made in each.

## Changed in the build

### Where is an old record with the key slots read?

- **Before:** In the two readers that exist: the kernel's reader of the run start record (used by launches, the bundle, status and freeze), and the recall step's reader of a frozen file
- **Now:** In the three readers that exist: the kernel's reader of the run start record (used by launches, the bundle, status and freeze), the store's read of a run's stored topology (readStoredTopology in scanRun), and the recall step's reader of a frozen file
- **Decided by:** agent

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Which names of slot does the rename cover? | A: every public name | owner |
| How are runs and snapshots made before the rename read after it? | B: refuse old records | owner |
| What is the exact word in each public name? | A: memory everywhere | owner |
| Which docs change their wording? | A: living docs; records keep slot | owner |
| How are runs and snapshots made before the rename read after it? (after counting the stores) | A: read both keys | owner |
| Which terms from the Product design of the rename go into GLOSSARY.md? | Memory | owner |

### Which names of slot does the rename cover?

> A: every public name

**Why:** 

**Not chosen:**

- B: the five you named: A step writes slot and reads memory in the same run, and the journal says slot for what the docs call memory.
- C: every name, old rows rewritten: Rewrites the journal, which is append-only (principle 4, ADR 0006), and a fault loses records.

---

### How are runs and snapshots made before the rename read after it?

> B: refuse old records

**Why:** 

**Note:** simpler, less code

**Not chosen:**

- A: read both keys: The readers keep one line that knows the old key, for good.
- C: rewrite old records once: A write to an append-only journal, and a command to run once that a missed store never gets.

---

### What is the exact word in each public name?

> A: memory everywhere

**Why:** 

**Not chosen:**

- B: memories for maps, memory for one: Two spellings, and memories reads oddly as a key.

---

### Which docs change their wording?

> A: living docs; records keep slot

**Why:** 

**Not chosen:**

- B: every doc: Rewrites dated records and research, and the result files of past experiments.

---

### How are runs and snapshots made before the rename read after it? (after counting the stores)

> A: read both keys

**Why:** 

**Not chosen:**

- B: refuse old records: The experiment stores can no longer feed a snapshot; a later experiment on them needs new runs, which cost money.
- C: rewrite old records once: A write to an append-only journal, and a command that a missed store never gets.

---

### Which terms from the Product design of the rename go into GLOSSARY.md?

> Memory

**Note:** The owner gave no note.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| A workflow declares its memory | public-contract | Every workflow.json and the manifest schema carry the key, so a workflow folder outside the repo breaks with it. | agent |
| A run binds a memory when it starts | public-contract | The flag of loom start is a command option that people type and scripts call. | agent |
| Every step receives the content of a bound memory | public-contract | Every step module reads the field from its bundle, and a module outside the repo may read it too. | agent |
| A run made before the rename keeps its bound memory | lost-data | A run start record written before the rename holds the only copy of what the run bound; a reader that misses the old key loses it for 3,885 recorded runs. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| How are the old names refused? | The manifest check, the flag parser and the envelope check each name the old word and the new one in their error | agent |
| Seam of the manifest | Loading a workflow (kernel manifest tests and loom check) | agent |
| Seam of loom start | The command's entry, as cmd/loom/slots_test.go tests it today | agent |
| Seam of the bundle and the old records | The store: Bundle and NextReady on a temp SQLite, with a run start record written in the new form and one in the old form | agent |
| Seam of the envelope | The kernel's envelope and write checks | agent |
| Seam of the snapshot | The kernel's snapshot tests, with old and new runs in the store | agent |
| Seam of the Python roles and steps | The Python unit tests of modules/role and of each workflow module | agent |
| Seam of the docs, specs and glossary | Not proven by a test | agent |
| Gap: which seam proves that a step's end record says memory? | The store seam: Finish writes the artifact reference with the field memory | agent |
| Where is an old record with the key slots read? | In the three readers that exist: the kernel's reader of the run start record (used by launches, the bundle, status and freeze), the store's read of a run's stored topology (readStoredTopology in scanRun), and the recall step's reader of a frozen file | agent |

### How are the old names refused?

> The manifest check, the flag parser and the envelope check each name the old word and the new one in their error

**Why:** The envelope check is not strict (envelope.go ParseEnvelope), so only an explicit check stops a step that still writes slot.

**Not chosen:**

- Let the old names fail as unknown fields: The envelope parser ignores an unknown field, so an old slot field would silently write a run artifact in place of a project artifact revision.

---

### Seam of the manifest

> Loading a workflow (kernel manifest tests and loom check)

**Why:** Catches: the key memory loads, slots is refused with the new name, every workflow of the repo loads. Misses: nothing of the run.

---

### Seam of loom start

> The command's entry, as cmd/loom/slots_test.go tests it today

**Why:** Catches: --memory binds a revision, --slot is refused with the new name, the run start record holds memory. Misses: the step.

---

### Seam of the bundle and the old records

> The store: Bundle and NextReady on a temp SQLite, with a run start record written in the new form and one in the old form

**Why:** Catches: the bundle field memory, an old record read through slots. Misses: the module that reads the bundle.

---

### Seam of the envelope

> The kernel's envelope and write checks

**Why:** Catches: an artifact written through memory, an artifact with the old field slot refused. Misses: what a module sends.

---

### Seam of the snapshot

> The kernel's snapshot tests, with old and new runs in the store

**Why:** Catches: the frozen file says memory for every run, also one whose record says slots. Misses: the recall step's read.

---

### Seam of the Python roles and steps

> The Python unit tests of modules/role and of each workflow module

**Why:** Catches: lessons read from the bundle field memory, the recall step reading memory or slots from a frozen file and writing the artifact field memory. Misses: Dagger's call.

---

### Seam of the docs, specs and glossary

> Not proven by a test

**Why:** Text only; verify reads them, and a search for slot in the living docs lists what is left.

---

### Gap: which seam proves that a step's end record says memory?

> The store seam: Finish writes the artifact reference with the field memory

**Why:** The gap check found that no row named the end record, which the answer every public name covers; the store tests read the end record back.

---

### Where is an old record with the key slots read?

> In the three readers that exist: the kernel's reader of the run start record (used by launches, the bundle, status and freeze), the store's read of a run's stored topology (readStoredTopology in scanRun), and the recall step's reader of a frozen file

**Why:** The build found a third old record: the topology that the runs table stores for each run. Without its fallback a waiting run made before the rename declares no memory, and its write is refused (fix slice S6). Each reader takes memory and falls back to slots when the record has no memory; every writer writes memory only.

**Not chosen:**

- A translation layer at the store's edge that rewrites every record it reads: A second path for every read, for a key that three readers use.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| What are the Go names after the rename? | Topology.Memory (map of MemoryDecl), BoundMemory for FilledSlot, ReadBoundMemory for FilledSlots, BindMemory for FillSlot, CheckMemoryWrites for CheckSlotWrites, ArtifactRef.Memory and Artifact.Memory; slots.go becomes memory.go, and each slots test file a memory test file | agent |
| How is the spec workflow-slots renamed? | Remove every requirement of workflow-slots, add each, in memory words, to a new capability workflow-memory, and set retire_capabilities: true | agent |
| Which libraries does the rename add? | None | agent |
| What do the Python steps call the memory? | MEMORY = "recall" and the flag text --memory recall=<project artifact> in the recall step; messages say the memory recall | agent |

### What are the Go names after the rename?

> Topology.Memory (map of MemoryDecl), BoundMemory for FilledSlot, ReadBoundMemory for FilledSlots, BindMemory for FillSlot, CheckMemoryWrites for CheckSlotWrites, ArtifactRef.Memory and Artifact.Memory; slots.go becomes memory.go, and each slots test file a memory test file

**Why:** One word in code, docs and errors; the Go names are not public.

**Not chosen:**

- Keep the Go names, rename only the JSON tags: The code would say slot where every doc and error says memory.

---

### How is the spec workflow-slots renamed?

> Remove every requirement of workflow-slots, add each, in memory words, to a new capability workflow-memory, and set retire_capabilities: true

**Why:** The prototype check shows archive accepts it with that key (evidence/01-openspec-capability-rename).

**Not chosen:**

- Keep the folder workflow-slots and change only its text: The old word stays in the name of a living spec, against the answer that living specs say memory.

---

### Which libraries does the rename add?

> None

**Why:** A rename needs no library.

---

### What do the Python steps call the memory?

> MEMORY = "recall" and the flag text --memory recall=<project artifact> in the recall step; messages say the memory recall

**Why:** The messages name the flag a person types, so they follow the new flag.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the rename cut into slices? | S1 tracer: memory through a run: the manifest key memory, the flag --memory, the run start record and the bundle field memory, the Python readers, every workflow.json and the Go names (manifest, start, store, Python; depends on none). S2 writes through memory: the envelope and end record field memory, the recall step writes it (envelope, store, Python; S1). S3 old names refused with the new name: slots, --slot and the envelope field slot (manifest, start, envelope; S1, S2). S4 old records read: the run start record key slots, a snapshot of old runs, an old frozen file in the recall step (store, snapshot, Python; S1). S5 docs and glossary in memory words (text only; S1). | agent |
| The baseline tests fail on five leftover folders under modules/. May I remove them? | Remove the five folders | owner |

### How is the rename cut into slices?

> S1 tracer: memory through a run: the manifest key memory, the flag --memory, the run start record and the bundle field memory, the Python readers, every workflow.json and the Go names (manifest, start, store, Python; depends on none). S2 writes through memory: the envelope and end record field memory, the recall step writes it (envelope, store, Python; S1). S3 old names refused with the new name: slots, --slot and the envelope field slot (manifest, start, envelope; S1, S2). S4 old records read: the run start record key slots, a snapshot of old runs, an old frozen file in the recall step (store, snapshot, Python; S1). S5 docs and glossary in memory words (text only; S1).

**Why:** The manifest key, the flag and the bundle field must change together, or every workflow of the repo fails its check; the rest each adds one behaviour.

**Not chosen:**

- One slice for the whole rename: The old-record fallback and the refusals would hide inside a large diff with no test of their own.

---

### The baseline tests fail on five leftover folders under modules/. May I remove them?

> Remove the five folders

**Why:** 

**Not chosen:**

- I remove them myself: The build waits until you have done it and said so.
- Stop the build: The rename waits, and the two parked changes with it.
