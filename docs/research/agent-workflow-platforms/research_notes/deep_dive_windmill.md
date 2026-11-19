# Deep dive: Windmill

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 81, "extra": 27, "confirmed": 8, "weakened": 2, "refuted": 2, "gaps": 6}.

Windmill is an open-core platform for scripts, flows and internal apps. It self-hosts on Postgres and Kubernetes, has approval steps, and has added AI agent steps in 2026.

**Role for Loom:** partial rival. It overlaps with Loom on self-hosted Kubernetes deployment, durable approval waits, agent steps with tool approval, restart from a step, and evals. Its core is still a code-first workflow and script engine. It has no closed step outcomes, budgets, identity-bound free gates, per-person involvement or feedback recall. Its licence also forbids wrapping the prebuilt Community Edition, which rules it out as an engine.

## Findings

### deploy_licence (mixed)

Verified: code is licensed by directory, not dual-licensed. Backend and frontend are AGPLv3; clients and the OpenAPI spec are Apache 2.0. AGPL covers only a binary you build yourself without the enterprise flag. The prebuilt Community Edition images contain proprietary code. Their terms allow use and redistribution as is, but not selling, serving as a managed service, modifying or wrapping without an agreement. Docs: Enterprise needs a license key. Self-hosting needs only Postgres, and there is an official Helm chart. nsjail isolation is off by default. Its edition was not found in the pages read.

- https://github.com/windmill-labs/windmill/blob/main/LICENSE
- https://github.com/windmill-labs/windmill
- https://www.windmill.dev/docs/advanced/security_isolation
- https://github.com/windmill-labs/windmill-helm-charts/blob/main/charts/windmill/values.yaml

### teams_ops (mixed)

Docs (pricing page): free self-host allows 3 workspaces, 50 users, 4 groups and SSO for 10 users, with no SAML/SCIM and no service accounts. Enterprise is unlimited. Verified with a caveat: Enterprise costs $20 per builder and $10 per non-builder a month, plus $50 per worker a month for compute. The headline is 'from $120/mo', but the calculator shows $170 for one builder. Audit logs conflict across pages: pricing says No on free, the RBAC page says all plans, and the audit docs give Community 14 days of retention. Cost per run: only AI token usage was found.

- https://www.windmill.dev/pricing
- https://www.windmill.dev/platform/rbac
- https://www.windmill.dev/docs/core_concepts/audit_logs

### momentum (docs)

Docs (release notes): the 2026 changelog shows steady releases. v1.771.0 came in July and v1.796.0 (evals beta) in August. September brought v1.820.0 (compaction memory). October brought v1.821.0 (standalone agents) and v1.850.0 (tool approval). v1.861.0 in November added a flow timeout that also counts approval waits. Recent work centres on AI agents and approvals. Removals are gentle: legacy MCP URLs still serve existing tokens. The workspace 'deploy to' setting was removed. Edition tags on entries are unreliable. No 2026 renames were found.

- https://www.windmill.dev/changelog
- https://www.windmill.dev/changelog/flow-timeout

### gates_waits (mixed)

Verified: an approval step suspends the flow indefinitely unless a timeout is set, and no default or maximum is documented. Holding the secret resume URL is the authorization. Group restriction, required login, blocking self-approval, prompts and forms are Cloud and Enterprise only. No pricing row gates basic approval steps, so basic URL approval appears to be free. Agent tool approvals can be answered by any workspace member, with a fixed 30-minute cutoff. Docs: suspension costs no worker time, and Slack and Teams buttons skip the permission options. Not found: whether a suspended plain flow survives a restart.

- https://www.windmill.dev/docs/flows/flow_approval
- https://www.windmill.dev/pricing
- https://www.windmill.dev/docs/flows/architecture
- https://www.windmill.dev/docs/core_concepts/ai_agents
- https://www.windmill.dev/docs/core_concepts/workflows_as_code

### involvement (mixed)

Not found in the pages read: optional gates, per-person profiles, or a person taking one step over from an agent. Docs: with take_over=true, a new run takes over an agent conversation held under a memory id. Only the starter of the held run or an admin can stop it, and its pending approval is dropped. An agent can ask a person a question; the edition is not stated. Approval steps have Slack and Teams helpers, but agent tool approvals send no message. Reminders, escalation and notification settings were not found.

- https://www.windmill.dev/docs/core_concepts/ai_agents
- https://www.windmill.dev/docs/flows/flow_approval

### record_replay (mixed)

