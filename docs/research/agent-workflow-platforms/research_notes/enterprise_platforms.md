# Enterprise and SaaS Agent Platforms (non-hyperscaler), state as of Nov 2026

Scope: competitors to Loom (self-hostable on Kubernetes, structured AI workflows, durable human approval gates, sandboxed agent/program steps, multi-project tenancy, role-based gate routing, feedback loop, run replay/forking). Hyperscalers excluded.

Method note: research was done with web search plus a limited number of page fetches (about 22 tool calls). Many official pages returned 403/404 or were only available as search snippets. Those are marked "snippet" or "not verified". Where a fact rests on a third-party source, it is marked. Anything not found is listed as a gap, not guessed.

---

## Cross-cutting summary

- **Self-hosting is rare among the listed vendors.** The clearest on-prem option found is IBM watsonx Orchestrate. UiPath has an Automation Suite (self-hosted) track, but Maestro-specific self-hosting was not verified. Writer's Agent Builder v2 is Writer-hosted. Salesforce, ServiceNow, Workato, Zapier, Relevance AI and Atlassian are SaaS-only as far as found.
- **Deterministic orchestration plus LLM routing** exists in several products. Salesforce Agent Script (explicit deterministic control), UiPath Maestro (BPMN plus agents), and IBM/ServiceNow (partly) are the examples. ServiceNow's public docs describe LLM-driven routing; no deterministic routing mode was found.
- **Human-in-the-loop** is most mature in UiPath (Action Center tasks, BPMN human nodes, agent escalations) and Workato (consent prompts, manager approvals). Zapier's approval step is prompt-driven or a Human-in-the-Loop step with reviewer = configuring user on the cheapest plans. Long waits (days) are not documented for any product found.
- **Feedback that improves later runs** is not documented as a built-in loop by any product found. Salesforce has testing and an "optimization" tool (snippet only). Glean has evaluation-style lifecycle claims (marketing). This is a genuine differentiator for Loom if it holds.
- **Replay and forking** of runs: not found in any product.

---

## Per-product notes

### 1. Salesforce Agentforce (Agentforce Builder, Agent Script)

**Takeaway:** Agent Script is now open source as a language (grammar, compiler, LSP), but the runtime is Salesforce-managed and proprietary. Agents are tied to the Salesforce platform.

