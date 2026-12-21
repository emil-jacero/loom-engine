# Proposal: journal-replay

## Why

A person cannot see what a run did. The journal holds each conversation only in the end record of a step. A crashed launch loses its conversation, and a long model call shows nothing while it runs. Loom v0 had a page that replayed a run from its journal. Loom v1 has no such page and no record of a single model call.

## User stories

- As the owner, I want the journal to hold every model call and its reply, with the model's thinking apart from its answer, so that I can see what the model saw and thought.
- As the owner, I want the raw request and reply of each call kept, so that a later replay can run from the exact bytes.
- As the owner, I want a list of running and earlier runs, so that I can pick one to look at.
- As the owner, I want to replay a run step by step with a play button, and follow a run that is still going, so that I can see what happened and when.
- As the owner, I want to see a drawing of each workflow, so that I can read its steps, gates, ends and loops at a glance.
- As the owner, I want to start a run from the page, so that I need no command line for it.
- As the owner, I want the page closed to other machines unless I open it with a token, so that no one else reads my prompts or starts paid runs.

## What Changes

- The model proxy writes two journal events for every model call: `loom.model_call.start` before it forwards the request, and `loom.model_call.end` when the reply has ended or failed. The end entry holds the model's thinking apart from its text and its tool calls, with the usage, the time and the request id.
- The raw request and reply bodies are stored in a new table of `loom.db`, compressed and keyed by their SHA-256 digest. No header is stored.
- A new command, `loom view`, serves the viewer: a page built into the binary that lists runs and workflows, replays a run, follows a live run, draws a workflow and queues a new run.
- `loom view` listens on `127.0.0.1:7420` by default. `--addr` opens it on another address, and then every request needs a token.
- A snapshot export holds the new entries with their digests, and no body.
- AGENTS.md no longer says that Loom has no UI. Four ADRs record the architecture, the glossary gains five terms, and `docs/principles.md` gains the naming rule of journal events.

Out of scope:

- OpenTelemetry. The research of this run found that Loom's SQLite journal is the better record. An export to OpenTelemetry, and traces shared with Dagger, are left for a later run.
- Cost. Loom stores no prices, so the viewer shows tokens only.
- Re-running a run from a recorded call. That is milestone 7, Playback.
- Browser tests of the page. Verify looks at each screen with a fixed checklist.

This change depends on the rename of slot to memory, a change of its own. The Start screen uses the word memory, and its build waits until the rename has landed.

## Capabilities

### New Capabilities

- `model-call-records`: what the journal and the store hold for each model call that a step makes.
- `run-viewer`: the command `loom view`, its page, its HTTP API, and who can reach it.

### Modified Capabilities

- `snapshots`: a snapshot export holds the model call entries with their digests and no body.

## Impact

- Code: `internal/kernel/proxy.go`, `internal/kernel/dagger.go` and `internal/kernel/sqlite.go` (the call entries, the body table); a new package `internal/view` (fold, layout, server, page files); `cmd/loom/view.go` and the usage text of `cmd/loom/main.go`.
- Public contracts: the new journal events, the new table of the store, and the new command with its flag `--addr`.
- Dependencies: none. The server and the page use Go's standard library and plain HTML, CSS and JavaScript.
- Docs: AGENTS.md, `docs/design.md`, the event list of `docs/program-design.md`, `docs/principles.md`, `GLOSSARY.md` and four new ADRs.
