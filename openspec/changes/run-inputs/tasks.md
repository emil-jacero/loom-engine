# Tasks

## 1. The question and the prompt are artifacts of the run

Seam: the command entry `run()` of `cmd/loom` on a real store in a temporary folder, and `Kernel.Tick` with the fake runner for the check of an envelope. Both are unit tests by `docs/test-strategy.md`.

- [x] 1.1 Write the tests: command tests in `cmd/loom` for a start with a question, with a prompt, with a question that is JSON and with a refused memory, each read back with `loom artifact show`, `facts` and `list --run`; a test of the start function of the viewer on a real store; loop tests in `internal/kernel` for an envelope with each of the three names, with `question.md` and with a name through a memory, and for the unchanged bundle; and the list of a run that was made without the new artifacts. They cover each scenario of `artifact-revisions` in this change.
- [x] 1.2 Add to `Run` in `internal/kernel/store.go` the list of the artifacts that the run takes in, as `ArtifactRef` values, and write them in `CreateRun` as revisions made by a person, in the transaction that creates the run. Add a read of what a run took in, in the order question, prompt, snapshot. Check that the store has no new table and no new column.
- [x] 1.3 In `startWith` of `cmd/loom/main.go`, store the question and the prompt under their digest, after each check that can refuse the start, and give the run their references. Print them first in `loom artifact list --run`. Check that the command tests of 1.1 pass.
- [x] 1.4 Refuse an envelope with an artifact named `question`, `prompt` or `snapshot` that names no memory, beside the check of the memory writes in `internal/kernel`. Check that the loop tests of 1.1 pass and that every step of the repo still passes its tests.

## 2. The snapshot is an artifact of the run

Seam: the command entry `run()` of `cmd/loom` on a real store in a temporary folder, with a run of a workflow that declares a snapshot.

- [ ] 2.1 Write the tests: command tests in `cmd/loom` for a start of a workflow with a snapshot, with its `show`, its digest against `loom status`, and its place in `loom artifact list --run`, and for a run with no snapshot. They cover the new scenarios of `snapshots` in this change.
- [ ] 2.2 Give the run the reference of the frozen file in `startWith`, with the digest that `Freeze` returns. Check that the tests of 2.1 pass.
- [ ] 2.3 Update the docs. `docs/reference.md`: the three artifacts of a run and their names, the names that a step cannot use, and the order of `loom artifact list --run`; read the sections on the prompt and on snapshots for sentences that are no longer whole. `docs/program-design.md`: the creation of a run in the store. `docs/milestones/4-artifacts/README.md`: the smaller third change, and that the data between two steps waits for the fourth. `docs/milestones/4-artifacts/decisions.md`: the decisions of the owner of 2026-12-22 with their reasons, which are the two questions that make a thing an artifact, what is no artifact, what is put off, and the version of a website as a later artifact.
