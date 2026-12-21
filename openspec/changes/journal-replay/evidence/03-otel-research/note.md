# OpenTelemetry and the Loom v1 journal: keep SQLite as the record, export OTel beside it

Researched 2026-12-21 for the run "Journal Replay" (loom-engine). Question: should Loom v1 use
OpenTelemetry as its run journal (as v0 did), beside the journal, or not at all, and what else OTel
could do for Loom. Nothing was run: no loom, no model call, no Dagger call. Sources were read on the
web, through `gh api` against pinned commits, and in the local repos. Paths of the two Loom repos
are given from the workspace root (`loom-engine/...`, `loom-framework-v0/...`).

Claim standing: **source** (read in a spec, source file or official doc, cited), **inference** (my
reasoning from cited sources), **not settled** (no primary source found).

## Short answer

Keep the SQLite `journal` table as the system of record and build the replay UI on it (option A).
Add a derived, on-command OTLP trace export from the journal for outside viewers (option B), and use
OTel for what it is built for: passing `TRACEPARENT` into each `dagger api call` so Dagger's own spans
nest under the Loom step, and later, timing and token metrics (option D). Do not make the journal
OTLP (option C). OTel's delivery path is best effort by design, its file format is a Development
placeholder, the GenAI conventions are Development and just broke names in their first release, no
trace viewer reads OTLP logs, and v0's own OTel export was parked and never built.

---

## Q1. OTel as a system of record or as telemetry

### What the OTel specs promise

| Fact | Source |
|---|---|
| OTLP 1.12.0 is Stable for traces, metrics and logs. It aims at "no data is lost in transit between the client and the server", one hop only: "End-to-end delivery guarantees in such systems is outside of the scope of OTLP." Re-sending "may result in duplicate data", called "the right tradeoff for telemetry data". Buffering is an in-memory client queue; non-retryable errors and oversized requests MUST be dropped. | source: https://opentelemetry.io/docs/specs/otlp/ |
| OTLP/JSON: hex trace and span ids, integer enums, int64 as decimal strings, lowerCamelCase keys, unknown fields ignored. | source: same page |
| The OTLP file exporter is **Development** and "a placeholder". JSON Lines, UTF-8, one `TracesData`, `MetricsData` or `LogsData` per line, exactly one signal type per file. "There is no guarantee that the data in the file is ordered", nor that timestamps increase. It SHOULD be paired with a batching processor. Nothing about flush or fsync. | source: https://opentelemetry.io/docs/specs/otel/protocol/file-exporter/ |
| Logs SDK (Stable): the batching processor drops records once `maxQueueSize` (2048) is reached; on export failure "The batch must be dropped"; processors SHOULD NOT retry. | source: https://opentelemetry.io/docs/specs/otel/logs/sdk/ |
| Trace SDK: default sampler `ParentBased(root=AlwaysOn)`; a DROP decision discards the span; exporters receive only sampled spans. Batch span processor drops spans past `maxQueueSize` 2048. Spans are exported only after they end (`OnEnd`), so a killed process leaves no span. | source: https://opentelemetry.io/docs/specs/otel/trace/sdk/ |
| Go SDK v1.48.0: "If the queue gets full it drops the spans"; `WithBlocking` waits instead, with a warning that it "can severely affect the performance". | source: https://pkg.go.dev/go.opentelemetry.io/otel/sdk/trace |
| Logs Data Model is Stable: `EventName`, `TraceId`, `SpanId`, `Body` (AnyValue), `Attributes`; a record with an event name is an Event. Nothing about durability. | source: https://opentelemetry.io/docs/specs/otel/logs/data-model/ |
| Collector `fileexporter` (alpha) does not fsync: "Written data may be lost if the host crashes". `otlp_json_file` receiver reads at most 1 MiB per line by default. | source, read by v0's research at collector-contrib `ad74c354`: `loom-framework-v0/docs/research/otel-journal/report.md` Q1, Q4 |

