# Tasks

## 1. The shared package of the roles

The build of this change starts only after `add-choice-workflow` is merged. Read `modules/choice` as merged before the first task.

- [x] 1.1 Add tests in `modules/role/tests` for every scenario of "A reply is checked before it counts", of "A reply is read as one JSON object", of "The envelope of a step holds every field of the contract", of "The package reads the texts of the lessons", of "The package refuses lessons that it cannot read", of "The package builds the part of a prompt that holds the lessons" and of "The shared code runs with no Dagger SDK". Move `modules/research/tests/test_role.py` there, and move the cases of `modules/research/tests/test_lessons.py` that call the reader itself, by assumption A2 of `design.md`. Verify: `python3 -m unittest discover -s modules/role/tests` runs them.
- [x] 1.2 Add one test in `modules/role/tests` for the Done when line of S1: no module under `modules/` other than the package holds a file `chat.py` or `role.py`, and no `prompts.py` of a module defines the reader of the lesson texts. Verify: `python3 -m unittest discover -s modules/role/tests` runs it.
- [x] 1.3 Put `modules/role/src` on the import path of the tests that stay in `modules/research/tests` and of the tests in `modules/choice/tests`, by assumption A2, for every scenario of "A module that imports the package asks its model what it asked before". The cases of `internal/kernel/research_integration_test.go` cover its scenario on the local Dagger engine, and they are not edited. Verify: `python3 -m unittest discover -s modules/research/tests` and `python3 -m unittest discover -s modules/choice/tests` run them.
- [x] 1.4 Create the package `modules/role` by assumption A1: a `pyproject.toml` with the project name `loom-role` and no dependency, and `src/loom_role/` with an `__init__.py` that imports nothing, `chat.py` and `role.py` as `modules/research` holds them, and `lessons.py` with `lessons` and `lessons_section` from `modules/research/src/research/prompts.py`. Verify: the tests of 1.1 pass.
- [x] 1.5 Make `modules/research` import the package: name `loom-role` in its `pyproject.toml` with `loom-role = { path = "../role" }` under `[tool.uv.sources]`, import `loom_role` in `__init__.py` and `prompts.py`, and remove its `chat.py`, its `role.py` and its copy of the reader. Verify: `python3 -m unittest discover -s modules/research/tests` passes.
- [x] 1.6 Make `modules/choice` import the package in the same way, in its `pyproject.toml`, `__init__.py`, `step.py` and `prompts.py`, and remove its `chat.py`, its `role.py` and its copy of the reader. Verify: `python3 -m unittest discover -s modules/choice/tests` passes, and the test of 1.2 passes.
- [x] 1.7 Run `dagger generate -y`. Verify: a second run changes nothing, and `git status --short` shows no generated file that is left out.
- [x] 1.8 Add the line that runs `modules/role/tests` to `scripts/test.sh`, beside the lines of the modules. Verify: `sh scripts/test.sh` passes, with the integration tests of the research steps and the engine case of the choice module.
- [x] 1.9 Add the scope `role` for `modules/role/` to the table of `docs/commits.md`, and `modules/role/tests` to the folders of "One test on its own" in `AGENTS.md`. Verify: both lines name the folder.
- [x] 1.10 Describe the shared package in `README.md`: what it holds, that it is no Dagger module, and how a module names it. Add `modules/role/tests` to the row of the Python unit tests. Correct the folder tree of `docs/program-design.md`: `modules/role` holds `chat.py`, `role.py` and `lessons.py`, and `modules/research` no longer does. Verify: `grep -n "modules/role" README.md docs/program-design.md` prints the new lines.
- [x] 1.11 Remove the sentence "That change is not planned yet." from the status line of ADR 0015. Verify: `grep -n "not planned yet" docs/adr/0015-*.md` prints nothing.

## 2. The three tools over a snapshot folder

