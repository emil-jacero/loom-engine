# Design: slot-to-memory

## Context

See `proposal.md` for why. The facts this design rests on:

- slot stands in four public places that the owner named (the glossary, the manifest key, the flag of `loom start`, the bundle field) and in four more: the field `slot` of an artifact in the envelope (`internal/kernel/envelope.go`), the same field in the end record (`internal/kernel/artifacts.go`), the key `slots` of the run start record (`internal/kernel/sqlite.go`), and the key `slots` of a snapshot's frozen file (`internal/kernel/snapshot.go`).
- The kernel reads the run start record at every later launch of a run, for the bundle, and for each old run that a snapshot lists. The journal is append-only (ADR 0006), so a record written before the rename keeps `slots` for good.
- The stores of the recall experiments of milestone 2 hold 3,885 runs that bound a slot. The main store holds 4 runs, and none bound one.
- The envelope parser ignores a field it does not know (`ParseEnvelope`), so a step that still writes `slot` would add a run artifact in place of a revision of the project artifact, with no error.
- OpenSpec 2.1.1 renames a whole capability when the change removes every requirement of the old spec, adds them under the new one, and sets `retire_capabilities: true` (`evidence/01-openspec-capability-rename/README.md`).

## Goals / Non-Goals

**Goals:**

- One word, memory, in every name that a person, a workflow or a step meets, and in every record written from now on.
- Every run and snapshot recorded before the rename stays readable.

**Non-Goals:**

- No rewrite of old journal rows or old frozen files.
- No change of behaviour beyond the names, the refusal of the old names and the reading of old records.

## Decisions

The decisions of this change, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- [A workflow folder outside the repo stops loading.] → The error names the new key. No such folder is known.
- [The fallback for `slots` lives in three readers: two in Go, for the run start record and for the stored topology, and one in Python, for the frozen file.] → Each has a test with an old record.
- [Every requirement of `workflow-slots` is written out again under `workflow-memory`.] → A script made the copy with word swaps only, and the copy was read once by hand. Verify compares the two texts with the swaps undone.
- [S1 touches every workflow and module at once.] → It is one rename that the check command needs whole. The later slices each add one behaviour.

## Migration Plan

Nothing to run. The kernel writes `memory` from the first build, and reads `slots` in old records. A workflow folder outside the repo changes `slots` to `memory`, and a script that calls `loom start` changes `--slot` to `--memory`.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Manifest | Loading a workflow: the kernel's manifest tests and `loom check` | The key `memory` loads, `slots` is refused with the new name, every workflow of the repo loads | Nothing of a run | None |
| Start command | The command's entry, as `cmd/loom` tests it today | `--memory` binds a revision, `--slot` is refused with the new name, the status names the memory | The step | Dagger: the stand-in CLI of the command tests |
| Store and bundle | `Bundle`, `NextReady` and `Finish` on a temp SQLite store | The bundle field `memory`, the run start record key `memory`, an old record read through `slots`, the end record field `memory` | The module that reads the bundle | None |
| Envelope | The kernel's envelope and write checks | An artifact written through `memory`, an artifact with the old field `slot` refused | What a module sends | None |
| Snapshot | The kernel's snapshot tests, with old and new runs in the store | The frozen file says `memory` for every run, also one whose record says `slots` | The recall step's read | None |
| Python roles and steps | The Python unit tests of `modules/role` and of each workflow module | Lessons read from the bundle field `memory`, the recall step reading `memory` or `slots` from a frozen file and writing the artifact field `memory` | Dagger's call | None |
| Docs and glossary | Not proven by a test | | The wording of the living docs and the glossary: verify reads them, and a search for slot lists what is left | None |

## Interface sheet

Settled at Program design.

### Manifest

- `workflow.json` takes the optional block `memory`: a map from a memory name to `{"description": <text>, "write": <bool>}`. The CUE schema `internal/kernel/schema/workflow.cue` names it `#Memory`.
- Errors: a manifest with the key `slots` fails `loom check` and `loom start` with an error that says `slots` is now `memory`. The other errors of the block stay, with memory in their text.
- Hides: the CUE check and the Go types `Topology.Memory` and `MemoryDecl`.

### Start command

