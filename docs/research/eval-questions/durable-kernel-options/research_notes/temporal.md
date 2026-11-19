# Temporal (temporal.io) as a durable execution engine

Current state as of 2026-11-18. Items marked "(older)" come from pre-2026 sources or dated docs. Official Temporal docs were fetched directly where noted; third-party sources are labeled as such.

## Architecture: server components and persistence

### Takeaway
Temporal Server is four internal services (Frontend, History, Matching, Worker) over a pluggable persistence store. History holds all workflow state and is sharded, and the shard count is fixed at cluster build time.

### Cited Findings
- Frontend is the single entry point for clients. It handles rate limiting, authorization, validation and routing. Clients do not talk to backend services or workers directly — [Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture) (fetched)
- History records every workflow event as an ordered Event History and persists mutable state plus internal queues for timers, transfers, replication and visibility indexing. Temporal replays history to recover a workflow — [Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture) (fetched)
- Matching manages task queues and their partitions, dispatches workflow and activity tasks, and hands tasks to polling workers — [Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture) (fetched)
- Worker service runs Temporal's internal system workflows (maintenance, cleanup, replication, archival, visibility indexing). It is not the application worker — [Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture) (fetched)
- Supported persistence stores listed on the architecture page: Cassandra, MySQL, PostgreSQL, SQLite — [Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture) (fetched). The page does not give table layouts or shard-to-host assignment.
- Visibility: the architecture page names Elasticsearch as the optional component for advanced visibility and lists no other visibility store — [Temporal architecture](https://docs.temporal.io/encyclopedia/architecture/temporal-architecture) (fetched)
- Shard count often limits server throughput. It is set at build time and cannot be changed later; adding shards requires a rebuild and migration to a new Temporal Service — [Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist) (fetched)
- Docker Compose default includes PostgreSQL and Elasticsearch; the Helm charts connect Temporal to "your existing database and Elasticsearch instances" — [Deployment guide](https://docs.temporal.io/self-hosted-guide/deployment) (fetched)
- Third-party (not verified against official docs): a Postgres-only visibility setup is viable for most queries, and production setups commonly pair Postgres or MySQL with Cassandra or Elasticsearch for visibility — [SuprSend Temporal setup](https://docs.suprsend.com/docs/self-hosted/setup-dependencies/temporal) and [OpenMetal](https://openmetal.io/resources/blog/self-hosting-temporal-is-a-postgres-and-private-networking-decision-before-anything-else/). Sources disagree on this point.
- Third-party sizing guidance (unverified): 128–512 history shards for small production clusters, 4096–16384 for large — [Mintlify/augmentcode-derived summaries](https://www.mintlify.com/temporalio/temporal/deployment/overview) (secondary, not checked against official docs)

### Inferences
- Persistence choice is operationally Temporal's problem only if you use the supported stores; the Postgres option is the closest analogue to the hand-written Postgres journal under comparison.
- The fixed shard count is a capacity decision made up front. Under-sizing it means a migration later, which is a real cost for a small kernel that expects to grow.

### Gaps
- Official docs do not give a recommended visibility store for production beyond Elasticsearch-as-optional. Whether SQL advanced visibility is production-grade on Postgres needs checking in the current server release notes.
- No official source found for a concrete shard-count recommendation.

## Self-hosting cost and operational burden

### Takeaway
Self-hosting means running the Temporal Server services, a supported database, and optionally Elasticsearch, plus your own TLS, auth and RBAC (none out of the box). Official guidance says the server should be treated like a database and upgraded frequently. Vendor-authored sources report significant ongoing operator effort.

### Cited Findings
- Self-hosted Temporal does not support RBAC or audit logging out of the box; you must build them into the control plane — [Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist) (fetched)
- Target availability 99.99% for mission-critical deployments; test during load tests and server upgrades — [Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist) (fetched)
- Server releases can come as often as every two weeks. Upgrade one minor version at a time, and move to the latest patch of the current minor before the next minor. Upgrades can affect availability — [Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist) (fetched)
- Temporal does not guarantee support for old server versions — [Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist) (fetched)
- Temporal hosts "should not be exposed to the open internet" and should be secured like a database — [Deployment guide](https://docs.temporal.io/self-hosted-guide/deployment) (fetched)
- Helm: server images 1.30+ require chart 0.73.1 or later; older charts are incompatible — [Deployment guide](https://docs.temporal.io/self-hosted-guide/deployment) (fetched)
- Helm chart README reportedly says only the Temporal Server parts are production-ready, not Cassandra, Elasticsearch, Prometheus or Grafana — [temporalio/helm-charts](https://github.com/temporalio/helm-charts) (seen in search snippet, README not fetched; verify). Community forum posts call parts of the chart outdated — [Temporal community](https://community.temporal.io/t/temporal-charts-for-production/3379) (older)
- Temporal's own blog advises disabling bundled add-ons and running your own persistence and visibility stores with the chart — [Temporal Kubernetes tips](https://temporal.io/blog/tips-for-running-temporal-on-kubernetes) (seen in search, not fetched)
- Metrics the server emits (per production checklist): service_requests/errors/latency, persistence_requests/errors/latency, workflow_success/failed/timeout/terminate/cancel — [Production checklist](https://docs.temporal.io/self-hosted-guide/production-checklist) (fetched)
- Datadog (Replay 2025 talk abstract): four-plus years self-hosting, scaling from a handful of clusters to dozens; cites company-wide compute outages and cluster misconfigurations as major difficulty. Abstract gives no detail on causes or fixes — [Datadog talk](https://temporal.io/in-use/surviving-the-challenges-of-self-hosting-temporal-at-datadog) (fetched; vendor-hosted page)
- Temporal's self-hosting docs (search summary, not fetched) list pain points: scaling for spiky workloads, global hosting, uptime, running a control plane, and staffing/training costs — [Temporal self-hosted docs](https://docs.temporal.io/self-hosted-guide/deployment) (seen in search summary only; the fetched deployment page did not state these)
- Attentive (Temporal Cloud customer case study, vendor-hosted) reports eight engineering-months of maintenance in one year before migrating to Cloud — [Attentive case study](https://temporal.io/resources/case-studies/attentive-migrates-temporal-cloud-infra-cost-savings) (seen in search, not fetched; vendor-hosted)
- Diagrid (competitor FAQ) says self-hosting needs dedicated ops for database clusters, the history service and visibility stores — [Diagrid FAQ](https://www.diagrid.io/faq/698-what-is-the-operational-cost-of-maintaining-a-temporal-deployment-vs-using-diagrid-catalys) (seen in search; competitor, treat as biased)

### Inferences
- The realistic minimum for production is: Temporal Server (multiple services, multiple replicas), a supported database with backups and HA, visibility storage, metrics, TLS/auth you build, and an upgrade routine. Helm reduces manual wiring but the chart's own README (per snippet) leaves the stateful dependencies to you.
- Ops burden is concentrated in the persistence layer, shard planning, and upgrade-induced availability risk.

### Gaps
- No official minimum replica or service counts found. The checklist says none are specified.
- No primary-source Hacker News thread found; the HN search returned none. Failure stories are mostly vendor-authored.
- No current (2026) independent cost-of-ops figure found.

## Programming model in Go: workflows, activities, determinism, versioning

### Takeaway
Workflow code must be deterministic and is replayed from history; side-effects go in activities. Changing workflow code in flight requires `workflow.GetVersion` markers or worker versioning. The SDK's runtime check is not thorough, so replay tests are recommended.

### Cited Findings
- Workflow definitions must be deterministic. Non-deterministic work such as API calls belongs in activities — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched)
- `workflow.GetVersion(ctx, changeID, minSupported, maxSupported)` records a marker on first call; new executions get maxSupported, old ones keep their recorded path — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched)
- Remove a version branch only when no open executions use it. Check with List Filter on `TemporalChangeVersion`, and `TemporalChangeVersion IS NULL` for executions that predate the call — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched)
- Keep the first GetVersion call for each change ID until all older executions leave retention; after that the change ID cannot be reused — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched)
- For large incompatible changes, the docs recommend copying the workflow function under a new exported name (e.g. `PizzaWorkflowV2`) and registering both — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched). Running executions are not versioned by this; old ones finish on the original function.
- The SDK runtime check catches some incompatible changes (adding, removing or reordering ExecuteActivity, NewTimer, Sleep without versioning). The docs say it is not thorough and recommend Replay Testing — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched)
- Worker Versioning: workers are tagged and rolled out as Deployment Versions, so workflows can pin to revisions without patching — [Go versioning](https://docs.temporal.io/develop/go/workflows/versioning) (fetched). The page says the experimental pre-2025 Worker Versioning method was "scheduled for removal from Temporal Server in March 2026." That date has passed as of today; verify the current API before relying on it.
- Signals: asynchronous, durable, recorded as `WorkflowExecutionSignaled`. Sender returns when the server accepts the signal. Signals must be drained before Continue-As-New or they are lost — [Go message passing](https://docs.temporal.io/develop/go/message-passing) (fetched)
- Queries: synchronous, read-only, add no history events, require a worker polling the task queue, cannot do async operations — [Go message passing](https://docs.temporal.io/develop/go/message-passing) (fetched)
- Updates: synchronous, trackable, can mutate state and return a value. Validators run before acceptance; rejected updates leave no accepted event. Once accepted the update is durable. Don't use Continue-As-New inside an update handler — [Go message passing](https://docs.temporal.io/develop/go/message-passing) (fetched)
- Update handlers can block using activities, child workflows, timers or `workflow.Await`. Use `workflow.Mutex` to prevent interleaved shared-state access — [Go message passing](https://docs.temporal.io/develop/go/message-passing) (fetched)
- `workflow.Sleep` is described as durable, and `workflow.Await` pauses until a condition holds — [Go message passing](https://docs.temporal.io/develop/go/message-passing) (fetched)
- SDK version pitfall: rolling sdk-go back below v1.26.0 may cause workflows using updates to get stuck in non-determinism errors — [sdk-go releases](https://github.com/temporalio/sdk-go/releases) (seen in search; not fetched)

### Inferences
- The versioning burden is real and persistent: every behavior change to a live workflow needs either a GetVersion branch that lives until retention expires, or a new worker deployment strategy. For a small kernel that changes its approval-gate logic often, this is the main day-two cost.
- Signals and updates are the human-in-the-loop primitives. Updates give request-reply semantics that a plain hand-written journal would need to build.

### Gaps
- Child workflow semantics (own history, independent limits) are not confirmed in the fetched Go docs; the message-passing page only mentions them as usable from update handlers. Check the child workflow page directly.
- No official statement found on whether `workflow.Sleep` has a maximum duration. The limits page does not list one.

## Event history limits, continue-as-new, and long waits

### Takeaway
A single workflow execution has a hard cap of 51,200 events or 50 MB of Event History, with warnings at 10,240 events or 10 MB. Long-lived workflows, such as approval gates that wait for days, must use Continue-As-New or be designed around small histories. Pending operation counts are capped at 2,000 per type by default.

### Cited Findings
- Hard limits: 51,200 events or 50 MB. Warning thresholds: 10,240 events or 10 MB. Note that the earlier "50K" figure is approximate; the official limit is 51,200 — [Workflow execution limits](https://docs.temporal.io/workflow-execution/limits) (fetched)
- Pending limits by default: 2,000 incomplete activities, child workflows, signals and cancel requests per type per execution. Once a limit is reached, the workflow task fails and retries, which blocks progress until the count drops — [Workflow execution limits](https://docs.temporal.io/workflow-execution/limits) (fetched)
- When the history limit is hit, the workflow is terminated with "Workflow history size / count exceeds limit" — [Temporal blog, long-running workflows](https://docs.temporal.io/blog/very-long-running-workflows) (seen in search, secondary summary; the cluster concepts page is softer and says "may be terminated")
- Continue-As-New starts a new run under the same Workflow ID with a new Run ID and a fresh history — [Temporal blog, long-running workflows](https://docs.temporal.io/blog/very-long-running-workflows) (seen in search)
- Batch iterator pattern: process one page per run and Continue-As-New with the next offset; keep history under about 2,000 events per run and pages of 500–800 records — [Temporal batch iterator pattern](https://docs.temporal.io/design-patterns/batch-iterator) (seen in search, not fetched)
- Community: even below the cap, keeping histories large adds latency — [Temporal community](https://community.temporal.io/t/continue-as-new-when-reaching-5-000-events-limit/4260) (older discussion)
- Community alternative: use child workflows, each with its own history and limit — [Temporal community](https://community.temporal.io/t/continue-as-new-when-reaching-5-000-events-limit/4260) (older discussion; not confirmed in official docs)

### Inferences
- A days-long approval gate is viable as a single workflow waiting on a signal or update, because a wait costs few events. The risk is signal and update traffic accumulating in history, so a gate that receives many messages needs Continue-As-New. Drain signals before it.
- Event history growth is driven by activities, timers, signals and updates. Keeping a long-lived gate lean means little activity per run and periodic Continue-As-New, which the docs describe as the standard pattern.

### Gaps
- The official limits page gives no guidance on how many signals or updates a long-lived workflow can absorb before Continue-As-New is needed. The message-passing page does not address history growth from signals or updates.
- No primary-source measurement of latency at a given history size.

## Lock-in, migration and licensing

### Takeaway
The server is MIT-licensed and self-hostable, so licensing is not a barrier. Lock-in is in the programming model: workflow code is written against the Temporal SDK's determinism and API rules. Migrating away means rewriting orchestration, not just swapping a database. I found no primary source comparing migration cost.

### Cited Findings
- Temporal's info page says the core engine is MIT-licensed and free to self-host. A comparison page says SDKs are Apache 2.0 — [Official info](https://temporal.io/llm-info) (fetched via search; the Apache 2.0 SDK claim comes from a Temporal comparison page, not verified). The repo LICENSE file at temporalio/temporal is the authoritative source and was not fetched.
- Cloud pricing (official page, fetched): Actions $50 per million for the first 5M, falling to $25 per million for 100M–200M, with contact-sales above 200M. Developer plan is $50 per million at every volume. Storage: Active $0.042/GB-hour, Retained $0.00105/GB-hour. Support: Developer 10% of usage; Business greater of $500/month or 10% of usage; Enterprise and Mission Critical priced annually via sales. HA estimates: 2x multiplier on Actions and Storage — [Temporal Cloud pricing](https://docs.temporal.io/cloud/pricing) (fetched). The page shows no effective date. Older sources quoted $25 per million flat; that is the top-tier rate, not the general price.
- Cloud capacity: On-Demand capacity starts at 500 APS and scales with usage; Provisioned capacity uses TRUs, each adding 500 APS — [Temporal capacity modes](https://docs.temporal.io/cloud/capacity-modes) (seen in search, not fetched)
- Migration estimating guide: estimate APS from server metrics and storage from retention and execution counts — [Estimate Actions for migration](https://docs.temporal.io/cloud/migrate/estimate-actions) (seen in search, not fetched)
- Attentive reports migrating to Temporal Cloud (see self-hosting section). Nothing fetched states Datadog's current hosting model; its talk covers self-hosting only.

### Inferences
- Because the programming model (deterministic workflow functions, activity boundaries, query/signal/update APIs, GetVersion markers) is Temporal-specific, the portable part of the application is the activity implementations and the domain logic they call. Workflow orchestration code would be rewritten for any alternative (Restate, DBOS, a journal).
- The Go SDK's versioning constraints mean a hand-written journal has fewer built-in replay rules to respect, but also gives you none of Temporal's guarantees for free.

### Gaps
- No independent source measuring migration effort away from Temporal.
- Cloud pricing at the planned APS scale needs the estimate from the migration guide, not reproduced here.

## Fit for human-in-the-loop waits and known criticisms

### Takeaway
Temporal's primitives (durable Sleep/Await, signals, updates with validators) fit approval gates lasting days. The main risks are history growth from message traffic, versioning burden, and self-hosting operations. Failure-story sources are old, sparse, or vendor-authored.

### Cited Findings
- Durable waits and message-passing primitives are described above (see Programming model section) — [Go message passing](https://docs.temporal.io/develop/go/message-passing) (fetched)
- Reddit r/ExperiencedDevs thread (May 2023): a commenter argued microservices plus Temporal often becomes a distributed monolith; another questioned whether it does more than ESB-style tools. A Temporal engineer defended it by hiding complexity behind APIs — [r/ExperiencedDevs](https://reddit.birdcat.cafe/r/ExperiencedDevs/comments/13s8kdb/opinions_about_temporalio_microservice) (older, 2023; mirror site)
- Temporal's own survey (2025, vendor report): 35% of respondents said workflow processes were complex — [TheNewStack](https://thenewstack.io/only-1-in-4-it-teams-report-smooth-workflows-says-survey/) (seen in search; vendor-sourced figure, not verified)
- Temporal's HA blog acknowledges the company may struggle to meet HA SLAs and spends significant resources on operations — [Temporal HA post](https://temporal.io/blog/high-availability-and-disaster-recovery-with-temporal-cloud) (seen in search; vendor post promoting Cloud)

### Inferences
- The strongest concrete criticism in the sources is operational (persistence, upgrades, shard planning, versioning), not the programming model. Those are the points to verify with a hands-on spike.

### Gaps
- I found no recent (2025–2026) Hacker News or Reddit threads with specific failure reports. The Reddit thread is from 2023.
- No independent postmortem found. Datadog's talk abstract lacks details; the full talk would be needed.
- Search for "Temporal vendor lock-in" and HN-specific queries returned nothing useful; a narrower search may be needed.

## Source reliability notes
- Official docs fetched: architecture, production checklist, workflow execution limits, Go versioning, Go message passing, deployment guide, Cloud pricing.
- Not fetched (seen in search snippets only): helm-charts README, batch iterator pattern, capacity modes, migration estimate guide, sdk-go releases, Temporal HA blog.
- Vendor-sourced: Datadog talk page, Attentive case study, Temporal HA post, Temporal 2025 survey, Diagrid FAQ.
- Third-party: SuprSend, OpenMetal, Mintlify and augmentcode summaries.
- Contradictions to resolve: Helm chart production status (search snippet vs. official deployment page silence); Postgres as a visibility store (third-party only); the SQLite-as-persistence claim comes from the architecture page, but production guidance does not mention it, so treat it as dev-only.
