# Hand-rolled durable workflow kernel (Go on SQLite/Postgres) and Go-native alternatives

Research date context: November 2026. Sources fetched in this pass are dated (where the page showed a date). Items marked "unsourced" are background knowledge that I did not verify in this pass; check before relying on them. Search-snippet-only items are marked "snippet only".

Scope note: about 19 tool calls were made, above the 15-call guideline, because several primary sources (River, go-workflows, Hatchet, Inngest, LittleHorse, Postgres NOTIFY, SQLite WAL) were needed to replace search snippets.

## (1) Patterns: hand-written durable state machine

### Takeaway
The primary-source material I could verify covers the two hard constraints that shape a SQLite- or Postgres-backed kernel: Postgres NOTIFY is transactional and lossy when nobody listens, and SQLite WAL allows one writer and can be starved by long readers. The rest of the pattern set (journal vs state table, outbox, leases, idempotency keys, due-at timers) was not sourced in this pass and is listed as unsourced background.

### Cited Findings
- Postgres NOTIFY is delivered only when the transaction commits; if the transaction aborts, the notification is never sent. Listeners receive it only between transactions. — [PostgreSQL docs, NOTIFY (page describes PG 18.7)](https://www.postgresql.org/docs/current/sql-notify.html)
- NOTIFY with no listening session is not reported as an error; the event goes to "each client application that has previously executed LISTEN for the specified channel." A notification with no listener is effectively discarded. — [PostgreSQL docs, NOTIFY](https://www.postgresql.org/docs/current/sql-notify.html)
- Identical channel+payload signaled multiple times in one transaction is delivered once; distinct payloads are delivered separately. Ordering is preserved within a transaction and by commit order across transactions. — [PostgreSQL docs, NOTIFY](https://www.postgresql.org/docs/current/sql-notify.html)
- The notification queue is about 8 GB in a standard install; if it fills, transactions calling NOTIFY fail at commit. A session that holds LISTEN and sits in a long transaction blocks queue cleanup. Default payload limit is under 8000 bytes. The docs suggest storing data in a table and sending only the key in the payload. The page does not state that notifications survive a listener disconnect, so do not rely on that. — [PostgreSQL docs, NOTIFY](https://www.postgresql.org/docs/current/sql-notify.html)
- SQLite WAL: readers do not block the writer and the writer does not block readers, but there is only one writer at a time. — [SQLite WAL](https://www.sqlite.org/wal.html)
- SQLite WAL: a checkpoint cannot pass a page past the end mark of any current reader, so a long-running read transaction can stop checkpoint progress. If overlapping readers never leave a gap, "no checkpoints will be able to complete and hence the WAL file will grow without bound." — [SQLite WAL](https://www.sqlite.org/wal.html)
- SQLite WAL: all processes must be on the same host; WAL does not work over a network filesystem because of the shared wal-index memory. — [SQLite WAL](https://www.sqlite.org/wal.html)
- SQLite WAL: autocheckpoint defaults to 1000 pages and runs on the committing thread, so most commits are fast but an occasional COMMIT is much slower. With synchronous=NORMAL, the WAL is not synced on each commit; only the checkpoint issues the sync barrier. With synchronous=FULL it syncs on every commit. — [SQLite WAL](https://www.sqlite.org/wal.html)
- SQLite WAL: a rare corruption bug required two or more connections in separate threads or processes to write or checkpoint at the same instant. It was present from 3.7.0 through 3.51.2 and fixed in 3.51.3 (backported to 3.44.6 and 3.50.7). The page calls the occurrence rate comparable to SSD failure or cosmic-ray rates, and still recommends upgrading. — [SQLite WAL](https://www.sqlite.org/wal.html)
- River's design argument: enqueueing jobs in the same DB transaction as application writes means a job is visible only if the transaction commits and disappears on rollback. Author states Postgres NOTIFY wakeups have mean delay in the sub-millisecond range, presented as a general benefit. — [Brandur, River (dated Nov 20, 2023)](https://brandur.org/river)
- River's stated trade-offs: long-running transactions cause table bloat and slow job locking (author saw this earlier); a Postgres transaction timeout is noted as a possible future fix. — [Brandur, River](https://brandur.org/river)

### Inferences
- The Postgres NOTIFY semantics imply a wakeup channel is only a hint. A kernel needs a polling fallback (or periodic sweep) because a notify can be missed when no listener is connected and cannot be relied on across disconnects, per the docs' silence on durability. (Inference from the cited docs.)
- The SQLite constraints (single writer, same host, reader-starvation of checkpoints) mean a SQLite-backed kernel is effectively a single-node, single-process design. Multi-process workers on one SQLite file need careful testing, and keeping transactions short matters more than in Postgres. (Inference from the WAL page.)
- Keeping workflow-side read transactions short is required in both backends. The River bloat note and the SQLite checkpoint note point the same way. (Inference.)

### Unsourced background (not verified in this pass; verify before use)
- Journal vs state table: an append-only event journal (replayable history, determinism-based replay à la Temporal) versus a state row per step (simpler, no replay). Replay requires determinism constraints; go-workflows documents that constraint (see section 3).
- Transactional outbox: write domain state and the outbox row in one transaction, then a relay publishes; avoids dual-write.
- Leases/heartbeats: claim a step with a lease expiry (e.g. `locked_until`); a sweeper reclaims expired leases. Rerunning an in-flight step after a crash means steps must be idempotent or use idempotency keys on external calls.
- Durable timers: a `due_at` column with an index, polled by the claim query. Long-horizon timers are just rows.
- Claim query: `SELECT ... FOR UPDATE SKIP LOCKED` in Postgres (River's post credits SKIP LOCKED for lock contention, per section 3). SQLite lacks row locks and uses a single-writer claim (`BEGIN IMMEDIATE`).

### Gaps
- No primary source in this pass on journal-vs-state trade-offs, outbox, lease design, or idempotency keys. These need a dedicated pass, with the outbox pattern reference (microservices.io or equivalent) and Postgres SKIP LOCKED docs.
- Restate and DBOS storage and recovery internals were not verified (the DBOS Go post does not cover them; see section 2).

## (2) Known pitfalls and war stories

### Takeaway
The best sourced war stories are about the cost of maintaining a home-built orchestrator once it grows and the cost of running a second system alongside it. Teams moving to Temporal cited engineering time and observability more than correctness bugs. The sources are mostly vendor-authored or single-company posts; no post with a full postmortem of a hand-rolled durable engine's correctness failures was found.

### Cited Findings
- Hyperscience built Hyperflow (blog dated Aug 15, 2023) because air-gapped on-prem customers could not run an internet-dependent engine, and Netflix Conductor needed extra storage infrastructure beyond their existing RDBMS. Storage was their existing PostgreSQL/Oracle/MSSQL plus an image store. — [Hyperscience, Hyperflow (fetch via hyperscience.ai)](https://www.hyperscience.ai/?p=6141)
- Hyperscience regrets: supporting both Hyperflow and Conductor doubled work; features had to be built twice and release testing ran against both; there was a risk of a permanent fork if upstream rejected breaking changes. Their own conclusion: worthwhile for their situation, but possibly not for others. Timers and scheduled delays are not discussed in the post. — [Hyperscience](https://www.hyperscience.ai/?p=6141)
- Hyperscience reports one large deployment (50 EC2 m5.4xlarge, about 800 cores, roughly 3000 GiB RAM, a db.m5.8xlarge database) handling about 10 million flow runs per day. — [Hyperscience](https://www.hyperscience.ai/?p=6141)
- EvenUp (Temporal vendor blog, Mar 17, 2026) says engineers spent time stabilizing workflow plumbing instead of product work, and that monitoring and scaling the custom orchestrator were recurring infrastructure discussions. Reasons given for moving to Temporal: richer metrics, scaling on slots plus schedule-to-start latency, a liveness probe built from SDK metrics. The post gives no quantified before/after gains and is written by a vendor with a commercial interest. — [Temporal blog, EvenUp](https://temporal.io/blog/when-running-your-own-orchestrator-isnt-worth-it-anymore-and-why-evenup)
- EvenUp also reports that after moving to Temporal, Workflow tasks stalled when cache evictions consumed workflow task slots, usually from too much synchronous CPU-heavy work inside workflow code. This is a Temporal-specific pitfall reported by the vendor's customer. — [Temporal blog, EvenUp](https://temporal.io/blog/when-running-your-own-orchestrator-isnt-worth-it-anymore-and-why-evenup)
- Loop (snippet only): ran Temporal Cloud, then self-hosted to cut cost, reporting over 60% lower cost per billable action with the first self-hosted setup. Source appears to be loop.com engineering blog, Mar 2026; not fetched. — [Loop engineering blog](https://www.loop.com/engineering-blog/temporal-at-loop---evolution-and-scaling)
- A DEV Community write-up (snippet only, not fetched) reports moving Step Functions to Temporal to self-hosted on EKS with roughly 80% cost savings, and lists tying architecture to business priorities as the lesson. — [DEV Community](https://dev.to/aws-builders/from-step-functions-to-temporal-on-eks-durable-workflows-at-scale-without-breaking-the-bank-3cdf)
- DBOS (Dec 19, 2025 post, "how we built Golang-native durable execution") records these concrete trade-offs: Go lacks variadic generics, forcing fixed `Workflow[P,R]` / `Step[R]` signatures; they first used gob, then switched to JSON because gob cannot decode into `any` for list APIs; cancellation is cooperative ("We do not attempt to preempt workflow goroutines"), checked on entering each new step. The post does not cover recovery, idempotency, queues, or timers. — [DBOS blog](https://www.dbos.dev/blog/how-we-built-golang-native-durable-execution)
- A Rust-based solo write-up (Sayiir, snippet only, not fetched) states that replay can suit workloads with very many tiny tasks, and that a DAG-based design was considered as an alternative. — [DEV Community](https://dev.to/yacineb_45/what-i-learned-building-a-workflow-engine-from-scratch-in-rust-2mdk)

### Inferences
- The recurring pain in these sources is operational (observability, scaling, cost, second-system maintenance), not durability correctness. That suggests the hard part of a kernel is the operational surface, not the journal.
- Hyperscience's dual-system regret applies directly to a hand-rolled kernel that must coexist with another orchestrator. Avoid that unless there is a single owner.
- Temporal's own stall pitfall (workflow code doing heavy CPU work) is a determinism/replay-era concern any replay-based kernel will share.

### Gaps
- No postmortem-style source found for a hand-rolled engine's data-corruption or double-execution incident. Absence of evidence here is not evidence of absence. Not searched exhaustively.
- Did not find a primary source about teams moving away from Temporal to a custom engine. Only the EvenUp direction (custom to Temporal) and cost-driven self-hosting were found.
- Restate war stories not searched.

## (3) Go-native libraries (model, storage, maturity, license)

### Takeaway
Among the libraries checked, River is the most mature Postgres-first queue with a transactional-enqueue story, and it now has a preliminary SQLite driver. go-workflows is the closest to Temporal's replay model and supports SQLite, but its version and maturity status were not clearly confirmed. Hatchet and Inngest are server-based platforms, not embeddable libraries. LittleHorse depends on Kafka and is AGPL on the server. Asynq is Redis-only and goqite is a SQLite/Postgres message queue, not a workflow engine.

### Cited Findings

- **River** (riverqueue/river). Model: job queue with transactional enqueue; Go structs with `Kind()`; workers in-process with goroutines. Storage: Postgres, and per the README also SQLite ("backed by Postgres or SQLite"). SQLite driver added in 0.23.0 (2025-06-04) and described in the changelog as "preliminary" with "minimal real world vetting." License: MPL-2.0. Recent releases per CHANGELOG: 0.48.0 (2026-09-30) SQLite-only migration v8; 0.49.0 (2026-10-05) transaction helpers reuse existing transactions, callers must roll back on error, temporary legacy setting; 0.50.0 (2026-10-26) breaking: resumable steps can no longer be nested; 0.51.0 (2026-10-31); 0.51.1 (2026-11-05) fixes incl. notifier reconnection; 0.51.2 (2026-11-09). Release cadence is high and breaking changes are frequent. Sources: [River README](https://github.com/riverqueue/river), [River CHANGELOG](https://github.com/riverqueue/river/blob/master/CHANGELOG.md), [Brandur](https://brandur.org/river). README does not state Go or Postgres minimum versions (not verified). Resumable steps exist (per changelog), which is a workflow-ish feature on top of the queue. Stuck-job handling is suggested by test file names only (inferred, not confirmed).

- **go-workflows** (cschleiden/go-workflows). Model: Temporal/Cadence/DTFx-style durable workflows in Go; workflow code must be deterministic (no `select`, no map iteration), activities are executed once with persisted results, inputs/outputs must be serializable. Storage per README: in-memory (testing only), SQLite, MySQL, PostgreSQL, Redis. License: MIT. Maturity: README makes no stability claim; the Releases section was empty on the fetched page. Version info conflicts across snippets: pkg.go.dev listing shows v1.2.0 published Aug 15, 2025 flagged as not latest; Kandi shows v0.15.0. Status not confirmed. Schema is applied on first use, per search snippet. Sources: [README](https://github.com/cschleiden/go-workflows), [docs](https://cschleiden.github.io/go-workflows), [pkg.go.dev](https://pkg.go.dev/github.com/cschleiden/go-workflows).

- **Hatchet** (hatchet-dev/hatchet). Model: durable task queue/workflow engine with durable tasks, durable sleep, event waits, DAGs; executes via workers. Storage: Postgres as the durability layer for the task runtime and observability (per README; RabbitMQ/Redis not listed as requirements). It is a server plus workers, not an embeddable library. SDKs: Python, TypeScript, Go, Ruby. License: MIT per README and a Go module listing (published May 6, 2026); one aggregator (automationatlas) says Apache 2.0, which conflicts. Repo about 8.3k stars, 3,952 commits. Snippet only: self-host minimum on Railway guide of 2 vCPU and 2 GB RAM. Sources: [README](https://github.com/hatchet-dev/hatchet), [pkg.go.dev v0.85.x](https://pkg.go.dev/github.com/hatchet-dev/hatchet@v0.85.8).

- **Inngest** (inngest/inngest). Model: functions with steps, retries per step, executor writes run state to a state store, functions invoked over HTTPS from triggering events. Storage: not named in README (state store and database are generic; Postgres/Redis/ClickHouse not confirmed). License: server and CLI under the "Server Side Public License" and "delayed open source publication (DOSP) under Apache 2.0"; SDKs are Apache 2.0. Note that SSPL and DOSP are not OSI open source for the server. Maturity: no formal stability statement; the "leading workflow orchestration platform" wording is marketing. Source: [README](https://github.com/inngest/inngest).

- **LittleHorse** (littlehorse-enterprises/littlehorse). Model: WfSpec defined in code, task workers poll task queues, per-task retries, timeouts, external events for resume, handleError. Storage: built on Apache Kafka and Kafka Streams; the quickstart image exposes a Kafka broker, so Kafka is effectively required (not fully confirmed). License: server and dashboard AGPLv3; SDKs, lhctl, examples Apache 2.0. Go SDK exists (sdk-go). Maturity: "follows Semantic Versioning after the release of version 1.0" but no current version stated; 403 stars, 196 open issues. Source: [README](https://github.com/littlehorse-enterprises/littlehorse).

- **Asynq** (hibiken/asynq). Model: Redis-backed task queue with scheduled tasks, unique tasks, retries, "guaranteed at least one execution," automatic recovery on worker crash. Storage: Redis only (4.0 or higher). Lua scripts may not be compatible with Redis Cluster. License: MIT. Not a workflow engine (no journaled steps). Source: [README](https://github.com/hibiken/asynq).

- **goqite** (maragudk/goqite). Model: "a persistent message queue Go library built on SQLite and inspired by AWS SQS (but much simpler)"; supports Postgres. Message timeouts (not redelivered before timeout, extendable), delayed messages. License: MIT. No maturity statement. Not a workflow engine (no step journal). Source: [README](https://github.com/maragudk/goqite).

- **Single-process SQLite workflow libraries (snippet only, not fetched or verified)**: Cord (omarluq/cord, typed workflows, SQLite via modernc.org/sqlite, newer versions add Postgres); sqlite-durable-workflow (namuan, event-sourced, SQLite only); Tempolite (SQLite, activities/sagas/signals); Romancy (in-process, SQLite for dev/single process, Postgres/MySQL for multi-pod per its docs); rerun (SQLite store, docs say two processes sharing one SQLite file are not supported for execution); durex (SQLite dev, Postgres prod); Derecho (event-sourced, one DB). Sources: [search results](https://pkg.go.dev/github.com/omarluq/cord@v0.3.2), [Romancy docs](https://i2y.github.io/romancy/docs), [rerun](https://pkg.go.dev/github.com/sylvester-francis/rerun/sqlite). Maturity, license, and activity not checked for any of these.

- **DBOS Go** (dbos-transact-golang): the Dec 2025 blog covers API design only (see section 2). Its storage, recovery, and license were not verified in this pass. Source: [DBOS blog](https://www.dbos.dev/blog/how-we-built-golang-native-durable-execution).

### Inferences
- Of the libraries checked, only go-workflows (SQLite/Postgres, MIT, replay-based) and River (Postgres or preliminary SQLite, MPL-2.0, queue plus resumable steps) fit "a library embedded in our Go binary." Hatchet, Inngest, and LittleHorse are platforms with their own server to operate.
- River's SQLite driver is only "preliminary" per its own changelog, so relying on it for durable execution in production is a risk. River's README claim of SQLite support should be read alongside that changelog note.
- Inngest's server license (SSPL/DOSP) and LittleHorse's AGPL server both restrict how the server can be embedded or offered as a service. Check legal fit before choosing either.

### Gaps
- go-workflows maturity and current version were not confirmed; the sources disagree.
- Hatchet license conflicts between the repo/Go module (MIT) and one aggregator (Apache 2.0). Verify against the LICENSE file.
- Cord, Tempolite, sqlite-durable-workflow, Romancy, rerun, and durex were not fetched. Their license, activity, and maturity are unknown.
- Restate was not researched at all. DBOS Go internals (storage schema, recovery, timers, notifications) were not verified.

## (4) Rough effort estimates for a minimal durable kernel

### Takeaway
No source in this pass gives a line count or effort estimate for a durable kernel. Any number below is my own unsourced estimate and should be treated as a starting guess to be validated by a prototype.

### Cited Findings
- None. No source with an effort estimate was found.

### Inferences
- Unsourced estimate: a minimal kernel covering a journal or state table, a claim/lease loop with heartbeats, retry with backoff, a `due_at` timer table, idempotency keys for steps, a crash-recovery sweeper, and one storage backend is plausibly on the order of 1,000 to 3,000 lines of Go plus tests. The SQLite and Postgres variants double the storage layer. Replay-based determinism (Temporal-style) adds a substantial share on top of that, and is what drives most of the hand-rolled cost.
- Unsourced: the largest risk is not the initial code but the test surface around crash timing (kill the process between each step boundary) and the claim/lease races.

### Gaps
- No measured data on effort for any existing kernel. River's and go-workflows' code sizes were not checked; checking those would give a grounded comparison point.

## Source list (fetched or searched in this pass)
- https://www.postgresql.org/docs/current/sql-notify.html (fetched; PG 18.7 docs)
- https://www.sqlite.org/wal.html (fetched)
- https://brandur.org/river (fetched; dated Nov 20, 2023)
- https://github.com/riverqueue/river (fetched)
- https://github.com/riverqueue/river/blob/master/CHANGELOG.md (fetched; latest 0.51.2, 2026-11-09)
- https://github.com/cschleiden/go-workflows (fetched)
- https://github.com/hatchet-dev/hatchet (fetched)
- https://github.com/inngest/inngest (fetched)
- https://github.com/littlehorse-enterprises/littlehorse (fetched)
- https://github.com/hibiken/asynq (fetched)
- https://github.com/maragudk/goqite (fetched)
- https://www.dbos.dev/blog/how-we-built-golang-native-durable-execution (fetched; Dec 19, 2025)
- https://www.hyperscience.ai/?p=6141 (fetched; Aug 15, 2023; original URL redirects to hyperscience.ai)
- https://temporal.io/blog/when-running-your-own-orchestrator-isnt-worth-it-anymore-and-why-evenup (fetched; Mar 17, 2026; vendor blog)
- https://www.loop.com/engineering-blog/temporal-at-loop---evolution-and-scaling (search snippet only)
- https://dev.to/aws-builders/from-step-functions-to-temporal-on-eks-durable-workflows-at-scale-without-breaking-the-bank-3cdf (search snippet only)
- https://dev.to/yacineb_45/what-i-learned-building-a-workflow-engine-from-scratch-in-rust-2mdk (search snippet only)
- https://pkg.go.dev/github.com/cschleiden/go-workflows (search snippet only)
- https://pkg.go.dev/github.com/hatchet-dev/hatchet@v0.85.8 (search snippet only)
- https://pkg.go.dev/github.com/omarluq/cord@v0.3.2, https://i2y.github.io/romancy/docs, https://pkg.go.dev/github.com/sylvester-francis/rerun/sqlite (search snippet only)
