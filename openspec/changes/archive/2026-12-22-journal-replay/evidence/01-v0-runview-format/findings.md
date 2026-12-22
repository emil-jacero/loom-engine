# v0 run view: the data format it expects

Source: the Loom v0 repo (`loom-framework-v0`), read only. Every path below is relative to that repo's root.
`file:N` is a line, `file:N-M` a range. Nothing in the repo was changed. One `go test -overlay` run was used to
print example lines for record kinds that no fixture holds (see "Examples"); the overlay file lived outside the
repo.

## 0. In one paragraph

The v0 UI ("run view") is a **local Go HTTP server** started by `loom view`, serving two embedded HTML pages
with vanilla JS. It works on **finished and live runs alike**: it folds the run's `journal.jsonl` into a step
tree plus a flat list of timeline events, sends that as one JSON document, and for a live run tails the
journal every 100 ms and pushes new events over **server-sent events**. The journal is **JSON Lines, one
OTLP/JSON `LogsData` per line** (one resource, one scope `loom.journal`, one log record), journal **version 5**,
written with `go.opentelemetry.io/collector/pdata/plog`. Content (prompts, model output, tool results, step
input/output) is **inline** in the log record body as a JSON string; the only cap is **16 MiB per line**. No
OTLP export exists (plan 04 is parked); OTel is used only as an on-disk encoding, plus OTLP/JSON metrics of the
journal's own write timings in `metrics.json`.

---

## 1. What the UI shows

### 1.1 How it is started

- CLI: `loom view [<run-id-or-prefix>] [--port N]`, default port 7420, listens on `127.0.0.1` only
  (`internal/cli/view.go:24-27`, `:103`). Registered at `internal/cli/cli.go:151`.
- One viewer per user, enforced by an `flock` on `<state>/harness/view.lock`, which also stores the
  viewer's URL so a second invocation prints it (`internal/cli/view.go:87-101`, `:152-193`).
- It serves every run under the runs folder, not one run (`internal/cli/view.go:111`,
  `internal/runview/runview.go:75-77`).
- Server, not static page: HTML is embedded with `//go:embed` (`internal/runview/runview.go:43-47`) and all
  data comes from JSON endpoints. Read-only: any method but GET/HEAD gets 405
  (`internal/runview/runview.go:252-262`).
- Live and post-run: liveness is "is the run's `lock` file flock-held by the kernel"
  (`internal/runs/runs.go:58-69`). A live run's page opens an `EventSource`; a finished one loads once
  (`internal/runview/page.html:3256-3308`).
- A sibling CLI, `loom journal <run> --flat`, prints each record as one flat JSON object for `jq`
  (`internal/cli/journal.go:19-37`, `internal/journal/flat.go:9-64`).

### 1.2 Routes (the whole browser contract)

From the package doc `internal/runview/runview.go:5-21` and the mux at `:92-158`:

| Route | Returns |
|---|---|
| `GET /` | front page `front.html` (`runview.go:93-100`) |
| `GET /api/runs` | `Rows{runs: []runs.Row, hidden}` (`front.go:17-26`) |
| `GET /api/runs/stream` | SSE: `row`, `remove {id}`, `hidden {n}`; folder rescan every 1 s (`front.go:143-187`, `:15`) |
| `GET /runs/<id>` | run page `page.html`, or a one-sentence "gone" / "old format" page (`runview.go:106-119`, `:235-250`) |
| `GET /api/runs/<id>` | one `Doc{run, tree, flow, events}` JSON blob, bodies cut to 4096 bytes (`runview.go:161-179`, `:50`) |
| `GET /api/runs/<id>/item/<eventId>` | one `Event` with its whole body (`runview.go:181-189`) |
| `GET /api/runs/<id>/stream` | SSE: `event` (one Event, SSE `id` = event id), `tree` (whole Node tree when changed), `end {status}`; resume with `Last-Event-ID` / `?after=` and `?have=id,...` (`stream.go:17-31`, `:36-136`) |
| `GET /api/runs/<id>/wire/<seq>` | raw `wire.log` of the launch whose `loom.launch.start` has that `loom.seq`, as text, never parsed (`runview.go:205-233`) |

### 1.3 Front page (`front.html`)

A table of runs, filterable by status, live-updated over SSE (`internal/runview/front.html:148-162`,
`:190-199`). Row fields (`internal/runs/rows.go:21-40`): `id, flow, task, status, start, duration_ms, step,
waiting, url, old_format, tokens`. These are derived from the journal's **short-type lines** via
`journal.ReadLines` (`internal/runs/runs.go:80-118`, `internal/runs/rows.go:44-100`) plus files around it:
`run-inputs.json` (`flow`, `task`; `internal/runs/runs.go:145-155`), `result.json` (final `status`;
`internal/runs/runs.go:121-143`) and the `lock` (live). `tokens` sums `usage` of `finish` and `retry` lines
(`internal/runs/rows.go:62-74`). `step`/`waiting`/`url` = deepest open step, its `loom.review.opened` URL, or
"is a person gate" (`internal/runs/rows.go:78-99`).

### 1.4 Run page (`page.html`) views

Markup: `internal/runview/page.html:366-428`. All views are rendered from the same client `state`
(`page.html:1384-1418`): `doc` (the `Doc`), `events` (sorted by `at`), and the playhead `t`.

| View | Where | Fields it reads |
|---|---|---|
| **Header**: run id, flow, status badge, "waiting for you" chips with review link, duration, detail-level buttons (summary/items/full) | `page.html:1939-1957`, `:1594-1595` | `run.id, run.flow, run.status, run.live`; tree nodes' `url, by, status, start, end` |
| **Scrubber + event marks** (time slider over the run, marks coloured by kind group, snap, prev/next) | `page.html:375-378`, `:900-945`, `:3105` | `event.at, path, kind, summary` |
| **Playback controls** (play, speeds 0.1x-50x, skip idle gaps > 10 s, follow, newest first, jump to live) | `page.html:379-390`, `:949-990`, `:3005-3045` | `event.at`; tree `start/end` |
| **Kind filter chips** (thoughts, messages, tool calls with per-tool menu, commits, flow events) | `page.html:1293-1327`, `:2055` | `event.kind, event.tool` |
| **Step lanes** (Gantt-style per step; alternate "Tokens" icicle view) | `page.html:2101-2290`, `:795-830` | tree `path, start, end, status, children, parallel, by, launches[]`; for tokens: `step-end` events' `usage{input,output,cacheRead,cacheWrite}` |
| **Steps tree** (fold/unfold, status dot as of playhead, kind label, rounds count, gate answer badge, context counter, duration, launch rows with `wire.log` link) | `page.html:2738-2797`, `:1685-1729` | Node `path, name, kind, stepKind, by, control, status, answer, start, end, greyed, parallel, children`; Launch `key, launch, start, end, status, endClass, provider, model, effort, wire, seq, usage` |
| **Timeline feed** (rows: time offset, path, tool badge, ok/fail mark, summary + token usage; click to open body; "summary" level folds unit content into turns "thought · 5 tool calls (3 read, 2 bash) · 1 edit"; tool results nested under their call) | `page.html:2960-3001`, `:2917-2949`, `:1011-1065`, `:2898-2916` | Event `id, at, path, kind, launch, summary, body, cut, tool, error, usage, pair`; full body via `/item/<id>` when `cut` (`page.html:2875-2884`) |
| **Commit diff** (body coloured +/-) | `page.html:2937-2946` | `commit` event `body` (output of `git show --stat --patch`) |
| **Step Input / Output panes** | `page.html:1250-1266`, `:2951-2958` | the selected step's last `step-start` body (`input`) and the following `step-end` body (`output`) |
| **Context counter and stacked bar** (tokens used vs model window, estimated split: system, tool definitions, task, assistant, thinking, results; second level by section/tool) | `page.html:1069-1150`, `:2746-2749`, `:1270-1290` | `context` events: `context{used, window, model, parts{system,tools,task,assistant,thinking,results}, named{system[],tools[],results[]}}` |
| **Context panel** (run-wide peak per unit) | `page.html:1164-1240`, `:1974` | same `context` events |
| **Flow tab** (drawing of the flow as written, path the run took as of the playhead, loop rounds, gate exits, votes, nested flows foldable, zoom) | `page.html:2293-2700`, `:1740-1910` | `doc.flow` (FlowStep `path, name, kind, control, unit, by, description, answers, pass, run, maxLoops, need, cases, children`) overlaid with the tree (`status, answer, start, end`) |

