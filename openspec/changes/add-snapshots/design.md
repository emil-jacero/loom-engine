# Design

## Context

A step gets one file from the kernel today: the bundle, with the input of the run, the last output of each step and the last gate answer (`internal/kernel/sqlite.go`, `Bundle`). The Dagger runner writes the bundle into a temporary folder and passes it as `--bundle <file>` (`internal/kernel/dagger.go`, `Launch`). A step names its secrets by argument in the topology, and the runner passes each one as a flag. `loom start` takes a module and a question, and the input of a run is `{"question": "…"}` (`cmd/loom/main.go`, `start`). The store reads feedback records for one run only (`internal/kernel/feedbackstore.go`, `Feedback`). No code selects records across runs, and no code freezes anything.

Three decision records bind this change. ADR 0008 point 6: a workflow never reads the feedback table, the kernel writes the records that it selects as one artifact when the run starts, and the run names that digest. ADR 0012 point 7: the distiller reads files that the kernel passes, with tools that search inside them. ADR 0013: the question of a run that learns from feedback names the workflow to learn from, `loom start` takes `--prompt`, and a step gets the snapshot as a folder.

The owner split the work of recall once more in the explore of `add-recall`. This change is the kernel half. It calls no model and adds no workflow. `add-recall` builds the distillation workflow on top of it.

This change builds on `add-project-artifacts`, which is not merged yet: the `--slot` flag of `loom start`, the list of revisions of a project artifact, and the slot record in the run start record. The build of this change starts after `add-project-artifacts` is merged.

The words artifact, project artifact, revision, slot and snapshot are defined in `GLOSSARY.md`.

## Goals / Non-Goals

**Goals:**

- A workflow declares in its topology that it reads a snapshot, and which argument of a step takes it.
- A person starts such a run with the name of the workflow to learn from as its question, and adds a text of their own with `--prompt`.
- The kernel freezes one file when the run is created, and the run records its digest.
- A step that asks for it receives the frozen file, the journals and the artifacts as a folder, and the folder is the same at every launch of the run.
- One test on a local Dagger engine shows that a real call hands the folder to a function of a real module.

**Non-Goals:**

- The distillation workflow, its tools and its lessons (`add-recall`).
- Tools that read the folder. A module that learns from feedback brings its own.
- A selection by anything other than the name of one workflow.
- A use of the prompt by the roles of the deep-research workflow.
- A change of the schema of the store.

## Decisions

### Decided by the owner

1. **The question of a run with a snapshot names the workflow to learn from** (q4). The agent recommended a flag `--snapshot <workflow>`. The owner chose the question, because the workflow to learn from is the subject of the run.
2. **`loom start` takes the flag `--prompt` for a person's text beside the question** (q4, q6). The agent chose the name `--comment`, and the owner replaced it.
3. **The work is two changes, and this is the first** (q5).
4. **The kernel half is tested at `run(ctx, args, out)` and at `ParseTopology`,** with no Dagger engine (q7).
5. **One case on a local Dagger engine shows that a real call hands the folder to a real module function** (q8).

### Choices of the agent in explore

The agent made these choices in explore and told the owner each one. No answer of the owner stated them. The owner approved the plan that holds them at the plan gate on 2026-11-28, and `gates.json` holds the outcome. ADR 0013 marks the same points in its status line.

- **E1. A step gets the snapshot as a folder, beside the bundle** (c2). The bundle is read whole by every step, and the journals are tens of megabytes.
- **E2. A workflow declares the snapshot in its topology, and each step that reads it names the argument of its function,** as a step names its secrets today. A question that names no workflow of the store is refused at the start (c4).
- **E3. Only one file is frozen and stored.** The journals and the artifacts are written into the folder again at each launch (c5). A journal only grows and an artifact never changes, so a journal up to a named record, and a file under its digest, are frozen with no copy.
- **E4. The flag `--prompt` works for every workflow,** and the input of the run holds the text (the part of c3 that q6 left standing).

### The finding of the prototype

