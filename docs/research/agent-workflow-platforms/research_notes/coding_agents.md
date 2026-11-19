# Coding-Agent and Software-Factory Platforms (as of 2026-11-19)

Scope: competitors to Loom's software-factory workflow (feature to signed PR) and their general approach. Research budget was about 18 tool calls, so coverage is uneven. Products marked "not found" or "partial" need a second pass before the report relies on them. Sources are URLs as fetched; third-party aggregator pages are flagged.

Loom reference points used for comparison: self-hosted on Kubernetes; runs wait days at human gates and survive restarts; sandboxed steps in containers (Dagger); multi-project tenancy; team roles that decide who answers each gate; feedback loop from reviewer comments into later runs; run replay and forking.

---

## Factory (Droids)

### Takeaway
Factory is the strongest self-hosting competitor found. It offers a customer-VPC control plane (OpenCompute, reported by secondary press) and an airgapped Custom Deployment, but its official docs describe no approval-gate workflow, team RBAC or cross-task learning on the pages read.

### Cited Findings
- Airgapped Custom Deployments run the full Droid harness, local tools, missions, specification mode, hooks, MCP servers and plugins inside the customer network. Model traffic goes to customer-configured endpoints (BYOK). Factory-managed models, the Factory Router, session sharing, Slack integration and Factory-hosted analytics are unavailable in this mode. The page says to use "Factory Private" for infrastructure in your own VPC. — [Factory docs, airgapped deployment](https://docs.factory.com/enterprise/airgapped-deployment.md) (fetched via redirect from docs.factory.ai)
- The same page says Airgap Mode is "a cooperative reliability contract, not an enforcement mechanism"; network isolation is the customer's responsibility. — same source
- Org control in airgap is via managed settings (a system-managed settings.json or an in-network managed-settings endpoint). — same source
- Factory Private: Droids run in customer VPCs, on-prem or airgapped networks. — [AlphaSignal summary](https://alphasignal.ai/news/factory-private-brings-autonomous-coding-droids-inside-enterprise-networks) (secondary, undated)
- OpenCompute: a self-hosted control plane managing fleets of agent sandboxes inside the customer VPC, with Kubernetes, EC2, AWS Lambda microVMs and custom gRPC drivers as backends. — [AlphaSignal summary](https://alphasignal.ai/news/factory-s-opencompute-brings-droid-agent-fleets-to-your-own-infrastructure) (secondary, undated). Not confirmed against Factory's own docs.
- Factory's privacy docs say guarantees for self-hosted or BYOK endpoints come from those systems and the customer's agreements with them, not from Factory. — [Factory data flows](https://docs.factory.ai/enterprise/privacy-and-data-flows)
- Federal and defense pages say Droids work with self-hosted open-source models, government cloud endpoints, and any OpenAI-compatible API. — [Factory defense](https://factory.ai/industries/defense)

### Inferences
- Factory's self-hosting is real at the harness level. The docs do not show where the sandbox runs in the standard cloud product, and the airgap page explicitly leaves that open.
- Factory's airgap page lists no approval gates, playbooks or feedback loop. Those may exist elsewhere, but none were found.

### Gaps
- Structure and approval gates: not found in the docs read. Missions and specification mode exist (per the airgap page), but their gate and wait semantics are not described.
- RBAC, teams and who reviews: not found.
- Whether sandboxes run in customer infrastructure in OpenCompute: unclear from secondary sources.
- Learning from review feedback: not found.
- Dates for OpenCompute and Factory Private: not found.

---

## Devin (Cognition)

### Takeaway
Devin offers the clearest "dedicated VPC" story: sandboxes (devboxes) can run in a single-tenant VPC that Cognition operates. The "brain" (orchestration and model calls) always stays in Cognition's cloud, which is a material limit for a self-hosted claim.

### Cited Findings
- Three deployment tiers: Enterprise Cloud (multi-tenant Cognition cloud); Customer Dedicated Deployment (single-tenant VPC hosted by Cognition, connected by AWS PrivateLink or IPSec); Enterprise Assured (adds customer-managed keys; contact an account director). — [Devin docs, deployment overview](https://docs.devin.ai/enterprise/deployment/overview.md)
- "Brain" is always in Cognition's cloud, described as stateless. Devbox (sandbox with shell, browser and editor) runs in the customer-dedicated VPC under the dedicated tiers. — same source
- Third-party third-party-noted limit: third-party LLM API keys are not supported; GCP support requires sales. — same source
- Devin 3.0 (2026) reportedly adds dynamic re-planning, desktop QA via computer use and Devin Desktop; Enterprise listed with VPC deployment and SSO. — [Fast.io guide](https://www.fast.io/resources/devin-enterprise-guide.md) (third-party; no official 2026 release note found)
- Funding figures conflict across sources: a $26B valuation round in May 2026, a September 2026 Series E above $2B, and a $48B headline. Not reconciled; do not use. — [Forkast](https://forkast.news/cognition-ai-hit-48b-the-real-story-is-whos-already-deploying/), [Contrary Research](https://research.contrary.com/report/cognition)

### Inferences
- Devin's VPC option hosts the execution plane in a customer-dedicated environment managed by Cognition, not a customer-operated Kubernetes install. This is different from a Loom-style self-hosted control plane.

### Gaps
- Approval gates, plan-before-code steps, wait durations: not found in the pages read.
- Playbooks / knowledge / learning from feedback: not found in the pages read (Devin is known to have a "Knowledge" feature, but this was not verified in 2026 docs).
- RBAC and team roles: not found in the pages read (SSO is listed).

---

## GitHub Copilot coding agent and Agent HQ

### Takeaway
GitHub's agent is the most integrated with the PR flow but is GitHub-hosted, and its cloud sandbox cannot be self-hosted. Self-hosted runners exist only for the Actions-based variant. Agent HQ is a multi-vendor control layer (Claude, Codex, Copilot) with admin policy, not a self-hostable factory.

### Cited Findings
- Cloud agent has two environments: a cloud sandbox (multi-repo within one org, honours firewall allowlists, no self-hosted runners), and a GitHub Actions-based environment (single repo, custom compute, self-hosted runners, 59-minute max session). — [GitHub docs, cloud agent](https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent)
- Triggers include the Copilot panel, issues, PRs, scheduled automations, repository events, GitHub Agentic Workflows (Markdown-defined, run as Actions), and Teams and Slack delegation. — same source
- Review: the agent works on a branch; humans can review and request changes before a PR is created. Copilot code review and "Watch and fix" (Agent Merge) handle failed workflows and merge conflicts. — same source
- Controls: org and enterprise policy; repo-level disable; rulesets or branch protection can block PR creation unless Copilot is granted a bypass; SSO required for viewing org sessions; content exclusions; works only with GitHub-hosted repos. — same source
- Instructions and knowledge: custom instructions, custom agents, agent skills, Copilot Spaces; the page does not name copilot-instructions.md or AGENTS.md. — same source
- The new "Copilot in the cloud" experience was stated as available to paid plans on Oct 28, 2026. — same source
- Agent HQ (announced Oct 2025 at GitHub Universe) provides a mission-control interface, admin control over permitted agents and models, and audit logging. Claude and OpenAI Codex were added in early 2026; a February 2026 report describes running multiple agents on one task and comparing results. — [The New Stack](https://thenewstack.io/github-embraces-the-coding-agent-competition-with-agent-hq/), [Help Net Security, Feb 2026](https://helpnetsecurity.com/2026/02/05/github-enables-coding-agents/), [GitHub Universe announcement](https://github.blog/news-insights/company-news/welcome-home-agents/)
- Anthropic's Claude Code action (see below) is one of the agents Agent HQ can host; the exact 2026 date of that addition was not confirmed.

### Inferences
- GitHub's agent runs inside GitHub's trust boundary and cannot be moved into a customer VPC. For a self-hosting buyer, the Actions-based variant with self-hosted runners is the only partial path.
- Copilot has no fixed plan-approve-code workflow in the pages read. Human gates are the PR review and the "before PR is created" review.

### Gaps
- Learning from review feedback across tasks: not found.
- Agent HQ official changelog for 2026: not found (news sources only).
- Plan-approval gate: not found.

---

## OpenHands (open source and cloud)

### Takeaway
OpenHands is the main open-source option. The core is reported as MIT-licensed. Its self-hosted enterprise cloud (Helm chart, Kubernetes, customer VPC) is described as source-available, so the licence picture needs checking against the repo before anyone relies on it.

### Cited Findings
- OpenHands Cloud can be deployed in a customer's isolated VPC for security-sensitive enterprises; the Helm chart is described as source-available, and the blog mentions a 30-day free trial. — [OpenHands blog, Cloud Self-hosted](https://www.openhands.dev/blog/openhands-cloud-self-hosted-secure-convenient-deployment-of-ai-software-development-agents)
- Core project reported as MIT-licensed. — [AI Agent Index](https://theaiagentindex.com/agents/openhands) (aggregator), [Open Source Alternatives](https://www.opensourcealternatives.to/item/openhands) (aggregator)
- A review site classifies the licence as "Other" and says the README mentions commercial "OpenHands Cloud" and "Enterprise" offerings. Conflicts with the MIT claim. — [aitoolsatlas](https://aitoolsatlas.ai/tools/openhands/pricing) and related pages; not verified against the repo LICENSE.
- Enterprise tier listed with self-hosting in your VPC via Kubernetes, RBAC, SSO and support. — [aiagentrank.io pricing](https://aiagentrank.io/agent/openhands/pricing) (aggregator; prices conflict across sources, so none are cited here)

### Inferences
- OpenHands is the closest open-source analogue to a Kubernetes-hosted agent platform, but its workflow model is a free-form agent session with an enterprise web app layered on top. Plan gates and feedback loops were not verified.

### Gaps
- LICENSE file and the enterprise licence terms: not checked directly in the repo. Treat "MIT" as unconfirmed.
- Structure (fixed workflow vs free-form), approval gates and wait behaviour: not found.
- Sandboxing details (runtime container per session): not verified.
- Pricing: sources conflict; check openhands.dev/pricing.

---

## Dagger (container-use, LLM type) and Loom's runtime

### Takeaway
Dagger has two agent-related pieces. Container Use is an open-source MCP server that gives each agent session its own container and git branch. Dagger's native LLM type lets pipelines call a model and expose Dagger functions as tools, scoped to a container. Dagger is the layer Loom already builds on, so these are closer to infrastructure than to competitors.

### Cited Findings
- Container Use is Dagger's open-source MCP server for coding agents, each agent in its own isolated container; described as "early development." It works as an MCP server with Claude Code, Cursor and other MCP-compatible agents. — [Container Use README (jsDelivr mirror)](https://cdn.jsdelivr.net/gh/dagger/container-use@main/README.md), [InfoQ, Aug 2025](https://www.infoq.com/news/2025/08/container-use)
- Dagger's LLM primitive: functions added to the environment become tools for the model; the model is scoped to commands inside a Container; activity runs on the Dagger Runtime. A 2026 Dagger post describes this. — [Dagger blog, LLM](https://dagger.io/blog/llm/)
- Dagger's agent quickstart lists provider keys for OpenAI, Anthropic and Gemini. — [Dagger docs, agent quickstart](https://docs.dagger.io/ai-agents/quickstart)
- A May 2026 third-party article says each session gets its own container, avoiding file conflicts across parallel agents. — [Codex CLI with Dagger (third-party)](https://codex.danielvaughan.com/2026/05/27/codex-cli-dagger-container-use-programmable-pipelines-llm-agent-ci-cd/)

### Inferences
- Dagger's LLM type gives a step-level agent primitive, not a workflow engine. Approval gates, waiting for days, and tenancy are not part of it, so Loom's gate and wait layer is additive over Dagger, not duplicated.
- Container Use's per-session isolation is the same sandbox idea Loom uses per step.

### Gaps
- Container Use's current maturity and stability in 2026: "early development" per its README; no newer status found.
- Whether Dagger's LLM type has any persistence, approval or resume feature: not found.

---

## Claude Code (GitHub Actions, Agent SDK, hosted or managed options)

### Takeaway
Claude Code's GitHub integration runs in the customer's own GitHub Actions runner (the customer's compute, plus GitHub-hosted runners by default). It is a trigger-and-run model, not a gated workflow. Its review workflow posts findings back to the PR. The Agent SDK is the building block for custom automation. Managed agents and cloud sessions were noted but not researched.

### Cited Findings
- Claude Code GitHub Actions runs inside a repo's workflows; interactive mode responds to @claude mentions, automation mode runs on any GitHub event including cron schedules. Results go to a comment (interactive) or the workflow log (automation). — [Claude Code docs, GitHub Actions](https://code.claude.com/docs/en/github-actions)
- The action runs on GitHub-hosted runners by default, consuming Actions minutes; API tokens are billed per use, or OAuth-subscription tokens are used. — same source
- Auth via ANTHROPIC_API_KEY, CLAUDE_CODE_OAUTH_TOKEN, or workload identity federation (OIDC) to a Console service account; Bedrock, Vertex (Agent Platform) and Foundry routes are supported. — same source
- Write access is required for the triggering user; bots must be allowlisted; scheduled workflows run only from the default branch and are disabled after 60 days of inactivity in public repos. — same source
- Code Review: the review workflow posts inline comments; the official Claude GitHub App is shared across features. — same source
- Claude Agent SDK is the basis for the GitHub Action and for custom automation outside GitHub Actions. — same source (linked overview)
- Claude Code GitHub Action has a GitHub Enterprise Server page, and a Claude Code in the cloud page (cloud sessions on Anthropic infrastructure); neither was read in full. — links in same source

### Inferences
- Claude Code in GitHub Actions has no built-in plan-approval gate, no team RBAC beyond GitHub's write-access check, and no cross-task learning from feedback in the page read. CLAUDE.md is the repo-level instruction mechanism. Those are the gaps where Loom's gates and team roles differ.
- The customer's runner is the sandbox here, so the customer's own VPC or self-hosted runners would hold the execution.

### Gaps
- Managed Agents API (server-hosted agents with managed sandbox) and cloud sessions: not researched in this pass. The claude-code-guide agent or the Claude API docs are the right source.
- Agent SDK specifics (hooks, sessions, sandboxing): only linked, not read.
- Self-hosted runner usage details: not read.

---

## OpenAI Codex cloud

### Takeaway
Codex cloud runs tasks in per-task workspaces with per-environment network controls, and it can open a PR. It has no self-hosting option described. The docs read do not show the sandbox implementation or the team-admin details.

### Cited Findings
- Each task has its own workspace and keeps running when the user's computer sleeps. Environments are set up per repo with an install script and a start skill; environments can be published and reused. — [Codex cloud docs](https://learn.chatgpt.com/docs/cloud) (redirect from developers.openai.com/codex/cloud)
- Internet access is set per environment (full public access, package-manager domains, or extra allowed domains); HTTP secrets and env vars are configured separately. — same source
- Results are reviewed by the user, who can request changes, then commit or open a PR. — same source
- Enterprise workspaces restrict users to published environments; environments have access settings and OIDC connections. — same source
- No self-hosting option mentioned. — same source

### Inferences
- Codex cloud is a free-form task model with environment setup, not a gated workflow. Team control is per environment, not a per-gate role model.

### Gaps
- Where tasks execute (container or VM): not stated on the page read.
- Admin docs: linked, not read.
- Dates and version: none on the page.

---

## Cursor (background / cloud agents)

### Takeaway
Cursor's cloud agents run in Cursor-managed VMs, with a "Self-Hosted Machines" option described only briefly. Triggers are broad (Slack, Linear, GitHub comments, API). Team controls cover secrets, outbound domain rules, and private networks.

### Cited Findings
- Cloud agents run in isolated Cursor-managed cloud VMs with cloned repos, dependencies, secrets and network access. — [Cursor docs, background agent](https://cursor.com/docs/background-agent)
- Self-hosted option: "run tool execution on hardware you manage" via Self-Hosted Machines; no detail given. — same source
- Triggers: web, desktop, iOS, Slack (@cursor), Linear, GitHub and Bitbucket PR comments, API. — same source
- PRs: agents push to a separate branch and produce merge-ready PRs with screenshots, videos and logs; multi-repo PRs supported. — same source
- Admins restrict outbound domains and connect private networks (for example Tailscale); team-scoped secrets; team MCP configuration; enterprise-managed hooks on Enterprise plans. — same source
- Viewing is read-only unless an admin enables team follow-ups; users set a spend limit. — same source

### Inferences
- Cursor's self-hosting story is partial: the control plane and default VM are Cursor's, with optional self-managed execution hardware.

### Gaps
- Approval gates and plan step: not found.
- Learning from review feedback: not found.
- Self-Hosted Machines architecture: not detailed in the page read.

---

## Google Jules

### Takeaway
Jules is an async, GitHub-based coding agent from Google. In 2026 it gained proactive and scheduled tasks, a CLI, and a CI fixer, per secondary reports. There is one unverified report that Jules will be wound down by Dec 31, 2026, and that conflicts with the rest. Verify before use.

### Cited Findings
- Scheduled tasks can be edited, paused and resumed (Jan 26, 2026 release note). — [Jules release notes](https://releasebot.io/updates/google/jules) (aggregator of Google notes)
- Jules was made more proactive, surfacing tasks and responding to events without explicit invocation (Jan 2026). — [Tessl](https://tessl.io/blog/google-wants-to-make-jules-a-more-proactive-coding-colleague/) (secondary)
- A new CLI and environment configuration, and a CI fixer in project settings, were reported around March 2026. — [aiweekly](https://aiweekly.co/alerts/google-jules-v2-targets-claude-code-with-goal-driven-coding-agent) and video summary (secondary)
- Pricing reported: free 15 tasks per day, Pro $19.99 per month (100 tasks), Ultra $124.99 per month (300 tasks), with GA at Google I/O 2026. Source is a single aggregator; verify. — [Chaindesk summary](https://www.chaindesk.ai/tools/youtube-summarizer/google-jules-3-0-update-fully-free-async-ai-coder-is-insanely-good-jules-api-tools-cli-and-more-o2ohTTcOOXo) (unverified)
- Conflict: one aggregator item says Google announced the wind-down of Jules by Dec 31, 2026, with learnings going to Antigravity. No other source found supports it. — [aggregator item referenced in search, not fetched]

### Inferences
- Jules is a hosted, free-form async agent. No self-hosting or gate model was found.

### Gaps
- Official Google changelog for 2026: not fetched.
- Wind-down claim: unverified.
- Sandbox location, RBAC, feedback learning: not found.

---

## Augment Code

### Takeaway
Augment has shifted to agents for teams (per a secondary review, inline completions were dropped in March 2026 and individual plans were retired). Its main claim is context handling. Details on deployment and governance were not found.

### Cited Findings
- Augment's coding agent and Auggie CLI exist; the pricing and team plan details are from a secondary review. — [Fast.io review 2026](https://fast.io/resources/augment-ai-review-2026/) (third-party; pricing figures unverified)
- Claims of a 70% win rate over GitHub Copilot and a record SWE-bench score in an earlier launch. — [VentureBeat](https://venturebeat.com/ai/augment-code-debuts-ai-agent-with-70-win-rate-over-github-copilot-and-record-breaking-swe-bench-score) (vendor-reported, older; not checked)

### Gaps
- Self-hosting, VPC or on-prem: not found.
- Workflow model, gates, team RBAC and learning: not found.
- Pricing: sources conflict or are third-party.

---

## Sourcegraph Amp

Not researched in this pass. No source was gathered. Required follow-up: Amp docs and changelog for licence, deployment, and team features.

---

## Tembo, Sweep, Charlie Labs (smaller entrants)

### Takeaway
Tembo positions itself as an orchestration layer over Claude Code, Cursor Agent and Codex, rather than as its own agent. Sweep is a GitHub-issue-to-PR agent. Charlie Labs has almost no verifiable detail.

### Cited Findings
- Tembo: an orchestration layer that works with Claude Code, Cursor Agent, Codex and others. — [Tembo blog](https://www.tembo.io/blog/ai-coding-agents-revolutionizing-development) (vendor-authored; treat as marketing)
- Tembo pricing listed as Free, Pro $60 per month, Max $200 per month, Enterprise custom. — same vendor-authored source; unverified
- Sweep: described by aggregators as an AI junior developer that turns GitHub issues into PRs. — [aiagentrank comparison](https://aiagentrank.io/compare/augment-code-vs-sweep) (aggregator)
- Charlie Labs: described in a directory listing as an AI-driven autonomous engineering assistant for teams. No 2026 product detail, pricing or status found. — [Slashdot listing](https://slashdot.org/software/comparison/Augment-Code-vs-Charlie/) (directory; weak source)

### Gaps
- Sweep and Charlie Labs status, licence, deployment and governance: not verified against vendor sites.
- Tembo's self-hosting and governance: not found.

---

## Cross-cutting findings for Loom's positioning

### Cited Findings
- Self-hosting is rare among the products read. Factory (airgap and OpenCompute) and OpenHands (enterprise VPC) are the only ones with a self-hosted or customer-VPC option described in their own docs or blog. Devin's customer-dedicated VPC is operated by Cognition, and its brain stays in Cognition's cloud. — sources as above
- Human gates in the products read are mostly PR-review gates (GitHub Copilot, Cursor, Codex, Claude Code review). A plan-approval gate that holds a run for days was not found in any of the official docs read. — sources as above
- Team RBAC is most developed in GitHub (policy, rulesets, SSO) and Cursor (team secrets, follow-up permissions). — sources as above
- Learning from review feedback across tasks: not found in any product's docs read. Repo-level instruction files (CLAUDE.md, Copilot custom instructions, Factory's managed settings) are the closest, and they are static.
- Run replay and forking: not found in any product's docs read.

### Inferences
- The gap most supported by the evidence is durable, self-hosted, gated runs with role-based approvers and feedback that flows back into later runs. None of the products read combine these. This is an inference from what was not found, not from confirmed absence; the research did not check every vendor's enterprise docs.
- Loom's differentiator on the evidence is the gate and wait model (days, surviving restarts) plus team roles that decide who answers each gate. Competitors' PR review is closer to Loom's final step than to its plan gate.
- Dagger's LLM type and Container Use are a sandbox layer Loom can use. They do not cover gates.

### Gaps
- Not covered: Sourcegraph Amp; Claude Managed Agents; Agent SDK internals; GitHub Enterprise Server behaviour; Factory's approval and team features; OpenHands licence (verify LICENSE file); Devin's knowledge and RBAC docs; Jules's official 2026 changelog.
- Dates: several sources (Factory's OpenCompute, Devin 3.0, Jules's CLI) are undated or secondary. Mark as uncertain in the report.
- Funding and pricing figures across sources conflict and are excluded.
