# Tasks

## 1. The topology takes a snapshot declaration

- [x] 1.1 Add tests of `ParseTopology` for every scenario of "A workflow declares that it reads a snapshot". Verify: each test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 1.2 Add the `snapshot` block to the topology and the `snapshot` field to a step, in the form of assumption A1 in `design.md`, and add their check to `ParseTopology`. Verify: the tests of 1.1 pass, and `go test ./internal/kernel` passes.

## 2. loom start takes a prompt

- [x] 2.1 Add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger that keeps the bundle, for every scenario of "A person adds a prompt to a run at its start" and for the scenario "The text reaches a step unchanged". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 2.2 Add the flag `--prompt` to `loom start`, by assumption A10, beside the flag `--slot`, and add it to the usage text. The input of the run holds the text as `prompt`, and a run with no flag has no such field. Verify: the tests of 2.1 pass, and `go test ./cmd/loom` passes.

## 3. A run with a snapshot names its workflow and freezes one file

- [x] 3.1 Add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder, with the stand-in for Dagger of the command tests, for every scenario of "The question of a run with a snapshot names the workflow to learn from", of "The kernel freezes the snapshot when the run is created", of "The frozen file lists each run with its state", of "The frozen file lists the revisions of each bound project artifact" and of "A run records what it froze", and for the scenario "A prompt does not name the workflow to learn from". Add a stand-in workflow with a `snapshot` block. A test reads the frozen file at the path that `loom status <run>` prints. Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 3.2 Add a read of the store that returns the runs of one workflow, each with its status, its module digest, its input, its slots and the number of its last journal record, and the feedback records of those runs in the order of the store (assumptions A4 and A5). It changes no row. Verify: `go test ./internal/kernel` passes.
- [x] 3.3 In `loom start`, for a topology with a `snapshot` block, read the question as a workflow name, and refuse a name that no run in the store has before the run is created (assumptions A2 and A3). Verify: `go test ./cmd/loom` passes for the scenarios of "The question of a run with a snapshot names the workflow to learn from".
- [x] 3.4 Write the frozen file in the form of assumptions A5 and A6, and store it under its digest before the run is created. Name the workflow and the digest in the run start record, in the transaction that creates the run (assumption A9). Verify: `go test ./internal/kernel` passes.
- [x] 3.5 Print the snapshot line in `loom status <run>`, by assumption A9. Verify: the tests of 3.1 pass, and `sh scripts/test.sh` passes.

## 4. A step receives the snapshot as a folder

- [ ] 4.1 Make the stand-in script of the command tests keep the folder that it is handed (assumption A12), and add tests through `run(ctx, args, out)` on a real SQLite file and a real artifact folder for every scenario of "A step that names a snapshot argument receives the snapshot as a folder", of "The folder holds the journal of each listed run" and of "The folder holds the artifacts that the frozen file points at". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [ ] 4.2 Build the folder of a launch from the run's own record, by assumptions A7 and A8: the frozen file as `snapshot.json`, one journal file for each listed run up to its named record, and one file for each artifact that a listed record or a listed revision points at. Verify: `go test ./internal/kernel` passes.
- [ ] 4.3 Hand the folder to the function of a step that names a snapshot argument: give `Runner.Launch` the path of the folder, and add the flag to the call of the Dagger runner (assumption A8). A step that names no argument keeps the call of today. Change the fake runner of the kernel tests to the new signature. Verify: the tests of 4.1 pass, and `sh scripts/test.sh` passes.

## 5. A real Dagger call hands the folder to a module function

- [ ] 5.1 Add one case for the scenario "A function of the stub module reads the frozen file on a local Dagger engine" to the integration tests of `cmd/loom`. Let the stand-in for Dagger of those tests hand a function of a toy workflow to the real `dagger` on a real module, with the kernel's own arguments (assumption A11). Verify: the test runs on its own with `go test -tags integration ./cmd/loom -run <Name>`.
- [ ] 5.2 Add the function `read_snapshot` to `modules/stub`, by assumption A11. It takes the bundle and the folder, reads `snapshot.json`, and returns an envelope whose output names the workflow and the ids of the feedback records. It calls no model, and no step of the stub's own topology names it. Verify: the test of 5.1 passes.
- [ ] 5.3 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes, `sh scripts/test.sh` passes, and `git status --short` shows no generated file that is left out.
- [ ] 5.4 Describe the `snapshot` block, the question of a run with a snapshot, the flag `--prompt` and the layout of the snapshot folder in `README.md`, with the words of `GLOSSARY.md`. Verify: `grep -n -e "--prompt" README.md` prints the new lines.
- [ ] 5.5 Correct `docs/research/loom-v1/feedback-architecture.md`: milestone 2 has six changes, with `add-snapshots` before `add-recall`, and a workflow that learns from feedback reads a snapshot as a folder. Verify: `grep -n "add-snapshots" docs/research/loom-v1/feedback-architecture.md` prints the new lines, and `sh scripts/test.sh` passes.