The design rested on one fact that only running code settles: `dagger api call` hands a folder of the host to a module function, as it hands the bundle file today. A prototype on Dagger v1.0.0-beta.28 settled it. Its files are in `evidence/01-folder-argument/`.

- The flag form is `--<argument> <absolute host folder>`, the same form as `--bundle`. The function takes an argument of the type `Directory`, lists its entries and reads a file in it.
- A folder of 22 files and 32 MB took 3.48 s on the first call and 0.71 s on the second.
- A function with `cache="never"` saw a changed file on the next call.
- An object of a second module with a `Directory` field read a file of the folder and returned a cut. A role can bind such an object as its tools.

### Assumptions from propose

The agent made these choices while it wrote this plan. No answer of the owner stated them. The owner approved them with the plan at the plan gate on 2026-11-28. The ones that shape a public contract are marked.

- **A1. The declaration (public contract).** The topology takes an optional object `snapshot` at its top level, with one field `description`, a text that is not empty. A step takes an optional field `snapshot`, which holds the name of the argument of its function that takes the folder, such as `"snapshot": "records"`. The name holds lowercase letters, digits and underscores, starts with a letter, and has at most 64 characters. It is not `bundle`, and it is not a name in the `secrets` of the same step. Only an agent step names it. A step that names it in a topology with no `snapshot` block is refused. A block that no step reads is allowed.
- **A2. The name of the workflow (public contract).** For a workflow with a `snapshot` block, `loom start` removes the spaces at the ends of the question and compares the rest with the workflow name of each run in the store. That name is the `name` of the topology, which `loom status` prints in its WORKFLOW column. At least one run has to have it. The check runs before the run is created, and the error names the question. Two modules that return the same workflow name count as one workflow.
- **A3. A workflow can learn from its own runs.** No rule forbids its own name as the question. The run that is being created is not in its own frozen file.
- **A4. A run that has not ended is listed.** Every run of the named workflow is listed, in any status, with its status. Its journal goes up to its last record at the freeze. Its feedback records are listed as every other record.
- **A5. The frozen file (public contract).** It is one JSON object with four fields. `workflow` is the name. `runs` is a list in the order of creation, and each entry holds `id`, `status`, `module_digest`, `input`, `created`, `slots` and `journal_end`. `slots` holds, for each slot that the run bound, the `artifact`, the `revision` and the `digest`. `journal_end` is the number of the last journal record of that run at the freeze. `feedback` is a list in the order of the store. Each entry is the record in the JSON format of a feedback record, with its `id`, its `time`, and the `run` and the `step` that it belongs to. A record that the kernel marked as failed keeps its mark. `revisions` is an object by the name of a project artifact, and each value is a list of entries with `revision`, `digest`, `maker`, `time` and `why`. The file holds no time of its own. So two runs that freeze the same content name the same digest, and the artifact store holds the file once.
- **A6. The revisions in the file.** The file lists every revision, at the freeze, of each project artifact that the new run bound to a slot, whoever made it. A draft of a run that has not ended is in the list. A run that bound no slot gets an empty `revisions` object. A slot with `write` that is bound to a new name gives that name with an empty list.
- **A7. The folder (public contract).** It holds `snapshot.json`, the frozen file. It holds `journals/<run id>.jsonl` for each listed run: one JSON object on each line, with `seq`, `time`, `event`, `step`, `attrs` and `body`, in the order of the journal, up to `journal_end`. It holds `artifacts/<digest>` for each artifact that a listed feedback record points at and for each listed revision, where `<digest>` is the name that the artifact store gives the file. An artifact that no listed record and no listed revision points at is not in the folder, also when a listed journal names it.
- **A8. How a folder is made.** The kernel writes the folder for each launch of a step that names a snapshot argument, into the temporary folder of that launch, and removes it with that folder. It reads the digest of the frozen file from the run start record of the run, reads `journal_end` of each run from the frozen file, and copies each artifact file by its digest. It never reads the newest state of the feedback table for a launch. The runner passes the folder as `--<argument> <folder>`, with each underscore of the argument written as a hyphen, as it does for a secret. `Runner.Launch` gets the path of the folder from the kernel.
- **A9. The record (public contract).** The run start record gets a field `snapshot` in its attributes, with `workflow` and `digest`. There is no new journal event and no change of the schema of the store. `loom status <run>` prints one line that starts with `snapshot` and holds the workflow, the digest and the path of the file in the artifact folder. The bundle gets no field for the snapshot: a step that reads it has the folder.
- **A10. The prompt (public contract).** `loom start` takes `--prompt "<text>"` at most once, before or after the question, as it takes `--slot`. The text is not empty and does not hold only spaces. A text that is not valid UTF-8 is refused: the input of a run is JSON, and JSON cannot hold such a text unchanged (decided by the owner at verify, 2026-11-29). The input of the run is then `{"question": "…", "prompt": "…"}`. With no flag the input has no field `prompt`. The text is stored and passed unchanged. The run start record holds the input, as today. `loom status` prints nothing new for it.
- **A11. The module of the engine case.** The stub module has one topology, and its name is `deep-research`. A `snapshot` block there would force every run of the stub workflow to name a workflow as its question, which breaks the tests that start it. So the stub module gets one function, `read_snapshot(bundle, records)`, that no step of its own topology calls, as its functions `page` and `probe` are. The engine case starts a toy workflow whose topology comes from a file, as the integration test of `loom open` does. The stand-in for Dagger of the integration tests hands the one step of that toy workflow to the real `dagger` on the real stub module, with the kernel's own arguments. No new module is added.
- **A12. The stand-in keeps the folder.** The stand-in script of the command tests copies the folder that it is handed into the folder of its module, beside the copy of the bundle that it already keeps. A test reads the copy.
- **A13. The docs.** `README.md` describes the `snapshot` block, the question of a run with a snapshot, the flag `--prompt` and the layout of the folder. `docs/research/loom-v1/feedback-architecture.md` names six changes, with `add-snapshots` before `add-recall`.

