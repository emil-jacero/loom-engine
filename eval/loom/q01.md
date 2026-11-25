# Temporal, Restate, DBOS or a hand-written SQLite journal for a one-person Go workflow kernel

## Summary

For one person running a small Go kernel with data-defined workflows and day-long human waits, **write the journal yourself on SQLite**. Use WAL mode with `synchronous=FULL` and back it up with Litestream. It costs no extra service and locks you into nothing.

Temporal is MIT-licensed but needs a database, a visibility store and four services, with careful upgrades. Restate is a single binary, but its server is under the Business Source License (BSL). Day-long waits pin old deployments, and it needs gigabytes of RAM by default. DBOS Go is an MIT library that can run on SQLite, so it is the closest competitor. Its paid tier holds features such as suspending idle waits. Its version hash can silently strand runs.

Switch to DBOS Go on SQLite if you would rather not own recovery and timer code. Consider Restate or Temporal only if you need several processes or high availability.

## What the kernel needs

The kernel's needs are modest:
- Persist each run's position and step results.
- Survive restarts.
- Wait about a day for a person's answer, with a timeout.
- Change workflow definitions while some runs are still waiting.

Because workflows are data, the Go code that matters is one interpreter. That shrinks most of what the engines offer. Their replay-and-determinism machinery exists to make arbitrary Go code durable. An interpreter can store its own position instead. This is an inference, not something a source states.

## Comparison

| Criterion | Temporal (self-hosted) | Restate (self-hosted) | DBOS Transact Go | Hand-written SQLite journal |
|---|---|---|---|---|
| Current version | Server v1.32.2, Go SDK v1.52.0 | Server v1.8.1, Go SDK v1.2.0 | v1.10.0 | Drivers: modernc v1.63.0, mattn v1.14.53, ncruces v0.38.0 |
| License | MIT | Server BSL 1.1 (Apache 2.0 after 4 years); Go SDK MIT | MIT core; Enterprise proprietary | Yours; drivers MIT/BSD-3 |
| What you run | DB + visibility store + 4 services | One binary + your Go service over HTTP | Library inside your binary | Library inside your binary |
| Storage | Postgres/MySQL/Cassandra (SQLite dev only) | Embedded log + RocksDB | Postgres or SQLite | SQLite |
| Human wait | Signal + `AwaitWithTimeout` | Awakeable/promise + durable timer | `Recv` with durable timeout | Your own wait row + timer |
| Data-defined workflows | Official DSL sample, no wait step | Archived TypeScript example only | Not documented; one interpreter workflow | Native: you design it |
| Upgrade burden | One minor at a time, schema updates | No skipping minors; v1.8 migration downtime | Weekly releases; Go version pins | None beyond drivers |
| Exit cost | Drain runs; history export, no import | SQL introspection, no export tool | Readable Postgres/SQLite tables | None |

## Temporal