- [x] 2.1 Add the sample snapshot folder `internal/kernel/testdata/sample-snapshot/`, by assumption A4 of `design.md`, in the layout of the spec `snapshots`. Verify: the folder holds `snapshot.json`, one file under `journals` for each listed run, and one file under `artifacts` for each digest that the frozen file points at.
- [x] 2.2 Add tests in `modules/snapshot/tests` for every scenario of the spec `snapshot-tools`. They call the plain functions with the files of the sample folder, read from disk, and with texts made in the test. Verify: `python3 -m unittest discover -s modules/snapshot/tests` runs them.
- [x] 2.3 Write the three plain functions by assumption A3, in a file of `modules/snapshot/src/snapshot/` that imports nothing of Dagger. Verify: the tests of 2.2 pass.
- [x] 2.4 Create the Dagger module `modules/snapshot` with the layout of `modules/tools`: an object with the field `folder` of the type `Directory`, and the functions `files`, `read` and `search`, which read the folder through the Dagger API and call the plain functions. Each function has a description that a model reads as the description of a tool. Add its scope to `dagger.toml`. Section 10 runs the three functions through Dagger. Verify: `dagger.toml` holds the scope `modules/snapshot`.
- [x] 2.5 Run `dagger generate -y`. Verify: a second run changes nothing, and `git status --short` shows the generated files of `modules/snapshot`.
- [x] 2.6 Add the line that runs `modules/snapshot/tests` to `scripts/test.sh`. Verify: `sh scripts/test.sh` passes.
- [x] 2.7 Add the scope `snapshot` for `modules/snapshot/` to the table of `docs/commits.md`, and `modules/snapshot/tests` to the folders of "One test on its own" in `AGENTS.md`. Verify: both lines name the folder.
- [x] 2.8 Describe the three tools in the section Snapshots of `README.md`: the module, the three functions with their arguments, and the limits of one call. Add `modules/snapshot/tests` to the row of the Python unit tests. Verify: `grep -n "modules/snapshot" README.md` prints the new lines.

## 3. A person starts a run of the recall workflow

- [x] 3.1 Add one integration case in `cmd/loom` that starts a run of the real module on a local Dagger engine and never serves it, for the scenario "A run starts with a new name for its lessons". Verify: `go test -tags integration ./cmd/loom -run <Name>` runs the new test.
- [x] 3.2 Create the module `modules/recall` with the layout of `modules/choice`. Its `pyproject.toml` names `loom-role` with the path source, and the generated client of `modules/snapshot`. Its topology stands in a plain file that imports nothing of Dagger, with the name `recall`, the step `distill`, the snapshot block and the slot `recall` of assumption A5 of `design.md`. Section 8 adds the gate and the limit of visits. The function `workflow` returns the topology. The function `distill(bundle, folder)` exists and returns an envelope with the outcome `invalid` and an error that says that the step is not built yet. Section 10 completes it. Add the scope to `dagger.toml`, with `./modules/snapshot` under `clients`. Verify: the test of 3.1 passes.
- [x] 3.3 Run `dagger generate -y`, in the two stages that `openspec/changes/archive/2026-11-29-add-snapshots/evidence/01-folder-argument/prototype.md` names when the first run refuses the client. Verify: a second run changes nothing, and `git status --short` shows the generated files of `modules/recall`.
- [x] 3.4 Add the scope `recall` for `modules/recall/` to the table of `docs/commits.md`. Correct the line of `docs/snapshots.md` that says that no workflow in this repo declares a snapshot yet. Verify: `grep -n "declares a snapshot yet" docs/snapshots.md` prints nothing.
- [x] 3.5 Remove the sentence "That change is not planned yet." from the status line of ADR 0012. Verify: `grep -n "not planned yet" docs/adr/0012-*.md` prints nothing, and `sh scripts/test.sh` passes.

## 4. The earlier lessons, the new records and the count

