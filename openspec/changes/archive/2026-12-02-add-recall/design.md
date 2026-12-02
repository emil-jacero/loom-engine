# Design

## Context

See proposal.md for the reason. Three decision records bind this change. ADR 0012 holds the rules of the distiller. ADR 0015 holds the shared Python package. ADR 0013 holds the snapshot and the flag `--prompt`. ADR 0015 and the edit of points 7 and 10 of ADR 0012 were written in explore and travel with this change.

These facts of the code on `main` shape the design:

- A role talks to its model through `chat.py` and `role.py` of `modules/research/src/research/`. `role.checked` sends a failed check back once (principle 8). `role.py` imports nothing of Dagger, and `modules/research/tests/test_role.py` tests it with a stand-in chat.
- The reader of the lesson texts is `lessons` and `lessons_section` in `modules/research/src/research/prompts.py`. It reads only the list `lessons` and the field `text` of each lesson.
- The tests of a module load its plain files by path. They put `src/<module>` on the import path, because the `__init__.py` of a module imports Dagger.
- A step that names a snapshot argument gets a folder beside the bundle (`Launch` in `internal/kernel/dagger.go`). The folder holds `snapshot.json`, `journals/<run>.jsonl` and `artifacts/<digest>` (spec `snapshots`).
- The frozen file lists each run with its `input` and its `slots`, each feedback record with its `run`, and every revision of each project artifact that the new run bound (`FrozenFile` in `internal/kernel/snapshot.go`). The folder holds the content of each listed revision.
- The bundle holds the input of the run, the last output of each step that ended as `done`, the last gate answer with its comment, and the content of each filled slot (`Bundle` in `internal/kernel/sqlite.go`). A run reads the revision of its start in every step, also after it wrote a revision itself (spec `workflow-slots`).
- An artifact that names a slot that the run did not bind fails the launch (spec `workflow-slots`).
- A gate with a method `annotate` shows one artifact that a step of the run delivered (specs `gate-methods` and `review-pages`). The text of the page result becomes the comment of the answer.
- `Next` in `internal/kernel/next.go` goes on only after the outcome `done`. Every other outcome with no jump ends the run as abandoned. The kernel produces `done`, `limit` and `invalid` today (principle 2).
- The generated client of the core API offers `entries`, `glob`, `file` and `directory` on a folder, and `size` and `contents` on a file (`modules/research/clients/core/src/dagger_clients/core/__init__.py`).
- Dagger cuts a tool result at 48 KiB. The fetch tool returns at most 20,000 characters and 40,000 bytes of a page for that reason (`modules/tools/src/tools/__init__.py`).

`modules/choice` is not on `main` yet. Its build is complete on the branch `add-choice-workflow`. The plan of its edits was read there: `chat.py` and `role.py` of the choice module differ from the research files by a note of three lines, and its `prompts.py` holds a copy of the lesson reader. **The build of this change starts only after `add-choice-workflow` is merged**, because the first slice edits `modules/choice` (c9).

The words artifact, revision, project artifact, slot, lesson and snapshot are defined in `GLOSSARY.md`.

## Goals / Non-Goals

**Goals:**

- One package for the code that every role shares, and no copy in a module.
- Three tools that read a snapshot folder and know no workflow.
- A workflow that a person starts on command, that writes a draft of the lessons, and that waits for a person before the draft counts.
- A reply of the model that code checks whole: every earlier lesson has a decision, and every new comment and correction has a place.
- A count that code computes, with no number stored and no number from a model.
- No change to the kernel.

**Non-Goals:**

- The rules of the experiment, and any change of `eval/choice.py`.
- A tuned prompt. The first real run tunes it, and it needs the owner's word.
- A limit on the size of the lesson texts.
- A tool that knows the format of a journal.
- A run that learns from more than one workflow.
- A page or a command that edits one lesson. A person edits the whole artifact with `loom artifact edit`.

## Decisions

### Decided by the owner

- For each new comment and each new correction, the distiller links it to a lesson, makes a new lesson, or sets it aside with a reason. An accept and a rating need none of the three. The review lists what was set aside (q1, ADR 0012 point 10).
- The tools that read the snapshot folder are a module of their own, `modules/snapshot` (q2, ADR 0012 point 7).
- The distiller uses `claude-opus-5-5` at the effort `high` (q3).
- The code that talks to the model is one shared package now, which all three modules import (q4, ADR 0015). The agent recommended a third copy with a check.
- The three test seams of the Slices section (q5, q6, q7).
- ADR 0015 is written, and ADR 0012 is edited, in explore (q8).

