# Design

## Context

A run reads three things today: its question, the last output of each of its steps, and the last gate answer. The kernel builds them into one bundle, which is the same for every step (`internal/kernel/sqlite.go`, `Bundle`). A step hands its artifacts to the kernel in the envelope that it returns (`internal/kernel/envelope.go`). The kernel stores each one as a file named by its SHA-256 digest, and the end record of the step names it. A name exists only inside a run. When a step runs again and returns the same name, the newest delivery wins (`cmd/loom/feedback.go`, `find`), and nothing says why the artifact was written again. Nothing above a run has a name, and `loom start` takes a module and a question and nothing else.

Milestone 2 has to bring what people said about earlier results into later runs. The explore of recall ended with two decisions: ADR 0011 on artifacts, revisions and slots, and ADR 0012 on recall as a distillation workflow. The owner split the work into two changes. This one builds ADR 0011 and the reading side of lessons in the deep-research workflow. It has no new model step. `add-recall` builds the workflow that writes lessons.

The owner reviewed a first plan at the plan gate and changed two points (q20, q21 in `questions.yaml`). Revisions are generic: every artifact that a run writes has revisions, and no `loom` command adds a revision from a run or from a file. Every revision carries a why. This plan is rewritten after those comments.

The words artifact, project artifact, revision, slot and lesson are defined in `GLOSSARY.md`.

## Goals / Non-Goals

**Goals:**

- Every artifact that a step returns is a revision with a why, and a person can list the revisions of an artifact and read each one.
- A run is attached to a project artifact at its start, reads one revision of it through a slot, and its record shows which one.
- A step writes the next revision of a project artifact through a bound slot.
- A person corrects a project artifact in an editor and says why.
- The roles of the deep-research workflow read the texts of the lessons in the slot `recall`.

**Non-Goals:**

- The distillation workflow, its tools and what it reads (`add-recall`).
- The full format of a lesson, and any check of it by the kernel.
- A tool that a role calls to write an artifact. A module decides how its role produces content. The envelope stays the way a step hands artifacts to the kernel.
- A default that fills a slot with no flag, and a step that names its own slots.
- A measurement of whether lessons improve a report. That is `recall-experiment`.

## Decisions

### The agent's reading, approved at the plan gate

These three points are the agent's reading of the owner's comments at the plan gate. No answer of the owner stated them. Each one shapes a public contract, so they went first in the second review of the plan. The owner approved that review on 2026-11-28, and `gates.json` holds the outcome.

- **F1. A step writes the next revision of a project artifact through a bound slot.** The run is attached to the project artifact at its start, with the same flag that a reading run uses. A step that returns an artifact for that slot adds the next revision. So one mechanism serves the later distiller: it reads the earlier recall revision and writes the next one through the same slot. The details are A16 and A17. If the owner rejects this, slice S6 falls and the rest stands.
- **F2. Each artifact in the envelope needs a why, and that breaks the envelope.** The owner said that every revision carries a why, also one from an agent or a workflow (q21). The envelope is how a step hands over an artifact, so each artifact in it gets a required field `why`. The envelope is a public contract of Loom. A module that returns an artifact with no why fails its launch after this change. The proposal marks this as BREAKING, and the pull request title carries `!`. The details are A7 and A19.
- **F3. "Newest" means the newest revision that counts.** A revision counts when a person made it, or when the run that wrote it is delivered. A run that is started with a name and no revision binds that one. A draft of a run that still waits at a gate is not picked up by another run. This keeps the owner's earlier rule that the project owner approves each change of recall (`docs/research/loom-v1/feedback.md`): the delivery of the writing run, after its gate, is the approval. The detail is A15.

### Decided by the owner

1. **What a slot receives is a project artifact with revisions.** A project is the store on this machine for now (q4).
2. **A run is attached to a project artifact when it starts, with a flag,** with a revision or with none (q6).
3. **Revisions are generic.** A run can write the same artifact more than once, and each write is a revision. Workflows produce several artifacts of various kinds. No `loom` command adds a revision from a run or from a file (q20, which replaces q7).
4. **Every revision carries a why,** also one from an agent or a workflow (q21).
5. **A person corrects a text by editing it.** `loom artifact edit` stays, and it reads `EDITOR` and no other variable (q12, q15, q22).
6. **The roles read only the texts of the lessons.** One unit is called a lesson (q9, q10).
7. **The work is two changes.** This is the first (q13).
8. **The kernel part is tested at `run(ctx, args, out)` and at `ParseTopology`,** with no Dagger engine (q16).
9. **The workflow part is tested in the module's Python tests, and with one case on a local Dagger engine** (q17).

