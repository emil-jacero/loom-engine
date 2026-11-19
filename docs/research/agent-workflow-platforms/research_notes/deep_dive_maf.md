# Deep dive: Microsoft Agent Framework with the Durable Task extension (and Foundry Agent Service workflows as context)

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 82, "extra": 38, "confirmed": 8, "weakened": 4, "refuted": 0, "gaps": 6}.

Microsoft's MIT-licensed agent and workflow framework for .NET and Python. Its Durable Task extension, GA since November 2026, makes agents and workflows durable on the paid, Azure-hosted Durable Task Scheduler.

**Role for Loom:** partial rival. It ships durable agent workflows with human-approval waits, evaluation and an optimizer today. But it is a developer framework. Durable state needs the paid, Azure-hosted scheduler, and approver identity, tenancy, budgets and side-effect-free replay are left to the application. An Azure team could build Loom's core loop on it. An air-gapped team cannot use its durable path.

## Findings

### deploy_licence (mixed)

Durable Extension code is MIT (verified, open-source). Core agent-framework 1.26.0 declares MIT on PyPI, but its GitHub repo returned 404 on 2026-11-19. Workers run on any compute, Kubernetes included, but durable state lives in the paid Azure Durable Task Scheduler, which needs Azure connectivity (verified). The emulator keeps state in memory and is for development only (docs). No MSSQL or Postgres backend for agents was found in the pages read. A Dedicated CU lists at $0.684932/hour in westus2, about $500/month (derived, docs). HA needs 3 CUs. The Consumption price unit is unresolved.

- https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension
- https://learn.microsoft.com/en-us/azure/durable-task/common/durable-task-storage-providers
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler
- https://raw.githubusercontent.com/microsoft/agent-framework-durable-extension/main/LICENSE
- https://pypi.org/pypi/agent-framework/json
- https://prices.azure.com/api/retail/prices?$filter=serviceName eq 'Durable Task Scheduler'
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-billing

### teams_ops (mixed)

Access to the paid DTS dashboard uses Azure RBAC. The critic found three roles scoped to a scheduler or task hub, and none per run or per approval (verified). Consumption allows 10 schedulers per region with 5 task hubs each. Dedicated allows 25 task hubs per scheduler. Neither limit can be raised (docs). The open-source self-hosting guide puts identity, authorization, storage and scaling on the application (docs). Multi-tenancy, SSO, audit logs, schedules, event triggers and a Kubernetes or Helm guide were not found in the pages read.

- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-dashboard
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-billing
- https://learn.microsoft.com/en-us/agent-framework/hosting/self-hosting

### momentum (mixed)

The Durable Extension (open-source) is GA. PR #181 merged on 2026-11-08, the release notes call .NET 1.16.0 and Python 1.0.0 'General Availability', and PyPI lists 1.0.0 as Production/Stable (verified). Learn pages updated 2026-11-06 still show preview flags. Core agent-framework is at 1.26.0, Production/Stable on PyPI. The Hosting packages and the Cosmos checkpoint store are still prerelease. Foundry's visual workflow designer retires on 2026-12-01, and YAML workflows keep running as hosted agents (verified, paid). DTS is GA, and its task queues are preview (docs).

- https://github.com/microsoft/agent-framework-durable-extension/pull/181
- https://github.com/microsoft/agent-framework-durable-extension/releases
- https://pypi.org/pypi/agent-framework/json
- https://learn.microsoft.com/en-us/azure/foundry/agents/concepts/workflow
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler

### gates_waits (mixed)

Open-source: an executor pauses with ctx.request_info() or a request port. Pending requests are saved in the checkpoint and sent again on restore (docs). Durable waits last days or weeks without using compute or tokens, and no hard maximum was found. Autopurge removes only finished runs (verified). Who may answer is left to the application, and function keys do not identify users (verified). The paid DTS dashboard's Raise event has no approver field. Timeouts and escalation are application code that races a timer against the event (docs). Built-in tool approval gates tool calls.

- https://learn.microsoft.com/en-us/agent-framework/workflows/human-in-the-loop
- https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension
- https://learn.microsoft.com/en-us/azure/durable-task/sdks/durable-agents-microsoft-agent-framework
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-dashboard
- https://learn.microsoft.com/en-us/agent-framework/agents/tools/index