**Dagger shows the drop is real, not theoretical.** Dagger's CLI (v1.0.0-beta.28, the version Loom
uses) replaces the default batch processor for its TUI because "the default 2048-slot BSP ... drops
spans on a burst, such as the engine's spans for hundreds of checks ending at once, and a check whose
final span is dropped is reported as never finishing", and gives the user's own collector a large
queue for the same reason (source: dagger/dagger `856a3dac`, `internal/cmd/dagger/engine.go`
lines ~800-835; a cold engine build is "~15k spans", `internal/cmd/dagger/local_telemetry.go`).

**Answer (inference).** The OTLP *data model* is a fine shape for a record; the OTel *pipeline*
(SDK, batch processors, exporters, Collector file exporter) is telemetry: sampled, batched, dropped
on overflow, at-least-once with duplicates, unordered on disk, not fsynced. A durable journal can use
the OTLP shape only by writing it with its own fsyncing writer and no SDK, which is what v0 did.
That gives an OTLP-encoded file, not an OTel-delivered one, and no OTel tool then reads it as-is (Q4).

### What v0 did and what came of it

- **ADR 0012** (accepted 2026-11-14) made the journal JSON Lines of OTLP/JSON `LogsData`, one record
  per line, encoded with `pdata/plog`, with Loom's own fsyncing writer, `loom.*` event names, trace id
  from SHA-256 of the run id and span ids minted at write time. The case: "a standard OpenTelemetry
  tool can read each line, and an exporter has nothing to translate" (source:
  `loom-framework-v0/docs/adr/0012-the-journal-is-otlp-log-records.md`).
- **Why log records, not spans:** spans exist only when they end, so a killed step leaves no span; a
  log record with trace context is the write-before record. The research that chose this design
  ("design B") also found the file exporter Development and "No shipped OTel component writes a
  durable, fsynced journal, so Loom keeps its own writer" (source:
  `loom-framework-v0/.scratch/mvp/01-journal-otel-rewrite-plan.md`, Background).
- **Rejected the OTel SDK** because "its write errors never reach the caller", and `protojson`
  because it writes base64 ids and silently misreads hex ones; `pdata` cost 26 modules and about
  1.4 MB (source: same plan, Decisions). Dagger's otel-go shows the same pattern: SDK errors go to a
  global handler that logs "failed to emit telemetry" (source: dagger/otel-go `aa07da58`, `init.go`).
- **What went right:** the journal became the one source for the custom viewer; the conversation
  capture worked on a real run (337 lines, no gaps, largest record 10,665 bytes, none over 256 KiB)
  (source: `loom-framework-v0/.scratch/mvp-02-conversation-capture/spec.md`, Measurements; all
  mvp-01, mvp-02 and mvp-03 tickets resolved except mvp-03 tickets 11-13).
- **What did not pay off:**
  - The OTel export, the reason for the format, was **parked** on 2026-11-15 ("the MVP's proof does
    not need it") and all eight tickets closed wontfix; Langfuse was dropped from plan 08 (source:
    `loom-framework-v0/.scratch/mvp/04-otel-export-plan.md`; `.scratch/mvp-04-otel-export/issues/*`;
    v0 commit `1019d7e2`). So no run of v0 was ever opened in an OTel tool.
  - **The raw journal opens in no trace viewer.** Langfuse, Phoenix and Jaeger answered 404/405 on
    their OTLP logs paths; every viewer needs spans derived from the records (source: v0 research
    report Q5, ran but not reproducible from saved files). Langfuse now documents it: traces only, no
    logs endpoint (source: https://langfuse.com/faq/all/opentelemetry-logs-metrics-span-links).
  - The kill-safety rules the format carried (fresh span per resume attempt, killed-span closing)
    lost their main user one day later, when ADR 0014 removed resume (source:
    `loom-framework-v0/docs/adr/0014-a-run-does-not-resume.md`).
  - Costs: a 16 MiB line cap, `{key, value}` attribute arrays that need a `--flat` command for `jq`,
    and 18 test files of literal line shapes to change (source: plan 01, Scope and Notes).
- **v1 already chose differently.** ADR 0006 makes the journal SQLite rows because "principle 4
  needs the end record and the run's new state in one transaction. A journal file next to the
  database cannot give that", and rejects the JSONL file and `pdata/plog`. A record still "maps onto
  an OTLP log record", trace and span ids are not stored, and "An OTLP export stays possible as a
  query over the table" (source: `loom-engine/docs/adr/0006-the-journal-is-sqlite-rows.md`; schema
  `journal(seq, run_id, time, event, step, attrs, body)` in `loom-engine/internal/kernel/sqlite.go`).

