# Temporal, Restate, DBOS or a hand-written SQLite journal for a one-person Go workflow kernel

**Summary.** For one person running a Go kernel whose workflows are data, I recommend a hand-written SQLite journal, with DBOS for Go as the planned fallback. Temporal is the most expensive to self-host. It needs a separate server and a production database (SQLite is [for development and testing only](https://docs.temporal.io/self-hosted-guide/persistence)), Elasticsearch is [recommended for visibility](https://docs.temporal.io/self-hosted-guide/persistence), and its determinism rules still apply to your interpreter. Restate runs as [one binary](https://docs.restate.dev/get-restate), but it is under the BSL, and its docs [advise against handlers that run for days](https://docs.restate.dev/services/versioning). DBOS is an [MIT-licensed library](https://github.com/dbos-inc/dbos-transact-golang) that can [use SQLite](https://docs.dbos.dev/golang/reference/configuration), so it locks you in the least of the three. It was still [pre-1.0 in July 2026](https://dbos.dev/blog/new-in-dbos-july-2026). Because your workflows are data, the kernel already interprets them. Code replay, the main thing these engines sell, is mostly something you don't need.

## The workload

Three facts about the kernel drive the comparison:

- **One operator.** Every extra process, database and upgrade path is work for the same person who writes the kernel.
- **Workflows are data.** The kernel reads a definition (a step graph) and runs it. Durable-execution engines exist mainly so that ordinary *code* can be replayed safely after a crash. An interpreter can save "run R is at step N with state S" directly and never replay anything.
- **Waits of a day or more for a person.** The engine has to hold a run that is suspended, consumes nothing, and can be resumed from outside. It also has to survive restarts and deploys during that wait.

The third point separates the options most sharply. A run that is parked for 24 hours will almost certainly be alive during a kernel upgrade.

## What each option costs to self-host

| | Temporal | Restate | DBOS (Go) | Hand-written SQLite journal |
|---|---|---|---|---|
| Processes you run | Temporal Server plus a separate UI server, [each runnable under systemd or Helm](https://docs.temporal.io/self-hosted-guide/deployment) | One self-contained [server binary](https://docs.restate.dev/get-restate) alongside your service | None beyond your binary; DBOS is a [library you `go get`](https://docs.dbos.dev/golang/programming-guide) | None beyond your binary |
| State store | Cassandra, PostgreSQL or MySQL; SQLite is ["only for development and testing"](https://docs.temporal.io/self-hosted-guide/persistence) | RocksDB under [`./restate-data`, which needs a persistent volume](https://docs.restate.dev/server/) | Postgres by default; SQLite through [one blank import of a pure-Go driver](https://docs.dbos.dev/golang/reference/configuration) | One SQLite file in [WAL mode, single writer, same host only](https://www.sqlite.org/wal.html) |
| Search/visibility | Elasticsearch [recommended for production](https://docs.temporal.io/self-hosted-guide/persistence); SQL visibility works from 1.20 | Built in | Rows in the system database | Your own SQL queries |
| Upgrade burden | [Upgrade sequentially, no skipped minor versions, load-test first](https://docs.temporal.io/self-hosted-guide/production-checklist) | Server and SDK must match; Go SDK 1.0 needs [server ≥ 1.3](https://github.com/restatedev/sdk-go) | Bump a Go module; the schema [migrates itself unless you disable it](https://docs.dbos.dev/golang/reference/configuration) | Your own migrations |
| Backup | Back up the database | [Snapshots to S3/GCS/Azure, optional for a single node](https://docs.restate.dev/server/snapshots) | Back up Postgres or the SQLite file | [Litestream](https://litestream.io/how-it-works/) or file copies |
| Licence | [MIT](https://github.com/temporalio/temporal) | Server under [BSL, converting to Apache 2.0 four years after each release](https://raw.githubusercontent.com/restatedev/restate/main/LICENSE); SDKs MIT | Library [MIT](https://github.com/dbos-inc/dbos-transact-golang); Conductor console [proprietary, needs a production licence key](https://docs.dbos.dev/production/hosting-conductor) | Yours |
| Operator UI | Temporal Web UI | Built-in UI/CLI | Conductor (paid for production) or none | Whatever you build |

### Temporal

Temporal is the heaviest option. The default Docker Compose deployment runs [PostgreSQL, Elasticsearch, the frontend on port 7233 and the UI on 8080](https://docs.temporal.io/self-hosted-guide/deployment). The docs say to [treat Temporal hosts like a database and keep them off the public internet](https://docs.temporal.io/self-hosted-guide/deployment), and self-hosted Temporal has [no RBAC or audit logging out of the box](https://docs.temporal.io/self-hosted-guide/production-checklist). The one-binary shortcut, `temporal server start-dev --db-filename`, does persist state. The CLI reference, however, flags it as [not for production](https://docs.temporal.io/cli/server). A community thread adds that SQLite [only supports a single process, which rules out scaling Temporal's services out](https://community.temporal.io/t/what-are-the-shortcomings-of-running-temporal-with-sqlite-in-production-for-small-scale-use-cases/18257). In short, a supported Temporal setup means running Postgres, and probably Elasticsearch, for a system that has one user.

### Restate

Restate is the lightest *server*: one Rust binary, no external dependencies. On a single node, ["the durability of the disk defines how durable Restate is"](https://docs.restate.dev/server/), and the server fsyncs committed data before acknowledging. Snapshots to object storage are [optional for single-node deployments](https://docs.restate.dev/server/snapshots). The operational cost is low: you run a second process next to the kernel and keep its data directory on a real disk.

### DBOS

DBOS adds the least to run. It runs inside your process and stores workflows as [rows in a database you already own](https://dbos.dev/blog/why-workflows-should-be-postgres-rows). Its SQLite backend means it can share the kernel's file. The caveats concern maturity, not operations. The Go library was at v0.19 in July 2026 and described as ["another major step toward the v1.0 release"](https://dbos.dev/blog/new-in-dbos-july-2026). The Python docs [do not recommend SQLite for production](https://docs.dbos.dev/python/tutorials/database-connection).

### Hand-written SQLite journal

The journal has almost no infrastructure. The kernel owns one file. Set `synchronous=FULL` so that [every commit survives power loss](https://www.sqlite.org/wal.html), and keep the file off network filesystems, because [WAL does not work over them](https://www.sqlite.org/wal.html). For off-host backup, Litestream ships WAL pages to object storage. Its replication is [asynchronous, and restore points are coarse](https://litestream.io/how-it-works/), so a disaster can lose the last few seconds. The real cost is code you write and must get right, covered below.

## What each option locks you into

**Temporal: the programming model.** The code is MIT-licensed, so the server itself carries no licence risk. The commitment is the deterministic-workflow model. Workflow code must use [Temporal's own coroutines and selectors instead of goroutines and `select`](https://pkg.go.dev/github.com/temporalio/samples-go). Changing workflow code can cause non-determinism failures on replay, which you patch with [`workflow.GetVersion()` until old executions leave retention](https://docs.temporal.io/develop/go/versioning). Workflows-as-data does not get you out of this. In Temporal's own [DSL sample](https://pkg.go.dev/github.com/temporalio/samples-go), the YAML interpreter *is* the workflow code. Every change to the interpreter is therefore a versioning event for every run parked on a human. In-flight histories also only exist in Temporal's format, so leaving means draining runs, not migrating them. The exit route is Temporal Cloud, which keeps you on the same model.

**Restate: licence and deployment pinning.** The server's BSL grant forbids offering it as ["a Public Restate Platform Service"](https://raw.githubusercontent.com/restatedev/restate/main/LICENSE). That is harmless for an internal kernel, but it is not open source. Each release becomes Apache 2.0 four years after it ships. The deeper commitment is the versioning model. Deployments are immutable and [in-flight invocations stay pinned to the deployment they started on](https://docs.restate.dev/services/versioning). Removing an old deployment early with `--force` ["might break in-flight invocations"](https://docs.restate.dev/services/versioning). The docs explicitly advise avoiding "long-running handlers (days or months)" and suggest splitting work with delayed calls. Restate 1.5 added a way to [resume a paused invocation on a different deployment](https://restate.dev/blog/announcing-restate-1-5), which makes this easier but is still Restate-specific. Your run state lives in Restate's RocksDB, which only Restate reads.

**DBOS: the least lock-in of the three engines.** The library is MIT-licensed, and state is ordinary tables in Postgres or SQLite that you can query and, if necessary, migrate yourself. The commercial pull is the operator tooling. Self-hosted Conductor needs [a DBOS licence key for production](https://docs.dbos.dev/production/hosting-conductor), and its [pricing is sales-led](https://dbos.dev/pricing). The configuration reference also lists enterprise features, among them "suspend mode", that need [a separate `dbos-enterprise-go` module](https://docs.dbos.dev/golang/reference/configuration). Pre-1.0 API churn is a smaller, short-term form of lock-in.

**Hand-written journal: only your own schema.** You are tied only to tables you designed. The risk is the opposite of lock-in: no one else has tested your recovery code.

## The day-long human wait in each option

| | Primitive | Behaviour while waiting |
|---|---|---|
| Temporal | Signals plus a durable timer | The run is parked server-side, and its history persists in the database |
| Restate | [Awakeables or named workflow promises](https://docs.restate.dev/develop/go/awakeables), resolved by handler or HTTP; add a durable timer for timeouts | The handler suspends, but stays pinned to its deployment for the whole day |
| DBOS | [`Recv` with a timeout; `WithRecvSuspend()` frees resources while waiting](https://docs.dbos.dev/golang/tutorials/workflow-communication); `Send` is persisted | DBOS's own example waits seven days; recovery behaviour under suspend is not fully documented |
| SQLite journal | A `waits` row (run ID, token, deadline) plus a timer loop | Nothing runs; the answer is an `UPDATE` followed by a wake-up |

All four can do this. In an interpreter, a human wait is a state, not a blocked call: "run R is at step `approve`, waiting for token T, until deadline D." That state fits in one row. It doesn't need a suspended coroutine whose resumption depends on replaying the exact code that created it.

## Why workflows-as-data changes the answer

Temporal, Restate and DBOS all record the results of steps so that *imperative code* can be re-run after a crash and land in the same place. That is a hard problem, and it is why they have determinism rules, version markers and deployment pinning. Your kernel doesn't have that problem in the same form:

- **The program counter is data.** The interpreter can write `(run_id, step_id, status, output)` after each step and resume from the last completed step. Nothing is replayed, so there are no non-determinism errors.
- **Versioning becomes pinning a definition.** Store `definition_id` and `definition_version` on each run when it starts. A run parked for a day finishes on the definition it started with. A new kernel binary only has to keep reading old definition versions, which is ordinary schema compatibility, not replay compatibility.
- **The difficult parts that remain are small and well known:** a lease so that two kernel processes never run the same step, at-least-once side effects with an idempotency key per `(run_id, step_id)`, a timer table polled by deadline, and crash recovery that re-queues steps marked `running` whose lease has expired. SQLite's single-writer WAL model ([one writer at a time, readers unblocked](https://www.sqlite.org/wal.html)) suits a single kernel process.

YAGNI favours building this small part over adopting an engine whose main feature solves a problem the design has already avoided. This is a judgement about this design, not a measured result.

## Recommendation

**Build the hand-written SQLite journal, and keep DBOS for Go as the planned fallback.**

1. **Schema:** `runs`, `steps` (journal), `waits` (human tokens and deadlines), `timers`, all in one WAL-mode file with `synchronous=FULL`, on local disk.
2. **Process model:** one kernel process that owns the writes, with a lease column for safety.
3. **Backup:** Litestream to object storage. Accept that its [asynchronous replication](https://litestream.io/how-it-works/) can lose the last few seconds in a disaster, and make human answers idempotent so they can be resubmitted.
4. **Versioning:** runs pin a definition version. Old definitions are never edited in place.
5. **Exit criteria:** move to DBOS if you need more than one kernel process writing, queues with rate limits, or an operator console. DBOS stays a library, can [use SQLite or Postgres](https://docs.dbos.dev/golang/reference/configuration), and keeps its state in tables you can inspect, so the move would be another library and schema in the same process, not new infrastructure. Its [dynamic queues and transactional datasources](https://dbos.dev/blog/new-in-dbos-july-2026) are the features you would be adopting.

I would not pick Restate for this workload. Its single binary is attractive, but its own docs advise against handlers that wait for days, and its state format and BSL server are the hardest to leave. I would not pick Temporal for one operator. It means a production database, likely Elasticsearch, sequential upgrades, and determinism rules imposed on an interpreter that otherwise wouldn't need them. Temporal makes sense when many teams write workflow *code*, which is not this situation.

## What is uncertain

- **DBOS SQLite in production.** The Go configuration reference documents SQLite without production caveats, while the [Python docs advise against it](https://docs.dbos.dev/python/tutorials/database-connection). No Go-specific guidance settles this.
- **DBOS suspend mode.** The communication tutorial documents `WithRecvSuspend()`, but the configuration reference lists "suspend mode" among [enterprise features](https://docs.dbos.dev/golang/reference/configuration). Which waits need the paid module is unclear. So is whether a pending `Recv` keeps its original deadline after a restart; the [tutorial doesn't say](https://docs.dbos.dev/golang/tutorials/workflow-communication).
- **DBOS 1.0 timing and API stability.** As of July 2026 the library was at v0.19 with no v1.0 date announced.
- **Restate retention and long waits.** The versioning docs advise against multi-day handlers, but none of the pages found say whether a workflow promise held for a day carries the same pinning risk. They also give no limits on journal size or retention for long waits.
- **Restate snapshot scope.** One version of the snapshot docs describes snapshots as limited to single-node deployments, which contradicts other pages that call them required for clusters.
- **Real resource footprints.** None of the sources give memory or CPU figures for a minimal Temporal, Restate or DBOS deployment, so the cost comparison is about how many components and how much operational work, not hardware spend.
- **How much code the journal needs.** No source measures how much code a correct hand-written journal takes, including leases, timers, idempotency and recovery tests. The recommendation assumes it stays small because the workflows are data. That assumption is untested.
- **Litestream's data-loss window.** Its docs describe replication as asynchronous but give no figure for how much recent data a disaster can lose.
