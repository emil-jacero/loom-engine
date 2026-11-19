# Deep dive: OpenHands (open-source coding agent, with its cloud and enterprise editions)

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 65, "extra": 21, "confirmed": 7, "weakened": 4, "refuted": 2, "gaps": 6}.

OpenHands is an MIT open-source coding-agent SDK and local Agent Canvas client. It also has paid, source-available Cloud and self-hosted Enterprise editions for teams.

**Role for Loom:** partial rival. Paid Enterprise overlaps much of Loom's planned platform: self-hosted Kubernetes, multi-user orgs, a sandbox per run, schedules, event triggers and budgets. But it runs free-form coding conversations without durable role-routed gates, involvement per person or replay that restores the workspace. Its MIT SDK could also run the agent turn inside a Loom step.

## Findings

### deploy_licence (mixed)

Verified: the OpenHands/OpenHands repo is MIT. It now holds only the Agent Canvas client, which its Helm README calls unauthenticated and single-tenant. Also verified: the Enterprise backend (OpenHands/enterprise) and the Cloud Helm charts (OpenHands-Cloud) are paid, under PolyForm Free Trial 1.0.0 (30 days per calendar year, not open source). Docs: the SDK is MIT. Enterprise runs on Kubernetes with PostgreSQL 16.4+, Keycloak, LiteLLM, Redis and S3 storage, and needs a licence key. Release 0.110.0 says licence enforcement is off. Teams costs $500/month for 10 users.

- https://github.com/OpenHands/OpenHands/blob/main/LICENSE
- https://github.com/OpenHands/enterprise/blob/main/LICENSE
- https://github.com/OpenHands/OpenHands-Cloud/blob/main/LICENSE
- https://docs.openhands.dev/enterprise/architecture
- https://docs.openhands.dev/enterprise/k8s-install/installation.md
- https://docs.openhands.dev/enterprise/release-notes
- https://openhands.dev/pricing

### teams_ops (mixed)

Paid editions only. Verified: official pages disagree on tiers. Pricing puts RBAC, SSO/SAML and budgeting in Teams. enterprise-vs-oss puts RBAC and multi-user orgs in hosted Cloud and Enterprise, and makes SAML and LiteLLM budgeting Enterprise-only. Docs: Cloud orgs have Member, Admin and Owner roles. The Cloud API sets monthly budgets per org and per user, with alerts. No budget per automation was found. Audit logs appear in one line of Enterprise prose, with no documented contents. Schedules run everywhere; event triggers need the VM backend, Cloud or Enterprise.

- https://docs.openhands.dev/enterprise/enterprise-vs-oss
- https://openhands.dev/pricing
- https://docs.openhands.dev/enterprise
- https://docs.openhands.dev/openhands/usage/cloud/organizations/roles-permissions.md
- https://docs.openhands.dev/openhands/usage/cloud/api-reference/orgs/update-org-budget-settings
- https://docs.openhands.dev/openhands/usage/agent-canvas/managing-automations

### momentum (docs)

Both editions release often. Agent Canvas (open-source) 1.41.0 came out on 2026-11-16 and Enterprise (paid) 0.110.0 on 2026-11-17. In 0.110.0, an automation run that hits a limit is deferred instead of dropped. Agent Canvas launched in June 2026 and is now the supported local client. The legacy GUI is deprecated and the CLI is no longer maintained. Canvas 1.17.0 (2026-09-09) added Plan Mode. Repos and edition names changed within a year, so the June 2025 Cloud blog is out of date.

- https://docs.openhands.dev/openhands/usage/agent-canvas/release-notes/v1.41.0
- https://docs.openhands.dev/enterprise/release-notes
- https://docs.openhands.dev/
- https://www.openhands.dev/blog/introducing-agent-canvas

### gates_waits (mixed)

Verified (open-source SDK): the confirmation policies are AlwaysConfirm, NeverConfirm and ConfirmRisky, which needs a security analyzer. A pending action sets WAITING_FOR_CONFIRMATION until it is accepted or rejected. Verified: conversations persist and their status restores after a crash. Not found in the pages read: whether a pending confirmation survives, how long it may wait, and how Cloud or Enterprise handle it. Per-tool MCP approval is an open, low-priority issue. Canvas Plan Mode is a plan step, not a gate. No closed-answer gates or role routing were found.

