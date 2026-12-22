# What loom-engine records about a run today

Read at loom-engine commit `11ead67399f8c8996adf834be3b0b1a6d2554cac` (2026-12-21, "chore(openspec): point the generate rule at docs/reference.md"). Read-only: no run, no `loom` command, no database opened. Paths are relative to the loom-engine repo root. Nothing under `eval/` or `.loom/` was read.

## Summary

- One SQLite file (`$LOOM_HOME/loom.db`, default `.loom/loom.db`) with four tables: `runs`, `journal`, `feedback`, `revisions`. Plus a content-addressed folder `$LOOM_HOME/artifacts/<sha256>`.
- The `journal` is an append-only event log, one row per event, with a global `seq` (total order), an RFC 3339 nano UTC `time`, an event name (`loom.*`), the step id, JSON `attrs` and JSON `body`. Six event names exist. It is OTLP-log-shaped by design, but nothing exports it.
- The record is **per launch of a step**: a start record (the input bundle) and an end record (outcome, output, conversations, tool-call counts, artifact refs). The model conversation is stored inline in the end record, whole, as Dagger's message list.
- **Gaps for a replay UI:** no per-model-call or per-tool-call timestamps or durations, no per-call request id or stop reason, tool definitions are recorded by name only, no cost, no Dagger stdout/stderr on success, no conversation at all for a launch that crashed or timed out, and no parent/child run links. The kernel's model proxy sees every model request and reply but stores nothing.
- **No OTel** in Go, Python or go.mod. The kernel sets no `OTEL_*` variable and reads no Dagger trace. Dagger runs with `--silent`.
- **Read surfaces** are CLI text only (`loom status`, `loom feedback list`, `loom artifact list|show`) plus the Plannotator page, which shows one artifact for annotation and never the journal. Written rules: "Loom has no UI" (`AGENTS.md:35`) and "Loom has no UI code" (ADR 0010).

## 1. Storage

### Layout

| Path | What | Source |
|---|---|---|
| `$LOOM_HOME` | default `.loom` in the working directory | `cmd/loom/main.go:104`, usage text `cmd/loom/main.go:77`, `docs/reference.md:23` |
| `$LOOM_HOME/loom.db` | the SQLite store (WAL mode, `synchronous(FULL)`, `busy_timeout(5000)`, one connection, immediate tx lock) | `cmd/loom/main.go:108`, `internal/kernel/sqlite.go:100-126` |
| `$LOOM_HOME/artifacts/<sha256 hex>` | one file per content, read-only (0444), never overwritten (written via temp file + hard link) | `internal/kernel/artifacts.go:12-14, 32-70`, `internal/kernel/sqlite.go:125` |
| temp `loom-launch-*/bundle.json` | the bundle handed to `dagger api call`, deleted after the launch | `internal/kernel/dagger.go:77-85` |
| temp `loom-launch-*/snapshot/` | snapshot folder for a step that reads a snapshot, deleted after the launch | `internal/kernel/loop.go` (`snapshotFolder`), `internal/kernel/snapshot.go:282-336` |

Driver: `modernc.org/sqlite` (pure Go), ADR 0006 point 6; `go.mod` requires only `cuelang.org/go` and `modernc.org/sqlite`.

### Schema (full, `internal/kernel/sqlite.go:19-74`)