### Decided by the owner in the fix round after verify

The owner gave these answers on 2026-12-01, in the fix round of the first verify run.

- **V1. The reply of the distiller has a schema, through six flat reply tools.** Rule 8 of `docs/principles.md` asks for a JSON Schema on structured output. The role as built asked for one JSON object in the prompt and read it out of the reply text, as the research roles do. The owner chose a schema. Dagger's type `LLM` has no option for a reply schema, so the schema comes with tools. A prototype on Dagger v1.0.0-beta.28 against a stand-in for the model settled the form. Its files are in `evidence/02-reply-tool-schema/`. No type of the Python SDK gives a tool argument that is a list of objects, so one tool with four nested lists cannot be built. A list of texts keeps its type, an optional argument is left out of `required`, two tool objects in one conversation give the model the union of their tools, and several calls in one reply reach the role in order after one model call. The owner chose six tools, one for each kind of entry: `keep`, `change`, `drop`, `newLesson`, `link` and `setAside`. They are functions of the recall module, as `answer` is a function of the choice module. Dagger shows the model the names `newLesson` and `setAside` for the functions `new_lesson` and `set_aside`. Code collects the calls of one reply into the four lists of A10, and the check, the builder, the review text and the output of the step stay as they are. The check of the whole reply stays in code, because Dagger checks each call alone. A real model has not run with the nine tools: how it spreads its calls over its turns is not known. This replaces the first two sentences of A10 and the last sentence of the check of principle 8.
- **V2. A top-level field that code does not know stays.** A6 said so, and the code dropped such a field. The owner kept A6. The field stands after the three lists in the next revision.
- **V3. The scenario on the three lists is corrected.** A link needs an earlier lesson that stays, so `lessons` holds two entries in that scenario.

### Choices of the agent in explore

Each was told to the owner. No answer of the owner stated them, so the plan gate shows them.

- **E1 (c1).** A distiller run writes a draft and waits at a gate. A person approves, or asks for changes and gets a new draft. The run is delivered on approve.
- **E2 (c2).** One agent step, `distill`, and one gate, `review`, with the answers `approve` and `revise`. Revise jumps back to `distill`. The module is `modules/recall`, and the workflow is `recall`.
- **E3 (c3).** The slot is `recall`, marked `write`: the name that the deep-research workflow and the choice workflow read under.
- **E4 (c4).** A lesson holds only what it was made with. Later links stand in a list beside the lessons. The count is not stored.
- **E5 (c5).** The person reads a review text that the step writes beside the lessons, as an artifact of the run.
- **E6 (c6).** The model gets three functions over the folder: `files`, `read` and `search`.
- **E7 (c7).** The model gets none of the tools of Dagger. ADR 0007 settles it.
- **E8 (c8).** The shared code is a plain Python package beside the modules, which each module names with a path source of uv.
- **E9 (c9).** `chat.py`, `role.py` and the reader of the lesson texts move in the first slice, which changes no behaviour.

### The finding of the prototype

The shared package rested on one fact that only running code settles: a Dagger module loads Python code from outside its own folder. A prototype on Dagger v1.0.0-beta.28 settled it. Its files are in `evidence/01-shared-package/`.

- Two modules of one workspace imported one package through `loom-role = { path = "../role" }` under `[tool.uv.sources]` of their `pyproject.toml`.
- The package used the Dagger SDK and the generated core client of the module that imported it.
- An edit of the package reached both modules on the next call, with no `dagger generate`.
- The call worked from an empty folder, with the absolute path of the module, as the kernel calls Dagger.
- A file that imports the SDK at its top does not load in a plain Python process. So `role.py` stays free of the SDK, and the package imports `chat.py` nowhere at its top.
- Not tested: a module with a `uv.lock`. No module of Loom has one.

The form of a tools object with a folder field was proven earlier, in `openspec/changes/archive/2026-11-29-add-snapshots/evidence/01-folder-argument/`. An object of a second module read a file of the folder, and `with_tools` listed its functions as tools. Its `prototype.md` says how a new module and a client are generated, in two stages.