- https://docs.openhands.dev/sdk/guides/security
- https://docs.openhands.dev/sdk/guides/convo-persistence
- https://docs.openhands.dev/enterprise/k8s-install/resource-limits.md
- https://github.com/OpenHands/OpenHands/issues/18446

### involvement (mixed)

Verified (open-source SDK): the agent-server endpoint respond_to_confirmation takes only accept and an optional reason. It has no field for who approved. Docs (paid Cloud): Admins and Owners can view every conversation in the org, but no page says who may answer a pending confirmation. Docs (open-source): subagents each set their own permission_mode, which applies per agent, not per person. Not found in the pages read: optional gates, profiles per person, or a person taking over an agent step and handing the result back.

- https://docs.openhands.dev/sdk/guides/agent-server/api-reference/events/respond-to-confirmation.md
- https://docs.openhands.dev/openhands/usage/cloud/organizations/roles-permissions.md
- https://docs.openhands.dev/sdk/guides/agent-file-based

### record_replay (mixed)

Verified (open-source SDK): Conversation.fork() deep-copies events and agent state. fork(from_event_id) copies only the path up to that event. The workspace is shared, so forking restores no files. Docs: a fork can swap the agent, model or tools 'for A/B testing', but remote conversations do not allow this. Canvas has 'Branch from here' on local agent-server backends. Not found: whether stored LLM responses are reused, any guard against side effects, and a workspace digest per tool call.

- https://docs.openhands.dev/sdk/guides/convo-fork.md
- https://docs.openhands.dev/openhands/usage/agent-canvas/conversations.md
- https://docs.openhands.dev/sdk/guides/convo-persistence

### agents (mixed)

Docs (open-source SDK, MIT): terminal, file editor, task tracker and browser tools, MCP over stdio or HTTP, and subagents defined in Markdown files. It connects to any model through LiteLLM, or to local models through Ollama, vLLM, SGLang or LM Studio. The Agent Server runs on Docker or Kubernetes. Local Canvas has no isolated sandboxes; Cloud and Enterprise have them. Enterprise (paid) gives each conversation its own sandbox pod. It triggers automations from GitHub, Jira DC and Bitbucket DC. The max_iterations cap rests only on a snippet.

- https://docs.openhands.dev/sdk/getting-started
- https://docs.openhands.dev/sdk/arch/mcp
- https://docs.openhands.dev/sdk/guides/agent-file-based
- https://docs.openhands.dev/openhands/usage/llms/local-llms
- https://docs.openhands.dev/enterprise/enterprise-vs-oss
- https://docs.openhands.dev/enterprise/k8s-install/resource-limits.md
- https://docs.openhands.dev/enterprise/automations.md
- https://github.com/OpenHands/automation

### feedback_improvement (mixed)

Verified (open-source): thumbs ratings go to a public MIT dataset or privately to the vendor, not into the user's later runs. Verified: SDK memory is opt-in and written by the agent, and users can review, edit or delete it. No page says it learns from corrections. Weakened: an experimental critic predicts success and retries within one conversation. It sets itself up only with the OpenHands LLM provider. Docs: the skills guide describes a manual review, and SkillRefiner (MIT) refines skills offline from traces. No automatic correction loop was found.

- https://docs.openhands.dev/openhands/usage/troubleshooting/feedback
- https://docs.openhands.dev/sdk/guides/persistent-memory
- https://docs.openhands.dev/sdk/guides/critic
- https://docs.openhands.dev/overview/skills/monitoring.md
- https://github.com/OpenHands/SkillRefiner

## Ahead of Loom