Event kinds the client knows and groups (`internal/runview/timeline.go:19-36`, `page.html:1293-1303`):
`step-start, step-end, gate-verdict, halt, launch-start, launch-end, commit, prompt, system, auto-retry,
thought, message, tool-call, tool-result`, plus `context` (data for the counter, never a feed row,
`page.html:1317-1320`).

---

## 2. The journal format

### 2.1 File, encoding, version

- **File**: `<runs-dir>/<run-id>/journal.jsonl` (`internal/runfolder/runfolder.go:33`). Siblings the UI also
  reads: `run.json` (step list), `run-inputs.json` (flow, task), `result.json` (status), `lock` (liveness),
  `metrics.json` (not read by the UI), `repos/repo` and `worktrees/*` (git, for diffs), launch folders
  `pi/<path>/launches/NN/wire.log` (`internal/runfolder/runfolder.go:6-7`, `:33-69`, `:145-199`).
- **Encoding**: JSON Lines; each line is one OTLP/JSON `LogsData` with exactly one resource, one scope named
  `loom.journal`, one log record; encoded/decoded with `pdata/plog` `JSONMarshaler`/`JSONUnmarshaler`
  (`internal/journal/otlp.go:159-199`, `:207-236`; `docs/adr/0012-the-journal-is-otlp-log-records.md` §1).
  A decoder rejects a line with more than one resource/scope/record (`internal/journal/otlp.go:220-222`).
- **Resource attributes on every line**: `service.name = "loom"`, `loom.run.id`, `loom.journal.version = 5`
  (`internal/journal/otlp.go:81-88`, `:163-166`). Version is a resource attribute, not a field;
  `Version = 5` (`internal/journal/journal.go:65-68`). A line without it (v2/v3, which decode as an empty
  `LogsData`) is "Written by an older harness; it cannot be shown" (`internal/journal/journal.go:70-72`,
  `internal/journal/otlp.go:201-219`). The viewer reads version 5 only (ADR 0012, "Playback reads version 5
  only"). An unknown event name is skipped by readers (ADR 0012 amendment note; `internal/journal/lines.go:75-80`;
  the fold ignores it, `internal/runview/fold.go:76-78`).
- **Log record fields used**: `timeUnixNano` (epoch ns, never decreasing within a writer,
  `internal/journal/writer.go:311-316`), `eventName`, `traceId`, `spanId`, `attributes`, `body` (a
  **string** holding JSON, `internal/journal/otlp.go:197`). Severity, observed time and flags are not set.
  A record with no payload has no `body` key at all (`internal/journal/otlp.go:190-196`).
- **Order**: `loom.seq` (attribute, the line number from 1) is the total order; time is for display only
  (`internal/journal/journal.go:48-49`, ADR 0012 "One writer").
- **Durability**: one writer (the kernel), `fsync` after every line (`internal/journal/writer.go:17-20`,
  `:378-384`); a torn last line is ignored by readers and picked up once its newline lands
  (`internal/journal/read.go:14-18`, `internal/journal/records.go:75-111` i.e. `ReadFrom`).

### 2.2 Ids and parent/child links

(`internal/journal/journal.go:32-42`, `internal/journal/writer.go:267-441`, ADR 0012 "Ids")

- **Trace id** = first 16 bytes of SHA-256(run id) (`internal/journal/otlp.go:146-150`). One trace per run.
- **Span id** minted = first 8 bytes of SHA-256(run id + seq) (`internal/journal/otlp.go:152-157`), for
  span-opening records only: `loom.run.start`, `loom.step.start`, `loom.launch.start`, `loom.chat.start`,
  `loom.tool.start` (`internal/journal/writer.go:318-347`).
- **Parent** is an attribute, `loom.parent_span_id` (hex), written only on a span-opening record
  (`internal/journal/writer.go:331-365`). OTLP log records have no parent field, hence the attribute.
  - step start → enclosing block's current span (loop rounds `x@N` have no record of their own, so a round's
    steps hang on the loop's span), else the run span (`internal/journal/writer.go:425-441`);
  - launch start → the step's current span (`:352-353`);
  - chat start / tool start → the step's current launch span (`:354-359`).
- **Closing records carry the opener's span id**: step end/retry/halt/review.opened carry the step's span;
  launch end, prompt, context and auto-retry records carry the launch span; `loom.chat.message` carries the
  open chat span; `loom.tool.end` carries the tool span matched by `gen_ai.tool.call.id`; an unmatched close
  mints its own span parented on the launch (`internal/journal/conversation.go:17-32`, `:47-60`,
  `internal/journal/writer.go:337-347`).
  - Note: `loom.commit` rides the launch span, `loom.merge` the step span (`internal/journal/writer.go:241`, `:252`).
- **Paths**: `loom.step.path` is the step ids joined by `/` with a round number after each loop step (an at sign, then N), e.g.
  `fix/work@2/build` (`internal/journal/journal.go:54-55`). The UI builds its tree from the path string, not
  from span ids (`internal/runview/tree.go:90-106`).

### 2.3 Record kinds (event names), attributes, body

Event names: `internal/journal/otlp.go:24-37`, `internal/agent/record.go:11-24`. Attribute names:
`internal/journal/otlp.go:90-125`, `internal/journal/records.go:13-58`, `internal/journal/conversation.go:15`,
`internal/pirunner/tee.go`, `internal/pirunner/gatewayrecords.go`. Every record also carries `loom.seq`;
every record except `loom.run.start` carries `loom.step.path`. "?" = optional (string attributes are omitted
when empty, ints when 0: `internal/journal/writer.go:443-453`).

