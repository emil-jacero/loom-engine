# Loom 1.0 High Level Design

## Problem

Coding agents (Claude Code, Codex, etc.) make one person more productive at free-form work. They fall short in five ways:

1. **Routine work has no structure.** Every run of a routine task (issue triage, deep research, a feature from plan to PR) starts from a blank prompt. Nothing fixes the steps, the checks, or what a good result looks like.
2. **Nothing improves the loop.** What a person says about a result is lost, so the next run makes the same mistake. Runs are not recorded in a form that can be compared, replayed or scored, so a workflow cannot get measurably better over time.
3. **Work outlives a session.** Real work waits: for a person to approve a plan, for twelve sub-tasks to finish, for a CI run. An agent session cannot wait two days, and it does not survive a restart.
4. **They are built for one user.** A team decides together, and each person wants to be involved differently: one approves every plan, another only sees the final PR. With a coding agent, a person either watches the session or is not involved at all.
5. **The data leaves.** Chat history, reports and decisions stay with the vendor. A team that wants to keep its data and run the system itself cannot.

## Summary

Loom puts open-source and self-developed software together into one platform that runs on Kubernetes. It is self-hostable, so the data stays with the team that owns it.

Loom runs workflows across multiple projects (tenants). Each project owns its data: meeting notes, chat history, architecture and program design documents, agent reports and reviews, operational logs and metrics. A project can share data with another project.

A project exposes **Runs** and **Automations**, the core ways of working with Loom. It also lets **users** and **agents** build **views** (dashboards) for a specific purpose. A view shows data produced by programs or agents, or streamed from another source.

Example: a view that summarises every customer and the health of our services for each of them, like a status page. The same view also lists the current CVEs, each analysed and scored against our context: CVE "x7832" is CRITICAL because one of the customers runs software that it affects.

## Roadmap

Each milestone builds on the one before it. v1 is all five milestones.

### 1. MVP: one workflow that survives a wait

Shows that the kernel works and that a structured workflow beats free-form prompting.

- The kernel runs locally on SQLite, for one project, against a local Dagger engine.
- One workflow, deep research: scope the question, a plan gate, research the angles in parallel inside one step, write the report. A revised plan loops back to scope.
- One person answers the gate from the command line.
- Every step ends in one of the closed outcomes, and budgets cap every model call and the revise loop.
- The topology is written by hand as JSON. The workflow builder comes in milestone 2.
- The journal records every transition and model response. The report and its raw sources are stored by digest in a local directory.

**Done when** a run waits overnight at the plan gate, survives a restart of the kernel and the Dagger engine, and finishes. On 5 to 10 real questions, its reports also beat what one coding-agent prompt produces, judged blind against a pass mark set before the first run.

The order of work is in `docs/mvp.md`.

### 2. Second workflow

Shows that the kernel is general.

- The software factory (feature to signed PR) runs on the same kernel.
- What both workflows need becomes a loom-engine primitive: child runs, seals and classifier deciders.
- A typed workflow builder replaces the hand-written topology. It is designed from both workflows and produces the same JSON.
- Playback rewinds the workspace to any tool call, and can fork a run at a step and resume it with changed inputs.
- Programs declare side effects, and calls to external tools are recorded, so a replay never acts on the outside world.

**Done when** both workflows run on one kernel that contains no code specific to either.

### 3. Teams

Shows that several people can work in one project.

- loom-platform on Kubernetes, with Postgres and one Dagger engine per project.
- Projects, members and roles. A gate goes to a role.
- Profiles, and gate cards in loom-frontend.
- Hearsay records gate verdicts as decisions and supplies context for the next turn.

**Done when** two people in one project each receive the gates their profiles ask for, and an agent's turn uses a decision a person made in an earlier run.

### 4. Feedback

Shows that what people say about a result makes the next run in their project better.

- The feedback system: people comment on, rate and correct an artifact, or one part of it (a line, a section, an item). Agreeing takes one click; disagreeing takes a reason.
- Each workflow declares, per artifact type, which fields can be rated or corrected.
- Recall: Hearsay condenses a project's feedback into a recall set, rebuilt at most daily. Roles receive it through a declared slot, and people can see and delete what it says.
- The run manifest records which recall set and which slot contents each run used.
- loom-frontend shows feedback on the artifact, next to the part it is about.

**Done when** a comment on one run's report changes the next report in that project, and on 5 to 10 questions, runs with recall beat runs without it in a blind comparison.

The blind comparison is the first Lab experiment, run by hand. The design is in `docs/research/loom-v1/feedback.md`.

### 5. Automations and views

Shows that Loom does routine work on its own and shows the results.

- Catalog, Sources, Triggers and Automations.
- Views, filled by agents and programs from templates.
- Cost per run and a budget per project.
- A third workflow, CVE triage, which needs a Source, an automation and a view.
- Corrections to an advisory's severity go through the feedback system, each with its reason.

**Done when** CVE triage runs on a schedule, its scored advisories appear in a view, and the next run uses the corrections people made to earlier scores.

### After v1

- **Lab:** experiments that improve any part of a run: the workflow, the recall process and the project's context. It replays recorded runs from the start, or forks them at a step with changed context and resumes, runs each variant several times, and scores the results against the feedback store. One experiment can test several changes at once, within a cost budget. A winning workflow change goes to the workflow's author at a gate and reaches a share of runs first. A winning recall or context change goes to the project owner.
- **Other runners:** Pi, or another harness, in a container behind the same step envelope, chosen per role. Extremely low priority; revisited only if Dagger's agent loop falls short. The design is in `docs/research/loom-v1/runners.md`.
- **Chat:** a free-form session that uses Loom's tools and workflows.
- **Agents:** long-lived AI that listens to events and acts on its own.
- Users designing their own view layouts.
- The BI platform.

