# Deep dive: Kestra (open-source and Enterprise editions)

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 70, "extra": 23, "confirmed": 15, "weakened": 5, "refuted": 2, "gaps": 6}.

Kestra is an open-source (Apache 2.0) workflow orchestrator. Its flows chain plugin tasks, including AI agent tasks and pause steps. A paid Enterprise edition adds governance, tenants and assigned approvals.

**Role for Loom:** partial rival. Kestra already ships durable, self-hosted workflows on Kubernetes with pause gates, open-source agent tasks with token budgets, and task-level replay. A team weighing Loom would look at it. But it is a general orchestrator. Open-source gates are unassigned and behind a shared login, and the pages read show no feedback loop, per-person involvement or tool-call-level rewind.

## Findings

### deploy_licence (mixed)

Open-source core is plain Apache 2.0 with no added restrictions (verified). The 2.0 post says the engine, UI, editor and plugins stay Apache 2.0 (vendor blog). The 'kestra' Helm chart is production-ready but needs an external database and object storage. Enterprise runs the kestra-ee image on the same chart (verified). Open source can run highly available on a Postgres or MySQL queue; Kafka, Redis and AMQP queues are Enterprise (verified). Enterprise is an annual subscription, priced by quote, no public figure; Cloud is usage-based with a 14-day trial (docs).

- https://github.com/kestra-io/kestra/blob/develop/LICENSE
- https://kestra.io/blog/kestra-2-0-what-you-actually-get
- https://kestra.io/docs/installation/kubernetes
- https://kestra.io/docs/administrator-guide/high-availability
- https://kestra.io/blogs/kestra-2-0-backend-choice
- https://kestra.io/pricing

### teams_ops (mixed)

Open source has one shared basic-auth login (verified). Enterprise and Cloud add namespace-scoped RBAC, SSO (OIDC; LDAP on Enterprise) and audit logs. Multi-tenancy, service accounts, Apps, worker groups and worker isolation are Enterprise; Cloud has one tenant, more as an add-on (docs). Process and Docker task runners are in every edition; Kubernetes runners are Enterprise or Cloud (verified). Token counts and cost are captured. Per-team spend tracking is Enterprise marketing, not a cap (weakened). The open-source secrets backend is unresolved: JDBC or environment variables.

- https://kestra.io/docs/oss-vs-paid
- https://kestra.io/pricing
- https://kestra.io/docs/enterprise/auth/rbac
- https://kestra.io/docs/enterprise/auth/service-accounts
- https://kestra.io/docs/task-runners/task-runners-vs-worker-groups
- https://kestra.io/ai-automation
- https://kestra.io/docs/configuration/security-and-secrets

### momentum (mixed)

Kestra 2.0.0 was published on 7 Sept 2026, three days after the launch post (verified). Patch releases reached 2.0.11 on 17 Nov 2026 (Pause plugin page verified; releases page docs). HumanTask arrived in 1.1 on 4 Nov 2025 (verified). Enterprise Cases launched with 2.0, but the 2.0.0 changelog lists only a 'UI foundation for Cases (EE)' (verified). The AIAgent plugin page shows version 2.9.1, dated 16 Nov 2026 (docs, fetched for this profile). The 2026 release notes read show Copilot and agent-tool items and no approval items (docs).

- https://kestra.io/docs/changelog/v2.0.0
- https://kestra.io/blogs/2026-09-04-kestra-2-0-flows-as-agent-tools
- https://github.com/kestra-io/kestra/releases
- https://kestra.io/blogs/release-1-1
- https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.pause
- https://kestra.io/plugins/plugin-ai/agent/io.kestra.plugin.ai.agent.AIAgent

### gates_waits (mixed)

Open-source Pause waits until resumed unless pauseDuration or a timeout is set. The pause is stored in the database and survives restarts; the docs say approvals can take days or weeks (verified). Resume from UI, API or an App. behavior (default RESUME) applies only when pauseDuration runs out (verified). Enterprise HumanTask lets only listed users or RBAC groups resume, default behavior FAIL (verified). It sends no notifications itself (docs). One-or-all approval, reminders, escalation and a program/classifier decision chain: not found. A Case alone is not shown blocking a run (vendor blog).