- It ships, and Loom's platform is still a plan. Paid Enterprise already self-hosts on Kubernetes with Keycloak sign-in, SAML, RBAC, PostgreSQL, a LiteLLM gateway with budgets and a sandbox pod per conversation.
- Event-triggered automations work today: GitHub PRs, issues and comments, Jira and Bitbucket Data Center in Enterprise, plus schedules. A run that hits a limit is deferred, not dropped. Loom's triggers exist only in the design.
- The MIT SDK already forks a conversation from a chosen event and can swap the model or tools 'for A/B testing'. This is an early form of Loom's planned fork and Lab, though it does not restore the workspace.
- It has a mature agent toolset: MCP, subagents, browser, local models through vLLM or Ollama, LLM cost per run in the Activity Log, and monthly budgets per org and per user with alerts in Cloud.
- Early self-improvement tooling exists: an experimental critic that scores and retries, and SkillRefiner (MIT), which refines skills offline from recorded traces.

## Where Loom differs

- Loom describes a workflow as data, with closed outcomes for every step and a budget on every loop. OpenHands runs free-form coding conversations with an iteration cap; no workflow model was found.
- Loom gates have closed answers, decided by a program, then a classifier, then a person, and routed to a team role in the free edition. OpenHands confirmation is accept or reject plus a reason, with no approver identity and no role routing. The open-source client is single-user.
- Loom gates are meant to hold a run for days. OpenHands documents no durable waits: nothing says a pending confirmation survives a restart or how long it may wait.
- Loom plans involvement per person: optional gates and steps a person can take over, chosen in a profile above a project minimum. Nothing like this was found.
- Loom plans a journal with a workspace digest after every tool call, rewind that restores files, and declared side effects. It also plans a visible recall set built from human feedback. OpenHands forks share the live workspace, and its ratings never reach the user's later runs.

## Borrow

- Test the MIT SDK or its Agent Server as the agent runner inside a Loom agent step instead of writing a new tool loop. Check whether its event log and WAITING_FOR_CONFIRMATION state map onto Loom's journal and its 'ask' outcome.
- Copy the fork semantics: fork(from_event_id) with a swapped model or tools for A/B tests. Then make the gap explicit: Loom restores the workspace by digest and guards side effects, and OpenHands forks share the live directory.
- Reuse Enterprise's stack choices to cut build scope: Keycloak for sign-in, LiteLLM as model gateway and budget point, S3-compatible storage with bundled MinIO for trials, and deferring runs that hit a limit instead of dropping them.
- Avoid its edition confusion. OpenHands mixes an MIT client with PolyForm backends, and three official pages disagree on which tier has RBAC, SAML and budgets. Loom should publish one feature table by edition and keep it current.

## Still open

- In Cloud or Enterprise, does a conversation in WAITING_FOR_CONFIRMATION survive a sandbox pause, pod eviction or restart? How long can it wait before idle timeouts reclaim it?
- Who may answer a pending confirmation in Cloud or Enterprise, and is the answer logged with an authenticated identity? What does the Enterprise audit log contain?
- Does fork(from_event_id) or Canvas 'Branch from here' reuse stored LLM responses or call the model again? Can the workspace be restored to the branch point?
- Which tier really includes RBAC, SSO/SAML, budgets and audit logs (the pricing checkmarks did not render)? When will Enterprise licence enforcement be switched on?
- Which limits defer an automation run? Is there a budget per automation? Is the MIT OpenHands/automation repo the service that Enterprise runs?

## Corrections to the earlier report