**Flow records** (kernel), the only ones with a "short type" for `ReadLines` (`internal/journal/otlp.go:70-79`):

| Event | Attributes | Body (JSON string) | Writer |
|---|---|---|---|
| `loom.run.start` | `loom.base` (first commit sha) | — | `writer.go:151-159` |
| `loom.step.start` | `loom.step.path`, `loom.step.kind` (unit/block/gate), `loom.parent_span_id`, `loom.gate.by?` (person/program/classifier), `loom.control?` (serial/parallel/loop/branch/race/quorum) | `{"input": {...}}?` resolved step inputs | `writer.go:161-178`, `journal.go:89-114` |
| `loom.step.end` | `loom.step.path`, `loom.outcome.status` (ok/stop), `loom.outcome.end` (ok/contract-failure/stopped/limit/escalation), `loom.outcome.reason?`, `loom.outcome.final?`, `loom.gate.answer?`, `loom.commit?`, `loom.base?`, `loom.usage.{input,output,cache_read,cache_write}?` | `{"output"?: {...}, "comments"?: [...], "report"?: {by,text}}`; a gate's verdict is `output.verdict {answer, reason, comments, detail{exitCode}}` | `writer.go:189-210`, `journal.go:125-232` |
| `loom.retry` | `loom.step.path`, `loom.launch`, `loom.outcome.*`, `loom.usage.*?` | — | `writer.go:122-130` |
| `loom.halt` | `loom.step.path` | `{"report": {"by","text"}}` | `writer.go:260-265` |
| `loom.review.opened` | `loom.step.path`, `url.full` | — | `writer.go:180-187` |
| `loom.commit` | `loom.step.path`, `loom.launch`, `loom.branch`, `loom.commit` (sha), `loom.commit.title` | `{"paths": [...]}` | `writer.go:234-248` |
| `loom.merge` | `loom.step.path`, `loom.launch`, `loom.branch`, `loom.commit` (sha) | `{"parents": [integration head, unit tip]}` | `writer.go:250-258` |

**Launch records** (kernel, with values from the runner):

| Event | Attributes | Body | Writer |
|---|---|---|---|
| `loom.launch.start` | `loom.step.path`, `loom.launch` (1-based), `loom.parent_span_id`, `gen_ai.operation.name = "invoke_agent"`, `gen_ai.provider.name?`, `gen_ai.request.model?`, `loom.endpoint?`, `loom.model.context_window?`, `loom.model.effort?`, `loom.tools?` (string list), `loom.launch.folder?` (relative to run root), `loom.session.file?` | — | `launch.go:36-59` |
| `loom.launch.end` | `loom.step.path`, `loom.launch`, `loom.end.class`, `loom.end.limit?`, `loom.end.detail?`, `loom.usage.*` | `{"report": {...}}?` on escalation/limit | `launch.go:61-76` |

**Conversation records** (runner → kernel via `agent.Recorder`; the kernel stamps path, seq, span;
`internal/journal/conversation.go:17-88`, `internal/agent/record.go:48-56`). The Pi runner's `tee` turns Pi
RPC lines into them (`internal/pirunner/tee.go:113-178`):

| Event | Attributes | Body |
|---|---|---|
| `loom.prompt.user` | `loom.prompt.id` ("prompt" or "nudge") | `{"message": "<text>"}` (`tee.go:113-126`) |
| `loom.context.system` | `loom.message.timestamp?` | Pi's system message minus `role`/`timestamp`: `{"content", "sections": {name: text\|null}, "toolsAdded": [{name, description, parameters}], "toolsRemoved": [...]}`; later records patch earlier ones (`tee.go:265-275`; reader `runview/conversation.go:230-288`) |
| `loom.context.user` | `loom.message.timestamp?` | `{"role":"user","parts":[{"type":"text","content"}\|{"type":"blob","modality":"image","content","mime_type"}]}` (`tee.go:276-313`). The UI ignores it (plan 03 decision, `.scratch/mvp/03-viewer-on-otel-journal-plan.md:65`) |
| `loom.chat.start` | (only path, seq, parent) | — (`tee.go:138-139`) |
| `loom.chat.message` | `gen_ai.operation.name="chat"`, `gen_ai.provider.name?`, `gen_ai.request.model?`, `gen_ai.response.model?`, `gen_ai.response.id?`, `gen_ai.response.finish_reasons?`, `loom.stop_reason?`, `loom.stop_reason.raw?`, `loom.error.message?`, `loom.chat.timestamp?`, `loom.chat.duration_ms?`, `gen_ai.usage.input_tokens` (= input+cacheRead+cacheWrite), `gen_ai.usage.output_tokens`, `gen_ai.usage.cache_read.input_tokens`, `gen_ai.usage.cache_write.input_tokens`, `gen_ai.usage.reasoning.output_tokens?`, `loom.usage.{input,cache_read,cache_write,cache_write_1h?,reasoning?,cost?}` | GenAI output message: `{"role":"assistant","parts":[{"type":"reasoning","content",thinkingSignature?,redacted?}\|{"type":"text","content",textSignature?}\|{"type":"tool_call","id","name","arguments",thoughtSignature?}],"finish_reason"?}` (`tee.go:326-414`) |
| `loom.tool.start` | `gen_ai.operation.name="execute_tool"`, `gen_ai.tool.name`, `gen_ai.tool.call.id` | `{"arguments": {...}}` (`tee.go:142-147`) |
| `loom.tool.end` | `gen_ai.tool.name`, `gen_ai.tool.call.id`, `loom.tool.error?`, `loom.tool.duration_ms?`, `loom.tool.structured_dropped?` | Pi's tool result as-is: `{"content":[{"type":"text","text"}...], "details"?, "structuredContent"?, ...}`; `structuredContent` dropped when it only copies the text (`tee.go:148-160`, `:192-228`) |
| `loom.retry.auto.start` | `loom.retry.auto.attempt`, `loom.retry.auto.max_attempts?`, `loom.retry.auto.delay_ms?`, `loom.error.message?` | — (`tee.go:161-167`) |
| `loom.retry.auto.end` | `loom.retry.auto.attempt?`, `loom.retry.auto.success?`, `loom.error.message?` | — (`tee.go:168-175`) |
| `loom.gateway.request` | `loom.gateway.duration_ms`, `loom.gateway.end` (completed/cut/refused/failed), `http.response.status_code?`, `loom.gateway.error?`, `loom.gateway.request_id?`, `gen_ai.response.id?`, `gen_ai.response.model?`, `gen_ai.usage.*?` | — (`internal/pirunner/gatewayrecords.go:20-53`, ends `internal/gateway/gateway.go:167-183`). **Not read by the UI** (no case in `runview/conversation.go:71-130`) |

Fixture note: the converted sample journals also carry `loom.attempt` on launch records, which no current
writer writes (no hit for `loom.attempt` in any `.go` file); readers ignore it.

### 2.4 Bodies and large content

