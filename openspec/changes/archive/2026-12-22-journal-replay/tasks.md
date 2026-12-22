# Tasks

## 1. One model call, recorded and shown

- [x] 1.1 Write the tests: proxy tests in `internal/kernel` with a stand-in model API on `httptest` and a temp SQLite store, a fold test in `internal/view`, a viewer server test through `httptest`, and a command test in `cmd/loom`, covering the scenarios of S1.
- [x] 1.2 Add the body table and `CallStart`, `CallEnd` and `Body` to `internal/kernel/sqlite.go`; give `StartModelProxy` the `CallJournal` and `Open` the run and step; write the start entry before a JSON call goes out and the end entry after it, with thinking, text and tool calls apart; read the run and step from the bundle in `Dagger.Launch`; pass the store from `loom serve`.
- [x] 1.3 Create `internal/view` with `Fold` for steps, launches and calls, the `Server` with `GET /`, `GET /api/runs` and `GET /api/runs/{id}`, and a first page under `internal/view/page` in the style of the mocks; add `cmd/loom/view.go` and `view` to the usage text of `cmd/loom/main.go`. Check that `sh scripts/test.sh` passes.

## 2. The guard

- [x] 2.1 Write the tests: viewer server tests for a foreign Host, a foreign Origin, a missing token, a wrong token and the cookie, and command tests for `--addr`, a port in use and an interrupt, covering the scenarios of S2.
- [x] 2.2 Add the Host and Origin checks, the token and its cookie to the server, and `--addr` with the printed token URL and the exit codes to `loom view`. Check that `sh scripts/test.sh` passes.

## 3. Streams and calls that fail

- [x] 3.1 Write the tests: proxy tests for a stream with thinking, redacted thinking, an error reply, an unreachable model API, a refused tool, a cut stream and a body sent twice, covering the scenarios of S3.
- [x] 3.2 Parse a streamed reply into thinking, text, tool calls, stop reason and usage, and write the end entry with its status for each way a call can end. Check that `sh scripts/test.sh` passes.

## 4. Writes that fail

- [x] 4.1 Write the tests: proxy tests with a store that refuses the start entry and one that refuses the end entry, covering the scenarios of S4.
- [x] 4.2 Answer an API error and send nothing when the start entry fails; mark the launch failed when the end entry fails, and return the error from `Dagger.Launch`. Check that `sh scripts/test.sh` passes.

## 5. The whole run

- [x] 5.1 Write the tests: fold tests for a retried step, a crashed launch with two calls, a call with no end in a running and in an ended run, a waiting gate, a gate answer and the end of a run; viewer server tests for `GET /api/bodies/{digest}` and for reads that change nothing, covering the scenarios of S5.
- [x] 5.2 Complete the fold and add `GET /api/bodies/{digest}`; show the steps tree, the lanes and the detail panel with the raw request and reply on demand in the page. Check that `sh scripts/test.sh` passes.

## 6. Live runs and the run list

- [x] 6.1 Write the tests: viewer server tests for the run list with running and ended runs and a new run, and for `GET /api/runs/{id}/stream` with a new entry and the end of the run, covering the scenarios of S6.
- [x] 6.2 Add the stream on a 250 ms tail of the journal, and the run list screen that re-reads the list every two seconds. Check that `sh scripts/test.sh` passes.

## 7. Replay and panels

The scenarios on panels are proven by `verify-checklist.md`, not by a test.

- [x] 7.1 Write the tests: fold and viewer server tests for `?at=<seq>` after each entry of a run, and for a replay that writes nothing, covering the scenarios "Play steps through the run" and "A replay writes nothing" of S7.
- [x] 7.2 Add `?at=<seq>` to `GET /api/runs/{id}`; add the play button, pause and step to the page, the lanes dropdown in the header of the lanes, and resizable panels with icons that hide and show the steps tree and the detail panel. Check that `sh scripts/test.sh` passes.

## 8. Workflows and their drawing

- [x] 8.1 Write the tests: layout tests with a golden file for each workflow under `workflows/` and one for a gate with a loop, and viewer server tests for the workflow list with a broken folder and for the drawing, covering the scenarios of S8.
- [x] 8.2 Add `Layout`, `GET /api/workflows` and `GET /api/workflows/{name}/drawing`, and the workflow list and drawing screens with a shape for each kind. Check that `sh scripts/test.sh` passes.

## 9. Start from the viewer

This section waits until the rename of slot to memory has landed on `main`.

- [x] 9.1 Write the tests: viewer server tests for `POST /api/runs` with a run that is queued, a start that `loom start` refuses, and a run that stays ready with no `loom serve`, covering the scenarios of S9.
- [x] 9.2 Give the server a `Start` function from `cmd/loom` that calls `start()` with the same arguments as the command line, add `POST /api/runs`, and add the Start screen. Check that `sh scripts/test.sh` passes.

## 10. Snapshots hold the call entries

- [x] 10.1 Write the test: a snapshot test of a run with one recorded call, covering the scenario of S10.
- [x] 10.2 Check that `sh scripts/test.sh` passes.

## 11. Docs and records

- [x] 11.1 Change the "Loom has no UI" line of `AGENTS.md` and the loom-frontend part of `docs/design.md`, and add the two events and the body table to `docs/program-design.md`.
- [x] 11.2 Add `loom view` and `--addr` to `docs/reference.md` and the command list of `README.md`, and say in `docs/architecture.md` that the proxy writes the journal.

## 12. A call of an ended launch is cut off

- [x] 12.1 Show a call with no end entry as cut once its launch has ended, and as open only while its launch is at work in a running run; a fold test covers both sides, the scenario "A call of an ended launch is cut off while the run runs again" of S12. Check that `sh scripts/test.sh` passes.