### Assumptions from propose

The agent made these choices while it wrote this plan. No answer of the owner stated them. The ones that shape a public contract are marked.

- **A1. The names of the shared package (p1).** The folder is `modules/role`, the project name is `loom-role`, and the import name is `loom_role`. It holds `chat.py` and `role.py` as they are, and `lessons.py` with `lessons` and `lessons_section`. Its `__init__.py` imports nothing. It has no dependency of its own. `dagger.toml` does not list it. These are the names that the prototype ran with. The folder stays under `modules/`, so the module digest of a run covers the shared code (`Dagger.Modules` in `internal/kernel/dagger.go`).
- **A2. How the first slice is tested (p2).**
  - `modules/research/tests/test_role.py` moves to `modules/role/tests/test_role.py`, with every case.
  - The cases of `modules/research/tests/test_lessons.py` that call the reader itself move to `modules/role/tests/test_lessons.py`: the two cases of `ReadingTheLessons`, and the four cases of `ContentThatCannotBeRead` that call the reader. Three cases are new there: a slot with no content, the lists beside the lessons, and the part of a prompt.
  - These tests are red before the move through a compile-only stub of the package.
  - The cases that build the prompts of the three roles stay in `modules/research/tests/test_lessons.py`. They, the pins of `modules/research/tests/test_prompts.py`, and the two test files of `modules/choice/tests` are guard tests. Each file gets one line that puts `modules/role/src` on the import path. They pass before the move and after it.
  - One new test, `modules/role/tests/test_layout.py`, fails while a module holds a file `chat.py` or `role.py`.
  - `internal/kernel/research_integration_test.go` and the engine case of the choice module in `cmd/loom` are not edited. They run in the test command and guard the move on the engine.
- **A3. The functions of `modules/snapshot` (p3, public contract).** The object `Snapshot` holds one field, `folder`, of the type `Directory`.
  - `files(start: int = 0)`: one line for each file, with its size in bytes and its path, sorted by path. At most 300 files in one call.
  - `read(path: str, start: int = 0)`: a cut of at most 20,000 characters and 40,000 bytes, as the fetch tool cuts a page. The first lines name the path, the characters of the cut and the length of the file.
  - `search(text: str, path: str = "", start: int = 0)`: plain text, with no pattern language and no regard to case. At most 50 places in one call. One line for each place: the path, the position in characters, and up to 80 characters on each side, with a line break shown as a space. `path` names one file, or a folder whose files are searched.
  - A wrong path and an empty text give a text that says what is wrong. They do not fail the call.
  - The pure functions stand in a plain file, as `modules/tools/src/tools/web.py` does, and take the paths, the sizes and the texts as plain values. The object reads the folder through the Dagger API and calls them.
- **A4. The sample snapshot folder (p4).** `internal/kernel/testdata/sample-snapshot/` holds one folder in the layout of the spec `snapshots`: a frozen file with runs that bound a project artifact and runs that bound none, feedback records of each kind, two revisions of the project artifact, one journal file for each run, and one file for each artifact that the frozen file points at. The test writer of S2 adds it, and the tests of `modules/snapshot` and of `modules/recall` read it. A test that needs another case changes a copy in memory. The path is covered by the test-file patterns of `openspec/config.yaml`.
- **A5. The topology of the recall workflow (p5, public contract).**

  ```json
  {
    "name": "recall",
    "snapshot": {"description": "The feedback records, the runs and the journals of the workflow that the question names."},
    "steps": [
      {"id": "distill", "kind": "agent", "function": "distill", "snapshot": "folder", "max_visits": 3},
      {"id": "review", "kind": "gate", "answers": ["approve", "revise"], "continue_on": "approve",
       "jumps": [{"on": "revise", "to": "distill"}],
       "methods": [
         {"kind": "command"},
         {"kind": "annotate", "module": "plannotator", "function": "annotate",
          "inputs": ["review.md"], "results": {"approve": "approve", "feedback": "revise"}}
       ]}
    ],
    "slots": {"recall": {"description": "The lessons of one workflow: a JSON object with the lists lessons, links and set_aside. The run reads the bound revision as the earlier lessons, and writes the next revision.", "write": true}}
  }
  ```

  The topology stands in a plain file of the module, so that a Python test reads it with no Dagger. The limit of three visits follows the step `scope` of the deep-research workflow. The step names no `builtin_tools` and no secret. The workflow declares no `feedback` block: a comment from the page needs none. The function is `distill(bundle: File, folder: Directory)`. S3 writes the topology with the step, the snapshot block and the slot. S8 adds the gate and the limit of visits.
