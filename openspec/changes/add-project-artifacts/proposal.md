# Proposal

## Why

Milestone 2 of `docs/roadmap.md` passes when what people said about one run changes the next run. The feedback store holds what people said, and a page takes it in. Nothing carries it into a later run yet. A run reads only its own question, the outputs of its own steps and the last gate answer. An artifact has a name only inside its run. When a step writes the same artifact again, the newest one wins and nothing says why it was written again. Nothing above a run has a name, so a text that another run or a person wrote cannot reach a role.

This change gives every artifact a list of revisions, each with a why. It gives Loom a project artifact, which is shared across runs, and a slot through which a run reads one revision of it and writes the next (ADR 0011). It is the first of two changes. The second, `add-recall`, adds the workflow that writes lessons from feedback (ADR 0012).

## What Changes

- **Every artifact that a step returns is a revision.** A run can write the same artifact more than once, such as a plan after each round of comments. Each write is the next revision. A revision is a file that never changes, stored under its digest, and the list only grows.
- **BREAKING: every revision carries a why.** Each artifact in the envelope that a step returns needs a field `why`. A launch that returns an artifact with no why fails. The author of a module adds a why to each artifact that its steps return. The deep-research workflow and the stub workflow are changed here.
- **Every artifact has one name that is unique in the project.** A run's own artifact is named by its run, as `<run>/<name>`. A project artifact has a plain name and is shared across runs. The project is the store on this machine for now.
- **A workflow declares its slots.** The topology takes a list of slot names, once for the whole workflow. Each slot has a description, and it is marked when a step writes through it.
- **A run is attached to a project artifact when it starts.** `loom start` takes the flag `--slot <slot>=<project artifact>`, with `@<revision>` or with none. The run records the name, the revision and the digest. A slot with no flag is empty.
- **Every step receives the content of a filled slot.** The content is part of the bundle. The code of a role decides whether it uses it.
- **A step writes the next revision of a project artifact through a bound slot.** No `loom` command adds a revision from a run or from a file.
- **A name with no revision means the newest revision that counts:** one that a person made, or one that a delivered run wrote. A draft of a run that has not ended is not picked up by another run.
- **A person edits a project artifact in an editor.** `loom artifact edit` opens it in the editor named in `EDITOR`. A saved change becomes the next revision, with the person's why.
- **A person reads and lists revisions.** `loom artifact show` prints one revision, and `loom artifact list` prints the project artifacts or the revisions of one artifact.
- **The deep-research workflow reads lessons.** It declares the slot `recall`, and its three roles put the text of each lesson into their prompts. The stub workflow declares the slot too.

## Out of scope

- The distillation workflow that writes lessons, the frozen copy of the feedback, and the folder that the distiller reads (`add-recall`, ADR 0012).
- The full format of a lesson. This change fixes only the part that a reading role needs: a list of lessons, each with a text.
- A tool that a role calls to write an artifact. The envelope stays the way a step hands artifacts to the kernel.
- A workflow module that writes through a slot. Only the stand-in of the tests does, until `add-recall`.
- A command that adds a revision from a run or from a file.
- A default that fills a slot with no flag, and a step that names its own slots.
- A check of the content of a revision by the kernel.
- A command that removes an artifact or a revision.

## User stories

- As a person who reviews a plan, I want each new draft to be a revision that says why it was written, so that I see what my comments changed.
- As a person who runs a workflow, I want to give a run a text that is kept and improved over time, so that I say a thing once.
- As a person who starts a run, I want to name the revision that it reads, so that I know what each run was told.
- As a person who finds a wrong lesson, I want to edit it in my editor and say why, so that later runs and later readers know.
- As a person who compares runs, I want to start a run with no lessons, so that I see what the lessons change.
- As a workflow author, I want to declare a slot in my topology, so that my roles read and write context that outlives a run.

## Capabilities

### New Capabilities

- `artifact-revisions`: what an artifact and a revision are, how each artifact that a step returns becomes a revision with a why, and how a person edits, reads and lists revisions.
- `workflow-slots`: how a workflow declares its slots, how a run binds a slot at its start, which revision it reads, what a step receives, and how a step writes through a slot.
- `lesson-reading`: how the roles of the deep-research workflow read the texts of the lessons in the slot `recall`.

### Modified Capabilities

None. Inside a run, an artifact is still found by its short name, and the newest delivery wins. No requirement of an existing spec becomes false. The envelope is described in no spec, so its new field is an added requirement.

## Impact

- **Kernel (`internal/kernel`):** the fields `why` and `slot` of an artifact in the envelope and their check, a table of revisions in the store, the revisions of a step in the transaction of its end record, the list of slots in the topology, the slot record in the run start record, and the slot content in the bundle.
- **Command line (`cmd/loom`):** the commands `loom artifact edit`, `show` and `list`. `loom start` takes the flag `--slot`. `loom status <run>` prints what each slot held.
- **Modules:** `modules/research` and `modules/stub` give a why for each artifact and declare the slot `recall`. The roles of `modules/research` read the lesson texts.
- **Public contracts:** the envelope that a step returns (one required field, which breaks it, and one optional field), the commands and their output, the topology format (one new block), the schema of the store (one new table), the bundle that a step receives (one new field), and the journal's run start record and step end record (new fields).
- **Breaking:** the pull request title carries `!`, and its body ends with the footer that says how a module author adds the why.
- **Dependencies:** none.
- **Docs:** `README.md`, `docs/roadmap.md` and `docs/research/loom-v1/feedback-architecture.md`. ADR 0011, ADR 0012 and `GLOSSARY.md` were written in explore and travel with this change.