- https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.pause
- https://kestra.io/docs/use-cases/approval-processes
- https://kestra.io/plugins/core/flow-ee/io.kestra.plugin.ee.flow.humantask
- https://kestra.io/docs/how-to-guides/pause-resume
- https://kestra.io/blog/kestra-2-0-cases-incident-management

### involvement (mixed)

The open-source Pause onResume block collects inputs from whoever resumes, so a person can add values partway through a run (docs; the property was confirmed by the critic). Flows also take inputs at start from the UI or API (docs). Assigning a step to named people needs Enterprise HumanTask (verified). Optional gates a person can turn on, per-person profiles, a project minimum, and a person taking over an agent step and handing it back were not found in the pages read (approval-processes, AIAgent, replay).

- https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.pause
- https://kestra.io/docs/how-to-guides/inputs-api
- https://kestra.io/docs/use-cases/approval-processes

### record_replay (mixed)

Replay restarts an execution from a chosen task and reuses stored outputs of earlier successful tasks. The user picks the original, latest or a specific flow revision. No new revision is created, and Kestra refuses an incompatible replay (verified). The docs warn that replay is not deterministic. AIAgent outputs list the model responses at each step, each tool call with its arguments and result, and token usage (docs). Rewind inside an agent task, whether replay calls the model again, and side-effect marking: not found. Replay has no edition badge (edition unclear).

- https://kestra.io/docs/concepts/replay
- https://kestra.io/plugins/plugin-ai/agent/io.kestra.plugin.ai.agent.AIAgent

### agents (mixed)

AIAgent is open source: pricing lists 'AI Copilot, AI agents and MCP server' as included in Core (verified). It takes tools, child agents, remote agents over A2A and MCP clients. The open-source MCP server and MCP Tool Trigger let outside agents call flows (verified). Provider is set per task; Ollama and fallback chains are supported (docs). Memory is a chat cache in namespace KV, one-hour default TTL (verified). maxCumulativeTokens fails the task when exceeded (docs, partly fetched). The tool loop and LoopUntil are unlimited unless set (docs). Code execution uses third-party Judge0 (docs).

- https://kestra.io/pricing
- https://kestra.io/docs/ai-tools/ai-agents
- https://kestra.io/blogs/2026-09-04-kestra-2-0-flows-as-agent-tools
- https://kestra.io/plugins/plugin-ai/agent/io.kestra.plugin.ai.agent.AIAgent
- https://kestra.io/plugins/plugin-ai/memory/io.kestra.plugin.ai.memory.kestrakvstore
- https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.loopuntil

### feedback_improvement (not-found)

No feature in either edition was found, in the pages read, that turns comments, ratings, corrections or approval decisions into input for later runs. AIAgent memory caches chat messages in a namespace KV entry with a one-hour default TTL and FIFO eviction (verified). Evaluation appears only as Ragas and Promptfoo blueprints (docs). Not checked: the Enterprise declarative unit tests, Copilot memory and the full plugin-ai index.

- https://kestra.io/plugins/plugin-ai/memory/io.kestra.plugin.ai.memory.kestrakvstore
- https://kestra.io/ai-automation
- https://kestra.io/docs/ai-tools/ai-agents

## Ahead of Loom

- It ships and is maintained, which Loom is not yet. It is Apache 2.0, has a production Helm chart and open-source HA on Postgres or MySQL, and released 2.0.11 on 17 Nov 2026.
- Durable pause gates in the open-source edition. They wait as long as needed, survive restarts, collect onResume inputs, resume from UI, API or App, and have a timeout with a set behaviour.
- A broad agent runtime that already works. It has MCP client and server (both open source), A2A remote agents, child agents, a provider per task including Ollama, fallback chains, and a per-task token budget that fails the task.
- AIAgent already records per-step model responses and each tool call with its arguments and result as task outputs. That covers part of what Loom's journal plans, though not rewind or side-effect control.
- Enterprise governance exists today: namespace RBAC, SSO, audit logs, multi-tenancy, service accounts, worker groups and isolation, and Cases with assignees and SLAs.

## Where Loom differs