## Q2. GenAI semantic conventions

| Fact | Source |
|---|---|
| The GenAI conventions moved to `open-telemetry/semantic-conventions-genai`; the opentelemetry.io pages are "Moved" stubs. | source: https://opentelemetry.io/docs/specs/semconv/gen-ai/ |
| First standalone release **v0.1.0**, 2026-11-21; main at `2c35770e` on 2026-12-19. Every document and attribute is **Development**. | source: `gh api repos/open-telemetry/semantic-conventions-genai/releases`; `docs/README.md` |
| v0.1.0 breaking changes include: `invoke_workflow` span merged into `gen_ai.invoke_agent.internal` (operation name stays `invoke_workflow`, `gen_ai.workflow.name` replaced by `gen_ai.agent.name`); `gen_ai.client.token.usage` histogram replaced by per-operation input/output token histograms; `cache_creation` renamed `cache_write`; cache usage removed from the `invoke_agent` span. | source: release notes of v0.1.0 |
| Model call: span `gen_ai.client.inference`, kind CLIENT, name `{gen_ai.operation.name} {gen_ai.request.model}` (for example `chat claude-...`); `gen_ai.request.model`, `gen_ai.response.finish_reasons`, `gen_ai.usage.input_tokens`, `output_tokens`, `cache_read.input_tokens`, `cache_write.input_tokens`, `reasoning.output_tokens`. | source: `docs/gen-ai/registry/spans/gen_ai.client.inference.md`, `docs/gen-ai/client-inference.md` at `2c35770e` |
| For Anthropic, `gen_ai.usage.input_tokens = input_tokens + cache_read_input_tokens + cache_creation_input_tokens` (Anthropic reports them apart). | source: `docs/anthropic/README.md` notes [24], [25], [29] |
| Agent or workflow: `gen_ai.invoke_agent.internal`, kind INTERNAL, name `{gen_ai.operation.name} {gen_ai.agent.name}`. | source: `docs/gen-ai/registry/spans/gen_ai.invoke_agent.internal.md` |
| Tool call: `execute_tool {gen_ai.tool.name}`, kind INTERNAL; `gen_ai.tool.call.id`; arguments and result are Opt-In (`gen_ai.tool.call.arguments`, `.result`, and `_ref` forms). | source: `docs/gen-ai/execute-tool.md` |
| Events: `gen_ai.client.inference.operation.details` (chat history and parameters), `*.exception` events, evaluation result events. No start or in-progress events. | source: `client-inference.md`, `invoke-agent.md`, `docs/gen-ai/evaluation.md` listing |
| **Content capture is opt-in.** Instrumentations "SHOULD NOT capture them by default". Three patterns: none (default), on span attributes (`gen_ai.system_instructions`, `gen_ai.input.messages`, `gen_ai.output.messages`), or external storage with `_ref` URIs (recommended in production). The env var MUST be `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT` with `NO_CONTENT` (default), `SPAN_ONLY`, `EVENT_ONLY`, `SPAN_AND_EVENT`. Message attributes are structured AnyValue per a JSON schema and SHOULD NOT be serialized to JSON strings. | source: `docs/README.md`, "Capturing instructions, inputs, and outputs" |

