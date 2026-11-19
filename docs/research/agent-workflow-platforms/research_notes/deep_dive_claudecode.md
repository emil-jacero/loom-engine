# Deep dive: Claude Code and the Claude agent platform (Claude Code, Claude Agent SDK, Claude Managed Agents) by Anthropic

Date: 2026-11-19. Three researchers read primary sources, a critic fetched the key pages again, one researcher filled the gaps, and one writer produced this profile. Counts: {"claims": 91, "extra": 24, "confirmed": 17, "weakened": 4, "refuted": 1, "gaps": 6}.

Anthropic's proprietary coding agent (CLI, IDE, web, Slack) with an SDK and a beta agent service that runs hosted or self-hosted. It works only with Claude models.

**Role for Loom:** partial rival. Self-hosted Managed Agents already gives a self-hosted agent service with Postgres, Helm, sandboxes, budgets, workflows and memory, so it competes with Loom's platform layer. It lacks Loom's core: workflows as data, gates routed to roles, involvement per person, rewind to a tool call, feedback recall and open models. It is also the likely model provider inside Loom steps.

## Findings

### deploy_licence (mixed)

Paid only, with no open-source edition. The CLI and Agent SDK are 'All rights reserved' under the Commercial Terms, and the binary must not be modified (verified). Self-hosted environments (public beta, Team and Enterprise, off by default) run cloud sessions on your Kubernetes runners. Control plane, queue, transcripts and default inference stay at Anthropic (verified). Self-hosted Managed Agents (access through the account team, no public price) runs the whole service: cma-server, PostgreSQL 16, Compose or Helm, a console behind your IdP, and Bedrock, Google, Foundry or your own gateway. Its licence bars modification and third-party models (docs).

- https://code.claude.com/docs/en/legal-and-compliance
- https://github.com/anthropics/claude-agent-sdk-typescript
- https://code.claude.com/docs/en/self-hosted-environments.md
- https://code.claude.com/docs/en/self-hosted-environments-deploy.md
- https://platform.claude.com/docs/en/managed-agents/self-hosted
- https://www.anthropic.com/legal/self-hosted-managed-agents-license
- https://platform.claude.com/docs/en/managed-agents/self-hosted/differences

### teams_ops (mixed)

SSO is on Team and Enterprise. Role-based access, audit logs and SCIM are on Enterprise only, at US$20 per seat per month with a 20-seat minimum (verified; pricing page undated). Server-managed settings let Team and Enterprise Owners override user and project settings, per group on Enterprise (docs). Spend limits apply per organization, group or member (docs). Scheduled tasks belong to one account and are not shared (verified). One self-hosted Managed Agents deployment serves one tenant at one trust level (docs). Claude Tag (public beta, paid) posts pages it keeps current, and hosted dashboards, to a channel (docs).

- https://claude.com/pricing
- https://code.claude.com/docs/en/server-managed-settings.md
- https://code.claude.com/docs/en/costs.md
- https://code.claude.com/docs/en/routines.md
- https://platform.claude.com/docs/en/managed-agents/self-hosted-data-and-access
- https://claude.com/docs/claude-tag/concepts/how-it-works.md

### momentum (mixed)

The product ships fast. Changelog entries 2.1.325 (2026-11-13), 2.1.327 (2026-11-17) and 2.1.328 (2026-11-19) show a release every one to three days (verified). Much of the team and platform surface is not generally available: Managed Agents is beta, scheduled tasks are research preview, self-hosted environments are public beta (verified), and dreams are research preview (docs). Managed Agents dynamic workflows are beta (docs). Claude Tag is public beta (docs). The self-hosted Managed Agents licence is dated Nov 12, 2026 (docs). Claude Code dynamic workflows carry no status label (verified).

- https://code.claude.com/docs/en/changelog
- https://code.claude.com/docs/en/routines.md
- https://platform.claude.com/docs/en/managed-agents/overview
- https://platform.claude.com/docs/en/managed-agents/workflow-runs
- https://platform.claude.com/docs/en/managed-agents/dreams
- https://claude.com/docs/claude-tag/concepts/how-it-works.md
- https://www.anthropic.com/legal/self-hosted-managed-agents-license

### gates_waits (mixed)

Runs can pause for a person, but nothing routes the pause to a named person or role. Scheduled tasks (research preview, paid) stop on an ask rule, or after auto-mode blocks reach 3 in a row or 20 in total. The task owner answers, and no timeout is stated (verified). A Managed Agents always_ask tool (beta) waits indefinitely for a confirmation that any API-key holder can send (verified). In the SDK, the host app decides through canUseTool (verified). Dynamic workflows take no mid-run input (verified). The GitHub Action has no gate (verified). In Claude Tag, guests cannot approve, and who else can is not stated (docs).

