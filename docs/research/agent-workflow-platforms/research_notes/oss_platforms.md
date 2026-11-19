# Open-source agent and workflow platforms: competitor notes for Loom

Research date: 2026-11-19 (pages fetched in this run; several docs pages were partly unreadable, so gaps are marked). Where a fact comes from a search snippet rather than a fetched page, it is marked "(snippet)".

Loom reference points used for comparison: self-hosted on Kubernetes; structured AI workflows; runs wait days at human gates and survive restarts; sandboxed agent-turn or program steps; multi-project tenancy; team roles that decide who answers each gate; reviewer feedback that improves later runs; run replay and forking.

## Summary table

| Product | Core licence | Self-host | HITL wait-and-resume | Team/RBAC/SSO (paid?) | Biggest difference from Loom |
|---|---|---|---|---|---|
| Dify | Modified Apache 2.0 (no multi-tenant hosting without permission; logo kept) | Docker Compose confirmed; Helm not verified | Yes, Human Input node, 3-day default expiry | Not verified (pricing page not readable) | Multi-tenant SaaS-style use is restricted by licence |
| n8n | Sustainable Use License (internal/non-commercial use only) | Docker; Kubernetes not mentioned in fetched docs | Yes, Wait node "On Form Submitted" and resume URL; state offloaded to DB | Paid: SSO, projects, environments, log streaming (Business/Enterprise) | Generic automation tool; no agent-turn sandbox or gate-role model |
| Langflow | MIT | Docker; Helm not verified | Human Input component pauses and resumes; persistence and timeout not stated in docs | Not verified | Visual builder; no documented durable-wait guarantee |
| Flowise | Apache 2.0, with `enterprise/` dir under a Commercial License | Docker (assumed; not fetched) | Human Input node in Agentflow V2 (snippet) | Enterprise dir is commercial | Visual builder; no documented durable-wait guarantee |
| Sim (Sim Studio) | Apache 2.0 | Docker Compose and Helm both documented | Human block, no response timeout; restart survival not stated | Not verified | Closest in shape (self-host, Helm, HITL block); restart durability unverified |
| Activepieces | MIT Expat core; `packages/ee/` under separate licence | Docker Compose and Helm listed | Not verified (no HITL page fetched) | SSO, standard roles, projects on paid tiers (pricing page) | Piece-based automation; Helm is an option, not a stated default |
| Agno (AgentOS) | Apache 2.0 | Self-hosted runtime (FastAPI); Docker not verified | Confirmation pause with `/continue`; restart persistence not stated | RBAC in AgentOS (JWT); multi-tenancy not stated | Code-first SDK with a runtime, not a visual builder |
| Kestra | Apache 2.0 (`develop` LICENSE) | Not checked (out of scope) | Not checked (out of scope) | Enterprise features proprietary (per LICENSE text, snippet) | Out of scope; licence check only |
| Windmill | AGPLv3 for most code, Apache for some parts; enterprise features proprietary | Not checked (out of scope) | Not checked (out of scope) | Enterprise features proprietary | Out of scope; licence check only |
| Coze Studio | Apache 2.0 | Docker Compose (snippet) | Not checked | Open-source edition lacks some features (snippet) | ByteDance agent builder; not researched further |
| Mastra | Apache 2.0 core; `ee/` dirs under separate Enterprise licence | Not checked | Suspend and resume with persisted snapshots | `ee/` auth features need licence | TypeScript code-first framework; not a visual builder |

---

## Dify