**Mapping for Loom v1 (inference).** A run is `invoke_agent.internal` with `gen_ai.operation.name =
invoke_workflow` and `gen_ai.agent.name` = the workflow; an agent step is `invoke_agent {role}`; a
program step or a gate has no GenAI span and stays `loom.step {name}` with `loom.*` attributes (gate
answer, outcome); each model call is `chat {model}` (CLIENT) with the usage keys, input tokens summed
by the Anthropic rule; each tool call is `execute_tool {tool}`. Put usage on `chat` spans only, so a
backend that sums spans does not count twice (v0 reached the same rule, plan 04). Loom's journal
keeps full content (ADR 0006 "nothing is redacted"); an export must default to no content, which is
both the GenAI default and v0's plan 04 decision. Because every name is Development and v0.1.0
already broke `invoke_workflow`, keep the mapping in one table in the exporter and pin a commit.

Where per-call data comes from in v1 (inference): the `loom.step.end` record holds "conversations,
tool calls" (source: `loom-engine/docs/program-design.md`, Store), and the kernel's model proxy sees
every model request and reply of a launch (source:
`loom-engine/docs/adr/0007-the-kernel-filters-the-tools-of-every-model-call.md`). Whether the
recorded conversation carries per-call timestamps and usage, which `chat` spans need, is **not
settled** here; the side step on the engine journal format (evidence 02) should answer it.

## Q3. Dagger and OTel

| Fact | Source |
|---|---|
| The Dagger CLI reads the standard `OTEL_EXPORTER_OTLP_ENDPOINT`, `..._TRACES_ENDPOINT`, `..._LOGS_ENDPOINT`, `..._METRICS_ENDPOINT`, `..._PROTOCOL`, `..._HEADERS` and its own `OTEL_EXPORTER_OTLP_TRACES_LIVE` (export spans on start as well as end). | source: dagger/dagger `856a3dac` (= v1.0.0-beta.28) `engine/consts.go` lines 76-86; dagger/otel-go `aa07da58` `init.go` |
| "The generic endpoint var alone only delivers traces — logs and metrics need their explicit vars too." | source: dagger/dagger main `skills/telemetry-capture/SKILL.md` |
| The CLI forwards the engine's spans to "the user's own collector" set by those variables, with a large queue. | source: `internal/cmd/dagger/engine.go` (`configuredCollectorExporters`, `engineTelemetryConfigWithExporters`) at `856a3dac` |
| **`TRACEPARENT` propagation into a `dagger` subprocess:** `telemetry.Init` "Inherit[s] trace context from env if present" with `Propagator.Extract(ctx, NewEnvCarrier(true))`, which reads `TRACEPARENT` (and `tracestate`, baggage) from the process env. | source: dagger/otel-go `aa07da58` `init.go` ~line 383, `env.go`; the CLI calls `telemetry.Init` in `initEngineTelemetry` |
| **Into the module container:** for every exec, the engine sets `OTEL_EXPORTER_OTLP_*` to an engine-local OTLP/HTTP endpoint, sets `OTEL_EXPORTER_OTLP_TRACES_LIVE=1`, and injects `TRACEPARENT` naming "the user-facing span (the withExec / function call)", so "everything the container emits — the nested SDK client's spans and the user process's logs" nests under the call. | source: `engine/engineutil/executor_spec.go` `setupOTel`, lines ~1012-1140, at `856a3dac` |
| **A Python module can emit its own spans.** The Python SDK attaches `TRACEPARENT` as the current context, sets up an SDK tracer provider when any `OTEL_*` variable is set, uses a live span processor when `OTEL_EXPORTER_OTLP_TRACES_LIVE` is set, and exposes `dagger.telemetry.get_tracer()`. The module entrypoint calls `telemetry.initialize()` and flushes on exit. | source: Loom's vendored SDK `loom-engine/modules/tools/sdk/src/dagger/telemetry.py` (`_DaggerPropagationConfigurator`, `_init_tracing`, `get_tracer`) and `.../dagger/mod/__main__.py` lines 105-109. Note: this copy carries Loom's own start-up edits (lazy exporter imports); upstream is `sdk/python/src/dagger/telemetry.py` |
| The Python SDK skips metric exporters: "Dagger's engine only accepts Gauge metrics today ... Emitting counters/histograms from modules produces 500s". | source: same vendored `telemetry.py`, `_initialize` |
| The TUI is a consumer of the same OTel stream (`Frontend.SpanExporter()` in the span pipeline); Dagger Cloud gets spans through `configuredCloudExporters` when a Cloud token is configured. | source: `internal/cmd/dagger/engine.go`, `local_telemetry.go` at `856a3dac` |
| Dagger's own LLM spans use `dagger.io/llm.*` attributes (`dagger.io/llm.role`, `dagger.io/llm.tool`, ...) and token **metrics** `dagger.io/metrics.llm.input.tokens`, `...cache.reads`, `...cache.writes`, `...output.tokens`; not `gen_ai.*` at beta.28 (main adds only `gen_ai.agent.id` and `.name`). | source: dagger/otel-go `aa07da58` `attrs.go` lines 141-153, `metrics.go` lines 59-71; dagger/dagger `engine/telemetryattrs/attrs.go` at `856a3dac` and on main |