- `loom start <workflow> <question> [--memory <memory>=<project artifact>]... [--prompt <text>]`, where a flag may name a revision as `<memory>=<project artifact>@<revision>`.
- Errors: `--slot` fails with an error that says `--slot` is now `--memory`. Exit code 1, as for every refused start. The other refusals stay, with memory in their text.
- `loom status <run>` prints one line for each bound memory.

### Store and bundle

- The bundle field `memory`: a map from a memory name to `{"artifact", "revision", "digest", "content"}`, absent when the run bound no memory.
- The run start record holds `memory` with the same shape, without the content. `ReadBoundMemory(entries)` reads `memory`, or `slots` when the record has no `memory`.
- The end record's artifact reference holds `memory` when the artifact was written through one.
- Hides: the fallback for the old key.

### Envelope

- An artifact in the envelope takes the optional field `memory`: the name of a declared memory with `write`.
- Errors: an artifact with the field `slot` fails the launch, and the reason says that `slot` is now `memory`. The other write errors stay, with memory in their text.

### Snapshot

- The frozen file lists each run with `memory`: a map from a memory name to the artifact, the revision and the digest.
- Hides: reading an old run's `slots` through `ReadBoundMemory`.

### Python roles and steps

- `loom_role.lessons` reads `bundle["memory"]["recall"]`. Its errors name the memory `recall`.
- The recall step reads `memory` from the bundle and from each run of a frozen file, or `slots` when a run of the frozen file has no `memory`. It writes the artifact field `memory`, and its error for an unbound memory names `--memory recall=<project artifact>`.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

none

### Changed

- The manifest block, the flag and the bundle field: search for "slot" in `README.md`, `docs/README.md`, `docs/reference.md`, `docs/snapshots.md`, `docs/program-design.md`, `docs/roadmap.md` and `docs/test-strategy.md`.
- The concept in the design docs: search for "slot" in `docs/design.md` and `docs/data.md`. Where a slot there means a place in a page layout, reword it so that it does not read as this concept.

### Retired

- slot, --slot and `slots`, in the living docs. ADRs, milestone records and the research under `docs/loom-v1` keep the word of their day.

### Removed

none

## Slices

### S1: Memory through a run

Delivers: cve-workflow "Content that is not JSON is refused", "A run of the CVE workflow starts", "The field of the severity is listed", "A run binds the memory recall", "The prompt holds the lesson texts in order", "The prompt holds no other field of a lesson", "A run with no memory has no lessons"; deep-research-workflow "deep-research passes loom check and starts as a manifest workflow", "Each deep-research step runs as a standalone module exposing run"; lesson-distilling "Content that is not JSON is refused", "A lesson with no id is refused", "Two lessons with the same id are refused", "A link with no record is refused", "A new name gives no earlier lesson", "A revision is read with its three lists", "A revision that a person wrote with lessons only is read"; lesson-reading "Content that is not JSON is refused", "Content with no list of lessons is refused", "A lesson that is not an object is refused", "A text that is not a string is refused", "The prompt of each role holds the lesson texts", "The prompt holds no other field of a lesson", "A lesson with no text is left out", "An empty memory leaves the prompt as it is", "A list with no lesson leaves the prompt as it is"; recall-workflow "A run starts with a new name for its lessons", "Earlier lessons that are not JSON end the step as invalid", "The model is offered the snapshot tools, the reply tools and no other", "Each tool reads the folder that the kernel wrote", "The step returns the draft", "A run with no memory flag ends as invalid"; role-package "Content that is not JSON is refused", "Content with no list of lessons is refused", "A lesson that is not an object is refused", "A text that is not a string is refused", "The part holds the texts in order", "With no lesson text the part is empty", "The prompts of the deep-research roles stay the same", "The deep-research roles still read the lessons", "A deep-research step module still runs on a local Dagger engine", "The texts are read in the order of the list", "A lesson with no text gives none", "A memory with no content gives no text", "The lists beside the lessons are not read"; start-prompt "A prompt is part of the input of the run", "A flag before the question is taken", "A prompt and a memory are both taken", "Every step receives the prompt", "A run with no flag has no prompt", "An empty prompt is refused", "A second prompt is refused", "A prompt that is not valid UTF-8 is refused"; tender-workflow "A run of the tender workflow starts", "The field of the bin is listed", "A run binds the memory recall", "The lessons stand in the prompt", "A run with no memory has no part for lessons", "Lessons that are not JSON end the step as invalid"; workflow-manifests "workflows/stub passes loom check and delivers a run across three step modules", "workflows/stub passes step config through bundle.config"; workflow-memory "A workflow with a declared memory starts", "A workflow with no memory block starts", "A memory that is marked as written is taken", "A memory with no description is refused", "A memory name that breaks the rule is refused", "A flag with a name binds a revision", "A flag with a revision binds that revision", "A flag after the question is taken", "A memory that the workflow does not declare is refused", "A memory that is named twice is refused", "An unknown project artifact is refused", "A run's own artifact is refused", "An unknown revision is refused", "A run with no flag has empty memory", "The status names what a memory held", "A run with no bound memory prints no memory", "The revision of a delivered run counts", "The revision of a run that waits at a gate does not count", "The revision of a run that ended in another way does not count", "A named revision is bound, whoever made it", "A name with no revision that counts is refused", "A newer revision does not reach a run that waits", "Every step reads the same revision", "The bundle holds the content of the memory", "A run with no memory gets the bundle of today", "The kernel passes content that it cannot read", "A run of the stub workflow takes the memory", "A run of the deep-research workflow takes the memory".
Seam: Manifest; Start command; Store and bundle; Python roles and steps
Depends on: none
Done when: every workflow of the repo declares `memory`, a run started with `--memory recall=<artifact>` gives its steps the bundle field `memory`, and the run start record holds `memory`.
Evidence: none