### Assumptions from explore

The agent made these choices in explore and told the owner each one. No answer of the owner confirms them.

- **A1.** The list of revisions only grows. To go back, a person names the older revision at the start of a run, or saves its content again with the edit command (c3).
- **A2.** A name with no revision is resolved once, when the run starts. Every step of the run reads that revision (c4).
- **A3.** A flag for a slot that the workflow does not declare is refused, and no run is created. A declared slot with no flag is empty (c5).
- **A4.** The slots are declared once for the whole workflow, and the content of a filled slot is in the bundle of every step. The code of a role decides whether it uses the content (c6).

### Assumptions from propose

- **A5. Names.** A slot name and the name of a project artifact hold lowercase letters, digits and hyphens, start with a letter or a digit, and have at most 64 characters. A run's own artifact has the project name `<run>/<name>`, such as `<run>/plan.md`. Inside its run it keeps its short name. A project artifact has no slash in its name, so the two kinds never collide.
- **A6. The slots block.** The topology takes an optional `slots` object at its top level. It maps each slot name to an object with a `description` and an optional `write`. `write` is true when a step of the workflow writes revisions through the slot. An empty description is refused.
- **A7. The envelope.** Each artifact gets a required field `why`, a text that is not empty, and an optional field `slot`. An envelope that breaks either rule is no valid envelope. The launch then fails by the existing rule: the step is launched once more, and a second failure ends it as `invalid` (ADR 0003).
- **A8. One revision for each returned artifact.** Each artifact of a valid envelope adds one revision, in the transaction that writes the end record of the step. The number is the last number of that name plus one. Equal content still adds a revision, because a write with a new why is an event of its own. The file is stored once, under its digest.
- **A9. Inside a run nothing moves.** The end record of a step still names its artifacts, now each with its revision and its why. A gate, a review page and a feedback record still find an artifact by its short name in the run, and the newest delivery wins. So no requirement of an existing spec becomes false.
- **A10. The store.** One new table holds the revisions of every artifact. It is created when the store is opened, so a store that exists needs no migration. An artifact of a run that ended before this change has no row, and its run still names it in the journal. The maker of a revision by hand is `person`, with no name, as the author of a feedback record is.
- **A11. The commands.** `loom artifact edit <name> -m <why>`, `loom artifact show <name>[@<revision>]` and `loom artifact list [<name>]`. `show` and `list <name>` take a project artifact and a run's own artifact. `list` with no name prints the project artifacts only.
- **A12. The edit command.** It takes a project artifact only. It writes the newest revision that counts to a temporary file, or an empty file for a new name, starts the value of `EDITOR` with the file as the last argument, and waits. The value can hold arguments, such as `code --wait`. Saved content that is not empty and that differs is the next revision. An unchanged file, an empty file and an editor that ends with an error add nothing. The why is checked before the editor starts.
- **A13. Content.** The content of a step's artifact is the string of the envelope, as today. The content of a revision by hand is text in UTF-8.
- **A14. The flag.** `--slot <slot>=<project artifact>` or `--slot <slot>=<project artifact>@<revision>`, once for each slot, before or after the question.
- **A15. The newest revision that counts.** It is the newest revision whose maker is a person, or a run with the status delivered. `@<revision>` names any revision. A slot without `write` that is bound to a name with no revision that counts is refused. `loom artifact show <name>` with no revision prints the newest revision of the list, whoever made it.
- **A16. A write through a slot.** An artifact of the envelope that names a slot adds the next revision of the project artifact that the run bound to that slot. It adds no revision of a run's own artifact. The slot has to be declared with `write`, and the run has to have bound it. Otherwise the envelope is not valid. The run goes on reading the revision of its start (A2). A step that runs again finds its own earlier draft in the outputs of the bundle, as today.
- **A17. A new name.** A slot with `write` can be bound to a project artifact that has no revision yet. The first write is revision 1. The bundle then names the project artifact for that slot, with no revision and no content. A slot without `write` cannot be bound to a new name.
- **A18. The record and the bundle.** The run start record holds, for each filled slot, the project artifact, the revision and the digest. There is no new journal event. `loom status <run>` prints one line for each filled slot. The bundle gets a `slots` field: an object by slot name, each with `artifact`, `revision`, `digest` and `content`. A run with no filled slot has no such field.
- **A19. The why of the two workflows.** The code of each step writes it, and no prompt changes. The stub workflow gives a fixed sentence for each artifact. In the deep-research workflow, the why of `plan.md` says that it is the first plan, or that it was revised after the answer at the gate, with the comment. The why of a source names the search query or the address that returned it. The why of `report.md` says from how many findings the report was written.
- **A20. No workflow writes through a slot yet.** In this change only the stand-in for Dagger of the command tests does. `add-recall` brings the first workflow that does.
- **A21. What a reader needs of a lesson.** The content of the slot `recall` is a JSON object with a list `lessons`. A reading role uses the field `text` of each lesson and ignores every other field. `add-recall` fixes the other fields.
- **A22. Which roles read.** The three roles of the deep-research workflow, `scope`, `research` and `write`, each read every lesson text, in the order of the list, in one section of the prompt. The section names the texts as lessons from feedback on earlier runs, and says to check that a lesson fits the task before it is used. With no lesson, the prompt is the same as today.
- **A23. Content that a role cannot read.** Building the prompt fails with an error that names the slot. The launch then fails by the existing rule, and a second failure ends the step as `invalid`. No model is called, because the prompt is built first.
- **A24. The stub workflow** declares the slot `recall`, without `write`, and makes no use of the content.
- **A25. The sample bundle.** One file in `cmd/loom/testdata/` holds a bundle with a filled slot. A kernel test checks that the kernel writes the `slots` field of that file, and the Python tests of `modules/research` read the same file.
- **A26. The docs.** The sentence on recall in `docs/roadmap.md` follows ADR 0012. `docs/research/loom-v1/feedback-architecture.md` names five changes in place of four. `README.md` describes revisions, the `why` of the envelope, the `loom artifact` commands and the flag.