**Consequence for Loom (inference).** The kernel starts `dagger api call --silent` with
`os.Environ()` minus model variables (source: `loom-engine/internal/kernel/dagger.go`, `modelEnv`),
so if the person sets `OTEL_EXPORTER_OTLP_ENDPOINT`, Dagger already exports each call's spans today,
each as its own trace. If the kernel adds `TRACEPARENT=00-<run trace id>-<step span id>-01` to that
environment, Dagger's spans, and any span a Python step emits with `dagger.telemetry.get_tracer()`,
land as children of the Loom step span in the same trace. That needs the kernel's trace and span ids
to be computed the same way at launch time and at export time (ADR 0006 point 5 already says they
are computed from the run id and the sequence number). Dagger's LLM spans will not be classed as
GENERATION in LLM viewers, because they do not use `gen_ai.*` names.

## Q4. Viewers

| Viewer | What it takes | Local cost | Fit | Source |
|---|---|---|---|---|
| Jaeger 2.23 all-in-one | OTLP traces on 4317/4318; UI on 16686 | one container; "transient in-memory storage" | generic trace tree; no LLM view | https://www.jaegertracing.io/docs/latest/getting-started/ ; Apache-2.0 |
| otel-tui v0.7.6 | OTLP gRPC/HTTP traces, metrics, logs; `--from-json-file` | one binary; bounded buffer (1000 root spans and logs) | terminal debugging, also of logs | https://github.com/ymtdzzz/otel-tui |
| otel-desktop-viewer v0.10.1 | OTLP traces, metrics, logs on 4317/4318; UI on 8000 | one binary or container; DuckDB in app data, 2 GB retention cap | local, persistent, also logs | its README, https://github.com/CtrlSpice/otel-desktop-viewer |
| Arize Phoenix v23.2.0 | OTLP traces on 6006 (`/v1/traces`) and 4317 | `pip install arize-phoenix; phoenix serve` | LLM-aware (maps GenAI names, per v0's round trip); Elastic License 2.0 | https://arize.com/docs/phoenix/self-hosting/deployment-options/terminal ; repo `LICENSE` |
| Langfuse v4.101.0 | OTLP/HTTP traces only at `/api/public/otel/v1/traces`; no gRPC; no logs; span links ignored; maps `gen_ai.*`, `langfuse.*`, OpenInference | compose of 7 services (web, worker, AI gateway, ClickHouse, MinIO, Redis, Postgres), about 980 MB of images, "at least 4 cores, 16 GiB memory, 100 GiB disk" | best LLM view; heavy for one person | https://langfuse.com/self-hosting/deployment/docker-compose ; https://langfuse.com/integrations/native/opentelemetry ; FAQ above |
| Grafana Tempo 3.1.2 | traces via Alloy or OTLP; queried in Grafana | single-binary compose example runs Tempo, Alloy, Prometheus, Grafana and a load generator | metrics and traces at scale; no LLM view; AGPL-3.0 | grafana/tempo `example/docker-compose/readme.md`, `single-binary/docker-compose.yaml` |
| OpenLLMetry | not a viewer: Apache-2.0 instrumentation libraries on OTel (has Anthropic) that send to a backend | n/a | would instrument the model calls inside a Python step | https://github.com/traceloop/openllmetry |

**Answer (inference).** None of these can replace a replay UI for Loom. They show spans and
attributes; none knows Loom's step graph, gates, artifacts and revisions, feedback, or the workspace
at a point, and the LLM viewers that show conversations (Langfuse, Phoenix) need the content
exported to them, which duplicates the journal into a second store and against the GenAI default. v0
already learned that the value was in its own viewer on its own journal (mvp-03 resolved; export
parked). As a complement, a light local viewer (Jaeger all-in-one, otel-tui or otel-desktop-viewer)
is enough to look at timing of Dagger calls under Loom steps; Phoenix is the light option if an LLM
view of exported runs is wanted; Langfuse costs a 16 GiB machine for one person.

## Q5. Options for Loom v1

| | Pros | Cons |
|---|---|---|
| **A. SQLite stays the record; replay UI reads it** | One transaction for record and state (ADR 0006); no new dependency (principle 10, `loom-engine/docs/principles.md`); full content, ordered by `seq`; already built | Loom draws every view itself; no cross-run analysis in standard tools |
| **B. Also export OTel spans derived from the journal** | Standard tools for timing and cross-run looks; Development names stay in one exporter table; can be run after a run, so no live failure modes; ADR 0006 consequence already plans it | Span derivation and closing rules (a step with no end) to write and test; GenAI names will change; content must be off by default; a live export would bring SDK drops back |
| **C. Make the journal OTLP (as v0)** | "Is OTel" on paper | Breaks ADR 0006's single transaction (a file beside the DB) or stores OTLP JSON inside rows for no reader; no viewer reads OTLP logs anyway; v0 never used the OTel side; Development file format; v0's costs (line caps, flatten tool, `pdata`) |
| **D. OTel for other things** | `TRACEPARENT` into `dagger api call` nests Dagger's call spans (and step spans from Python) under Loom steps for free; performance tracing of slow Dagger starts and builds (ADR 0001 notes a few seconds per launch); token and cost as metrics from the proxy | Needs a collector running to see anything; module-side metrics are limited to gauges (Dagger SDK note); Dagger LLM spans use `dagger.io/*` names, not `gen_ai.*` |

## Recommendation

**A as the base, B as a small later add-on, D's trace-context step when B lands; not C.**

1. **A.** The replay UI reads the SQLite journal. It is the durable, transactional, complete record;
   OTel's pipeline is, by its own spec, best effort (drops on a full queue, drops on failure,
   duplicates on retry, no fsync, no order in files). For one person on one machine, the store that
   already exists is the cheapest correct source.
