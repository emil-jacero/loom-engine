# Proposal

## Why

Milestone 2 has to show that what people say about a result makes the next run better. The feedback store holds what people said. A run reads lessons through the slot `recall`, and a workflow that learns from feedback gets a snapshot as a folder. One part is still missing: nothing writes the lessons. ADR 0012 decided that a distillation workflow writes them, on a person's command. This change builds that workflow. It is the sixth change of milestone 2, and the module half of recall. The first workflow that it learns from is `choice` (ADR 0014).

Three modules now need the code that talks to a model. The owner decided that they share one Python package, and that no module holds a copy (ADR 0015). This change makes that move first.

## What Changes

- **One shared Python package.** A new folder `modules/role` holds the conversation with the model, the check of a reply, the envelope of a step and the reader of the lesson texts. The research module and the choice module import it and lose their copies. This move changes no behaviour.
- **Three tools over a snapshot folder.** A new Dagger module, `modules/snapshot`, holds a snapshot folder and offers three functions to a model: `files` lists the files with their sizes, `read` returns a cut of one file, and `search` says where a text stands in the files. They know no workflow and no journal format.
- **The recall workflow.** A new workflow module, `modules/recall`, with the workflow `recall`. A person starts it with `loom start modules/recall <workflow> --slot recall=<project artifact>`. Its step `distill` reads the snapshot of that workflow and writes the next revision of the lessons through the slot. Its gate `review` has the answers `approve` and `revise`.
- **The rules of the distiller.** The model returns one decision for each earlier lesson: keep, change with a reason, or drop with a reason. It adds new lessons whole. For each new comment and each new correction, it links the record to a lesson, makes a new lesson, or sets the record aside with a reason. Code checks the reply, builds the next revision and gives each new lesson its id. A kept lesson stays the same, byte for byte.
- **The count.** Code counts, for each lesson, in how many reviewed runs that had the lesson a linked record still came. No model writes an outcome.
- **The review.** The step writes a review text beside the lessons. It shows each lesson with its decision, the reason of a change or a drop, its records and its count, and each record that was set aside. The page of the gate shows it.
- **The form of the recall artifact.** One JSON object with three lists: `lessons`, `links` and `set_aside`. The roles of other workflows still read only the text of each lesson.

Out of scope:

- No change to the kernel, to the `loom` commands, to the topology format or to the store.
- No change to what the deep-research roles and the choice role ask their models.
- The rules of the experiment, a pass over the question set, and any eval script. They belong to `recall-experiment`. This change does not touch `eval/choice.py`.
- A real model run. The build and its tests call no model. The first distiller run needs the owner's word.
- A schedule, or any start of a distiller run that no person gave.
- A run that learns from more than one workflow.
- A limit on the size of the lesson texts (ADR 0012, point 11).
- A different part of the lessons for each role.

## User stories

- As a person who gave feedback on several runs, I want one command that turns it into lessons, so that I say a thing once.
- As the person who approves the lessons, I want to read each decision with its reason before it counts, so that no lesson changes in silence.
- As the person who approves the lessons, I want to see what was set aside and why, so that I notice a record that mattered.
- As a person who reads the lessons later, I want to see how often feedback on a lesson still came, so that I judge a lesson by a count and not by an opinion.
- As a person who starts a distiller run, I want to add a text of my own, so that I steer the run before it spends money.
- As a workflow author, I want one package for the code that talks to a model, so that a fix reaches every workflow at once.
- As a workflow author, I want tools that read a snapshot folder, so that my role reads deep and I write no tool.

## Capabilities

### New Capabilities

- `role-package`: what the shared Python package offers to a role: the check of a reply, the envelope of a step and the reader of the lesson texts, with no Dagger SDK needed to test them.
- `snapshot-tools`: the three functions through which a model reads a snapshot folder: the list of the files, a cut of one file and a search for a text.
- `recall-workflow`: how a person starts a run of the recall workflow, what its step takes and returns, when the step ends before a model call, and how a person reviews the draft at its gate.
- `lesson-distilling`: the form of the recall artifact, which feedback records are new, what the reply of the model has to hold, how code builds the next revision and counts the outcome of each lesson, what the prompt holds and what the review text shows.

### Modified Capabilities

None. No requirement of a main spec becomes false. The spec `lesson-reading` still holds: a role reads the list `lessons` and the field `text` of each lesson, and the two new lists stand beside that list. The spec `role-package` holds the scenario that guards this.

## Impact

- **New folders:** `modules/role/` (a plain Python package, no Dagger module), `modules/snapshot/` and `modules/recall/` (Dagger modules, with their generated code). Two scopes in `dagger.toml`, and three lines in `scripts/test.sh`.
- **Changed modules:** `modules/research` and `modules/choice` import the package. Their files `chat.py` and `role.py` go, and their copies of the lesson reader go. Each `pyproject.toml` names the package with a path source of uv.
- **Tests:** Python tests in `modules/role/tests`, `modules/snapshot/tests` and `modules/recall/tests`. A sample snapshot folder under `internal/kernel/testdata/`. One case in `internal/kernel` and one case in `cmd/loom`, both on a local Dagger engine. No test calls a model.
- **Public contracts:** the form of the recall artifact, which binds the recall workflow and each workflow that reads lessons. The three functions of `modules/snapshot`, which another module calls. The workflow `recall` itself: its question, its slot, its gate and its two artifacts.
- **Breaking:** nothing. No command, no topology field and no stored format changes.
- **Dependencies:** no package from outside the repo. Each module names `loom-role` with a path source (ADR 0015), and `modules/recall` takes the generated client of `modules/snapshot` (ADR 0012, point 7).
- **Order:** the build starts after `add-choice-workflow` is merged, because the first slice edits `modules/choice`.
- **Docs:** `README.md`, `AGENTS.md`, `docs/commits.md`, `docs/program-design.md` (the folder tree), `docs/snapshots.md` and `docs/research/loom-v1/feedback-architecture.md`, and the status lines of ADR 0012 and ADR 0015. ADR 0015 and the edit of ADR 0012 were written in explore and travel with this change.
