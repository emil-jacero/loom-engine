# Pass 1: verified findings (deep-research workflow, 2026-11-19)

Each claim below was checked by 3 adversarial verifiers; a claim survives with at least 2 of 3 votes. Treat these as the most trusted facts in this folder.

## Summary

The verified evidence covers nine products, mostly in categories 1 to 3. These are Kestra and Windmill (open-source workflow engines); LangSmith Agent Server (formerly LangGraph Platform); Microsoft Agent Framework's Durable Task extension, Foundry workflows and Copilot Studio; Google ADK 2.0 and Gemini Enterprise Agent Platform; and AWS Bedrock AgentCore. Durable waits at human gates that survive restarts are now common: Kestra, the Microsoft Agent Framework extension, LangSmith Agent Server checkpoints, ADK 2.0, AgentCore's 14-day sessions and Google's multi-day agents all have them, so this alone does not set Loom apart. No verified product combines everything Loom does. None pairs agent-native steps with a durable store you host yourself on Kubernetes, routes approvals by team role in a free self-hosted edition (Kestra and Windmill sell this only in paid tiers, and Microsoft leaves it to the application), and lets reviewer comments improve later runs. The closest matches come from opposite directions: Kestra Enterprise has role-routed durable gates but is not agent-native, while a self-hosted LangSmith Agent Server is agent-native and durable but reportedly needs an enterprise licence for its control plane. This is not the complete landscape you asked for. Durable-execution engines, coding-agent platforms and several named open-source platforms and frameworks (Dify, n8n, Langflow, Flowise, CrewAI, Mastra, OpenAI AgentKit) produced no verified claims.

## Verified findings

### 1. (high, vote 3-0, 3-0, 3-0 (three claims merged))

Kestra (open-source, self-hostable workflow orchestrator) natively supports human approval waits of days or weeks. A paused execution is stored in the database, survives server restarts and stays paused until someone resumes it through the UI or API. The pause timer (pauseDuration) is optional, and its behaviour setting (RESUME by default, or WARN, FAIL, CANCEL) applies only when the timer runs out. Assigning an approval to named users or RBAC groups, with an access-denied error for anyone else, needs the Enterprise Edition HumanTask (v1.1 and later); permissions are managed by namespace-level RBAC. How it differs from Loom: Kestra is a general YAML workflow engine, not agent-native, so its steps are not sandboxed agent turns. Role-routed gates are a paid feature. The verified evidence shows no feedback loop, run replay or forking, or agent-filled views.

Evidence: The docs (2.0 is the current version) say: 'Long approvals can take days or weeks' and 'Kestra persists execution state (including PAUSED state) in the database ... a paused execution survives server restarts and stays PAUSED until you manually resume it via the UI or API.' The Pause reference says: if pauseDuration is not set, 'the task will wait forever to be manually resumed except if a timeout is set'. HumanTask is marked 'Available on: v>=1.1 Enterprise Edition'. It has an assignment property with users and groups lists, and unauthorised users get 'Access denied to resume this execution'. One minor note: the namespace-level RBAC bullet is a general Enterprise Security statement, not specific to HumanTask. The open-source Pause task has no assignee control.

Sources: https://kestra.io/docs/use-cases/approval-processes, https://kestra.io/plugins/core/flow/io.kestra.plugin.core.flow.Pause, https://kestra.io/plugins/core/flow-ee/io.kestra.plugin.ee.flow.humantask

### 2. (high, vote 3-0)