Verified: a flow can restart at any top-level step. Restarting deployed flows is Cloud and Enterprise only; pricing shows No on free. Results of earlier steps are copied from the original run (2023 blog). Docs: a restart can use a different flow version, and its arguments can be edited by hand. Each step is a job that stores its arguments, result and logs. The database keeps 5,000 log characters; longer logs need Enterprise object storage. Agent run details show every message and tool result. Not found: rewind within a step, workspace snapshots, any guard on side effects.

- https://www.windmill.dev/docs/flows/test_flows
- https://www.windmill.dev/blog/launch-week-1/restartable-flows
- https://www.windmill.dev/changelog/restart-flow-version-selection
- https://www.windmill.dev/docs/core_concepts/jobs
- https://www.windmill.dev/pricing

### agents (mixed)

Docs: an AI agent step runs inside flows. Its tools are scripts, flows, HTTP-streamable MCP servers and nested agents (two levels deep). It supports many hosted providers plus custom AI endpoints, but local models are not named. Limits are 10 tool iterations by default and a cap on output tokens. Token usage is reported per run, and no cost budget was found. Verified: tool approval and questions release the worker. Enterprise only, per the docs: Slack answering, memory over 100KB and Anthropic federation. The agent step's own edition was not found, and pricing has no AI row.

- https://www.windmill.dev/docs/core_concepts/ai_agents
- https://www.windmill.dev/changelog
- https://www.windmill.dev/pricing

### feedback_improvement (mixed)

Verified: agent evals are in beta. A reusable agent runs against a dataset of question and expected-answer cases. An AI judge or a code scorer gives each answer 0 to 1, and runs can be compared. No capture of human ratings, comments or corrections was found, and nothing feeds back into later runs. Docs: managed memory replays the conversation and compacts it near the context limit. It is capped at 100KB unless Enterprise object storage is set up. Viewing memory goes only through run details, and deleting it is not described. Edition of evals: not found.

- https://www.windmill.dev/docs/core_concepts/ai_agent_evals
- https://www.windmill.dev/docs/core_concepts/ai_agents
- https://www.windmill.dev/changelog

## Ahead of Loom

- It ships today. It is a self-hosted platform on Kubernetes (Helm) and Postgres, with workspaces as tenants, stateless workers, and groups and SSO. Loom is a design and an unfinished MVP.
- Approvals are durable and in production. A suspended flow costs no worker time and can wait without limit or until a timeout. There are multiple required approvers, Slack and Teams helpers, a flow timeout that also counts waiting time, and forms and group rules on Enterprise.
- AI agent steps exist now. They offer tool approval and questions that release the worker, HTTP-streamable MCP tools, nested agents, many providers, managed memory with compaction, and per-run token usage.
- Restart from a top-level step reuses earlier results and can pick a different flow version. Deployed flows need Cloud or Enterprise. A waiting workflow-as-code run is refused if its script changed.
- Agent evals (beta) already score a dataset of cases with an AI judge or a code scorer and compare runs. This is an early form of the Lab Loom plans after v1.

## Where Loom differs

- Every Loom step ends in one of a few closed outcomes (done, ask, escalate, limit, invalid), and a budget caps every loop. In the pages read, Windmill has only a default of 10 tool iterations and a cap on output tokens per response, with no cost budget.
- In Loom a gate is decided first by a program, then by a classifier above a threshold, then by a person. In its free edition a signed-in member of a team role answers it. In Windmill's free edition, holding the URL is the authorization. Required login and group rules are paid, and the pages read show no classifier step.
- Loom lets each person choose optional gates and steps to take over in a profile, above a project minimum. Nothing like this was found. Windmill's take_over replaces a whole agent conversation run, not one step.
- Loom turns comments, ratings and corrections into a recall set that people can see and delete, and later runs receive it. Windmill memory replays the conversation, and evals use curated cases. No path from human feedback to later runs was found.
- Loom journals every model response and a workspace digest after each tool call. It plans rewind to any tool call, forks with changed inputs, and declared side effects. Its sandboxes see only the directories given, and its artifacts are stored by digest and sealed by gates. Windmill restarts only at top-level steps, says nothing about side effects, and has isolation off by default.

## Borrow

- Copy the waiting model. A suspension holds no worker, completed step results are checkpointed in the database, and a waiting run is refused when the workflow version changed. Add a run-level timeout that counts waiting time and abandons pending gates.
- Avoid bearer-URL approval and chat buttons that skip permissions. In Windmill anyone who sees the channel message can approve. Loom should tie every chat-button answer to a signed-in identity and role, and say so in comparisons.
- Copy the eval shape as a baseline for the Lab: a dataset of cases, an AI judge or a code scorer returning 0 to 1, and run comparison. Then add stored human feedback as a scoring source, which Windmill lacks.
- Copy agent tool approval and an 'ask a person' tool that release the worker. Do not copy its fixed 30-minute cutoff that cannot be changed; use Loom's per-gate budgets instead.

