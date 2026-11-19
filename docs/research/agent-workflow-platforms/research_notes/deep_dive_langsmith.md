# Deep dive: LangSmith Agent Server with LangGraph (LangChain)

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 73, "extra": 31, "confirmed": 9, "weakened": 3, "refuted": 3, "gaps": 6}.

LangChain's paid runtime (Agent Server) for agents built with the MIT LangGraph library. It runs durable threads, runs and crons on Postgres, inside LangSmith's tracing, review and evaluation suite.

**Role for Loom:** direct rival. It already does Loom's core job: durable agent runs with human pauses, schedules, self-hosting, review queues and evals. It is far ahead on shipped features. Loom's openings are narrow: free self-hosting (LangSmith needs Enterprise and an Elastic-licensed runtime), role-routed gates, replay without side effects, and budgets on every loop.

## Findings

### deploy_licence (mixed)

Verified: the LangGraph library is MIT, but the Agent Server runtime (langgraph-api) is Elastic-2.0. Self-hosting in any topology, standalone included, needs an Enterprise plan and its licence key. The key is checked at startup and periodically, with 24 hours of tolerance for failed checks. Plus includes one small cloud Agent Server; Developer has none. Docs: a standalone server also needs Postgres, Redis and a LangSmith API key, plus egress to beacon.langchain.com unless air-gapped. Unclear: a 2026-10 changelog entry hints that a key-less lite path existed.

- https://docs.langchain.com/langsmith/deploy-to-self-hosted-overview
- https://docs.langchain.com/langsmith/deploy-standalone-server
- https://pypi.org/project/langgraph-api/
- https://kb.langchain.com/articles/2179908067-self-hosted-license-renewal-expiration-warnings-and-post-expiry-grace-period
- https://kb.langchain.com/articles/7011309930-how-do-i-obtain-a-self-hosted-langsmith-license-key
- https://www.langchain.com/pricing
- https://docs.langchain.com/langsmith/agent-server-changelog
- https://github.com/langchain-ai/langgraph

### teams_ops (mixed)

Docs: RBAC and custom roles are Enterprise-only, and on other plans every user is Admin. Custom SSO and ABAC are Enterprise; Plus has Google and GitHub sign-in. Verified: custom auth works on all plans, but a self-hosted server has no default authentication. Scoping by user or org is code the developer writes, and there is no multi-tenant guidance. Docs: Fleet (paid, plan unclear) added custom roles for agents in 2026-09. Not found in the pages read: audit logs, or whether RBAC or ABAC reaches the Agent Server API.

- https://docs.langchain.com/langsmith/rbac
- https://www.langchain.com/pricing
- https://docs.langchain.com/langsmith/auth
- https://docs.langchain.com/langsmith/custom-auth
- https://docs.langchain.com/langsmith/fleet/changelog.md

### momentum (mixed)

Verified: Agent Builder went to private preview in late October 2025 and was renamed LangSmith Fleet on March 16-20, 2026. langgraph-api v0.18.3 shipped on 2026-11-17. Docs: the Fleet changelog has weekly entries through November 2026, including Slack approvals (July), custom roles (September) and agent lock (November). The Agent Server changelog reaches v0.19.0rc3 on 2026-11-16. LangSmith Deployment was renamed LangSmith Agent Server. Most docs pages carry no date.

- https://docs.langchain.com/langsmith/fleet/changelog.md
- https://www.langchain.com/blog/introducing-langsmith-fleet
- https://docs.langchain.com/langsmith/agent-server-changelog
- https://pypi.org/project/langgraph-api/
- https://docs.langchain.com/langsmith/agent-server

### gates_waits (mixed)

Verified: a LangGraph interrupt (MIT library) waits indefinitely with no timeout. Resume needs the same thread ID, and the paused node restarts from its start. Who may resume is custom auth code. An optional thread TTL, off by default, also deletes paused threads. Fleet (paid, plan unclear) approvals are set per tool as Auto or Ask and go to the person running the agent, who can Accept or Reject, in chat or Slack. Annotation queues route to named members, not roles. Not found in the pages read: role routing, reminders, escalation.

- https://docs.langchain.com/oss/python/langgraph/interrupts
- https://docs.langchain.com/langsmith/auth
- https://docs.langchain.com/langsmith/configure-ttl
- https://docs.langchain.com/langsmith/agent-builder-essentials
- https://docs.langchain.com/langsmith/annotation-queues
- https://docs.langchain.com/oss/python/langgraph/persistence