- Loom sends a gate to a team role that any signed-in member can answer, in the free edition. Kestra's open source has one shared login, so 'who approved' names that login, not a person. Assignment (HumanTask) is Enterprise only.
- Loom decides a gate first by program, then by a classifier above a threshold, then by a person, with closed step outcomes (done, ask, escalate, limit, invalid). The pages read show nothing like this in Kestra.
- Per-person involvement (optional gates, takeover of an agent step, profiles above a project minimum) was not found in the pages read.
- Loom's feedback-to-recall loop, which people can view and delete, has no counterpart in the pages read. AIAgent memory is a TTL chat cache.
- Loom plans to rewind to any tool call, fork with changed inputs, and never repeat declared side effects on replay. It also caps every loop by default and seals approved artifacts by digest. Kestra replays at task level, warns that replay is not deterministic, shows no side-effect marking, and leaves tool loops and LoopUntil unlimited unless set.

## Borrow

- Copy the replay compatibility check. Refuse a fork (Kestra returns HTTP 409) when an earlier step was changed, renamed or removed, or an input changed incompatibly. Let the user choose the original, latest or a specific workflow revision.
- Use AIAgent's output shape as a baseline for the Loom journal schema: intermediateResponses, toolExecutions with arguments and results in call order, and summed tokenUsage. Also copy maxCumulativeTokens' rule that the step fails as soon as a response pushes usage over budget.
- Avoid Kestra's unlimited defaults (maxSequentialToolsInvocations; LoopUntil maxIterations and maxDuration, with failOnMaxReached false), which let a loop end quietly. Keep Loom's 'budgets cap every loop' and its explicit 'limit' outcome. Also make the gate-timeout result explicit; Kestra defaults differ between Pause (RESUME) and HumanTask (FAIL).
- Expose Loom runs and gates as MCP tools, the way Kestra's MCP Tool Trigger exposes flows. Kestra AIAgents (MCP clients) and other orchestrators could then call Loom instead of competing with it head-on.

## Still open

- When a HumanTask lists several users or groups, does one approval resume it, or must all of them approve?
- Does replay from or after an AIAgent task call the model and its tools again? Are captureToolArguments and captureToolResults on by default?
- Can a CreateCase task block an execution by itself? The task reference was not read.
- In open source, is the secrets backend the JDBC database or environment variables? The pricing, oss-vs-paid and configuration pages disagree.
- Does the Enterprise 'Cases and quotas' feature enforce spend or run caps? Does anything feed human decisions into later runs? The Enterprise unit tests, Copilot memory and the full plugin-ai index were not checked.

## Corrections to the earlier report