### involvement (mixed)

Open-source: handoff orchestrations return control to the user whenever an agent answers without handing off. Sequential, concurrent and group-chat orchestrations do not pause for free-form input on their own (docs). Tool approval and the harness agent's don't-ask-again approval let a user gate tool calls (docs). None of these were found in the pages read: optional gates, a per-person choice of which gates or steps to join, a minimum set by the project, or a person taking over an agent step and handing the result back.

- https://learn.microsoft.com/en-us/agent-framework/workflows/human-in-the-loop
- https://learn.microsoft.com/en-us/agent-framework/get-started/harness
- https://learn.microsoft.com/en-us/agent-framework/agents/tools/index

### record_replay (mixed)

Durable Extension (MIT code, state on paid DTS): crash recovery skips completed agent and executor steps, and tool calls stay at-least-once (verified). Python 1.13.0 entry checkpoints make a run replayable, but a restore calls models and tools again (verified). Rehydrating a checkpoint into a new instance works as a fork, but no documented way to edit state or inputs first was found (weakened). The paid DTS dashboard shows each session's chat history and tool calls but has no rewind or fork. Finished-run history is purged after at most 30 days (Consumption) or 90 (Dedicated) (docs).

- https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension
- https://learn.microsoft.com/en-us/agent-framework/workflows/checkpoints
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-dashboard
- https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-billing

### agents (mixed)

Open-source: function tools, hosted and local MCP, code interpreter, file search and web search. .as_tool() turns an agent into a tool for another agent. Handoff, group-chat, sequential and concurrent orchestrations exist. Ollama and Foundry Local run local models (docs). Declarative YAML workflows exist in C# and Python, with no release status stated. Durable agent state is capped at 1 MB on paid DTS. The harness agent's file access is not described as sandboxed, and the shell-tools page returned 404. Token or cost budgets, a model per step and schedules were not found in the pages read.

- https://learn.microsoft.com/en-us/agent-framework/agents/tools/index
- https://learn.microsoft.com/en-us/agent-framework/integrations/by-provider/ollama
- https://learn.microsoft.com/en-us/agent-framework/workflows/declarative
- https://learn.microsoft.com/en-us/azure/durable-task/sdks/durable-agents-microsoft-agent-framework
- https://learn.microsoft.com/en-us/agent-framework/get-started/harness

### feedback_improvement (mixed)

Open-source: a built-in evaluation framework with local checks, plus .NET LLM-judge evaluators that work with any chat client (verified). FoundryEvals needs a paid Foundry project. Paid, in preview: Foundry memory pulls facts from conversations into later runs, and single items can be listed, updated and deleted. It is billed through the models it uses (docs). Paid: the Foundry agent optimizer improves prompt or hosted agents using datasets from traces or uploads, and human ratings are not listed as an input (docs). Ratings or corrections on an output were not found in the pages read.

- https://learn.microsoft.com/en-us/agent-framework/agents/evaluation
- https://learn.microsoft.com/en-us/agent-framework/integrations/by-component/evaluation/microsoft-foundry
- https://learn.microsoft.com/en-us/agent-framework/get-started/memory
- https://learn.microsoft.com/en-us/azure/foundry/agents/concepts/what-is-memory
- https://learn.microsoft.com/en-us/azure/foundry/agents/concepts/agent-optimizer-overview

## Ahead of Loom

- It ships and is GA, backed by Microsoft: the Durable Extension is at .NET 1.16.0 and Python 1.0.0 (November 2026) and the core is at 1.26.0. Loom is a design and an unfinished MVP built by one person.
- Durable human waits work today. They last days or weeks without using compute or tokens, survive restarts, and come with a managed dashboard (paid DTS) that shows each session's chat history and tool calls.
- A wider agent toolset than Loom plans for v1: MCP (hosted and local), code interpreter, file and web search, agents used as tools, handoff and group-chat orchestrations, and local models through Ollama or Foundry Local (open-source).
- Evaluation and optimization exist now: local evaluators and LLM-judge evaluators (open-source), plus a Foundry agent optimizer that builds datasets from traces and scores candidates (paid). This covers part of Loom's post-v1 Lab.
- Foundry memory (paid, preview) already lets people list, update and delete single memory items. That matches Loom's planned 'see and delete what recall says'.