### involvement (mixed)

Verified: in Fleet (paid, plan unclear) the agent's author sets each tool to Auto or Ask. A person can Accept, or Reject and say what to change; there is no Edit option. Docs: in LangGraph (MIT) a developer can write an interrupt whose resume value is whatever a person supplies, so a human step can be coded by hand. Not found in the pages read: optional gates a workflow declares, a per-person profile of which gates or steps to take, or a person taking over an agent step.

- https://docs.langchain.com/langsmith/agent-builder-essentials
- https://docs.langchain.com/oss/python/langgraph/interrupts

### record_replay (mixed)

Verified (MIT library): time travel resumes from a past checkpoint. Earlier nodes are not rerun; later nodes rerun live, so LLM calls, API requests and interrupts fire again. update_state forks a branch and keeps history. Nothing covers suppressing side effects or replaying recorded responses. The async default can lose checkpoints on a crash; sync and exit modes exist. Docs: node and task results can be cached by input. A checkpoint follows each graph step, not each tool call. Not found: traces kept for a deterministic rerun.

- https://docs.langchain.com/oss/python/langgraph/use-time-travel
- https://docs.langchain.com/oss/python/langgraph/checkpointers
- https://docs.langchain.com/oss/python/langgraph/graph-api
- https://docs.langchain.com/langsmith/agent-server-scale

### agents (mixed)

Docs: Agent Server (paid; runtime Elastic-2.0) has assistants, threads, runs, cron jobs, MCP and A2A. Queue workers run graph code and write checkpoints to Postgres. Verified: a run resumes from its last checkpoint after a worker is lost, but a full Redis that restarts empty loses queued runs. Docs, open-source libraries: per-step model choice including local models, and a long-term memory store. Plan unclear: token cost tracking, and sandboxes not tied to Agent Server code. The only run limit found is a 10,007 super-step recursion limit.

- https://docs.langchain.com/langsmith/agent-server
- https://docs.langchain.com/langsmith/agent-server-scale
- https://docs.langchain.com/oss/python/langchain/models
- https://docs.langchain.com/oss/python/langgraph/add-memory
- https://docs.langchain.com/langsmith/cost-tracking
- https://docs.langchain.com/langsmith/sandboxes
- https://docs.langchain.com/oss/python/langgraph/graph-api

### feedback_improvement (mixed)

Docs: annotation queues (Cloud and self-hosted v0.18+, plan unclear) collect rubric or pairwise feedback on runs and threads. Reviewers can add a run to a dataset for evaluations. Verified: a prompt optimisation job API exists (promptim or demo, with auto_commit). It is an offline job someone starts; plan unclear. Snippet: Align Evals (July 2025, Cloud) calibrates an LLM judge to human labels. Docs: open-source LangMem consolidates memory automatically. Not found: feedback reaching later runs automatically, or a view to see and delete what was learned.

- https://docs.langchain.com/langsmith/annotation-queues
- https://docs.langchain.com/langsmith/smith-api/optimization-jobs/create-job.md
- https://docs.langchain.com/langsmith/smith-api/repos/optimize-prompt-job.md
- https://blog.langchain.com/introducing-align-evals
- https://langchain-ai.github.io/langmem/
- https://docs.langchain.com/langsmith/evaluation

## Ahead of Loom

- It runs in production today. It offers assistants, threads, runs, cron jobs, MCP and A2A, with Postgres checkpoints and resume after a lost worker. Loom is a design and an unfinished MVP.
- Time travel and forking already exist in the MIT library. A run can resume from any checkpoint and branch with update_state, and node results can be cached by input. Loom's rewind and fork are still plans.
- It has a full review and evaluation suite: tracing with automatic token cost, annotation queues with assigned reviewers or count thresholds, pairwise review, datasets, experiments, LLM-judge calibration and prompt optimisation jobs. This covers much of Loom's post-v1 Lab.
- Enterprise team controls exist: RBAC, custom roles, ABAC and custom SSO, plus Fleet custom roles for agents and an agent lock. Loom's team model is not built.
- It is broad. It has a no-code agent builder (Fleet) with approvals in chat and Slack, an inbox, a long-term memory store, LangMem, per-step model choice including local models, and generally available sandboxes in Cloud.