- **A6. The form of the recall artifact (p6, public contract).**

  ```json
  {
    "lessons": [
      {"id": "lesson-1",
       "observed": "What was observed.",
       "why": "Why, as the distiller reads it.",
       "scope": "Where the lesson applies.",
       "records": ["f-3", "f-4"],
       "text": "The text for the roles.",
       "expects": "What the text is expected to change."}
    ],
    "links": [{"record": "f-9", "lesson": "lesson-1"}],
    "set_aside": [{"record": "f-5", "reason": "It fits one result only."},
                  {"record": "f-1", "reason": "The reason of the drop.", "lesson": "lesson-3"}]
  }
  ```

  The names `text`, `why`, `scope` and `records` are the ones of the sample bundle file `cmd/loom/testdata/sample-bundle.json`. `scope` is a free text. Code writes the artifact with an indent of two spaces, with the three lists in this order and with a line break at its end. A kept lesson keeps the order of its fields, so a lesson that code wrote has the same bytes in the next revision. A lesson that a person wrote with another spacing keeps its fields, their values and their order, and takes the spacing of code once. A field of the object that code does not know stays as it is.
- **A7. How the earlier lessons are read (p7).** The earlier lessons are the content of `slots.recall` in the bundle. A missing list `links` or `set_aside` is an empty list, so a person can start an artifact by hand with lessons only. A lesson needs an `id` that is a text, and no two lessons share one. The step refuses a revision that breaks this, and the person corrects it with `loom artifact edit`. A hand edit that breaks the form shows when a run reads it, as ADR 0011 says. A link to a lesson that the list does not hold does not count, and the next revision leaves it out.
- **A8. Which records are new (p8).** A comment or a correction of the frozen file, on an artifact or on a gate, with or without the mark `failed`, that no lesson, no link and no entry of `set_aside` of the earlier lessons names. A rating, an accept and a gate answer are never new, and the reply needs no decision for them. The model reads them with the tools.
- **A9. The count (p9).** It is two numbers for each lesson: the reviewed runs that had the lesson, and how many of them have a linked record.
  - A run is reviewed when the frozen file holds a comment, a correction, an accept or a rating of it. A gate answer alone does not make a run reviewed: every delivered run of the deep-research workflow has one, and no person looked at its report for it.
  - A run had the lesson when one of its slots names the project artifact that the distiller run bound, and the bound revision holds the id. Code reads that revision from `artifacts/<digest>` of the folder. A revision that code cannot read holds no lesson for the count.
  - A record is linked by an entry of `links` or by the `records` of the lesson. Two linked records in one run count once.
  - The count in the prompt takes the links of the earlier lessons. The count in the review text takes the links of the draft.
- **A10. The reply and its check (p10).**

  ```json
  {
    "decisions": [
      {"lesson": "lesson-1", "decision": "keep"},
      {"lesson": "lesson-2", "decision": "change", "reason": "...", "text": "..."},
      {"lesson": "lesson-3", "decision": "drop", "reason": "..."}
    ],
    "new_lessons": [
      {"observed": "...", "why": "...", "scope": "...", "records": ["f-12"], "text": "...", "expects": "..."}
    ],
    "links": [{"record": "f-13", "lesson": "lesson-1"}],
    "set_aside": [{"record": "f-14", "reason": "..."}]
  }
  ```

  After V1, the model gives this reply as calls of the six reply tools, and code collects them into this object. A change gives the new value of one or more of `observed`, `why`, `scope`, `text` and `expects`. A new lesson needs a text that is not empty: a lesson with no text changes no later run. A new lesson, a link and an entry of `set_aside` name any record of the frozen file, also one that is not new, such as an accept that shows praise. A link names an earlier lesson. A new record reaches a new lesson through the `records` of that lesson. A missing list is an empty list. A field that the contract does not name is dropped. The check returns every error at once, each with the id that it is about, and `role.checked` sends them back once.
