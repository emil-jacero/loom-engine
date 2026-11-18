# DBOS (DBOS Transact) as a durable execution layer

Research date: 2026-11-18. Sources are dated where the source states a date; otherwise the capture date is noted. Where a claim comes only from a search snippet and was not confirmed by fetching the page, it is marked "(snippet only)".

## What it is and how it works (architecture)

### Takeaway
DBOS Transact is an open-source library (Python, TypeScript, Go, Java; Kotlin listed by one aggregator) that runs inside the application process and checkpoints workflow and step state to a system database, Postgres in production. There is no separate orchestration server. Vendor-stated failure model: the only point of failure is Postgres.

### Cited Findings
- Library runs in-process and uses the app's existing Postgres as its backend, with no separate orchestration server — [DBOS Transact](https://dbos.dev/dbos-transact); [Postgres is All You Need](https://dbos.dev/blog/postgres-is-all-you-need-for-durable-execution)
- Workflows and steps are checkpointed to Postgres system tables; before each step runs, the step checks Postgres for a prior result — [Postgres is All You Need](https://dbos.dev/blog/postgres-is-all-you-need-for-durable-execution) (snippet only)
- DBOS Go guide: "DBOS automatically provides durability by checkpointing the state of your workflows and steps to its system database." Recovery resumes "from its last completed step" — [Go programming guide](https://docs.dbos.dev/golang/programming-guide)
- Vendor comparison page: "The only point of failure in DBOS is Postgres." Scaling path is scaling Postgres; links a blog post on about one million workflows (vendor claim) — [DBOS vs Temporal comparison](https://docs.dbos.dev/explanations/comparing-temporal)
- Checkpoint overhead is claimed to be "typically 1-2ms" per step (one Postgres write). This is a vendor figure, not independently benchmarked here — [DBOS vs Temporal comparison](https://docs.dbos.dev/explanations/comparing-temporal)
- Workflow data is queryable via SQL in your own Postgres (vendor claim on introspection: SQL-backed search, step inspection, pause/cancel/resume, "fork" to restart from a step) — [DBOS vs Temporal comparison](https://docs.dbos.dev/explanations/comparing-temporal)
- Database support: the Go README centers on Postgres and says the system database can be SQLite via a `sqlite:` URL in `DatabaseURL` plus a blank driver import — [dbos-transact-golang](https://github.com/dbos-inc/dbos-transact-golang). CockroachDB is not mentioned there. (One third-party skill page also mentions CockroachDB — snippet only, [dbos golang skill](https://skills.cat/skills/dbos-inc/agent-skills/dbos-golang).)
- SQLite status: Python docs describe SQLite as the default system DB, "well suited to prototyping and testing," with Postgres the production choice (snippet only, [DBOS Python database connection](https://docs.dbos.dev/python/tutorials/database-connection)). A third-party mirror describes Postgres as recommended for production — not official.

### Inferences
- SQLite is a development/test option in the vendor's own framing. Treat it as not production-supported unless the official Go docs say otherwise. The Go docs fetch did not confirm SQLite production status.
- "Only Postgres" is a vendor framing. The real dependency is Postgres's availability, backup and HA, which a self-hosted team owns.

### Gaps
- Official Go-specific SQLite production guidance was not found on the fetched pages.
- No independent benchmark of the 1-2ms checkpoint claim was found. DBOS publishes a benchmark repo (`dbos-inc/durable-execution-benchmark`) and a blog post, but I did not fetch them.

## DBOS Conductor and what it adds

### Takeaway
Conductor is a separate, proprietary management layer (console, workflow UI, alerting/RBAC, etc.), not required to run DBOS Transact. Self-hosted Conductor requires a paid license key for production; the terms and price are sales-quoted.

### Cited Findings
- Conductor is a management console: Pro tier includes "Conductor access, workflow console, retention policies, distributed recovery, version upgrades, unlimited throughput and concurrency, unlimited workers, and an MCP Server" — [DBOS pricing](https://dbos.dev/pricing)
- Teams tier adds custom alerting, RBAC, OpenMetrics, metadata-only mode, SOC 2 Type 2 and HIPAA — [DBOS pricing](https://dbos.dev/pricing)
- Enterprise tier adds SSO/SAML, sharded Postgres support, air-gapped environments, self-hosted Conductor "as an option" — [DBOS pricing](https://dbos.dev/pricing)
- Self-hosted Conductor is proprietary and a license agreement is required for production; trial keys are available from the DBOS Console; production license via sales — [Self-hosting Conductor (via search summary)](https://docs.dbos.dev/production/hosting-conductor); Docker Hub page says commercial/production use requires a license key — [dbosdev/conductor](https://hub.docker.com/r/dbosdev/conductor)
- Production self-hosting deploys two services: the Conductor service and the DBOS Console; auth should be configured — [Hosting Conductor with Kubernetes](https://docs.dbos.dev/production/hosting-conductor-with-kubernetes) (via search summary)
- Conductor license terms are at dbos.dev/conductor-license, "Last updated: December 2025" — [Conductor license](https://dbos.dev/conductor-license) (opening lines only; not read in full)
- Conductor's Go client was reportedly moved out of the open-source module into a separate enterprise package, `go.dbos.dev/dbos-enterprise-go`, in v1.7.0 — (snippet only, from [dbos-transact-golang upgrading guide](https://docs.dbos.dev/golang/upgrading), not fetched)
- A 2025 Reddit comment from a DBOS representative said Conductor was cloud-only. This is superseded by the current self-hosting docs — (snippet only, [r/Python thread](https://redlib.hbubli.cc/r/Python/comments/1kml2h9/dbos_lightweight_durable_python_workflows/mse2hms/?context=3))

### Inferences
- The OSS library is self-sufficient for execution. Conductor is an operational/observability and enterprise-governance purchase. A self-hosted kernel can use the OSS library and its SQL tables directly and skip Conductor, at the cost of building its own console and alerting.

### Gaps
- The Conductor license text was not read in full, so restrictions (for example, any limit on running Conductor for the library's own users) are unknown.
- Current self-hosted Conductor price is not published. It is sales-quoted.

## Go SDK (dbos-transact-golang)

### Takeaway
The Go SDK is MIT-licensed, has no explicit beta/stable label in the README, and is at v1.x per the upgrading guide (v1.8.0 per snippet). Durable steps, sleep, queues and send/recv durable notifications are documented. The Go-specific docs did not cover event APIs, timeouts on receive, or a versioning/patch API.

### Cited Findings
- Repo: MIT; 873 stars, 83 forks, 352 commits, 11 open issues at capture — [dbos-transact-golang](https://github.com/dbos-inc/dbos-transact-golang) (capture date not shown)
- Release state: the GitHub Releases section was empty in the capture. pkg.go.dev showed v0.5.6-beta, which is outdated; the upgrading guide shows v1.8.0 as current (snippet only) — [pkg.go.dev v0.5.6-beta](https://pkg.go.dev/github.com/dbos-inc/dbos-transact-golang@v0.5.6-beta); [Go upgrading guide](https://docs.dbos.dev/golang/upgrading)
- v1.6.0 added workflow ownership (fencing tokens) and a `WithFilterIsFork` filter on `ListWorkflows` (snippet only, [upgrading guide](https://docs.dbos.dev/golang/upgrading))
- Install: `go get github.com/dbos-inc/dbos-transact-golang/dbos` — [Go programming guide](https://docs.dbos.dev/golang/programming-guide) (snippet only)
- Core API: `dbos.RunWorkflow(dbosContext, workflow, "")` returns a handle; `handle.GetResult()`; `dbos.RegisterWorkflow` before `dbos.Launch`; steps via `dbos.RunAsStep(ctx, stepOne)` — [Go programming guide](https://docs.dbos.dev/golang/programming-guide)
- Durable sleep: `dbos.Sleep(ctx, duration)`. The durable wakeup time is stored in the DB, so a sleeping workflow still wakes on schedule after a restart. The page says it can schedule work days, weeks or months ahead. No stated duration limit — [Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)
- Durable notifications (send/recv): a workflow can pause until a notification arrives. Notifications are stored in Postgres with "exactly-once semantics"; waits take a durable timeout (README example: 48 hours). Example uses `dbos.Send` and `dbos.Recv` — [dbos-transact-golang README](https://github.com/dbos-inc/dbos-transact-golang). This is the main mechanism for the human-approval-waiting-days requirement. The README's "exactly-once" claim is vendor-stated.
- Events: the README describes emitting events from a workflow to send progress to external clients, and exactly-once event processing for webhooks, listeners and Kafka consumers — [dbos-transact-golang README](https://github.com/dbos-inc/dbos-transact-golang). Specific Go function names (SetEvent/GetEvent) were not confirmed in the Go docs fetched.
- Queues: `dbos.RegisterQueue`, `dbos.RetrieveQueue`, enqueue via `dbos.RunWorkflow(ctx, wf, i, dbos.WithQueue(queue))`; per-queue or per-process concurrency limits, timeouts, rate limiting, deduplication and prioritization — [Go programming guide](https://docs.dbos.dev/golang/programming-guide); [README](https://github.com/dbos-inc/dbos-transact-golang)
- Workflow-level timeout: `WithTimeout` on the workflow context, measured start-to-completion — [Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)
- Versioning: no patch/`WorkflowVersion` API is documented. `dbos.Config.ApplicationVersion` defaults to a hash of workflow source code. DBOS recovers only workflows whose version matches the current application version. Upgrade guidance is blue-green: keep old-version processes running until `ListWorkflows` shows old workflows complete — [Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)
- Recovery: after a restart, completed steps are not re-run; the demo shows step two running without re-running step one — [Go programming guide](https://docs.dbos.dev/golang/programming-guide)

### Inferences
- Human approval waits of days are supported by durable notifications with durable timeouts (per README), and by durable sleep for scheduled waits. Verify the Go equivalent of the 48-hour `Recv` timeout in the Communicating-with-Workflows tutorial before relying on it.
- Version-matching recovery means a code change that alters a workflow's source hash will strand in-flight workflows unless you run blue-green. This is a real operational constraint for a kernel that runs long-lived approval workflows. There is no in-place patch mechanism in the docs fetched, which is a significant gap compared with Temporal's `GetVersion`/patching.
- Steps are checkpointed after completion, so step side effects are at-least-once around the crash boundary (a crash after a side effect but before the checkpoint re-runs the step). The docs fetched did not state this explicitly; the "exactly-once" language applies to notifications and events, not arbitrary steps. Idempotency keys are still needed for external side effects. (Inference from the checkpoint model; not stated in the sources fetched.)

### Gaps
- The Go SDK's own Communicating-with-Workflows tutorial (Send/Recv/SetEvent/GetEvent Go signatures) was not fetched.
- No documented workflow patch/versioning API in the Go docs fetched.
- No stated delivery guarantee for ordinary steps in the Go docs.
- Worker/concurrency limit defaults for the Go SDK are not documented in the fetched pages.
- Latest version and release cadence are not verified from the GitHub Releases page (empty in capture).

## Maturity and production users

### Takeaway
The Go SDK is at v1.x per the upgrading guide, with 873 GitHub stars at capture. The docs for Python and TypeScript are more complete than the Go docs. I found no independent case-study list of production Go users. Maturity looks beyond a toy, but this research did not validate it with independent production reports. (I did not check the age of the Python or TypeScript repos.)

### Cited Findings
- Positive practitioner report (HN, mirror site): "much easier to integrate than Temporal and it Just Uses Postgres(tm)" — [HN thread via mirror](https://hn.svelte.dev/item/43574767) (snippet only; the snippet came from the Hatchet discussion page, so treat as anecdotal)
- Show HN for DBOS TypeScript: "Lightweight Durable Execution Built on Postgres" — [Show HN](https://hn.svelte.dev/item/42727970) (snippet only)

### Gaps
- No public list of production Go users was found. Vendor logo pages and case studies were not fetched.
- Production-scale Go throughput reports were not found.

## Cost to self-host and depend on

### Takeaway
DBOS Transact (OSS) is free to self-host: MIT, Postgres only. The paid surface is Conductor (management) and DBOS Cloud. Self-hosted Conductor is a sales-quoted enterprise license.

### Cited Findings
- Pricing page (footer © 2026; no as-of date in page): Pro $99/month (2 seats, 3 apps, 1M checkpoints then $50 per million); Teams $499/month (10 seats, 10 apps, 10M checkpoints then $40 per million); Enterprise custom, includes SSO/SAML and self-hosted Conductor as an option — [DBOS pricing](https://dbos.dev/pricing)
- Billing unit is checkpoints: each workflow invocation and each step is one — [DBOS pricing](https://dbos.dev/pricing)
- DBOS Transact is described as "free forever" open source, but self-hosting is not listed under any tier — [DBOS pricing](https://dbos.dev/pricing)
- Operational burden: Postgres plus whatever runs the app. The vendor says DBOS needs no new infrastructure if Postgres already exists — [DBOS vs Temporal comparison](https://docs.dbos.dev/explanations/comparing-temporal). Temporal in contrast needs a server and Cassandra or Elasticsearch — same source.
- The vendor claims 2-10x lower cost than Temporal (snippet only, [DBOS vs Temporal 2026 comparison](https://dbos.dev/compare/dbos-vs-temporal)); not verified.

### Inferences
- For a self-hosted kernel without Conductor, the cost is Postgres operations plus engineering time. There is no license cost.
- Checkpoint-based pricing matters only for DBOS Cloud or Conductor, not for OSS self-hosting.

### Gaps
- Real self-hosted Postgres sizing for the checkpoint write rate is not documented.
- Self-hosted Conductor price is not public.

## Lock-in

### Takeaway
Lock-in is low at the code level, moderate at the data/operations level. Workflows are ordinary Go functions with `dbos.` wrappers and a Postgres schema. Replacing DBOS means rewriting the wrappers and migrating in-flight state.

### Cited Findings
- Code is annotated functions: `dbos.RunWorkflow`, `dbos.RunAsStep`, `dbos.Sleep`, `dbos.Send`/`Recv`, queues — [Go programming guide](https://docs.dbos.dev/golang/programming-guide); [Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)
- Workflow state is in your own Postgres, and the vendor says it is queryable via SQL — [DBOS vs Temporal comparison](https://docs.dbos.dev/explanations/comparing-temporal)
- DBOS has a migration guide from Temporal, implying the reverse is also a migration (not verified)
- Version-matching recovery (`ApplicationVersion`) means in-flight workflows are tied to deployed code hashes — [Workflow tutorial](https://docs.dbos.dev/golang/tutorials/workflow-tutorial)

### Inferences
- The schema is DBOS-internal. Depending on the internal tables for analytics or migration is fragile across major versions. Wrap access behind your own repository layer.

### Gaps
- DBOS system-table schema stability guarantees were not found.

## Known limitations and criticisms

### Takeaway
Criticisms in the sources are mostly generic (idempotency, deterministic replay limits, AI-step fit, business model). I found no substantive, specific published critique of the Go SDK. Evidence is thin and mostly from blogs and aggregator-mirrored HN threads.

### Cited Findings
- Durable execution does not remove the need for idempotency. A commenter on a Hatchet HN thread: "everything you write in a durable execution engine must be idempotent" — [HN thread via mirror](https://hn.svelte.dev/item/43574767) (snippet only)
- Diagrid notes that probabilistic AI steps may need extra integration because DBOS targets deterministic, TypeScript-centric workflows — [Diagrid FAQ](https://www.diagrid.io/faq/alternatives-dbos-inngest/what-are-the-underappreciated-integration-costs-when-self-building-a-durable-execution-layer-on-temporal-c) (snippet only; competitor source)
- A DEV author questioned the business model, noting paid offerings centre on Conductor, support and hosting — [DEV Community](https://dev.to/pvgomes/durable-execution-is-something-you-install-jfe) (snippet only)
- A DEV author argues durable execution "does not repeal distributed systems" and idempotency still needs handling at the edges — [DEV Community](https://dev.to/pvgomes/durable-execution-is-something-you-install-now-578p) (snippet only)
- A commenter argued Hatchet handles cancellation more cleanly than DBOS — HN, via mirror (snippet only)
- Replay/stack-resume limit: one post argues no runtime truly resumes a call stack; durable APIs approximate it — [blog.julik.nl](https://blog.julik.nl/2026/01/on-the-way-to-step-functions-part-1) (snippet only; general, not DBOS-specific)

### Inferences
- Known weak spots relevant to this kernel: no documented in-place workflow patching; version-hash recovery; idempotency for external side effects; Go SDK maturity relative to Python/TS.

### Gaps
- No independent, benchmarked comparison of DBOS Go against Temporal or Restate was found. The only benchmark referenced is DBOS's own (`dbos-inc/durable-execution-benchmark`), not fetched.

## Comparison with Temporal and Restate

### Takeaway
DBOS's own comparison positions it as an embedded, Postgres-only alternative to Temporal's external server. The claims are vendor-authored. I did not find a third-party head-to-head with Restate.

### Cited Findings
- DBOS's stated comparison: Temporal needs a central server, workers and data stores (Cassandra, Elasticsearch); DBOS needs only Postgres; code change is "7 lines" vs ">100 lines" and two-service rearchitecture for Temporal — [DBOS vs Temporal](https://docs.dbos.dev/explanations/comparing-temporal); [DBOS blog benchmark](https://www.dbos.dev/blog/durable-execution-coding-comparison) (snippet only for the benchmark)
- DBOS calls its architecture "simpler to adopt and operate," framed as "In our opinion" — [DBOS vs Temporal](https://docs.dbos.dev/explanations/comparing-temporal)
- Third-party ToolRadar lists both as freemium and picks Temporal, with thin reasoning — [ToolRadar](https://toolradar.com/compare/dbos-vs-temporal) (snippet only; low-quality source)
- Restate: no fetched source. Earendil's Absurd comparison page exists (snippet only; not about Restate specifically): [Absurd comparison](https://earendil-works.github.io/absurd/comparison)

### Inferences
- DBOS is the closest of the three to a hand-written Postgres journal in operational shape. Its advantage over a hand-written journal is the step/workflow runtime, recovery loop, queues, durable sleep and notifications, which you would otherwise build.

### Gaps
- No Restate comparison source was fetched.
- No independent third-party comparison with Temporal beyond the ToolRadar listing.

## Summary for the report writer

- Strong points: in-process, Postgres-only operation; MIT OSS; durable sleep and durable send/recv with timeouts documented in the Go SDK; durable queues; no extra server.
- Weak points in the evidence: Go-specific docs are thinner than Python/TS. There is no documented patch/versioning API. Version-hash recovery constrains deploys. SQLite is a dev/test option only. Most positive claims are vendor-authored. No independent production case studies were found.
- Cost: no license fee for OSS self-hosting; Conductor is sales-quoted for self-hosting.
- Unverified items to check directly before a decision: the Communicating-with-Workflows Go tutorial (signatures of Send/Recv/SetEvent/GetEvent and timeouts); workflow versioning docs; Conductor license terms at dbos.dev/conductor-license; the DBOS Go release notes for v1.6 to v1.8; the durable-execution benchmark repo.
