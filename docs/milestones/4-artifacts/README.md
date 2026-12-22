# Milestone 4: Artifacts

The roadmap describes this milestone in "4. Artifacts" (`docs/roadmap.md`).

**Status:** started on 2026-12-21. The first change, `artifact-model`, is merged (pull request 32, 2026-12-21). The second change, `outside-kinds`, started on 2026-12-22, is built and waits for the owner's review (pull request 33).

## The plan

The owner decided on 2026-12-21 that the milestone is built as four changes, one after the other. Each change is a run of the flow of its own.

1. **`artifact-model`: the artifact model with the local file kind.** A revision has facts. An artifact has one address, `loom:` and its name. A person adds a file with `loom artifact add`, reads the facts with `loom artifact facts`, and lists what a run took in and wrote with `loom artifact list --run`. A step sets facts through the envelope. A run takes in only text from a project artifact for now.
2. **The outside kinds.** A web address is the source of a capture, a copy of what was read. A git commit and an OCI artifact are pointers. This change builds the interface of the storage kinds with the first pointer.
3. **The inputs of a run as artifacts.** The question and the prompt of a start, the frozen file of a snapshot, and the output that a step hands to later steps become artifacts. A person starts a run on a chosen revision of any kind.
4. **The declarations of a step.** Every step declares what it takes in and what it gives out, and gets only what it declares. This change also decides whether the answer of a gate and the conversations with the model become artifacts.

## What this folder holds

- **Decisions that are no ADRs:** `decisions.md`. It holds the choices of the owner on the whole milestone, with the forms that were not chosen.
- **ADRs,** in `docs/adr/`:
  - 0024, "The address of an artifact is the scheme loom and its name".
  - 0025, "The storage kinds are built into Loom behind one interface".
  - 0026, "Loom reads a git commit with the git program".
  - 0027, "Loom reads an OCI registry with the library oras-go".
- **Roadmap:** "4. Artifacts" in `docs/roadmap.md`.
- **Changes:**
  - `artifact-model`, under `openspec/changes/archive/`. Its spec is `artifact-revisions`.
  - `outside-kinds`, under `openspec/changes/outside-kinds/`. Its new spec is `storage-kinds`. It also changes `artifact-revisions`, `snapshots` and `lesson-distilling`.
  - Changes 3 and 4 are not started.
- **Glossary:** the terms Fact, Capture, Storage kind and Pointer are in `GLOSSARY.md`.