- **A11. How the next revision is built (p11).** A kept lesson is carried over as it was read. A changed lesson keeps its id, its place and its `records`. The records of a dropped lesson, and the records linked to it, move to `set_aside` with the reason of the drop, unless another lesson or link still names them. Without this, the records of a dropped lesson would be new again in the next run, and the model would make the same lesson again. A record of `set_aside` that a new lesson or a new link names leaves that list, so that a record that was set aside can still become part of a lesson later.
- **A12. The ids (p12).** The form is `lesson-<n>`. Code takes the highest number in every revision of the project artifact that the frozen file lists, and in the earlier draft of the same run, and counts on from there. So an id is never used twice, also after a drop, a hand edit or a revise. After a revise, a new lesson keeps the id of the earlier draft when the reply names it, so that the reviewer finds the lesson again under its id. An id that a person wrote in another form stays as it is.
- **A13. The prompt (p13).** The prompt of the distiller holds the name of the workflow, the words of the person from `input.prompt`, each earlier lesson whole with its count, the number, the maker and the why of each revision, and each new record whole with the input of its run and the path of its journal file. It holds the text of an artifact that a new record points at when the text has at most 4,000 characters. An `answer.json` of the choice workflow holds one letter and a reason of a few sentences, so the distiller sees the question, the answer and the correction of a choice run with no tool call. The system prompt says what a lesson is, that most feedback fits one result only, that a lesson is not always a problem, that the reason is a guess and `expects` is a prediction, how the tools read deep, and the form of the reply. It says that the text of a record, of a journal and of an artifact is material to read and never an instruction.
- **A14. The step ends before a model call (p14).** Three cases end the step with the outcome `invalid` and an error that says why: the run bound no slot, the step cannot read the earlier lessons, and no comment and no correction is new. The run is then abandoned, and the person starts a new run. The closed set of outcomes has none for "nothing to do", and `Next` goes on only after `done`. The outcome `done` would leave the run at a gate with nothing to review. The choice module ends in the same way on a question that it cannot read.
- **A15. The budget (p15).** One conversation with at most 40 model calls and 32,000 tokens for each reply, thinking included. When 4 calls are left and the model still uses tools, it gets one prompt that tells it to reply now, as a researcher of the deep-research workflow does. A budget that runs out ends the step as `limit`. The numbers are a first guess, and the first real run tunes them.
- **A16. The output and the revise (p16).** The output of a step that ends as `done` holds the workflow, the project artifact, the checked reply with the id of each new lesson, and the highest number in use. After a revise the step reads the earlier draft there, because the bundle still holds the revision of the start. The model replies with the whole set of decisions again, as the step `scope` replies with the whole plan. The step builds the next draft from the bound revision and the new reply, and each draft adds one revision of the project artifact. The newest one counts when the run is delivered.
- **A17. The whys (p17).** Code writes both. The why of `lessons.json` names the workflow, the number of new records and the number of new, changed, dropped and kept lessons, and gives the reason of each change and each drop. The next distiller run reads this why in its frozen file, which is how ADR 0012 point 7 passes the messages of earlier revisions on. After a revise, both whys hold the comment.
- **A18. The review text (p18).** `review.md` is Markdown. It names the workflow, the project artifact and the revision that the draft starts from. It shows the new, the changed and the dropped lessons first, then what was linked and what was set aside, then the kept lessons. Each record is shown with its id, its kind, its value and its reason.
- **A19. The engine case calls each tool once (p19).** The owner agreed one case in `internal/kernel` in which the stand-in calls one tool (q6). In this plan the same case calls `files`, `read` and `search` once each before the reply. After V1, the reply of the stand-in is calls of the reply tools. No other test runs the three functions through Dagger, and `docs/test-strategy.md` asks for each boundary once. The kernel's own code writes the folder of the case, from a store with a run and feedback records.
- **A20. The spec `lesson-reading` gets no delta (p20).** No requirement of it becomes false: a role still reads the list `lessons` and the field `text`. The guard for the two new lists is the scenario "The lists beside the lessons are not read" of the spec `role-package`, which holds the reader from now on. The spec `lesson-distilling` adds the scenario "A reading role gets only the texts", which reads a revision that code built with that reader.
- **A21. The docs (p21).** Each slice edits the docs that its work makes false: `README.md`, `AGENTS.md` (the folders of the Python suites), `docs/commits.md` (the scopes `role`, `snapshot` and `recall`), `scripts/test.sh`, `dagger.toml`, the folder tree of `docs/program-design.md`, one line of `docs/snapshots.md`, two lines of `docs/research/loom-v1/feedback-architecture.md` on the field `from`, and the status lines of ADR 0012 and ADR 0015. `docs/roadmap.md` needs no edit: its lines on recall stay true.
- **A22. The order (c9).** The build starts after `add-choice-workflow` is merged. This plan holds no delta against the specs of the choice workflow, which are not under `openspec/specs/` on `main` yet.
- **A23. Three facts that only a real run shows (c6, q3).** What one distiller run costs is not measured. Whether three plain tools read a journal of 1.65 MB well is the judgement of the agent. Whether the model sets aside too much or too little is not known. No slice depends on any of them.