- **Inline.** Every payload is inline in the record body; no content store, no hash references
  (ADR 0012 "Content is inline" and "Content by hash ... Rejected"; `.scratch/mvp/01-journal-otel-rewrite-plan.md:86`
  "No blobs in the MVP ... adding them is additive, because the GenAI `_ref` attribute names already exist").
- **Cap.** One line ≤ 16 MiB; the writer refuses a longer record, readers refuse a longer line
  (`internal/journal/read.go:10-12`, `:24-37`, `internal/journal/writer.go:373-377`). No truncation in the
  journal itself.
- **Nothing redacted**, signatures kept, no streaming deltas (ADR 0012 "Kept from ADR 0009" and
  "Conversation capture").
- **Truncation happens only in the viewer API**: `/api/runs/<id>` and SSE events cut `body` (and system
  `sections[].text`) to 4096 bytes at a rune boundary and set `cut: true`; the page fetches the whole event
  from `/item/<id>` on open (`internal/runview/runview.go:49-50`, `internal/runview/timeline.go:53-54`,
  `:90-102`, `:130-140`; `page.html:2875-2884`, `:2945`).

---

## 3. How the UI turns records into its model ("replay")

"Replay" in v0 means two things:

1. **The viewer's fold** (journal → tree + events), described below. This is what the UI runs.
2. **`pirunner.ReplayWire`**: feeds an old Pi `wire.log` (`>> <ms> <json>` / `<< <ms> <json>` lines) through
   the same `tee` to produce conversation records, used only by the one-off converter of the sample runs
   (`internal/pirunner/replay.go:11-49`; sole caller `test/sample-runs/convert/main.go:210`). It is a
   migration tool, not part of the UI.

### 3.1 Read

`journal.ReadFrom(file, offset)` returns `[]journal.Record{Seq, TimeNs, Event, SpanID, ParentSpanID, Attrs,
Body json.RawMessage}` — "the loose fields of the line, never OTLP" (`internal/journal/records.go:60-73`,
`:75-111`, `:113-121`). Attribute values come from `pcommon.Map.AsRaw()` (ints as int64)
(`internal/journal/otlp.go:229`).

### 3.2 Fold (`internal/runview/fold.go`, `internal/runview/conversation.go`)

`fold.take(record)` is applied once per record in journal order; it is incremental (the live tail feeds only
appended records) and an event once made never changes (`fold.go:17-43`, `:76-197`).

- `loom.step.start` → tree node `started/open/Start/StepKind/By/Control`; event `step-start` with
  `body` = pretty JSON of `input` (`fold.go:121-132`, `:291-304`).
- `loom.step.end` → node `finished/End/Answer/Status` (done, or stopped when status ≠ ok); event `step-end`
  with `usage` (own + summed `loom.retry` usage of that path) and `body` = pretty `output`; if
  `loom.gate.answer` set, an extra `gate-verdict` event (`j<seq>.verdict`) with reason, comments, exit code,
  and person-gate wait time (`fold.go:156-187`, `timeline.go:142-197`).
- `loom.retry` → only accumulates usage per path (`fold.go:133-141`).
- `loom.halt` → node `halted`; event `halt` with report text (`fold.go:142-155`).
- `loom.review.opened` → node `URL` only, no event (`fold.go:119-120`).
- `loom.launch.start` → a `Launch` row under the node, keyed by its **span id**; records model label
  `provider/model:effort` per path; event `launch-start` (`fold.go:88-100`, `:252-263`).
- `loom.launch.end` → looks up the launch by span id; sets end, `endClass`, status (ok→done,
  killed→killed, else stopped), usage; event `launch-end` (`fold.go:101-118`, `tree.go:336-344`).
- `loom.commit` / `loom.merge` → event `commit` whose body is **`git show --stat --patch`** of the sha,
  run in the run's `repos/repo` then each worktree (merge with `-m --first-parent`), cached
  (`fold.go:188-195`, `timeline.go:199-236`).
- Conversation records (`conversation.go:56-132`): the launch is found from span ids — chat/tool start use
  `loom.parent_span_id`, their closing record maps back through a span→launch table, the rest carry the
  launch span directly (`conversation.go:35-54`). Per launch a `convState` keeps the resolved system prompt
  (sections + tools), open tool calls by call id, and character counts per category (`conversation.go:19-33`).
  - `loom.prompt.user` → `prompt` event (label "nudge" when `loom.prompt.id = nudge`).
  - `loom.context.system` → patches sections/tools, emits a `system` event with `sections[]` and `tools[]`.
  - `loom.chat.message` → a `context` event (`j<seq>.ctx`) when `gen_ai.usage.input_tokens > 0`, with the
    launch's window and a character-proportional estimate of what filled the context
    (`conversation.go:156-166`, `parts.go:38-70`, `named.go`); then one `thought` / `message` event per
    `reasoning` / `text` part (`j<seq>.1`, `.2`, ...); the first carries `usage`, `stop`, `model`,
    `call_at`, `call_ms` (`conversation.go:141-192`). `tool_call` parts make no event (the tool start does).
  - `loom.tool.start` → `tool-call` event (summary from `command`/`path`/`pattern` arg) (`conversation.go:96-104`, `toolfmt.go`).
  - `loom.tool.end` → `tool-result` event: text of `content[]`, `error`, `exit_code` from
    `structuredContent.exit_code`, `duration_ms`, and `pair` = the tool-call event id with the same call id
    (`conversation.go:194-228`).
  - `loom.retry.auto.*` → `auto-retry` events (`conversation.go:107-129`).
  - `loom.context.user`, `loom.chat.start`, `loom.gateway.request` → no event.
- Event ids are `j<seq>` with `.<suffix>` for extra events from one record (`fold.go:67-74`).

### 3.3 Derive (`fold.timeline(live)`, `fold.go:206-250`)

On a clone of the tree: person-gate flag; a step still open on a non-live run becomes `killed` at the last
record's time; a launch with no end becomes `halted` (first halt of its step after it), `running` (live) or
`killed`; `wire` = launch folder has a `wire.log`; `settle()` gives loops/rounds/unstarted parents their span
and status from children and marks overlapping siblings `parallel` (`tree.go:127-190`); `markNestedFlows` and
`markNotRun` use the **step list in `run.json`** to label nested flows and add greyed `skipped` nodes for steps
that never ran (`tree.go:195-292`). Models per path go into the run summary.

### 3.4 Go types sent to the browser

- `Doc{run: Summary, tree: *Node, flow?: *FlowStep, events: []*Event}` (`runview.go:52-73`).
- `Summary{id, flow, status, live, start, duration_ms, models?}` (`runview.go:52-63`); status and duration come
  from `runs.Read` (`runs/runs.go:80-118`).
- `Node{path, name, kind (step|loop|round), status, answer?, url?, gate?, stepKind?, by?, control?, start, end?,
  parallel?, greyed?, launches?, children?}` (`tree.go:15-49`); `Status` ∈ running/done/stopped/killed/halted
  (+ "skipped" for greyed) (`tree.go:320-333`).
