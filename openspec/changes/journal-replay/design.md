# Design: journal-replay

## Context

See `proposal.md` for why. The facts this design rests on:

- The journal is the `journal` table of `loom.db` (ADR 0006): `seq, run_id, time, event, step, attrs, body`. A conversation lives only inline in the `loom.step.end` record of a step (`evidence/02-engine-journal-format/findings.md`).
- Every model call of a step passes the model proxy (`internal/kernel/proxy.go`, ADR 0007). The proxy knows the launch by a token in its URL, takes out the tools the step does not allow, and passes on a JSON reply or a stream of events. It stores nothing today.
- `loom serve` runs the kernel and the proxy and holds the model keys. `loom start` only creates a ready run. The store runs in WAL mode, so a second process can read it while `loom serve` writes.
- v0's viewer was a Go server with one embedded page. The server folded the journal into one document of run, tree, flow and events, and streamed changes on a short tail. The page never read the journal's format (`evidence/01-v0-runview-format/findings.md`).
- OpenTelemetry is no better record for Loom: its pipeline is not durable, its file exporter is not stable, and the GenAI conventions are in Development status (`evidence/03-otel-research/note.md`). The owner left it for a later run.
- The owner reviewed four rounds of mocks in the style of loom-design and picked a shape for each kind of element in the workflow drawing (`evidence/04-ui-mocks/README.md`).

## Goals / Non-Goals

**Goals:**