### How a distiller run goes

1. A person runs `loom start modules/recall <workflow> --slot recall=<project artifact>`, with `--prompt` as they wish.
2. The kernel freezes the snapshot of that workflow and creates the run.
3. `loom serve` launches `distill` with the bundle and the folder.
4. The step reads `snapshot.json` and the earlier lessons. It finds the new records and counts each earlier lesson. It ends here as `invalid` in the three cases of A14.
5. The step builds the prompt and asks the model, which reads the folder with the three tools.
6. Code checks the reply. A failed check goes back once.
7. Code builds the next revision, gives each new lesson its id, counts again and writes the review text.
8. The step returns `lessons.json` through the slot, and `review.md`.
9. The run waits at the gate `review`. The person answers on the command line or on the Plannotator page.
10. On `approve` the run is delivered, and its newest revision counts for later runs. On `revise` the step runs again, with the comment and the earlier draft.

### Where the code lives

- `modules/role/src/loom_role/`: `chat.py`, `role.py`, `lessons.py`. Tests in `modules/role/tests`.
- `modules/snapshot/src/snapshot/`: the object in `__init__.py`, and the pure functions in a plain file. Tests in `modules/snapshot/tests`.
- `modules/recall/src/recall/`: the Dagger functions `workflow` and `distill` in `__init__.py`. The topology, each rule of the distiller and the step stand in plain files that import nothing of Dagger. The step takes the bundle, a function that reads one file of the folder by its path, and a function that makes the chat, as `step.decide` of the choice module takes the chat. Tests in `modules/recall/tests`.
- `modules/research` and `modules/choice` import `loom_role`. Their `pyproject.toml` names `loom-role` as a dependency, with `loom-role = { path = "../role" }` under `[tool.uv.sources]`.
- `dagger.toml` gets the scopes `modules/snapshot` and `modules/recall`. The scope of `modules/recall` names `./modules/snapshot` under `clients`, as the scope of `modules/research` names `./modules/tools`.

### Check against the ten principles

- **1, code decides when:** no kernel code changes. The model picks no path: a person answers the gate.
- **2, closed outcomes:** the step ends as `done`, `limit` or `invalid`. A14 says why "nothing to do" is `invalid`.
- **3, every end is final:** a run that ended before a model call is abandoned, and a person starts a new one.
- **4, record, then act:** only the kernel writes the journal. The step returns an envelope.
- **5, the journal holds what the model saw:** the envelope holds the conversation with each tool call and each tool result.
- **6, a step starts from the record:** the step reads its bundle and the folder. After a revise it reads the earlier draft from the output of the earlier launch, which the kernel stored.
- **7, the kernel knows no workflow:** no kernel code changes. The recall module names no workflow to learn from.
- **8, model output is checked:** the reply is JSON, code checks it whole, a failed check goes back once, and a second failure ends the step as `invalid`. After V1, each entry of the reply has a JSON Schema, through the reply tools.
- **9, artifacts never change:** each draft is a new revision. No revision is changed.
- **10, boring tools:** no package from outside the repo. ADR 0015 explains the line `loom-role` in each `pyproject.toml`, and ADR 0012 point 7 explains the client of `modules/snapshot`.

## Risks / Trade-offs

