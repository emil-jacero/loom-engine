# Tasks

## 1. Abandon a waiting run

The scenarios "A confirmed abandon ends the run" and "A cancelled confirm changes nothing" are proven by `verify-checklist.md`, not by a test.

- [x] 1.1 Write the tests: store tests in `internal/kernel` on a temp SQLite file for `Abandon` of a ready and a waiting run, with and without a reason, an unknown run, and the typed error of `Begin` on a run that ended; a loop test of `Kernel.Tick` with the fake runner for a run abandoned between its pick and its launch; command tests in `cmd/loom` through `run()` for `loom abandon` and for `loom answer` after it; viewer server tests through `httptest` with a fake abandon function, and a test of the abandon function of `cmd/loom/view.go` on a real store; covering the scenarios of S1.
- [x] 1.2 Add `ByCLI`, `ByViewer`, `ErrRunNotFound`, `ErrRunEnded` and `Abandon` for a ready or waiting run to `internal/kernel/store.go` and `internal/kernel/sqlite.go`, with `by` and `reason` in the attrs of `loom.run.end`; make the guards of `Begin`, `Retry` and `Finish` wrap `ErrRunEnded`; make `Tick` in `internal/kernel/loop.go` leave a run that ended under it alone, with one line on standard error. Check that the kernel tests of 1.1 pass.
- [x] 1.3 Add `cmd/loom/abandon.go` with `loom abandon <run> [--reason "<text>"]`, its dispatch in `run()` and its line in the usage text of `cmd/loom/main.go`. Check that the command tests of 1.1 pass.
- [x] 1.4 Add `Abandon` and `POST /api/runs/{id}/abandon` to `internal/view/server.go`, with the body rules of a start and the answers of the interface sheet, and change the comment of `Server` that names Start as the one write; give the server its abandon function in `cmd/loom/view.go`. Check that the viewer tests of 1.1 pass.
- [x] 1.5 Add the Abandon button to the header of the run page in `internal/view/page`, for a ready, running or waiting run, with a confirm dialog that names the run and takes an optional reason, and that shows the message of a refused abandon. Check that `sh scripts/test.sh` passes.
- [x] 1.6 Add `loom abandon` with `--reason`, its output and exit codes, and the request `POST /api/runs/<run>/abandon` with the Abandon button to `docs/reference.md`; add the command to the list "What Loom does today" of `README.md`; add the attrs `by` and `reason` of `loom.run.end` and the store method `Abandon` to `docs/program-design.md`; change "a step ended with no way on", "queues a run" and "never runs the run" in `docs/reference.md`, as the Docs section of the design says.

## 2. Request a stop of a running run

The page part of the scenario "A stopping run is shown as stopping" is proven by `verify-checklist.md`.

- [ ] 2.1 Write the tests: store tests in `internal/kernel` for `Abandon` of a running run with its stop request entry, and of a delivered and a stopping run; command tests in `cmd/loom` for `loom abandon` on a running, a delivered and a stopping run, and for `loom status` of a stopping run; viewer server tests for the abandon of a running, a delivered and a stopping run, the status `stopping` in the run list, the run document and the stream, and an open call of a stopping run; covering the scenarios of S2.
- [ ] 2.2 Add the status `Stopping` to `internal/kernel/next.go`, `EventStopRequestStart` and `ErrRunStopping` to `internal/kernel/store.go`, and the stop request of a running run and the refusals of an ended and a stopping run to `Abandon`; make the guards of `Retry` and `Finish` wrap `ErrRunStopping`. Check that the kernel tests of 2.1 pass.
- [ ] 2.3 Print the second output line in `cmd/loom/abandon.go`; answer 409 in `internal/view/server.go` for an ended or stopping run; show a call with no end entry of a stopping run as open in `internal/view/fold.go`; show a stopping run in the run list and the run page in `internal/view/page`, with the note that `loom serve` ends it and no Abandon button. Check that `sh scripts/test.sh` passes.
- [ ] 2.4 Add the status `stopping` and the event `loom.stop_request.start` to `docs/reference.md` and `docs/program-design.md`, and change "five statuses" and the list of statuses in both, as the Docs section of the design says.

## 3. loom serve honours a stop

- [ ] 3.1 Write the tests: loop tests in `internal/kernel` with a fake runner that blocks until its context is cancelled, on a real store, for a stop during a launch, a step that returns a valid envelope after a stop request, a launch that fails after a stop request, and `Serve` on a store that holds a stopping run; store tests for `EndStopped` and for `Requeue` on a stopping run; covering the scenarios of S3.
- [ ] 3.2 Add `EndStopped` to `internal/kernel/sqlite.go` and the `Store` interface, with who asked and the reason from the newest stop request; make `Requeue` end each stopping run; add `Get` to the `Store` interface. Check that the store tests of 3.1 pass.
- [ ] 3.3 Add `Poll` to `Kernel` and the watcher to `Tick` in `internal/kernel/loop.go`, which cancels the launch context of a stopping run, and call `EndStopped` after a cut launch and after an error of `Retry` or `Finish` that wraps `ErrRunStopping`; set `Poll` from `--poll` in `loom serve`. Check that `sh scripts/test.sh` passes.
- [ ] 3.4 Say at `loom serve` in `docs/reference.md` that it cuts the launch of a stopping run within about one poll interval, and ends each stopping run at its start; add `EndStopped` to the store of `docs/program-design.md`.

## 4. Start again

The scenario "Start again fills the Start screen", and the page part of "An abandoned run shows who ended it and why", are proven by `verify-checklist.md`.

- [ ] 4.1 Write the tests: fold tests in `internal/view` for the end's who and why of a run abandoned by a person and of a run that its workflow ended, also in a replay; viewer server tests for the input with its memory and the workflow name of a run under `LOOM_WORKFLOWS` and of one outside it; covering the scenarios of S4.
- [ ] 4.2 Add `memory` to `run.input`, `run.end` and `run.workflow_dir` to the run document in `internal/view/fold.go` and `internal/view/server.go`. Check that the viewer tests of 4.1 pass.
- [ ] 4.3 Show who ended a run and why in the header of the run page, and add Start again, which fills the Start screen with the workflow, the question, the prompt and each memory as `<name>=<artifact>@<revision>` (or `<name>=<artifact>` when the run bound no revision yet), or says that the run cannot be started again from the viewer when its workflow name is empty. Check that `sh scripts/test.sh` passes.
- [ ] 4.4 Add Start again and who ended a run to "The viewer" in `docs/reference.md`, and the new fields of the run document to its table of requests; add "abandons a run and starts it again" to the Purpose of `openspec/specs/run-viewer/spec.md`.