2. **B, as a command, not a live pipe.** `loom export otlp <run>` (or similar) derives spans from the
   rows: run, step, launch, model call, tool call, with the GenAI names in one table, content off
   unless asked. It turns the existing ADR 0006 promise into a tool when there is a question it
   answers (comparing runs, timing). v0 shows that without such a question the export does not get
   built, so do not build it for the replay UI's sake.
3. **D, trace context.** When B exists, set `TRACEPARENT` from the step's computed span id in the
   environment of each `dagger api call`, so a configured collector shows Dagger's work inside Loom's
   steps in one trace. That is the one place where live OTel gives Loom something its journal cannot:
   Dagger's internal timing. Token and cost metrics can come from the journal rows or the proxy later.
4. **Not C.** It brings v0's costs back, breaks v1's single-transaction rule, and buys nothing a
   derived export does not, since trace viewers read spans, not log records.

Single user first strengthens this: no collector, Langfuse stack or Grafana to run by default; the
journal and the replay UI work with nothing else running, and OTel tools are opt-in.

## Not settled

- Whether v1's `loom.step.end` conversation carries per-call times and token usage for `chat` spans
  (evidence 02 should say).
- Whether Dagger's spans nest correctly when `TRACEPARENT` is set on `dagger api call` in practice
  (source read, not run).
- Phoenix's default store and its span-id behaviour on this version (v0 saw first-write-wins on
  SQLite at v21.1.0).
- Langfuse attribute and request size limits for large conversations.
