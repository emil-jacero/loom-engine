# Milestone 4: Artifacts

The roadmap describes this milestone in "4. Artifacts" (`docs/roadmap.md`).

**Status:** started on 2026-12-21. The first change, `artifact-model`, is merged (pull request 32, 2026-12-21). The second change, `outside-kinds`, is merged (pull request 33, 2026-12-22). The third change, `run-inputs`, started on 2026-12-22. The owner approved its result on the same day (pull request 34).

## The plan

The owner decided on 2026-12-21 that the milestone is built as four changes, one after the other. Each change is a run of the flow of its own.

1. **`artifact-model`: the artifact model with the local file kind.** A revision has facts. An artifact has one address, `loom:` and its name. A person adds a file with `loom artifact add`, reads the facts with `loom artifact facts`, and lists what a run took in and wrote with `loom artifact list --run`. A step sets facts through the envelope. A run takes in only text from a project artifact for now.
2. **The outside kinds.** A web address is the source of a capture, a copy of what was read. A git commit and an OCI artifact are pointers. This change builds the interface of the storage kinds with the first pointer.
3. **`run-inputs`: what a run takes in gets a name.** The question and the prompt of a start and the frozen file of a snapshot are artifacts of the run. The owner made this change smaller on 2026-12-22. The answers of the owner are in the decisions of the change `run-inputs`, under `openspec/changes/archive/`. Four things wait for a workflow that needs them:
   - named inputs of a workflow
   - the files of a git commit or an OCI artifact for a step
   - a source from outside that is given at a start
   - an artifact of another run as an input
4. **The declarations of a step.** Every step declares what it takes in and what it gives out, and gets only what it declares. The data that a step hands to later steps becomes an artifact here. A thing that is no text, such as a picture or a PDF, came after it, with the Towpath thread `step-files`: a step takes it in and hands it over as a file. This change also decided that the answer of a gate and the conversations with the model become no artifacts (decision 18).

## What this folder holds

- **Decisions that are no ADRs:** `decisions.md`. It holds the choices of the owner on the whole milestone, with the forms that were not chosen.
- **ADRs,** in `docs/adr/`:
  - 0024, "The address of an artifact is the scheme loom and its name".
  - 0025, "The storage kinds are built into Loom behind one interface".
  - 0026, "Loom reads a git commit with the git program".
  - 0027, "Loom reads an OCI registry with the library oras-go".
  - 0032, "A step declares what it takes and gives, and the kernel holds it to that".
  - 0040, "A thing that is no text travels as a file in a folder".
- **Roadmap:** "4. Artifacts" in `docs/roadmap.md`.
- **Changes:**
  - `artifact-model`, under `openspec/changes/archive/`. Its spec is `artifact-revisions`.
  - `outside-kinds`, under `openspec/changes/archive/`. Its new spec is `storage-kinds`. It also changes `artifact-revisions`, `snapshots` and `lesson-distilling`.
  - `run-inputs`, under `openspec/changes/archive/`. It changes `artifact-revisions`, `snapshots` and `feedback-records`.
  - Change 4 went through Towpath, as the thread `step-contract`, and has no change folder. Its new spec is `step-contract`. It also changes `workflow-manifests`, `start-prompt`, `workflow-memory`, `artifact-revisions`, `gate-answers`, `gate-kinds` and `run-viewer`.
  - Files that are no text went through Towpath too, as the thread `step-files`. The new spec is `step-files`. It also changes `step-contract`, `workflow-manifests`, `workflow-memory` and `artifact-revisions`.
- **Glossary:** the terms Fact, Kind, Capture, Storage kind and Pointer are in `GLOSSARY.md`.

## Open points of files that are no text

To see them work with no model and no cost: `loom start stub-files "draw a chart"`, then `loom serve --drain`, then `loom artifact list --run <run>`.

- **The kernel sees the size of a file only when it has left the engine.** A step that writes 50 GB fills the disk before it is refused.
- **The limit counts for each file and not for a step.** A step that takes many large files can fill the temporary folder. That stops `loom serve` for every run, as each fault of the disk does.
- **After a hard kill of `loom serve` during a launch,** the files of that launch stay in the temporary folder.
- **The web API takes at most 32 MB for a new revision,** and a step hands over up to 100 MB.
- **A review gate that shows a picture** fills the viewer with its bytes as text.
- **The snapshot tools read a picture as text.** They do not fail, and a large file beside the text makes `search` slow.
- **A module that returns a text where its `gives` need a folder** fails with a message of Dagger about `export`.
- **An empty file is taken from a step,** and `loom artifact add` refuses one.
- **Never tried:** a real video or sound, a step with a real model that makes or reads a file, and a step module from another computer.