### How a revision is made and read

1. A step returns an envelope. Each artifact in it has a name, a content and a why, and it can name a slot.
2. The kernel checks the envelope. It stores each content under its digest. In the transaction of the step's end record, it adds one revision for each artifact: of `<run>/<name>`, or of the project artifact that the named slot is bound to.
3. A person runs `loom artifact edit`. The saved text is the next revision of a project artifact, with the person's why.
4. A person starts a run with the flag. The kernel checks the slot against the `slots` block and resolves the project artifact to one revision: the named one, or the newest that counts. The run start record names it.
5. Before each step, the kernel builds the bundle. It reads the slots from the run's own record, reads each content by its digest, and puts both in the `slots` field. The code of a role builds its prompt from it.

### Check against the ten principles

- **1, the kernel never calls a model:** the new kernel code stores, resolves and passes text.
- **2, every step ends in a closed outcome:** an envelope with no why, or with a slot that is not allowed, is no valid envelope. It is a failed launch, not a new outcome.
- **4, record, then act:** the revisions of a step are added in the transaction of its end record. The slot record is part of the run start record, in the transaction that creates the run. A file is stored before its row, so a row never points at a missing file.
- **5, the journal holds what the model saw:** the lesson texts are part of a prompt, and each model call is recorded whole.
- **6, a step starts from the record:** the bundle takes the slots from the run's own record, never from the newest state of the store.
- **7, the kernel knows no workflow:** the kernel names no slot and reads no content. The name `recall` and the form of a lesson live in the modules.
- **8, model output is checked:** this change adds no model output. A role checks the content that it reads.
- **9, artifacts never change:** a revision is a file under its digest, and the table only grows.
- **10, boring tools:** no new dependency.
- Principle 3 is not touched.

## Risks / Trade-offs

- **The envelope breaks.** Every module that returns an artifact has to give a why. The two workflow modules of this repo are changed here. A module outside this repo fails its launch until it is changed, and the reason names the field.
- **A why from code says less than a why from a model.** The two workflows write it in the code of the step, so it states the occasion and not a judgement. That keeps this change free of model calls. A later workflow, such as the distiller, lets its role write the why.
- **The table grows with every artifact.** The research step returns one file for each source, so one run adds tens of rows. A row is small, and `loom artifact list` with no name leaves the artifacts of runs out.
- **A person forgets the flag.** The run then has no lessons, and nothing says so. `loom status <run>` shows what each slot held. A default is left for later (ADR 0011).
- **A broken hand edit shows late.** The kernel does not check content, so a lessons file that is no longer JSON is found by the first step of the next run, which then ends as `invalid`. That costs one run and no model call.
- **A lesson is text that a role follows.** Whoever can write a revision can steer every later run that reads it. Today that is the one person at the machine, and the stand-in of the tests. `add-recall` adds a writer that reads feedback and run records, and it has to treat that risk.
- **A draft is in reach by its number.** `@<revision>` binds any revision, also one of a run that has not ended. That is a person's explicit choice.