## Still open

- Does a plain flow suspended at an approval survive a server or worker restart, and do resume URLs ever expire?
- Which edition includes the AI agent step, tool approval, the Ask a question tool, standalone agents, evals and the AI sandbox? The pricing page has no AI row.
- Is nsjail job isolation in the free edition? Can a run on Helm be limited to declared directories?
- Does restarting a deployed flow from a step guard against repeating external side effects, and can it change inputs as well as the version?
- Are audit logs on free self-host absent (pricing), available (RBAC page), or kept for 14 days (audit docs)?

## Corrections to the earlier report

- Report: AGPLv3 for most code, Apache-2.0 for parts, proprietary enterprise features. Evidence: Files are licensed by directory: backend and frontend AGPLv3, clients and OpenAPI spec Apache 2.0. AGPL applies only to a binary you build without the enterprise flag. The prebuilt Community Edition images contain proprietary, non-public code. Their terms allow use and redistribution as is, but not selling, reselling, serving as a managed service, modifying or wrapping without an explicit agreement. (https://github.com/windmill-labs/windmill/blob/main/LICENSE)
- Report: A claim that it natively supports long approval waits was refuted, so that is unsettled. Evidence: The approval docs say 'the flow stays suspended indefinitely (unless a timeout is configured)'. The architecture page says approval steps 'suspend the flow at no cost'. The refutation was wrong for approval steps. A 30-minute cutoff that cannot be changed applies only to AI agent tool approvals. Still not documented: whether a suspended plain flow survives a server restart, and whether resume URLs expire. (https://www.windmill.dev/docs/flows/flow_approval)
- Report: Not agent-native. Evidence: Since mid-2026 it ships AI agent steps, standalone saved agents, tool approval and questions that release the worker, managed memory, evals (beta), and Slack answering (Enterprise). A better label is 'agent features added to a workflow engine'. Flows are still code or OpenFlow definitions, not agent turns with closed outcomes. (https://www.windmill.dev/docs/core_concepts/ai_agents)
- Report: Approval works through resume URLs. Evidence: There is also an approval page in the UI, and it records the resuming user's username ('anonymous' with no user). There are also Slack and Teams helpers, whose buttons skip the step's permission options. On free self-host, required login is not available, so holding the URL remains the authorization. (https://www.windmill.dev/docs/flows/flow_approval)
- Report: Group-restricted approval, required login and the bar on self-approval are Cloud and Enterprise Self-Hosted only. Evidence: Confirmed. Approval forms and prompts are paid too. The pricing page has no row gating basic approval steps, so basic approval appears to be free. AI agent tool approvals ignore the approver and self-approval settings, and any workspace member can answer them. (https://www.windmill.dev/pricing)

## Claims the critic weakened or refuted

- refuted: The pricing page lists approval steps as not included in the Community (free, self-hosted) plan. Note: The page has no overall approval-step row. Only five sub-rows (forms, prompts, required login, disable self-approval, group membership) read No for free self-host. The docs gate only permissions and forms, so basic secret-URL approval appears to be free. (https://www.windmill.dev/pricing)
- refuted: Windmill sends no outbound notification for approvals (no link, Slack or Teams message). Note: The quote comes from the AI agents page and covers only agent tool approvals. The approval-step page documents 'Slack and Teams approval helpers' and Hub scripts that post interactive Slack approval requests. Their edition is not stated. (https://www.windmill.dev/docs/flows/flow_approval)
- weakened: The repository is dual-licensed: most code is under Apache 2.0 or AGPLv3, with a proprietary licence for certain enterprise features. Note: This is not a dual licence. Files are licensed by directory: backend and frontend AGPLv3, clients and OpenAPI Apache 2.0. The LICENSE also says the Community Edition images 'also includes proprietary and non-public code and features which are not open source'. (https://github.com/windmill-labs/windmill/blob/main/LICENSE)
- weakened: The Enterprise tier is priced at $20 per builder and $10 per non-builder per month. Note: Seats cost '$ 20 /mo/builder' and '$ 10 /mo/non-builder', but compute units are billed too ('$ 50 /worker/ mo'). The default calculator shows '$170 / mo' for one builder. The headline price is 'from $ 120 /mo'. (https://www.windmill.dev/pricing)