### How a snapshot is made and read

1. A person runs `loom start <module> "<workflow>"`, with `--slot` and `--prompt` as they wish.
2. The command reads the topology. It has a `snapshot` block, so the command takes the question as a workflow name and checks that a run of that workflow exists.
3. The kernel selects the runs of that workflow and their feedback records, and the revisions of each project artifact that the new run binds. It writes them as one file and stores the file under its digest.
4. The kernel creates the run. The run start record names the workflow and the digest, in the transaction that creates the run.
5. Before each launch of a step that names a snapshot argument, the kernel writes the folder: the frozen file, each journal up to its named record, and each artifact file. The runner passes the folder beside the bundle.
6. The function of the step reads the files, or hands the folder to the tools of its role.

### Check against the ten principles

- **1, the kernel never calls a model:** the new kernel code selects rows, writes files and passes a folder.
- **2, every step ends in a closed outcome:** a refused start creates no run. There is no new outcome.
- **3, every end is final:** the kernel reads the runs that it lists and changes none of them.
- **4, record, then act:** the frozen file is stored before the transaction that creates the run, and the run start record names its digest in that transaction. A file that no run names is a file under its digest and harms nothing.
- **5, the journal holds what the model saw:** this change calls no model. A later role that reads the folder through tools has each tool result in its recorded conversation.
- **6, a step starts from the record:** the folder is built from the run's own record at each launch, never from the newest state of the store.
- **7, the kernel knows no workflow:** no kernel code names a workflow or a step. One point is new and worth a look at the plan gate. For a topology that declares a snapshot, `loom start` reads the question as a workflow name. The kernel wrote that field itself from the command line, and the topology asks for this reading. The owner decided it in ADR 0013.
- **8, model output is checked:** this change adds no model output.
- **9, artifacts never change:** the frozen file is stored once under its digest. The folder is a copy in a temporary folder, and nothing in the artifact folder is overwritten.
- **10, boring tools:** no new dependency.

## Risks / Trade-offs