## Slices

### S1: The topology takes a list of slots
Delivers: every scenario of "A workflow declares its slots".
Seam: `ParseTopology`, a pure function in `internal/kernel` (decided by the owner in this explore, q16).
Depends on: none
Done when: `ParseTopology` reads a well-formed `slots` block with and without `write`, and refuses a slot with no description and a slot name that breaks the rule, each with an error that names the slot.

### S2: The deep-research workflow gives a why for each artifact
Delivers: every scenario of "The deep-research workflow gives a why for each artifact that it returns".
Seam: the code of `modules/research`, called as plain Python functions in the module's own tests (decided by the owner in this explore, q17).
Depends on: none
Done when: the functions that build the artifacts of the steps `scope`, `research` and `write` return each artifact with a why, and the prompts of the roles are the same as before.

### S3: Every artifact that a step returns is a revision with a why
Delivers: every scenario of "An artifact has a name that is unique in the project and a list of revisions", of "A revision records its content, its maker and its why", of "Every artifact that a step returns is a revision", of "A step gives a why for each artifact that it returns", of "A person reads a revision" and of "A person lists the revisions of an artifact".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests (decided by the owner in this explore, q16).
Depends on: S2
Done when: a run whose step returns `plan.md` twice shows two revisions with their whys in `loom artifact list <run>/plan.md`, `loom artifact show <run>/plan.md@1` prints the first content, and a step that returns an artifact with no why ends as `invalid` after its second launch.

### S4: A person edits a project artifact in an editor
Delivers: every scenario of "A person edits a project artifact in an editor" and of "A person lists the project artifacts".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with `EDITOR` set to a script (decided by the owner in this explore, q16).
Depends on: S3
Done when: `loom artifact edit` with an `EDITOR` script that writes a text makes revision 1 of a new name, a second call with a script that changes the text adds revision 2 with the given why, a script that changes nothing adds none, and `loom artifact list` prints the project artifact.

### S5: A run binds a slot and every step receives its content
Delivers: every scenario of "A run binds a slot when it starts", of "A run records what each slot held", of "A run keeps the revision of its start" and of "Every step receives the content of a filled slot".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests, which keeps the bundle it is handed (decided by the owner in this explore, q16).
Depends on: S1, S4
Done when: a run that is started with `--slot` hands its step a bundle whose `slots` field equals the `slots` field of the sample bundle file, and `loom status <run>` names the slot, the project artifact, the revision and the digest.

### S6: A step writes the next revision through a bound slot
Delivers: every scenario of "A step writes the next revision of a project artifact through a bound slot" and of "A name with no revision means the newest revision that counts".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests (decided by the owner in this explore, q16).
Depends on: S5
Done when: a step that returns an artifact for a bound slot with `write` adds the next revision of the project artifact, a run that is started with the name alone binds that revision only after the writing run is delivered, and an artifact that names a slot without `write` fails the launch.

### S7: The roles of the deep-research workflow read the lesson texts
Delivers: every scenario of "A role of the deep-research workflow reads the texts of the lessons" and of "A role refuses content that it cannot read".
Seam: the prompt code of `modules/research`, called as plain Python functions in the module's own tests, with the sample bundle file (decided by the owner in this explore, q17).
Depends on: S5
Done when: the prompt of each of the three roles, built from the sample bundle file, holds each lesson text and no other field of a lesson, and the prompt built from a bundle with no slot equals the prompt of today.

### S8: The workflows declare the slot recall
Delivers: every scenario of "The deep-research workflow and the stub workflow declare the slot recall".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file, with the real modules and a local Dagger engine, as one case in the existing integration tests of `cmd/loom` (decided by the owner in this explore, q17).
Depends on: S1, S5
Done when: `loom start` of the stub workflow and of the deep-research workflow, each with `--slot recall=<project artifact>`, creates the run, and `loom status <run>` names the slot.