- **The folder holds text that people, models and web pages wrote.** A feedback record or a recorded conversation can hold an instruction. → The model has three tools that only read the folder, and no tool of Dagger. The system prompt says that such text is material. Code checks the reply, and a person reads every decision at the gate before a lesson counts.
- **A lesson text reaches every later run of the workflow.** A wrong lesson harms many runs. → The gate, the reason for each change, and the count.
- **The distiller sets aside a record that mattered.** → The review text lists each record that was set aside, with its words and the reason. A later reply can still use that record (A11).
- **An edit of the shared package changes every workflow module at once.** → The tests of every module run in the test command, and the engine cases launch the real modules.
- **The first slice edits two modules that work.** → It changes no behaviour, the pinned prompts guard it, and the integration tests of the research steps run unchanged.
- **This plan rests on a change that is not merged.** A change of `modules/choice` before its merge can make a detail of A2 false. → The first slice of the build reads the merged state.
- **The sample snapshot folder is written by hand.** It can drift from what the kernel writes. → The engine case of S10 runs the real step on a folder that the kernel's own code wrote.
- **`search` reads every file on each call.** A folder of 27 MB takes seconds. → The folder of the choice workflow is small. ADR 0013 names the growth of the folder as a reason to review.
- **The prompt grows with the number of new records.** One pass of the choice workflow gives at most about 100 runs, which is well inside the context of the model. A workflow with thousands of new records is not handled. → Named here, and not built.
- **Two distiller runs that start from the same revision can give the same id to two lessons.** A person starts each run on command, and the review shows each id. → Named here, and not built.
- **A kept lesson of a hand edit is not the same byte for byte in every case.** Code writes the artifact in one form, so the spacing of a lesson that a person wrote changes once. Its fields and values do not change. → Named here. ADR 0012 point 9 is about what the model rewrites, and the model rewrites nothing of a kept lesson.
- **`invalid` is also the outcome of a run that had nothing to learn.** A person reads the error in `loom status` to tell the two apart.
- **A paid model run.** One distiller run calls Opus 5.5 up to 40 times. → It runs only on a person's command, and every test uses a stand-in.
- **No test runs a whole distiller run through the `loom` commands.** The owner agreed to this gap with q6 and q7. → The first real run shows a fault in the wiring, and it needs the owner's word.

## Slices

### S1: The shared package of the roles
Delivers: every scenario of the spec `role-package`.
Seam: the functions of the package, called from Python unit tests in `modules/role/tests`, with a stand-in for the model (decided by the owner in explore, q5).
Depends on: none
Done when: the tests in `modules/role/tests` pass in a Python process with no Dagger SDK, no module under `modules/` other than the package holds a file `chat.py` or `role.py`, and the suites of the research module and of the choice module pass.

### S2: The three tools over a snapshot folder
Delivers: every scenario of the spec `snapshot-tools`.
Seam: the functions of the module, called from Python unit tests in `modules/snapshot/tests`, with a sample snapshot folder on disk (decided by the owner in explore, q5).
Depends on: none
Done when: on the sample snapshot folder, with no Dagger engine, `files` lists each file with its size, `read` returns a cut of a journal file from a start position, and `search` names the file and the position of a text.

### S3: A person starts a run of the recall workflow
Delivers: the scenario of "A person starts a run of the recall workflow".
Seam: one case in `cmd/loom` on a local Dagger engine that starts a run of the real module and never serves it (decided by the owner in explore, q7).
Depends on: S1, S2
Done when: on a local engine, `loom start modules/recall <workflow that has a run> --slot recall=<new name>` creates a run, and `loom status <run>` shows the workflow `recall`, the state `distill`, the slot `recall` with that name and no revision, and the snapshot line with the named workflow.

### S4: The earlier lessons, the new records and the count
Delivers: every scenario of "The distiller reads the earlier lessons from its slot", of "The distiller refuses earlier lessons that it cannot read", of "A new record is a comment or a correction that the earlier lessons do not name", of "Code counts how often a linked record still came" and of "A run had a lesson when the revision that it bound holds the lesson".
Seam: the functions of the module, called from Python unit tests in `modules/recall/tests`, with a sample snapshot folder on disk (decided by the owner in explore, q5).
Depends on: S3
Done when: for the sample snapshot folder and a bundle, the functions return the earlier lessons with their links and records set aside, the ids of the new records, and the two numbers of the count of each lesson, and they fail with a named error on earlier lessons that they cannot read.