- Report: Replay from any task reuses stored outputs of earlier tasks, on a new flow revision (docs). Evidence: Replay creates no new revision. The dialog offers the original, latest or a specific flow revision. Kestra refuses an incompatible replay (HTTP 409) and warns that replay on another revision is not deterministic. Replay has no edition badge. (https://kestra.io/docs/concepts/replay)
- Report: The open-source Pause has no assignee control. Evidence: Correct, and it goes further. Open source has a single shared basic-auth account, so Pause's resumed.by records the shared login, not a person. Pricing lists 'Apps and human-in-the-loop approvals' as not in Core, but the open-source Pause still works as an unassigned gate. (https://kestra.io/docs/oss-vs-paid)
- Report: HumanTask assigns an approval to users or RBAC groups, Enterprise only (verified). Evidence: Confirmed, with more detail. At least one user or group is required, and the default behavior when pauseDuration runs out is FAIL. HumanTask sends no notifications itself; Slack, Teams or Email tasks must be added. Whether one or all listed approvers must act is not stated. (https://kestra.io/docs/use-cases/approval-processes)
- Report: AIAgent task with tools, sub-agents and MCP in both directions (docs). Evidence: Edition settled: pricing lists 'AI Copilot, AI agents and MCP server' as included in Core. MCP works both ways at product level: AIAgent is an MCP client, and the open-source MCP server and MCP Tool Trigger let outside agents call flows. AIAgent also supports A2A remote agents and a per-task token budget (maxCumulativeTokens). Its tool loop is unlimited by default. (https://kestra.io/pricing)
- Report: No feedback or improvement feature found; evaluation only as blueprints (Ragas, Promptfoo). Evidence: Still none found. AIAgent memory caches chat messages in a namespace KV entry, with a one-hour default TTL and FIFO eviction. It holds no ratings, corrections or condensed lessons. (https://kestra.io/plugins/plugin-ai/memory/io.kestra.plugin.ai.memory.kestrakvstore)
- Report: RBAC, multi-tenancy, audit logs and SSO are Enterprise. Evidence: Confirmed, and the list is longer. Service accounts, Apps, worker groups, worker isolation and remote (Kubernetes) task runners are also Enterprise or Cloud. Process and Docker task runners are in every edition. Cloud includes one tenant, more as an add-on. (https://kestra.io/docs/task-runners/task-runners-vs-worker-groups)
- Report: Apache-2.0 core, proprietary Enterprise Edition (deployment not covered). Evidence: The 'kestra' Helm chart is production-ready and needs an external database and object storage; Enterprise uses the kestra-ee image on the same chart. Open source can run highly available on a Postgres or MySQL queue. Kafka, Redis and AMQP queues are Enterprise. (https://kestra.io/docs/administrator-guide/high-availability)
- Report: (Cases not covered.) Evidence: Kestra 2.0 (Sept 2026) markets Enterprise Cases as the human approval in front of agent actions. But the Cases launch post's example finishes SUCCESS while the case opens. The blocking comes from pairing CreateCase with a HumanTask. (https://kestra.io/blog/kestra-2-0-cases-incident-management)
- Report: (What is recorded per agent run not covered.) Evidence: AIAgent outputs include intermediateResponses (the model response at each tool-loop step), toolExecutions (each call with arguments and result, in order) and tokenUsage. The replay docs mention no side-effect marking or suppression. (https://kestra.io/plugins/plugin-ai/agent/io.kestra.plugin.ai.agent.AIAgent)

## Claims the critic weakened or refuted

- weakened: Kestra's pricing page lists approvals as Enterprise/Cloud only and not included in Core ('Approvals | Not included | Included | Included'). Note: There is no 'Approvals' row. The row reads 'Apps and human-in-the-loop approvals': Core Not included, Cloud and Enterprise Included. The open-source Pause task still gives an unassigned pause/resume gate, so 'no approvals in Core' overstates. (https://kestra.io/pricing)
- refuted: The approval page states no maximum wait, so the earlier report's 'can wait days or weeks' claim is unverified. Note: The same page says 'Long approvals can take days or weeks' and that a paused execution survives server restarts. No hard maximum is stated, but the earlier report's wording is directly supported. (https://kestra.io/docs/use-cases/approval-processes)
- weakened: The AIAgent page covers Kestra as an MCP client only, so the earlier report's 'MCP in both directions' is doubtful. Note: The AIAgent page links to 'expose your flows as MCP tools for external AI agents'. The 2.0 blog says 'The MCP server and the MCP Tool Trigger are open source.' The product supports both directions; only the AIAgent task itself is client-side. (https://kestra.io/blogs/2026-09-04-kestra-2-0-flows-as-agent-tools)
- weakened: The Kestra 2.0 launch post (Sept 4 2026) describes Cases as approval gates for agent actions, with Cases in Enterprise. Note: The blog does say 'put a Case in front of it' and that the flow 'waits for a human'. The Cases docs (Enterprise, Cloud) describe incident tracking, assignees and SLAs, but no step that blocks or resumes an execution. (https://kestra.io/docs/enterprise/governance/cases)
- weakened: Secrets management is labelled Enterprise Edition, and the built-in JDBC secrets backend is the default for open-source deployments. Note: The quote is accurate, but the page is badged 'Enterprise Edition Cloud'. Pricing lists 'Built-in secrets manager' as Not included in Core, and oss-vs-paid says OSS uses 'secrets supplied as environment variables'. The OSS behaviour is unresolved. (https://kestra.io/docs/enterprise/governance/secrets)
- refuted: The Enterprise overview says the docs give no Helm chart for either edition. Note: The Kubernetes page describes the 'kestra' chart ('production-ready chart with no bundled dependencies'), 'kestra-starter' for evaluation only, and Enterprise deployed by setting the kestra-ee image on the same chart. (https://kestra.io/docs/installation/kubernetes)
- weakened: Native LLM tasks capture token counts and costs, and the AI automation page puts cost control and observability under Enterprise. Note: The FAQ quote is present. 'Observability and cost control' sits under the marketing heading 'Enterprise-grade AI Orchestration', not under an edition label. The page states no token or spend caps. (https://kestra.io/ai-automation)
