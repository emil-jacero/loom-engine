# Proposal: run-actions

## Why

A person cannot end a run. A run that waits at a gate nobody will answer stays open for good, and a running step that went wrong spends money until it ends or times out after 30 minutes. A run also cannot be tried again from the viewer: a person must type the question, the prompt and the memory again on the Start screen.

## User stories

- As the owner, I want to abandon a run that waits or is queued, so that runs I gave up on no longer show as open.
- As the owner, I want to stop a running run, so that a step that went wrong stops spending money.
- As the owner, I want to give an optional reason when I abandon a run, so that I can later tell why it ended.
- As the owner, I want to abandon a run from the command line and from the viewer, so that I can do it where I am.
- As the owner, I want the viewer to show a run as stopping until `loom serve` has ended it, so that I can see that my request was taken.
- As the owner, I want to start a run again from the viewer with its question, prompt and memory filled in, so that I can change them or run the same input once more.

## What Changes

- A person can abandon any open run: a ready or waiting run ends as `abandoned` at once, and a running run gets a stop request.
- A new run status, `stopping`: the run has a stop request, and `loom serve` has not ended it yet. A stopping run is open. It is not final.
- A new journal event, `loom.stop_request.start`, with who asked (`cli` or `viewer`) and the optional reason. It is written in the transaction that sets the run to stopping.
- The `loom.run.end` entry of a run that a person ended holds who asked and the reason, beside the status.
- A new command, `loom abandon <run> [--reason "<text>"]`.
- `loom serve` watches the row of the run it launches and cuts the launch when the run is stopping, the same way the launch timeout cuts it. Then it ends the run as abandoned. A step that ends just as a stop is asked for does not move the run on: the stop wins. At its start, `loom serve` ends each stopping run as abandoned, with no launch.
- `loom serve` no longer stops with an error when a run ended under it: it leaves that run alone and goes on.
- The viewer gains `POST /api/runs/{id}/abandon` behind its guard, an Abandon button with a confirm dialog in the header of the run page, a stopping display, who ended a run and why, and a Start again button that fills the Start screen with the run's inputs.

Out of scope:

- A guard against two `loom serve` processes on one store.
- Abandoning many runs at once, and buttons in the rows of the run list.
- Resuming or retrying an ended run. Every end stays final (principle 3): Start again makes a new run.
- A new test that a stop kills a real Dagger process: the stop cancels the same launch context as the timeout, which `test/stop.sh` and the launch tests prove.

## Capabilities

### New Capabilities

- `run-abandon`: how a person ends an open run for good, the stop request of a running run, and how `loom serve` honours it.

### Modified Capabilities

- `run-viewer`: the viewer abandons a run, shows a stopping run and who ended a run and why, and starts a run again from its inputs (ADDED requirements only).

## Impact

- Code: `internal/kernel/next.go` (the status), `internal/kernel/store.go` and `internal/kernel/sqlite.go` (`Abandon`, `EndStopped`, the typed errors, the start of serve), `internal/kernel/loop.go` (the watcher, the skip); `cmd/loom/abandon.go`, the usage text and dispatch of `cmd/loom/main.go`, `cmd/loom/view.go` (the Abandon function of the viewer); `internal/view/server.go` and `internal/view/fold.go` (the route, the run document); the page under `internal/view/page`.
- Public contracts: the new command with its flag, output and exit codes; the status `stopping`; the event `loom.stop_request.start`; the new attrs of `loom.run.end`.
- Dependencies: none.
- Docs: `docs/reference.md`, `README.md`, `docs/program-design.md`. The glossary terms Abandon and Stop request, and ADR 0028, are written by the explore session, not by this change's build.