## Where Loom differs

- Free self-hosting with team features. LangSmith self-hosting, standalone included, needs an Enterprise contract and licence key, and the server runtime is Elastic-2.0.
- Gates go to a team role and are decided by a program, then a classifier, then a person, and each person picks optional gates in a profile. None of this was found here. A LangGraph interrupt goes back to the caller, Fleet asks the person running the agent, and annotation queues name members.
- Replay that never acts on the outside world, from a journal of every model response and the workspace digest after each tool call. LangGraph replay re-fires LLM and API calls, and no way to declare side effects was found.
- A workflow is data (JSON states, budgets) with five closed step outcomes and a budget on every loop. LangGraph runs graph code. The only per-run limit found is a 10,007 super-step recursion limit, and spend limits appear only in the LLM Gateway.
- Feedback is condensed into a recall set that later runs get automatically, and people can see and delete it. LangSmith feedback feeds datasets, evals and offline prompt optimisation jobs, and nothing found applies it to later runs on its own. Loom also plans a sandbox per step on a directory snapshot, while LangSmith sandboxes were not tied to Agent Server code.

## Borrow

- Copy the run model: assistants, threads, runs and crons, with API servers kept apart from queue workers, worker heartbeats, and sweeping of lost runs. Avoid a second state store like Redis whose restart loses queued runs, and keep the queue in the same database.
- Avoid an async checkpoint default that can drop writes on a crash. By default, write the journal before the next action, and state the risk of any faster mode as plainly as LangGraph's checkpointers page does.
- Copy the review mechanics of annotation queues and Fleet: a count threshold or assigned reviewers, pairwise comparison, 'add to dataset', and Approve/Deny buttons in Slack. Route them to roles instead of named members.
- Integrate at the library level instead of competing there: a LangGraph graph (MIT) could run as an agent step inside a Loom sandbox. Do not depend on langgraph-api, which is Elastic-2.0, or on a LangSmith licence key.

## Still open

- Does a key-less 'lite' self-hosted mode still exist? Changelog v0.17.0rc1 (2026-10-10) says servers that validate with a LangSmith API key 'already have every feature'. What does a standalone server do with no licence key?
- Does Enterprise RBAC or ABAC apply to the Agent Server API, for example to limit who may resume an interrupted thread? Can the Fleet Inbox route approvals to a role or group?
- Has prompt optimisation shipped with a UI, and on which plan? Can it take annotation-queue feedback? Do LangMem prompt_memory changes reach later runs automatically?
- Can LangSmith Sandboxes isolate custom Agent Server graph code or tool calls, and on which plan?
- Do LangSmith traces keep every model response so a run can be rerun from recorded responses? How fast is a lost worker detected, and how many retries happen before a run fails?

## Corrections to the earlier report