- [x] 4.1 Add tests in `modules/recall/tests` for every scenario of "The distiller reads the earlier lessons from its slot", of "The distiller refuses earlier lessons that it cannot read", of "A new record is a comment or a correction that the earlier lessons do not name", of "Code counts how often a linked record still came" and of "A run had a lesson when the revision that it bound holds the lesson". They use the sample snapshot folder and `cmd/loom/testdata/sample-bundle.json`. Verify: `python3 -m unittest discover -s modules/recall/tests` runs them.
- [x] 4.2 Add the line that runs `modules/recall/tests` to `scripts/test.sh`, `modules/recall/tests` to the folders of "One test on its own" in `AGENTS.md`, and the folder to the row of the Python unit tests in `README.md`. Verify: `sh scripts/test.sh` runs the suite.
- [x] 4.3 Write the reader of the earlier lessons by assumption A7 of `design.md`, in a plain file of `modules/recall/src/recall/`. Verify: the tests of 4.1 for the two requirements on the earlier lessons pass.
- [x] 4.4 Write the function that returns the new records of a frozen file by assumption A8. Verify: the tests of 4.1 for the new records pass.
- [x] 4.5 Write the function that counts each lesson by assumption A9. It takes the frozen file, the lessons with their links, the name of the project artifact, and a function that reads one file of the folder by its path. Verify: the tests of 4.1 pass.
- [x] 4.6 Run `dagger generate -y`. Verify: a second run changes nothing.

## 5. The check of the reply

- [x] 5.1 Add tests in `modules/recall/tests` for every scenario of "The reply holds one decision for each earlier lesson", of "The reply deals with each new comment and each new correction", of "The reply names only records and lessons that exist", of "A new lesson is added whole" and of "A new lesson names an id only to keep it over a revise". Verify: `python3 -m unittest discover -s modules/recall/tests` runs them.
- [x] 5.2 Write the check of the reply by assumption A10 of `design.md`, with the rule for an id in a new lesson of assumption A12. It takes the value of the reply, the earlier lessons, the ids of the records of the frozen file, the ids of the new records and the ids that the earlier draft gave. It returns every error, each with the id that it is about. Verify: the tests of 5.1 pass.
- [x] 5.3 Run `dagger generate -y`. Verify: a second run changes nothing, and `sh scripts/test.sh` passes.

## 6. The next revision

- [x] 6.1 Add tests in `modules/recall/tests` for every scenario of "The recall artifact holds lessons, links and records set aside", of "A lesson holds only what it was made with", of "Code builds the next revision from the decisions", of "The links and the records set aside are carried on", of "The records of a dropped lesson are set aside" and of "Code gives each new lesson an id that was never used". The test of "A reading role gets only the texts" reads the revision with the reader of `modules/role`. Verify: `python3 -m unittest discover -s modules/recall/tests` runs them.
- [x] 6.2 Write the builder of the next revision by assumptions A6 and A11 of `design.md`. Verify: the tests of 6.1 for the two requirements on the form, for the decisions and for the lists pass.
- [x] 6.3 Write the function that gives each new lesson its id by assumption A12: it reads the highest number from every revision of the project artifact that the frozen file lists and from the earlier draft, and keeps an id that the reply names after a revise. Verify: the tests of 6.1 pass.
- [x] 6.4 Run `dagger generate -y`. Verify: a second run changes nothing.
- [x] 6.5 Correct `docs/research/loom-v1/feedback-architecture.md`: the field of a lesson that names its feedback records is `records`, later links stand in the list `links`, and the open point on the field `from` is settled. Verify: `grep -n "The \`from\` field" docs/research/loom-v1/feedback-architecture.md` prints nothing, and `sh scripts/test.sh` passes.

## 7. The prompt of the distiller

- [x] 7.1 Add tests in `modules/recall/tests` for every scenario of "The prompt of the distiller holds the small parts whole", of "The prompt holds the text of a small artifact", of "The distiller reads the prompt of the person" and of "After a revise the prompt holds the earlier draft and the comment". They call the prompt builder with a bundle and the sample snapshot folder. Verify: `python3 -m unittest discover -s modules/recall/tests` runs them.
- [x] 7.2 Write the system prompt of the distiller and the prompt builder by assumption A13 of `design.md`. Verify: the tests of 7.1 pass.
- [x] 7.3 Run `dagger generate -y`. Verify: a second run changes nothing, and `sh scripts/test.sh` passes.