### S2: Writes through memory

Delivers: artifact-revisions "A plan that is written again is revision 2", "A step that returns several artifacts adds one revision for each", "Equal content still adds a revision", "A failed launch adds no revision", "Feedback by name reaches the newest delivery"; recall-workflow "The envelope holds the two artifacts", "The lessons are the next revision", "The page of the gate finds the review text", "The envelope holds the conversation"; workflow-memory "A step writes the next revision", "The first write makes the project artifact", "A memory that is bound to a new name is empty for the step", "Another run reads the revision only after the delivery", "A memory without write fails the launch", "A memory that the run did not bind fails the launch", "A new name for a memory without write is refused".
Seam: Envelope; Store and bundle; Python roles and steps
Depends on: S1
Done when: an artifact that names a memory with `write` adds the next revision of the bound project artifact, the end record names the memory, and the recall step writes the field `memory`.
Evidence: none

### S3: The old word refused

Delivers: workflow-memory "A manifest with slots is refused", "The flag --slot is refused", "An envelope with the field slot fails the launch".
Seam: Manifest; Start command; Envelope
Depends on: S1, S2
Done when: a manifest with `slots`, a start with `--slot` and an envelope artifact with `slot` each fail with an error that names the new word.
Evidence: none

### S4: Snapshots and old records

Delivers: lesson-distilling "A run that bound a revision with the lesson had it", "A run that bound a revision before the lesson did not have it", "A run that bound no memory did not have the lesson", "A run that bound another project artifact did not have the lesson", "A revision that cannot be read holds no lesson"; snapshots "A listed run names what it was started with", "A run that has not ended is listed", "The revisions of a bound project artifact are listed", "A draft of a run that has not ended is listed", "A project artifact with no revision is listed with none"; workflow-memory "A waiting run made before the rename goes on", "A snapshot lists the bound memory of an old run", "The recall step reads an old frozen file", "A new run is written with the new key".
Seam: Store and bundle; Snapshot; Python roles and steps
Depends on: S1
Done when: a run whose start record holds `slots` gets its memory in the bundle, a new snapshot lists it under `memory`, and the recall step counts a frozen file run under `slots`.
Evidence: none

### S5: Docs and glossary

Delivers: the Docs section of this design.
Seam: Docs and glossary
Depends on: S1
Done when: no living doc says slot for this concept, and the glossary holds Memory with slot under Avoid.
Evidence: none

### S6: Old topology keeps its memory

Delivers: the corrected behaviour: a run stored before the rename, whose topology in the runs table and the run start record holds the key `slots`, reads its declared memory from `slots` when the topology has no key `memory`, so a waiting run of that kind goes on and its step may write its memory.
Seam: Store and bundle
Depends on: S1
Done when: a recall run created before the rename, still waiting, with its stored topology holding `"slots":{"recall":{...,"write":true}}`, launches distill after its gate is answered, and `lessons.json` is taken and not refused with "names the slot recall, which the workflow recall does not declare".
Evidence: none