Loom does not replace coding agents for free-form work. It runs structured work.

## Core concepts

| Concept | What it is |
|---|---|
| Workflow | States, transitions and budgets, published as a versioned Dagger module. Every path is known before a run starts; only the number of child runs varies. |
| Run | One running instance of a workflow: its current state, its artifacts, its parent and child runs. |
| Step | One short unit of work in a state: an agent turn, a program, or a gate. |
| Role | What an agent turn runs as: prompt parts, a fixed set of tools, a model, and who it may ask. |
| Gate | A decision with closed answers, made by a program, a classifier or a person. |
| Artifact | Anything a step produces (a directory, a report, a structured result), stored by digest. |
| Feedback | A verdict, rating, correction or comment on an artifact or one part of it, with who gave it. Disagreement carries a reason. |

## Components

### loom-engine

The workflow engine. A durable kernel decides **when** work happens, and Dagger does the **work**. Write tools, compose them into workflows, publish them as modules, build bigger workflows from those modules, repeat.

- **Kernel:** a Go service with a durable store (Postgres in a cluster, SQLite locally). It holds the state of every run, picks what runs next, and records every transition. A wait (for a person, child runs or an outside event) holds no Dagger session, so it can last for days and survives restarts. Every step is one short Dagger call that ends with one of a closed set of outcomes: done, ask, escalate, limit or invalid. Budgets cap every loop.
- **Gates:** every decision is a gate with closed answers. A program decides first, then a classifier above a confidence threshold, then a person. Some gates always go to a person (`never_delegate`). An approved gate seals the artifacts it approved; a later step that requires the seal does not run if they have changed.
- **Sandbox:** each agent works on a snapshot copy of only the directories it is given. Model API keys stay in the Dagger engine and never enter a tool container. Each project gets its own Dagger engine, which is the trust boundary. A role reaches the network only through the tools it is granted.
- **Playback:** every model response, and the workspace digest after every tool call, goes into the journal. A run can be inspected at any point, its workspace rewound to any tool call, and a run forked at any step and resumed with changed inputs. Programs declare side effects, and external tool calls are recorded, so a replay never acts on the outside world.
- **Insight:** the journal is written in OTLP shape and exported to any OpenTelemetry backend, next to Dagger's own spans for every call and model step. A run manifest makes runs comparable across projects.
- **Context-aware prompts:** the context for each turn is rebuilt from the record every time. Projects fill named slots (architecture, charter) that roles declare, and each part records where it came from. A `recall` slot carries what the project's feedback has taught.
- **Tools:** written as Dagger modules or external (MCP). Each role has a fixed set of tools and a fixed list of who it may ask.

### Hearsay and artifacts

Where Loom keeps what people and runs produce. Each store has one job.

- **Journal:** every transition, model response and digest. Playback and the Lab read it. It lives with the kernel.
- **Artifact store:** directories, reports and raw sources, addressed by digest, in an OCI registry or S3.
- **Feedback store:** every feedback record exactly as given and never edited, attached to an artifact digest and the part it is about. It is the source of truth for feedback: Hearsay condenses it for recall, and the Lab scores against it.
- **Hearsay:** the project's memory of decisions and the context around them. Sources arrive through connectors: gate verdicts (with who or what decided), Slack, meeting notes, documents and the comments people leave. A small model distills them when they are written; reads are structured lookups with no model involved. Every bundle served to an agent is filtered to what the person behind the run may see, and audited. Large artifacts go in as a document that links to the artifact store. Hearsay holds context about code, not the code itself; code lives in git.

Feedback matters most. In v1 it reaches the next runs in a project through recall. After v1, the Lab scores changes to workflows, recall and context against it.

### loom-platform

The component in the cluster that runs loom-engine for many projects, collects the data and exposes it.

- **Projects and access:** each project is a tenant with its own Dagger engine, data and members. Members hold roles in the project (owner, reviewer); a gate goes to a role, not to a named person. A project shares data with another project only through an explicit grant.
- **Profiles:** each user says how they want to be involved: which gates they answer, how much detail they see (a short plan, diagrams, a diff), and what they are notified about. A profile never loosens a `never_delegate` gate.
- **Catalog:** every versioned Source, Template and Workflow.
- **Automations:** workflows run on a schedule or on an event.
- **Triggers:** schedules, webhooks and platform events. A trigger starts a run, and the kernel advances it.
- **Lab (after v1):** improves workflows, recall and context through experiments. It selects recorded runs by workflow and version across projects, replays them from the start or from a fork at any step with one or more changes, repeats each variant, and scores the results against the feedback store.
- **Cost:** every run records tokens and cost, and each project has a budget.

### loom-frontend

The frontend rendering engine. It is separate so that future products can build on loom-platform and loom-frontend and reuse both.

It renders runs (state, journal, playback), the gate cards a person answers, feedback next to the part of an artifact it is about, the catalog, and views. An agent or a program fills a view by picking a template and a slot from the ones it is granted; it never arranges the layout.

## Open questions

The judge's review of kernel options (`docs/research/durable-kernel-options/report.md`) had to assume answers to these. They are product decisions, not MVP work.

1. **Who operates Loom?** Assumed: a small team, with one person building the MVP.
2. **Is Loom also offered as a hosted service, or only self-hosted?** It affects which licences a dependency may have (for example Restate's BSL).
3. **Does the kernel ever run as several replicas?** Assumed: one kernel process through milestone 5. Restarts lose nothing, because waits hold no session.
4. **What happens when nobody answers a gate?** No gate has a deadline, reminder or escalation, and "never answered" has no closed outcome.

