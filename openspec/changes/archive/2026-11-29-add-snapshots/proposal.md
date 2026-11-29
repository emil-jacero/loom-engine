# Proposal

## Why

Milestone 2 of `docs/roadmap.md` passes when what people said about one run changes the next run. The feedback store holds what people said. `add-project-artifacts` gives a run a slot through which it reads lessons and writes the next revision of them. One part is still missing. A workflow that learns from feedback has nothing to read. A step gets its bundle and nothing else, and no code reads the feedback of more than one run.

ADR 0008 decided that such a workflow never reads the feedback table. It reads a snapshot, which the kernel freezes when the run starts. ADR 0013 decided how a person names what to freeze, and in which form a step gets it. This change builds both. It is the kernel half of recall and has no model step. `add-recall` then builds the distillation workflow that reads the snapshot and writes lessons (ADR 0012).

This change builds on `add-project-artifacts`: the `--slot` flag, the list of revisions, and the slot record of a run. Its build starts after that change is merged.

## What Changes

- **A workflow declares that it reads a snapshot.** The topology takes a `snapshot` block, and a step that reads the snapshot names the argument of its function that takes it.
- **The question of such a run names the workflow to learn from.** `loom start recall "deep-research"` learns from the runs of deep-research. A name that no run in the store has is refused, and no run is created.
- **`loom start` takes the flag `--prompt`.** It carries a person's text beside the question, for every workflow. The input of the run holds the text, and every step finds it in its bundle.
- **The kernel freezes the snapshot when the run is created.** It writes one file: the feedback records of the runs of the named workflow, the list of those runs, and the revisions with their whys of each project artifact that the run bound. The file is stored under its digest, and the run records it.
- **A step gets the snapshot as a folder, beside the bundle.** The folder holds the frozen file, the journal of each listed run up to the record that the file names, and the content of each artifact that a record or a listed revision points at.
- **A person sees what a run froze.** `loom status <run>` names the workflow, the digest and the file.
- **The stub module gets one function that reads a snapshot,** so that a test on a local Dagger engine shows that a real call hands the folder to a real module function.

## Out of scope

- The distillation workflow, its tools, the lesson decisions and the count of outcomes (`add-recall`, ADR 0012).
- A run that learns from more than one workflow, and a selection by anything other than the name of a workflow.
- A flag that names the workflow to learn from. The owner chose the question for that (ADR 0013).
- A copy of the journals or of the artifacts into the artifact store. Only the one frozen file is stored.
- Every artifact of every listed run. The folder holds the artifacts that a feedback record or a listed revision points at.
- A use of `--prompt` by the deep-research workflow or by the stub workflow. The text is in their bundle, and their roles do not read it yet.
- A command that prints or exports a snapshot.
- A check by the kernel of any content that it passes.

## User stories

- As a person who gave feedback on several runs, I want to start a workflow that learns from all of it, so that I say a thing once.
- As a person who starts such a run, I want to name the workflow to learn from as the subject of the command, so that the command reads as what I mean.
- As a person who starts any run, I want to add a text of my own beside the question, so that I steer the run before it spends money.
- As a person who reads the record of a run, I want to see what the run froze, so that I know what it learned from.
- As a workflow author, I want my step to receive the feedback, the run records and the reports as files, so that my role reads them with tools and I write no code against the store.
- As a workflow author, I want the files to stay the same for the whole run, so that a comment that arrives during the run changes nothing in it.

## Capabilities

### New Capabilities

- `snapshots`: how a workflow declares that it reads a snapshot, how the question of its run names the workflow to learn from, what the kernel freezes when the run is created, what the run records, and what a step receives as a folder.
- `start-prompt`: how a person adds a text of their own to a run at its start, and where a step finds it.

### Modified Capabilities

None. The main specs name `loom start` only in scenarios on the topology, and each of those scenarios still holds: a topology with no `snapshot` block starts as before, with any question. `loom status <run>` gets one new line, and it prints that line only for a run with a snapshot. No requirement of an existing spec becomes false.

## Impact

- **Kernel (`internal/kernel`):** the `snapshot` block and the step field in the topology and their check, the selection of the feedback records and the runs of one workflow, the frozen file and its digest in the run start record, and the folder that is written for each launch of a step that names the argument. `Runner.Launch` passes one more argument to such a step.
- **Command line (`cmd/loom`):** `loom start` takes the flag `--prompt`, and it reads the question as a workflow name for a workflow that declares a snapshot. `loom status <run>` prints one line for a snapshot.
- **Modules:** `modules/stub` gets the function `read_snapshot`, which no step of its own workflow calls.
- **Tests:** the stand-in for Dagger of the command tests keeps the folder that it is handed, and the stand-in of the integration tests hands one step of a toy workflow to the real stub module.
- **Public contracts:** the `loom start` command (one flag, and the meaning of the question for a workflow with a snapshot), the topology format (one block and one step field), the input of a run and so the bundle (one optional field), the journal's run start record (one new field), the output of `loom status <run>` (one line), and the layout of the snapshot folder with the fields of its frozen file. The folder is a new contract between the kernel and every workflow that learns from feedback.
- **Breaking:** nothing. A workflow with no `snapshot` block and a start with no `--prompt` behave as before.
- **Dependencies:** none. The change needs `add-project-artifacts` to be merged first.
- **Docs:** `README.md` and `docs/research/loom-v1/feedback-architecture.md`. ADR 0013, the edit of ADR 0012 and the term Snapshot in `GLOSSARY.md` were written in explore and travel with this change.
