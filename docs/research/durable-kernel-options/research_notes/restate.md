# Restate (restate.dev) as a Durable Execution Engine

Research date: 2026-11-18. Most vendor docs pages fetched carry no version or date; where that is so, it is noted. Pre-2026 material is marked as older.

## Architecture: server, log, storage, HTTP invocation

### Takeaway
Restate is a Rust server (single binary) that owns a replicated durable log and a RocksDB-backed state cache, plus a Raft-based metadata store. Application code runs as separate service endpoints that Restate calls over HTTP after they are registered with the server. Clustering is optional: a single node is durable on a local disk, while HA and horizontal scaling need a cluster with snapshots to object storage.

### Cited Findings
- Restate ships as a single binary that runs as a single-node or multi-node cluster on a local machine, a VM, or Kubernetes. — [Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)
- Storage layers, per the server overview: a built-in Raft-based metadata store (cluster config and partition assignments); a durable replicated log, where events are persisted before being passed to partition processors; and a RocksDB cache of materialized state on the partition leader, rebuildable from the log. — [Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)
- The overview does not name "Bifrost". The name appears only in a config snippet in a secondary search summary (`[bifrost] default-provider = "replicated"`) and was not confirmed on a primary page. Treat the Bifrost name as likely but unverified here. — [Kubernetes search summary, secondary](https://docs.restate.dev/server/deploy/kubernetes.md)
- Single-node: durable with a persistent volume, but no HA, geo-replication, or horizontal scaling; supports vertical scaling. Restate fsyncs committed data before acknowledging. A crash causes a short unavailability window, not data loss. — [Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)
- Cluster: adds HA, geo-replication across zones/regions, and horizontal scaling. Horizontal scaling is operator-driven and the partition count set at provisioning caps useful cluster size. — [Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)
- Snapshots are required for multi-node clusters (log trimming, faster partition moves). Object store support: AWS S3 for snapshots and metadata; MinIO for snapshots only; GCS and Azure Blob listed as "coming soon". Metadata-on-object-store is tested only on S3 and needs low-latency storage. — [Self-hosted Restate Server](https://docs.restate.dev/server/overview.md)
- Repository language: the GitHub file list shows `Cargo.toml` and `rust-toolchain.toml`; the language section was not rendered, so Rust is inferred from these files. — [restatedev/restate](https://github.com/restatedev/restate)
- Service invocation model: Restate calls registered service endpoints over HTTP. Each code version is an immutable deployment with its own endpoint (or Lambda ARN, Vercel/Cloudflare URL). Requests stay pinned to the deployment they started on, and retries go to the same endpoint. — [Service versioning](https://docs.restate.dev/services/versioning.md)
- Other ingress/egress: awakeables can be resolved from outside via an HTTP API (`/restate/awakeables/<id>/resolve` and `/reject`). — [Go awakeables](https://docs.restate.dev/develop/go/awakeables.md)
- Restate's own comparison page describes the architecture as a distributed log, versus Temporal's task-queue scheduling. — [Restate vs Temporal (vendor page, unverified in full)](https://restate.dev/vs/temporal)
- A third-party comparison (vendor-affiliated, see Lock-in section) describes Restate's server as having built-in storage that needs clustered storage for HA, with the service endpoint deployed separately and registered with the server. — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)

### Inferences
- Operationally, the footprint is: Restate server(s) + object store for snapshots (cluster) + your service endpoints. There is no external database to run, which is the main contrast with self-hosted Temporal (Cassandra/MySQL/PostgreSQL plus Workers), per the Obelisk comparison.
- Because invocations are pinned to a deployment, the server must keep old endpoints reachable until in-flight work drains. This is an operational coupling your service fleet must honor.

### Gaps
- The HTTP/2 invocation protocol details, deployment registration API, and the exact Bifrost-vs-replicated-loglet naming were not in the fetched pages. The `/services/invocation/http` page was not fetched.
- No primary-source sizing numbers (CPU/RAM per node, throughput per partition). The partition-count cap is stated qualitatively only.
- The sizing guide referenced by the overview was not fetched.

---

## Self-hosting cost: minimum deployment, Kubernetes operator, operational burden, maturity

### Takeaway
The minimum self-host is one binary on one node with a persistent volume, which is free to run at the license level. Production HA means a multi-node cluster with S3 snapshots and an operator; Restate recommends its Kubernetes operator on managed Kubernetes (EKS/AKS/GKE). Maturity signals are mixed: the server is public and actively developed, but the SDK maturity statements are sparse and the stability commitments found in primary sources are narrow.

### Cited Findings
- Restate recommends the Kubernetes operator on a managed provider (EKS, AKS, GKE), since Kubernetes keeps the container running and moves the persistent volume with it. — [Self-hosted Restate Server](https://docs.restate.dev/server/overview.md); [Kubernetes search summary](https://docs.restate.dev/server/deploy/kubernetes.md)
- The operator is a Kubernetes operator that adds CRDs to deploy Restate clusters and services; installed via Helm; creates StatefulSets, Services, and NetworkPolicies. — [Restate operator (GitHub)](https://github.com/restatedev/restate-operator) (secondary: [Kubernetes search summary](https://docs.restate.dev/server/deploy/kubernetes.md))
- Example cluster config in the operator docs: 3-node cluster with snapshots and metadata in S3. RocksDB memory limit suggested at ~75% of pod requests (example `rocksdb-total-memory-size = "3 GiB"`). — secondary search summary of [Kubernetes docs](https://docs.restate.dev/server/deploy/kubernetes.md); not verified against the page text.
- Operator version: the changelog shows "Kubernetes Operator v3.1.0" and a secondary summary cites v2.5.0 (April 2026). Sources disagree on the newest version; the GitHub releases page should be checked directly. — [Operator changelog](https://docs.restate.dev/changelog/operator.md)
- The GitHub repo showed about 4.7k stars at the time of fetch. — [restatedev/restate](https://github.com/restatedev/restate)
- Upgrades and downgrades: server upgrades to the next minor version are handled internally; downgrading to the prior minor is supported if no optional new features were activated. This is stated in the 1.1.0 release post, which is from **September 2024 (older)**. — [Restate 1.1.0 release post](https://restate.dev/blog/restate-1.1.0-and-multiple-sdks-released)
- The 1.1.0 post reports up to 37% higher throughput on one lower-end EBS setup and p99 latency falling from 756 ms to 140 ms. These are vendor benchmarks on one setup (**older, 2024**). — [Restate 1.1.0 release post](https://restate.dev/blog/restate-1.1.0-and-multiple-sdks-released)
- A third-party comparison states that self-hosted Restate expects a proxy and network controls around ingress and admin access, and that a developer evaluating self-hosted Restate reported its admin API and UI were open (the Obelisk article does not itself say the defaults are unauthenticated; treat as one anecdote to verify). — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/); the developer report is a secondary summary of the same comparison.
- The Restate-published comparison claims production-grade, multi-region deployments and waits spanning weeks to years. This is vendor self-description. — [Restate vs Temporal](https://restate.dev/vs/temporal)
- Third-party alternatives guides describe Restate as newer, with a shorter production track record at scale and a smaller integration ecosystem than Temporal. These are opinion pieces, not measured data. — [Alternatives guide (secondary)](https://www.unmeshed.io/blog/temporal-alternatives); [PkgPulse 2026 guide (secondary)](https://www.pkgpulse.com/guides/temporal-vs-restate-vs-windmill-durable-workflow-2026)

### Inferences
- The license (BSL 1.1, see below) allows self-hosting for internal production use; the operational cost is therefore engineering time (cluster, snapshots, operator, network policy, admin-access hardening), not license fees.
- Restate's own pricing page calls self-hosting "open source under a permissive license that allows free production use". This is inaccurate: the repo LICENSE is BSL 1.1, which is source-available and not OSI-approved open source until the Change Date. Use the LICENSE file, not the pricing copy, as the reference.
- Maturity cannot be settled from primary sources. The best evidence is the 2024 server upgrade/downgrade commitments and the 2026 operator releases. There is no published SLA or production-user list in the pages fetched.

### Gaps
- No named production users, case studies, or public incident history found. Searches for HN production experience with Restate returned only Restate's own posts and general pieces. No independent production report was located. **This is the most important gap for a dependency decision.**
- No measured resource requirements (CPU/memory per partition, log storage growth, snapshot cost).
- Kubernetes operator release cadence and version history not confirmed on the releases page.
- Not found: a page listing supported Kubernetes versions or the minimum number of nodes/partitions for HA.

---

## Go SDK: durable steps, awakeables, timers, virtual objects, workflows, versioning

### Takeaway
The Go SDK exposes the core primitives (durable `ctx.Run` steps, awakeables for external completion, `restate.Sleep`/`After` timers, keyed Virtual Objects, and workflows). The awakeable and timer APIs are documented with snippets rather than full signatures in the pages fetched. The main Go-specific caveats are that exclusive Virtual Object handlers block the object while they wait, and that code must be deterministic across journal replays. The SDK's stability is not clearly documented as production-grade.

### Cited Findings
- Restate SDK languages (per the 1.1.0 release post): Rust, Go, Python, Java/Kotlin, JS/TS (seven languages across five ecosystems). Go SDK version was not stated in the post. The post calls Python "one of the latest additions" and says Restate is "steadily iterating" on Go. — [Restate 1.1.0 release post (older, 2024)](https://restate.dev/blog/restate-1.1.0-and-multiple-sdks-released)
- Go SDK package versions indexed on pkg.go.dev include v0.9.0 and v0.10.0 (the search returned these; the current latest was not confirmed). — [pkg.go.dev sdk-go v0.10.0](https://pkg.go.dev/github.com/restatedev/sdk-go@v0.10.0)
- Durable steps: `ctx.Run` wraps non-deterministic work (HTTP calls, randomness, time). Non-deterministic work outside `ctx.Run` causes journal mismatch on replay. A run-level retry policy (attempts/duration caps) was in preview as of 2024 on selected SDKs. — [Versioning](https://docs.restate.dev/services/versioning.md); [1.1.0 release post](https://restate.dev/blog/restate-1.1.0-and-multiple-sdks-released)
- Awakeables (Go): `awakeable := restate.Awakeable[string](ctx)`; share `awakeable.Id()` with the external system; `awakeable.Result()` waits. Other handlers resolve/reject with `restate.ResolveAwakeable(ctx, id, value)` and `restate.RejectAwakeable(ctx, id, err)`. External systems resolve over HTTP. Reject makes the waiter fail with a terminal error. No built-in awakeable timeout is described; the docs recommend pairing with a durable timer for long waits. — [Go awakeables](https://docs.restate.dev/develop/go/awakeables.md)
- Awakeable caveat: waiting on an awakeable inside an exclusive Virtual Object handler queues all other calls to that object until the wait completes. — [Go awakeables](https://docs.restate.dev/develop/go/awakeables.md)
- Durable sleep: `restate.Sleep(ctx, duration)` returns an error. Docs state "There is no hard limit on how long you can sleep." Timers survive failures and restarts (the docs' example: a 12-hour sleep that fails after 8 hours sleeps 4 more hours). The SDK computes the wake-up time and the server uses it, so SDK and server clocks and timezones must agree. — [Go durable timers](https://docs.restate.dev/develop/go/durable-timers.md)
- Racing a timer: `restate.After(ctx, d)` with `restate.WaitFirst(ctx, sleepFuture, callFuture)` and `RequestFuture`. Signatures not shown in full. — [Go durable timers](https://docs.restate.dev/develop/go/durable-timers.md)
- Delayed sends are recommended over "sleep + send", to avoid blocking a Virtual Object and to avoid keeping old deployments alive for long. Go code for delayed sends was not shown on the page fetched. — [Go durable timers](https://docs.restate.dev/develop/go/durable-timers.md)
- No native cron. The timers docs suggest building a scheduler from durable timers, Virtual Objects, and a repeat loop. — [Go durable timers / search summary](https://docs.restate.dev/develop/go/durable-timers) (secondary summary of the timer and awakeable pages)
- Virtual Objects: stateful, key-addressable services; each key has persistent state; handlers are exclusive or shared; key read via `restate.Key(ctx)`. — [Go services (search summary)](https://docs.restate.dev/develop/go/services.md)
- Virtual Object state persists across code versions, so state schemas must stay backward compatible. — [Versioning](https://docs.restate.dev/services/versioning.md)
- Versioning: immutable deployments; new calls go to the latest deployment; in-flight calls keep their original one. Application code does not need version-compatibility logic for in-flight work. — [Versioning](https://docs.restate.dev/services/versioning.md)
- Replay mismatch: changing a handler in place (reordering, adding, or removing SDK operations, changing inputs or conditions) yields `RT0016` journal mismatch on retry. Don't edit code in place at an existing endpoint; the safe in-place change is a bug fix inside `ctx.run`. Stuck invocations are fixed by registering a new deployment, pausing, and resuming on it. — [Versioning](https://docs.restate.dev/services/versioning.md)
- Long-running handlers (days or months) force old deployments to stay alive; the docs recommend splitting work into chunks with delayed calls. — [Versioning](https://docs.restate.dev/services/versioning.md)
- Removing or renaming handlers fails registration unless `--breaking` is used; adding handlers is allowed. Removing a service removes its whole deployment, and co-bundled services can't be removed separately. — [Versioning](https://docs.restate.dev/services/versioning.md)
- Third-party comparison: Restate handlers are unsandboxed native code (the Obelisk author contrasts this with WASM components); "returning without awaiting a call neither joins nor cancels it"; cancellation is cooperative; `kill` skips cleanup. — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)

### Inferences
- Workflows, durable timers, and awakeables together cover the human-approval pattern in the kernel's requirements (approval awakeable + timeout timer). The awakeable has no native timeout, so the timeout must be built from `restate.After`/`WaitFirst`.
- Days-long timers are supported by the SDK without special casing, but old deployments must stay registered for the duration of any invocation that started on them. For a "wait up to 30 days for approval" flow, that is a deployment-retention policy to design for.
- Go-specific risk: the Go SDK's API surface is evolving (v0.9 to v0.10 on pkg.go.dev in the results, and the 2024 post describes it as "iterating"). Pin the SDK version and expect API churn.

### Gaps
- Full Go signatures for `Awakeable`, `Sleep`, `After`, `WaitFirst`, and workflow APIs were not retrieved. Go workflow docs page was not fetched directly.
- Go SDK current latest version and changelog not confirmed.
- No primary-source Go example of delayed sends or of a workflow with an approval step.
- Whether the Go SDK's `ctx.Run` retry policy is GA or preview in the current SDK was not confirmed.

---

## Lock-in, licensing, and pricing

### Takeaway
The server is under BSL 1.1 (source-available), not Apache 2.0. The BSL's Additional Use Grant forbids offering the Licensed Work as a "Public Restate Platform Service" to third parties; internal use is allowed. Each version converts to Apache 2.0 four years after release. Lock-in is in the code: handlers are written against Restate's SDK primitives (`ctx.Run`, awakeables, Virtual Objects, workflows), so moving off Restate means rewriting the orchestration layer, not just the infrastructure.

### Cited Findings
- License is Business Source License 1.1. Licensed Work: "Restate," (c) 2023–2026 Restate Software, Inc., Restate GmbH. Change Date: "4 years after release." Change License: Apache License 2.0. Additional Use Grant: may use, but may not use for a "Public Restate Platform Service" (a managed service offered to third parties). — [restatedev/restate LICENSE (raw)](https://raw.githubusercontent.com/restatedev/restate/main/LICENSE)
- Restate's pricing page says self-hosting is "open source under a permissive license that allows free production use." This conflicts with the BSL in the repo; the LICENSE file governs. — [Restate pricing](https://restate.dev/pricing)
- Cloud free tier: 100k durable actions per month, community support, no credit card. Usage-based beyond the allotment, billed per million actions with volume discounts. An action with a payload counts one per started 64 KiB (for steps, RPC, and state). Dollar amounts not captured in the fetch. Enterprise pricing is custom. BYOC is the same managed service in your own cloud account; the page says it is "dramatically cheaper at high volume" with no figures. — [Restate pricing](https://restate.dev/pricing)
- Vendor claim (search snippet from Restate's comparison page): "up to 10× better cost efficiency at scale", based on reserved-capacity BYOC pricing vs Temporal Cloud per-action charges. Vendor claim; not verified against a pricing page. — [Restate vs Temporal](https://restate.dev/vs/temporal)
- Comparable BSL precedents in the license search results (not Restate-specific): Couchbase, CockroachDB, Akka, dbt Server all used BSL-style terms with reversion to Apache 2.0 after fixed periods. — [Couchbase BSL post](https://www.couchbase.com/blog/couchbase-adopts-bsl-license/); [CockroachDB relicensing](https://www.cockroachlabs.com/blog/oss-relicensing-cockroachdb/)

### Inferences
- For a self-hosted kernel used internally, BSL 1.1 is not a practical blocker. The restriction matters only if the kernel is ever offered as a hosted service to third parties, which is the main thing to flag for a platform business model.
- The BSL "Change Date" means versions released now (2026) become Apache 2.0 in about 2030. Pinning to a version gives a dated Apache escape hatch for that version's code.
- Lock-in is primarily SDK-level. Durable semantics (journal, replay, awakeables) are Restate-specific. A hand-written SQLite/Postgres journal and Temporal would both require rewriting handler code. The cost of switching is therefore the handler code plus the replay-determinism discipline, not the infrastructure.

### Gaps
- Dollar prices for overage and BYOC rates not captured. Need the rate card from the pricing page, plus current reserved-capacity terms.
- No primary statement of Restate Cloud's SLA, data residency, or exit/export options found.
- The license's exact treatment of a self-hosted kernel used by a company's own products (as opposed to a customer-facing platform) was not analyzed by counsel; the reading here is from the BSL text's Additional Use Grant only.

---

## Known limitations, criticisms, and third-party comparisons with Temporal

### Takeaway
Third-party comparisons broadly position Temporal as the more mature, battle-tested option with more SDKs, and Restate as lighter to operate with a single server binary and a lower self-hosting footprint. The concrete criticisms found are mostly operational (old endpoints stay live, unsandboxed code, self-hosting security defaults, cooperative cancellation) rather than correctness problems. Almost all comparative sources are vendor-affiliated or opinion pieces; no independent benchmark or incident report was found.

### Cited Findings
- Operational footprint: Restate is one server (plus clustering for HA) plus service endpoints, with fewer storage dependencies than self-hosted Temporal (Cassandra/MySQL/PostgreSQL plus Workers). — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)
- Obelisk's comparison is vendor-affiliated: it promotes Obelisk and recommends it in the conclusion. — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)
- Temporal Rust SDK 0.5 is "Public Preview" per that same article; the author notes Temporal's other-language SDKs are more mature. — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)
- A 2026 PkgPulse guide calls Temporal the most battle-tested for complex workflows and Restate the lighter-weight option. — [PkgPulse guide (secondary)](https://www.pkgpulse.com/guides/temporal-vs-restate-vs-windmill-durable-workflow-2026)
- An alternatives guide describes Restate as newer, with a smaller integration ecosystem. — [Unmeshed alternatives (secondary)](https://www.unmeshed.io/blog/temporal-alternatives)
- Restate's own HN posts have been popular (e.g. a 98-point post from 2025-03-27 on building a durable execution engine from first principles). Engagement is not production evidence. — [HN mirror (secondary)](https://www.plushcap.com/companies/restate/hacker-news/2023/1)
- Restate's 2024 post "Solving durable execution's immutability problem" (52 points on HN) addresses the same versioning problem as the immutable-deployment model above. It is Restate's own post, not an independent critique. — [HN mirror (secondary)](https://www.plushcap.com/companies/restate/hacker-news/2023/1)
- Criticisms raised in the Obelisk comparison: old endpoints must stay reachable until in-flight invocations drain; even on Restate Cloud you run the application compute; self-hosting needs external proxy/network controls; handlers are unsandboxed native code; "returning without awaiting a call neither joins nor cancels it"; cancellation is cooperative. — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/)
- Shared determinism model: both Temporal and Restate replay native code against persisted history, so workflow code must avoid nondeterminism. Restate requires nondeterministic work inside `ctx.run` or a separate service. — [Obelisk comparison](https://obeli.sk/blog/comparing-obelisk-temporal-restate/); [Versioning](https://docs.restate.dev/services/versioning.md)
- Restate's own comparison claims shared production-grade status and multi-region support with Temporal. — [Restate vs Temporal](https://restate.dev/vs/temporal)

### Inferences
- Restate's operational simplicity is real but is paid for in ecosystem size and track record. For a small self-hosted kernel where the team owns the operations, that trade is the main decision variable.
- The versioning model (immutable deployments pinned per invocation) is a stronger guarantee than many in-place-upgrade systems, but it moves a constraint onto deployment management: old endpoints live until work drains, and long-running flows need chunking.
- Compared with a hand-written SQLite/Postgres journal: Restate gives the replay, timers, awakeables, and state/versioning machinery for free, at the cost of a Rust server, a BSL dependency, and a learning curve around determinism and `RT0016` journal mismatches.

### Gaps
- No independent benchmark of Restate vs Temporal vs DBOS was found. Restate's 37% throughput and p99 figures are a single vendor test (2024).
- No DBOS comparison was researched in this pass; out of scope for this note.
- No independent incident or post-mortem reports involving Restate found. Public production user list not located.
- HN/Reddit discussion of Restate production experience not located in the search results; the HN threads themselves were not opened.