- Report: That self-hosting needs a licence key and an Enterprise plan comes only from a search snippet, while one verified page says a standalone server needs only a Postgres DATABASE_URI. Evidence: Two official docs pages and a support article say every self-hosted topology, standalone included, needs an Enterprise plan and its licence key. The standalone page lists DATABASE_URI, REDIS_URI, LANGSMITH_API_KEY and LANGGRAPH_CLOUD_LICENSE_KEY as required. (https://docs.langchain.com/langsmith/deploy-to-self-hosted-overview)
- Report: Runs on your own Docker or Kubernetes with your own Postgres. Evidence: It also needs Redis. Redis is not the store of record, but a full Redis restarts empty and loses queued runs. The documented Kubernetes path is the full LangSmith Helm chart, and no Kubernetes path for the standalone server alone was confirmed. (https://docs.langchain.com/langsmith/agent-server-scale)
- Report: The report states no licence for the server runtime. Evidence: The MIT licence covers only the langgraph library. PyPI lists the Agent Server runtime, langgraph-api, as Elastic-2.0 (v0.18.3, 2026-11-17). (https://pypi.org/project/langgraph-api/)
- Report: The report does not say how the licence is checked. Evidence: The key is checked at startup and periodically, not only once as the standalone page says. A running server tolerates failed checks for 24 hours. At expiry it stops, with no further grace period. Egress to beacon.langchain.com is needed unless the server is air-gapped. (https://kb.langchain.com/articles/2179908067-self-hosted-license-renewal-expiration-warnings-and-post-expiry-grace-period)
- Report: The default async durability mode can lose a checkpoint on a crash mid-step. Evidence: Confirmed. The LangGraph checkpointers page says async carries a small risk that checkpoints are not written if the process crashes. Sync writes each checkpoint before the next step. (https://docs.langchain.com/oss/python/langgraph/checkpointers)
- Report: A run resumes from its last checkpoint after a worker is lost (verified by 2 of 3 checks). Evidence: Confirmed word for word on the Agent Server page. The changelog shows heartbeats, sweeping and retries. How fast a lost worker is detected and how many retries happen are not documented. (https://docs.langchain.com/langsmith/agent-server)
- Report: Annotation queues (snippet). Evidence: Now confirmed on fetched docs. Queues route items to named workspace members or use a count threshold, not roles. They are available on Cloud and on self-hosted v0.18 or later. No plan is stated. (https://docs.langchain.com/langsmith/annotation-queues)
- Report: No role-routed gates found. Evidence: Still none found. The interrupt payload goes back to the caller, and who may resume is decided in custom auth code. Fleet approvals go to the person running the agent. RBAC and custom roles are Enterprise-only. (https://docs.langchain.com/langsmith/agent-builder-essentials)
- Report: The report does not say whether feedback improves later runs. Evidence: A prompt optimisation job API exists (promptim or demo, with an auto_commit flag), but it runs offline on a dataset when someone starts it. Nothing found sends feedback into later runs automatically. (https://docs.langchain.com/langsmith/smith-api/optimization-jobs/create-job.md)
- Report: The report does not say how long a pause can wait. Evidence: An interrupt waits indefinitely and has no documented timeout. An optional thread TTL, off by default, deletes whole threads, paused ones included. (https://docs.langchain.com/oss/python/langgraph/interrupts)

## Claims the critic weakened or refuted

- weakened: A standalone Agent Server needs LANGGRAPH_CLOUD_LICENSE_KEY, which is checked once at server start-up. Note: The key is listed among variables "needed for a data plane deployment" ("authenticate ONCE at server start up"). But the KB says servers validate "at startup and periodically afterward", so "once" is out of date. Undated page. (https://docs.langchain.com/langsmith/deploy-standalone-server)
- refuted: The Developer plan includes one small Agent Server on serverless hosting at no charge. Note: Agent Server row: Developer "N/A"; Plus "1 Small Agent Server included on serverless hosting at no charge"; Enterprise "Custom". The hosting row lists Developer and Plus as Cloud only. Self-hosting is Enterprise only. No effective date. (https://www.langchain.com/pricing)
- refuted: The earlier report's statement that async durability can lose a checkpoint on a mid-step crash is not confirmed. Note: The checkpointers page (researchers did not fetch it) says async carries "a small risk that LangGraph does not write checkpoints if the process crashes during execution". The earlier report was right. The researcher quote for this page was a paraphrase, not verbatim. (https://docs.langchain.com/oss/python/langgraph/checkpointers)
- weakened: Redis holds only ephemeral data, so Postgres is the only store that matters for durability. Note: Postgres does store everything. But the page warns "a full Redis runs out of memory and restarts empty, which loses queued runs". Changelog v0.18.0rc1 (2026-10-30) fixed lost heartbeats "causing all active runs to be swept". Redis does affect run durability. (https://docs.langchain.com/langsmith/agent-server-scale)
- weakened: Feedback does not change later runs or prompts automatically. No prompt-optimisation feature was found. Note: The LangSmith API documents "Create a new prompt optimization job" (algorithm promptim or demo; dataset, evaluators and an auto_commit flag). It is an offline job someone runs, not automatic recall. Align Evals (2025-07-29) listed this as future. (https://docs.langchain.com/langsmith/smith-api/optimization-jobs/create-job.md)
- refuted: Fleet was renamed from Agent Builder in early June 2026 and launched in March 2026. Note: Changelog: "Agent Builder is now LangSmith Fleet" under March 16-20, 2026. Agent Builder "launched in private preview" October 27-31, 2025. The June 1-5, 2026 entry only restores enterprise cron. The Fleet rename sentence is on /langsmith/fleet, not /langsmith/agent-server. (https://docs.langchain.com/langsmith/fleet/changelog.md)