```sql
CREATE TABLE IF NOT EXISTS runs (
  id TEXT PRIMARY KEY, workflow TEXT NOT NULL, module TEXT NOT NULL, module_digest TEXT NOT NULL,
  topology TEXT NOT NULL, input TEXT NOT NULL, state TEXT NOT NULL, status TEXT NOT NULL,
  visits TEXT NOT NULL, launches INTEGER NOT NULL, created TEXT NOT NULL, updated TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS journal (
  seq INTEGER PRIMARY KEY, run_id TEXT NOT NULL, time TEXT NOT NULL, event TEXT NOT NULL,
  step TEXT NOT NULL, attrs TEXT NOT NULL, body TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS journal_run ON journal (run_id, seq);
CREATE TABLE IF NOT EXISTS feedback (
  seq INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, time TEXT NOT NULL, run TEXT NOT NULL,
  step TEXT NOT NULL, artifact_digest TEXT NOT NULL, selector TEXT NOT NULL, kind TEXT NOT NULL,
  scope TEXT NOT NULL, value TEXT NOT NULL, reason TEXT NOT NULL, repeats TEXT NOT NULL,
  author TEXT NOT NULL, failed TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS feedback_run ON feedback (run, seq);
CREATE TABLE IF NOT EXISTS revisions (
  seq INTEGER PRIMARY KEY, artifact TEXT NOT NULL, number INTEGER NOT NULL, digest TEXT NOT NULL,
  media_type TEXT NOT NULL, maker TEXT NOT NULL, run TEXT NOT NULL, step TEXT NOT NULL,
  why TEXT NOT NULL, time TEXT NOT NULL, UNIQUE (artifact, number));
```

A migration adds `feedback.failed` to old stores (`internal/kernel/sqlite.go:128-137`).

### Column meanings

**`runs`**: where a run is now; mutable (ADR 0006, `internal/kernel/store.go:28-58`).

| Column | Meaning |
|---|---|
| `id` | `r-` + 6 hex chars, random (`internal/kernel/store.go:70-74`) |
| `workflow` | the topology's name |
| `module` | absolute path of the workflow folder |
| `module_digest` | SHA-256 over the folder's files (`internal/kernel/dagger.go:226-265`) |
| `topology` | JSON copy of the workflow's topology, taken at start |
| `input` | JSON `{"question": ..., "prompt"?: ...}` (`cmd/loom/main.go:249-256`) |
| `state` | current step id |
| `status` | `ready`, `running`, `waiting`, `delivered`, `abandoned` (`internal/kernel/next.go:24-31`) |
| `visits` | JSON map step id -> times entered |
| `launches` | launches of the current step, 0..2 (`MaxLaunches = 2`, `internal/kernel/store.go:22`) |
| `created`, `updated` | RFC 3339 nano UTC (`internal/kernel/sqlite.go:142-144`) |

**`journal`**: what happened; append-only, only the kernel writes it (principle 4, `docs/principles.md:14-15`). One INSERT site: `record()` at `internal/kernel/sqlite.go:159-171`.

| Column | Meaning |
|---|---|
| `seq` | global autoincrement over all runs; the total order (ADR 0006 point 2) |
| `run_id` | the run |
| `time` | transaction time, RFC 3339 nano UTC; one value for all rows in one transaction (`internal/kernel/sqlite.go:146-156`) |
| `event` | one of six names, `internal/kernel/store.go:11-18` |
| `step` | step id the event belongs to (for run start: the entry step; for run end: the final state) |
| `attrs` | small JSON fields |
| `body` | JSON payload (bundle, output, conversations...) |

ADR 0006 point 5: trace and span ids are not stored; "an exporter can compute them from the run id and the sequence number".

**`feedback`**: append-only records of what a person (or model) said about an artifact part or a gate (ADR 0008). INSERT at `internal/kernel/feedbackstore.go:84-87`.

| Column | Meaning |
|---|---|
| `seq`, `id` | `id` is `f-<seq>` (`internal/kernel/feedbackstore.go:82-83`) |
| `time` | insert time |
| `run`, `step` | where it came from |
| `artifact_digest` | the artifact's digest, empty for a record on a gate |
| `selector` | JSON `{quote, prefix, suffix}` or `{item, field}` (`internal/kernel/feedback.go`, `Selector`) |
| `kind` | `comment`, `rating`, `correction`, `accept`, `answer` |
| `scope`, `value`, `reason` | declared scope, JSON value, free text |
| `repeats` | id of an earlier record that said the same (a link between records) |
| `author` | JSON `{kind: person|model, role?, model?, run?}` |
| `failed` | kernel's mark when a page comment's quote was not found |

