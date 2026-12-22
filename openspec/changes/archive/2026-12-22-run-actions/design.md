# Design: run-actions

## Context

See `proposal.md` for why. The facts this design rests on, checked in the code at 0a8f95f:

- A run has five statuses, `ready`, `running`, `waiting`, `delivered` and `abandoned` (`internal/kernel/next.go`). `Final()` is true for `delivered` and `abandoned`. Today a run ends as `abandoned` only when `Next` finds no way on.
- Every status write is in `internal/kernel/sqlite.go`, guarded by the status it expects: `Begin` moves ready to running, `Retry` running to ready, `Finish` moves from running or ready, and a gate's answer from waiting. `move` writes `loom.run.end` with `{status}` when the new status is final. A failed guard is an error, and an error of `Tick` ends `loom serve`.
- `loom serve` calls `Requeue` once at its start (each running run becomes ready, with a `loom.retry` entry), then `Tick` in a loop with the poll interval `--poll` (default 1s). `Tick` launches a step under `context.WithTimeout`. A cancelled launch kills the dagger process group and is recorded with `Retry`. Nothing reads the store during a launch.
- The row of a run holds the manifest name, the absolute path of the workflow folder and the input `{question, prompt}`. The bound memory is in the body of `loom.run.start`, as `{name: {artifact, revision, digest}}`.
- The viewer (`internal/view/server.go`) queues a run through `POST /api/runs`, which calls the `Start` function that `cmd/loom/view.go` gives the server. Every request first passes the guard of Host, Origin and token. The stream of a run ends when the run's status is final. The fold shows a model call with no end entry as cut once its launch has ended or the run is not running.
- `loom answer` (`cmd/loom/main.go`) takes one run, one answer and a flag that may come after them, and prints `<run>: <status> at <state>`.

The design was held against the ten rules of `docs/principles.md`. Rule 1 holds: a person ends a run, never a model. Rule 2 holds as the owner amended it in verify (2026-12-22): when a person abandons a run, its open step ends with the run, with no outcome and no relaunch, and a write that the kernel skips because a person ended the run is no dropped error. Rule 3 holds, and is why the stop request is a status (ADR 0028): the row says that a stop is pending, and no code replays the journal to learn it. `EndStopped` reads the stop request only for its text, who asked and why. Rule 4 holds: `Abandon` and `EndStopped` write the row and the entry in one transaction, in the kernel's store; the viewer calls the store through a function from `cmd/loom`, as it does for Start. Rules 5 to 10 are not touched: no model call, no step, no workflow name in the kernel, and no dependency. The new event follows the naming rule of journal events: `loom.stop_request.start`, from the glossary term Stop request.

## Goals / Non-Goals

**Goals:**

- One kernel method ends a run from outside a step, and every caller prints what it returns.
- A run ends once: its row and its journal never disagree, also when an abandon races `loom serve`.
- An abandon never stops `loom serve`.
- A running step stops spending within about one poll interval of the request.

**Non-Goals:**

- No guard against two `loom serve` processes on one store.
- No new route for the inputs of Start again: the run document carries them.
- No change to how a launch is killed: the stop uses the path of the timeout.
- No browser test of the page.

## Decisions

