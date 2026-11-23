# Durable kernel options trade operations burden for ownership

For a small self-hosted Go workflow kernel, the five options sit on a single axis: how much infrastructure you run versus how much durability logic you own. Temporal is the most mature and the heaviest to operate. Restate is a single Rust binary with its own log, but its Go SDK is young and its server is source-available (BSL 1.1), not open source. DBOS is an MIT Go library that needs only Postgres, but it has no documented in-place patching story and recovers only workflows whose application version matches. The Go libraries are either queue-shaped (River) or replay-shaped (go-workflows), and both have unclear maturity for durable execution. A hand-written journal has zero license or vendor exposure, but you build and test every crash boundary yourself. Every replay-based option (Temporal, Restate, go-workflows, and any hand-written replay journal) imposes the same determinism discipline, so migrating between them means rewriting orchestration code, not swapping infrastructure. Almost all comparative evidence is vendor-authored; I found no independent benchmark, and the Restate and DBOS Go production track records are essentially undocumented in public sources. The decision therefore turns on project constraints (ops capacity, how often in-flight workflow logic changes, whether the kernel is ever offered to third parties) more than on feature checklists.

## The options at a glance

The table summarizes the findings developed in the per-option sections below, where the sources are cited. "In-flight change" means how you modify logic for workflows already running, which matters most for approval gates that wait days.

| | Temporal | Restate | DBOS Transact (Go) | Go libraries (River, go-workflows) | Hand-written journal |
|---|---|---|---|---|---|
| Runtime shape | Server cluster (Frontend, History, Matching, Worker) plus your workers | Single Rust server binary plus your HTTP service endpoints | In-process library, no server | In-process library | In-process code you own |
| Storage you operate | Cassandra, MySQL, PostgreSQL (SQLite listed, dev-grade), optional Elasticsearch | Local disk (single node); cluster adds object store (S3) for snapshots | Postgres (SQLite is a dev/test option) | River: Postgres, SQLite "preliminary". go-workflows: SQLite, MySQL, Postgres, Redis | SQLite or Postgres |
| Self-host cost | Highest: multi-service server, DB and visibility HA, upgrades every ~2 weeks, you build RBAC/audit | Moderate: one binary; HA needs 3-node cluster, S3, operator | Lowest: Postgres you already run | Low: Postgres or SQLite | Low infra, high engineering and test burden |
| License | MIT server (SDK Apache 2.0, per a comparison page) | BSL 1.1, converts to Apache 2.0 four years after release; no "Public Restate Platform Service" | MIT; Conductor is proprietary | River MPL-2.0; go-workflows MIT | Yours |
| In-flight change | `GetVersion` markers, copy-as-new-workflow, or Worker Versioning | Immutable deployments pinned per invocation; old endpoints must stay up | Version-hash match; blue-green, no patch API documented | go-workflows: determinism rules; River: job-level | Whatever you design |
| Days-long human waits | Durable Sleep/Await, signals, updates; watch the 51,200-event cap | Awakeables plus durable timers; no native awakeable timeout | Durable `Sleep`, `Send`/`Recv` with durable timeout | go-workflows: signals/timers; River: not a workflow wait primitive | Build a `due_at` timer table and a resume path |
| Lock-in | Programming model (determinism, versioning markers) | SDK model plus BSL terms | Light wrappers, but DBOS-internal schema | Library API and schema | None external; you own the maintenance |
| Evidence maturity | Highest, but failure reports are vendor-authored | Little independent production evidence | Go docs thinner than Python/TS; no independent Go case studies | River active but breaking-change-heavy; go-workflows version unclear | No public postmortems found |

## Temporal: the mature standard with the heaviest operating bill

Temporal Server is four internal services over a pluggable store. Frontend is the single client entry point, History holds the event history and mutable state, Matching dispatches task queues, and an internal Worker service runs maintenance workflows ([Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture)). Supported persistence is Cassandra, MySQL, PostgreSQL and SQLite, with Elasticsearch as the optional visibility component (same source); the architecture page does not say SQLite is production-grade, and production guidance does not mention it, so treat it as dev-only. The sharpest up-front decision is that **the history shard count is fixed at cluster build time**, and raising it means migrating to a new Temporal Service ([Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist)). I found no official shard-count recommendation, only unverified third-party figures.