- https://code.claude.com/docs/en/routines.md
- https://code.claude.com/docs/en/permission-modes.md
- https://platform.claude.com/docs/en/managed-agents/permission-policies
- https://code.claude.com/docs/en/agent-sdk/permissions.md
- https://code.claude.com/docs/en/workflows.md
- https://code.claude.com/docs/en/github-actions.md
- https://claude.com/docs/claude-tag/admins/restrict-access.md

### involvement (mixed)

A person sets involvement per session; a workflow does not declare it per step. The person picks a permission mode: default, acceptEdits, plan, auto, dontAsk or bypassPermissions. Plan mode researches and proposes before editing (docs, no edition label). Admins can turn auto mode off through managed settings, which acts as a coarse floor (docs). The workflow launch prompt offers approve, always approve, view script or cancel. In claude -p it is not shown, but permission rules still apply (verified, with the critic's correction). People can steer a running Managed Agents session or Claude Tag thread (docs). Handing a step to a person and returning the result: not found.

- https://code.claude.com/docs/en/permission-modes.md
- https://code.claude.com/docs/en/workflows.md
- https://platform.claude.com/docs/en/managed-agents/overview
- https://claude.com/docs/claude-tag/concepts/how-it-works.md

### record_replay (mixed)

Checkpoints snapshot files before each prompt and keep the latest 100 for about 30 days. They miss Bash-only edits and most subagent edits (verified; no edition label). Sessions save the conversation and can be forked, but a fork does not carry files (docs). A workflow relaunch reuses saved agent results, keyed by start order and prompt, up to the first changed prompt. Date.now and Math.random throw, so replays stay deterministic. There is no workspace snapshot, and resume works only in the same session (verified). Managed Agents keeps event history and checkpoints the sandbox for 30 days. Fork or rewind at an event: not found. Declared side effects: not found.

- https://code.claude.com/docs/en/checkpointing.md
- https://code.claude.com/docs/en/agent-sdk/sessions.md
- https://code.claude.com/docs/en/workflows.md
- https://platform.claude.com/docs/en/managed-agents/events-and-streaming
- https://platform.claude.com/docs/en/managed-agents/sessions

### agents (mixed)

Each subagent gets its own context, tools, permissions and model: sonnet, opus, haiku, fable, a full ID or inherit. Subagents nest three layers deep, with 20 running at once by default (docs; any plan with Claude Code). Dynamic workflows (all paid plans) are JavaScript scripts that run up to 16 agents at once and 1,000 in total. The agents read, write and run commands; only the script lacks direct access (verified). Managed Agents is a beta API harness with cloud or self-hosted sandboxes (verified). Only Claude models are supported, and routing to other models is unsupported (verified). The shell sandbox is off by default (docs).

- https://code.claude.com/docs/en/sub-agents.md
- https://code.claude.com/docs/en/workflows.md
- https://platform.claude.com/docs/en/managed-agents/overview
- https://code.claude.com/docs/en/llm-gateway.md
- https://code.claude.com/docs/en/sandboxing.md
- https://code.claude.com/docs/en/agent-sdk/overview.md

### feedback_improvement (mixed)

Auto memory records a person's corrections automatically as editable markdown. It is machine-local per repository and off in self-hosted environments (verified). CLAUDE.md is shared through git and treated as context (docs). Shared forms exist. Claude Tag channel memory (public beta) can be read, corrected or removed by anyone in the channel (docs). Managed Agents memory stores (beta) keep an immutable version of every change for 30 days (docs). Dreams (research preview, not on self-hosted) distil 1 to 100 sessions into a store you review (docs). Ratings, comments on part of an output, and evals: not found.

- https://code.claude.com/docs/en/memory.md
- https://claude.com/docs/claude-tag/users/memory.md
- https://platform.claude.com/docs/en/managed-agents/memory
- https://platform.claude.com/docs/en/managed-agents/dreams
- https://platform.claude.com/docs/en/managed-agents/self-hosted/differences

## Ahead of Loom

- It exists and ships a release every one to three days (changelog 2.1.325 to 2.1.328, Nov 13 to 19, 2026). Loom is a design and an unfinished MVP built by one person.
- Self-hosted Managed Agents already gives a self-hosted agent service. It has a server with PostgreSQL 16, Compose or a Helm chart, sandboxes per session, a console behind your IdP, a choice of inference provider, dollar budgets per session and dynamic workflows. This is most of Loom's platform layer, though it is in beta and access goes through the account team.
- A cascade of a program, then a classifier, then a person exists in working form. Hooks can block a tool call. The auto-mode classifier hands off to a person after 3 blocks in a row or 20 in total. Managed Agents policies offer always_allow, always_ask or server evaluation. In Loom this cascade is still only planned.
- Memory shared by a team already exists. Claude Tag channel memory is readable and correctable by anyone in the channel. Managed Agents memory stores keep immutable versions for point-in-time recovery. Dreams distil 1 to 100 sessions into a new store you can review or discard. All of it is beta or preview.
- Workflow replay works at agent level. A relaunch reuses saved results until the first changed prompt, and clock and random calls are blocked for determinism. A model can be set per subagent, and up to 1,000 agents can run per workflow. Triggers cover schedule, HTTP API and GitHub events.

## Where Loom differs

- Gates routed to a team role and answered by any signed-in member: not found. Approvals go to the session or task owner, any API-key holder (Managed Agents) or a host callback. Claude Tag says only that guests cannot approve.
- Rewind to any tool call with a workspace digest, plus declared side effects so replays never act on the outside world: not found. Checkpoints are per prompt and miss Bash-only and subagent edits. Forks copy the conversation, not files. Managed Agents has no fork at an event.
- A model per role that can include small open models in the cluster: not supported. Non-Claude routing is unsupported, and the self-hosted licence bars third-party models unless the docs permit them.
- Structured feedback (ratings, comments, corrections on an artifact or one part of it) condensed into recall for later runs: not found. Memory is written by the agent or edited as text. A Lab that scores forked variants against stored feedback: not found.
- Workflow as data with closed outcomes, budgets per period, and many tenants on one open deployment: not found. Workflows are JavaScript, budgets are per session and copied onto each scheduled run, and one self-hosted deployment serves one tenant at one trust level, closed source.

## Borrow

- Copy the replay rules from workflows. Saved results are keyed by start order and prompt and reused up to the first changed prompt. Date.now and Math.random throw inside the script. This is a proven, simple base for Loom's replay and fork.
- Copy the Managed Agents budget semantics for Loom's 'limit' outcome. The hard cap is set in whole cents, a session at the cap goes idle with stop reason budget_reached rather than ending, raising the cap resumes it, and the one-request overshoot is documented. Budgets per period remain a real gap Loom can fill.
- Copy the dreams and memory-store patterns for recall. Distilling never modifies the input store, the output is a separate store a person reviews or discards, and every change is an immutable version for audit and point-in-time recovery.
- Avoid embedding the Claude Code binary as Loom's step runner. The legal page forbids modifying it and makes each end user sign in with their own credentials, so a platform cannot pay for its users' Claude usage. Call Claude through the API, Bedrock, Vertex or Foundry as one model provider among several.

## Still open

- Who can answer a permission prompt in a Claude Tag channel thread: any non-guest member, the person who asked, or an admin role? The docs say only that guests cannot approve and that a thread's session 'belongs to everyone there'.
- How long a pending approval can wait before something expires. Scheduled tasks state no timeout. Cloud sessions can expire while waiting for an MCP approval, with no number given. Managed Agents sessions wait indefinitely, but workflow runs time out after 24 hours by default.
- What self-hosted Managed Agents costs, who can get access, and whether the documentation allows any non-Claude model, given the licence clause 'unless the Documentation expressly permits'.
- What Claude Code's role-based access and audit logs actually contain. They appear only in the pricing table, and no docs page describes them.
- Whether official eval or experiment features exist (a third-party page claims a 'claude plugin eval' command in v2.1.269, unverified), and whether a Managed Agents session can be forked at an event (the session-threads page was not read).

## Corrections to the earlier report

- Report: Claude Code in GitHub Actions runs on your own runner. Evidence: It runs on GitHub-hosted runners that use GitHub Actions minutes, and every example uses runs-on: ubuntu-latest. The page neither documents nor rules out self-hosted runners. Better wording: 'your GitHub CI, GitHub-hosted by default'. (https://code.claude.com/docs/en/github-actions.md)
- Report: No built-in gate. Evidence: This holds only for the GitHub Action, which checks write access and a human actor (schedule events skip the write-access check). Other surfaces do pause for a person: scheduled tasks on ask rules or repeated blocks, Managed Agents always_ask (waits indefinitely), plan mode, and the workflow launch prompt. None routes the pause to a named person or team role. (https://platform.claude.com/docs/en/managed-agents/permission-policies)
- Report: Lead: scheduled cloud agents (routines). Evidence: Now called scheduled tasks, in research preview, on Pro, Max, Ultra, Team and Enterprise. They trigger on a schedule, an HTTP API call or GitHub events. Each belongs to one account and is not shared. Limits are 100 scheduled runs per hour per account and nothing faster than hourly cron. Only Team and Enterprise can run them on self-hosted runners. (https://code.claude.com/docs/en/routines.md)
- Report: Lead: memory kept from a person's corrections. Evidence: Confirmed, but auto memory is machine-local per repository and never shared. Shared forms exist elsewhere: Claude Tag channel memory (public beta), Managed Agents memory stores with immutable versions (beta), and dreams that distil 1 to 100 sessions (research preview). (https://code.claude.com/docs/en/memory.md)
- Report: Lead: scripted multi-agent workflows. Evidence: Confirmed as dynamic workflows: JavaScript scripts on all paid plans and on Bedrock, Agent Platform and Foundry, with 16 concurrent and 1,000 total agents. They take no mid-run input and resume only within the same session. The Managed Agents version is beta, has no approval step before a run, and has a 24-hour default run lifetime that keeps running while a run is paused. (https://platform.claude.com/docs/en/managed-agents/workflow-runs)
- Report: Lead: a model per sub-agent. Evidence: Confirmed. The model field takes sonnet, opus, haiku, fable, a full ID or inherit. Only Claude models are allowed, and Anthropic does not support routing to non-Claude models through any gateway. (https://code.claude.com/docs/en/llm-gateway.md)
- Report: Lead: plan mode. Evidence: Confirmed as a permission mode: Claude proposes, then the session user approves and picks the next mode. No way to send the plan to another person was found. (https://code.claude.com/docs/en/permission-modes.md)
- Report: Lead: skills. Evidence: Only touched in the changelog. Since 2.1.325, scheduled tasks and /loop ask before running a skill that declares allowed-tools or hooks, unless Skill(name) is allowed. Nothing else about skills was verified. (https://code.claude.com/docs/en/changelog)
- Report: Listed as not researched; no self-hosted Anthropic platform mentioned. Evidence: Self-hosted Claude Managed Agents runs the API, agent loop and storage on your own infrastructure with PostgreSQL 16, Docker Compose or Helm, and a console behind your IdP. It sends inference to Anthropic, Bedrock, Google, Foundry or your own gateway. It is licensed royalty-free but closed, and access goes through the account team. (https://platform.claude.com/docs/en/managed-agents/self-hosted)

## Claims the critic weakened or refuted

- weakened: Self-hosted runners deploy on Kubernetes via a documented recipe; the deploy page names no database, queue or object store, and only Anthropic's API and the git host are required. Note: The K8s quote, the absence of a prebuilt image and the two required hosts are confirmed. 'No database' could not be checked because the page was truncated at 100k of 133k characters. It also misleads: no database is needed because Anthropic holds all state. (https://code.claude.com/docs/en/self-hosted-environments-deploy.md)
- weakened: A workflow is resumable only within the same session; a stopped run is resumed by pressing p in /workflows. Note: 'p' pauses or resumes a paused run. A stopped run needs Claude to relaunch it. After an exit, 'claude --resume' then a relaunch works. Cloud sessions keep saved results after VM reclaim. A fresh session cannot resume the run. (https://code.claude.com/docs/en/workflows.md)
- refuted: Workflow agents are not given direct filesystem or shell access by the script itself. Note: The page says the workflow script has no direct filesystem or shell access, and that 'Agents read, write, and run commands. The script coordinates the agents.' The agents do have that access. (https://code.claude.com/docs/en/workflows.md)
- weakened: Managed Agents can run tools on self-hosted sandboxes, and self-hosted Managed Agents is the only ZDR-eligible form. Note: Accurate but understated. The whole service can be self-hosted: cma-server plus PostgreSQL 16, Docker Compose or Helm, a web console with your IdP, and inference via Bedrock, Vertex, Foundry or your gateway. Access comes through the account team under a separate server software licence. (https://platform.claude.com/docs/en/managed-agents/self-hosted)
- weakened: Enterprise is US$20 per seat per month billed annually, 20-seat minimum, 'Usage is billed separately'; role-based access and audit logs are Enterprise only. Note: The price, minimum and Enterprise-only RBAC, audit logs and SCIM are confirmed. The fetched line reads 'Usage cost scales with model and task.' The quote 'Usage is billed separately' was not found. Team is $20/$25 standard, $100/$125 premium. Undated. (https://claude.com/pricing)
