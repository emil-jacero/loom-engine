# Durable-execution engines and serverless workflow platforms for AI agents (as of Nov 2026)

Scope: Temporal, Restate, Inngest (AgentKit), DBOS, Trigger.dev, Hatchet, Golem, Cloudflare Workflows and Agents SDK, Vercel Workflow (Workflow DevKit), AWS Lambda durable functions, Orkes/Conductor.

Method note: Licences were read from each repo's LICENSE file. Other facts come from official docs fetched in this session, or from search-result snippets where marked. Several official doc URLs returned 404 (Restate, Temporal timers, Hatchet, Orkes blog, Golem learn pages on a second fetch), so those gaps are listed, not filled. Roughly 20 tool calls were used, above the ~15 guideline, to cover 11 products.

## Temporal

### Takeaway
Temporal is MIT-licensed and has the most mature OpenAI Agents SDK integration found, a Python plugin that turns model calls into Activities. Its self-hosting and long-wait limits were not verified from fetched pages in this session.

### Cited Findings
- Licence: MIT. — [temporalio/temporal LICENSE](https://github.com/temporalio/temporal/blob/main/LICENSE)
- OpenAI Agents SDK plugin: `OpenAIAgentsPlugin` (import `temporalio.openai_agents`) attaches to the Client. `Runner.run` is redirected so each model call is an Activity. Tools wrapped with `activity_as_tool()` run as Activities, while plain `@function_tool` runs in the Workflow. MCP operations and sandbox operations also run as Activities. — [Temporal docs, OpenAI Agents SDK](https://docs.temporal.io/develop/python/integrations/openai-agents)
- Human-in-the-loop: `HostedMCPTool` with `require_approval` calls `on_approval_request`, which runs in Workflow context and must be deterministic. An external human answer is delivered through a Signal or Update. — [Temporal docs](https://docs.temporal.io/develop/python/integrations/openai-agents)
- Packaging: `uv add temporalio-openai-agents`; requires Python 3.10+ and Temporal Python SDK 1.33.0+. Older `temporalio[openai-agents]` / `temporalio.contrib.openai_agents` path is replaced in 1.0.0+. — [Temporal docs](https://docs.temporal.io/develop/python/integrations/openai-agents)
- Status: launched as public preview 30 Jul 2025; described as GA for the Python integration on 23 Mar 2026. Source is a search-result snippet, not a fetched first-party page. — [Temporal blog](https://temporal.io/blog/announcing-openai-agents-sdk-integration); [Business Wire launch, 30 Jul 2025](https://www.businesswire.com/news/home/20250730783559/en/Temporal-and-OpenAI-Launch-Integration-for-Enterprises-Developing-Production-Agents)
- TypeScript version exists; `agentAsTool` exposes a nested Agent as a tool with durable model calls. — [Temporal docs, TypeScript](https://docs.temporal.io/develop/typescript/integrations/openai-agents.md) (from search snippet)
- Self-hosting: the self-hosted guide says to "Choose a deployment approach (Docker, Kubernetes, or manual)" and to configure Visibility storage. It does not name the persistence store, and no Helm chart is mentioned on that page. — [Temporal self-hosted guide](https://docs.temporal.io/self-hosted-guide)
- Waits and signals: the timers page (https://docs.temporal.io/workflow-execution/timers-and-delays) returned 404, so wait limits and compute-while-waiting are not verified.

### Inferences
- The OpenAI Agents SDK integration makes Temporal the closest "engine you build on" to Loom's kernel for agent loops, with the same split (orchestration in the workflow, I/O in activities) that Loom would need to replicate.
- The Python integration requires explicit wrapping of I/O tools (`activity_as_tool`). Plain function tools that do I/O inside a workflow are a determinism trap, and this is the same class of problem Loom must handle in its sandboxed steps.

### Gaps
- Persistence backends for self-hosting (not stated on fetched pages; not verified from memory this session).
- Max wait for signals/timers and whether waiting costs compute: not found (timers page 404).
- Namespaces/multi-tenancy, reset/replay features: not verified.
- Temporal Cloud pricing and cloud-only features: not checked.

## Restate

### Takeaway
Restate is under the Business Source License 1.1, not an OSI-approved open source licence. No agent-specific or self-hosting facts were verified this session; most of its page fetches failed.

### Cited Findings
- Licence: Business Source License 1.1. — [restatedev/restate LICENSE](https://github.com/restatedev/restate/blob/main/LICENSE)
- Self-hosting, Kubernetes, storage, and cloud-only tier: docs page https://docs.restate.dev/category/deploy returned 404. Not found.
- Agent SDK or LLM helpers: not found in searches. The one "Restate durable execution AI agents 2026" search returned no Restate-specific results.

### Inferences
- A BSL licence means any Loom-adjacent use that offers Restate as a hosted service to third parties is restricted until the change date. That is relevant if Loom ever wants to bundle it.

### Gaps
- Almost everything: self-hosting, waits, agent features, tenancy, replay. Needs a second research pass with working doc URLs.

## Inngest (incl. AgentKit)

### Takeaway
Inngest's server is under SSPL v1.0 with an Apache 2.0 future grant after three years. Self-hosting on Kubernetes via Helm is supported, with SQLite as the default store. Waits are cheap, documented as holding no worker. AgentKit's licence and the `step.ai` claim come only from third-party sources.

### Cited Findings
- Licence: Server Side Public License v1.0, with a Grant of Future License to Apache 2.0 on the third anniversary of release. SSPL section 13 requires making the full service source available to third parties who run it as a service. — [inngest/inngest LICENSE.md](https://github.com/inngest/inngest/blob/main/LICENSE.md)
- Self-hosting: the default is SQLite, which "does not support scaling beyond a single node." Postgres and external Redis are optional (`postgres-uri`, `redis-uri`). Helm chart `inngest/inngest-helm` is supported on K8s 1.20+ and Helm 3.0+. — [Inngest self-hosting docs](https://www.inngest.com/docs/self-hosting)
- Multi-tenancy in the OSS server: not documented on that page. The queue is described as "multitenant-aware," but that refers to queue design, not a tenant feature.
- Waits: `step.waitForEvent()` pauses until a matching event or timeout. Examples use `timeout: "24h"`; no maximum timeout is stated. The page says a waiting run "holds no worker and no connection." — [Inngest durable agents](https://www.inngest.com/docs/learn/durable-agents)
- LLM calls: the first-party page runs model calls inside `step.run()`, and each completed call is checkpointed. It does not mention `step.ai`. — [Inngest durable agents](https://www.inngest.com/docs/learn/durable-agents)
- Human approval: implemented as `waitForEvent` plus an `agent/approval.response` event sent by the app. No built-in approval UI is described on that page. — [Inngest durable agents](https://www.inngest.com/docs/learn/durable-agents)
- AgentKit (third-party sources only): TypeScript framework on Inngest's runtime with `createAgent` and `createTool`; a `useAgent` React hook streams progress to the frontend; the licence is claimed as Apache 2.0, first released in 2024; `step.ai` wraps model calls. — [Inngest blog, useAgent](https://www.inngest.com/blog/agentkit-useagent-realtime-hook) (for the hook); other claims from search-result pages only (Connic, PromptLayer, Nylas guides). Licence and `step.ai` are unverified against the AgentKit repo.
- Cloud-only features: not checked.

### Inferences
- Inngest is the simplest model in this set for an app team: functions live in your app, and the server is a durable event broker. SSPL is a practical barrier for a company that wants to host Inngest as a managed service.

### Gaps
- Replay, fork, or reset of a run: not verified.
- AgentKit repo licence and the current status of AgentKit versus the newer Inngest agent docs: not verified.
- Max waits in practice: no maximum stated.

## DBOS (DBOS Transact)

### Takeaway
DBOS Transact is an MIT-licensed library that needs only Postgres. Suspension during long waits is documented as an Enterprise feature, and production use points to the Conductor control plane.

### Cited Findings
- Licence: MIT, copyright DBOS, Inc. (2024). — [dbos-inc/dbos-transact-py LICENSE](https://github.com/dbos-inc/dbos-transact-py/blob/main/LICENSE)
- Requirements: "no separate orchestration server and no infrastructure required besides Postgres." Kubernetes is named as a platform for running multiple servers but has no guidance. For production, DBOS recommends Conductor, the control plane. — [DBOS architecture docs](https://docs.dbos.dev/architecture)
- Long waits: "Suspend workflows during long sleeps or waits for messages, so they use no resources until they wake" is listed as a DBOS Transact Enterprise feature. — [DBOS architecture docs](https://docs.dbos.dev/architecture)
- Agent integrations: Pydantic AI integration (`DBOSAgent`, with a note that it is to be removed in v3 in favour of `DBOSDurability`). — [Pydantic AI docs](https://pydantic.dev/docs/ai/integrations/durable_execution/dbos/index.md) (from search snippet). Also checkpoints every LLM and tool call. — [DBOS blog](https://dbos.dev/blog/ai-agents-do-weird-stuff-and-how-to-fix-it) (from search snippet)
- Customer: Yutori runs agentic AI on DBOS. — [DBOS case study](https://www.dbos.dev/case-studies/yutori-large-scale-durable-agentic-ai) (from search snippet)
- Unverified third-party claim: a DEV Community post says DBOS released "DBOSify" (a Temporal-Python-compatible drop-in on Postgres) and a Vercel AI SDK integration on 20 Jul 2026. Not confirmed against a DBOS announcement. — [DEV Community](https://dev.to/mr_manushukla/durable-ai-agents-without-temporal-exactly-once-workflows-on-postgres-with-dbos-2026-5a6n)
- Recovery: workflows resume "from the last completed step." No fork feature is described on the architecture page. Conductor's dashboard can "restart any workflow from a specific step." — [DBOS architecture docs](https://docs.dbos.dev/architecture)

### Inferences
- DBOS is the closest to a "Postgres-only" durable engine, a good comparison point for Loom's store choice if Loom stays Postgres-first.

### Gaps
- Conductor's pricing and whether it is required for multi-tenancy: not checked.
- Whether durable sleep/recv holds compute in the OSS library: the docs only list it as an Enterprise feature.

## Trigger.dev

### Takeaway
Trigger.dev is Apache 2.0. Self-hosting uses containers with Postgres and Redis (Docker Compose or Kubernetes). Warm starts, auto-scaling, checkpoints, and dedicated support are cloud-only.

### Cited Findings
- Licence: Apache License 2.0, with no directory carve-outs found in the LICENSE file. — [triggerdotdev/trigger.dev LICENSE](https://github.com/triggerdotdev/trigger.dev/blob/main/LICENSE)
- Self-hosting: "a set of containers running on your own infrastructure," with a webapp and worker that scale separately. The webapp "includes the dashboard and other services like Redis and Postgres." Docker Compose and Kubernetes guides exist; a Helm chart is mentioned. — [Trigger.dev self-hosting overview](https://trigger.dev/docs/self-hosting/overview)
- Cloud-only: warm starts, auto-scaling, checkpoints, dedicated support. — [Trigger.dev self-hosting overview](https://trigger.dev/docs/self-hosting/overview)
- Object storage requirement: not mentioned on that page.

### Inferences
- Trigger.dev's checkpoint feature being cloud-only means that a self-hosted deployment does not get the same resume behaviour as the cloud product. That gap matters for Loom's self-host positioning.

### Gaps
- Waits, human approvals, agent SDK features, tenancy, replay: not fetched this session.

## Hatchet

### Takeaway
Hatchet's repo is MIT. No product or self-hosting facts were verified this session: both docs pages returned 404.

### Cited Findings
- Licence: MIT. — [hatchet-dev/hatchet LICENSE](https://github.com/hatchet-dev/hatchet/blob/main/LICENSE)
- Docs (hatchet.run/docs) and self-hosting Kubernetes/Helm page: both 404. Not found.

### Inferences
- None beyond the licence.

### Gaps
- Self-hosting store and K8s support, durable waits, agent features, tenancy: all not found. Needs a second pass.

## Golem

### Takeaway
Golem's licence is BSL 1.1 and it converts to Apache 2.0 after four years. It markets itself as "an open-source runtime for AI agents," with per-agent memory and filesystem and a self-hosting path. Its durability model (oplog/replay) was not verified.

### Cited Findings
- Licence: BSL 1.1, licensor Golem Cloud, Inc., converts to Apache 2.0 after four years. Production use is allowed except offering Golem as a hosted application platform or runtime for third parties. — [golemcloud/golem LICENSE](https://github.com/golemcloud/golem/blob/main/LICENSE)
- Self-hosting: "run Golem on your machine from a single binary, on your own infrastructure, or on Golem Cloud." Deployment options include an all-in-one server, a fixed cluster, VM, Docker, and Kubernetes. — [learn.golem.cloud](https://learn.golem.cloud/)
- Agent model: each agent "survives crashes, restarts, and deployments without repeating finished work"; each has its own memory and filesystem; permission cards limit agent actions. — [learn.golem.cloud](https://learn.golem.cloud/)
- Version: the page shows v1.6 as current, with a 2026 copyright; no release date given. — [learn.golem.cloud](https://learn.golem.cloud/)
- Cloud-only features: not stated.

### Inferences
- Golem is the only product here that treats the agent as the unit of durability, which differs from Loom's workflow-run model.

### Gaps
- Oplog/replay model, waits and approvals, multi-tenancy: not verified (the concept page was not in the fetched content).

## Cloudflare Workflows and Agents SDK

### Takeaway
Cloudflare Workflows is a Workers-hosted durable execution product that is generally available. Its agent integration (Agents SDK v0.3.7) splits durable steps (`step.do`) from non-durable progress updates. It runs only on Cloudflare; no self-hosting path was found.

### Cited Findings
- Workflows is GA: [Cloudflare blog, GA announcement](https://blog.cloudflare.com/workflows-ga-production-ready-durable-execution/) (from search snippet).
- Each `step.do()` is a checkpoint; completed steps are not re-run on crash, and failed steps retry with backoff. `waitForEvent()` can pause a workflow for hours or days. — [Cloudflare durable agents guide](https://developers.cloudflare.com/workflows/get-started/durable-agents) (from search snippet)
- Inside `run()`, `step.do()`, `step.mergeAgentState()`, and `step.reportComplete()` are durable, while `this.reportProgress()` and `this.broadcastToClients()` are non-durable and may repeat on retry. — [Agents SDK workflows docs](https://developers.cloudflare.com/agents/concepts/workflows) (from search snippet)
- Agents SDK v0.3.7 (3 Feb 2026) added the Workflows integration. — [Cloudflare changelog](https://developers.cloudflare.com/changelog/2026-02-03-agents-workflows-integration) (from search snippet)
- Think harness guidance: use Workflows when the workflow owns the process (durable orchestration, approval gates); use `startFiber()` for app-owned idempotent agent jobs. — [Cloudflare Think workflows docs](https://developers.cloudflare.com/agents/harnesses/think/workflows/index.md) (from search snippet)
- Licence and self-hosting: not checked. Cloudflare Workflows is a platform service.

### Inferences
- Cloudflare splits "the agent as a live actor" (Agents SDK, Durable Objects) from "the run to completion" (Workflows). That split is a useful comparison for Loom's run model.

### Gaps
- Tenancy, replay/reset of a run, approval UI: not found in fetched sources.
- Pricing and limits: not checked.

## Vercel Workflow (Workflow DevKit / Vercel Workflows)

### Takeaway
Vercel Workflows runs on the open-source Workflow SDK (JS/TS, Python beta). Waits from minutes to months are supported, and the managed service is Vercel-hosted, with a World adapter for other infrastructure such as Postgres. Human approval is built in through Chat SDK's `requestApproval`.

### Cited Findings
- Vercel Workflows is "durable code that can retry failed steps, wait for external events, and resume across crashes and deployments." It builds on the open-source Workflow SDK. — [Vercel docs, Workflows](https://vercel.com/docs/workflows) (last updated 2026-09-04)
- Waits: "Pause for minutes or months, then resume from the exact point." Sleep and hooks are documented. — [Vercel docs, Workflows](https://vercel.com/docs/workflows)
- Agents: `WorkflowAgent` (from `@ai-sdk/workflow`) runs an AI SDK agent loop in a workflow with durable model and tool steps. eve is Vercel's agent framework with built-in approvals. — [Vercel docs, Workflows](https://vercel.com/docs/workflows)
- Approvals: Chat SDK's `requestApproval` suspends the workflow until a click or timeout, with `approvers` to restrict who decides; "uses no compute while suspended." — [Vercel docs, Workflows](https://vercel.com/docs/workflows)
- Self-hosting: a "World adapter" can run it elsewhere, such as the Postgres World. The local World needs no setup. — [Vercel docs, Workflows](https://vercel.com/docs/workflows)
- Multi-region run pinning; data retention controls; usage-based pricing (Events, Data Written, Data Retained). — [Vercel docs, Workflows](https://vercel.com/docs/workflows)
- Access control: team owners can read decrypted run data; a "Workflow Run Data Viewer" permission grants this to non-owners. — [Vercel docs, Workflows](https://vercel.com/docs/workflows)
- Licence of the Workflow SDK repo: not checked.

### Inferences
- Vercel's approval flow is tied to Chat SDK (Slack-style) rather than a generic approval UI. That is the closest match in this set to Loom's "who answers each gate" feature, though it is per-team and not per-role.

### Gaps
- Licence of the Workflow SDK, replay/fork features, tenancy beyond teams: not verified.

## AWS Lambda durable functions

### Takeaway
Lambda durable functions run within Lambda, with checkpoint and replay and waits of up to one year that incur no compute charge. Human-in-the-loop is an explicit use case. It is AWS-only and is not self-hostable.

### Cited Findings
- Durable executions "can execute for up to one year." Waits "suspend execution without incurring compute charges." — [AWS Lambda docs, durable functions](https://docs.aws.amazon.com/lambda/latest/dg/durable-functions.html)
- Replay: the function re-runs from the beginning, skipping completed checkpoints. — [AWS Lambda docs](https://docs.aws.amazon.com/lambda/latest/dg/durable-functions.html)
- SDKs: JavaScript, TypeScript, Python, Java, Go, and C# (.NET). — [AWS Lambda docs](https://docs.aws.amazon.com/lambda/latest/dg/durable-functions.html)
- Versus Step Functions: durable functions run inside Lambda with standard languages; Step Functions is a graph-based DSL with visual design and integrations to 220+ services. — [AWS Lambda docs](https://docs.aws.amazon.com/lambda/latest/dg/durable-functions.html)
- Agent-specific features: the page names "AI workflows" as a use case but gives no LLM helper or approval UI.

### Inferences
- AWS is the strongest "no-ops" option for the wait-and-compute question, but it is closed-source and cloud-only.

### Gaps
- Launch date: not stated on the page.
- Tenancy and replay tooling: not verified.

## Orkes / Conductor

### Takeaway
Conductor OSS is Apache 2.0. The Orkes agentic-workflow page returned 404, so the Orkes agent features are not verified.

### Cited Findings
- Licence: Apache License 2.0 for conductor-oss/conductor. — [conductor-oss/conductor LICENSE](https://github.com/conductor-oss/conductor/blob/main/LICENSE)
- Orkes agentic-workflows blog: 404. Not found.

### Gaps
- Agent features, human tasks, self-hosting requirements, licensing of Orkes Cloud: not found.

## Cross-cutting observations for Loom

- Licences cluster into three groups: MIT/Apache (Temporal, DBOS, Hatchet, Trigger.dev, Conductor), source-available with future open-source grants (Inngest SSPL, Restate BSL, Golem BSL), and closed or platform-only (AWS, Cloudflare, Vercel-managed). Any Loom comparison about open-source should cite these.
- Waiting for days without compute is now standard across the platforms that were verified (Inngest, DBOS (Enterprise), Cloudflare, Vercel, AWS). Loom's claim to survive days at gates is therefore not a differentiator by itself. Its differentiators in this set are team roles that decide who answers a gate, and run forking, both of which are absent from every verified doc.
- Self-hosting on K8s is supported by Inngest (Helm), Trigger.dev (containers, K8s guide), Golem (K8s option), and Temporal (K8s option). DBOS needs only Postgres.
- Verified gaps that the report writer should not fill from memory: Restate, Hatchet, Orkes, Cloudflare licence/tenancy, Temporal wait limits and persistence stores.