Windmill (self-hostable workflow platform) can limit who approves a flow step. It can require approvers to be logged in, to belong to a named group (the group can be set from another node's output), and can bar the user who triggered the flow. These permission controls and approval forms come only with Cloud and Enterprise Self-Hosted, not the open-source Community Edition. The checks are also skipped when a step is resumed through its secret resume URL, because holding the URL is enough to approve. A separate claim that Windmill natively supports long approval waits was refuted (0-3), so it is not established either way.

Evidence: The docs say: 'Only logged in users who are members of the specified group can approve the step ... Customizing permissions of approval steps is a Cloud & Enterprise Self-Hosted only feature.' In the pricing table, the free open-source self-hosted column says No for all five approval-step rows (forms, self-approval prompts, require login, disable self-approval, require group) and Enterprise says Yes. The docs also say the permission checks are enforced only on the approval page and on the resume API for signed-in users, not on the secret resume URL. Gap compared with Loom: role-based answering of gates is a paid feature here and can be bypassed by anyone holding the URL.

Sources: https://www.windmill.dev/docs/flows/flow_approval, https://www.windmill.dev/pricing

### 3. (high, vote 3-0, 3-0 (two claims merged))

LangSmith Agent Server is an agent-native orchestration runtime. It was called LangGraph Platform until October 2025, then LangSmith Deployment, and the pricing page relabelled it Agent Server on 12 November 2026. Its API is built around assistants, threads, runs and cron jobs. PostgreSQL stores the core resources and checkpoints, and a queue of workers picks up runs. Runs write a checkpoint at each step, so a run whose worker is interrupted can resume from its last checkpoint. The durability modes are async (the default, written in the background after each step), sync, and exit (final state only). Cron jobs overlap with Loom's scheduled automations, and the per-step checkpoints overlap with Loom's durable kernel.

Evidence: The docs say: 'LangSmith Agent Server is a workflow orchestration runtime for agent workloads' and 'LangSmith Deployment is now LangSmith Agent Server.' They also say: 'They make runs durable: if a worker is interrupted, the run can resume from the last checkpoint rather than from the beginning.' The LangGraph source sets durability's default to 'async'. One caveat from the LangGraph checkpointer docs: async writes run in the background, so a crash mid-step can lose a checkpoint, and 'after each step' slightly overstates the guarantee. PostgreSQL is the default checkpoint store; MongoDB or a custom store can replace it. Human-in-the-loop interrupts and time-travel or forking were not part of the verified claims.

Sources: https://docs.langchain.com/langsmith/agent-server, https://github.com/langchain-ai/langgraph (libs/langgraph/langgraph/pregel/main.py), pricingsaas.com tracker of the LangSmith pricing page (secondary)

### 4. (medium, vote 2-1)

Agent Server runs in LangSmith Cloud, in a Hybrid setup (servers you host yourself that send traces to LangSmith), or fully on your own infrastructure using Docker, Docker Compose or Kubernetes. A standalone server, Hybrid included, has no control plane: you supply PostgreSQL through DATABASE_URI. A self-hosted control plane can also use a custom PostgreSQL. Search snippets suggest that managed Hybrid and the self-hosted control plane need an Enterprise plan or licence key. That makes it the only agent-native runtime in the verified evidence that runs on your own Kubernetes with your own durable store, which is Loom's deployment model.

Evidence: The docs say: 'A standalone Agent Server, including one in a Hybrid setup, has no control plane, so you provide the database and pass its connection string in DATABASE_URI.' The Hybrid page lists only Agent Servers and LangSmith tracing as components. Older docs described Hybrid as a control plane run by LangChain, which explains the split vote. The Enterprise-licence point comes from search snippets, not a fetched page.

Sources: https://docs.langchain.com/langsmith/agent-server, https://docs.langchain.com/langsmith/hybrid, https://docs.langchain.com/langsmith/deploy-standalone-server, https://docs.langchain.com/langsmith/self-hosted-platform-features

### 5. (high, vote 3-0, 3-0, 3-0 (three claims merged))

Among the agent frameworks, Microsoft Agent Framework's Durable Task extension (still in preview) is the closest architectural match to Loom's kernel. The framework itself is MIT-licensed, and its 1.0 general availability was reported in April 2026. The extension supports human approvals and timed waits of hours, days or weeks without holding a worker, and agent sessions survive crashes, restarts and scaling. Each agent call is checkpointed, so completed calls are not run again on recovery, and graph workflows built with WorkflowBuilder are checkpointed step by step with no change to their definition. Gates are declared as RequestPort nodes (.NET) or with ctx.request_info() (Python). On Azure Functions the framework generates endpoints to start a run, check status and pending approvals, and send an approval response that resumes the run. It differs from Loom in four ways. First, who may answer a gate is left to the application: there is no role-based routing, and function keys do not identify the user. Second, the durable backend is the Azure-managed Durable Task Scheduler, or Azure Storage on Functions, even for workers you host yourself on Kubernetes; the Docker emulator is for local development only. Third, a tool call that was in progress during a failure can run again (at-least-once). Fourth, idle sessions are deleted after 14 days by default, and entity state is capped at 1 MB.

Evidence: The docs say: 'Support human-in-the-loop approvals or timed waits that can last hours, days, or weeks without consuming compute resources' and 'Each agent call is checkpointed ... Completed agent calls aren't re-executed on recovery.' The newer hosting guide (updated 2026-11-06) says orchestrations 'wait for days or even weeks while waiting for human responses'. It also tells developers to 'Authenticate callers and authorize access to each session, workflow, and human-approval response'. Packages still install with --prerelease, and no GA announcement was found. 'Without consuming compute' scales to zero only on serverless Flex Consumption; on your own compute the worker keeps running.

Sources: https://learn.microsoft.com/azure/durable-task/sdks/durable-agents-microsoft-agent-framework, https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension, https://github.com/microsoft/agent-framework

### 6. (medium, vote 2-1)

Multi-agent workflows in Microsoft Foundry Agent Service went into public preview at Ignite in November 2025. They are built on Microsoft Agent Framework and authored in a visual designer or in YAML, with Sequential, Human-in-the-loop and Group chat templates, and they deploy as hosted agents in a proprietary managed Azure service. No self-hosting is described. The Azure update lists persistent state and error recovery. No Microsoft source found says the feature reached GA, and a third-party claim that it retires on 1 December 2026 could not be confirmed.

Evidence: The announcement says: 'At Microsoft Ignite, we are excited to announce the public preview of multi-agent workflows in Foundry Agent Service ... built on the Microsoft Agent Framework that brings visual and YAML-based orchestration into the agent lifecycle.' A March 2026 Agent Service GA post still listed workflow agents as preview. A separate claim about built-in evaluation and drift detection was refuted (1-2), so Foundry's quality loop is unverified.

Sources: https://devblogs.microsoft.com/foundry/introducing-multi-agent-workflows-in-foundry-agent-service/, Azure update AZ525999 (Public Preview: Multi-agent workflows in Foundry Agent Service, 18 Nov 2025)

### 7. (high, vote 3-0)

Microsoft Copilot Studio agent flows have a built-in 'Request for information' action, listed under Human review. It pauses the flow, collects input from designated human reviewers, then resumes, and later steps can use each answer as a parameter. Limits: only the first response counts, reviewers must be inside the tenant, there are five input types (Text, Yes/No, Email, Number, Date), and the page does not say how long a flow can wait or what happens on timeout. It is proprietary low-code SaaS built around Microsoft 365. The human gate is the only overlap with Loom; it has no self-hosting, and its durability over multi-day waits is not documented.

Evidence: The docs (updated 2026-10-15) say: 'Request information is an action that lets you: 1. Pause execution. 2. Collect input from designated human reviewers before proceeding with subsequent steps. 3. Use input from human reviewers in subsequent steps.' The same page says requests are sent by email through Outlook. A separate claim that the gate is Outlook-only with no in-product queue was refuted (0-3), so the full set of delivery channels is unsettled. GA status is unconfirmed by Microsoft; one third-party blog says 2026-01-30.

Sources: https://learn.microsoft.com/en-us/microsoft-copilot-studio/flows-request-for-information

### 8. (high, vote 3-0, 3-0 (two claims merged))

Google ADK 2.0 reached general availability for Python on 19 May, Go on 30 June and TypeScript on 21 August 2026. It adds a graph-based workflow runtime to the ADK agent framework. Code, not the LLM, decides routing, and deterministic steps (tool calls, human-in-the-loop) are combined with open-ended LLM steps. There is also a collaborative mode with a coordinator agent and subagents; the dynamic workflows feature is still alpha. The launch post says nothing about durability. Google's ADK Go 2.0 announcement and the adk.dev docs, however, say any node can pause the graph to ask a human, and the workflow durably waits and resumes, even across process restarts, with run state kept in the session. Multi-day durability depends on the session backend or on ADK's DBOS and Restate plugins. In other words, durable-execution engines show up as plug-in backends for agent frameworks.

Evidence: The launch post says: 'this new release introduces a structured workflow runtime and task-collaboration model' and 'compose deterministic steps—like tool calls or a Human-in-the-Loop (HITL)—with open-ended' LLM steps. The Go 2.0 announcement says 'the workflow durably waits for the answer' and the scheduler can 'resume later — even across process restarts'. Note that ADK v1 already had Sequential, Loop and Parallel workflow agents, now deprecated, so 2.0 adds a graph runtime rather than workflows as such. Listed breaking changes cover the event schema, session storage, and BaseException catching that breaks HITL pauses.

Sources: https://developers.googleblog.com/en/why-we-built-adk-20/, https://adk.dev/2.0, Google Developers Blog: Announcing ADK Go 2.0 (30 June 2026), PyPI google-adk

### 9. (medium, vote 2-1, 3-0 (two claims merged))

Google's Gemini Enterprise Agent Platform, announced 22 April 2026, is a managed Google Cloud service for agents that run on their own for days. They keep state backed by Memory Bank, which other Google pages cap at about seven days. Agents are built in the low-code Agent Studio, the config-driven Managed Agents API, or code-first ADK 2.0, and Google pitches deterministic agent-to-agent paths for critical flows such as compliance. The launch post names no approval-gate feature, but a May 2026 Google post says its Agent Executor runtime resumes after outages and human-in-the-loop confirmations using an event log and snapshots, so the platform does have gates. Differences from Loom: it stresses autonomous persistence over gated runs, its graph workflows live in ADK (Agent Studio is not a workflow-graph editor), and no self-hosted option was verified.

Evidence: The post says: 'Support for multi-day workflows: You can now deploy long-running agents that run autonomously for days at a time' and the 'graph-based framework allows you to define clear, reliable logic for how agents work together'. The Agent Executor post says: 'Long-running execution requires the ability to resume after outages or agentic interruptions such as human-in-the-loop (HITL) confirmations.' The main source is a vendor marketing post. A separate claim that Vertex AI was absorbed into the platform and that no self-hosted option exists was refuted (0-3), so the rebrand details are unsettled.

Sources: https://cloud.google.com/blog/products/ai-machine-learning/introducing-gemini-enterprise-agent-platform?hl=en, Google Cloud blog: Agent Executor: Google's distributed agent runtime (21 May 2026), https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents

### 10. (high, vote 3-0)

AWS Bedrock AgentCore Runtime added an 'Instances' compute type in August 2026. It runs agents on AWS-managed EC2 inside the customer's AWS account, with persistent sessions of up to 14 days and GPU instance types, and data stays in the account. AgentCore is still a managed, Region-based AWS service and cannot be hosted on your own Kubernetes. EKS appears only as a place where agents or MCP servers that AgentCore calls or evaluates can run. The same release notes record Recommendations and A/B Testing reaching GA in June 2026 and working on agents anywhere. That improvement loop works from traces and evaluator scores, not from reviewer comments as in Loom. Two claims were refuted: that Step Functions natively wraps AgentCore agents in human approval steps, and the detailed account of an 'agent performance loop'. AgentCore's workflow and gate story is therefore unverified.

Evidence: The release notes say: 'Instances runs your agents on AWS managed Amazon EC2 infrastructure in your own AWS account ... Instances support persistent sessions of up to 14 days and GPU-accelerated instance types.' The word Kubernetes does not appear on the page. A June 2026 entry says Recommendations and A/B Testing work 'on AgentCore runtime, AWS Lambda, Amazon EKS, or non-AWS environments'; this comes from the verifier's reading of the release notes, not the core claim. 'Not self-hostable' is an inference, though a well-grounded one.

Sources: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/release-notes.html

### 11. (medium, vote n/a (synthesis))

In the verified evidence, a durable wait at a human gate that survives restarts is common, so on its own it does not set Loom apart. Kestra, the Microsoft Agent Framework Durable Task extension, LangSmith Agent Server checkpoints, ADK 2.0, AgentCore's 14-day sessions and Google's multi-day agents all have one. Three Loom features had no verified equivalent. (a) Approval routing by team role in a free, self-hosted edition: Windmill and Kestra keep it in paid tiers, Microsoft Agent Framework leaves it to the application, and Copilot Studio sends to designated reviewers inside the tenant. (b) Reviewer comments that improve later runs: the only improvement loop found, AWS Recommendations and A/B Testing, works from traces and evaluator scores. (c) Replay and forking of recorded runs. These are gaps in the evidence, not proof that no product has these features, because categories 4 to 6 were barely covered.

Evidence: This is a synthesis across claims 0 to 16, not a single sourced statement. Role-based gating is confirmed as paid-only in Windmill (pricing table) and as Enterprise-only in Kestra (HumanTask, v1.1+ EE). Microsoft's hosting guide explicitly delegates authorisation of approval responses to the developer. No claim about comment-driven improvement or run forking was raised for any product.

Sources: https://kestra.io/docs/use-cases/approval-processes, https://www.windmill.dev/docs/flows/flow_approval, https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension, https://docs.langchain.com/langsmith/agent-server, https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/release-notes.html, https://learn.microsoft.com/en-us/microsoft-copilot-studio/flows-request-for-information

### 12. (medium, vote n/a (synthesis))

The verified products split by deployment. The hyperscaler offerings keep the durable store under vendor management, even when compute runs in the customer's account: AgentCore, Foundry, the Durable Task Scheduler behind Microsoft Agent Framework, Gemini Enterprise Agent Platform and Copilot Studio. The options you can host yourself are either general workflow engines that are not agent-native (Kestra, Windmill) or LangSmith Agent Server, whose self-hosted control plane reportedly needs an enterprise licence. ADK 2.0 is an open-source framework that could plausibly be self-hosted with your own session backend, but this was not verified. Loom's position, an agent-native durable kernel on any Kubernetes cluster with team roles built in, sits in the gap between these groups.

Evidence: AgentCore: 'AWS managed Amazon EC2 infrastructure in your own AWS account', with no Kubernetes hosting option. Microsoft Agent Framework: 'Self-hosted workers also use DTS for durable scheduling, state, and dashboard visibility.' LangSmith: standalone servers on Docker or Kubernetes with your own PostgreSQL. The licence point comes from search snippets. This positioning is an inference from the claims above.

Sources: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/release-notes.html, https://learn.microsoft.com/en-us/agent-framework/hosting/durable-extension, https://docs.langchain.com/langsmith/hybrid, https://kestra.io/docs/use-cases/approval-processes, https://www.windmill.dev/pricing

## Caveats

Coverage falls well short of 'all competitors'. Only nine products have verified claims. The following produced nothing verified:
- Durable-execution engines: Temporal, Inngest, Trigger.dev and Hatchet. DBOS and Restate appear only as ADK plugins.
- Coding-agent platforms (category 5): none at all, including Factory, Devin, GitHub Copilot coding agent, OpenHands and Sourcegraph Amp.
- Named open-source platforms: Dify, n8n, Langflow and Flowise.
- Frameworks: CrewAI, Mastra, and OpenAI Agents SDK or AgentKit.
- Enterprise platforms: Salesforce Agentforce (its claim was refuted 1-2) and ServiceNow.
- Category 6 evaluation and feedback tools.
These need a second pass before the landscape can be called complete.

Licences were mostly not verified. Only Microsoft Agent Framework (MIT) is confirmed. From background knowledge, not checked in this run: Kestra's core is Apache-2.0 with an Enterprise Edition; Windmill's core is AGPLv3 with an Enterprise Edition; the LangGraph library is MIT while Agent Server is proprietary and licensed; ADK is Apache-2.0.

Nearly all sources are vendor docs or vendor blogs. They describe features, not reliability in production, and the Google launch post is marketing.

Time sensitivity is high:
- The Microsoft Agent Framework Durable Task extension is in preview.
- Foundry workflows are in preview, and a third party says they retire on 1 December 2026; this is unconfirmed.
- ADK dynamic workflows are alpha.
- Copilot Studio's GA date is unconfirmed.
- LangChain has renamed the product twice: LangGraph Platform became LangSmith Deployment in October 2025, then Agent Server in November 2026.

Refuted claims do not prove a feature is absent; the refutation may have hit one detail, such as a date. Contradictory signals sit around:
- Windmill's long waits
- AgentCore with Step Functions gates and the performance loop
- the Vertex AI rebrand
- Foundry evaluation
- Copilot Studio's delivery channel. The doc says Outlook email, but the claim that it is Outlook-only with no in-product queue was refuted.

Security notes relevant to Loom's design: Windmill's secret resume URL skips approver checks, and Microsoft's function keys do not identify users.

Leads for a follow-up pass, unverified and from background knowledge:
- Durable or agentic process engines: Camunda (agentic BPMN with user tasks), Orkes Conductor, UiPath agentic automation, Prefect, Argo Workflows.
- Hosted coding agents: OpenAI Codex cloud, Google Jules, Cursor background agents, Ona (formerly Gitpod).
- Open-source agent platforms: Activepieces, Letta, Agno, PydanticAI.
- Dagger's own LLM and agent features, which matter directly because Loom runs on Dagger.

## Open questions

- Do any coding-agent platforms (Factory, Devin, GitHub Copilot coding agent, OpenHands, Amp, Codex cloud, Jules) support multi-step workflows from feature request to pull request, with durable human gates routed by team role? This is Loom's flagship use case, and category 5 produced no verified claims.
- Does any product turn human reviewer comments into improvements for later runs, as Loom's feedback system does? The only improvement loop found, AWS AgentCore's Recommendations and A/B Testing, works from traces and evaluator scores.
- Which products let you replay and fork recorded runs? LangGraph checkpoint time-travel and Temporal or Restate workflow histories are likely candidates, but none were verified here.
- In their free self-hosted editions, do Dify, n8n, Langflow, Flowise, Temporal, Inngest, Trigger.dev and Hatchet hold durable multi-day approval waits, and do any route gates by role without a paid tier?

## Refuted claims (do not repeat these as fact)

- {"claim": "Windmill flows can suspend at an approval step and wait for a configurable number of approval events delivered to generated resume URLs, like a webhook. If too few approvals arrive, the flow stays suspended indefinitely unless a timeout is set. This is native support for long human-approval waits.", "vote": "0-3", "source": "https://www.windmill.dev/docs/flows/flow_approval"}
- {"claim": "Since July 2026, AWS Step Functions integrates natively with the AgentCore harness. A Step Functions workflow can run several agent harnesses in sequence or in parallel and wrap them in human approval, error handling or conditional routing steps. This is AWS's way of putting agent steps inside a durable workflow with human gates, the same space as Loom's kernel and approval gates. Durability and approvals come from Step Functions, not from AgentCore itself. In May 2026 Gateway also added MCP elicitation, so a tool can ask a person to confirm partway through its execution.", "vote": "0-3", "source": "https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/release-notes.html"}
- {"claim": "AgentCore has a feedback-driven improvement loop, called the 'agent performance loop'. It was in preview in April and May 2026, and Recommendations, Batch Evaluations and A/B Testing went GA in July 2026. It analyses production traces and evaluator outputs, recommends changes to system prompts and tool descriptions, replays historical sessions to catch regressions, and A/B tests changes on live traffic. The source says it works for agents running on AgentCore, Lambda, EKS or outside AWS. Loom's feedback system improves later runs from user comments; this loop improves prompts from traces and evaluator scores instead.", "vote": "0-3", "source": "https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/release-notes.html"}
- {"claim": "Google rebranded and absorbed Vertex AI into Gemini Enterprise Agent Platform (announced April 22, 2026). All future Vertex AI services and roadmap work ship only through Agent Platform, which makes it Google's single hyperscaler competitor in the agent-plus-workflow space. It is a proprietary Google Cloud service. The post names no self-hosted, GKE or on-prem deployment option.", "vote": "0-3", "source": "https://cloud.google.com/blog/products/ai-machine-learning/introducing-gemini-enterprise-agent-platform?hl=en"}
- {"claim": "Foundry workflows ship with a Human-in-the-loop template, alongside Sequential and Group chat templates. The post gives no details on durable long waits, persistence or checkpointing for approvals, so how well it matches Loom's days-long approval gates cannot be judged from this source.", "vote": "0-3", "source": "https://devblogs.microsoft.com/foundry/introducing-multi-agent-workflows-in-foundry-agent-service/"}
- {"claim": "Foundry workflows have built-in evaluation and a feedback-style quality loop. Out-of-the-box evaluators can run on a schedule or automatically, and drift detection runs after deployment. This is evaluation that monitors quality, not feedback comments that change later runs.", "vote": "1-2", "source": "https://devblogs.microsoft.com/foundry/introducing-multi-agent-workflows-in-foundry-agent-service/"}
- {"claim": "The human gate in Copilot Studio is delivered only through Outlook email, not through a dedicated in-product review queue; the reviewer fills in the fields in Outlook, and the flow resumes when they submit.", "vote": "0-3", "source": "https://learn.microsoft.com/en-us/microsoft-copilot-studio/flows-request-for-information"}
- {"claim": "Salesforce's new Agentforce Builder (Pilot, announced at Dreamforce 2025) runs on a hybrid reasoning engine and supports both pro-code authoring (Agent Script, a new agent-definition language) and no-code authoring (Canvas view). Salesforce presents Agent Script as the way to make agents deterministic, using control flows and conditional topic transitions.", "vote": "1-2", "source": "https://developer.salesforce.com/blogs/2025/10/build-and-optimize-agents-with-new-agentforce-360-features"}

## Sources fetched

- {"url": "https://awesomeosai.com/self-hosted/ai-agents", "quality": "blog", "angle": "Open-source self-hostable agent and workflow platforms", "claimCount": 5}
- {"url": "https://www.sim.ai/library/open-source-ai-agent-platforms", "quality": "blog", "angle": "Open-source self-hostable agent and workflow platforms", "claimCount": 5}
- {"url": "https://www.ayautomate.com/blog/dify-alternatives", "quality": "blog", "angle": "Open-source self-hostable agent and workflow platforms", "claimCount": 5}
- {"url": "https://www.windmill.dev/docs/flows/flow_approval", "quality": "primary", "angle": "Open-source self-hostable agent and workflow platforms", "claimCount": 5}
- {"url": "https://kestra.io/docs/use-cases/approval-processes", "quality": "primary", "angle": "Open-source self-hostable agent and workflow platforms", "claimCount": 5}
- {"url": "https://jimmysong.io/blog/open-source-ai-agent-workflow-comparison/", "quality": "blog", "angle": "Open-source self-hostable agent and workflow platforms", "claimCount": 5}
- {"url": "https://docs.langchain.com/langsmith/agent-server", "quality": "primary", "angle": "Agent frameworks with hosted or deployable runtimes", "claimCount": 5}
- {"url": "https://learn.microsoft.com/azure/durable-task/sdks/durable-agents-microsoft-agent-framework", "quality": "primary", "angle": "Agent frameworks with hosted or deployable runtimes", "claimCount": 5}
- {"url": "https://developers.googleblog.com/en/why-we-built-adk-20/", "quality": "primary", "angle": "Agent frameworks with hosted or deployable runtimes", "claimCount": 5}
- {"url": "https://trigger.dev/production-ai-agent-frameworks-comparison", "quality": "blog", "angle": "Agent frameworks with hosted or deployable runtimes", "claimCount": 5}
- {"url": "https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/release-notes.html", "quality": "primary", "angle": "Hyperscaler and enterprise agent platforms", "claimCount": 5}
- {"url": "https://cloud.google.com/blog/products/ai-machine-learning/introducing-gemini-enterprise-agent-platform?hl=en", "quality": "primary", "angle": "Hyperscaler and enterprise agent platforms", "claimCount": 5}
- {"url": "https://devblogs.microsoft.com/foundry/introducing-multi-agent-workflows-in-foundry-agent-service/", "quality": "primary", "angle": "Hyperscaler and enterprise agent platforms", "claimCount": 5}
- {"url": "https://learn.microsoft.com/en-us/microsoft-copilot-studio/flows-request-for-information", "quality": "primary", "angle": "Hyperscaler and enterprise agent platforms", "claimCount": 5}
- {"url": "https://developer.salesforce.com/blogs/2025/10/build-and-optimize-agents-with-new-agentforce-360-features", "quality": "primary", "angle": "Hyperscaler and enterprise agent platforms", "claimCount": 5}
- {"url": "https://www.techtarget.com/ai/news/366618614/ServiceNow-intros-AI-agent-studio-and-orchestrator", "quality": "secondary", "angle": "Hyperscaler and enterprise agent platforms", "claimCount": 5}
- {"url": "https://cadenya.com/other-content/durable-execution-for-ai-agents", "quality": "blog", "angle": "Durable execution engines used for agents", "claimCount": 5}
- {"url": "https://render.com/articles/best-durable-workflow-platforms-for-ai-agents-and-llm-workloads", "quality": "blog", "angle": "Durable execution engines used for agents", "claimCount": 5}
- {"url": "https://www.zenml.io/blog/inngest-alternatives", "quality": "blog", "angle": "Durable execution engines used for agents", "claimCount": 5}
- {"url": "https://mastra.ai/articles/best-software-factory", "quality": "blog", "angle": "Software-factory and coding-agent orchestration", "claimCount": 5}
- {"url": "https://openhands.dev/blog/introducing-agent-canvas", "quality": "primary", "angle": "Software-factory and coding-agent orchestration", "claimCount": 5}
- {"url": "https://openhands.dev/blog/openhands-enterprise-agent-control-plane", "quality": "blog", "angle": "Software-factory and coding-agent orchestration", "claimCount": 5}
- {"url": "https://factory.ai/news/software-factory", "quality": "primary", "angle": "Software-factory and coding-agent orchestration", "claimCount": 5}