- Agent Script was launched in Winter '26 (Oct 2025) with a Script view in Agentforce Builder or an IDE. Source: https://developer.salesforce.com/blogs/2025/10/build-and-optimize-agents-with-new-agentforce-360-features (fetch was 403 at review time, so this rests on the search snippet, which describes the launch).
- Agent Script was open-sourced at TDX 2026 (April 15–16, 2026). Repo: https://github.com/salesforce/agentscript (cited via Salesforce blog https://www.salesforce.com/blog/?p=140754 and a third-party summary https://agentmarketcap.ai/blog/2026/04/17/salesforce-agent-script-dsl-open-source-agent-fabric-tdx). The compiler, linter, language server and VS Code extension are reported as open; the runtime is not open source, and the source says Agent Script "compiles to an executable specification that runs on a Salesforce-managed runtime" (one source; secondary).
- Recipes: https://github.com/trailheadapps/agent-script-recipes (Apache-2.0, per snippet).
- Builder status conflicts across sources. Vantage Point says Builder reached GA in Spring '26 with Agent Script in beta (https://vantagepoint.io/blog/sf/spring-26-agentforce-out-of-box-agent-templates-service-teams). Salesforce Dictionary says the new Builder went GA in Summer '26 and the legacy Builder retired July 2026 (https://salesforcedictionary.com/news/salesforce-news-july-12-2026-agentforce-legacy-builder-retires). Third-party sources; the official release notes were not retrieved. Treat the GA date as **uncertain**.
- Deterministic control: Agent Script is described as a language for deterministic orchestration within agent instructions (DEV Community summary, https://dev.to/conor_61d358cde152bb5800a/agent-script-salesforces-open-language-for-deterministic-agent-orchestration-2h1o, third-party). An LLM still handles conversational turns.
- Self-hosted / on-prem: **not found**. Salesforce says Headless 360 exposes the platform via API, MCP and CLI (https://www.techwyse.com/news/industry-news/salesforce-headless-360-tdx-2026-announcement, news site), which is hosted access, not self-hosting.
- HITL, role-based gate routing, long waits, eval/testing centre, feedback loop: **not verified**. The fetch of the Salesforce dev blog returned 403. Gap.
- RBAC / audit / multi-tenancy: standard Salesforce org model is assumed but **not verified for agents** in this research. Gap.

**Biggest difference from Loom:** Agents live inside a single Salesforce org and runtime. The language is open, but the execution engine is not, and it is not self-hostable.

---

### 2. ServiceNow AI Agents and AI Agent Orchestrator

**Takeaway:** Agentic workflows where an orchestrator routes between agents. Routing is described as LLM-driven. Approvals and roles are thin in public docs.

- The orchestrator "is a coordinator entity that handles collaboration across multiple agents by routing requests from one agent to other agents." Agents "dynamically adjust the actions" as conditions change. Source: https://www.servicenow.com/docs/r/xanadu/intelligent-experiences/exploring-ai-agents.html (fetch succeeded; Xanadu release family).
- Human input: agents can "Take feedback from humans as needed"; the orchestrator can ask the user for missing information. A formal approval step is not described in that page. Same source.
- Audit: admins see logs "with individual AI agent names as a record of who approved the agentic action." Same source.
- Roles: workflows "execute tools as the logged-in user"; base system workflows are read-only and must be duplicated before editing. No role model described. Same source.
- Testing: done in AI Agent Studio; no structured evaluation or feedback metrics described. Same source.
- Dynamic Orchestrator selects relevant agents when many exist; base plan set at the agentic workflow level (search snippet from https://www.servicenow.com/docs/r/SRy58xeijUUqttfwLgfrHQ/vgbPPr6ivV08V80SW9zpGQ).
- 2026 naming: AI Agent Fabric (MCP and A2A), AI Control Tower, AI Agent Studio (search snippet from https://www.servicenow.com/uk/products/ai-agents.html). Names vary by page.
- Self-hosting: **not applicable**; SaaS only as far as found.

**Biggest difference from Loom:** Orchestration is an LLM routing layer inside a SaaS ITSM/workflow platform. Public docs show no deterministic gate or role-routed approval model comparable to Loom's.

---

### 3. IBM watsonx Orchestrate (Agent Builder)

**Takeaway:** The only listed vendor with an explicit on-prem deployment option. Public detail on Agent Builder and approvals is thin.

- Deployment: "a fully managed multi-cloud service on IBM Cloud, AWS or in your own on-premises environment." Source: https://www.ibm.com/products/watsonx-orchestrate/pricing (fetch succeeded). The page does not explicitly describe a self-managed software licence.
- Plan features listed on the pricing page include "Agent building/orchestration," "Security and access control" (from Essentials), "Evaluation/observability" (Trial), and "Control plane and control events." Approvals and RBAC are not named. Same source.
- 2026 direction: a SiliconANGLE piece dated May 5, 2026 says Orchestrate is "evolving into a multi-agent control plane" (https://siliconangle.com/?p=746669). Full article not read; treat as secondary.
- Agent Builder is described as low-code (IBM announcement, older than 2026; not dated precisely here).
- HITL approvals, role-based routing, long waits, evals: **not found in primary docs**. The IBM docs at https://www.ibm.com/docs/SSNFH6_5.3.x/svc-welcome/orchestrate.html exist in search results but were not fetched. Gap.
- Note: IBM's Bob platform also gained self-hosted deployment (CIO Dive, https://www.ciodive.com/news/ibm-adds-deployment-options-agentic-platform-bob/831678/). That is a different product and not relevant here.

**Biggest difference from Loom:** Self-hosting is an option, but the depth of the workflow engine (durable waits, gate routing, replay) is not documented publicly. Needs a docs pass before a firm comparison.

---

### 4. UiPath agentic automation (Maestro, Agent Builder, Action Center)

**Takeaway:** Most complete HITL story of the set. Maestro combines BPMN, agents and humans. Human tasks run through Action Center and persist until a person acts.

- Maestro is described as an agentic orchestration platform that manages collaboration among agents, people and robots, and is generally available (https://docs.uipath.com/maestro/automation-cloud/latest/release-notes/april, search snippet; the fetch returned 404, so the release-note page itself was not confirmed).
- Maestro Flow, a developer-first canvas for coding agents, was launched August 2026 (Nasdaq press release, https://www.nasdaq.com/press-release/uipath-introduces-uipath-maestro-flow-delivering-developer-first-orchestration-coding, dated Aug 19, 2026 per search snippet).
- Maestro Case (case management for long-running exception work) announced; April 2026 roadmap event (https://www.uipath.com/newsroom/uipath-introduces-maestro-case-for-dynamic-business-processes; announcement date not confirmed).
- HITL: a human step "suspends an automation and presents a task to a human reviewer in Action Center." Works across Maestro BPMN, Case Management, Flow and Agents (https://docs.uipath.com/maestro-automate/automation-cloud/latest/user-guide/human-nodes.md, search snippet). Maestro nodes: Quick Form and Action App. Agent escalations use Action apps; the agent decides when to escalate based on instructions (https://docs.uipath.com/agents/automation-cloud/latest/user-guide/agent-escalations-and-agent-memory, search snippet).
- Status conflict: the Sept 2026 Action Center release notes list the coding-agent HITL skill as GA, but the coding-agents HITL guide still says "Preview" (https://docs.uipath.com/coding-agents/standalone/latest/user-guide/human-in-the-loop). Treat as **preview or GA, unclear**.
- Notifications to Slack/Teams/Outlook via "Actionable Notifications": **only a LinkedIn post** found; not verified.
- Self-hosting: UiPath Automation Suite is the self-hosted offering (e.g., https://docs.uipath.com/action-center/automation-suite/2.2510/user-guide/quick-start-guide-for-app-actions-and-agents, version 2.2510). Whether Maestro and Agent escalations are supported on Automation Suite was **not verified**.
- RBAC/audit/tenancy: not verified in this research. Gap.
- Analyst caution (third-party): enterprises still prefer AI steps inside deterministic engines for governance (Diginomica/search snippet).

**Biggest difference from Loom:** UiPath pairs agents with a BPMN engine and a human task inbox, which matches Loom's gate model closely. Its roots are RPA and it is primarily SaaS (Automation Cloud). Key question for Loom: whether Maestro's human tasks route by role/group and survive long waits on self-hosted Automation Suite. Not verified.

---

### 5. Zapier Agents

**Takeaway:** Approval is a prompt instruction or a Human in the Loop step after the agent. Lightweight, not a durable run engine. SaaS only.

- Approval via prompt: add an instruction such as "ask for my confirmation through [messaging app] before continuing." The agent needs a messaging app from Zapier's directory as an action. Source: https://help.zapier.com/hc/en-us/articles/41776074420493 (fetched; updated Oct 1, 2026).
- Human in the Loop step: placed after an agent step in a Zap; sends email or Slack approval before the agent proceeds. Same source.
- Reviewer: the configuring user is the only reviewer described. Other reviewers and plan requirements were **not stated** on the official page. A third-party tutorial (https://www.usecarly.com/blog/human-in-the-loop-automation-tools/, not verified) claims Pro plans can only send to yourself and Team/Enterprise are needed for teammates. Unverified.
- Reviewers need a Zapier account and only one user can complete a review (Zapier help-center search snippet, https://ob-zapier.helpjuice.com/review-a-zapier-data-collection-or-approval-request, older).
- Agents are being migrated to "AI by Zapier" (same official page).
- Governance, RBAC, self-hosting, evals: **not found**. Gap.

**Biggest difference from Loom:** Approvals are a step in a Zap, not a durable gate with role routing. No self-hosting.

---

### 6. Workato (Agent Studio, Genies, AIRO)

**Takeaway:** Visual, no-code agent builder inside an integration platform. Consent and manager approvals exist. Feedback and replay not described.

- Agent Studio is "a no-code platform for building, testing, and deploying AI Agents." Agents are called Genies, built with drag-and-drop. Source: https://www.workato.com/product-hub/changelog/workato-agent-studio/ (fetched; the article is dated Jun 2025).
- Consent: "Genies get user consent before performing privileged actions." Managers can approve actions under business processes. Same source.
- Governance: "role-based access, audit trails," SOC2, PCI, ISO (same source).
- 2026 updates (search snippets, vendor-sourced): Headless API and Agent Guardrails (https://www.helpnetsecurity.com/2026/07/10/workato-headless-api-agent-guardrails/, third-party news reporting the vendor announcement); Genie Conversations Dev API with workspace-admin permissioning and per-workspace rate limiting; Workato AIRO GA worldwide July 2026 (https://www.workato.com/product-hub/product-scoop-july-2026/).
- Guardrails: PII is protected before it reaches the model (vendor claim, search snippet).
- Deterministic vs LLM routing: **not documented in fetched page**. Gap.
- Testing/evals and feedback loops: testing is "part of platform purpose"; no methods described. Gap.
- Self-hosting: **not found**; SaaS.

**Biggest difference from Loom:** Built on an iPaaS with connectors; approvals are consent/manager-driven rather than role-routed durable gates. No self-hosting found.

---

### 7. Writer AI Studio / Agent Builder

**Takeaway:** Writer is retiring its no-code AI Studio agents (sunset Sept 30, 2026) and moving users to Agent Builder v2, which is full-code and Writer-hosted.

- Sunset: "WRITER no-code agents will be discontinued on September 30th, 2026," recommending WRITER Agent. Source: Writer support page, last updated Aug 25, 2026 (https://support.writer.com/articles/1780250349-creating-custom-agents-in-ai-studio) — **search snippet, not fetched**.
- Agent Builder v2 is "full-code AI agent deployment from your IDE," in open beta; features "subject to change." Source: https://dev.writer.com/agent-builder/overview.md (fetched).
- Code only: LangChain, LangGraph, CrewAI, LlamaIndex in Python and/or TypeScript. No visual builder in v2. Same source.
- Hosting: Writer-hosted Docker containers; bring-your-own-cloud on the roadmap. Same source.
- Environments: dev and prod per agent. Deploy via GitHub sync, tarball upload, or MCP with Cursor, Claude Code, Codex. CI/CD not supported yet. Same source.
- HITL approvals: **not described**. The closest control is that auto-pulled GitHub commits are not promoted to production automatically. Same source.
- RBAC: access restricted to you, specific teams, or all teams via Control Center. Same source.
- Evals and feedback: **not mentioned**. Observability only (logs, usage, events). Same source.
- Open source status of Agent Builder: **not stated** on the v2 page. (The support page snippet calls the older Agent Builder "open-source," which conflicts with the v2 page's silence; flag as unresolved.)

**Biggest difference from Loom:** Writer is a managed deployment of developer-written agents with observability, not a workflow engine with gates. No HITL or feedback loop found.

---

### 8. Relevance AI

**Takeaway:** SaaS agent-building platform. Enterprise tier lists RBAC, SSO, audit logs and agent evaluations. No self-hosting found.

- Enterprise plan is the only public plan listed ("talk to sales"). RBAC, SSO and audit logs included. "Agent evaluations" and A/B testing with analytics included. Source: https://www.relevanceai.com/pricing (fetched). Details on roles and evals not given.
- SOC 2 Type II claimed; "Your Project Information is confidential, even from Relevance AI." Same source.
- Data region choice US, EU/UK or Australia at signup (third-party, search snippet).
- Self-hosting or VPC: **not mentioned on pricing page**; third-party sources say SaaS only (e.g., https://www.beri.net/tools/relevance-ai, aggregator). Treat as **not found in primary docs**.
- HITL approvals: an "Approvals" nav link exists but its content was not found. Gap.
- Pricing conflict: one third-party source lists Pro at $19/mo; the primary page shows Enterprise-only. Use the primary page.

**Biggest difference from Loom:** Hosted-only, with evals as a built-in feature. Human approvals are unclear.

---

### 9. Lindy

**Takeaway:** SaaS agent builder with a documented human-in-the-loop flow. Primary documentation is thin in search.

- Human-in-the-loop: when an edge case is flagged, the reviewer sees the context, the AI's output and the reason it was flagged, then can approve, edit, reject or take over. Source: https://www.lindy.ai/blog/human-in-the-loop-automation (Lindy's own marketing blog, not independent).
- Docs page on testing workflows with human approval steps: https://docs.lindy.ai/testing/human-in-the-loop.md (exists; content not retrieved).
- Third-party review: approval setup needs checking in practice (https://dupple.com/reviews/lindy, Jul 2026, not verified).
- Self-hosting, RBAC, audit, evals: **not found**. Gap.

**Biggest difference from Loom:** Consumer-leaning SaaS agents; approval is per-agent, not role-routed durable gates. Needs primary docs read.

---

### 10. Glean Agents

**Takeaway:** Enterprise search-anchored agent platform. 2026 added a code-first builder and governance claims. Mostly vendor material.

- Oct 2026 headless builder: build, test and publish agents as code from Claude Code, Cursor and Codex. Workflow-mode agents still built in the visual builder. Permissioned access across 275+ enterprise sources; audit trail; Git sync. Source: Unite.ai (https://www.unite.ai/?p=491722, secondary; date per that article, not verified against Glean's post).
- Glean release notes Aug 2026 (https://docs.glean.com/release-notes/releases/2026-08-31-august-release): checkpoints of draft agents and editable skills. Snippet only, not fetched.
- Agent Development Lifecycle (May 2026) (https://www.glean.com/press/glean-introduces-the-enterprise-agent-development-lifecycle-codifying-how-enterprises-build-govern-and-measure-ai-agents). Vendor press release; "measure" claims not verified.
- Gartner Market Shaper in 2026 No-Code Agent Builders (vendor-announced, June 2026).
- HITL approvals, role-routed gates, durable waits, self-hosting: **not found**. Gap.

**Biggest difference from Loom:** Built around enterprise search and knowledge access, not around workflow gates. Self-hosting not found.

---

### 11. Atlassian Rovo (Rovo Studio, agents in Jira)

**Takeaway:** Agents embedded in Jira and Confluence; Rovo Studio is GA as of Team '26 (May 2026). Governance is thin; licensing is per credit.

- Rovo Studio GA: build agents, no-code automations and Forge apps from natural language. Agents in Jira GA; assignable and @mentionable. Source: search snippets from Atlassian community and third-party summaries (e.g., https://www.nasdaq.com/press-release/atlassian-opens-its-teamwork-graph-power-agentic-work-across-enterprise-2026-05-06, dated May 6, 2026, press release).
- Governance: admins can set AI access separately from agent-building rights. Studio agents run on Rovo credits (third-party summary https://smbtech.au/news/atlassian-expands-rovo-with-studio-workspace-autonomous-max-mode-and-enterprise-governance-controls/).
- Data residency: agents and conversation data respect residency; other Studio data does not, per a community post (not verified).
- Max mode: early access (Pulse, May 11, 2026).
- MCP support for Studio agents.
- HITL approvals as workflow steps: **not found**. A July 2026 automation rule builder routes bugs to agents (secondary).
- Self-hosting: **not applicable**; Atlassian Data Center is a separate product line and was not researched.

**Biggest difference from Loom:** Agents are a feature of the ticket system, not a workflow runtime. No durable gates or self-hosting found.

---

## Gaps and things to verify next

1. Salesforce: official Agentforce release notes for Builder GA date; HITL and approval routing in Agentforce; any self-hosted option (likely none). Primary dev blog returned 403.
2. ServiceNow: HITL approval configuration and roles in AI Agent Studio/Orchestrator (current release docs, not Xanadu).
3. IBM watsonx Orchestrate: on-prem docs (https://www.ibm.com/docs/SSNFH6_5.3.x/svc-welcome/orchestrate.html) for approvals, RBAC, evals. Most promising self-hosted candidate; needs a deeper read.
4. UiPath: whether Maestro human tasks and agent escalations run on Automation Suite (self-hosted); RBAC and audit model; resolve GA vs Preview status for coding-agent HITL.
5. Workato: deterministic vs LLM routing; eval methods; 2026 changelog detail.
6. Relevance AI: approval steps ("Approvals" nav); evals detail.
7. Lindy, Glean, Rovo: primary docs on approvals and roles.
8. Zapier: plan limits for approvals (only third-party claims found).
9. Writer: confirm Agent Builder open-source status (conflicting signals).

## Notes on evidence quality

- Primary (vendor docs fetched): Writer Agent Builder v2, ServiceNow Xanadu docs, Workato changelog (Jun 2025), IBM pricing page, Relevance AI pricing, Zapier help article (updated Oct 1, 2026).
- Primary (search snippet only, not fetched): Salesforce release-note-related pages, UiPath docs, Writer support sunset notice, Glean release notes.
- Secondary or third-party: Agent Script open-source summary (agentmarketcap, DEV), Unite.ai on Glean, Vantage Point and Salesforce Dictionary on Builder GA, SiliconANGLE on IBM, helpnetsecurity on Workato, Pulse and SMB Tech on Rovo, Lindy's own blog.
- Marketing claims (not independently verified): Workato PII protection, Glean "measure" lifecycle, Relevance AI SOC 2 Type II, Lindy HITL flow, UiPath "industry's first agentic orchestration platform."