The self-hosting bill is the main cost. The production checklist states that self-hosted Temporal ships **no RBAC or audit logging**, that releases can arrive as often as every two weeks with one-minor-at-a-time upgrades that can affect availability, and that old server versions are not guaranteed support ([Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist)). Hosts should be treated like a database and never exposed to the internet ([Deployment guide](https://docs.temporal.io/self-hosted-guide/deployment)). The Docker Compose default includes PostgreSQL and Elasticsearch, and the Helm charts connect to databases you supply (same source). A search snippet of the Helm README suggests only the server components are production-ready, which I could not confirm. Third-party sources disagree on whether Postgres alone suffices for visibility. Evidence on effort is vendor-skewed: Attentive reports eight engineering-months of maintenance in one year before moving to Temporal Cloud ([Attentive case study](https://temporal.io/resources/case-studies/attentive-migrates-temporal-cloud-infra-cost-savings), vendor-hosted, snippet only), and Datadog's talk abstract describes four-plus years of self-hosting and company-wide outages without detail ([Datadog talk](https://temporal.io/in-use/surviving-the-challenges-of-self-hosting-temporal-at-datadog)). Counter-evidence exists: a snippet-only Loop engineering post claims over 60% lower cost per billable action after self-hosting ([Loop](https://www.loop.com/engineering-blog/temporal-at-loop---evolution-and-scaling)). Temporal Cloud is the alternative to self-hosting: Actions cost $50 per million for the first 5M, falling to $25 per million at 100M-200M, with storage and support charges and a 2x multiplier for HA estimates ([Temporal Cloud pricing](https://docs.temporal.io/cloud/pricing); the page shows no effective date).

On the programming side, workflow code must be deterministic, with side effects in activities. Changing live workflows needs `workflow.GetVersion` markers that persist until all older executions leave retention, or copying the workflow under a new name, or Worker Versioning ([Go versioning](https://docs.temporal.io/develop/go/workflows/versioning)). The SDK's runtime check is explicitly "not thorough", so replay testing is expected (same source). The older experimental Worker Versioning method was scheduled for removal in March 2026, so the current API needs checking. The human-in-the-loop primitives are strong: durable signals, read-only queries, and updates with validators that return a value and can block on timers or activities ([Go message passing](https://docs.temporal.io/develop/go/message-passing)). The binding limit is that a single execution has a **hard cap of 51,200 events or 50 MB**, with warnings at 10,240 events or 10 MB, plus 2,000 pending activities, child workflows, signals and cancel requests per type ([Workflow execution limits](https://docs.temporal.io/workflow-execution/limits)). A days-long gate waiting on one signal costs few events, but gates that take many messages need Continue-As-New, and signals must be drained before it or they are lost (message-passing page). EvenUp (a vendor-published customer story) also reports workflow-task stalls when CPU-heavy work inside workflow code saturated cache slots ([Temporal blog, EvenUp](https://temporal.io/blog/when-running-your-own-orchestrator-isnt-worth-it-anymore-and-why-evenup)).

Lock-in is not licensing, since the server is MIT, but the programming model. The portable asset is the activity code and the domain logic behind it; the workflow functions, signal/update handlers and version markers get rewritten for any alternative. I found no independent source measuring that migration effort.

## Restate: one binary, a young Go SDK, and a source-available license

Restate is a Rust server (inferred from the repo's `Cargo.toml`) that ships as a single binary and owns a durable replicated log, a RocksDB cache of materialized state rebuildable from the log, and a Raft-based metadata store ([Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)). Your code runs as separate HTTP service endpoints that Restate calls after registration; each code version is an immutable deployment, and in-flight requests stay pinned to the deployment they started on ([Service versioning](https://docs.restate.dev/services/versioning.md)). There is no external database to run, which is the main contrast with Temporal ([Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/), vendor-affiliated).

A single node is durable on a persistent volume, fsyncing before acknowledging, but offers no HA, and a crash means a short unavailability window rather than data loss. HA and horizontal scaling need a cluster, which requires snapshots to object storage (S3 supported; MinIO for snapshots only; GCS and Azure "coming soon"), and the partition count set at provisioning caps cluster size ([Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)). Restate recommends its Kubernetes operator on managed Kubernetes ([Kubernetes docs](https://docs.restate.dev/server/deploy/kubernetes.md), via search summary). The cost is therefore engineering time, not license fees, plus one operational coupling: **old endpoints must stay reachable until their in-flight invocations drain**, so a "wait up to 30 days for approval" flow becomes a deployment-retention policy, and the docs recommend chunking long handlers with delayed calls ([Service versioning](https://docs.restate.dev/services/versioning.md)). One third-party comparison says self-hosted Restate expects you to supply proxy and network controls around ingress and admin access ([Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)); treat that as an anecdote to verify.

The Go SDK covers the needed primitives: `ctx.Run` for non-deterministic work, awakeables resolved from other handlers or over HTTP, `restate.Sleep` with "no hard limit on how long you can sleep", keyed Virtual Objects and workflows ([Go awakeables](https://docs.restate.dev/develop/go/awakeables.md); [Go durable timers](https://docs.restate.dev/develop/go/durable-timers.md)). Awakeables have no native timeout, so an approval-with-deadline gate is built from `restate.After` and `WaitFirst`, and an awakeable awaited inside an exclusive Virtual Object handler queues every other call to that object (same sources). There is no native cron. Changing a handler in place yields an `RT0016` journal mismatch, and recovery from a stuck invocation is to register a new deployment, pause and resume ([Service versioning](https://docs.restate.dev/services/versioning.md)). Go SDK maturity is the soft spot: pkg.go.dev shows v0.9 and v0.10 ([pkg.go.dev](https://pkg.go.dev/github.com/restatedev/sdk-go@v0.10.0)), a 2024 release post described Go as being iterated on ([Restate 1.1.0](https://restate.dev/blog/restate-1.1.0-and-multiple-sdks-released)), and the current latest version was not confirmed.

Licensing needs care. The repo LICENSE is **BSL 1.1** with a Change Date four years after release to Apache 2.0, and the Additional Use Grant prohibits offering a "Public Restate Platform Service" to third parties ([LICENSE](https://raw.githubusercontent.com/restatedev/restate/main/LICENSE)). Restate's pricing page calls self-hosting "open source under a permissive license" ([pricing](https://restate.dev/pricing)), which conflicts with that; the LICENSE governs. Internal use is unaffected; the restriction matters only if the kernel itself becomes a hosted service for others. This is a reading of the license text, not legal advice. Restate Cloud has a free tier of 100k actions per month, with usage-based pricing beyond that whose dollar figures I did not capture. The largest evidence gap is independent production reports: I found no named production users, case studies or incident history, only vendor material and opinion guides calling Temporal more battle-tested ([PkgPulse](https://www.pkgpulse.com/guides/temporal-vs-restate-vs-windmill-durable-workflow-2026), secondary).

## DBOS: the closest thing to a managed Postgres journal

DBOS Transact is an in-process library (Python, TypeScript, Go, Java) that checkpoints workflow and step state to a system database, with no separate orchestration server ([DBOS Transact](https://dbos.dev/dbos-transact)). The Go SDK is MIT-licensed, and the guide describes recovery resuming "from its last completed step" ([Go programming guide](https://docs.dbos.dev/golang/programming-guide)). The vendor's failure model is that "the only point of failure in DBOS is Postgres" and it claims about 1-2 ms checkpoint overhead per step ([DBOS vs Temporal](https://docs.dbos.dev/explanations/comparing-temporal)); both are vendor statements, and I did not verify the benchmark. Read the first as a statement that Postgres availability, backup and HA become your problem. SQLite is accepted via a `sqlite:` URL ([Go README](https://github.com/dbos-inc/dbos-transact-golang)), but the vendor's Python docs frame it as prototyping and testing, so treat it as non-production unless Go docs say otherwise.

Cost to self-host is Postgres operations plus engineering time. The paid surface is Conductor, a proprietary management console with RBAC, alerting and similar features. Self-hosted Conductor needs a license key for production and is sales-quoted under Enterprise ([DBOS pricing](https://dbos.dev/pricing); [dbosdev/conductor](https://hub.docker.com/r/dbosdev/conductor)). The OSS library does not need it, but without it you build your own console and alerting. Hosted tiers are Pro at $99 per month and Teams at $499 per month, billed per checkpoint (each workflow invocation and each step is one), which matters for the hosted offering, not for OSS self-hosting ([DBOS pricing](https://dbos.dev/pricing)).

The Go primitives map well to the approval-gate pattern: `dbos.Sleep` stores its wake-up time durably and has no stated duration limit ([Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)), and `Send`/`Recv` provide durable notifications with a durable timeout (the README example uses 48 hours), plus queues with concurrency limits, rate limiting and deduplication ([Go README](https://github.com/dbos-inc/dbos-transact-golang)). I did not confirm the Go `Recv` timeout signature in the Go tutorial itself. The main weakness is versioning: **no patch API is documented in the Go docs**. `ApplicationVersion` defaults to a hash of the workflow source, DBOS recovers only workflows whose version matches the running application, and the guidance is blue-green, keeping old-version processes running until `ListWorkflows` shows old workflows complete ([Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)). For a kernel that edits approval-gate logic often, that is the principal day-two constraint. Step side effects around a crash are at-least-once by the checkpoint model (my inference; the docs fetched do not state it), so idempotency keys on external calls remain necessary.

Lock-in is light in code (annotated Go functions with `dbos.` wrappers) and moderate in data: state is in your own Postgres and SQL-queryable, but the schema is DBOS-internal and I found no stability guarantees for it. Maturity is under-evidenced: the repo showed 873 stars, the upgrading guide indicates v1.x, and pkg.go.dev showed an outdated v0.5.6-beta, so the current release status is unclear. Most positive claims come from the vendor; I found no independent Go production case studies. A Go-specific design note records that cancellation is cooperative, checked when entering each new step, and that they switched from gob to JSON encoding ([DBOS blog](https://www.dbos.dev/blog/how-we-built-golang-native-durable-execution)).

## Go libraries: River is a queue, go-workflows is a replay engine

The candidates are not interchangeable. **River** is a Postgres-first job queue whose central idea is transactional enqueue, so a job exists only if the surrounding transaction commits ([Brandur, River](https://brandur.org/river)). It added a SQLite driver in 0.23.0, which its own changelog calls "preliminary" with "minimal real world vetting". It is MPL-2.0, ships frequent releases (0.48.0 through 0.51.2 between 2026-09-30 and 2026-11-09), and includes breaking changes, such as 0.50.0 disallowing nested resumable steps ([River CHANGELOG](https://github.com/riverqueue/river/blob/master/CHANGELOG.md)). It has resumable steps but is a queue, not a journaled workflow engine with durable multi-day waits and replay. Brandur also notes that long-running transactions cause bloat and slow job locking ([Brandur](https://brandur.org/river)).

**go-workflows** follows the Temporal/Cadence model: deterministic workflow code (no `select`, no map iteration), activities executed once with persisted results, and storage in memory, SQLite, MySQL, PostgreSQL or Redis, under MIT ([README](https://github.com/cschleiden/go-workflows)). It is the closest embeddable analogue to Temporal's semantics. Its maturity is the open question: the README makes no stability claim, the fetched Releases section was empty, and sources conflict on version (v1.2.0 on pkg.go.dev, v0.15.0 on Kandi). Anything in my notes about smaller single-process libraries (Cord, Tempolite, Romancy, rerun, durex) is snippet-only and unverified for license, activity and maturity, and I do not rely on it here.

The other names are platforms, not embeddable libraries. Hatchet is a Postgres-backed server plus workers (MIT per the repo, though one aggregator says Apache 2.0) ([Hatchet](https://github.com/hatchet-dev/hatchet)). Inngest's server is under SSPL with delayed Apache 2.0 publication ([Inngest](https://github.com/inngest/inngest)). LittleHorse's server is AGPLv3 and effectively requires Kafka ([LittleHorse](https://github.com/littlehorse-enterprises/littlehorse)). Asynq is Redis-only and not a workflow engine ([Asynq](https://github.com/hibiken/asynq)), and goqite is a SQLite/Postgres message queue without a step journal ([goqite](https://github.com/maragudk/goqite)). For the embedded-in-our-binary requirement only River and go-workflows qualify, and they solve different halves of the problem. Lock-in for both is the library's API and schema, with the replay-determinism rules added for go-workflows.

## A hand-written journal: no vendor, but you own every crash boundary

Building the kernel yourself removes license, vendor and server exposure, and lets you shape versioning around your own workflow definitions. The sourced constraints are in the database, not the code. Postgres NOTIFY is transactional but a notification with no connected listener is simply not delivered, and the docs do not promise survival across a listener disconnect, so wakeups are hints and a polling sweep is required ([PostgreSQL NOTIFY docs](https://www.postgresql.org/docs/current/sql-notify.html)). The notification queue is about 8 GB, a session holding LISTEN in a long transaction blocks queue cleanup, and the payload limit is under 8000 bytes (same source). On SQLite, WAL allows one writer at a time, long read transactions can stop checkpoints so the WAL "will grow without bound", all processes must be on the same host, and a rare WAL corruption bug existed from 3.7.0 through 3.51.2 and was fixed in 3.51.3 ([SQLite WAL](https://www.sqlite.org/wal.html)). Together these imply a SQLite kernel is a single-node, single-host design, while Postgres gives multi-node claims at the cost of running Postgres. The usual building blocks (claim with leases, a `due_at` timer table, idempotency keys, an outbox, a recovery sweeper) are standard engineering patterns I did not source in this research. A replay-based design adds the determinism and versioning burden that Temporal documents at length. A state-row-per-step design avoids replay but gives up code-as-workflow. I found no published effort estimate for such a kernel, so any line count would be a guess.

The experience reports concern the long tail, not the first version. Hyperscience built its own engine for air-gapped on-prem customers, and regretted that supporting two engines doubled feature work and release testing, while concluding it was worthwhile for their situation ([Hyperscience](https://www.hyperscience.ai/?p=6141)). EvenUp, writing on Temporal's blog and so with a vendor interest, says its custom orchestrator consumed engineering time on stabilization, monitoring and scaling before it moved to Temporal ([Temporal blog, EvenUp](https://temporal.io/blog/when-running-your-own-orchestrator-isnt-worth-it-anymore-and-why-evenup)). The pain in both is operational surface and maintenance, not data-corruption incidents. I found no postmortem of a hand-rolled engine's double-execution or corruption failure, and absence of evidence here is not evidence of absence. Lock-in is nil externally, but the kernel's bus factor and test burden (killing the process at every step boundary and lease race) are fully yours.

## How far to trust the evidence

Three patterns limit the confidence of any ranking. First, the strongest operational criticisms of Temporal and the strongest "simplicity" claims for Restate and DBOS come from vendors or vendor-affiliated writers (Temporal's own blog and case studies, Restate's comparison pages, DBOS's comparison docs, Diagrid, Obelisk), each with an interest in the comparison's direction. Second, official docs I fetched are strong for Temporal, adequate for Restate, and thinner for DBOS Go; several Restate and DBOS claims rest on search summaries. Third, no independent benchmark covers Temporal, Restate and DBOS together, and the only performance figures are single-vendor tests. Items to verify directly before any commitment: Temporal's current Worker Versioning API and Postgres visibility status, Restate's Go SDK version and workflow APIs, DBOS's Go `Recv` timeout, versioning options and Conductor license text, and go-workflows' release status.

## Conclusion

The comparison changes the question from "which engine is best" to "which cost do we prefer to carry". Temporal and Restate move cost into server operations and (for Restate) deployment retention, DBOS and the Go libraries move it into Postgres operations plus a versioning discipline, and the hand-written journal moves it into your own test and maintenance surface. The in-flight change problem is the shared hard part: each option answers it differently (version markers, immutable pinned deployments, version-hash blue-green, or your own design), and it is the cost most likely to dominate if approval-gate logic keeps changing while workflows wait for days.

A second implication is that portability is mostly illusory across the replay-based engines, so the switching cost is roughly constant: activity and domain code carry over, orchestration code does not. That favors choosing the option with the best evidence for the next two years of operation over the option with the lowest theoretical lock-in, and it makes a small hands-on spike on the real approval-gate flow (crash injection, a code change mid-wait, a multi-day timer) more informative than any further desk research.

## Questions for the judge

1. How often will in-flight workflow logic change while instances are waiting days? This decides whether Temporal's version markers, Restate's pinned deployments (old endpoints kept alive), DBOS's version-hash blue-green or a custom design is tolerable.
2. Who operates the kernel, and is there existing Postgres expertise and HA? DBOS and a Postgres journal assume yes; Temporal assumes a team willing to run a multi-service server, a database, visibility storage and upgrades every few weeks.
3. Is the kernel ever offered as a hosted service to third parties, or embedded in a distributed product? That triggers Restate's BSL Additional Use Grant, DBOS Conductor licensing, and the SSPL/AGPL terms on Inngest and LittleHorse.
4. Must the kernel be single-binary and single-node (SQLite acceptable), or multi-node? SQLite is dev-grade in Temporal and DBOS, "preliminary" in River, and single-host by nature in WAL mode.
5. Does the project's design call for durable multi-day waits with deadlines as a core primitive? Temporal (with Continue-As-New awareness), Restate (awakeable plus timer) and DBOS (`Send`/`Recv` with timeout) cover it; River does not.
6. How much does ecosystem maturity and independent production evidence matter against operational simplicity? Temporal leads on the former, while Restate's and DBOS's Go SDKs lack independent track records.
7. Is a replay-determinism programming model acceptable for the people writing workflows, or does the project want step-level checkpointing without replay constraints? This separates Temporal, Restate and go-workflows from DBOS and a state-row journal.
8. Is a self-built console, alerting and RBAC acceptable? Temporal self-hosted has no RBAC or audit logging, and DBOS's equivalents sit in proprietary Conductor.
9. How much dependency churn can the project absorb? River's frequent breaking releases and the Restate Go SDK's pre-1.0 API weigh differently than Temporal's mature SDK.
10. Does the project's own design already imply a substrate (for example, a container or module runtime that executes each step) that makes one option's activity or endpoint model a natural or awkward fit?

---

## Judge's verdict: Hand-write the kernel as a persisted state machine, because Loom's workflow is data and none of the five options solves a problem Loom has

### Summary

The report compares engines on how they run durable code. Loom's kernel is not durable code. The topology is JSON, and `Next(topology, state, outcome)` is a pure function. Every step is a stateless `dagger api call` that returns an envelope. Context is rebuilt from the record each time. A wait is a status value in a table (MVP-work, "Starting material for the program design"; framework report, "One rule decides where durability starts"). In that shape, replay and determinism rules are nothing Loom has to live with, and nothing it can benefit from.

What the kernel needs is a `runs` table, an append-only `journal` table, a single-process loop, and a startup rule for steps found `running`. That is the "hand-written" option as the MVP doc already specifies it. It is not the "hand-written replay journal" the report prices. The report's axis ("how much infrastructure you run versus how much durability logic you own") misses this category. The cost lists it attaches to hand-written work (lease claims, `due_at` timer table, outbox, sweeper) mostly do not apply here (see "The hand-written option, priced for Loom" below).

### The hand-written option, priced for Loom

This is what the roadmap needs, and what it does not:

| Report's hand-written burden | Needed by Loom? |
|---|---|
| Claim with leases | Not in the MVP: one `serve` process. At milestone 3, only if the kernel runs as several replicas. The docs do not say it does. A `SELECT ... FOR UPDATE SKIP LOCKED` claim plus a lease column is the standard fix. |
| `due_at` timer table | No. Gates wait for an answer, and no doc gives a gate a deadline or timeout. Schedules arrive in milestone 5 as Triggers on the platform, which start runs. They are not a run-level timer. |
| LISTEN/NOTIFY wakeups | No. A human answers a gate. Polling every second costs nothing, so the report's NOTIFY caveats do not matter. |
| Idempotency keys | Not in the MVP. Milestone 2 needs them for side-effecting programs such as opening a PR. Every option needs them, because Temporal and DBOS activities are also at-least-once. No option removes this. |
| Outbox | Probably not. Gate cards in milestone 3 are rendered from the store by loom-frontend. |
| Recovery sweeper | A startup rule: `running` goes back to `ready`. This is the crash rule from MVP-work ADR 3. |
| Crash-injection tests | Yes. This is the real cost, and the doc under-specifies it (see weaknesses). |

One property matters more than the checklist. Principle 5, "Record, then act", requires that the journal is written before the run's state changes. With a hand-written kernel, the journal append and the `runs` update are one transaction in one SQLite or Postgres database. With any external engine you have two records of truth: the engine's history and Loom's journal. The journal must exist regardless. Milestone 1 stores it as OTLP-shaped records (Design, "Insight"). Milestones 2 and 4 depend on it for playback and for feedback tracing. Lab reads it after v1. So an engine adds a second journal and a dual-write problem. It replaces nothing.

### Per-option critique

**Temporal (rank last for the MVP, third for v1).**
- The cost: it needs a server cluster and a separate store, plus visibility storage in production. Locally it needs `start-dev` as a second long-lived process. That breaks principle 7 ("Boring tools. The Go standard library, SQLite and subprocesses") and the MVP scope ("runs locally on SQLite").
- The unused value: code-as-workflow with determinism. Loom has deliberately turned the workflow into data. Dropping `branch`, `parallel`, `race` and similar v0 vocabulary is the stated aim of "One rule decides where durability starts".
- Using it anyway: you would write one generic workflow that interprets the JSON, with the Dagger call as the activity. That workflow is the kernel loop, so Temporal would only be hosting a `for` loop that SQLite already hosts.
- The report's own cost points land hard for a product teams self-host. It has no RBAC or audit logging, and releases come about every two weeks. Each customer would run a Temporal cluster next to Postgres and a Dagger engine per project.
- Credit: the most mature option, and it has signals, updates and durable timers if gate semantics grow. It is the best escape hatch if the kernel becomes a burden (see the conditions below).

**Restate (rank fifth for the MVP, fourth for v1).**
- Your code runs as HTTP endpoints that Restate calls. Loom's units are Dagger subprocesses, so you would wrap `dagger api call` in a Go HTTP service.
- Its main design feature, immutable deployments pinned per invocation, solves a version problem that Loom solves with the module digest on the run. Its main operational constraint, keeping old endpoints up until in-flight invocations drain, would fight the Catalog's pinned commits.
- The server is BSL. Internal use is fine. Q3 explains why the license is a live concern for a product teams self-host.
- The Go SDK is v0.x and has no independent track record. That adds a second young dependency next to Dagger v1 beta, which has already broken the build once (MVP-work, "Known weak spots").

**DBOS (rank second in both).**
- This is the closest fit on shape: in-process, Postgres, MIT, SQLite accepted. If you wanted someone else's checkpointing, this is the pick.
- It still loses for three reasons.
  - Its recovery rule, resume only workflows whose application version hash matches, models the kernel as code. Loom's kernel is a loop over data.
  - Its SQLite mode is dev-grade, and the MVP is SQLite.
  - Its checkpoints are a second journal, in a DBOS-internal schema with no stability guarantee.
- In the MVP it adds a dependency to avoid about two hundred lines. In milestone 3 it is more plausible, because Postgres is already there. That is a reason to keep it ranked second and not a reason to adopt it.

**go-workflows (rank third for the MVP, fifth for v1).**
- It has the same replay-determinism cost as Temporal, in a smaller library of unclear maturity (v1.2.0 versus v0.15.0, per the report).
- It embeds, supports SQLite and Postgres, and is MIT. If you must borrow a replay engine in-process, it is the one. But Loom has no replay problem to borrow it for.

**River (rank last in both).**
- It is a queue, not a workflow engine. Transactional enqueue is nice, but Loom already has a status column.
- SQLite support is "preliminary", and the churn is high (breaking changes across 0.48 to 0.51 in about six weeks).
- The report says as much and I agree.

**Hand-written FSM journal (rank first in both).** The conditions and the weaknesses follow below.

### Questions for the judge

1. **How often does in-flight logic change while instances wait days?**
   - The docs do not say.
   - In the MVP, prompt iteration (step 4) happens inside Dagger functions. Those are never replayed, so no option's versioning problem is touched.
   - Topology edits are the only orchestration change. MVP-work cuts versioning from the MVP ("The module directory's digest is recorded with each run, nothing more") and brings the Catalog, which pins commits, in milestones 3 to 5.
   - **Assumption:** a run should continue on the topology it started with.
   - This exposes a design gap. The topology comes from the module's `workflow()` function. Nothing says the kernel stores it in the run. If it re-reads it from the module on each tick, an edited module changes a waiting run under its feet. The MVP weak spot "Nothing checks the hand-written topology" already hints at this, because the typo only fails after the overnight wait. Store the topology JSON on the `runs` row at `loom start`. It costs one column and removes the version problem the report spends most of its length on. This beats the version-marker, pinned-deployment and hash-blue-green approaches the report compares, because there is no replay to mismatch.
   - Resuming an old run still needs the old module source loadable by digest or commit. The docs do not guarantee that.

2. **Who operates it, and is there Postgres expertise?**
   - The docs do not say.
   - Postgres is already required at milestone 3 for the platform ("loom-platform on Kubernetes, with Postgres and one Dagger engine per project", Roadmap 3), so DBOS and the hand-written journal add no new infrastructure.
   - **Assumption:** a small team, and the MVP owner is one person (7.5 days of work).
   - Under that assumption, Temporal's multi-service operating bill is not affordable.

3. **Is the kernel offered to third parties or embedded in a distributed product?**
   - The design says Loom is self-hostable so "the data stays with the team that owns it" (Problem 5, Summary). Milestone 3 ships it on Kubernetes, and loom-frontend exists so "future products can build on loom-platform" (Components).
   - So Loom is not hosted by a vendor, but it is distributed and operated by others. That is a live concern, not a hypothetical one. Any server dependency becomes every installer's problem. Restate's BSL, which forbids offering a "Public Restate Platform Service", needs a legal reading. DBOS Conductor is out of scope. An in-binary kernel has no such exposure.
   - The docs do not say whether Loom is also offered as a hosted service.

4. **Single binary and single node?**
   - The MVP says yes (Roadmap 1: "runs locally on SQLite, for one project, against a local Dagger engine"), and the design's own choice of SQLite locally and Postgres in a cluster means the store sits behind an interface (MVP-work, `Store` interface).
   - The docs do not say the kernel itself is multi-replica.
   - **Assumption:** one kernel process is enough through milestone 5. That is defensible because restarts are non-events by design: waits hold nothing, so a pod restart is a short gap.
   - HA is not on the roadmap, and I would not add it speculatively.

5. **Durable multi-day waits with deadlines as a core primitive?**
   - Waits yes. Deadlines no.
   - Waits are core ("A wait ... holds no Dagger session, so it can last for days", Components, Kernel; Roadmap 1 "waits overnight").
   - No doc gives a gate a timeout, reminder or escalation on time. Budgets cap loops and model calls only.
   - This is a feature the engines would have given for free (Temporal and DBOS timers). Loom does not need it today, so it earns them no credit. If milestone 3 profiles add "remind me after a day", that is one `due_at` column on the gate state.

6. **Ecosystem maturity versus operational simplicity?**
   - The docs do not weigh these.
   - Principle 7 and the roadmap's size imply simplicity.
   - The report's evidence is mostly vendor-authored and there is no independent Go track record for Restate or DBOS. That uncertainty only hurts the options that depend on those engines. The hand-written option's risk is testable in the project's own test suite.

7. **Is a replay-determinism model acceptable for workflow authors?**
   - The docs answer this directly: authors never write orchestration code. They return a topology ("States, transitions and budgets, declared as data", Core concepts, Workflow), and principle 3 requires that no step depends on an earlier conversation. The question does not arise, and a replay engine adds a constraint for no gain.
   - The cost is a deliberate limit, "Every path is known before a run starts; only the number of child runs varies" (Core concepts). If that limit breaks, the answer changes (see the conditions).

8. **Is a self-built console, alerting and RBAC acceptable?**
   - Yes, by design.
   - loom-frontend renders runs, state, journal and playback. loom-platform owns members and roles. Insight exports OTLP (Components).
   - Temporal's UI and Conductor would be a second console beside these. Neither is a loss.

9. **How much dependency churn can the project absorb?**
   - Very little. Principle 7 requires a written reason for each new dependency.
   - Dagger v1 is already a beta whose engine image stopped starting on 2026-11-17 (MVP-work, "Known weak spots"). Adding Restate's pre-1.0 Go SDK, DBOS Go or River's breaking releases on top multiplies a risk the project is already carrying.

10. **Does the design imply a substrate that makes an option's activity model natural?**
    - Yes, and it points the wrong way for the engines. A step is a subprocess returning an envelope, which looks like an activity, and that fit is real.
    - But the workflow side of every engine has nothing to run, because the workflow is data. The engine would host a generic interpreter loop.
    - The same fit that makes adopting an engine seem natural is what makes it cheap to adopt later (see the section on switching cost).

### Weaknesses in the design that this comparison exposed

1. **The topology is not stored on the run.** See Q1. It is the cheapest and highest-value fix in the docs. It also makes the planned `loom check` (MVP-work, "Nothing checks the hand-written topology") run once at `loom start`, which is the right point.
2. **The stated test does not exercise the path where hand-rolled engines actually fail.** The "done when" is a restart during a wait, which is the easy case. The hard case is a crash during a step, between the step returning and the journal commit, and during the subprocess. The crash rule (ADR 3, rerun from recorded inputs) is recommended but has no test requirement in the test strategy. The fake `Runner` makes a crash-injection suite cheap: kill at each boundary and assert one unbroken journal. Add it to the end-to-end level. The report says a hand-rolled kernel's test burden is "killing the process at every step boundary", and the plan does not budget it.
3. **Orphaned steps.** When the kernel dies mid-step, the `dagger api call` subprocess may outlive it and keep spending on model calls. The restart test stops both processes, so it hides this. At milestone 3 the kernel restarts while the engine keeps running. Add one assertion that killing the kernel ends the subprocess (process group), and say what happens to the engine's work.
4. **The "one Dagger call per step" idea does not survive milestone 2 as written.** The spike "Stepped turn" has the kernel drive `llm.step()` and journal every response and workspace digest after each tool call. That is many calls per turn, not one per step. At a few seconds of subprocess startup each (MVP-work, ADR 1), that is slow, and it moves the Go SDK alternative from "nothing requires it" to a real candidate. It also makes the kernel's inner loop, rebuilding a conversation from journaled messages after a crash, the part with the most durable logic in the design. The framework report marks this as untested ("Keeping a conversation across a long wait is untested"). This is the one place an engine's per-call checkpointing could earn its keep, and the answer is still a loop over journaled messages, not determinism. Decide at that spike, with evidence.
5. **Envelope size.** Each envelope carries the model history ("outcome, output, artifacts, token usage and model history", Program design). The report does not cover payload size limits for any engine. For the hand-written kernel it is just rows, but you should know the largest envelope in the evaluation before deciding what is journaled inline and what goes by digest.
6. **No deadline or reminder semantics for gates** (Q5). Fine for now, but "a person never answers" has no outcome in the closed set, and the design should say so deliberately.

### Verdict for the MVP

1. **Hand-written state machine on SQLite, as MVP-work specifies it.** Keep `Next()` pure, `Runner` and `Store` interfaces, the envelope free of Dagger fields, and the topology on the run row. Add the crash-injection tests. About 2.5 days of the 7.5 are kernel work (scaffold plus step 5), and the plan already budgets it.
2. DBOS Go. Plausible but not worth it: it adds a dependency and a second journal, for work the plan already covers.
3. go-workflows.
4. River.
5. Restate.
6. Temporal.

The ordering of 2 to 6 matters little. The gap between 1 and 2 is the verdict. The MVP's risk is in the report-quality criterion, which no kernel choice touches (MVP-work, "What the MVP has to prove"). Time spent evaluating engines is time taken from the high-risk criterion, and the report's own conclusion that "a small hands-on spike" is more informative than more desk research confirms the point: do not run that spike for an engine. The scaffold and the crash-injection tests are the spike.

### Verdict for v1 (milestones 2 to 5)

1. **Hand-written, with a Postgres `Store` behind the same interface.** Add leases and `SKIP LOCKED` only when a second kernel replica exists. Journal in OTLP shape (already planned).
2. DBOS Go, only if multi-replica leases and recovery become a measurable maintenance load and Postgres is already the platform's store. By then its Go docs and versioning story may have changed, so re-check.
3. Temporal, as the escape hatch if the conditions below fire.
4. Restate.
5. go-workflows.
6. River.

### Conditions that would change the verdict

- **The topology stops being data.** If the software factory in milestone 2 needs control flow that cannot be a state, a guard or a jump, such as loops over data-dependent results or conditionals on content, the "known before a run starts" limit has failed. At that point orchestration is code, and Temporal (or Restate) becomes the right tool. Watch for it: v0's glossary reached about 70 terms by growing a control vocabulary, and the framework report warns "Don't build the generic layer from one example". If milestone 2 adds a fifth kind of step, or a guard language, stop and reread this verdict.
- **The stepped turn (milestone 2) proves hard to resume.** If rebuilding a conversation from journaled messages (`withResponse`, `withToolResult`) does not behave like the original after a crash, the kernel's inner loop has durable-execution problems of its own. Then evaluate DBOS or Temporal for that loop only, not for the run FSM.
- **Gates acquire deadlines, reminders and escalations in several flavours.** Timers and signals are the strongest part of Temporal and DBOS. Build the first `due_at` yourself. If a second and third appear, reconsider.
- **A real multi-replica HA requirement for the kernel**, from a customer or from an operations failure. This is not on the roadmap.
- **Crash-injection tests find repeated double-execution bugs** that cost real money, and fixing them costs more than a week. That is the report's hand-written risk made real, and an engine's checkpoint model would then pay for itself.
- **The kernel ships to customers who already run Temporal** and would prefer to point at it. This is a market fact and cannot be judged from the docs.

### Keeping a later switch cheap

The report claims switching costs are "roughly constant" because orchestration code has to be rewritten. That is true only for the engines' own users. In Loom the orchestration is data, so switching means replacing one loop with an engine hosting that same loop, with `Next()`, the `Runner`, the envelope and the topology unchanged. Three habits preserve that:

- Keep `Next(topology, state, outcome)` free of I/O.
- Put all effects behind `Runner` and `Store`.
- Do not let engine concepts, such as a DBOS version hash or a Temporal workflow ID, leak into the journal schema.

The journal stays Loom's regardless of engine, because the Lab, playback and feedback tracing depend on it.

### What this critique does not settle

- I could not verify any of the report's vendor claims, and I did not try. The verdict does not depend on them.
- I relied on the framework report's "Risks and open decisions" and "One rule decides where durability starts" for the Durability idea. I did not read the v0 ADRs (0003, 0005, 0012, 0014) that MVP-work cites.
- Whether Loom is sold as a hosted service (Q3), whether the kernel has replicas (Q4), and who operates it (Q2) are not in the docs. My answers rest on the stated assumptions.

Files read:
- `docs/research/eval-questions/durable-kernel-options/report.md`
- `docs/design.md`
- `docs/mvp.md`
- `docs/research/loom-v1/report.html`
