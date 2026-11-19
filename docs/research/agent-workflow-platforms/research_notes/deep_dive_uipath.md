# Deep dive: UiPath Maestro with Action Center and UiPath agents

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 71, "extra": 17, "confirmed": 12, "weakened": 7, "refuted": 0, "gaps": 6}.

UiPath's proprietary agentic orchestration layer. Maestro runs BPMN processes that mix AI agents, RPA robots and human tasks in the Action Center inbox, on Automation Cloud or on paid self-hosted Automation Suite.

**Role for Loom:** partial rival. Maestro already has much of what Loom designs: durable processes with agents, human tasks with assignment and timers, and agent memory fed by people's feedback, as SaaS or self-hosted. It sells to enterprise automation buyers through quote-priced plans. No replay, fork, sandboxed workspace or per-run budget is documented. It overlaps with Loom on gates and agents, not on record and replay.

## Findings

### deploy_licence (mixed)

Proprietary; no public repository found. Verified: Maestro Orchestrate runs on self-hosted Automation Suite on EKS/AKS or OpenShift from 2.2510.2 (April 15, 2026), with no preview label. Self-hosted install, air-gapped included, is listed only for the quote-priced Standard and Enterprise plans. Basic starts at $25 a month. The free Community plan includes Maestro (10,000 executions a month) and Action Center. Agents are metered in Platform Units or agent units, with no published unit price. Snippet or outdated only: a ban on service-bureau hosting (2017 and 2018 pages). Current terms not checked.

- https://docs.uipath.com/maestro/automation-suite/2.2510/release-notes/2-2510-2
- https://www.uipath.com/pricing
- https://docs.uipath.com/automation-cloud/automation-cloud/latest/admin-guide/unified-pricing-licensing-plan-framework
- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/licensing
- https://docs.uipath.com/agents/automation-suite/2.2510/release-notes/2-2510-2.md
- https://www.uipath.com/licensing-models/2017-1
- https://www.uipath.com/legal/trust-and-security/legal-terms

### teams_ops (mixed)

Verified (paid plans): custom roles and SSO need Standard Trial, Standard or Enterprise. Advanced audit is Enterprise only, and Free and Basic have no audit. Verified, edition unclear: a Maestro human task node assigns to one user, all group members (any member claims and completes), workload, round robin or a runtime list. Workload and round robin reject Active Directory groups. No role-based assignment found. Docs: Low, Medium or High priority, and Action Center permissions set in Orchestrator. Snippet, third-party: 1,000 Platform Units for £900.

- https://docs.uipath.com/automation-cloud/automation-cloud/latest/admin-guide/unified-pricing-licensing-plan-framework
- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/node-human
- https://docs.uipath.com/action-center/automation-cloud/latest/user-guide/roles-and-permissions
- https://www.uipath.com/pricing
- https://assets.applytosupply.digitalmarketplace.service.gov.uk/g-cloud-15/documents/92197/212108463459173-pricing-document-2026-01-29-1616.pdf

### momentum (mixed)

Verified: Maestro Orchestrate reached Automation Suite (April 15, 2026). Escalation memory was disabled (February 11) and returned inside Agent memory, in preview (August 19). Escalation assignment criteria appeared in the Dedicated release notes (August 21; date for standard Cloud unknown). Coding-agent HITL went GA (September 16). Docs: agents reached Automation Suite (April 15), OpenTelemetry export preview (February 27), Python coded function tools preview (August 6), and Maestro Case and Action Center Autopilot in preview. Releases are frequent, and most new agent features are preview. Editions unclear.

- https://docs.uipath.com/maestro/automation-suite/2.2510/release-notes/2-2510-2
- https://docs.uipath.com/agents/automation-cloud/latest/release-notes/february-2026
- https://docs.uipath.com/agents/automation-cloud/latest/release-notes/august-2026
- https://docs.uipath.com/agents/automation-cloud/latest/release-notes/dedicated-august-2026
- https://docs.uipath.com/action-center/automation-cloud/latest/release-notes/september-2026
- https://docs.uipath.com/agents/automation-suite/2.2510/release-notes/2-2510-2.md
- https://www.uipath.com/platform/agentic-automation
- https://docs.uipath.com/action-center/automation-cloud/latest/user-guide/actionable-notifications

### gates_waits (mixed)