- Every model call is on record before it goes out, and its reply after, with the raw bodies kept once.
- The rules of the viewer (pairing calls, open and cut calls, retries, gates, replay, the drawing's layout) sit in Go, where `go test` reaches them.
- The page only draws and handles clicks.

**Non-Goals:**

- No export of the journal to another format, and no OpenTelemetry.
- No deletion of old bodies or old runs.
- No browser test of the page.
- No change to how a step ends, retries or records its conversation.

## Decisions

The decisions of this change, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- [`loom.db` grows by megabytes for each step, because each request repeats the whole conversation.] → Bodies are compressed and kept once by digest. The ADR on the body table names the size as its review trigger.
- [A store that is busy past its busy timeout now fails a launch, where the launch used to go on.] → The kernel retries the launch once, as for any failed launch, and the viewer reads with short queries.
- [The page is code that `go test` does not reach.] → The logic sits in the fold and the layout. Verify runs the fixed list of `verify-checklist.md` in a browser.
- [The proxy reads the run and the step from the bundle's field names.] → The bundle's `run` and `step` fields are part of the step contract already. A test of the call recorder checks the ids in the entries.
- [The view document is sent whole on each change of a live run.] → It holds no bodies. A run of hundreds of calls is the point to send only what changed.

## Migration Plan

The new table is created with `CREATE TABLE IF NOT EXISTS` when the store opens, as every table is today. Runs recorded before this change have no call entries: the viewer shows their steps and conversations from the end records, and no calls. Nothing is rewritten.

The rename of slot to memory is a change of its own, and it lands first. Slice S9 uses the word memory in the Start screen and the flag of `loom start` after the rename.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Call recorder | The proxy's HTTP interface, with a stand-in model API on `httptest` and a real SQLite store in a temp folder | The start entry before the call goes out, the end entry for a JSON reply and a stream, thinking apart from text, no header kept, the request id, error, refused and cut calls, a failed write, bodies kept once | Quirks of the real Anthropic stream and of Dagger's client | The model API: a stand-in server. Dagger: not reached |
| Body store | Inside the call recorder and the viewer server: proven through their rows | A body read back byte for byte, one copy of a body seen twice | Nothing of its own | None |
| Fold | The fold function: a run and its journal entries in, the view document out | Pairing of call entries, an open call, a cut call, a crashed launch, retries, a waiting gate, the end of a run, the document after any entry (replay), old runs with no call entries | The JSON the page receives, which the viewer server row catches | None |
| Drawing layout | The layout function: a loaded workflow in, shapes and lines out, with golden files for each workflow under `workflows/` | A shape for each kind, a gate's exits, each loop with its limit, memory, secrets and tools on a step, every workflow of the repo | How the drawing looks | None |
| Viewer server | The HTTP API through `httptest`, against a temp `loom.db` filled through the kernel's store | The run list, a run's view document and replay, the live stream, a raw body, the workflow list and drawing, Start, the Host, Origin and token checks, and that reads change nothing | The page in a browser | The store: real SQLite in a temp folder |
| View command | The command's entry, as `cmd/loom/main_test.go` tests the other commands | The default address, `--addr` with the printed token URL, the exit codes | A real browser | None |
| Snapshot export | The snapshot tests that exist (`internal/kernel/snapshot_test.go`) | The call entries in the journal file with their digests, and no body in the folder | Nothing new | None |
| Page | Not proven by a test | | The play button, the lanes dropdown, resizing and hiding panels, and the look of every screen: the owner chose a fixed checklist in a browser at verify, with screenshots, the console and a state check after each action | A browser, driven by the Chrome DevTools server at verify |
| Docs and records | Not proven by a test | | The text of the docs, the ADRs, the glossary and the principles: a review reads them | None |

## Interface sheet

Settled at Program design.

### Call recorder

- `StartModelProxy(listen, upstream string, calls CallJournal) (*ModelProxy, error)`. `calls` is the store. `loom serve` passes its `*SQLite`.
- `(*ModelProxy).Open(builtin []string, run, step string) (*ProxyLaunch, error)`. `Dagger.Launch` reads `run` and `step` from the bundle it already writes.
- `CallJournal` has two methods. `CallStart(ModelCallStart, request []byte) error` writes the start entry and the request body in one transaction. `CallEnd(ModelCallEnd, reply []byte) error` writes the end entry and the reply body (nil for no body) in one transaction.
- `(*SQLite).Body(digest string) ([]byte, bool, error)` returns the raw bytes of a body.
- The journal entries:
  - `loom.model_call.start`: attrs `call` (an id such as `c-3fa91c`, unique in the run), `model`, `stream` (true or false), `request` (`digest`, `size`). Body `{}`.
  - `loom.model_call.end`: attrs `call`, `model` (the model of the request, as in the start entry), `status` (`ok`, `error`, `refused` or `cut`), `http_status`, `request_id`, `stop_reason`, `duration_ms`, `usage` (as the model API gives it), `reply` (`digest`, `size`, or absent with no body), `refused_tool` (with `refused` only), `error` (a short text, with `error` and `cut` only). Body `thinking` (a list of `{text}` or `{redacted: true}`), `text` (a list of texts), `tool_calls` (a list of `{id, name, input}`).
- Order: the start entry is written before the request goes out. The end entry is written after the last byte of the reply has been passed on, or when the call fails.
- Errors: a start entry that cannot be written answers the step with HTTP 500 and `api_error`, and nothing goes out. An end entry that cannot be written marks the launch failed, and `Dagger.Launch` returns an error that names the call, so the kernel retries the launch.
- Size cap: a request or a reply is read up to 256 MiB. A reply past the cap reaches the step only up to the cap and then breaks off, and its end entry has the status `error`. The stored body and the end entry hold what the step got, so nothing is shortened behind its back.
- Hides: the tool filter, the parse of a stream into thinking, text and tool calls, the digest and the compression of bodies.

### Fold

- `view.Fold(run kernel.Run, entries []kernel.Entry) Doc` folds a prefix of a replay: the document as it stood after the last entry, with the run's status and current step from the entries up to it. `view.FoldWhole(run, entries) Doc` folds the whole run, with the run's status and current step from its row. Entries are in journal order.
- `Doc` holds `run` (id, workflow, status, state, times), `steps` (in order, each with its kind, its launches, and its answer for a gate), and for each launch its `calls` (call id, status, open or cut, model, duration, usage, thinking, text, tool calls, the digests of its bodies). It holds `events` too: the seq, the time and a short label of every entry, for the lanes and the replay.
- A call with a start entry and no end entry is `open` while the run's status is `running` and its launch is still at work, and `cut` once its launch has ended (a later `loom.retry`, `loom.step.end` or `loom.step.start` of the same step) or the run no longer runs.
- Errors: none. An entry of an unknown event is kept in `events` and changes nothing else.
- Hides: the pairing of entries, the launch a call belongs to, and every rule on how an event changes the document.

### Drawing layout

- `view.Layout(wf kernel.LoadedWorkflow) Drawing`, from `kernel.LoadWorkflow`.
- `Drawing` holds `nodes` (id, kind `agent`, `gate`, `deliver` or `abandon`, position and size, and for an agent its memory, secrets and tools), `edges` (from, to, label, and `back: true` for a loop, with the target's `max_visits`) and the size of the whole. It also holds `memory`: a placed mark for each memory the workflow declares (name, whether it is written, position and size, and the points of its line to the start mark). Every shape and line lies inside the size of the whole: the page places nothing of its own.
- Errors: none. A workflow that does not load never reaches the layout.
- Hides: the placement of nodes and the routing of lines.

### Viewer server

- `view.Server{Store, Workflows, Start}` with `Handler() http.Handler`. `Store` is the `*SQLite`. `Workflows` is the folder of `LOOM_WORKFLOWS`. `Start` is `func(ctx, StartRequest) (runID string, err error)`, which `cmd/loom` gives.
- Routes:
  - `GET /`: the page.
  - `GET /api/runs`: the run list, newest first.
  - `GET /api/runs/{id}`: the view document. `?at=<seq>` gives the document after that entry. 404 for an unknown run.
  - `GET /api/runs/{id}/stream`: server-sent events. Event `doc` with the whole document each time the journal of the run grows, read every 250 ms. Event `end` when the run is delivered or abandoned.
  - `GET /api/bodies/{digest}`: the raw body. 404 for an unknown digest.
  - `GET /api/workflows`: each folder with its name, and its error when it does not load.
  - `GET /api/workflows/{name}/drawing`: the drawing. 404 for an unknown name, 422 for a folder that does not load.
  - `POST /api/runs`: a JSON object with `workflow`, `question`, `prompt` and `memory` (a list of `<name>=<artifact>[@<revision>]`). The workflow is a name of the workflow list, never a path. 201 with `{id}`. 400 with the message of `loom start` when it refuses, and 400 for a workflow given as a path. The body is one JSON object of the type `application/json`, at most 1 MiB: 400 for any other. 501 when the server has no Start function.
- Guard: on a loopback address, 403 for a Host that is not the listen address and for an Origin that is not the page's own. With a token, 401 without the token or its cookie. The first request with `?token=` sets the cookie `loom_view`, HttpOnly and SameSite=Strict.
- The API serves only the page of the same binary. It is no public contract.
- Hides: the fold, the layout, the tail of the journal, the reads of the store.

### View command

- `loom view [--addr <host:port>]`. The default address is `127.0.0.1:7420`.
- Output: one line, the URL of the page. With a non-loopback `--addr`, the URL holds `?token=<random>`.
- Exit codes: 0 when an interrupt stops it, 1 when it cannot listen or open the store, with an error that names the cause.
- Hides: the wiring of the store, the workflow folder and the start function.

### Snapshot export

- No new interface. The journal file of a listed run holds the new entries as it holds every record. The body table is not exported.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- How to run `loom view`, its flag `--addr` and the token: `docs/reference.md`, beside the other commands, and the command list of `README.md`.
- The two events `loom.model_call.start` and `loom.model_call.end` and the body table: the event list and the store of `docs/program-design.md`.

### Changed

- Loom now has one page of its own. Search for "no UI" and "UI code" in `AGENTS.md` and `docs/`.
- The run view moves from the planned loom-frontend into Loom. Search for "loom-frontend" and "renders runs" in `docs/design.md`.
- The proxy now writes the journal. Search for "proxy" in `docs/architecture.md` and `docs/program-design.md`.

### Retired

- "Loom has no UI".

### Removed

none

## Slices

### S1: One model call, recorded and shown

Delivers: model-call-records "A model call has a start entry before the model API sees it", "The stored request is the one the model saw", "No header is stored", "Thinking is kept apart from the answer", "The request id is recorded", "A body reads back unchanged", "The end record of a step is unchanged"; run-viewer "The viewer starts on the loopback address", "A delivered run is shown whole".
Seam: Call recorder; Fold; Viewer server; View command
Depends on: none
Done when: a run of `workflows/stub` with one JSON model call through the proxy holds both call entries, and `GET /api/runs/{id}` from `loom view` returns that call with its thinking and text.
Evidence: `evidence/02-engine-journal-format/findings.md` (the journal and the proxy today); `evidence/01-v0-runview-format/findings.md` (the shape of v0's view document); `evidence/04-ui-mocks/README.md` (the insight screen the page follows)

### S2: The guard

Delivers: run-viewer "A request from another site is refused", "A request for another host name is refused", "Another address needs the token", "A port in use is an error", "An interrupt ends the viewer cleanly".
Seam: Viewer server; View command
Depends on: S1
Done when: the viewer answers 403 to a foreign Host or Origin, with `--addr` prints a token URL and answers 401 without the token or its cookie, and `loom view` exits with 1 on a port in use and 0 on an interrupt.
Evidence: none

### S3: Streams and calls that fail

Delivers: model-call-records "Redacted thinking is marked", "A streamed reply gives the same entry", "An error reply is recorded", "A model API that cannot be reached is recorded", "A refused tool call is recorded", "A stream that ends early is recorded", "The same body is kept once".
Seam: Call recorder
Depends on: S1
Done when: a JSON reply and a stream of the same content give equal end entries, and each failed call has an end entry with its status.
Evidence: none

### S4: Writes that fail

Delivers: model-call-records "A call whose start entry fails is not sent", "A launch whose end entry fails is retried".
Seam: Call recorder
Depends on: S1
Done when: a refused start entry sends nothing upstream, and a refused end entry fails the launch.
Evidence: none

### S5: The whole run

Delivers: model-call-records "A crashed launch keeps its calls", "A call cut by a crash keeps its start entry"; run-viewer "A gate that waits is shown as waiting", "A call with no end is shown as cut off", "The raw request is shown on demand", "Opening a run changes nothing", "An unknown run or body is not found".
Seam: Fold; Viewer server
Depends on: S1, S3
Done when: the fold gives the right document for a retried step, a crashed launch, a waiting gate and a cut call, and the API serves a raw body by its digest.
Evidence: `evidence/04-ui-mocks/README.md` (the steps tree, the lanes and the detail panel)

### S6: Live runs and the run list

Delivers: run-viewer "Running and ended runs are listed", "A new run appears", "A new call appears while the run runs", "The stream ends with the run".
Seam: Viewer server
Depends on: S5
Done when: the stream sends a new document within one second of a new entry, and sends `end` when the run ends.
Evidence: `evidence/04-ui-mocks/README.md` (the run list screen)

### S7: Replay and panels

Delivers: run-viewer "Play steps through the run", "A replay writes nothing", "A panel is hidden and shown again", "A panel is resized".
Seam: Fold; Viewer server; Page
Depends on: S5
Done when: `?at=<seq>` gives the document after each entry, and the verify checklist passes for play, the lanes dropdown, resize and hide.
Evidence: `evidence/04-ui-mocks/README.md` (the play button, the lanes dropdown and the panels the owner asked for)

### S8: Workflows and their drawing

Delivers: run-viewer "Every workflow of the repo is listed", "A broken workflow is listed with its error", "Every workflow of the repo is drawn", "A gate and a loop are drawn".
Seam: Drawing layout; Viewer server
Depends on: S1
Done when: the golden file of each workflow under `workflows/` matches its layout, and the API lists a broken folder with its error.
Evidence: `evidence/04-ui-mocks/README.md` (the drawing with a shape for each kind, which the owner picked)

### S9: Start from the viewer

Delivers: run-viewer "A run is queued", "A refused start creates no run", "The viewer runs nothing", "A workflow path is refused" (owner's answer at verify).
Seam: Viewer server
Depends on: S2, S8
Done when: `POST /api/runs` creates a ready run as `loom start` does, and a refused start creates none.
Evidence: `evidence/04-ui-mocks/README.md` (the Start screen)

### S10: Snapshots hold the call entries

Delivers: Tests only: snapshots "The call entries are in the snapshot without their bodies".
Seam: Snapshot export
Depends on: S1
Done when: a snapshot of a run with one call holds both entries with their digests and no body.
Evidence: none

### S11: Docs and records

Delivers: the Docs section of this design.
Seam: Docs and records
Depends on: S1
Done when: every item of the Docs section is in its doc, and no doc says that Loom has no UI.
Evidence: none

### S12: A call of an ended launch is cut off

Delivers: the corrected behaviour: run-viewer "A call of an ended launch is cut off while the run runs again" (owner's answer during the build: a call with no end entry is cut once its launch has ended).
Seam: Fold
Depends on: S5
Done when: the fold shows a call with no end entry as cut once its launch has ended (a later `loom.retry`, `loom.step.end` or `loom.step.start` of the same step follows it in the journal), and as open while its launch is still at work in a running run.
Evidence: none

