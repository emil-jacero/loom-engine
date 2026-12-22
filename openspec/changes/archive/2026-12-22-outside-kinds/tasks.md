# Tasks

## 1. A person points at a git commit

- [x] 1.1 Write the tests: a unit test of `kernel.ParseSource` for a git source and a local path, an integration test of `kernel.GitKind` on a git repository in a temporary folder, a store test of `AddPersonRevision` with a storage kind, and command tests in `cmd/loom` for `add`, `show`, `list` and `facts`, covering the scenarios of S1.
- [x] 1.2 Add `internal/kernel/source.go`, `internal/kernel/storage_kind.go` and `internal/kernel/git_kind.go` as the interface sheet says, for a branch of a repository. Check that the kernel tests of 1.1 pass.
- [x] 1.3 Add the storage kind, the place and the source to `Revision`, `AllFacts` and `AddPersonRevision` in `internal/kernel`, and make `loom artifact add` and `show` in `cmd/loom/artifact.go` use them, with the usage text. Check that `sh scripts/test.sh` passes.

## 2. A store from before keeps every revision

- [x] 2.1 Write the tests: a store test in `internal/kernel` and a command test in `cmd/loom` on a store that a dump of the schema and rows of before this change fills, covering the scenarios of S2. Check that `sh scripts/test.sh` passes.

## 3. The names, the limits and the refusals of git

- [x] 3.1 Write the tests: unit tests of `kernel.ParseSource` for each refused form, integration tests of `kernel.GitKind` for tags, full ids, SHA-256 repositories, moved branches, missing names and places, a web server that asks for a login, and a transport that is not allowed, and command tests in `cmd/loom`, covering the scenarios of S3.
- [x] 3.2 Complete `kernel.ParseSource` and `kernel.GitKind`: the names, the settings that git gets, the limits, and the errors with no login in them. Check that the kernel tests of 3.1 pass.
- [x] 3.3 Complete `loom artifact add` for a pointer: the refusal of `--media-type` and the add that changes nothing. Check that `sh scripts/test.sh` passes.

## 4. A person points at an OCI artifact

- [x] 4.1 Write the tests: unit tests of `kernel.ParseSource` for an OCI source, tests of `kernel.OCIKind` against a registry inside the test, public and private, with login files of docker and of podman in a temporary folder, and command tests in `cmd/loom`, covering the scenarios of S4.
- [x] 4.2 Add `oras.land/oras-go/v2` v2.7.1 to `go.mod`, and add `internal/kernel/oci_kind.go`. Check that the tests of 4.1 and `sh scripts/test.sh` pass.

## 5. A person captures a web page

- [x] 5.1 Write the tests: tests of `kernel.WebReader` against a web server inside the test, with small limits, and command tests in `cmd/loom`, covering the scenarios of S5.
- [x] 5.2 Add `internal/kernel/web.go`, and make `loom artifact add` store a capture. Check that `sh scripts/test.sh` passes.

## 6. The other readers handle a pointer

- [x] 6.1 Write the tests: command tests in `cmd/loom` for a start, an edit and a snapshot with a pointer, and a Python unit test in `workflows/recall/modules/distill/tests/test_revision.py`, covering the scenarios of S6.
- [x] 6.2 Refuse a pointer at the start of a run and in `loom artifact edit`, and add `storage_kind` to the revision of a frozen file in `internal/kernel/snapshot.go`, with no file in the folder. Check that `go test ./...` passes.
- [x] 6.3 Skip a pointer in `highest` of `workflows/recall/modules/distill`, and run `dagger generate -y` for that module. Check that `sh scripts/test.sh` passes.

## 7. A broken address is refused as broken

- [x] 7.1 Write the tests: a unit test of `kernel.ParseArtifactRef` and a command test in `cmd/loom`, covering the scenarios of S7.
- [x] 7.2 Check the percent form before the number in `kernel.ParseArtifactRef`. Check that `sh scripts/test.sh` passes.

## 8. Docs and records

- [x] 8.1 Write each item of the New list of the Docs section into `docs/reference.md`, `README.md` and `docs/program-design.md`. Check that each example of a command runs as written on a test repository, registry or server.
- [x] 8.2 Change each item of the Changed list, with the sentence of principle 9 word for word, and the status of the milestone in `docs/milestones/4-artifacts/README.md`. Check that a search for each of its words finds no line that is still false, and that `sh scripts/check.sh` passes.

## 9. A page behind ten redirects is read

- [x] 9.1 Write the tests in `internal/kernel` that cover the scenarios "A page behind ten redirects is read" and "A page behind eleven redirects is refused", make `followInWeb` in `internal/kernel/web.go` follow ten, and change `nine` to `ten` in `docs/reference.md`. Check that `sh scripts/test.sh` passes.