Docs: a Maestro Orchestrate user task pauses the BPMN process until an assignee completes it (Automation Cloud and Automation Suite 2.2510). The pages disagree on whether 'Create action app task' waits. Verified: boundary timers on user tasks send reminders or end the task, and the assignee is a named user or a signed-in group member. No maximum suspension for Orchestrate found. Verified: the 24-hour cap applies only to Maestro Automate runs. Docs: Quick Form approvals have one output per outcome. Snippet: Action Center timers of 15 minutes to 90 days. Editions unclear.

- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/user-task
- https://docs.uipath.com/maestro/automation-suite/2.2510/user-guide/user-task
- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/time-and-reminders
- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/node-human
- https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/administration
- https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/add-human-approval.md
- https://docs.uipath.com/action-center/automation-cloud/latest/user-guide/configuring-task-timer
- https://docs.uipath.com/action-center/automation-cloud/latest/user-guide/about-actions

### involvement (mixed)

Docs: when an agent escalates, it pauses, a person answers, and the agent continues. Verified: adding HITL tasks to an automation with a coding agent has been GA since September 16, 2026. Docs: a Quick Form approver can be a single user, a variable or a group strategy, and users with the permission can self-assign Action Center tasks. Not found in the pages read: all-or-first approval when several approvers are set, optional approvals, steps a person can take over from an agent, or a way for each person to choose their part. Editions unclear.

- https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/escalation-or-human-node.md
- https://docs.uipath.com/action-center/automation-cloud/latest/release-notes/september-2026
- https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/add-human-approval.md
- https://docs.uipath.com/action-center/automation-cloud/latest/user-guide/roles-and-permissions

### record_replay (mixed)

Docs: Maestro Orchestrate stores variable snapshots at each step completion, plus each node's inputs, outputs, status, duration and errors. Agent traces show tool calls with full JSON payloads, and OpenTelemetry export (preview) carries prompts, completions, tokens and tool calls. Verified: Retry restarts current activities from the last completed step. Migrate moves Paused or Faulted instances to another version. Completed instances allow only reopening a case. Not found: re-runs that reuse recorded outputs, rewind to a tool call, fork with changed inputs, workspace snapshots, declared side effects. Editions unclear.

- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/process-overview-homepage
- https://docs.uipath.com/maestro/automation-suite/2.2510/user-guide/process-overview-homepage
- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/observing-runs
- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/agent-traces
- https://docs.uipath.com/test-cloud/automation-cloud/latest/admin-guide/configuring-opentelemetry.md

### agents (mixed)

Verified: the Maestro Orchestrate Autonomous Agent node caps reasoning and tool-calling steps at 1 to 100 and picks its model per node from the organisation's list. The node page shows no time or cost budget. Docs: tools can be built-in, connectors, RPA workflows, API functions or MCP servers, remote ones included, and Python coded function tools are in preview. Vendor page: a registry versions agents, third-party ones included, and can roll them back. Weakened: bring-your-own-model (preview) is documented only for conversational agents. Not found: sandbox, sub-agents, models in the customer's cluster. Editions unclear.

- https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/node-agent.md
- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/mcp-servers
- https://docs.uipath.com/agents/automation-cloud/latest/release-notes/august-2026
- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/conversational-agents-licensing
- https://www.uipath.com/platform/agentic-automation

### feedback_improvement (mixed)

Verified: Agent memory is in preview. Episodic memory recalls similar past cases plus user feedback. Escalation memory reuses how a person resolved a comparable escalation. Feedback enters a memory space, shared by agents, only when a user promotes it from a run span or part of an output. Items can be inspected, edited and deleted. Docs: memory is on Automation Cloud and Test Cloud but not Dedicated, and Automation Suite is not listed. Docs: evaluations with exact-match, JSON, semantic and, on Cloud only, trajectory evaluators. Not found: process-level experiments. Editions unclear.

- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/agent-memory
- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/agents-feature-availability
- https://docs.uipath.com/agents/automation-cloud/latest/release-notes/august-2026
- https://docs.uipath.com/agents/automation-cloud/latest/release-notes/february-2026
- https://docs.uipath.com/agents/automation-cloud/latest/user-guide/agent-escalations-and-agent-memory
- https://docs.uipath.com/agents/automation-suite/2.2510/release-notes/2-2510-2.md

## Ahead of Loom

