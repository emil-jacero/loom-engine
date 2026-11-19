# Deep dive: Mastra

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 69, "extra": 23, "confirmed": 9, "weakened": 3, "refuted": 0, "gaps": 6}.

Mastra is an Apache-2.0 TypeScript framework for agents and workflows. It has a paid hosted Platform, an enterprise-licensed tier for RBAC, SSO and the Helm chart, and a beta software-factory product.

**Role for Loom:** partial rival. Mastra already ships much of what Loom plans: durable suspend/resume, tool approvals, step time travel, feedback records, scorers, sandboxes, schedules and cost caps. But it is a code-first TypeScript library. Approvals have no approver model and role control is paid EE. No feedback-to-recall loop or side-effect-safe replay was found. Factory overlaps most for software teams.

## Findings

### deploy_licence (verified)

The core repo is Apache-2.0. Code in any ee/ directory (such as packages/core/src/auth/ee/) is source-available under the Mastra Enterprise Edition License v2.0, effective 2026-09-22. Production use needs a written agreement and a licence key. Development and testing are free. The licence bars offering EE features to third parties as a hosted service and does not address multi-tenant use. The Helm chart (0.2.0, 2026-08-26) is Enterprise only. It needs Postgres, plus Redis to scale. An open Beta Kubernetes guide with plain manifests names no licence.

- https://github.com/mastra-ai/mastra/blob/main/LICENSE.md
- https://github.com/mastra-ai/mastra/blob/main/ee/LICENSE
- https://github.com/mastra-ai/mastra
- https://mastra.ai/integrations/deploy/kubernetes-helm
- https://mastra.ai/blog/introducing-mastra-helm-chart
- https://mastra.ai/integrations/deploy/kubernetes

### teams_ops (mixed)

Hosted Platform, priced per workspace per month: Free $0, Starter $25, Team $250 (three projects, SOC 2 report), and Enterprise at a custom price with RBAC, SSO and audit logs (verified). The Platform adds organisations, environments and team alerts by Slack, email or webhook (docs). Self-hosted: API-route auth and Studio with Simple Auth or JWT need no licence. RBAC, FGA, third-party Studio sign-in and Agent Builder need EE in production (docs). Tracing gives token counts and cost estimates. Multi-project tenancy in the open-source core: not found in the pages read.

- https://mastra.ai/pricing
- https://mastra.ai/docs/mastra-platform/overview
- https://mastra.ai/docs/license
- https://mastra.ai/docs/studio/auth
- https://mastra.ai/docs/deployment/studio
- https://mastra.ai/docs/observability/overview

### momentum (docs)

The vendor blog shows frequent 2026 launches: Helm chart (26 Aug), Factory beta (8 Sep), EE licence v2.0 (22 Sep), Knowledge alpha (4 Nov), Custom Harness Program (5 Nov), Ring Signals (6 Nov, title only), Starter plan and FDE (10 Nov), Mastra Forward (11 Nov), Custom Factory Program (16 Nov), and new Factory capabilities with HITL approvals (18 Nov). Much of the new work is labelled beta, alpha or experimental. Release notes, contributor counts and adoption figures were not read.

- https://mastra.ai/blog
- https://mastra.ai/blog/mastra-platform-starter-plan
- https://mastra.ai/blog/announcing-mastra-factory-beta
- https://mastra.ai/blog/announcing-new-capabilities-in-mastra-factory
- https://mastra.ai/blog/introducing-knowledge
- https://github.com/mastra-ai/mastra/blob/main/ee/LICENSE

### gates_waits (mixed)

Core features, with no edition label and not on the EE list. Tool approval is set with requireApproval or requireToolApproval and resolved in app code with approveToolCall() or declineToolCall() by runId. There is no approver, role, expiry or reminder (verified). Workflow suspend()/resume() snapshots persist across restarts in your storage. No maximum wait is stated, and resume works from anywhere with no caller check (verified). Active runs restart after a crash (verified). The built-in runner is the default, Inngest is supported and Temporal is experimental. Cron schedules exist; event triggers were not found (docs).

- https://mastra.ai/docs/agents/agent-approval
- https://mastra.ai/docs/workflows/suspend-and-resume
- https://mastra.ai/docs/workflows/overview
- https://mastra.ai/docs/deployment/workflow-runners
- https://mastra.ai/docs/workflows/scheduled-workflows.md
- https://mastra.ai/docs/harness/schedules.md
- https://mastra.ai/docs/license

### involvement (docs)

Core features, with no edition badge. Approval can be set per request or per tool, combined with OR. For stream and generate calls, requireToolApproval can be a function that decides per call. Durable and stored agents take only a boolean. Approvals propagate up through nested subagents. EE RBAC and FGA execute permissions gate who can run agents. No page says they cover approve or resume. Factory stages run with or without HITL approval, and plans can be approved in Slack. Who may approve is not stated. Per-person profiles and step takeover: not found in the pages read.