- Report: The core licence is reported as MIT by aggregators but was never confirmed against the repository. Evidence: Confirmed: the LICENSE is the MIT text, copyright OpenHands contributors. That repo now holds only the Agent Canvas client, which is unauthenticated and single-tenant. The old Python backend moved to the archived OpenHands/legacy repo. 'MIT and self-hostable' therefore does not cover the multi-user product. (https://github.com/OpenHands/OpenHands/blob/main/LICENSE)
- Report: A Helm chart is described as source-available. Evidence: Confirmed in the current repo: 'PolyForm Free Trial License 1.0.0'. More than 30 days of use per calendar year needs a commercial licence. The README says it is 'NOT an open source license'. (https://github.com/OpenHands/OpenHands-Cloud/blob/main/LICENSE)
- Report: (Enterprise licence not stated.) Evidence: The Enterprise backend is a separate public repo, OpenHands/enterprise. It is source-available under PolyForm Free Trial 1.0.0, 'Copyright (c) 2026 All Hands AI', with the same 30-day yearly limit. Release 0.110.0 notes that licence enforcement is currently off. (https://github.com/OpenHands/enterprise/blob/main/LICENSE)
- Report: The cloud can run in your own VPC on Kubernetes. Evidence: That claim comes from a June 2025 blog. The current offer is self-hosted Enterprise (or Teams) installed with a licence key from a trial or a purchase. The hosted Cloud is a separate, managed service. (https://docs.openhands.dev/enterprise/k8s-install/installation.md)
- Report: Enterprise RBAC and SSO are known only from an aggregator. Evidence: Official pages list them, but they disagree on the tier. Pricing puts RBAC and SSO/SAML in Teams ($500/month). enterprise-vs-oss puts RBAC in hosted Cloud and Enterprise, and makes SAML and budgeting Enterprise-only. The open-source edition has neither. (https://docs.openhands.dev/enterprise/enterprise-vs-oss)
- Report: It runs free-form coding sessions, not gated workflows. Evidence: This stands, with one detail to add: the open-source SDK has confirmation policies (AlwaysConfirm, ConfirmRisky) that pause a conversation in WAITING_FOR_CONFIRMATION. Those are approvals of single actions, not workflow gates. (https://docs.openhands.dev/sdk/guides/security)
- Report: No plan gate that holds a run for days and no role-routed approvers were found. Evidence: This stands. Canvas 1.17.0 added Plan Mode on local or self-hosted backends, but it is a plan step, not a durable gate. respond_to_confirmation takes only accept and a reason, with no approver identity. No page says how long a wait can last. (https://docs.openhands.dev/sdk/guides/agent-server/api-reference/events/respond-to-confirmation.md)

## Claims the critic weakened or refuted

- refuted: The enterprise licence cannot be verified: no enterprise/LICENSE exists in OpenHands/OpenHands, and mirrors disagree on the trial terms. Note: The enterprise backend is a separate public repo, OpenHands/enterprise ("source-available backend for OpenHands Enterprise"). Its LICENSE is PolyForm Free Trial 1.0.0, "Copyright (c) 2026 All Hands AI", 30 days per calendar year. Copies may not be distributed. (https://github.com/OpenHands/enterprise/blob/main/LICENSE)
- weakened: Audit logs are not listed as a separate feature; the docs mention only generic 'auditability'. Note: True for the pricing page and /enterprise, but this page says "Enterprise security — SAML authentication, RBAC, and centralized audit logs". No page documents the audit log's contents. (https://docs.openhands.dev/enterprise/enterprise-vs-oss)
- refuted: Researchers' finding: replay or fork from a step is not documented; only persistence exists. Note: Conversation.fork() deep-copies events, and fork(from_event_id=...) forks "only the branch up to a chosen event". But Workspace is "Shared (same working directory)": files are not restored. Agent Canvas offers "Branch from here" on local agent-server backends. (https://docs.openhands.dev/sdk/guides/convo-fork)
- weakened: Scheduled and polling automations work in every option including local Agent Canvas; event-driven automations do not work on the local backend. Note: The quoted sentence does not appear on the page. The table supports the substance: "Event-driven automations | — | ✓ VM must be reachable | ✓ | ✓". It also shows "Isolated sandboxes | — | On Roadmap" for local and VM. (https://docs.openhands.dev/enterprise/enterprise-vs-oss)
- weakened: An experimental critic scores work from 0.0 to 1.0 and triggers retries: 'a predicted success score, not user feedback'. Note: The quoted phrase is not on the page, which says "predicted success probability" and "highly experimental". Retries are confirmed. The critic is auto-configured only with the OpenHands LLM Provider, which is "currently free"; otherwise you self-configure it. (https://docs.openhands.dev/sdk/guides/critic)
- weakened: The Activity Log shows LLM cost per run, but per-automation budgets or aggregate totals are not described; only the Teams plan lists budgeting controls. Note: The Cloud API has PATCH /api/organizations/{org_id}/budgets with monthly_limit, reset day, default_user_monthly_limit, thresholds (Slack alerts) and current_spend. These are org and per-user monthly budgets; no per-automation budget was found. (https://docs.openhands.dev/openhands/usage/cloud/api-reference/orgs/update-org-budget-settings)
