# Tasks

## 1. A person adds a file and reads its facts

- [x] 1.1 Write the tests: command tests in `cmd/loom` with a real store and real files in a temporary `LOOM_HOME`, and store tests in `internal/kernel` on a real SQLite file, covering the scenarios of S1.
- [x] 1.2 Add the table `facts` to the schema in `internal/kernel/sqlite.go`, the field `Facts` to `Revision`, `AllFacts`, the facts in `Revisions`, and the facts argument of `AddPersonRevision`. Check that the store tests of 1.1 pass.
- [x] 1.3 Add `kernel.Address` for a plain name, `kernel.CheckFacts`, and the commands `loom artifact add` and `loom artifact facts` in `cmd/loom/artifact.go`, with their lines in the usage text of `cmd/loom/artifact.go` and `cmd/loom/main.go`. Check that `sh scripts/test.sh` passes.

## 2. An old store keeps every revision

- [x] 2.1 Write the tests: a store test in `internal/kernel` that builds a database with the schema of before this change, fills it with three revisions of two artifacts and opens it, and a command test in `cmd/loom` on such a store, covering the scenarios of S2. Check that `sh scripts/test.sh` passes.

## 3. The rules of a fact and of an add

- [x] 3.1 Write the tests: unit tests of `kernel.CheckFacts` for each rule of a name and of a value, and command tests in `cmd/loom` for each refusal and each result of `loom artifact add` and `loom artifact facts`, covering the scenarios of S3.
- [x] 3.2 Complete `kernel.CheckFacts`, the list of endings for the media type, `--media-type`, the refusals of the add command, the add that changes nothing, and the revision argument of `loom artifact facts`. Check that `sh scripts/test.sh` passes.

## 4. The address

- [x] 4.1 Write the tests: unit tests of `kernel.Address` and `kernel.ParseArtifactRef` for a project artifact, an artifact of a run, the percent form, a revision and each refused text, and command tests in `cmd/loom` for `show`, `list` and `facts` with an address, covering the scenarios of S4.
- [x] 4.2 Add the percent form to `kernel.Address`, add `kernel.ParseArtifactRef`, and make `loom artifact show`, `list` and `facts` read their argument through it. Check that `sh scripts/test.sh` passes, and that the existing tests of `show` and `list` pass unchanged.

## 5. A step sets facts

- [x] 5.1 Write the tests: unit tests of the envelope parser for an artifact with facts, with none, with a fact name of the kernel and with a value that is no text; loop tests with the fake runner for the facts in the store and in the end record; and an integration test on `workflows/stub` for the fact of the report, covering the scenarios of S5.
- [x] 5.2 Add the field `facts` to the artifact of the envelope and to `ArtifactRef`, check it in `ParseEnvelope`, and write the facts in `Finish` with the revisions of the step. Check that `go test ./...` passes.
- [x] 5.3 Set the fact `workflow` on `report.md` in the step `write` of `workflows/stub`, and run `dagger generate -y` for that module. Check that `sh scripts/test.sh` passes.

## 6. The artifacts of a run

- [x] 6.1 Write the tests: a store test of `RunRevisions` in `internal/kernel`, and command tests in `cmd/loom` for `loom artifact list --run`, covering the scenarios of S6.
- [x] 6.2 Add `RunRevisions` to `internal/kernel/sqlite.go` and the option `--run` to `loom artifact list`, with the lines of what the run took in read from the run start record, and its line in the usage text. Check that `sh scripts/test.sh` passes.

## 7. A run reads only text

- [ ] 7.1 Write the tests: command tests in `cmd/loom` for a start on a revision that is not text, for a start on an earlier text revision, and for `loom artifact edit` on a revision that is not text, covering the scenarios of S7.
- [ ] 7.2 Refuse a project artifact whose chosen revision is not text in UTF-8 when a run starts, and refuse it in `loom artifact edit` before the editor starts. Check that `sh scripts/test.sh` passes.

## 8. Docs and records

- [ ] 8.1 Write `docs/milestones/4-artifacts/README.md` and `docs/milestones/4-artifacts/decisions.md`: the plan of the milestone, its four changes in their order, and the decisions of the owner that are no ADRs, taken from `decisions.md` of this change. Check that both files exist and that the README links to the roadmap, the change and the ADR.
- [ ] 8.2 Change milestone 4 in `docs/roadmap.md` as the Changed list of the Docs section says. Check that a search for `outside a workflow` and for `To settle in the first change` finds no line that is still false.
- [ ] 8.3 Add the facts, the address and the three commands to `docs/reference.md`, and the field `facts` and the table `facts` to `docs/program-design.md`. Check each item of the New and the Changed list of the Docs section against the docs, and that `sh scripts/check.sh` passes.