- It exists and is sold as a product. It has a durable BPMN engine with human tasks, an Action Center inbox, task priorities, and assignment to one user, a whole group (any member claims), workload, round robin or a runtime list. Loom has a written design and an unfinished MVP.
- Human tasks can have deadlines and reminders as BPMN boundary timers. A non-interrupting timer sends reminders and an interrupting timer ends the task. Loom's plan does not mention gate deadlines or reminders.
- Its agent memory (preview, Automation Cloud only) already does much of what Loom's recall set plans. People give feedback on a run or a part of an output and promote it into memory spaces that agents share. People can inspect, edit and delete the items.
- It connects to many tools: connectors, RPA robots, API functions and MCP servers, remote ones included. It also has an agent registry with versioning and rollback, evaluations with many evaluator types, and OpenTelemetry trace export (preview).
- It offers several ways to run today. There is SaaS, a free Community plan with 10,000 Maestro executions a month, and paid self-hosting, air-gapped included, on AKS, EKS or OpenShift. Running instances can be paused, retried, moved to another step and migrated to a new process version.

## Where Loom differs

- Record and replay: Loom plans a journal of every model response and of the workspace digest after each tool call, rewind to any tool call, fork with changed inputs, and declared side effects. UiPath documents traces and Retry from the last completed step. It does not document re-runs that reuse recorded outputs.
- Bounded steps: in Loom, every step ends in one closed outcome and budgets cap every loop. UiPath's agent node caps steps at 1 to 100, but no time or cost budget per run was found. Billing uses monthly unit pools.
- Isolation: Loom runs each step in a Dagger sandbox on a snapshot of the directories it is given, stores artifacts by digest and seals them on approval. The UiPath docs read do not say where agent tools run or how they are isolated.
- Gates and involvement: in Loom, a program decides a gate first, then a classifier above a threshold, then a person, and each person picks optional gates and take-over steps in a profile. Neither was found in the UiPath docs. Its 'LLM inferred' option chooses who gets an escalation. It does not decide the escalation.
- Edition and models: Loom's free edition has team roles and signed-in approvers, a model per role including small open models in the cluster, and automatic condensing of feedback. UiPath puts custom roles, SSO and audit on quote-priced plans. It documents bring-your-own-model only for chat agents (preview), and people promote memory by hand.

## Borrow

- Make gate deadlines and reminders part of the gate's data, as Maestro's boundary timers do: a reminder that does not interrupt, and a deadline that sends the run down another path. Loom's 'limit' outcome could be that path.
- Copy the group assignment options for team-role gates: offer to the whole group and let a member claim it, or route by workload or round robin. Add a Low, Medium or High priority.
- Copy the memory-space controls: feedback tied to a run span or a part of an output, memory shared across agents, and items people can inspect, edit and delete. UiPath disabled escalation memory in February 2026 and brought it back in August as a preview with manual promotion. Loom's automatic condensing should still offer review, an opt-out and expiry.
- Define instance operations early, each logged with who did it and why: pause after the running steps finish, retry from the last completed step, move to another step, and migrate a paused instance to a new workflow version. Export traces as OpenTelemetry so existing tools can read Loom runs.

## Still open

- Does agent memory (episodic memory, escalation memory, promoted feedback) exist in self-hosted Automation Suite, or only in multi-tenant Automation Cloud and Test Cloud?
- How long can a Maestro Orchestrate instance stay suspended at a human task, and where is the paused state stored and for how long (Temporal or Durable Execution Service retention)?
- Do the current UiPath terms (General Terms of Use 2025, the Master Software and Services Agreement, the Community Agreement 2026) restrict running the platform for third parties or many customers?
- Can any re-run reuse recorded model responses and tool outputs, and what does 'Replay the original run' on the agent traces page actually do?
- How do approvals with several approvers behave (all or first answer), can an approval be optional, and what do the Standard plan and a Platform Unit cost?

## Corrections to the earlier report