## Where Loom differs

- Fully self-hosted durable state (SQLite locally, Postgres on any Kubernetes). Microsoft's documented durable agent path keeps state in the paid, Azure-hosted DTS, which needs Azure connectivity. Its emulator is for development only, and no MSSQL or Postgres option for agents was found.
- A gate goes to a team role and is answered by a signed-in member, after a program and then a classifier try to decide it. Microsoft leaves approver identity and authorization to the application, and the dashboard's Raise event carries no approver field.
- Replay from recorded model responses, with declared side effects, rewind to any tool call, and fork with changed inputs. Microsoft's crash recovery skips completed steps, but a user-started replay calls models and tools again. No edit-before-fork was found.
- Every step runs in a Dagger sandbox on a snapshot of the directories it is given, artifacts are stored by digest, and approval seals them. Nothing like this was found in the pages read, and the harness agent's file access is not described as sandboxed.
- A per-person involvement profile, closed step outcomes, budgets on every loop, and ratings or corrections on parts of an artifact that feed a recall set. None of these were found in the pages read.

## Borrow

- Copy: pending gate requests are saved in the checkpoint and sent again on restore. Loom should make the same promise for an open gate when a run is rewound or forked.
- Copy the plain statement 'checkpointing does not make tools exactly-once; make them idempotent'. Loom should state which guarantees hold for crash recovery and which for replay, and what happens to a side effect that was not declared.
- Avoid short default retention. DTS purges finished-run history after at most 30 or 90 days. Loom's record and Lab depend on old runs, so retention should be set per project and documented.
- Integrate: the non-durable core framework (MIT, with in-memory and file checkpoints, MCP and Ollama) could run the agent turn inside a Loom step. Loom's kernel would then provide durability, so DTS is not needed.

## Still open

- Is the DTS Consumption price $0.003 per action or per million actions? The Retail Prices API shows unit '1', the docs bill per million, and the Functions pricing page amounts were masked.
- Can a Durable Extension worker use a backend outside Azure, such as a durabletask-go sidecar or MSSQL through the Functions host on Kubernetes? The durabletask-go README, read through a summarizing fetch, says DTS is its only runtime.
- Why does github.com/microsoft/agent-framework return 404, and where are the core source and LICENSE now?
- Does any Microsoft layer record who answered an approval in the orchestration history or the dashboard? Can an approval be assigned to a user or role, with reminders?
- What do the Foundry agent optimizer and Foundry memory cost, when does memory leave preview, and can human ratings feed the optimizer?

## Corrections to the earlier report

