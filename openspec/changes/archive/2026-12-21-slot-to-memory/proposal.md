# Proposal: slot-to-memory

## Why

The word slot confuses. The owner could not tell what a slot is from its name. The thing it names holds what a workflow remembers across runs, such as the lessons of recall. The owner picked the word memory in the Journal Replay run on 2026-12-21, and asked for the rename as a change of its own, before the viewer of `journal-replay` and the artifacts of `artifact-model`, which both say memory already.

## User stories

- As the owner, I want a workflow to declare its memory, so that the word says what the thing is for.
- As the owner, I want to start a run with `--memory recall=<project artifact>`, so that the flag uses the same word as the docs.
- As a workflow author, I want a step to read and write its memory under the field `memory`, so that the code of a step uses the same word.
- As the owner, I want a run and a snapshot made before the rename to stay readable, so that the recorded runs of the recall experiments are not lost.
- As the owner, I want the old word refused with the new one named, so that I know what to write instead.

## What Changes

- **BREAKING** The key `slots` of `workflow.json` becomes `memory`. A manifest with `slots` is refused, and the error names `memory`.
- **BREAKING** The flag `--slot` of `loom start` becomes `--memory`. A start with `--slot` is refused, and the error names `--memory`.
- **BREAKING** The field `slots` of a step's bundle becomes `memory`, and the field `slot` of an artifact that a step returns becomes `memory`. An artifact with `slot` fails the launch, and the reason names `memory`.
- The run start record, the artifact reference of a step's end record and the frozen file of a snapshot are written with `memory`. Where the kernel or the recall step reads what an old run bound, it takes `slots` when a record has no `memory`.
- Every workflow and step module of the repo, the role package and the error texts say memory.
- The spec `workflow-slots` becomes `workflow-memory`, and every spec that says slot says memory.
- The glossary entry Slot becomes Memory. The living docs say memory. ADRs, milestone records and research keep slot as the word of their day.

Out of scope:

- Rewriting old journal rows or old frozen files. They are read as they are.
- The name `recall` of the memory that the workflows declare. It stays.
- The word slot in another sense, such as a place in a page layout, is reworded where it would read as this concept.

## Capabilities

### New Capabilities

- `workflow-memory`: how a workflow declares its memory, how a run binds it, what a step receives and writes, how the old word is refused, and how old records are read. It takes the place of `workflow-slots`.

### Modified Capabilities

- `workflow-slots`: every requirement moves to `workflow-memory`, and the capability is retired.
- `artifact-revisions`, `cve-workflow`, `deep-research-workflow`, `lesson-distilling`, `lesson-reading`, `recall-workflow`, `role-package`, `snapshots`, `start-prompt`, `tender-workflow` and `workflow-manifests`: their requirements say memory where they said slot.

## Impact

- Code: `internal/kernel` (topology, manifest, CUE schema, store, bundle, envelope, artifacts, snapshot, and `slots.go`, which becomes `memory.go`), `cmd/loom/main.go` and its tests, `modules/role`, every `workflow.json`, and the steps of `workflows/cve`, `workflows/tender` and `workflows/recall`.
- Public contracts: the manifest key, the flag of `loom start`, the bundle field, the artifact field of the envelope and of the end record, the run start record and the frozen file. All break, except that old records stay readable.
- Dependencies: none.
- Docs: `GLOSSARY.md`, `README.md`, `docs/README.md`, `docs/reference.md`, `docs/design.md`, `docs/data.md`, `docs/snapshots.md`, `docs/program-design.md`, `docs/roadmap.md` and `docs/test-strategy.md`.