- `Launch{key (span id), launch, start, end?, status, endClass?, provider?, model?, effort?, window?, folder?,
  seq, wire?, usage?}` (`tree.go:53-77`).
- `Event{id, at (ms), path, kind, launch?, summary, body?, cut?, tool?, error?, exit_code?, wait_ms?, usage?,
  context?, pair?, duration_ms?, stop?, model?, call_at?, call_ms?, sections?, tools?}` (`timeline.go:55-88`);
  `ContextUse{used, window, model, parts?, named?}` (`timeline.go:40-48`); `Usage` = `agent.Usage`
  `{input, output, cacheRead, cacheWrite}` (as read by the page, `page.html:802-810`, `:2923-2924`).
- `FlowStep{path, name, kind, control?, unit?, by?, description?, answers?, pass?, run?, maxLoops?, need?,
  cases?, children?}` built from `run.json` steps + the tree (`flow.go:5-72`, `tree.go:209-227`).

### 3.5 Transport

One JSON blob on load, then SSE for live runs. The server keeps one fold per followed run, stats the journal
every 100 ms, reads only appended bytes from the saved offset, refolds from 0 if the file shrank or was
replaced, and sends only events not yet sent (sha256 of each sent event) plus the whole tree when its JSON
changed (`follow.go:13-89`, `stream.go:14-136`). The client merges events by id and re-sorts by `at`
(`page.html:3243-3250`). On `end` it reloads the whole doc (`page.html:3292-3301`).

---

## 4. Where OpenTelemetry is used

- **The journal itself is OTLP log records on a local file** (OTLP/JSON `LogsData` per line), not an exporter
  pipeline (ADR 0012; `internal/journal/journal.go:1-5`). Chosen as "design B" so a standard tool can read each
  line and an exporter has nothing to translate (`.scratch/mvp/01-journal-otel-rewrite-plan.md:11`, `:22`, `:72`).
- **`metrics.json`**: OTLP/JSON metrics (three histograms of journal lock wait, write and fsync duration,
  scope `loom.journal`) written on close (`internal/journal/metrics.go:1-30`; ADR 0012 last paragraph).
- **No OTLP export, no Langfuse.** `loom export otlp` (spans derived from the journal, GenAI names, Langfuse as
  the documented viewer) is plan 04, **parked** 2026-11-15 (`.scratch/mvp/04-otel-export-plan.md:1-5`, `:11-18`,
  `:36-42`). No exporter code: no `otlp*`/`langfuse` import in `internal/` or `cmd/`. Research found the raw
  journal opens in no trace viewer (Langfuse, Phoenix, Jaeger need spans) (`04-otel-export-plan.md:22`).
- **Libraries** (`go.mod:8`, `:29`): only `go.opentelemetry.io/collector/pdata v1.71.0` (`plog`, `pmetric`,
  `pcommon`) and its indirect `featuregate`. No OTel SDK, no `otlptrace`, no gRPC (avoided on purpose,
  `04-otel-export-plan.md:26`).
- **Semantic conventions**: GenAI names where one exists, `loom.*` otherwise
  (`.scratch/mvp/02-conversation-capture-plan.md:11`, `:62`), pinned to `semantic-conventions-genai` commit
  `e6658f14c9d9ea0760825f029cb82e7673f48fab` (`02-conversation-capture-plan.md:62`). Used: `gen_ai.operation.name`
  (`invoke_agent`, `chat`, `execute_tool`), `gen_ai.provider.name`, `gen_ai.request.model`,
  `gen_ai.response.model`, `gen_ai.response.id`, `gen_ai.response.finish_reasons`, `gen_ai.tool.name`,
  `gen_ai.tool.call.id`, `gen_ai.usage.input_tokens`, `gen_ai.usage.output_tokens`,
  `gen_ai.usage.cache_read.input_tokens`, `gen_ai.usage.cache_write.input_tokens`,
  `gen_ai.usage.reasoning.output_tokens` (`internal/journal/otlp.go:122-124`, `internal/journal/launch.go:42-44`,
  `internal/pirunner/tee.go:143-151`, `:327-363`). Message bodies follow the GenAI message/parts JSON shape
  (`02-conversation-capture-plan.md:57`). Other general conventions: `service.name`, `url.full`,
  `http.response.status_code`. Event names themselves are `loom.*`, not `gen_ai.*` events.

---

## 5. Size and dependencies of the UI

| Part | Size |
|---|---|
| `internal/runview` Go, non-test | 2274 lines in 12 files (largest: `conversation.go` 342, `tree.go` 344, `fold.go` 304, `runview.go` 270, `timeline.go` 236) |
| `internal/runview` Go tests | 6120 lines in 33 files (`page_test.go` 1705) |
| `page.html` | 3347 lines: CSS 7-364, markup 366-428, JS 429-3345 (~2900 lines of JS) |
| `front.html` | 214 lines: CSS 7-46, JS 64-212 |
| Supporting Go it calls | `internal/journal` 1816 non-test lines; `internal/runs`; `internal/runfolder` |

- Vanilla JS, a tiny `h()` element builder and `morph()` DOM patcher written in-page (`page.html:1489-1540`).
  No framework, no CDN, no `<script src>`, no external CSS or fonts. Both pages are embedded in the binary
  with `go:embed` (`runview.go:43-47`).
- Page tests run the page's JS functions from Go tests (`page_test.go`); one fixture run in
  `internal/runview/testdata/run-mwghneb66hugg/` (7-line journal + `run.json` + `result.json`); other tests build
  journals through `internal/journal/journaltest` (the real Writer) and read the converted sample runs in
  `test/sample-runs/runs/` (`internal/runview/converted_samples_test.go:17-21`).
- Browser state persisted in `localStorage` (view settings, tree width, lane height:
  `page.html:1421`, `:1650`, `:2844`, `:2852`) and the URL fragment (step, time, tab: `page.html:463-495`).

---

## 6. v0-specific versus generic

**v0-specific (would need replacing or adapting):**

- **Pi runner shapes inside bodies.** `loom.context.system` body is Pi's system-message format
  (`sections` object, `toolsAdded`/`toolsRemoved` patches) (`tee.go:265-275`; `runview/conversation.go:230-288`);
  `loom.tool.end` body is Pi's tool-result object (`content[]`, `structuredContent.exit_code`, `details`)
  (`tee.go:148-160`; `runview/conversation.go:194-228`, `toolfmt.go`); `loom.stop_reason` values are Pi's
  (`toolUse`, `aborted`; `tee.go:315-324`); signature fields keep Pi's names (`tee.go:382-414`).
- **`wire.log`** route and launch link: Pi RPC log in `pi/<path>/launches/NN/` (`runview.go:191-233`,
  `runfolder.go:145-199`).
- **Run folder layout**: `run.json` step list (a stopgap, TD-0011, `tree.go:209-235`) for the Flow tab and
  greyed steps; `run-inputs.json` for flow/task; `result.json` for final status; `lock` flock for liveness;
  `repos/repo` + `worktrees/*` for `git show` diffs (`timeline.go:217-236`).