- https://mastra.ai/docs/agents/agent-approval
- https://mastra.ai/docs/agents/human-in-the-loop
- https://mastra.ai/docs/studio/auth
- https://mastra.ai/docs/license
- https://mastra.ai/blog/announcing-new-capabilities-in-mastra-factory

### record_replay (mixed)

Core, open-source, with no badge. A snapshot holds step statuses, outputs, workflow input and suspend/resume payloads (docs). Time travel needs storage. It starts at a chosen step and rebuilds earlier results from the snapshot. A changed definition fails before anything runs (verified). New input for the target step appears only in a code comment. The reference suggests the same run is reused, not forked. It is silent on repeated model or tool calls and on side effects (docs). Interrupted steps re-run, so they must be idempotent (verified). Tracing is not a replay journal.

- https://mastra.ai/docs/workflows/snapshots
- https://mastra.ai/docs/workflows/time-travel
- https://mastra.ai/reference/workflows/run-methods/timeTravel
- https://mastra.ai/docs/workflows/overview
- https://mastra.ai/docs/observability/overview

### agents (docs)

Core, open-source: subagents (core 1.8.0) with their own model and tools, capped by maxSteps. An experimental MCP client works over stdio and Streamable HTTP, and an MCP server runs at /api/mcp. There are 13 remote or container sandbox backends. The default LocalSandbox is not isolated. Seatbelt or Bubblewrap isolation blocks the network by default. Inngest durable agents are Beta. TokenCostControl (edition unclear) caps cost per run or over a window, by default 7 days. Factory (beta, Apache-2.0 self-host template) runs sandboxed agents from GitHub, Linear and Slack. Local open models: not verified.

- https://mastra.ai/docs/subagents
- https://mastra.ai/docs/mcp/overview
- https://mastra.ai/docs/server/mcp
- https://mastra.ai/docs/sandbox/overview
- https://mastra.ai/reference/agents/inngest-agent
- https://mastra.ai/reference/processors/token-cost-control.md
- https://mastra.ai/blog/announcing-mastra-factory-beta
- https://github.com/mastra-ai/template-factory-self-hosted

### feedback_improvement (mixed)

Edition unclear (no badges). addFeedback() stores ratings, comments and corrections on a trace or span. Developers can list and delete them. The critic confirms that no page says feedback changes later runs. Scorers grade outputs live or on past traces. Versioned datasets and experiments compare prompts, models or code (docs). Working memory is Markdown that the agent edits. Observational memory recalls within a thread, or across a resource's threads with a recall tool. Knowledge (alpha) lets agents write what they learn. Factory addresses CodeRabbit review comments automatically. No automatic feedback-to-recall loop was found.

- https://mastra.ai/docs/observability/feedback
- https://mastra.ai/docs/evals/overview
- https://mastra.ai/docs/evals/experiments
- https://mastra.ai/docs/memory/working-memory
- https://mastra.ai/docs/memory/observational-memory
- https://mastra.ai/blog/introducing-knowledge
- https://mastra.ai/blog/announcing-new-capabilities-in-mastra-factory

## Ahead of Loom

- It ships today. Durable suspend/resume with crash recovery, cron schedules and tool approvals already work in the Apache-2.0 core. Loom is a design and an unfinished MVP.
- Time travel from a chosen step already exists. It rebuilds earlier step results from stored snapshots and refuses to run if the workflow definition changed. Loom's rewind and fork are not built yet.
- Tracing covers spans, token counts and cost estimates. Feedback records (ratings, comments, corrections) attach to a trace or span. Scorers, versioned datasets and experiments compare prompts, models and code, which is much of Loom's post-v1 Lab idea.
- It is broader on agents: subagents with their own models, an MCP client and server, 13 sandbox backends plus Seatbelt or Bubblewrap isolation, and a cost cap per run or rolling window (TokenCostControl).
- It has a product layer above the library. The hosted Platform has organisations, environments and team alerts. Factory (beta) is a board and stage product tied to GitHub, Linear and Slack, with HITL plan approval.

## Where Loom differs

- Loom routes gates to a team role, answered by a signed-in member, in the free edition. Mastra approvals are resolved by runId in app code, with no approver model. RBAC and FGA need an EE licence in production.
- Loom decides gates with closed answers, by a program first, then a classifier above a threshold, then a person. Every step ends in one closed outcome (done, ask, escalate, limit, invalid). Neither was found in Mastra.
- Loom gives each person an involvement profile above a project minimum, including taking over an agent step. Neither was found in the pages read.
- Loom journals every model response and the workspace digest after each tool call. It plans rewind to any tool call, fork as a new run, and declared side effects so a replay never acts outside. Mastra's time travel works per step, appears to reuse the same run, and is silent on side effects.
- Loom condenses feedback into a recall set that later runs receive automatically, and people can see and delete it. Mastra stores feedback for observability only. Loom workflows are data rather than TypeScript code, and Loom plans free multi-tenant Kubernetes hosting where Mastra's Helm chart is Enterprise only.

## Borrow

