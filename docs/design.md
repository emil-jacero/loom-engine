# Loom 1.0 High Level Design

## Problem

Coding agents (Claude Code, Codex, etc.) make one person more productive at free-form work. They fall short in seven ways:

1. **Routine work has no structure.** Every run of a routine task (issue triage, deep research, a feature from plan to PR) starts from a blank prompt. Nothing fixes the steps, the checks, or what a good result looks like.
2. **Nothing improves the loop.** What a person says about a result is lost, so the next run makes the same mistake. Runs are not recorded in a form that can be compared, replayed or scored, so a workflow cannot get measurably better over time.
3. **Work outlives a session.** Real work waits: for a person to approve a plan, for twelve sub-tasks to finish, for a CI run. An agent session cannot wait two days, and it does not survive a restart.
4. **Everyone gets the same involvement.** A team decides together, and each person wants a different part in the work. In a software factory, one person only wants to plan and approve the plan, a colleague wants to review each vertical slice the factory builds, a third wants to write the scaffold that the agents then fill in, and a fourth wants to write most of the code and have the design challenged. Each product fixes this for everyone. App builders such as [Lovable](https://lovable.dev/) offer to handle everything: a person describes an idea, and the product builds and hosts the application. With coding agents and software factories, a person watches the session or reviews the final pull request. No product in the competitor research lets each person choose, but the research did not search for this directly and did not cover app builders (`docs/research/agent-workflow-platforms/report.md`).
5. **The data leaves.** Chat history, reports and decisions stay with the vendor. A team that wants to keep its data and run the system itself cannot.
6. **Every step pays frontier prices.** A coding agent runs every step on one frontier model, and those models keep getting more capable and more expensive. Most steps in routine work do not need one: classifying an issue, extracting fields, summarising a source. Narrow open-source models now do this work well at a fraction of the cost, but a coding agent cannot tell which steps they could take over.
7. **Code is produced faster than it is checked.** AI multiplies how much code is written. Nothing multiplies the attention it takes to check it. App builders and coding agents run their own checks, but a person's judgement enters at the end, on a finished application or a finished pull request, when a wrong choice costs the most to undo. What is accepted unchecked is slop. The section "Forward pressure and back pressure" names the two forces.

## Summary

Loom puts open-source and self-developed software together into one platform that runs on Kubernetes. It is self-hostable, so the data stays with the team that owns it.

Loom runs workflows across multiple projects (tenants). Each project owns its data: meeting notes, chat history, architecture and program design documents, agent reports and reviews, operational logs and metrics. A project can share data with another project.

Loom picks the model per role, not per session. A frontier model plans and judges where the work needs it; narrow open-source models do the routine steps at a fraction of the cost, and can run inside the cluster so the data stays there too. Because every run is recorded, a team can compare a cheaper model with a frontier one on the same work before it switches.

**Automations** and **Agents** are the core ways of working with Loom. An automation runs a workflow on a schedule or on an event. An agent is long-lived: it processes data as it arrives and keeps it in order, it coordinates sub-agents, or it does both. It outlives any one session, because it takes one short turn each time data arrives or a sub-agent finishes, and the kernel holds its state between turns. A person can also start a workflow by hand from the Catalog.

Every execution of a workflow is a **run**, whatever started it. The project lists them, filtered by workflow, by what started them and by state, and a run is where people answer its gates and give feedback.

Each person chooses how **involved** to be. The product does not choose for them. At one end, a person brings an idea and the software factory plans, builds and checks it, as an app builder such as [Lovable](https://lovable.dev/) does. At the other end, the person writes most of the code and Loom mainly pushes back: it checks what they deliver, and it critiques a design or suggests a redesign when they ask. Between the two, one member only approves the plan, a colleague also reviews each vertical slice, and a third writes the scaffold before the agents fill it in. A workflow declares where people can take part: gates that are optional, and steps a person can take over from the agent. The project sets the minimum, the gates its roles must always answer, and each person adds to it in their profile. An optional gate that nobody asks for is decided by its program or classifier. Why the levels exist is in "Forward pressure and back pressure".

A project also lets **users** and **agents** build **views** (dashboards) for a specific purpose. A view shows data produced by programs or agents, or streamed from another source.

Example: a view that summarises every customer and the health of our services for each of them, like a status page. The same view also lists the current CVEs, each analysed and scored against our context: CVE "x7832" is CRITICAL because one of the customers runs software that it affects.

## Forward pressure and back pressure

AI raises how fast software is produced far more than how fast it is checked. In telemetry from over 10,000 developers, teams with high AI adoption merged 98% more pull requests, and pull request review time rose 91% ([Faros AI](https://www.faros.ai/blog/ai-productivity-paradox-report-2025), 2025, a vendor's own report). Loom's gates, budgets and levels of involvement exist to keep the two in balance.

- **Forward pressure** is everything that pushes output forward: the code, plans and documents produced per hour. AI raises it sharply. An agent writes in minutes what took a person a day, several agents run at once, and an automation needs nobody to start it.
- **Back pressure** is everything that pushes back on output before it is accepted: a compiler, a test, a budget, a review, a critique of the design. The term comes from flow control, where a consumer that cannot keep up makes the producer slow down ([Reactive Manifesto](https://www.reactivemanifesto.org/glossary#Back-Pressure)). Here the consumer is whatever has to absorb the output: the test suite, the existing design, the reviewers, and the team's understanding of its own system. In AI coding the term mostly refers to the automated checks that make an agent correct itself: build systems, compilers, types, tests and linters ([Moss](https://banay.me/dont-waste-your-backpressure/); [Geoffrey Huntley](https://ghuntley.com/pressure/); [Lucas F. Costa](https://lucasfcosta.com/blog/backpressure-is-all-you-need/)). Loom uses it for the whole range, up to a person's judgement.
- **Slop** is output that was accepted without being checked against what was wanted. It builds up whenever forward pressure is higher than back pressure. Dex Horthy's account is that the industry tried not reading code for six months, and it produced slop that had to be ripped out ([summary](https://rajrajhans.com/bookmarks/300/) of his talk ["Everything We Got Wrong About Research-Plan-Implement"](https://www.youtube.com/watch?v=YwZR6tc7qYg); `docs/research/software-factory-playbook/`).

Loom does not try to produce less. It makes back pressure keep up, by five rules:

1. **The cheapest check goes first.** A program decides before a classifier, and a classifier before a person. A person's attention is the scarcest resource, so it is not spent on what a machine can catch ([Moss](https://banay.me/dont-waste-your-backpressure/)). When machines produce more code than engineers can read closely, a person's approval becomes what one consultant calls "theater approval" ([IEEE Spectrum](https://spectrum.ieee.org/ai-code-review-software-engineers)). That approval is slop with a signature.
2. **Early checks beat late ones.** A wrong plan costs one comment. A wrong pull request costs a rewrite. The software factory has gates at the plan and at each vertical slice, because checking a small slice and re-steering is far cheaper than reviewing 2,000 lines at the end (`docs/research/dex-horthy-four-layers.md`).
3. **Production has a limit.** Budgets cap every model call and every loop. A loop that does not converge ends in `limit`. It does not keep producing.
4. **What was checked is what ships.** An approved gate seals its artifacts, and a later step that requires the seal does not run if they have changed.
5. **A check does not depend on who did the work.** A step that a person takes over gets the same checks as an agent's.

### You choose the level

Loom serves the person who only has the idea, the engineer who wants to write the code, and everyone between them. A level of involvement is a choice of who applies each pressure. The workflow is the same at every level. A critic role, below, is an agent turn that reviews an artifact and never changes it.

| Level | Forward pressure: who produces | Back pressure: who checks |
|---|---|---|
| Bring the idea | Agents plan, design and build | Programs, classifiers and critic roles. The person answers only the gates the project requires, and judges the result. |
| Approve the plan | Agents | The same, and the person at the plan gate |
| Review each slice | Agents | The same, and the person at each vertical slice |
| Write the scaffold | The person writes the scaffold, and agents fill it in | The same checks on the person's work and on the agents' |
| Write most of the code | The person | Loom: the workflow's checks on each delivery, and a critique or a redesign suggestion when the person asks |

The two ends differ most from the products they resemble:

- **Bring the idea** is how an app builder such as [Lovable](https://lovable.dev/) works, and the software factory can run this way. The person describes what they want and answers only the gates the project requires. Everything before the result is checked by machine, so the result is only as good as the workflow's checks, and the journal shows which checks ran. The run still ends in a signed pull request. Loom builds software at this level, but it does not host or publish it.
- **Write most of the code** turns Loom into back pressure. The person takes over the build steps, and the workflow's checks run on each delivery. When the person asks, a critic role reviews a design or a change and returns findings or a redesign suggestion. It suggests, and the person decides. A coding agent can also critique a change when asked. What Loom adds is that the checks are the ones the workflow declares, the same ones an agent's work gets, and that the critic has the project's recorded decisions and feedback in its context.

Each person sets their level in their profile and can change it. The project sets the minimum: the gates its roles must always answer.

## Roadmap

Each milestone builds on the one before it. v1 is all five milestones.

### 1. MVP: one workflow that survives a wait

Shows that the kernel works and that a structured workflow beats free-form prompting.

- The kernel runs locally on SQLite, for one project, against a local Dagger engine.
- One workflow, deep research: scope the question, a plan gate, research the angles in parallel inside one step, write the report. A revised plan loops back to scope.
- One person answers the gate from the command line.
- Every step ends in one of the closed outcomes, and budgets cap every model call and the revise loop.
- The topology is written by hand as JSON. The workflow builder comes in milestone 3.
- The journal records every transition and model response. The report and its raw sources are stored by digest in a local directory.

**Done when** a run waits overnight at the plan gate, survives a restart of the kernel and the Dagger engine, and finishes. On 5 to 10 real questions, its reports also beat what one coding-agent prompt produces, judged blind against a pass mark set before the first run. The pass mark is strict enough that a workflow no better than the prompt would meet it about 1 time in 100: 9 wins of 10. On new questions, its reports are also judged against those of an existing deep-research harness (Claude Code's `/deep-research` workflow), because one prompt is a weak opponent. That comparison has to show parity, not a win. The rules are in `eval/questions.md`.

The order of work is in `docs/mvp.md`.

### 2. Feedback

Shows that what people say about a result makes the next run better. It comes straight after the MVP because it is the claim most likely to fail, and it needs only the deep-research workflow on one machine.

- The feedback system, from the command line: a person comments on, rates and corrects an artifact, or one part of it (a line, a section, an item). Agreeing takes one command; disagreeing takes a reason.
- Each workflow declares, per artifact type, which fields can be rated or corrected.
- The feedback store keeps every record exactly as given.
- Recall: a small model condenses the project's feedback into a recall set, rebuilt at most daily. Roles receive it through a declared slot, and the person can see and delete what it says. Hearsay takes over the condensing in milestone 4.
- The run manifest records which recall set and which slot contents each run used.

**Done when** a comment on one run's report changes the next report, and on 5 to 10 questions, runs with recall beat runs without it in a blind comparison. Its pass mark is set before the first run and is as strict as the MVP's.

The blind comparison is the first Lab experiment, run by hand. The design is in `docs/research/loom-v1/feedback.md`.

### 3. Second workflow

Shows that the kernel is general.

- The software factory (feature to signed PR) runs on the same kernel.
- What both workflows need becomes a loom-engine primitive: child runs, seals and classifier deciders.
- A typed workflow builder replaces the hand-written topology. It is designed from both workflows and produces the same JSON.
- Playback rewinds the workspace to any tool call, and can fork a run at a step and resume it with changed inputs.
- Programs declare side effects, and calls to external tools are recorded, so a replay never acts on the outside world.
- Workflows declare optional gates and steps a person can take over. Locally, the one person picks them when starting a run.
- The software factory declares its feedback fields, so a correction to a plan or a slice reaches its next run through recall.

**Done when** both workflows run on one kernel that contains no code specific to either, and one person runs the software factory at two levels of involvement (approve the plan only, and also review each vertical slice) without changing the workflow.

Two measurements are taken as well. Neither has to come out one way, but both have to exist:

1. **Cost:** one routine step of a recorded run is forked onto a small open model, and its results are scored blind against the original. This is the first test of problem 6.
2. **Agent loop:** the software factory's builder role, on Dagger's agent loop, and a coding-agent harness (Claude Code or Codex) fix the same seeded bug. People will compare the software factory with those harnesses. What follows from the result is in `docs/research/loom-v1/runners.md`.

### 4. Teams

Shows that several people can work in one project.

- loom-platform on Kubernetes, with Postgres.
- Each run gets its own Dagger engine, inside its own sandbox (a microVM or equivalent). The sandbox is the trust boundary, so runs in one project cannot reach each other. The engine is stopped while the run waits and its state is saved with the run.
- A self-hosted remote cache per project, so a new engine starts warm.
- Projects, members and roles. A gate goes to a role.
- Profiles: each person picks which optional gates they answer and which steps they take over, above the minimum the project sets. Gate cards in loom-frontend.
- loom-frontend shows feedback on the artifact, next to the part it is about.
- Hearsay records gate verdicts as decisions, supplies context for the next turn, and takes over condensing feedback into recall.

**Done when** two people in one project each get the part of a software factory run their profiles ask for (one approves only the plan, the other also reviews each vertical slice), an agent's turn uses a decision a person made in an earlier run, and two runs in one project execute in separate sandboxes with a shared warm cache.

### 5. Automations, agents and views

Shows that Loom does routine work on its own and shows the results.

- Catalog, Sources, Triggers and Automations.
- Agents: an agent is a run whose workflow loops. It waits for an event, takes one short turn, and waits again. It needs no new mechanism, only two additions: a budget per period instead of per loop, and journal compaction, so a run that never ends does not grow without limit.
- Views, filled by agents and programs from templates.
- Cost per run and a budget per project.
- A third workflow, CVE triage, as the first agent. It takes in advisories from a Source as they arrive, scores each one, and keeps them in order in a view.
- Corrections to an advisory's severity go through the feedback system, each with its reason.

**Done when** CVE triage runs as an agent that scores each advisory as it arrives and stays within its budget per period, its scored advisories appear in a view, and its next turn uses the corrections people made to earlier scores.

### After v1

- **Lab:** experiments that improve any part of a run: the workflow, the recall process and the project's context. It replays recorded runs from the start, or forks them at a step with changed context and resumes, runs each variant several times, and scores the results against the feedback store. One experiment can test several changes at once, within a cost budget. A winning workflow change goes to the workflow's author at a gate and reaches a share of runs first. A winning recall or context change goes to the project owner.
- **Other runners:** Pi, or another harness, in a container behind the same step envelope, chosen per role. Extremely low priority; revisited only if Dagger's agent loop falls short. The design is in `docs/research/loom-v1/runners.md`.
- **Model router:** part of loom-platform, between every role and the models. It sends each request to a model suited to the task, balances load across providers and the project's own models, and keeps each project within its budget. A role names a model, or what it needs from one, and the router picks.
- **Chat:** a free-form session that uses Loom's tools and workflows.
- Users designing their own view layouts.
- The BI platform.

Loom does not replace coding agents for free-form work. It runs structured work.

## Core concepts

| Concept | What it is |
|---|---|
| Workflow | States, transitions and budgets, published as a versioned Dagger module. Every path is known before a run starts; only the number of child runs varies. |
| Run | One running instance of a workflow: its current state, its artifacts, its parent and child runs. |
| Agent | A long-lived worker in a project that processes incoming data, coordinates sub-agents, or both. It wakes on an event, takes one short turn as a role, and the kernel holds its state between turns. |
| Step | One short unit of work in a state: an agent turn, a program, or a gate. Where the workflow allows it, a person can take over an agent turn. |
| Profile | How one person takes part in a project's workflows: which optional gates they answer, which steps they take over, how much detail they see, and what they are notified about. |
| Role | What an agent turn runs as: prompt parts, a fixed set of tools, a model, and who it may ask. |
| Gate | A decision with closed answers, made by a program, a classifier or a person. |
| Artifact | Anything a step produces (a directory, a report, a structured result), stored by digest. |
| Feedback | A verdict, rating, correction or comment on an artifact or one part of it, with who gave it. Disagreement carries a reason. |

## Components

### loom-engine

The workflow engine. A durable kernel decides **when** work happens, and Dagger does the **work**. Write tools, compose them into workflows, publish them as modules, build bigger workflows from those modules, repeat.

- **Kernel:** a Go service with a durable store (Postgres in a cluster, SQLite locally). It holds the state of every run, picks what runs next, and records every transition. A wait (for a person, child runs or an outside event) holds no Dagger session, so it can last for days and survives restarts. Every step is one short Dagger call that ends with one of a closed set of outcomes: done, ask, escalate, limit or invalid. Budgets cap every loop; an agent's loop, which never ends, is capped per period.
- **Gates:** every decision is a gate with closed answers. A program decides first, then a classifier above a confidence threshold, then a person. Some gates always go to a person (`never_delegate`). An approved gate seals the artifacts it approved; a later step that requires the seal does not run if they have changed.
- **Involvement:** a workflow declares where people can take part: optional gates (review each vertical slice) and steps a person can take over (write the scaffold). An optional gate goes to a person only when a profile or the project asks for it; otherwise its program or classifier decides. A step that a person takes over waits for them. They deliver the artifact the agent would have produced, through the same channel (a branch, a file), and the run continues with the same checks and outcomes. A person can also ask for a critique of a design or a change. A critique is a workflow like any other: a critic role returns findings or a redesign suggestion as an artifact, and changes nothing.
- **Sandbox:** each agent works on a snapshot copy of only the directories it is given. Model API keys stay in the Dagger engine and never enter a tool container. Locally, one Dagger engine serves the project. In a cluster, each run gets its own engine inside its own sandbox, which is the trust boundary. A role reaches the network only through the tools it is granted.
- **Playback:** every model response, and the workspace digest after every tool call, goes into the journal. A run can be inspected at any point, its workspace rewound to any tool call, and a run forked at any step and resumed with changed inputs. Programs declare side effects, and external tool calls are recorded, so a replay never acts on the outside world.
- **Insight:** the journal is written in OTLP shape and exported to any OpenTelemetry backend, next to Dagger's own spans for every call and model step. A run manifest makes runs comparable across projects.
- **Context-aware prompts:** the context for each turn is rebuilt from the record every time. Projects fill named slots (architecture, charter) that roles declare, and each part records where it came from. A `recall` slot carries what the project's feedback has taught.
- **Tools:** written as Dagger modules or external (MCP). Each role has a fixed set of tools and a fixed list of who it may ask.

### Hearsay and artifacts

Where Loom keeps what people and runs produce. Each store has one job. Which data goes where, and how fresh it must be, is in `docs/data.md`.

- **Journal:** every transition, model response and digest. Playback and the Lab read it. It lives with the kernel.
- **Artifact store:** directories, reports and raw sources, addressed by digest, in an OCI registry or S3.
- **Feedback store:** every feedback record exactly as given and never edited, attached to an artifact digest and the part it is about. It is the source of truth for feedback: Hearsay condenses it for recall, and the Lab scores against it.
- **Hearsay:** the project's memory of decisions and the context around them. Sources arrive through connectors: gate verdicts (with who or what decided), Slack, meeting notes, documents and the comments people leave. A small model distills them when they are written; reads are structured lookups with no model involved. Every bundle served to an agent is filtered to what the person behind the run may see, and audited. Large artifacts go in as a document that links to the artifact store. Hearsay holds context about code, not the code itself; code lives in git.

Feedback matters most. In v1 it reaches the next runs in a project through recall. After v1, the Lab scores changes to workflows, recall and context against it.

### loom-platform

The component in the cluster that runs loom-engine for many projects, collects the data and exposes it.

- **Projects and access:** each project is a tenant with its own data, members and remote cache, and each run has its own sandboxed Dagger engine. Members hold roles in the project (owner, reviewer); a gate goes to a role, not to a named person. A project shares data with another project only through an explicit grant.
- **Profiles:** each user says how they want to be involved: which optional gates they answer, which steps they take over, how much detail they see (a short plan, diagrams, a diff), and what they are notified about. The project sets the minimum: the gates its roles must always answer. A profile can add involvement, but it never removes the minimum or loosens a `never_delegate` gate.
- **Catalog:** every versioned Source, Template and Workflow.
- **Automations:** workflows run on a schedule or on an event.
- **Triggers:** schedules, webhooks and platform events. A trigger starts a run, and the kernel advances it.
- **Lab (after v1):** improves workflows, recall and context through experiments. It selects recorded runs by workflow and version across projects, replays them from the start or from a fork at any step with one or more changes, repeats each variant, and scores the results against the feedback store.
- **Cost:** every run records tokens and cost, and each project has a budget.

### loom-frontend

The frontend rendering engine. It is separate so that future products can build on loom-platform and loom-frontend and reuse both.

It renders runs (state, journal, playback), the gate cards a person answers and the steps they have taken over, feedback next to the part of an artifact it is about, the catalog, and views. An agent or a program fills a view by picking a template and a slot from the ones it is granted; it never arranges the layout.

## Risks

Found by comparing this design with the competition (`docs/research/agent-workflow-platforms/report.md`), 2026-11-19. Each one lists what reduces it.

1. **The scope is larger than one builder.** v1 is three workflows, a platform on Kubernetes, a sandbox per run, Hearsay, a frontend and views. `docs/mvp.md` estimates 7.5 days for milestone 1 alone. What no rival offers (role-routed gates in a free edition, feedback that changes the next run, involvement per person) is also what a funded team can add in a quarter.
   - *Reduces it:* build first what no rival has, and borrow the rest (traces, cost tracking, sandbox isolation). Proposed, not yet in the roadmap: inside milestone 4, build role-routed gates and profiles first and show them to a second team before the sandboxes and Hearsay.
2. **Coding agents are gaining what Loom offers.** Problems 1, 2 and 6 are weaker than when they were written. Claude Code, for one, now has scripted multi-agent workflows, scheduled runs, memory kept from corrections and a model per sub-agent. The competitor research did not cover these features. Problems 3, 4 and 5 still hold.
   - *Reduces it:* research this group next. Lead with what a coding agent's vendor is least likely to offer: gates shared by a team, self-hosting, and improvement measured on recorded runs.
3. **Feedback may not improve the next run, or the test may not show it.** It is the claim that matters most and has the least evidence. With 5 to 10 questions, a blind comparison detects only a large effect.
   - *Reduces it:* milestone 2 tests it straight after the MVP, against a pass mark set before the first run. If it fails, Loom's case rests on gates, involvement and self-hosting.
4. **Nobody but the owner has asked for involvement levels.** That no rival offers them can mean nobody built them, or that nobody wants them.
   - *Reduces it:* ask two or three teams before milestone 4 builds profiles. Milestone 3 already tests the mechanism with one person.
5. **Loom depends on Dagger features that are in beta or untested.** Dagger v1 is a beta (`docs/mvp.md`, "Known weak spots"). Nobody has compared its agent loop with an established harness. Milestone 4 assumes a self-hosted remote cache, and an engine that can be stopped and restored with its run. No research in `docs/` covers either.
   - *Reduces it:* milestone 3 compares the agent loop with a coding-agent harness, and the step envelope stays runner-neutral (`docs/research/loom-v1/runners.md`). Test the cache and the engine restore in a spike before milestone 4 starts.

## Open questions

The judge's review of kernel options (`docs/research/eval-questions/durable-kernel-options/report.md`) had to assume answers to these. They are product decisions, not MVP work.

1. **Who operates Loom?** Assumed: a small team, with one person building the MVP.
2. **Is Loom also offered as a hosted service, or only self-hosted?** It affects which licences a dependency may have (for example Restate's BSL).
3. **Does the kernel ever run as several replicas?** Assumed: one kernel process through milestone 5. Restarts lose nothing, because waits hold no session.
4. **What happens when nobody answers a gate, or a person never finishes a step they took over?** No gate or taken-over step has a deadline, reminder or escalation, and "never answered" has no closed outcome.
5. **When several people ask for the same optional gate, who decides?** The first answer (as in Copilot Studio), or every one of them?
6. **Which milestone shows the two ends of involvement?** Milestone 3 tests two levels in between: approve the plan, and review each slice. No milestone runs the software factory with a person who only brings the idea, or with a person who takes over every build step and asks for a critique. Nothing yet measures whether back pressure lowers slop (problem 7).