- **v0 flow model in the UI**: step kinds unit/block/gate(/flow), gate `by` person/program/classifier, control
  primitives serial/parallel/loop/branch/race/quorum, loop rounds encoded as a round number after each loop step in the path, gate answers /
  pass / `maxLoops` / `need` / `cases` (`journal.go:95-114`; `page.html:1685-1698`, `:2297-2420`). The CUE
  compiler only reaches the UI through `run.json`.
- **Gates and person review**: `loom.gate.answer`, `output.verdict` shape with `detail.exitCode` from program
  gates, `loom.review.opened` (Plannotator URL), "waiting for you" chips (`timeline.go:142-197`).
- **Unit branches and merges** (ADR 0013): `loom.commit` / `loom.merge`.
- **bwrap jail / gateway**: no UI dependency. The jail is invisible to the viewer; `loom.gateway.request`
  is written but not shown.

**Generic (portable to another engine that writes the same records):**

- The OTLP/JSON log-record line format, trace id / span id / `loom.parent_span_id` linkage, `loom.seq` order,
  inline bodies, 16 MiB cap, torn-line tolerant incremental reader (`internal/journal/read.go`, `records.go`).
- Launch → chat → tool structure with GenAI attribute names, GenAI output-message parts (`reasoning`, `text`,
  `tool_call`), tool call/result pairing by `gen_ai.tool.call.id`, per-turn usage and context-window bars.
- The fold/derive/SSE-tail architecture (`fold.go`, `follow.go`, `stream.go`) and the page's views
  (scrubber, lanes, tree, feed, panes, context) as long as the server emits the same `Doc`/`Event`/`Node` JSON.
- Usage roll-ups (`loom.usage.*` on step end, retry, launch end).

---

## 7. Examples, one per record kind

Every journal line has the same envelope. Full line, copied from
`internal/runview/testdata/run-mwghneb66hugg/journal.jsonl` line 1 (`loom.run.start`):

```json
{"resourceLogs":[{"resource":{"attributes":[{"key":"service.name","value":{"stringValue":"loom"}},{"key":"loom.run.id","value":{"stringValue":"run-mwghneb66hugg"}},{"key":"loom.journal.version","value":{"intValue":"5"}}]},"scopeLogs":[{"scope":{"name":"loom.journal"},"logRecords":[{"timeUnixNano":"1794665749367000000","attributes":[{"key":"loom.seq","value":{"intValue":"1"}},{"key":"loom.base","value":{"stringValue":"0815a0f892f270241d001ed9114daf0893b510f6"}}],"traceId":"df56fcd0c305c3086415101affa261b6","spanId":"52caa0a011fc7dab","eventName":"loom.run.start"}]}]}]}
```

Below, only the inner `logRecords[0]` object is shown (the resource and scope are identical on every line).
Long `body` strings are cut and marked `…[cut here]`; everything else is verbatim.

Fixtures used: **R** = `internal/runview/testdata/run-mwghneb66hugg/journal.jsonl`;
**S** = `test/sample-runs/runs/run-mw7lg1vf8dhnq/journal.jsonl` (converted real sample, read by
`internal/runview/converted_samples_test.go:19`); **E** = `examples/runs/run-mwaqrztt2wosv/journal.jsonl`
(example run, tested by `internal/cli/example_runs_test.go`).

`loom.step.start` (R line 3, a gate):
```json
{"timeUnixNano":"1794665749376000000","attributes":[{"key":"loom.seq","value":{"intValue":"3"}},{"key":"loom.parent_span_id","value":{"stringValue":"fc610890e1255586"}},{"key":"loom.step.path","value":{"stringValue":"build_from_plan/size"}},{"key":"loom.step.kind","value":{"stringValue":"gate"}},{"key":"loom.gate.by","value":{"stringValue":"classifier"}}],"traceId":"df56fcd0c305c3086415101affa261b6","spanId":"879da5f009f1f93b","eventName":"loom.step.start"}
```