- Copy two time-travel guards: refuse with a clear error before running if the workflow definition changed, and block two replays of the same run at once.
- Copy the feedback record shape (free-form type, numeric value, optional comment, tied to a trace or span) and the dataset and experiment model as a template for the Lab.
- Copy TokenCostControl for per-period budgets: a cost cap per run or over a rolling window (by default 7 days), set to block or warn on breach.
- Avoid Mastra's gaps, and use them as Loom's selling points: resume can be called from anywhere with no caller check, and role control sits behind a paid licence. Consider exposing Loom runs and gates over MCP, as Mastra does at /api/mcp.

## Still open

- Do EE RBAC or FGA permissions control the approve-tool-call and resume routes? The files packages/core/src/auth/ee/capabilities.ts and fga-check.ts were not read.
- What licence covers Factory's own code beyond the Apache-2.0 self-host template? Who may approve a stage or plan, and can Factory run on Kubernetes?
- Does time travel call models and tools again for re-run steps? Does it overwrite the original run or fork a new one?
- What does Enterprise cost? May one EE install serve many internal teams or external clients, given the ban on offering EE features as a hosted service?
- Do Ring Signals, Knowledge or harness goals (whose run budget is undefined) learn from review corrections? Do they support event triggers or long-lived looping agents with caps?

## Corrections to the earlier report

- Report: A Helm chart is known only from a search snippet (August 2026). Evidence: The Helm guide and blog were fetched. Chart 0.2.0 was published 2026-08-26 and is Enterprise only, pulled from a private OCI registry. The licence key is needed to pull it and at runtime in production. It needs Postgres, Redis for scaling and background workers, and optionally an S3-compatible store. A separate open Kubernetes guide (Beta) gives plain manifests and names no licence. (https://mastra.ai/integrations/deploy/kubernetes-helm)
- Report: The ee/ auth code needs a licence. Evidence: True for production only. The Enterprise Edition License v2.0 (effective 2026-09-22) requires a written agreement and a licence key; development and testing are free. The licence page lists third-party Studio sign-in, RBAC, FGA and Agent Builder as EE. API-route auth and Studio with Simple Auth or JWT are not EE. The licence also bars offering EE features to third parties as a hosted or managed service. (https://mastra.ai/docs/license)
- Report: No role-routed gates found. Evidence: Still true for core approvals, which approveToolCall() or declineToolCall() resolve by runId with no approver model. The statement is incomplete, though. EE RBAC and FGA define execute permissions, but no page shows them covering approve or resume. Factory stages have HITL approvals and Slack plan approval, and the approver is not named. (https://mastra.ai/docs/studio/auth)
- Report: Observability known only from a snippet. Evidence: The overview page was fetched. Spans cover agent runs, workflow steps, tool calls and model calls, with inputs, outputs, token usage, timing and automatic cost estimates. Feedback records (ratings, comments, corrections) are stored with addFeedback(). No edition label is shown. (https://mastra.ai/docs/observability/overview)
- Report: A TypeScript library, not a team platform. Evidence: Partly wrong. The core is a library, but the paid hosted Platform adds organisations, environments, hosted Studio and Server, and team alerts by Slack, email or webhook. Studio supports roles, which need EE in production. (https://mastra.ai/docs/mastra-platform/overview)
- Report: A TypeScript library, not a team platform. Evidence: Mastra Factory is an open-source software factory in beta (2026-09-08, updated 2026-11-18). It connects GitHub, Linear and Slack to configurable boards and stages, with optional HITL approvals and sandboxed agents. Its self-host template is listed as Apache-2.0. (https://mastra.ai/blog/announcing-mastra-factory-beta)
- Report: suspend() and resume() store snapshots that survive restarts in your own storage; the longest wait is not stated. Evidence: The longest wait is still not stated. The evidence adds automatic crash recovery: active runs restart on server start, a recovery loop runs about every 60 seconds, and leases expire after 15 seconds. It also adds sleep() and sleepUntil(). Step-level time travel from stored snapshots also exists, and the report did not mention it. (https://mastra.ai/docs/workflows/overview)

## Claims the critic weakened or refuted

- weakened: The Helm chart expects an external Postgres via DATABASE_URL, with no Redis or object store mentioned. Note: True of the blog only. The Helm guide lists Postgres as required, Redis for scaling and background workers ("distributed PubSub backend and shared cache"), and an optional S3-compatible store. It also says "Nothing stateful is bundled." (https://mastra.ai/integrations/deploy/kubernetes-helm)
- weakened: Time travel works only if the workflow definition is unchanged. Note: The page does not require an unchanged definition. It says that if the definition changed (for example a renamed step), time travel "fails with a descriptive error before anything executes" and the snapshot is left unchanged. (https://mastra.ai/docs/workflows/time-travel)
- weakened: The feedback docs do not say recorded feedback changes later agent runs. Feedback is stored, queried and exported as observability data. Note: The substance holds: no consumer of feedback in later runs, and it targets only traces or spans. But the claim's "quote" is the researcher's paraphrase, not page text. The page also gives no edition, so "open-source" is unsupported. (https://mastra.ai/docs/observability/feedback)
