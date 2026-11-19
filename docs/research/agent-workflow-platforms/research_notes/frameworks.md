# Agent Framework and Runtime Competitors to Loom (as of 2026-11-19)

Scope: licence, self-hosting, human-in-the-loop, team features, evals/feedback, replay/forking, and biggest difference from Loom, for CrewAI, Mastra, OpenAI Agents SDK / AgentKit / Agent Builder, Pydantic AI, LlamaIndex Workflows / LlamaAgents, Letta, and Haystack / deepset. Licence-only checks for LangGraph, LangSmith Agent Server, Google ADK, and Microsoft Agent Framework.

Confidence labels: "fetched" = read from the page or file at the URL. "snippet" = seen only in search-result text, not fetched. "third-party" = from a non-vendor page. "not found" = searched, no usable source.

## Licence

### Takeaway
Every open-source framework here is permissive (MIT or Apache 2.0). The commercial runtimes are where licensing gets restrictive: Mastra's `ee/` directories, LangSmith Agent Server's license key, and CrewAI AMP and Haystack Enterprise are all proprietary, and the Microsoft Agent Framework licence could not be verified.

### Cited Findings
- CrewAI framework: MIT License, "Copyright (c) 2025 crewAI, Inc." (fetched) — [LICENSE](https://raw.githubusercontent.com/crewAIInc/crewAI/main/LICENSE)
- CrewAI AMP / Enterprise: no licence statement on the AMP docs page; it says AMP "builds on the open-source CrewAI framework" (fetched) — [CrewAI AMP docs](https://docs-platform.crewai.com/platform/en/introduction). The AMP platform itself is proprietary as far as the sources show, but no explicit licence was found.
- Mastra: split licence. Apache License 2.0 for content outside `ee/` directories. Content under any directory named `ee/` is licensed under a separate license defined in `ee/LICENSE`, whose name and version were not stated on the page. Examples named: `@mastra/core/auth/ee`, `@mastra/core/agent-builder/ee`, `@mastra/editor/ee` (fetched) — [Mastra LICENSE.md](https://raw.githubusercontent.com/mastra-ai/mastra/main/LICENSE.md)
- OpenAI Agents SDK (`openai-agents-python`): MIT License, "Copyright (c) 2025 OpenAI" (fetched) — [LICENSE](https://raw.githubusercontent.com/openai/openai-agents-python/main/LICENSE)
- OpenAI AgentKit / Agent Builder: hosted, proprietary product. No separate licence page was fetched. Being deprecated (see Deployment).
- Pydantic AI: MIT License, "Copyright (c) Pydantic Services Inc. 2024 to present" (fetched) — [LICENSE](https://raw.githubusercontent.com/pydantic/pydantic-ai/main/LICENSE)
- Pydantic AI durable-execution integrations (Temporal, DBOS, Prefect, Restate, AWS Lambda, and others): the docs page says nothing about their licences (fetched) — [Durable execution overview](https://pydantic.dev/docs/ai/integrations/durable_execution/overview/). Not found: a per-engine licence statement.
- LlamaIndex: the `llama_deploy` repo is MIT, "Copyright (c) 2024 LlamaIndex" (fetched) — [LICENSE](https://raw.githubusercontent.com/run-llama/llama_deploy/main/LICENSE). The main `llama_index` repo licence was not fetched. Treat the framework as likely MIT, unverified. LlamaAgents / LlamaCloud licence: not found.
- Letta: Apache License 2.0 (fetched) — [LICENSE](https://raw.githubusercontent.com/letta-ai/letta/main/LICENSE). No additional cloud or enterprise licence text found in the file. Letta Cloud terms: not found.
- Haystack framework: Apache License 2.0 (fetched) — [LICENSE](https://raw.githubusercontent.com/deepset-ai/haystack/main/LICENSE). Haystack Enterprise Platform (formerly deepset AI Platform) is commercial and contact-sales only, per a third-party review (snippet) — [search result](https://www.capterra.co.za/software/1158479/Haystack-by-deepset).
- LangGraph: MIT License, "Copyright (c) 2024 LangChain, Inc." (fetched) — [LICENSE](https://raw.githubusercontent.com/langchain-ai/langgraph/main/LICENSE)
- LangSmith Agent Server (self-hosted): proprietary licence key. Self-hosted deployments need an Enterprise plan and a license key from LangChain. The key is set as `LANGGRAPH_CLOUD_LICENSE_KEY`, checked once at startup, and validated against LangSmith SaaS (snippet) — [Self-hosted overview](https://docs.langchain.com/langsmith/deploy-to-self-hosted-overview). The `langgraph-api` directory returned 404 on fetch, so no separate licence file was read.
- Google ADK (`adk-python`): Apache License 2.0 (fetched) — [LICENSE](https://raw.githubusercontent.com/google/adk-python/main/LICENSE)
- Microsoft Agent Framework: not verified. Both `LICENSE` and `python/LICENSE` returned 404. See Gaps.

### Inferences
- Among the frameworks, the only copyleft-free permissive stack that also has a self-hosted runtime is the framework code itself. Each vendor's hosted or self-hosted server is where the licence restriction sits.
- LangSmith Agent Server and Mastra's `ee/` code are the two clearest cases where "open-source framework, proprietary runtime" applies. Loom's own licence position should be compared against these.

### Gaps
- Microsoft Agent Framework licence: both candidate URLs returned 404. Not verified.
- LlamaIndex main framework licence: not fetched (only `llama_deploy`).
- Mastra `ee/LICENSE` name and version: not stated on the page read. Not found.
- LangSmith Agent Server licence terms beyond the key requirement, and grace-period length after expiry: not found.

## Deployment

### Takeaway
Self-hosting is available for Mastra (Node server, Helm chart), LlamaAgents (own infrastructure), Letta (App Server), Haystack Enterprise (private cloud, on-prem, air-gapped), and LangSmith (Kubernetes, Enterprise plan). CrewAI AMP's self-hosting status is unclear from the primary docs. OpenAI's visual builder is not self-hostable and is being shut down. Pydantic AI, the OpenAI Agents SDK, and Google ADK are libraries you run yourself. Run-state stores are only documented for a few of them.

### Cited Findings
- CrewAI AMP: deployment on the docs page is from GitHub, any Git provider, ZIP upload, CrewAI CLI, or Studio. The page does not mention cloud, self-hosted, or on-prem options (fetched) — [AMP docs](https://docs-platform.crewai.com/platform/en/introduction)
- CrewAI AMP on-prem: a CrewAI blog post with HPE describes dedicated on-prem AI infrastructure combining HPE hardware with CrewAI Enterprise (snippet) — [CrewAI x HPE](https://blog.crewai.com/on-prem-agentic-ai-infrastructure-hpe-and-crewai/). A separate enterprise docs page describes a production install on Amazon EKS with Aurora PostgreSQL and S3 (snippet) — [AWS guide](https://enterprise-docs.crewai.com/deployment-guides/aws-workos-wharf-studio). Whether this is generally available was not confirmed.
- Mastra: self-hosted as a standard Node.js HTTP server; Node.js 22.13.0+, Bun, Deno, Cloudflare listed as runtimes (snippet) — [Mastra deployment overview](https://mastra.ai/docs/deployment/overview.md). Mastra Helm chart for Kubernetes, post dated Aug 26, 2026 (snippet, date not checked) — [Helm chart post](https://mastra.ai/blog/introducing-mastra-helm-chart). Mastra Cloud is being replaced by the Mastra platform with separate Studio and Server products, and the platform does not host a database for you (snippet) — [Mastra Cloud migration](https://mastra.ai/guides/migrations/mastra-cloud). Mastra suspended-run snapshots are stored in your configured storage provider and persist across restarts (fetched) — [Suspend and resume](https://mastra.ai/docs/workflows/suspend-and-resume)
- OpenAI Agent Builder: "OpenAI is deprecating Agent Builder" and it "is scheduled to shut down on November 30, 2026." Existing users can keep using it during a transition window. ChatKit is not affected (fetched) — [Agent Builder guide](https://developers.openai.com/api/docs/guides/agent-builder). Same page: the visual builder is not described as self-hostable; you can "Copy the workflow code and use it anywhere" and run ChatKit on your own infrastructure (fetched). Competitor comparison pages also say the Agents SDK is the successor (third-party, not confirmed on OpenAI's page) and that an "Evals platform" shuts down the same day (third-party, unverified).
- OpenAI Agents SDK: code-first library. Hosting is the user's responsibility. Run state store: not found in the docs read.
- OpenAI AgentKit pricing: tooling billed through standard API usage, with no separate AgentKit price list found (third-party, snippet) — [eesel.ai pricing](https://www.eesel.ai/blog/openai-agentkit-pricing)
- Pydantic AI: a library. Durable engines: Temporal, DBOS, Prefect, Restate, AWS Lambda (Pydantic AI Harness), Absurd, pgtask, Azure Durable Task, Apache Airflow (fetched) — [Durable execution overview](https://pydantic.dev/docs/ai/integrations/durable_execution/overview/). The page does not say where each engine keeps state. For persistence outside an engine, it points to `StepPersistence`, which snapshots steps "to a store you choose" (fetched; persistence page not fetched).
- LlamaIndex / LlamaAgents: workflows deploy to LlamaCloud or your own infrastructure. Production runtime is the `llama-agents` server plus `llamactl` CLI. The `llama-deploy` package is described as deprecated (snippet; third-party comparison article) — [LlamaAgents docs](https://developers.llamaindex.ai/python/llamaagents/). Default server store is built-in SQLite, and a custom store can be supplied (snippet) — [search result](https://developers.llamaindex.ai/python/llamaagents/workflows/deployment/). Opt-in DBOS durability (`llama-agents-dbos`) is described in a 2026 third-party guide (snippet).
- Letta: managed Letta Cloud, or self-hosted "the complete runtime yourself with the Letta App Server." Self-hosting section lists App Server, Channels, and Bring Your Own Machine. Docker appears only under "Deprecated" in the navigation (fetched) — [Letta docs](https://docs.letta.com/). Persistence store (Postgres/SQLite): not found on the page read.
- Haystack Enterprise Platform: managed cloud, or self-hosted in private cloud, on-premises data center, or air-gapped network (snippet, vendor site) — [deepset platform](https://deepset.ai/products-and-services/deepset-ai-platform). Run state store: not found. Kubernetes specifics: not found in the sources read.
- LangSmith Agent Server (self-hosted): Kubernetes and Helm chart; license key required (snippet) — [Kubernetes docs](https://docs.langchain.com/langsmith/kubernetes.md). Run state store: not found in the snippet.
- Google ADK: `adk deploy docker`, `adk deploy cloud_run`, and Agent Runtime on Gemini Enterprise Agent Platform (formerly Vertex AI Agent Engine). GKE and generic self-hosting are not described (fetched) — [adk-python README](https://raw.githubusercontent.com/google/adk-python/main/README.md). Session state store options: not described on the README.

### Inferences
- Self-hosting is a standard offering for the frameworks that are libraries, and a paid, licence-key or contact-sales option for the platforms (LangSmith, Haystack Enterprise, Mastra's paid tier where it applies).
- OpenAI is moving away from a hosted visual builder toward code, so the hosted-only comparison point for it is disappearing. Confirm the Agents SDK and ChatKit story separately.
- CrewAI AMP's self-hosting is the main open question for a Kubernetes-first competitor.

### Gaps
- CrewAI AMP: self-hosted or on-prem GA status, and the run state store: not found on the primary docs page read.
- OpenAI Agents SDK run state store and session backends: not found.
- Letta persistence store and deployment on Kubernetes: not found.
- Haystack Enterprise state store and Kubernetes support: not found.
- LangSmith Agent Server run state store: not found in the search snippet.
- Microsoft Agent Framework deployment: not checked.

## Human-in-the-loop (pause for hours or days, resume after restart)

### Takeaway
Mastra and Pydantic AI (with a durable engine) document pause-and-resume that survives restarts. LlamaAgents supports pause and resume through an event route, with a default timeout to watch out for. Google ADK has a tool-confirmation HITL flow, but no restart-durability statement was found. CrewAI AMP's docs do not mention HITL. Letta's approval flow is not documented on the page read.

### Cited Findings
- Mastra: calling `suspend()` pauses at a step and saves state. `resume()` restarts from that step with `resumeData` matching `resumeSchema`. Snapshots "persist across deployments and application restarts." A suspended run can be recovered with `workflow.getWorkflowRunById()` and resumed (fetched) — [Suspend and resume](https://mastra.ai/docs/workflows/suspend-and-resume). Maximum wait duration: not stated on the page.
- Pydantic AI: durable execution is for cases where "a workflow waits hours or days for a person or another system." A restarted run "replays the completed ones from the journal and retries the one in flight." One durable engine per agent; attaching a second raises a `UserError` (fetched) — [Durable execution overview](https://pydantic.dev/docs/ai/integrations/durable_execution/overview/). Per-engine HITL details are on each engine's page, not fetched.
- LlamaAgents: human-in-the-loop workflows pause, tell the caller what input is needed, and continue when a response arrives. `POST /events/{handler_id}` sends an event into a running workflow (snippet) — [HITL docs](https://developers.llamaindex.ai/python/llamaagents/workflows/human_in_the_loop/). Default store is SQLite. Third-party 2026 guide: `Workflow(timeout=...)` defaults to 45 seconds in llama-index-workflows 2.26.0, so long waits need an explicit timeout (third-party, unverified).
- Google ADK: "A tool confirmation flow (HITL) that can guard tool execution with explicit confirmation and custom input." HITL also listed for the Workflow Runtime and Task API (fetched) — [adk-python README](https://raw.githubusercontent.com/google/adk-python/main/README.md). Restart durability: not stated.
- CrewAI AMP: HITL is not mentioned on the AMP docs page read (fetched).
- Letta: approval flows are not described. The page only lists a "Permissions" page under Configuration (fetched).
- OpenAI Agent Builder: no approval or interrupt mechanism described on the guide page (fetched). Agents SDK HITL: not checked.
- Haystack: not checked.
- LangGraph interrupts and LangSmith Agent Server durability: features were said to be verified already; not re-checked here.

### Inferences
- The durable-execution pattern (Pydantic AI with Temporal or DBOS) is the most mature restart-safe story in this set, but it is a library pattern. It has no approval UI or role model built in.
- Mastra's suspend/resume is persistence-backed, so a multi-day wait depends on the storage provider the user configures.

### Gaps
- Maximum wait duration for Mastra suspend and LlamaAgents events: not stated.
- Letta approvals and Haystack HITL: not found.
- CrewAI AMP HITL: not found on the primary page.

## Team features (multi-tenancy, RBAC, workspaces)

### Takeaway
CrewAI AMP has RBAC over automations, tools, and connections, plus org-level policy controls. Haystack Enterprise lists RBAC, audit logs, and SSO. Letta has collaborator and permission pages, but no detail was readable. Most frameworks have no team model at all.

### Cited Findings
- CrewAI AMP: Role-Based Access Control to "Control who can view, edit, and run each automation, tool, and connection." Agent Control Plane covers fleet health, LLM consumption, and org-wide policies such as cost limits and PII redaction. Secrets Manager pulls from external cloud secret stores (fetched) — [AMP docs](https://docs-platform.crewai.com/platform/en/introduction). Specific roles and team structures are not described.
- Haystack Enterprise Platform: role-based access control, audit logs and traces, guardrails and policy enforcement, SSO (snippet, vendor page) — [deepset platform](https://deepset.ai/products-and-services/deepset-ai-platform).
- Letta: navigation lists "Adding collaborators" and "Configuring permissions" under "Enterprise & Team." No detail was readable (fetched) — [Letta docs](https://docs.letta.com/).
- Pydantic AI, OpenAI Agents SDK, LlamaIndex, Google ADK, LangGraph: no multi-tenancy or RBAC was found in the sources read. Not found.
- Mastra: no team or RBAC source was read beyond the migration note on separate Studio and Server products. Not found.

### Inferences
- The one vendor with an explicit role model over who runs and edits workflows is CrewAI AMP. Its roles are not defined in the docs read, so whether they decide who answers a gate is unknown.

### Gaps
- Whether any competitor's roles decide who answers a human approval gate: not found.
- Multi-project tenancy, as Loom defines it, in any competitor: not found.

## Evaluation and feedback (built-in evals, tracing, feedback that changes later runs)

### Takeaway
Tracing and basic evals are common. Feedback that changes later runs is not documented by any competitor in this set. Google ADK and CrewAI AMP have the clearest eval or trace features in the docs read.

### Cited Findings
- Google ADK: `adk eval` runs an evalset against a config; a built-in dev UI supports testing, evaluating, and debugging (fetched) — [adk-python README](https://raw.githubusercontent.com/google/adk-python/main/README.md)
- CrewAI AMP: traces show LLM calls, tool use, and token usage; PII trace redaction. No evals mentioned on the page read (fetched) — [AMP docs](https://docs-platform.crewai.com/platform/en/introduction)
- Haystack Enterprise: audit logs and traces (snippet) — [deepset platform](https://deepset.ai/products-and-services/deepset-ai-platform)
- Mastra: the platform has a "new observability system" per the migration guide (snippet) — [Mastra Cloud migration](https://mastra.ai/guides/migrations/mastra-cloud). Detail not read.
- Letta: "memory" and learning are described, but no feedback mechanism changing later runs was found (fetched) — [Letta docs](https://docs.letta.com/).
- OpenAI: Evals platform reportedly shuts down Nov 30, 2026 (third-party competitor page, unverified).
- Pydantic AI, LlamaIndex, OpenAI Agents SDK, LangSmith: not checked in detail for eval or feedback loops here.

### Inferences
- No competitor in this set documents reviewer feedback that is folded back into later runs. That is the most Loom-specific claim in this set, though it rests on absence of evidence within the pages read.

### Gaps
- Human reviewer feedback changing later runs: not found for any competitor.

## Replay and time travel (rewind or fork from a checkpoint)

### Takeaway
Pydantic AI is the only product here with an explicit fork statement. Mastra resumes suspended runs from a snapshot. No competitor documented rewind or replay of a completed run in the sources read.

### Cited Findings
- Pydantic AI: "Saving a run, resuming it later and forking it from an earlier step need no engine" (fetched) — [Durable execution overview](https://pydantic.dev/docs/ai/integrations/durable_execution/overview/). The mechanism is `StepPersistence`; the persistence page was not fetched.
- Mastra: resume from a saved snapshot by run ID. No fork or rewind found (fetched) — [Suspend and resume](https://mastra.ai/docs/workflows/suspend-and-resume).
- Google ADK: no replay feature mentioned on the README (fetched).
- LangGraph / LangSmith checkpoint time travel: out of scope for this check, features already verified.
- OpenAI, CrewAI AMP, Letta, Haystack, LlamaIndex: not found.

### Inferences
- Fork-from-step appears in Pydantic AI's persistence layer, which means it is a library capability that you would still need to wrap in a platform for a team to use it.

### Gaps
- Replay of a completed run (not a resume) in any competitor other than LangGraph: not found.

## The single biggest difference from Loom

### Takeaway (inference)
Loom combines four things that no competitor in this set documents together: approval gates answered by team roles, reviewer feedback that changes later runs, replay and fork of runs, and a self-hosted Kubernetes platform with multi-project tenancy. The nearest partial matches are Pydantic AI with Temporal or DBOS (durable waits and fork, but no platform, roles, or feedback), CrewAI AMP (roles and traces, but self-hosting unclear and no HITL on the docs read), and LangSmith Agent Server (self-hosted Kubernetes, but behind an Enterprise license key).

### Cited supporting facts
- Pydantic AI durability and fork: [Durable execution overview](https://pydantic.dev/docs/ai/integrations/durable_execution/overview/)
- CrewAI AMP roles and traces: [AMP docs](https://docs-platform.crewai.com/platform/en/introduction)
- LangSmith self-hosted with license key: [Self-hosted overview](https://docs.langchain.com/langsmith/deploy-to-self-hosted-overview)

### Inferences
- The closest product to Loom's self-hosted, multi-team, durable shape is LangSmith Deployment, and the closest on durability alone is Pydantic AI with Temporal. Neither was checked for team-role-driven gates in this pass.
- OpenAI's visual builder is leaving the market, which weakens the hosted-only competitor set.

## Source quality notes
- The OpenAI deprecation date is from the primary OpenAI page (fetched after a redirect).
- Mastra Helm chart date (Aug 26, 2026) and LlamaIndex version numbers come from search snippets and third-party pages. Check before quoting.
- The LangSmith key and validation details come from a search snippet on LangChain docs. The underlying page was not fetched.
- The CrewAI AMP on-prem claims come from a blog and a partner post, not the AMP docs. The AMP docs page shows no self-hosting option.