### Licence
- Core is a **modified Apache License 2.0** with additional conditions. Conditions: no multi-tenant environment (one tenant = one workspace) without written authorisation; LOGO and copyright must not be removed in the frontend (`web/`, or the `web` Docker image); commercial licence required when those conditions apply. Also notes an appearance patent on the interactive design. Source: https://github.com/langgenius/dify/blob/main/LICENSE
- Paid-only: not found in the fetched pages. The subscription page fetched (https://docs.dify.ai/en/use-dify/workspace/subscription-management) covers Dify Cloud billing only.

### Self-hosting
- Docker Compose confirmed: Compose 2.35.0+, bundled PostgreSQL (MySQL optional), Weaviate as vector DB by default, minimum 2 CPU and 4 GiB RAM. Source: https://docs.dify.ai/en/self-host/quick-start/docker-compose
- Helm: not verified in this run. The `docker/` directory listing shows Compose files only (https://github.com/langgenius/dify/tree/main/docker).
- Run state database: not stated in the docs page; the Compose stack indicates PostgreSQL.

### Human-in-the-loop
- Yes. Human Input node pauses the workflow and sends a form via web app or email. Default request lifetime is **3 days**; on expiry the timeout branch runs. Source: https://docs.dify.ai/en/use-dify/nodes/human-input
- Gap: the page does not say where paused state lives or whether it survives a restart.

### Team features
- Gap: the Dify pricing/edition page (dify.ai/pricing) was not fetched. RBAC, SSO and edition split not verified.

### Evaluation/feedback, replay
- Not researched in this run (gap).

### Biggest difference from Loom
- Licence forbids running Dify as a multi-tenant service without permission, which matters for a multi-project platform offering. Dify's gate is a form-with-timeout, not a role-routed approval.

---

## n8n

### Licence
- **Sustainable Use License, Version 1.0.** Use and modification are allowed only for internal business purposes or non-commercial/personal use; distribution only free of charge and non-commercially. Files named `.ee.` or under an `ee` directory require a separate n8n Enterprise License. Source: https://github.com/n8n-io/n8n/blob/master/LICENSE.md
- Note: the fetched text does not use the term "fair-code."

### Self-hosting
- Queue mode: **PostgreSQL** is the database (SQLite not recommended for queue mode); **Redis** is the message broker, not the state store. Kubernetes/Helm not mentioned on the page. Source: https://docs.n8n.io/hosting/scaling/queue-mode/

### Human-in-the-loop
- Wait node with **On Form Submitted** and **On Webhook Call** operations. Waits can be seconds to days (after time interval) or to a specified time. Each execution gets a unique resume URL (`$execution.resumeUrl`). When paused, the execution data is offloaded to the database. No maximum wait stated. Restart survival not explicitly addressed. Source: https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.wait/

### Team features (paid)
- Community edition excludes: SSO (SAML, LDAP), projects, environments, external secrets, log streaming, sharing, multi-main mode, Git version control. Business and Enterprise unlock them. Source: https://docs.n8n.io/hosting/community-edition-features/
- RBAC and audit logs: not confirmed in the fetched doc. Search-snippet sources disagree on whether project roles are free; treated as unverified. Pricing figures from third-party sites conflict and were not used (search: https://n8n.io/pricing, not fetched).

### Evaluation/feedback, replay
- Not researched in this run (gap).

### Biggest difference from Loom
- General workflow automation with an approval-as-webhook pattern. It has no agent-turn sandbox model, no role-based gate ownership, and no documented reviewer-feedback loop into later runs.

---

## Langflow

### Licence
- **MIT License**, Copyright 2024 Langflow. Source: https://github.com/langflow-ai/langflow/blob/main/LICENSE

### Self-hosting
- Not verified in this run (Docker/Helm not fetched).

### Human-in-the-loop
- Human Input component (Langflow 1.11 docs): pauses the flow, creates one output branch per configured user action, resumes on the chosen branch. Earlier completed steps are not re-run. Optional fallback output on timeout. Source: https://docs.langflow.org/human-in-the-loop
- Gaps: the docs do not say where the checkpoint is stored, whether it survives restarts, or the timeout length. A search snippet described the resume flow as Playground-driven; not verified.

### Team features, evaluation, replay
- Not researched in this run (gap).

### Biggest difference from Loom
- Visual, Python-first builder where the pause is a checkpoint inside a flow. Durability across days and restarts is not documented.

---

## Flowise

### Licence
- Apache 2.0 with carve-outs. `packages/server/src/enterprise` (and files with explicit notices such as IdentityManager.ts) fall under a **Commercial License** in `packages/server/src/enterprise/LICENSE.md` (not fetched). Source: https://github.com/FlowiseAI/Flowise/blob/main/LICENSE.md

### Self-hosting
- Not fetched in this run (gap).

### Human-in-the-loop
- Human Input node halts execution until a person approves or rejects; separate proceed and reject outputs; rejection can loop back to the agent with a max loop count. Also an option "Require Human Input" on agent tools. Source (snippet): https://docs.flowiseai.com/tutorials/human-in-the-loop
- Gap: duration of waits and restart durability not verified; the Agentflow V2 HITL page returned "Not Found" on fetch.

### Team features, evaluation, replay
- Enterprise-directory code is commercially licensed. RBAC, workspaces and SSO details not verified (gap).

### Biggest difference from Loom
- Visual builder whose core is open; enterprise governance is commercially licensed.

---

## Sim (Sim Studio)

### Licence
- **Apache License 2.0**, copyright "Sim Studio, Inc." Source: https://github.com/simstudioai/sim/blob/main/LICENSE
- Paid-only features: not found.

### Self-hosting
- **Docker Compose** (single-node, Compose 2.24.0+, setup via `bunx sim-setup`) and **Kubernetes via Helm** (helm installation "on a cluster you operate"). Both bundle PostgreSQL and Redis; whether external DB/Redis is supported is not stated. Sizing: 2 CPU/12 GiB evaluation, 4 CPU/16 GiB team (sizing suggestions, not minimums). Source: https://docs.sim.ai/platform/self-hosting
- Helm chart memory request 4 GiB, limit 8 GiB (same source).

### Human-in-the-loop
- Human block pauses a run until a person submits input via a Resume Form (e.g. `approved` boolean, `comments` string). Used for approvals and feedback. **No automatic response timeout**; pending until resumed or cancelled. Source: https://docs.sim.ai/workflows/blocks/human-in-the-loop
- Gap: whether a paused run survives a server restart is not stated.

### Team features, evaluation, replay
- Not researched in this run (gap).

### Biggest difference from Loom
- Closest match in shape among the visual builders checked: Apache 2.0, Docker and Helm, and an indefinite-wait human block. Restart durability and team/RBAC model are the main unverified points to check against Loom.

---

## Activepieces

### Licence
- Core is **MIT Expat** (copyright 2020-2024 Activepieces Inc.), with portions licensed as stated. `packages/ee/` and `packages/server/api/src/app/ee` are licensed under `packages/ee/LICENSE` (not fetched). Source: https://github.com/activepieces/activepieces/blob/main/LICENSE

### Self-hosting
- Docker Compose (recommended, with PostgreSQL and Redis); Kubernetes via **Helm chart** ("only if you already run a cluster"). Source: https://www.activepieces.com/docs/install/overview
- Helm database/Redis requirements not stated.

### Human-in-the-loop
- Not verified in this run (gap).

### Team features (paid)
- Pricing page: SSO and standard roles listed on the Team tier; custom RBAC, audit logs and platform governance on the top tier; projects unlimited on paid tiers; Community edition not listed in the matrix. Human approval not mentioned. Source: https://www.activepieces.com/pricing

### Evaluation/feedback, replay
- Not researched in this run (gap).

### Biggest difference from Loom
- Piece-based integration automation; the enterprise/platform tier, not the core, carries governance features.

---

## Agno (AgentOS)

### Licence
- **Apache License 2.0**, "Version 2.0, January 2004." Source: https://github.com/agno-agi/agno/blob/main/LICENSE

### Self-hosting
- AgentOS is "the FastAPI for agents", a self-hosted runtime that "runs in your infrastructure and writes runtime state to databases you configure." Docker/Helm not verified. Source: https://docs.agno.com/agent-os/introduction

### Human-in-the-loop
- A run pauses when a tool requires confirmation (`PAUSED` status); resume through the `/continue` endpoint with `confirmed: true`. Source: https://docs.agno.com/agent-os/usage/hitl
- Persistence across restarts: not stated on the HITL page. The AgentOS overview says durable background jobs are opt-in "when accepted background work must survive a worker restart" (linked durable queue page, not fetched). No timeout stated.

### Team features
- RBAC: yes, JWT authorisation with RBAC, scoped service accounts, multi-user RBAC. Multi-tenancy: not stated. SSO: not checked. Source: https://docs.agno.com/agent-os/introduction

### Evaluation/feedback, replay
- Tracing is opt-in; evaluations and approvals listed under Operations. Not researched in depth (gap).

### Biggest difference from Loom
- An SDK-plus-runtime for code-first agents with a single-tool confirmation pause, not a multi-step workflow with role-routed gates.

---

## Kestra (licence check only, as requested)

- Core: **Apache License 2.0** (`develop` branch LICENSE, copyright Kestra Technologies). Source: https://github.com/kestra-io/kestra/blob/develop/LICENSE
- Enterprise: the repo LICENSE file does not say where enterprise code lives; not verified here (gap). Features already verified elsewhere.

## Windmill (licence check only, as requested)

- Core: the LICENSE file is a combined notice: **AGPLv3** for most code, **Apache 2.0** for specified parts (e.g. files pointing to `LICENSE-APACHE`), and **proprietary** terms for certain enterprise features (code gated by the enterprise compile flag or licence check in `backend/` and `frontend/`). Source: https://github.com/windmill-labs/windmill/blob/main/LICENSE
- Exact enterprise file list not verified in this run.

---

## Other notable candidates found

### Coze Studio (ByteDance)
- Apache 2.0; Docker Compose self-host (`docker/docker-compose.yml`); minimum 2 CPU and 4 GB RAM (snippet, several sources). Source: https://github.com/coze-dev/coze-studio
- Open-source edition lacks some features (e.g. tone customisation, non-personal API tokens) per third-party sources (snippet). Not researched further.

### Mastra (TypeScript framework)
- Core is Apache 2.0; `ee/` directories (e.g. `@mastra/core/auth/ee`, `@mastra/editor/ee`) use a separate licence in `ee/LICENSE`. The LICENSE file does not use the phrase "Mastra Enterprise License." Source: https://github.com/mastra-ai/mastra/blob/main/LICENSE.md
- Earlier beta used Elastic v2 (per launch post, snippet); current licence is the one above.
- Suspend and resume: `suspend()` pauses a workflow step, `resume()` continues it; snapshots in configured storage persist across restarts (per docs). Source: https://mastra.ai/docs/workflows/suspend-and-resume.md
- Code-first, not visual; closest to Loom's durable-gate primitive among the frameworks checked.

---

## Cross-cutting findings

1. Durable waits across restarts are documented by few products. n8n (DB offload), Mastra (persisted snapshots), and Sim (indefinite pause, restart not stated) come closest. Dify states a 3-day expiry but not persistence. Langflow, Flowise and Agno do not state restart durability on the pages fetched.
2. Role-routed approvals (which team role answers a gate) were not found in any product fetched. Human gates are generally "any user" forms or confirmations.
3. Licences that restrict hosting matter for a multi-project platform: Dify (no multi-tenant without permission) and n8n (internal use only) are the notable ones. Most others are Apache 2.0 or MIT with enterprise carve-outs.
4. Not found / not verified: reviewer-feedback loops that change later runs (no product fetched documented this); run replay and forking (not researched in this run); Dify and Flowise edition matrices; Langflow and Flowise self-host details.

## Gaps to close next
- Dify: pricing/edition matrix, Helm chart (community chart likely exists; not verified).
- Replay/forking and eval/feedback features for every product (not researched).
- Langflow and Flowise: restart durability of paused runs; self-host and RBAC.
- Activepieces: human approval piece and Helm requirements.
- Kestra and Windmill enterprise-edition location (licence check only, as requested).