**Versions and license.** The server is at v1.32.2, published 2 Nov 2026 together with patch releases for two older lines ([releases](https://github.com/temporalio/temporal/releases)). The Go SDK is at v1.52.0 from 24 Nov 2026, two weeks after v1.51.0 ([SDK releases](https://github.com/temporalio/sdk-go/releases)). The server is [MIT-licensed](https://github.com/temporalio/temporal/blob/main/LICENSE).

**What self-hosting takes.** The database is the only required dependency. Production stores are Cassandra, PostgreSQL 13.18–16.6 or MySQL. SQLite is "meant only for development and testing" ([persistence](https://docs.temporal.io/temporal-service/persistence)).

A Visibility store (the index used to list and search runs) is also required. Elasticsearch or OpenSearch is "recommended for any setup that spawns more than a few Workflow Executions" ([visibility](https://docs.temporal.io/self-hosted-guide/visibility)). The reference Docker Compose setup runs PostgreSQL and Elasticsearch next to the server ([deployment](https://docs.temporal.io/self-hosted-guide/deployment)).

The single-binary dev server "is not intended for production use" ([CLI](https://docs.temporal.io/cli/command-reference/server)). The upgrade guide recommends at least two instances of each of Frontend, History, Matching and Worker. Upgrades go one minor version at a time, with a schema update before each ([upgrade](https://docs.temporal.io/self-hosted-guide/upgrade-server)). The v1.30 and v1.31 Postgres visibility updates rebuild a locked table, which on large tables "can take hours" ([upgrade](https://docs.temporal.io/self-hosted-guide/upgrade-server)).

There are no official hardware minimums. A forum responder's Feb 2026 baselines for medium-to-large loads include 4 CPU and 6+ GiB for History alone. He says small loads may need much less ([forum](https://community.temporal.io/t/baseline-server-resource-consumption/19267)).

**Operator reports.** An independent 2025 blog ran single-node Compose with Postgres for under a quarter of the then $100/month Cloud minimum ([Groot](https://blog.taigrr.com/blog/setting-up-a-production-ready-temporal-server/)). Specific.dev, which resells Temporal Cloud, says single-node works for small volumes but you give up high availability and "still own upgrades, backups, and security configuration" ([Specific.dev](https://specific.dev/blog/self-hosting-temporal)). A Hacker News adopter called it "pretty heavy/expensive" ([HN](https://news.ycombinator.com/item?id=44844763)).

**Cloud as a reference.** Temporal Cloud costs $50 per million Actions, with no base fee on the Developer plan. Timers and signals count as Actions ([pricing](https://docs.temporal.io/cloud/pricing)).

**Waiting a day.** The official approval pattern reads a signal and uses `workflow.AwaitWithTimeout`; its escalation waits `24*time.Hour` ([approval](https://docs.temporal.io/design-patterns/approval)). Each workflow is capped at 51,200 events or 50 MB of history and 10,000 signals ([limits](https://docs.temporal.io/evaluate/cloud/limits)).

**Code rules.** Workflow code may not range over maps, do I/O, or use `time.Now`, `go` or `select` directly ([Go basics](https://docs.temporal.io/develop/go/workflows/basics)). Changing code under in-flight runs needs `workflow.GetVersion` or Worker Versioning. The runtime check is incomplete, so replay testing is advised ([versioning](https://docs.temporal.io/develop/go/workflows/versioning)).

**Data-defined workflows.** The official DSL sample's statements cover only Activity, Sequence and Parallel, with no wait or timer step ([sample](https://github.com/temporalio/samples-go/blob/main/dsl/workflow.go)). Temporal staff note you must "define yourself the semantics of updating the DSL" ([forum](https://community.temporal.io/t/versioning-patching-when-using-dsl/5031)).

**Exit.** Running workflows must be drained, or restarted with their state passed in. History can be exported but not imported as live runs ([migration](https://docs.temporal.io/cloud/migrate/manual)).

## Restate

**Versions.** The server line is v1.8.x. v1.8.1 is marked Latest, and a hotfix followed on 20 Nov 2026 ([releases](https://github.com/restatedev/restate/releases)). The move to v1.8.0 requires v1.7.3+ first and a per-partition migration during which the partition is unavailable ([releases](https://github.com/restatedev/restate/releases)). You "must not skip minor version upgrades" ([upgrading](https://docs.restate.dev/server/upgrading)).

The Go SDK reached 1.0 with semver commitments; v1.2.0 is dated 28 Oct ([SDK](https://github.com/restatedev/sdk-go/releases/tag/v1.0.0)). The SDK is [MIT](https://docs.restate.dev/develop/go/services).

**License.** The server is BSL 1.1, which the license itself says is not open source. Each version converts to Apache 2.0 after four years ([LICENSE](https://github.com/restatedev/restate/blob/main/LICENSE)). The grant permits "any type of production deployment" running your own services. It forbids only a managed service offering Restate to third parties ([LICENSE](https://github.com/restatedev/restate/blob/main/LICENSE)). The pricing page instead calls it a permissive open-source license ([pricing](https://restate.dev/pricing)). The license file is the primary source.

**Cloud as a reference.** Restate Cloud has a free tier of 100k actions per month, and paid plans start at $75/month ([cloud](https://restate.dev/cloud)).

**What self-hosting takes.** Restate is a single binary. A single node suits production that "can tolerate short downtimes" ([overview](https://docs.restate.dev/server/overview)). Backup means copying the data directory with the process stopped or from an atomic volume snapshot ([snapshots](https://docs.restate.dev/server/snapshots)).

The default RocksDB memory budget is 2 GiB. A user reported this guarantees an out-of-memory failure in a 512 MB container ([issue #5304](https://github.com/restatedev/restate/issues/5304)).

**Waiting a day.** Awakeables, signals and workflow promises survive restarts, and a person's answer can resolve them over plain HTTP ([external events](https://docs.restate.dev/develop/go/external-events)). Durable sleep has no hard limit ([timers](https://docs.restate.dev/develop/go/durable-timers)).

The cost is that each in-flight run stays pinned to the deployment it started on. Restate advises avoiding handlers that run for days, "otherwise you need to keep old deployments around" ([versioning](https://docs.restate.dev/services/versioning)). Each journal entry is capped at 32 MiB ([v1.6.0 notes](https://github.com/restatedev/restate/blob/main/release-notes/v1.6.0.md)).

**Code rules.** Handlers replay, so non-deterministic work must go inside `restate.Run` ([durable steps](https://docs.restate.dev/develop/go/durable-steps)).

**Data-defined workflows.** The only official example is a TypeScript executor, archived in January 2024 ([example](https://github.com/restatedev/example-dynamic-workflow-executor)).

**Exit.** A SQL introspection API exposes invocations, journals and state, but there is no export tool ([introspection](https://docs.restate.dev/services/introspection)).

An independent author finds it much lighter to run than Temporal ([dev.to](https://dev.to/andriiboyko/restates-single-binary-vs-temporals-cluster-when-the-lighter-engine-wins-3635)).

## DBOS Transact Go

**Versions.** v1.10.0 is Latest. v1.9.0 pins the library to Go 1.26 ([releases](https://github.com/dbos-inc/dbos-transact-golang/releases)). Go reached 1.0.0 on 31 July 2026, much later than the Python and TypeScript lines ([revisit.tech](https://revisit.tech/blog/durable-execution-in-2026-revisit-temporal-restate-and-dbos-before-you-hand-roll-retries-sagas-and-cron-jobs/)).

**License and paid parts.** The core is MIT. A proprietary Enterprise extension holds three relevant features: suspending workflows during long waits, auto-upgrading in-flight workflows, and retention ([Enterprise](https://docs.dbos.dev/explanations/transact-enterprise)). DBOS Pro costs $99/month ([pricing](https://www.dbos.dev/dbos-pricing)). Conductor, the management console, needs a paid key for production ([license](https://www.dbos.dev/conductor-license)). A self-hosted Conductor exits if it cannot reach cloud.dbos.dev at startup ([self-hosting](https://docs.dbos.dev/conductor/self-hosting/hosting-conductor)).

**What self-hosting takes.** Nothing beyond your process. A single server recovers its interrupted runs on restart ([recovery](https://docs.dbos.dev/production/workflow-recovery)). SQLite works through an optional pure-Go driver ([configuration](https://docs.dbos.dev/golang/reference/configuration)).

**Waiting a day.** `Recv` with a durable timeout waits through restarts ([README](https://github.com/dbos-inc/dbos-transact-golang)). Messages are persisted, so a successful `Send` from your HTTP handler will be received ([communication](https://docs.dbos.dev/golang/tutorials/workflow-communication)). In the free library, each waiting run stays in memory as a goroutine ([tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)). That is harmless at small scale.

**Code rules and upgrades.** Workflows must call the same steps in the same order ([tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)). By default, a process recovers only runs whose version hash matches its own code ([upgrading](https://docs.dbos.dev/golang/tutorials/upgrading-workflows)).

An independent drill used DBOS Python 3.2.0 on Postgres 18.6, so it was not the Go library. After a breaking deploy, the old run sat PENDING with no error. With one generic step function, a newly inserted step silently returned another step's recorded result ([revisit.tech](https://revisit.tech/blog/durable-execution-in-2026-revisit-temporal-restate-and-dbos-before-you-hand-roll-retries-sagas-and-cron-jobs/)). An interpreter is exactly a generic step function, so give each step a distinct name.

**Data-defined workflows.** DBOS documents no feature for this. Workflows are Go functions registered before launch ([reference](https://docs.dbos.dev/golang/reference/workflows-steps)), so a data-defined kernel would be one interpreter workflow.

**Exit.** System tables are documented and readable ([FAQ](https://docs.dbos.dev/faq)). Errors are stored with Go's gob encoding ([reference](https://docs.dbos.dev/golang/reference/workflows-steps)).

**Footprint.** The same drill measured 72 MiB resident memory for a DBOS app process. The Temporal dev server used 127–177 MiB and single-node Restate 294 MiB ([revisit.tech](https://revisit.tech/blog/durable-execution-in-2026-revisit-temporal-restate-and-dbos-before-you-hand-roll-retries-sagas-and-cron-jobs/)).

## A hand-written SQLite journal

**Settings.** WAL mode allows readers alongside "only one writer at a time" ([WAL](https://www.sqlite.org/wal.html)). With `synchronous=NORMAL`, a committed transaction can roll back after a power loss. `synchronous=FULL` syncs the WAL after every commit, which makes commits durable across power loss ([PRAGMA](https://www.sqlite.org/pragma.html#pragma_synchronous)). Use FULL so a recorded human answer is never lost.

A consultant's Python measurement found about 1,000 durable commits per second with FULL, regardless of worker count ([Alonso](https://www.pedroalonso.net/blog/durable-llm-workflows-sqlite/)). That is far above what human-paced runs need.

**Drivers.**
- **modernc.org/sqlite v1.63.0** is pure Go. You must pin the exact modernc.org/libc version it uses ([pkg.go.dev](https://pkg.go.dev/modernc.org/sqlite)). Its maintainers measure it at 1.3–2.0x native CPU time on CPU-bound work, and they say I/O-bound work is dominated by the OS.
- **mattn/go-sqlite3** requires cgo and gcc ([README](https://github.com/mattn/go-sqlite3)).
- **ncruces/go-sqlite3** is cgo-free via Wasm and uses more memory ([README](https://github.com/ncruces/go-sqlite3)). It recently fixed WAL corruption bugs ([releases](https://github.com/ncruces/go-sqlite3/releases)).

An independent benchmark found no clear winner among the drivers ([go-sqlite-bench](https://github.com/cvilsmeier/go-sqlite-bench)).

**Backup.** Litestream v0.5.18 (3 Nov 2026) supports Linux and macOS ([releases](https://github.com/benbjohnson/litestream/releases)). It replicates asynchronously, about once per second by default, and needs a `busy_timeout` such as 5000 ms ([tips](https://litestream.io/tips/)). It is a backup, not a replica.

**Effort and failure modes.** Reported sizes are under 200 lines of Python ([Alonso](https://www.pedroalonso.net/blog/durable-llm-workflows-sqlite/)) and "a few hundred lines of Python" from a team that left DBOS over its paid UI ([HN](https://news.ycombinator.com/item?id=47160065)). A Java proof of concept aimed at under 1,000 lines.

Its author names two risks. A crash between a step's side effect and its log entry re-runs the step, so steps need idempotency keys. And you need a strategy for evolving definitions under runs that last days ([Morling](https://www.morling.dev/blog/building-durable-execution-engine-with-sqlite/)). The counter-view: "don't reinvent the wheel" ([HN](https://news.ycombinator.com/item?id=48326802)).

**Code to borrow.** cschleiden/go-workflows has a SQLite backend, timers and signals. It is MIT-licensed but pre-release, with no versioning support ([docs](https://cschleiden.github.io/go-workflows/), [repo](https://github.com/cschleiden/go-workflows)).

## Recommendation

Build the journal yourself. Three reasons drive this.

1. **Data-defined workflows remove the main reason to adopt an engine.** Engines exist to make arbitrary Go code durable through replay. Your interpreter can store each run's current node, step results and pending waits as rows. Then there are no determinism rules to obey.
2. **The hard problem remains yours in every option.** That problem is evolving a definition while a run waits a day. Temporal leaves DSL update semantics to you. Restate pins runs to old deployments. DBOS can strand mismatched runs silently.
3. **Cost and lock-in are lowest.** There is no extra process and no license question. Upgrades are only driver bumps.

**Concrete steps:**
1. Open SQLite with WAL mode, `synchronous=FULL`, `busy_timeout=5000` and a single writer connection. Use modernc for a pure-Go build, with libc pinned, or mattn if cgo is fine.
2. Create four tables:
   - `runs`: id, definition id, a copy of the definition, status, current node.
   - `steps`: run id, step key, result. Write each result in the same transaction as the run's state change.
   - `waits`: run id, key, deadline, answer.
   - `outbox`: side effects tied to idempotency keys.
3. Store the definition copy on each run, so a waiting run finishes on the definition it started with.
4. On startup and on a ticker, resume runs whose wait has an answer or whose deadline has passed.
5. Run Litestream to object storage, and accept up to about a second of loss on host failure.

**What would change this:**
- If you prefer not to own recovery and timer code, use DBOS Go on SQLite. Give each step a distinct name, and watch for runs stuck PENDING after deploys.
- If you need several processes, high availability, or a ready-made UI, Restate is the lighter server. Check the BSL terms and its memory needs first.
- Choose Temporal only if you are ready to run Postgres, a visibility store and staged upgrades.

## What is uncertain

- No source gives Go-specific lines of code, effort or bug history for a hand-written journal. The figures come from Python and Java.
- No source measured how hard restart-safe durable timers are to get right. One author calls them a scheduler you would reinvent; others use simple stored deadlines.
- Neither Temporal nor Restate publishes minimum hardware for a small single node.
- Whether the Restate Go SDK 1.x officially supports server 1.8.x is not stated. Its compatibility table stops at 1.7.
- DBOS sources conflict on whether a free self-hosted Conductor license is allowed in production.
- DBOS does not say whether SQLite is recommended for Go in production. No Go production reports were found, and the independent drill used Python.
- No source documents a self-hosted Temporal timer limit, or a cap on total Restate journal length.
- Several release dates (DBOS Go, Restate Go SDK, mattn and ncruces) appear without a year on their pages. 2026 is inferred.
- No independent long-term report from a solo operator exists for any of the three engines.