The decisions of this change, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- [The loop of `loom serve` changes, and a fault there could stop serve or lose a step's result.] → The skip covers only a run that the store reports as ended or stopping, by its typed errors. Every other error ends serve as today. The loop tests run on a real store.
- [Killing the dagger process group may not end a model call already inside the Dagger engine.] → The proxy's upstream request ends when its client connection drops. The stop takes the path of the launch timeout, which `test/stop.sh` proves for the processes.
- [With no `loom serve` running, a stopping run shows `stopping` until serve starts.] → The page says that `loom serve` ends it, and serve ends each stopping run at its start.
- [The store has one open connection, so a status read of the watcher waits behind a write of the proxy.] → The delay is the length of one write. The stop still lands within about one poll interval.
- [When the stop wins, the step's end record is not written.] → The person asked to end the run. The model calls of the step stay in the journal through their own entries. Files that the step's envelope stored stay in the artifact folder under their digest with no revision, as after any refused end today.
- [The viewer process holds a write handle on the store.] → It already does for Start. The write is one kernel method in one transaction.
- [A run whose workflow folder moved, or that was started from a path outside `LOOM_WORKFLOWS`, has no workflow name.] → The page says that it cannot be started again from the viewer. `loom start` still takes its folder.

## Migration Plan

Nothing to migrate. The status is a text column, so `stopping` needs no schema change. Runs recorded before this change keep their `loom.run.end` entries with the status alone, which the viewer shows with no one who asked. An older `loom serve` on a store with a stopping run leaves it alone: it picks only ready runs and requeues only running ones. The next `loom serve` of this change ends it.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Kernel store | The methods of the SQLite store, on a real SQLite file in a temp folder | Abandon of a ready, a waiting and a running run; the end entry and the stop request entry with who asked and the reason; the refusal of an unknown, an ended and a stopping run; `EndStopped`; the typed errors of `Begin`, `Retry` and `Finish`; the start of serve on a stopping run; the row and the journal in step | The timing of `loom serve` | The real SQLite file |
| Kernel loop | `Kernel.Tick` and `Kernel.Serve` with a fake Runner that blocks until its context is cancelled, on a real store | The watcher cuts the launch, the run ends as abandoned with no retry, a run that ended under serve is skipped, the stop wins over a step end and over a failed launch, serve ends a stopping run at its start | The kill of the real dagger process, which the launch timeout already uses and `test/stop.sh` proves | Dagger: not reached, a fake Runner stands in |
| loom abandon command | The `run()` of `cmd/loom` on a temp `LOOM_HOME` | The arguments, the printed lines, the exit codes, an unknown, an ended and a stopping run, the usage line, `loom status` of a stopping run, and `loom answer` after an abandon | Nothing of the store that the Kernel store row does not catch | The real SQLite file |
| Viewer server | HTTP requests to `view.Server` through `httptest` on a temp store, with a fake abandon function for the answers of the route; and the abandon function of `cmd/loom/view.go` on a real store | The guard (403 and 401), the body rules, 200, 404, 409 and 501, the status `stopping` in the list, the run document and the stream, an open call of a stopping run, and the inputs, the workflow name and the end's who and why in the run document | The page | The real SQLite file |
| Page (not proven by a test) | Not proven by a test | | The Abandon button and its confirm dialog, the stopping display, who ended a run and why, and Start again. The page is plain JavaScript with no test runner in the repo, and its behaviour rests on the routes that the Viewer server row proves. Verify runs `verify-checklist.md` in a browser | A browser, driven by the Chrome DevTools server at verify |

## Interface sheet

Settled at Program design.

### Kernel store

- `kernel.Stopping Status = "stopping"`: a run with a stop request that `loom serve` has not ended. `Final()` stays false for it.
- `kernel.EventStopRequestStart = "loom.stop_request.start"`.
- `kernel.ByCLI = "cli"` and `kernel.ByViewer = "viewer"`: who asked.
- `(*SQLite).Abandon(run, by, reason string) (Status, error)`, in the `Store` interface too.
  - A ready or waiting run: the row becomes `abandoned` and `loom.run.end` is written, attrs `status`, `by` and `reason`, body `{}`, in one transaction. It returns `Abandoned`.
  - A running run: the row becomes `stopping` and `loom.stop_request.start` is written, attrs `by` and `reason`, body `{}`, in one transaction. It returns `Stopping`.
  - `reason` is left out of the attrs when it is empty. The state, the visits and the launches of the row do not change.
  - Errors, each with nothing written: `run <run>: not found` wraps `kernel.ErrRunNotFound`; `run <run>: has ended as <status>` wraps `kernel.ErrRunEnded`; `run <run>: is already stopping` wraps `kernel.ErrRunStopping`. A caller tells them apart with `errors.Is`.
- `(*SQLite).EndStopped(run string) error`, in the `Store` interface too: the row moves from `stopping` to `abandoned`, and `loom.run.end` is written with attrs `status`, and `by` and `reason` copied from the run's newest `loom.stop_request.start`, in one transaction. A run that is not stopping is an error that wraps `ErrRunEnded` or names its status, and nothing is written.
- `Begin`, `Retry` and `Finish` keep their signatures. A guard that finds the run ended returns an error that wraps `ErrRunEnded`, and one that finds it stopping returns an error that wraps `ErrRunStopping`. `Begin` still wraps `ErrNotReady` as well. Each writes nothing then.
- `Requeue` keeps its signature: each running run becomes ready with a `loom.retry` entry, as before, and each stopping run ends as `EndStopped` ends it.
- `Get(id string) (Run, bool, error)` joins the `Store` interface, for the watcher of the loop. `*SQLite` already has it.
- Order: transactions of one store run one after the other, so an abandon and a guarded write of the loop never both win.
- Hides: the guarded updates, the transactions, and the read of the stop request.

### Kernel loop

- `Kernel.Poll time.Duration`: how often the loop reads the status of a run during its launch. 0 means no watch. `loom serve` sets it from `--poll`.
- `Kernel.Tick(ctx)` keeps its signature. During `Runner.Launch` it reads the run with `Store.Get` every `Poll`, and cancels the launch context when the status is `stopping`. The read stops when the launch returns.
  - After a cut launch, or when `Retry` or `Finish` returns an error that wraps `ErrRunStopping`, it calls `EndStopped` and returns `true, nil`. No step result is applied and no retry is written.
  - When `Begin`, `Retry` or `Finish` returns an error that wraps `ErrRunEnded`, it leaves the run alone, prints one line on standard error that names the run, and returns `true, nil`.
  - Any other error ends `Serve`, as today.
- `Kernel.Serve(ctx, poll, drain)` keeps its signature. Its `Requeue` at the start ends each stopping run.
- Hides: the goroutine that reads the status, and the one cancel that the timeout and the stop share.

### loom abandon command

- `loom abandon <run> [--reason "<text>"]`. `--reason=<text>` works too, and the flag may come before or after the run, as in `loom answer`.
- Output on standard output, one line: `<run>: abandoned at <state>` for a ready or waiting run, or `<run>: stopping, loom serve ends it` for a running run.
- Exit codes: 0 when the run was abandoned or got its stop request. 1 with one line on standard error, after the `loom: ` that every error of `loom` has: `run <run>: not found`, `run <run>: has ended as <status>`, `run <run>: is already stopping`, or the usage line `usage: loom abandon <run> [--reason "<text>"]` for no run or more than one, for a flag other than `--reason`, or for `--reason` with no text after it.
- `loom help` lists the command with its flag.
- Who asked is always `cli`.
- Hides: the call of `Store.Abandon`.

### Viewer server

- `view.Server` gains `Abandon func(ctx context.Context, run, reason string) (status string, err error)`. `cmd/loom/view.go` gives it: it calls `Store.Abandon(run, kernel.ByViewer, reason)` and returns the status.
- `POST /api/runs/{id}/abandon`:
  - The body is one JSON object `{"reason": "<text>"}` of the type `application/json`, at most 1 MiB. `{}` is an abandon with no reason.
  - 200 with `{"status": "abandoned"}` or `{"status": "stopping"}`.
  - 400 for a body of another type, past the limit, that is no JSON object, or that holds more than one value. Abandon is not called.
  - 404 for an error that wraps `ErrRunNotFound`, 409 for one that wraps `ErrRunEnded` or `ErrRunStopping`, each with the error's message as plain text. 500 for any other error.
  - 501 when `Abandon` is nil.
  - The guard of every route comes first: 403 for a foreign Host or Origin on a loopback address, 401 with no token or cookie on another address.
- The run document of `GET /api/runs/{id}` and of the stream:
  - `run.status` may be `stopping`, as may `status` in `GET /api/runs`.
  - `run.input` holds `question`, `prompt` and `memory`, a list of `{name, artifact, revision}` from the run's `loom.run.start`. The list is empty for a run with no bound memory.
  - `run.workflow_dir` is the name of the run's workflow folder when that folder lies right under `LOOM_WORKFLOWS` and holds a `workflow.json`, and `""` otherwise.
  - `run.end` is `{by, reason}` from the run's `loom.run.end` when that entry names who asked, and absent otherwise. With `?at=<seq>` it is there only once the end entry is among the entries up to `seq`.
  - A model call with no end entry of a stopping run is `open` while its launch has not ended.
  - `run.abandonable` is true for a ready, running or waiting run, and false for a stopping, delivered or abandoned run. The page shows the Abandon button only when it is true.
  - Each item of `run.input.memory` also holds `value`: `<name>=<artifact>@<revision>`, or `<name>=<artifact>` when the revision is 0. Start again puts it in the Start screen as it is.
  - Each step visit holds `running`: true while its launch has not ended and the run is running or stopping. The step graph draws such a visit as running.
  - These three rules sit in Go, where `go test` reaches them, as `docs/test-strategy.md` asks (owner, in verify, 2026-12-22, for the drawing of a stopping run).
- The stream ends when the run is delivered or abandoned, as before: a stopping run is followed on.
- The API serves only the page of the same binary. It is no public contract.
- Hides: the mapping of the kernel's errors to statuses, the read of the memory from the start entry, and the match of the folder against `LOOM_WORKFLOWS`.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- A reader must learn `loom abandon`, its flag `--reason`, its two output lines and its exit codes: `docs/reference.md`, beside the other commands, and the list "What Loom does today" of `README.md`.
- A reader must learn the status `stopping`, and that `loom serve` cuts the launch of a stopping run within about one poll interval, or ends it at its start when no serve ran: `docs/reference.md`, at the statuses and at `loom serve`.
- A reader must learn the Abandon button, the stopping display, who ended a run, Start again, and the request `POST /api/runs/<run>/abandon` with its answers: `docs/reference.md`, in "The viewer" and its table of requests.
- A reader must find the event `loom.stop_request.start`, the attrs `by` and `reason` of `loom.run.end`, the status `stopping`, and the store methods `Abandon` and `EndStopped`: the event list, the `Status` line and the store of `docs/program-design.md`.

### Changed

- A run now has six statuses. Search `docs/reference.md` for "five statuses" and `docs/program-design.md` for "ready, running, waiting, delivered, abandoned".
- `abandoned` no longer means only that a step ended with no way on: a person can end a run too. Search `docs/reference.md` for "a step ended with no way on".
- The viewer now writes the store in two ways, a start and an abandon. Search `docs/reference.md` for "queues a run" and "never runs the run".

### Retired

none

### Removed

none

## Slices

### S1: Abandon a waiting run

Delivers: run-abandon "A waiting run is abandoned", "A ready run is abandoned", "An unknown run is refused", "A command with no run is refused", "An unknown flag is refused", "The end entry names the command line and the reason", "An abandon with no reason holds no reason", "A run ended by its workflow names no one", "An abandoned run has one end", "An abandoned gate takes no answer", "A run abandoned before its launch is left alone"; run-viewer "A request from another site abandons nothing", "Another address needs the token to abandon", "A waiting run is abandoned from the viewer", "An abandon of an unknown run is not found", "An abandon that is no single JSON object is refused", "A viewer with no way to abandon abandons nothing", "An abandon that fails for another reason is a server error", "A confirmed abandon ends the run" (verify checklist), "A cancelled confirm changes nothing" (verify checklist), "Leaving the run closes the dialog" (verify checklist), "The run document says whether a run can be abandoned", "In a replay the buttons follow the run as it is now" (verify checklist).
Seam: Kernel store; Kernel loop; loom abandon command; Viewer server; Page (not proven by a test)
Depends on: none
Done when: `loom abandon` on a waiting run and `POST /api/runs/{id}/abandon` on a ready run each end the run as abandoned with one `loom.run.end` entry that names who asked, and `Kernel.Tick` goes on past a run that was abandoned between its pick and its launch.
Evidence: none

### S2: Request a stop of a running run

Delivers: run-abandon "A running run gets a stop request", "An ended run is refused", "A stopping run is refused", "The stop request is recorded with the status", "loom status shows a stopping run"; run-viewer "A running run gets a stop request from the viewer", "An ended or stopping run is refused", "A stopping run is shown as stopping", "The stream follows a stopping run", "A call of a stopping run stays open", "The open step of a stopping run is drawn as running".
Seam: Kernel store; loom abandon command; Viewer server; Page (not proven by a test)
Depends on: S1
Done when: `loom abandon` on a running run sets it to `stopping` with a `loom.stop_request.start` entry, an abandon of a stopping or a delivered run is refused with exit 1 and with 409, and `loom status`, the run list and the run document give the status `stopping`.
Evidence: none

### S3: loom serve honours a stop

Delivers: run-abandon "A running step is cut", "A cut launch leaves no retry", "A failed read of the run's status during a launch stops serve", "A stop asked while no serve runs", "Only a stopping run is ended as stopped", "A stopping run with no stop request is still ended", "The stop wins over a step that ends", "A launch that fails while the run is stopping ends the run".
Seam: Kernel loop; Kernel store
Depends on: S2
Done when: with a fake Runner that blocks until its context is cancelled, a stop request ends the run as abandoned within one poll interval with who asked and the reason of the request, a step result that comes after a stop request is not applied, and `Serve` ends a stopping run at its start with no launch.
Evidence: none

### S4: Start again

Delivers: run-viewer "An abandoned run shows who ended it and why", "A run ended by its workflow shows no one", "The run document gives the inputs", "A run of a folder outside the list has no workflow name", "Start again fills the Start screen" (verify checklist), "The run document gives each memory as Start again fills it".
Seam: Viewer server; Page (not proven by a test)
Depends on: S1
Done when: `GET /api/runs/{id}` of a run abandoned with a reason gives its question, prompt, memory, workflow name, who asked and the reason, and the verify checklist passes for Start again and for who ended a run.
Evidence: none