- Report: A human step suspends the automation and presents a task (search snippet only). Evidence: Fetched docs now support this. A Maestro Orchestrate user task pauses the process until an assignee completes it, on Automation Cloud and on Automation Suite 2.2510. The Automation Suite page and the Cloud page disagree on whether the 'Create action app task' option waits. (https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/user-task)
- Report: The length of a wait is undocumented. Evidence: Still true for Maestro Orchestrate: no maximum suspension was found. But deadlines and reminders are documented. Non-interrupting boundary timers send reminders, and an interrupting timer ends the user task when time expires. (https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/time-and-reminders)
- Report: The length of a wait is undocumented (no limit stated). Evidence: A 24-hour limit exists for Maestro Automate runs: 'A run lasts up to 24 hours', runs are kept for 30 days, and a tenant can run 50 at once. This limit belongs to Automate. It must not be applied to BPMN approvals in Orchestrate. (https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/administration)
- Report: Human-in-the-loop for coding agents is listed as generally available in release notes but as preview in the guide. Evidence: It has been GA since September 16, 2026. The coding-agents guide page no longer shows a Preview label. Only a search snippet says the skill's SKILL.md and README still mark it as preview. (https://docs.uipath.com/action-center/automation-cloud/latest/release-notes/september-2026)
- Report: RBAC and audit were not verified. Evidence: Custom roles and SSO need Standard Trial, Standard or Enterprise. Advanced audit is Enterprise only, and Free and Basic have no audit at all. Action Center permissions are set from Orchestrator. (https://docs.uipath.com/automation-cloud/automation-cloud/latest/admin-guide/unified-pricing-licensing-plan-framework)
- Report: Whether Maestro runs on the self-hosted Automation Suite was not verified. Evidence: Maestro Orchestrate can be deployed on self-hosted Automation Suite on EKS/AKS or OpenShift from 2.2510.2 (April 15, 2026), with no preview label. Agents also reached Automation Suite in that release. Whether every Maestro feature is the same as on Cloud is not stated. (https://docs.uipath.com/maestro/automation-suite/2.2510/release-notes/2-2510-2)
- Report: Proprietary, mainly SaaS. Evidence: Proprietary and SaaS-first, with paid self-hosting. A self-hosted install, air-gapped included, on AKS, EKS or OpenShift is listed for the Standard and Enterprise plans, both quote-priced. A free Community plan includes Maestro with 10,000 executions a month. (https://www.uipath.com/pricing)

## Claims the critic weakened or refuted

- weakened: The Maestro escalation page says a run finishes within 24 hours, so a human should answer within that window. No mechanism is given for an unanswered request. Note: The cited /maestro/ URL returns 404. The quote is on the maestro-automate page. The administration page states 'A run lasts up to 24 hours' for Maestro Automate runs. This is the Automate run limit, not a limit on how long a Maestro Orchestrate BPMN process can wait. (https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/escalation-or-human-node.md)
- weakened: Migrating a running instance upgrades it to another process version, passing through Upgrading and ending at Paused or Faulted. Note: The status table allows Migrate only from Paused and Faulted, not from Running. 'upgrades it to a different version of the process' is verbatim. The Upgrading status was not confirmed. What happens to running instances when a new version is published is not stated. (https://docs.uipath.com/maestro/automation-cloud/latest/user-guide/process-overview-homepage)
- weakened: Escalation resolutions can be stored as memory with a 3-month TTL and a user opt-out. The text sits in an HTML comment, and escalation memory was disabled in February 2026. Note: The HTML-comment detail is correct on the escalations page. The 'disabled' status is out of date: the August 19, 2026 notes reintroduce 'Escalation memory reuses how a person resolved a comparable escalation' as part of Agent memory (Preview). The 3-month TTL is only in the commented-out text. (https://docs.uipath.com/agents/automation-cloud/latest/release-notes/august-2026)
- weakened: Edits to Action Center tasks and the user who made them are visible on the tenant Audit page. Note: The quote is not verbatim. The actual text is 'The editing operation and the user performing it are visible on the Audit page of the corresponding tenant', and it sits in the Bulk edit section. Audit of completions or approvals is not stated. Audit requires Standard or higher. (https://docs.uipath.com/action-center/automation-cloud/latest/user-guide/about-actions)
- weakened: Bring-your-own-model is in preview for agents, with no per-execution charge but with tool-usage charges. Note: The quotes appear, but the page says it 'covers licensing for chat agent executions', so it is about conversational agents only. It says nothing about BYOM for autonomous agents or Maestro nodes, or about models hosted in a customer's cluster. (https://docs.uipath.com/agents/automation-cloud/latest/user-guide/conversational-agents-licensing)
- weakened: An old UiPath licensing page bars use in a service bureau, managed service provider or commercial hosting environment. Note: The page is now reachable and carries the clause, but it is v2017.1. The current General Terms of Use (August 21, 2025) and Community Agreement (July 27, 2026, PDF) on the legal-terms page were not checked for this clause. (https://www.uipath.com/licensing-models/2017-1)
- weakened: In the Automation Suite user-task page, the Create action app task option creates a task without waiting. Note: My fetch of the Automation Suite page reads it as not waiting. The cloud user-task page describes 'Create Action App task' as creating a task and waiting. The two pages, or the extraction, disagree, so the gate behaviour is unsettled. (https://docs.uipath.com/maestro/automation-suite/2.2510/user-guide/user-task)
