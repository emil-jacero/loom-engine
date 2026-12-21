# Tasks

## 1. Memory through a run

- [x] 1.1 Write the tests: rename the slot tests of `internal/kernel` and `cmd/loom` to memory tests on the key `memory`, the flag `--memory` and the bundle field `memory`, and point the Python tests of `modules/role` and of the workflow modules at `bundle["memory"]`, covering the scenarios of S1.
- [x] 1.2 Rename the Go types, functions and files (`slots.go` becomes `memory.go`), the CUE schema block and the JSON keys of the manifest, the run start record and the bundle; change the flag of `loom start` and the usage text; change every `workflow.json` of the repo.
- [x] 1.3 Point `loom_role.lessons` and the steps of `workflows/cve`, `workflows/tender`, `workflows/deep-research` and `workflows/recall` at `memory`, with memory in their messages, and run `dagger generate -y` twice for each module whose function list changed. Check that `sh scripts/check.sh` and `sh scripts/test.sh` pass.
- [x] 1.4 Run `dagger generate -y` in `workflows/cve/modules/rate`, `workflows/tender/modules/sort` and `workflows/recall/modules/distill` after the change of their source.

## 2. Writes through memory

- [x] 2.1 Write the tests: kernel tests for an artifact written through `memory` and for the end record field `memory`, and recall step tests for the artifact field `memory`, covering the scenarios of S2.
- [x] 2.2 Rename the artifact field of the envelope and of the end record to `memory`, rename `CheckSlotWrites` to `CheckMemoryWrites`, and make the recall step write `memory`. Check that `sh scripts/test.sh` passes.
- [x] 2.3 Run `dagger generate -y` in `workflows/recall/modules/distill` after the change of its source.

## 3. The old word refused

- [x] 3.1 Write the tests: a manifest with `slots`, a start with `--slot`, and an envelope artifact with `slot`, covering the scenarios of S3.
- [x] 3.2 Add the three refusals, each with an error that names the old word and the new one. Check that `sh scripts/test.sh` passes.

## 4. Snapshots and old records

- [x] 4.1 Write the tests: a store test with a run start record that holds `slots`, a snapshot test with an old run and a new run, and a recall step test with a frozen file run under `slots`, covering the scenarios of S4.
- [x] 4.2 Make `ReadBoundMemory` read `slots` when a record has no `memory`, write the frozen file with `memory`, and make the recall step read `slots` when a frozen file run has no `memory`. Check that `sh scripts/test.sh` passes.
- [x] 4.3 Run `dagger generate -y` in `workflows/recall/modules/distill` after the change of its source.

## 5. Docs and glossary

- [x] 5.1 Change slot to memory in `README.md`, `docs/README.md`, `docs/reference.md`, `docs/snapshots.md`, `docs/program-design.md`, `docs/roadmap.md` and `docs/test-strategy.md`.
- [x] 5.2 Reword slot in `docs/design.md` and `docs/data.md`: memory where it means this concept, and other words where it means a place in a page layout.

## 6. Old topology keeps its memory

- [x] 6.1 Make a stored topology with the key `slots` and no key `memory` read as the declared memory, write only `memory`, and cover it with a store test of a waiting run made before the rename whose step writes its memory.