`loom.step.end` (S line 38, a program gate's verdict in `output`):
```json
{"timeUnixNano":"1794128427265000000","body":{"stringValue":"{\"output\":{\"verdict\":{\"answer\":\"approved\",\"reason\":\"task: [test] go test ./...\\nok  \\tfixture/cart\\t(cached)\\n\",\"comments\":[],\"detail\":{\"exitCode\":0}}}}"},"attributes":[{"key":"loom.seq","value":{"intValue":"38"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/tests"}},{"key":"loom.outcome.status","value":{"stringValue":"ok"}},{"key":"loom.outcome.end","value":{"stringValue":"ok"}},{"key":"loom.gate.answer","value":{"stringValue":"approved"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"485e0e5b1a7b8bb8","eventName":"loom.step.end"}
```

`loom.review.opened` (E line 53):
```json
{"timeUnixNano":"1794318344155000000","attributes":[{"key":"loom.seq","value":{"intValue":"53"}},{"key":"loom.step.path","value":{"stringValue":"build_from_plan/spec-ok@1/review"}},{"key":"url.full","value":{"stringValue":"http://localhost:33041"}}],"traceId":"e136a4bd1822f120759a594b26d851e7","spanId":"c8331efb47ec9d37","eventName":"loom.review.opened"}
```

`loom.halt` (E line 230):
```json
{"timeUnixNano":"1794318459621000000","body":{"stringValue":"{\"report\":{\"by\":\"agent\",\"text\":\"Code part is done and `sh test.sh` passes. The docs repo (worktrees/docs, with greet.md, lint.sh and style/rules.md) does not exist, so I can't write the docs page or run lint.\\nTried:\\n- Implemented greet.sh and added the README examples; sh test.sh passes\\n- Searche …[cut here]"},"attributes":[{"key":"loom.seq","value":{"intValue":"230"}},{"key":"loom.step.path","value":{"stringValue":"build_from_plan/approve@1/produce/build@1/build"}}],"traceId":"e136a4bd1822f120759a594b26d851e7","spanId":"22e0b113ab6ed2aa","eventName":"loom.halt"}
```

`loom.launch.start` (E line 90):
```json
{"timeUnixNano":"1794318416760000000","attributes":[{"key":"loom.seq","value":{"intValue":"90"}},{"key":"loom.parent_span_id","value":{"stringValue":"d11409600537dc98"}},{"key":"loom.step.path","value":{"stringValue":"build_from_plan/prepare/tests"}},{"key":"loom.launch","value":{"intValue":"1"}},{"key":"loom.attempt","value":{"intValue":"0"}},{"key":"gen_ai.operation.name","value":{"stringValue":"invoke_agent"}},{"key":"gen_ai.provider.name","value":{"stringValue":"anthropic"}},{"key":"gen_ai.request.model","value":{"stringValue":"claude-sonnet-5-5"}},{"key":"loom.endpoint","value":{"stringValue":"http://localhost:3000"}},{"key":"loom.model.context_window","value":{"intValue":"1000000"}},{"key":"loom.launch.folder","value":{"stringValue":"pi/build_from_plan/prepare/tests@1/launches/01"}},{"key":"loom.session.file","value":{"stringValue":"/sample/runs/run-mwaqrztt2wosv/pi/build_from_plan/prepare/tests@1/sessions/--sample-runs-run-mwaqrztt2wosv-worktrees-code--/2026-11-10T13-46-56-595Z_01a1c5b6-3ad2-7426-b45d-b951c6c1028e.jsonl"}}],"traceId":"e136a4bd1822f120759a594b26d851e7","spanId":"f460dd42107a4aa8","eventName":"loom.launch.start"}
```

`loom.launch.end` (S line 59):
```json
{"timeUnixNano":"1794128455570000000","attributes":[{"key":"loom.seq","value":{"intValue":"59"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/review/merge"}},{"key":"loom.launch","value":{"intValue":"1"}},{"key":"loom.attempt","value":{"intValue":"0"}},{"key":"loom.end.class","value":{"stringValue":"ok"}},{"key":"loom.usage.input","value":{"intValue":"4"}},{"key":"loom.usage.output","value":{"intValue":"253"}},{"key":"loom.usage.cache_write","value":{"intValue":"2367"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"59e6ea1767111145","eventName":"loom.launch.end"}
```

`loom.prompt.user` (S line 12; span = the launch's):
```json
{"timeUnixNano":"1794128386563000000","body":{"stringValue":"{\"message\":\"Carry out the plan. If a verdict is given, fix what it names.\\n\\nYour inputs (also in /sample/runs/run-mw7lg1vf8dhnq/units/fix_reviewed/work/build@1/inputs.json), as JSON. A value that holds a path points at a file you can read; the path is relative to /sample/runs/run-mw7lg1vf8dhnq:\\n{\\ …[cut here]"},"attributes":[{"key":"loom.seq","value":{"intValue":"12"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/build"}},{"key":"loom.prompt.id","value":{"stringValue":"prompt"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"f98ebd2f57e2035c","eventName":"loom.prompt.user"}
```

`loom.context.system` (S line 54):
```json
{"timeUnixNano":"1794128452618000000","body":{"stringValue":"{\"content\":\"\",\"sections\":{\"preamble\":\"You are a coding assistant running inside pi, a coding agent harness. Help users inspect files, run commands, and modify code.\",\"tools\":\"<tools>\\n- read: Read file contents\\n\\nAdditional tools may be available.\\n</tools>\",\"rules\":\"<rules>\\n- Use read to examine  …[cut here]"},"attributes":[{"key":"loom.seq","value":{"intValue":"54"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/review/merge"}},{"key":"loom.message.timestamp","value":{"intValue":"1794128452617"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"59e6ea1767111145","eventName":"loom.context.system"}
```

`loom.context.user` (S line 14):
```json
{"timeUnixNano":"1794128386568000000","body":{"stringValue":"{\"parts\":[{\"content\":\"Carry out the plan. If a verdict is given, fix what it names.\\n\\nYour inputs (also in /sample/runs/run-mw7lg1vf8dhnq/units/fix_reviewed/work/build@1/inputs.json), as JSON. A value that holds a path points at a file you can read; the path is relative to /sample/runs/run-mw7lg1vf …[cut here]"},"attributes":[{"key":"loom.seq","value":{"intValue":"14"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/build"}},{"key":"loom.message.timestamp","value":{"intValue":"1794128386565"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"f98ebd2f57e2035c","eventName":"loom.context.user"}
```

`loom.chat.start` (S line 13; parent = launch span `f98ebd2f57e2035c`):
```json
{"timeUnixNano":"1794128386567000000","attributes":[{"key":"loom.seq","value":{"intValue":"13"}},{"key":"loom.parent_span_id","value":{"stringValue":"f98ebd2f57e2035c"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/build"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"d5e99341ef566125","eventName":"loom.chat.start"}
```

`loom.chat.message` (S line 28):
```json
{"timeUnixNano":"1794128419447000000","body":{"stringValue":"{\"finish_reason\":\"tool_call\",\"parts\":[{\"arguments\":{\"command\":\"cd /sample/runs/run-mw7lg1vf8dhnq && grep -o '\\\"schema[^,]*' pi/fix_reviewed/work/build@1/wire.log | head -5; echo ===; head -c 3000 pi/fix_reviewed/work/build@1/wire.log\"},\"id\":\"toolu_01KEw1LuJaSVjJgccwd42oPz\",\"name\":\"bash\",\"type\":\"tool …[cut here]"},"attributes":[{"key":"loom.seq","value":{"intValue":"28"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/build"}},{"key":"gen_ai.operation.name","value":{"stringValue":"chat"}},{"key":"gen_ai.provider.name","value":{"stringValue":"anthropic"}},{"key":"gen_ai.request.model","value":{"stringValue":"claude-opus-5"}},{"key":"gen_ai.response.finish_reasons","value":{"arrayValue":{"values":[{"stringValue":"tool_call"}]}}},{"key":"gen_ai.response.id","value":{"stringValue":"msg_011CgqBpYKAym5VWmGmHrAcF"}},{"key":"gen_ai.usage.cache_read.input_tokens","value":{"intValue":"5741"}},{"key":"gen_ai.usage.cache_write.input_tokens","value":{"intValue":"127"}},{"key":"gen_ai.usage.input_tokens","value":{"intValue":"5870"}},{"key":"gen_ai.usage.output_tokens","value":{"intValue":"159"}},{"key":"gen_ai.usage.reasoning.output_tokens","value":{"intValue":"0"}},{"key":"loom.chat.duration_ms","value":{"intValue":"2266"}},{"key":"loom.chat.timestamp","value":{"intValue":"1794128417181"}},{"key":"loom.stop_reason","value":{"stringValue":"toolUse"}},{"key":"loom.stop_reason.raw","value":{"stringValue":"tool_use"}},{"key":"loom.usage.cache_read","value":{"intValue":"5741"}},{"key":"loom.usage.cache_write","value":{"intValue":"127"}},{"key":"loom.usage.cache_write_1h","value":{"intValue":"0"}},{"key":"loom.usage.cost","value":{"intValue":"0"}},{"key":"loom.usage.input","value":{"intValue":"2"}},{"key":"loom.usage.reasoning","value":{"intValue":"0"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"21bf5229c5f82009","eventName":"loom.chat.message"}
```

`loom.tool.start` (S line 16):
```json
{"timeUnixNano":"1794128389646000000","body":{"stringValue":"{\"arguments\":{\"path\":\"/sample/runs/run-mw7lg1vf8dhnq/units/fix_reviewed/plan@1/out/plan\"}}"},"attributes":[{"key":"loom.seq","value":{"intValue":"16"}},{"key":"loom.parent_span_id","value":{"stringValue":"f98ebd2f57e2035c"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/build"}},{"key":"gen_ai.operation.name","value":{"stringValue":"execute_tool"}},{"key":"gen_ai.tool.call.id","value":{"stringValue":"toolu_01Et1mSwnhbREj19AMH4prHK"}},{"key":"gen_ai.tool.name","value":{"stringValue":"read"}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"2334a7c2614d203d","eventName":"loom.tool.start"}
```

`loom.tool.end` (S line 34):
```json
{"timeUnixNano":"1794128426866000000","body":{"stringValue":"{\"content\":[{\"type\":\"text\",\"text\":\"accepted\"}],\"details\":{\"accepted\":true},\"terminate\":true}"},"attributes":[{"key":"loom.seq","value":{"intValue":"34"}},{"key":"loom.step.path","value":{"stringValue":"fix_reviewed/work@1/build"}},{"key":"gen_ai.tool.call.id","value":{"stringValue":"toolu_01Ji31zd2QytCqbQdtS7upDi"}},{"key":"gen_ai.tool.name","value":{"stringValue":"submit"}},{"key":"loom.tool.duration_ms","value":{"intValue":"269"}},{"key":"loom.tool.error","value":{"boolValue":false}}],"traceId":"a097aee61c2654b03a693f6c597349be","spanId":"a1f146403f9d2a89","eventName":"loom.tool.end"}
```

**Kinds with no fixture line.** No checked-in journal holds `loom.retry`, `loom.commit`, `loom.merge`,
`loom.retry.auto.start`, `loom.retry.auto.end` or `loom.gateway.request`; tests build them through the
Writer at run time. The lines below were printed by running the real Writer (through
`internal/journal/journaltest`, in a throwaway test added with `go test -overlay`, the repo untouched) with
the inputs of these tests: commit/merge from `internal/journal/commit_records_test.go:16-21`, retry from
`internal/journal/journal_test.go:57-58`, auto retry from `internal/journal/conversation_test.go:46-47`;
gateway attributes as built by `internal/pirunner/gatewayrecords.go:21-45` with the upstream values of
`internal/pirunner/gatewayrecord_test.go:18-34` (11 in, 7 out, `req_up`, `msg_up`). Run id `run-x`, step `app/work`.

```json
{"timeUnixNano":"1800000001500000000","attributes":[{"key":"loom.seq","value":{"intValue":"6"}},{"key":"loom.step.path","value":{"stringValue":"app/work"}},{"key":"loom.launch","value":{"intValue":"1"}},{"key":"loom.outcome.status","value":{"stringValue":"stop"}},{"key":"loom.outcome.end","value":{"stringValue":"contract-failure"}},{"key":"loom.outcome.reason","value":{"stringValue":"r"}},{"key":"loom.usage.input","value":{"intValue":"5"}}],"traceId":"c14df1e43363da6d500865436a9fb723","spanId":"579ca400f2faab5a","eventName":"loom.retry"}
{"timeUnixNano":"1800000002000000000","body":{"stringValue":"{\"paths\":[\"a.txt\",\"d/b.txt\"]}"},"attributes":[{"key":"loom.seq","value":{"intValue":"7"}},{"key":"loom.step.path","value":{"stringValue":"app/work"}},{"key":"loom.launch","value":{"intValue":"2"}},{"key":"loom.branch","value":{"stringValue":"loom/app/work/launch-2"}},{"key":"loom.commit","value":{"stringValue":"c1"}},{"key":"loom.commit.title","value":{"stringValue":"Add a"}}],"traceId":"c14df1e43363da6d500865436a9fb723","spanId":"579ca400f2faab5a","eventName":"loom.commit"}
{"timeUnixNano":"1800000003000000000","body":{"stringValue":"{\"parents\":[\"h0\",\"c1\"]}"},"attributes":[{"key":"loom.seq","value":{"intValue":"8"}},{"key":"loom.step.path","value":{"stringValue":"app/work"}},{"key":"loom.launch","value":{"intValue":"2"}},{"key":"loom.branch","value":{"stringValue":"loom/app/work/launch-2"}},{"key":"loom.commit","value":{"stringValue":"m1"}}],"traceId":"c14df1e43363da6d500865436a9fb723","spanId":"579ca400f2faab5a","eventName":"loom.merge"}
{"timeUnixNano":"1800000001100000000","attributes":[{"key":"loom.seq","value":{"intValue":"3"}},{"key":"loom.step.path","value":{"stringValue":"app/work"}},{"key":"loom.retry.auto.attempt","value":{"intValue":"1"}}],"traceId":"c14df1e43363da6d500865436a9fb723","spanId":"579ca400f2faab5a","eventName":"loom.retry.auto.start"}
{"timeUnixNano":"1800000001200000000","attributes":[{"key":"loom.seq","value":{"intValue":"4"}},{"key":"loom.step.path","value":{"stringValue":"app/work"}},{"key":"loom.retry.auto.success","value":{"boolValue":true}}],"traceId":"c14df1e43363da6d500865436a9fb723","spanId":"579ca400f2faab5a","eventName":"loom.retry.auto.end"}
{"timeUnixNano":"1800000001300000000","attributes":[{"key":"loom.seq","value":{"intValue":"5"}},{"key":"loom.step.path","value":{"stringValue":"app/work"}},{"key":"gen_ai.response.id","value":{"stringValue":"msg_up"}},{"key":"gen_ai.response.model","value":{"stringValue":"claude-sonnet-5-5"}},{"key":"gen_ai.usage.input_tokens","value":{"intValue":"11"}},{"key":"gen_ai.usage.output_tokens","value":{"intValue":"7"}},{"key":"http.response.status_code","value":{"intValue":"200"}},{"key":"loom.gateway.duration_ms","value":{"intValue":"40"}},{"key":"loom.gateway.end","value":{"stringValue":"completed"}},{"key":"loom.gateway.request_id","value":{"stringValue":"req_up"}}],"traceId":"c14df1e43363da6d500865436a9fb723","spanId":"579ca400f2faab5a","eventName":"loom.gateway.request"}
```

(In this generated journal no launch was started, so the records fall back to the step span `579ca400…`; in a
real run conversation, gateway and commit records carry the launch span, `internal/journal/writer.go:325-330`.)

---

## 8. Points worth carrying into the comparison

- The UI never treats the journal as spans; it rebuilds the tree from `loom.step.path` strings and uses span
  ids only to key launches and to attach chat/tool records to a launch (`tree.go:90-106`,
  `runview/conversation.go:35-54`). A newer engine with real OTel spans could feed the same `Doc` if a fold
  maps its records to `step-start/step-end/launch-*/...` events.
- The browser contract (`Doc`, `Event`, `Node`, `Launch`, `FlowStep`, SSE `event`/`tree`/`end`) is small and
  independent of OTLP. Migrating the page means re-implementing `fold.take` for the new record format; the
  ~2900 lines of JS need no change if the JSON stays.
- Four sources outside the journal feed the UI today: `run.json` step list (Flow tab, greyed steps),
  `run-inputs.json`/`result.json` (header/front page), git (diffs) and the `lock` (liveness).
- `loom.context.user` and `loom.gateway.request` are written but unused by the UI; `loom.chat.start` is used
  only to link spans.