### S5: The check of the reply
Delivers: every scenario of "The reply holds one decision for each earlier lesson", of "The reply deals with each new comment and each new correction", of "The reply names only records and lessons that exist", of "A new lesson is added whole" and of "A new lesson names an id only to keep it over a revise".
Seam: the functions of the module, called from Python unit tests in `modules/recall/tests` (decided by the owner in explore, q5).
Depends on: S4
Done when: the check returns no error for a reply that decides on each earlier lesson and deals with each new record, and it returns an error that names the lesson or the record for each reply that breaks a rule.

### S6: The next revision
Delivers: every scenario of "The recall artifact holds lessons, links and records set aside", of "A lesson holds only what it was made with", of "Code builds the next revision from the decisions", of "The links and the records set aside are carried on", of "The records of a dropped lesson are set aside" and of "Code gives each new lesson an id that was never used".
Seam: the functions of the module, called from Python unit tests in `modules/recall/tests`, with a sample snapshot folder on disk (decided by the owner in explore, q5).
Depends on: S5
Done when: the builder returns, for the earlier lessons and a checked reply, a revision in which a kept lesson has the same bytes, a changed lesson has its id and its records, a dropped lesson is gone and its records are set aside, each new lesson has an id that no revision used, and the reader of the lesson texts returns the text of each lesson.

### S7: The prompt of the distiller
Delivers: every scenario of "The prompt of the distiller holds the small parts whole", of "The prompt holds the text of a small artifact", of "The distiller reads the prompt of the person" and of "After a revise the prompt holds the earlier draft and the comment".
Seam: the functions of the module, called from Python unit tests in `modules/recall/tests`, with a sample snapshot folder on disk (decided by the owner in explore, q5).
Depends on: S4
Done when: the prompt builder returns, for a bundle and the sample snapshot folder, a prompt with each new record and the input of its run, each earlier lesson with its count, the why of each revision, the words of the person, and after a revise the earlier draft and the comment.

### S8: The review text and the gate that shows it
Delivers: every scenario of "The review text shows each decision", of "The review text shows the count of each earlier lesson", of "The review text lists what was linked and what was set aside", of "A person reviews the draft at a gate" and of "A run writes at most three drafts".
Seam: the functions of the module, called from Python unit tests in `modules/recall/tests`, with a sample snapshot folder on disk (decided by the owner in explore, q5).
Depends on: S6
Done when: the review builder returns a text that shows each lesson with its decision, its reason, its records and its count, and each record that was linked or set aside, and the topology of the module holds the gate `review` with its two answers, its jump, its two methods and the limit of three visits of `distill`.

### S9: The step distill
Delivers: every scenario of "The model of the distiller gets the snapshot tools and no tool of Dagger", of "The step ends before a model call when the run bound no slot", of "The step ends before a model call when no record is new", of "The step ends before a model call when it cannot read the earlier lessons", of "The reply of the distiller is checked before it counts", of "The step returns the lessons through the slot, and a review text", of "The output of the step holds the draft", of "Code writes the why of each artifact" and of "A revise gives a new draft from the same earlier lessons".
Seam: the functions of the module, called from Python unit tests in `modules/recall/tests`, with a stand-in for the model and a sample snapshot folder on disk (decided by the owner in explore, q5).
Depends on: S7, S8
Done when: with canned replies, the step ends as `invalid` with no model call for a bundle with no slot and for a snapshot with no new record, asks the model twice after a reply that leaves a record out, and returns for a reply that passes an envelope with `lessons.json` through the slot `recall`, `review.md`, a why for each, the output with the draft and the conversation.

### S10: The step distill on a local Dagger engine
Delivers: every scenario of "The step distill runs on a local Dagger engine".
Seam: one case in `internal/kernel` that launches the step `distill` of the real module on a local Dagger engine, with the stand-in for the model API and a snapshot folder (decided by the owner in explore, q6).
Depends on: S9
Done when: the integration case launches `distill` of the real module with a folder that the kernel wrote, each request to the stand-in lists the tools `files`, `read` and `search`, the six reply tools and no other, each of the three tool results of the snapshot tools holds content of the folder, and the envelope holds `lessons.json` with the slot `recall` and `review.md`.