- **The folder is written at each launch.** Its size grows with the runs of the named workflow. 18 research runs hold 27 MB of journal, and the prototype passed 32 MB in 3.48 s. ADR 0013 names the growth as a reason to review.
- **The question has a fixed meaning for a workflow with a snapshot.** A person who types a sentence gets an error that names it. A later change of that meaning breaks the command.
- **Two modules with the same workflow name are one workflow for a snapshot.** The stub workflow and the deep-research workflow share the name `deep-research`. That matters only in a store that holds runs of both, which is a test store.
- **A report with no feedback is not in the folder.** Its journal names it, and its content stays in the store. A role that needs it has no way to read it yet. `add-recall` shows whether that is a gap.
- **The folder holds text that people and web pages wrote.** A feedback record and a recorded conversation can hold an instruction. This change passes files and runs no model. `add-recall` adds the first role that reads them, and it has to treat that risk.
- **A prompt is free text for every workflow, and most roles ignore it today.** A person who gives a prompt to the deep-research workflow changes nothing yet, and nothing says so.
- **The frozen file lists drafts.** The revisions of a run that has not ended are in the list, with their maker. A reader tells a draft from a revision that counts by the maker and by the status of that run.
- **This plan rests on a change that is not merged.** A change of `add-project-artifacts` during its build or its verify can make a detail of this plan false. The plan gate of this change and the first slice of its build read the merged state.

## Slices

### S1: The topology takes a snapshot declaration
Delivers: every scenario of "A workflow declares that it reads a snapshot".
Seam: `ParseTopology`, a pure function in `internal/kernel` (decided by the owner in this explore, q7).
Depends on: none
Done when: `ParseTopology` reads a topology with a `snapshot` block and a step that names an argument, and refuses a block with no description, a step field with no block, a gate that names an argument, an argument name that breaks the rule and an argument that the step already uses, each with an error that names the block or the step.

### S2: loom start takes a prompt
Delivers: every scenario of "A person adds a prompt to a run at its start", and the scenario "The text reaches a step unchanged".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests, which keeps the bundle it is handed (decided by the owner in this explore, q7).
Depends on: none
Done when: a run that is started with `--prompt` hands each of its steps a bundle whose input holds the text unchanged, a run with no flag hands a bundle whose input has no field `prompt`, and an empty prompt, a prompt that is not valid UTF-8 and a second prompt each fail with no run created.

### S3: A run with a snapshot names its workflow and freezes one file
Delivers: every scenario of "The question of a run with a snapshot names the workflow to learn from", of "The kernel freezes the snapshot when the run is created", of "The frozen file lists each run with its state", of "The frozen file lists the revisions of each bound project artifact" and of "A run records what it froze", and the scenario "A prompt does not name the workflow to learn from".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests (decided by the owner in this explore, q7).
Depends on: S1, S2
Done when: `loom start` of a stand-in workflow with a snapshot and the question `deep-research` creates a run whose `loom status` names the workflow, a digest and a file, that file lists the runs and the feedback records of `deep-research` only and the revisions of the bound project artifact, and a question that names no workflow fails with no run created.

### S4: A step receives the snapshot as a folder
Delivers: every scenario of "A step that names a snapshot argument receives the snapshot as a folder", of "The folder holds the journal of each listed run" and of "The folder holds the artifacts that the frozen file points at".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests, which keeps the folder it is handed (decided by the owner in this explore, q7).
Depends on: S3
Done when: the stand-in is handed a folder whose `snapshot.json` equals the frozen file, with one journal file for each listed run that ends at the named record and one artifact file for each digest that a record or a revision points at, a step with no snapshot argument is handed no folder, and a second launch gets the same content after a new feedback record.

### S5: A real Dagger call hands the folder to a module function
Delivers: every scenario of "A real Dagger call hands the folder to a module function".
Seam: the `loom` commands on a real SQLite file, on a local Dagger engine, with a step that is a function of the real stub module, as one case in the existing integration tests of `cmd/loom` (decided by the owner in this explore, q8).
Depends on: S4
Done when: the integration case delivers a run whose step is the function `read_snapshot` of the real stub module, and the output of that step names the workflow and the id of the one feedback record.