**`revisions`**: the list of revisions of each named artifact (ADR 0011). INSERT at `internal/kernel/sqlite.go:519-521` (by a step) and `internal/kernel/sqlite.go:570-572` (by a person in an editor). Columns: `artifact` (name; a run's own artifact is `<run>/<name>`, a project artifact has a plain name), `number` (1.. with no gap), `digest`, `media_type`, `maker` (`run` or `person`), `run`, `step` (empty for a person), `why`, `time`.

## 2. What one run records, in order

All writes and their transactions are in `internal/kernel/sqlite.go`. Every state change and its journal record share one transaction (principle 4).

| # | When | Event / row | attrs | body | Source |
|---|---|---|---|---|---|
| 1 | `loom start` | INSERT `runs` + `loom.run.start` | `workflow`, `module`, `module_digest`, `snapshot?` (`{workflow, digest}`) | `input`, `topology`, `slots?` (slot -> `{artifact, revision, digest}`), `modules?` (step -> `{ref, digest}`) | `sqlite.go:193-222` |
| 2 | kernel picks a ready run, before launch | `loom.step.start`; `runs.status=running`, `launches+1` | `launch` (1 or 2) | the whole bundle: `run`, `step`, `input`, `outputs` (last done output of each step), `answer?` (last gate answer), `slots?` with content, `config?` | `sqlite.go:436-453`, bundle `sqlite.go:336-434` |
| 3a | launch failed (non-zero exit, timeout, bad envelope, refused tool call, bad slot write) | `loom.retry`; `runs.status=ready` | `launch` | `reason` (error text; for a Dagger failure it includes the last 4096 bytes of stderr) | `loop.go:63-74`, `sqlite.go:455-472`, `dagger.go:163,175` |
| 3b | kernel restarted with a run `running` | `loom.retry` | `launch` | `reason: "the kernel stopped during this launch"` | `sqlite.go:224-259` |
| 3c | step launched twice already | synthetic `loom.step.end` with outcome `invalid`, error "2 launches returned no valid envelope" | | | `loop.go:41-44` |
| 4 | launch returned a valid envelope | `loom.step.end` + one `revisions` row per artifact; `runs` moved to the next state | `outcome`, `tool_calls` (map tool -> count), `error?` | `output`, `conversations` (list, inline), `artifacts` (refs `{name, media_type, digest, revision, why, slot?}`) | `loop.go:76-88`, `sqlite.go:474-528` |
| 5 | a gate is answered (`loom answer` or `loom open`) | `loom.gate.answer` + a `feedback` row of kind `answer` + any extra feedback rows; `runs` moved | `answer`, `method` (command line or annotate page) | `comment` | `sqlite.go:611-685` |
| 6 | the new status is final | `loom.run.end` | `status` (`delivered`/`abandoned`) | `{}` | `sqlite.go:689-710` |

Outside the journal:

- **Feedback on a delivered run** (`loom feedback ...`, `loom review`) adds only `feedback` rows; the journal gets nothing and the run is unchanged (ADR 0008 point 5; spec `openspec/specs/review-pages/spec.md:95`).
- **A person's revision** (`loom artifact edit`) adds a `revisions` row with `maker=person` and no run (`sqlite.go:562-579`).
- **Snapshots.** For a workflow that learns from other runs, `loom start` freezes one JSON file into the artifact folder (runs of the source workflow with `journal_end`, their feedback, revisions of bound project artifacts) and names its digest in the run start attrs (`internal/kernel/snapshot.go:17-125`, `docs/snapshots.md`). Each launch then gets a folder with `snapshot.json`, `journals/<run>.jsonl` and `artifacts/<digest>` (`snapshot.go:260-336`). No new journal event and no new table (`docs/snapshots.md:97`).

### Timestamps, order, links

- **Timestamp per event:** yes, `journal.time`, one per transaction (RFC 3339 nano UTC). Also `runs.created/updated`, `feedback.time`, `revisions.time`. The step's wall time can be derived as end.time minus start.time of the same launch.
- **Ordering key:** `journal.seq` (global, total). `feedback.seq` and `revisions.seq` order their own tables; there is no shared sequence across the three tables, only times.
- **Within a step:** no time and no seq per message, model call or tool call. Order is only the list order inside `conversations[].messages[]`.
- **Parent/child links:** none. No `spawn` or child runs exist (cut from the MVP, `docs/mvp.md:221`). Links that do exist: a revision names its maker `run`/`step`; a feedback row names `run`/`step` and `repeats`; a run with a snapshot names a frozen file that lists the source runs and `journal_end`; tool calls and tool results in a conversation are linked by `call_id` (`modules/role/src/loom_role/chat.py:176-184`).
- **Launch identity:** `attrs.launch` (1 or 2) on start and retry records; the end record carries no launch number (`sqlite.go:480-483`). Pairing start and end is by order.

### The conversation format inside `loom.step.end`

Built in Python by `modules/role/src/loom_role/chat.py` and passed through the kernel unread:

```json
{"name": "research, angle 1",            // optional, chat.py:151-156
 "model": "...", "system": "<system prompt>",
 "tools": ["search", "fetch"],           // names only (tool_names), not definitions
 "messages": [                            // Dagger's LLM.messages(), system role dropped (chat.py:135-140)
   {"role": "user|assistant",
    "content": [{"kind": "text|thinking|...", "text": "..."},
                {"kind": "tool_call", "tool": "...", "arguments": {...}, "call_id": "..."},
                {"kind": "tool_result", "call_id": "...", "errored": false, "text": "..."}],
    "usage": {"input": 0, "output": 0, "cache_read": 0, "cache_write": 0}}],   // per message, chat.py:159-173
 "usage": {"input": ..., "output": ..., "cache_read": ..., "cache_write": ...}} // summed, chat.py:154
```

The envelope (`internal/kernel/envelope.go:13-20`, `modules/role/src/loom_role/role.py:71-90`, `docs/program-design.md:95-116`) is `{outcome, output, artifacts[], conversations[], tool_calls{}, error}`. The research step also appends the small search model's conversation as `{"name": "search: <query>", ...}` taken from the tools module's own record (`workflows/deep-research/modules/research/src/deep_research_research/__init__.py:118-140`, `modules/tools/src/tools/__init__.py:126-155`). Dagger's `LLMMessage` exposes no time field (only `content`, `id`, `origin`, `role`, `token_usage`; generated client `modules/plannotator/clients/core/src/dagger_clients/core/__init__.py:14150-14230`).

Size: the journal of one research run is about 1.65 MB; 18 runs hold 27 MB (`docs/snapshots.md:31`).

## 3. Granularity gaps

| Detail | Recorded? | Evidence |
|---|---|---|
| Model request/response content | Yes, as Dagger's message list at step end, not as raw API requests | `chat.py:135-184`; principle 5 `docs/principles.md:17-18` |
| Per model call boundary | Implicit only: each assistant message is one model step; no call id, no request id, no stop reason, no model per call | `chat.py:66-97` steps `llm.step()`, records messages only |
| Per call timestamp / latency | No | nothing in `chat.py`; journal writes only at step start/end |
| Tool calls inside a step | Yes as `tool_call` / `tool_result` blocks with arguments and result text; count per tool in `attrs.tool_calls` (only the research step fills it) | `chat.py:176-184`, `research/__init__.py:116-121` |
| Tool call timing, tool stdout/stderr | No | |
| Tool definitions (schemas) | No, names only, although principle 5 says "the tool definitions" are recorded | `chat.py:154-155` vs `docs/principles.md:17` |
| Token usage | Yes, per message and per conversation (input, output, cache read, cache write) | `chat.py:154, 159-173` |
| Cost | No | no price table anywhere in Go or role code |
| Dagger stdout | The envelope only (the stdout of `dagger api call --silent`) | `dagger.go:157-178, 206` |
| Dagger stderr | Only on failure, last 4096 bytes, inside the `loom.retry` reason; discarded on success | `dagger.go:163,175`, `loop.go:66` |
| A launch that crashed / timed out | Only the retry reason; the conversation so far is lost because the envelope never arrives | `loop.go:63-74`, `sqlite.go:455-472` |
| Calls refused by the tool filter | The launch fails with "the model called X, which this step does not allow"; nothing else | `dagger.go:110-120`, `proxy.go:126-128` |
| Live progress during a step | No; nothing is written between start and end records | `loop.go:55-88` |

**Where finer detail would have to come from:**

1. **The kernel's model proxy** (`internal/kernel/proxy.go`). `loom serve` starts it (`cmd/loom/main.go:492-499`), listening on `LOOM_PROXY_ADDR` or the Docker bridge, forwarding to `ANTHROPIC_BASE_URL` of the serve process or `https://api.anthropic.com` (`proxy.go:48-86`). Each launch gets its own URL token (`proxy.go:91-107`), so the proxy already knows which launch every call belongs to. It reads every request body and every reply (streamed events one at a time, `proxy.go:145-228`) but stores nothing. It is the natural tap for per-call request, response, timing, request id, stop reason, usage and tool definitions. Writing there would make the proxy a second journal writer unless it hands records to the kernel (principle 4 says only the kernel writes the journal).
2. **The role package** (`modules/role/src/loom_role/chat.py`) could stamp a time per `llm.step()` call and keep the conversation of a failed step, but Python code inside a container cannot write the store; it can only return it in the envelope.
3. **Dagger's own telemetry.** Dagger emits OTel spans for every call and model step (ADR 0007 names Dagger tools `ReadTrace`, `FindSpans`, `LoadTrace` that read them, `docs/adr/0007-the-kernel-filters-the-tools-of-every-model-call.md:5-12`; `docs/design.md:147`). The kernel neither configures nor reads them today (section 6).

## 4. Read surfaces that exist today

| Surface | What it shows | Source |
|---|---|---|
| `loom status` | table RUN, WORKFLOW, STATUS, STATE | `cmd/loom/main.go:330-345` |
| `loom status <run>` | run, workflow, status, state; one line per filled slot; snapshot digest and file; answers and methods of a waiting gate; one `artifact <name> (<step>): <path>` per artifact of every step end; `journal <seq> <event> <step>` per record (no time, no attrs); the last step's outcome, error and pretty-printed output | `cmd/loom/main.go:347-435`, `docs/reference.md:11` |
| `loom feedback list <run>` | one line per record: id, time, kind, target, author kind, scope, selector, value, reason, repeats, failed | `cmd/loom/feedback.go:333-375` |
| `loom feedback fields <run>` | the feedback fields the workflow declares | `cmd/loom/feedback_fields.go` |
| `loom artifact list [<name>]` | REVISION, TIME, MAKER, DIGEST, WHY; or the newest revision of each project artifact | `cmd/loom/artifact.go:80-95, 241-256` |
| `loom artifact show <name>[@n]` | the raw content of one revision | `cmd/loom/artifact.go:51-78` |
| `loom open <run>` | Plannotator page (browser) on the gate's one input artifact; takes approve / feedback and saves the answer | `cmd/loom/open.go:16-80`, spec `openspec/specs/review-pages/spec.md:9-11` |
| `loom review <run> <artifact>` | Plannotator page on one delivered artifact; stores feedback, never touches the journal | `cmd/loom/review.go:13-93`, spec `review-pages/spec.md:93-95` |
| Snapshot folder `journals/<run>.jsonl` | machine export: one JSON object per line `{seq, time, event, step, attrs, body}`, bytes as stored; only given to a step that reads a snapshot | `internal/kernel/snapshot.go:377-426`, `docs/reference.md:170-179` |

No command prints a conversation, token usage, timings or the journal body. To see them today a person must query `loom.db` directly. The snapshot JSONL writer is the only existing serialisation of the journal and is a close match for an export format.

## 5. UI and HTML generation; written rules

- **No HTML generation of run views anywhere.** A search for `<html`, `html/template`, `text/html` in Go and Python (excluding generated SDK clients) finds only web-page fetching in `modules/tools` and research artifacts, the test stub page `test/modules/stub-page`, and a prototype in an archived change's evidence (`openspec/changes/archive/2026-11-28-add-gate-ui/evidence/02-page-module-call/module/src/page/server.py`).
- **The only page is Plannotator** (pinned 0.28.32, fetched and SHA-256 checked inside the Dagger module `modules/plannotator`, `modules/plannotator/src/plannotator/__init__.py:18-22`). It is started as a Dagger service through `dagger api call ... up --ports` and posts one result back to a kernel listener with a token (`internal/kernel/page.go:68-130`). It shows one Markdown artifact.

Written rules (quoted):

- `AGENTS.md:35`: "A prototype check is a Go `main` package, a Python script or a shell script. Loom has no UI."
- `docs/adr/0010-the-review-page-is-plannotator-in-a-dagger-module.md:5`: "Loom has no UI code of its own." and the drivers include "Loom writes no UI code".
- Same ADR, Considered (line 15): "**A page that Loom writes itself.** Rejected: an annotation page is a product of its own, and Loom has no UI code."
- Same ADR, Review when (line 30): "... or a frontend takes the place of local pages."
- `docs/adr/0010...:5` also: "the kernel names no product (principle 7)"; principle 10 (`docs/principles.md:32-33`) requires an ADR for any new dependency.

Rules that point the other way (a future UI is planned, outside the engine):

- `docs/design.md:174-178`: "### loom-frontend ... It renders runs (state, journal, playback), the gate cards a person answers ..."
- `docs/design.md:146`: "**Playback:** every model response, and the workspace digest after every tool call, goes into the journal. A run can be inspected at any point ..."
- `docs/roadmap.md:221-233`: milestone 7 "Playback" (open): rewind a run to any point; "A replay uses what the record kept: the answers of the models, and what the outside showed."
- `docs/mvp.md:224`: "The stepped turn and workspace playback | `messages` and `token_usage` journaled after each turn | Milestone 3". In the code the conversation is journaled once per step at its end, not after each turn.
- `docs/data.md:33`: run output is shown to a model "Only by pointer from a citation, or in playback".
- `docs/principles.md:12`: principle 3 violation: "code that works out a run's state by replaying the journal". A replay UI that only reads is not a violation, but the engine must not derive run state from it.

## 6. OpenTelemetry

**Absent from the code.**

- No match for `otel`, `opentelemetry`, `OTEL_`, `traceparent` in any `.go`, `.py`, `go.mod`, `dagger.json`/`dagger.toml`, `.sh` or `.yaml` file outside generated SDK clients and research notes. `go.mod` requires only `cuelang.org/go` and `modernc.org/sqlite`.
- The kernel sets no OTel variable. `modelEnv` (`internal/kernel/dagger.go:130-145`) passes the kernel's environment to `dagger` unchanged except that it removes `ANTHROPIC_BASE_URL`, other providers' variables and, without a proxy, the model keys; it adds `ANTHROPIC_BASE_URL=<proxy launch URL>`. So an `OTEL_*` variable in the environment of `loom serve` would reach the Dagger CLI as is, but nothing sets one and nothing collects it.
- The kernel runs `dagger api call --silent` (`internal/kernel/dagger.go:206`), so Dagger's progress output is suppressed; only stdout (the envelope) is read, and stderr is kept as a 4096-byte tail for error messages.
- Design intent only: ADR 0006 point 2 "A record maps onto an OTLP log record", point 5 trace/span ids computable from run id and seq, Consequences "An OTLP export stays possible as a query over the table"; rejected alternative "a JSON Lines file of OTLP log records ... and a library (`pdata/plog`)". `docs/design.md:147`: "**Insight:** the journal is written in OTLP shape and exported to any OpenTelemetry backend, next to Dagger's own spans for every call and model step." No exporter exists.
- Dagger itself produces traces (its built-in agent tools read them, ADR 0007 lines 5-12), but the proxy strips those tools by default (`builtin_tools` default empty, ADR 0007 point 3) and the kernel never reads Dagger's trace output.