- Report: The Durable Task extension is in preview. Evidence: It became GA on 8 and 9 November 2026. PR #181 merged on 2026-11-08, and the release notes call .NET Microsoft.Agents.AI.DurableTask 1.16.0 and Python agent-framework-durabletask 1.0.0 'General Availability'. PyPI shows 1.0.0 as Production/Stable (2026-11-09). The Learn pages (updated 2026-11-06) still show preview install flags. Some neighbouring packages (Hosting, the Cosmos checkpoint store) are still prerelease. (https://github.com/microsoft/agent-framework-durable-extension/pull/181)
- Report: The durable backend is the Azure-managed Durable Task Scheduler or Azure Storage even for self-hosted workers. Evidence: Azure Storage is allowed only for Azure Functions apps. Self-hosted workers use DTS, and the documented code connects them with UseDurableTaskScheduler (.NET) or DurableTaskSchedulerWorker (Python). The storage-provider page names DTS as the only provider for the Durable Task SDKs. (https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension)
- Report: Idle sessions are deleted after 14 days. Evidence: Two Microsoft pages disagree. The durable-agents page (2026-05-04) gives a 14-day default TTL that can be configured in .NET only. The durable-extension page (updated 2026-11-06) says that for .NET schema-v2 state the unconfigured legacy 14-day TTL does not delete the entity. Python behaviour is not stated. 7 days appears only as an example setting. (https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension)
- Report: MIT licence (verified). Evidence: MIT is verified for the Durable Extension repository. For the core, only PyPI metadata shows it (agent-framework 1.26.0, 'OSI Approved :: MIT License'). github.com/microsoft/agent-framework and its GitHub API entry returned 404 on 2026-11-19, so the core LICENSE file could not be read. The licence does not cover the DTS backend, which is a paid Azure service. (https://github.com/microsoft/agent-framework)
- Report: Each agent call is checkpointed (verified). Evidence: This holds for crash recovery: completed agent calls are not run again. A replay started by the user works differently. Restoring a Python 1.13.0 entry checkpoint reruns the start executor, which calls models and tools again, and the docs tell users to check side effects. No replay from recorded model responses is documented. (https://learn.microsoft.com/en-us/agent-framework/workflows/checkpoints)
- Report: Who may answer a gate is left to the application, and function keys do not identify users. Evidence: Confirmed, with more detail. DTS RBAC has three roles scoped to a scheduler or task hub, and none per run or per approval. The dashboard's Raise event sends a named event with no approver field. Timeouts and escalation are application code that races a timer. (https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler-dashboard)
- Report: 1 MB cap per entity; approvals and timed waits last hours to weeks without holding a worker. Evidence: Both are confirmed. The 1 MB cap also applies to each orchestrator or activity payload. No hard maximum wait was found, and autopurge removes only finished runs. A finished run's history is kept at most 30 days on Consumption or 90 days on Dedicated. (https://learn.microsoft.com/en-us/azure/durable-task/scheduler/durable-task-scheduler)
- Report: (The report gives no DTS price.) Evidence: The Azure Retail Prices API lists a Dedicated Capacity Unit at $0.684932 per hour in westus2. That is about $500 per CU per month, a figure derived here and not published by Microsoft. HA needs 3 CUs, about $1,500 per month (derived). The Consumption Action meter shows 0.003 with unit '1', while the docs bill per million actions, so its unit is unresolved. (https://prices.azure.com/api/retail/prices?$filter=serviceName eq 'Durable Task Scheduler')
- Report: (Foundry Agent Service workflows given as context only.) Evidence: Only Foundry's visual workflow designer and in-portal execution retire on 2026-12-01. YAML workflow definitions keep running when deployed as hosted agents, and Microsoft points new workflows to Agent Framework. (https://learn.microsoft.com/en-us/azure/foundry/agents/concepts/workflow)

## Claims the critic weakened or refuted

- weakened: The .NET Durable Extension package 1.16.0 is labelled a General Availability release on the GitHub releases page, while the Python install commands still use --pre. Note: The same release notes also call the Python agent-framework-durabletask and -azurefunctions 1.0.0 packages GA, and the README install commands have no --pre. Only the Learn pages, last updated before GA, still show prerelease flags. (https://github.com/microsoft/agent-framework-durable-extension/releases)
- weakened: A workflow can be resumed from a chosen checkpoint on the same instance or on a new instance, but the docs describe resume and rehydrate only, with no fork or branch operation. Note: Rehydrating an earlier checkpoint into a new instance works as a fork in practice, and 1.13.0 checkpoints keep a previous_checkpoint_id lineage. What is missing is any documented way to edit inputs or state before resuming. (https://learn.microsoft.com/en-us/agent-framework/workflows/checkpoints)
- weakened: The earlier 14-day claim is incomplete: for .NET schema-v2 state the unconfigured legacy 14-day TTL does not delete the entity. The global default of 7 days is also mentioned. Note: The schema-v2 sentence is verbatim on the Nov 2026 page. But 7 days is not a default. It appears as an example ('Set global default TTL to 7 days') on the durable-agents page, which still states Default TTL 14 days. (https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension)
- weakened: Memory and history are handled by ContextProvider and HistoryProvider implementations; stored memory is supplied by the developer or Foundry managed memory, and nothing learns automatically from user feedback. Note: The quote is verbatim. But the Foundry page says FoundryMemoryProvider 'Extracts facts and summaries from conversations' and 'retrieves relevant memories in later runs' (paid). Later runs change automatically, though not from ratings. Foundry also has an agent optimizer. (https://learn.microsoft.com/en-us/agent-framework/get-started/memory)