## 8. The review text and the gate that shows it

- [ ] 8.1 Add tests in `modules/recall/tests` for every scenario of "The review text shows each decision", of "The review text shows the count of each earlier lesson", of "The review text lists what was linked and what was set aside", of "A person reviews the draft at a gate" and of "A run writes at most three drafts". The tests of the gate read the topology from its plain file. Verify: `python3 -m unittest discover -s modules/recall/tests` runs them.
- [ ] 8.2 Write the builder of the review text by assumption A18 of `design.md`. It takes the earlier lessons, the checked reply with the ids, the next revision, the counts and the records of the frozen file. Verify: the tests of 8.1 for the review text pass.
- [ ] 8.3 Add the gate `review` and the limit of three visits of `distill` to the topology, by assumption A5. Verify: the tests of 8.1 pass, and the integration case of section 3 passes.
- [ ] 8.4 Run `dagger generate -y`. Verify: a second run changes nothing, and `sh scripts/test.sh` passes.

## 9. The step distill

- [ ] 9.1 Add tests in `modules/recall/tests` for every scenario of "The model of the distiller gets the snapshot tools and no tool of Dagger", of "The step ends before a model call when the run bound no slot", of "The step ends before a model call when no record is new", of "The step ends before a model call when it cannot read the earlier lessons", of "The reply of the distiller is checked before it counts", of "The step returns the lessons through the slot, and a review text", of "The output of the step holds the draft", of "Code writes the why of each artifact" and of "A revise gives a new draft from the same earlier lessons". They use a chat that returns canned replies, as `modules/choice/tests/test_step.py` does, and the sample snapshot folder. Verify: `python3 -m unittest discover -s modules/recall/tests` runs them.
- [ ] 9.2 Write the step in a plain file by assumptions A14, A15, A16 and A17 of `design.md`. It takes the bundle, a function that reads one file of the folder by its path, and a function that makes the chat. It ends before a model call in the three cases of A14, asks the model named in one constant through `role.checked` of the package, builds the next revision and the review text, and returns the envelope with `lessons.json`, `review.md`, the output and the conversation. The Dagger function `distill` still returns the envelope of section 3. Verify: the tests of 9.1 pass.
- [ ] 9.3 Run `dagger generate -y`. Verify: a second run changes nothing, and `sh scripts/test.sh` passes.
- [ ] 9.4 Describe the recall workflow in `README.md`: the command with `--slot` and `--prompt`, the step and the gate, the form of the recall artifact, the three decisions for a lesson and the three ways for a record, the count, and that a run with no slot or with no new record ends as `invalid`. Verify: `grep -n "loom start modules/recall" README.md` prints the new line.

## 10. The step distill on a local Dagger engine

- [ ] 10.1 Add one integration case in `internal/kernel` for every scenario of "The step distill runs on a local Dagger engine". It launches the step `distill` of the real module with the stand-in for the model API, as `internal/kernel/research_integration_test.go` does, with a folder that the kernel's own code wrote for a run that bound the slot `recall`. The stand-in calls `files`, `read` and `search` once each, and then replies with decisions (assumption A19 of `design.md`). Verify: `go test -tags integration ./internal/kernel -run <Name>` runs the new test.
- [ ] 10.2 Complete the Dagger function `distill` of `modules/recall`: it reads the bundle, gives the step a function that reads one file of the folder through the Dagger API, binds the object of `modules/snapshot` with the folder as the tools of the chat, and returns the envelope of the step. Correct a function of `modules/snapshot` that the case shows to be wrong. Verify: the test of 10.1 passes.
- [ ] 10.3 Run `dagger generate -y`. Verify: a second run changes nothing, `sh scripts/check.sh` passes, `sh scripts/test.sh` passes, and `git status --short` shows no generated file that is left out.
