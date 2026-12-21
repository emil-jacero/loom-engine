# Loom 1.0 High Level Design

## Problem

Most AI-assisted work today is one person prompting one agent. That makes one person faster at free-form work. For routine work done by a team, it falls short in six ways.

### The team

1. **An agent works for one person.** It asks whoever started the session. It cannot take the design question to the architect or the dependency question to the security reviewer, and nothing records who approved what.
2. **Everyone gets the same involvement.** Each person wants a different part in the work. One only approves the plan, a colleague reviews each vertical slice, a third writes the scaffold that the agents fill in. Each product fixes one level for everyone: it builds everything, or a person watches the session, or a person reviews the finished result.

### The work

1. **Routine work has no structure.** Every run of a routine task (issue triage, deep research, a feature from plan to PR) starts from a blank prompt. Nothing fixes the steps, the checks, or what a good result looks like.
2. **Nothing improves the loop.** What a person says about a result is lost, or it stays in that person's own agent memory, so a colleague's next run makes the same mistake. Runs are not recorded in a form that can be compared, replayed or scored, so a workflow cannot get measurably better over time.
3. **Every step pays frontier prices.** Most agent work runs every step on one frontier model, and those models keep getting more capable and more expensive. Most steps in routine work do not need one: classifying an issue, extracting fields, summarising a source. Narrow open-source models now do this work well at a fraction of the cost, but nobody can tell which steps they could take over, because nothing compares the two on the same work.
4. **Work is produced faster than it is checked.** AI multiplies how much is written: code, plans, reports. Nothing multiplies the attention it takes to check it. A person's judgement enters at the end, on a finished application or a finished pull request, when a wrong choice costs the most to undo. What is accepted unchecked is slop. The section "Forward pressure and back pressure" names the two forces.

## Summary

Loom runs a team's routine work as workflows that agents and people share. A team works in a **project**, which holds its members, its data and its runs. Loom answers the six problems in the order they are listed.

For the team:

1. **A decision goes to the person whose decision it is.** Every decision in a workflow is a gate with closed answers. A gate that needs a person goes to a project role, such as the architect or the reviewer, and not to whoever started the run. A member who holds that project role answers it, and the run records who answered. The run waits for the answer, for days if it must, because a wait holds no session.
2. **Each person chooses how involved to be.** The product does not choose for them. A workflow declares where people can take part: gates that are optional, and steps a person can take over from the agent. The project sets the minimum, the gates that a project role must always answer, and each person adds to it in their profile. An optional gate that nobody asks for is decided by its program or classifier. The levels, from a person who only brings the idea to a person who writes most of the code, are in "You choose the level".

For the work:

1. **A workflow fixes the steps.** Its steps, its checks and its budgets are set before a run starts, so every path is known. It is published as a versioned workflow folder with a JSON manifest and step modules, so the next run of the same task starts from the same structure and not from a blank prompt.
2. **Feedback reaches the next run.** A verdict, a correction or a comment is stored with the part of the result it is about, and with who gave it. The next runs in the project recall it, whoever starts them. Every run is recorded in a form that can be compared and replayed. The Lab scores a change to a workflow against the stored feedback.
3. **Each role gets the model its step needs.** An agent turn runs as a role, such as a builder or a critic, and Loom picks the model per role, not per session. A frontier model plans and judges where the work needs it; narrow open-source models do the routine steps at a fraction of the cost, and can run inside the cluster so the data stays there too. Because every run is recorded, a team can compare a cheaper model with a frontier one on the same work before it switches.
4. **Checks keep up with production.** The cheapest check goes first: a program, then a classifier, then a person. Gates sit early, at the plan and at each vertical slice. Budgets cap every loop, and an approved gate seals what it approved. The rules are in "Forward pressure and back pressure".

### One run, two people

Anna and Ben are members of one project. Anna holds the project role architect. The workflow is the software factory, which takes a feature from a plan to a signed pull request.

1. Ben starts a run with a feature request. The workflow fixes what follows: a plan, the plan gate, then each vertical slice built and checked, then the pull request.
2. An agent turn writes the plan. The project requires the plan gate, and the gate goes to the architect. It does not go to Ben, who started the run.
3. Anna answers two days later. The run waited and held no session. Anna's approval seals the plan, and the run records who gave it.
4. A builder role builds the first slice, on the model that the role names. A program checks the slice first: the build and the tests.
5. The gate on each slice is optional. Ben's profile asks for it, so it goes to Ben. Anna's profile does not, so Anna is not asked. If nobody asked, a program or a classifier would decide.
6. Ben sends one slice back with a correction. The correction is stored as feedback on that slice.
7. The run ends in a signed pull request. It holds what Anna and Ben approved, because an approved gate seals its artifacts.
8. A week later, a colleague starts a run for another feature. Its builder role has Ben's correction in its context, through recall.

Nobody watched a session, and nobody reviewed 2,000 lines at the end. Milestone 12 shows a run like this one (`docs/roadmap.md`).

### What starts a run

**Automations** and manual runs from the Catalog are the core ways of working with Loom. An automation runs a workflow on a schedule or on an event. A person can also start a workflow by hand from the Catalog. Long-lived looping agents live outside `loom-engine`, in a separate system.

Every execution of a workflow is a **run**, whatever started it. The project lists them, filtered by workflow, by what started them and by state, and a run is where people answer its gates and give feedback.

### Views

A project also lets **users** and workflow runs build **views** (dashboards) for a specific purpose. A view shows data produced by workflow runs, or streamed from another source.

Example: a view that summarises every customer and the health of our services for each of them, like a status page. The same view also lists the current CVEs, each analysed and scored against our context: CVE "x7832" is CRITICAL because one of the customers runs software that it affects.

### Where Loom runs

Loom puts open-source and self-developed software together into one platform that runs on Kubernetes. It is self-hostable, so the data stays with the team that owns it.

Loom runs workflows across multiple projects (tenants). Each project owns its data: meeting notes, chat history, architecture and program design documents, agent reports and reviews, operational logs and metrics. A project can share data with another project.

## Forward pressure and back pressure

AI raises how fast software is produced far more than how fast it is checked. In telemetry from over 10,000 developers, teams with high AI adoption merged 98% more pull requests, and pull request review time rose 91% ([Faros AI](https://www.faros.ai/blog/ai-productivity-paradox-report-2025), 2025, a vendor's own report). Loom's gates, budgets and levels of involvement exist to keep the two in balance.

- **Forward pressure** is everything that pushes output forward: the code, plans and documents produced per hour. AI raises it sharply. An agent writes in minutes what took a person a day, several agents run at once, and an automation needs nobody to start it.
- **Back pressure** is everything that pushes back on output before it is accepted: a compiler, a test, a budget, a review, a critique of the design. The term comes from flow control, where a consumer that cannot keep up makes the producer slow down ([Reactive Manifesto](https://www.reactivemanifesto.org/glossary#Back-Pressure)). Here the consumer is whatever has to absorb the output: the test suite, the existing design, the reviewers, and the team's understanding of its own system. In AI coding the term mostly refers to the automated checks that make an agent correct itself: build systems, compilers, types, tests and linters ([Moss](https://banay.me/dont-waste-your-backpressure/); [Geoffrey Huntley](https://ghuntley.com/pressure/); [Lucas F. Costa](https://lucasfcosta.com/blog/backpressure-is-all-you-need/)). Loom uses it for the whole range, up to a person's judgement.
- **Slop** is output that was accepted without being checked against what was wanted. It builds up whenever forward pressure is higher than back pressure. Dex Horthy's account is that the industry tried not reading code for six months, and it produced slop that had to be ripped out ([summary](https://rajrajhans.com/bookmarks/300/) of his talk ["Everything We Got Wrong About Research-Plan-Implement"](https://www.youtube.com/watch?v=YwZR6tc7qYg); `ai-platform/research/software-factory-playbook/`).

Loom does not try to produce less. It makes back pressure keep up, by five rules:

1. **The cheapest check goes first.** A program decides before a classifier, and a classifier before a person. A person's attention is the scarcest resource, so it is not spent on what a machine can catch ([Moss](https://banay.me/dont-waste-your-backpressure/)). When machines produce more code than engineers can read closely, a person's approval becomes what one consultant calls "theater approval" ([IEEE Spectrum](https://spectrum.ieee.org/ai-code-review-software-engineers)). That approval is slop with a signature.
2. **Early checks beat late ones.** A wrong plan costs one comment. A wrong pull request costs a rewrite. The software factory has gates at the plan and at each vertical slice, because checking a small slice and re-steering is far cheaper than reviewing 2,000 lines at the end (`ai-platform/research/software-factory-playbook/dex-horthy-four-layers.md`).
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

Each person sets their level in their profile and can change it. The project sets the minimum: the gates that a project role must always answer.

## Roadmap

v1 is twelve milestones, and each builds on the one before it. Milestones 1 to 9 build Loom for one person on one machine and form the MVP target. Milestones 10 to 12 build the platform, and they start only when the owner says that the first nine are complete enough and work. What each one contains, and when it is done, is in `docs/roadmap.md`.

1. **MVP:** shows that the kernel works and that a structured workflow beats free-form prompting.
2. **Feedback:** shows that what people say about a result makes the next run better.
3. **Modular workflow manifests:** splits workflows into CUE-validated JSON manifests and standalone per-step Dagger modules.
4. **Artifacts:** shows that Loom knows every thing that a run takes in or gives out, in whatever place it is kept.
5. **Second workflow:** shows that the kernel is general.
6. **Recall verification:** shows that feedback and recall work as designed before part two starts.
7. **Self-improving workflows and the Lab:** shows that workflows compose rigid and flexible paths, rewrite themselves from feedback, and pass offline Lab checks before release.
8. **Teams:** shows that several people can work in one project.
9. **Automations and views:** shows that Loom does routine work on its own and shows the results.

Other runners, the model router and chat come after v1.

Loom does not replace coding agents for free-form work. It runs structured work.

## Core concepts

| Concept | What it is |
|---|---|
| Workflow | A folder holding a JSON manifest (`workflow.json`) and optional local step modules. It declares states, transitions and budgets. Every path is known before a run starts; only the number of child runs varies. |
| Run | One running instance of a workflow: its current state, its artifacts, its parent and child runs. |
| Agent | An LLM-backed step in a workflow. Each agent step is a standalone Dagger module that takes a bundle and returns a step envelope with a closed outcome. |
| Step | One short unit of work in a state: an agent, a program, a nested workflow, or a gate. Where the workflow allows it, a person can take over an agent step. |
| Profile | How one person takes part in a project's workflows: which optional gates they answer, which steps they take over, how much detail they see, and what they are notified about. |
| Role | What an agent turn runs as: prompt parts, a fixed set of tools, a model, and who it may ask. |
| Project role | What a member holds in a project (owner, architect, reviewer). A gate that needs a person goes to a project role, not to a named person. |
| Gate | A decision with closed answers, made by a program, a classifier or a person. |
| Artifact | Anything a step produces (a directory, a report, a structured result), stored by digest. |
| Feedback | A verdict, rating, correction or comment on an artifact or one part of it, with who gave it. Disagreement carries a reason. |

## Components

### loom-engine

The workflow engine. A durable kernel decides **when** work happens, and Dagger does the **work**. Write tools, compose them into workflows, publish them as modules, build bigger workflows from those modules, repeat.

- **Kernel:** a Go service with a durable store (Postgres in a cluster, SQLite locally). It holds the state of every run, picks what runs next, and records every transition. A wait (for a person, child runs or an outside event) holds no Dagger session, so it can last for days and survives restarts. Every step is one short Dagger call that ends with one of a closed set of outcomes: done, ask, escalate, limit or invalid. Budgets cap every loop.
- **Gates:** every decision is a gate with closed answers. A program decides first, then a classifier above a confidence threshold, then a person. Some gates always go to a person (`never_delegate`). An approved gate seals the artifacts it approved; a later step that requires the seal does not run if they have changed.
- **Involvement:** a workflow declares where people can take part: optional gates (review each vertical slice) and steps a person can take over (write the scaffold). An optional gate goes to a person only when a profile or the project asks for it; otherwise its program or classifier decides. A step that a person takes over waits for them. They deliver the artifact the agent would have produced, through the same channel (a branch, a file), and the run continues with the same checks and outcomes. A person can also ask for a critique of a design or a change. A critique is a workflow like any other: a critic role returns findings or a redesign suggestion as an artifact, and changes nothing.
- **Sandbox:** each agent works on a snapshot copy of only the directories it is given. Model API keys stay in the Dagger engine and never enter a tool container. Locally, one Dagger engine serves the project. In a cluster, each run gets its own engine inside its own sandbox, which is the trust boundary. A role reaches the network only through the tools it is granted.
- **Playback:** every model response, and the workspace digest after every tool call, goes into the journal. A run can be inspected at any point, its workspace rewound to any tool call, and a run forked at any step and resumed with changed inputs. Programs declare side effects, and external tool calls are recorded, so a replay never acts on the outside world.
- **Insight:** the journal stays rows of Loom's own store (ADR 0006), with an entry before and after each model call (ADR 0021). `loom view` shows a run from it, live or as a replay (ADR 0020). An export of the journal to an OpenTelemetry backend, next to Dagger's own spans for every call and model step, is left for a later change. A run manifest makes runs comparable across projects.
- **Context-aware prompts:** the context for each turn is rebuilt from the record every time. Projects fill the named memory (architecture, charter) that roles declare, and each part records where it came from. The memory `recall` carries what the project's feedback has taught.
- **Tools:** written as Dagger modules or external (MCP). Each role has a fixed set of tools and a fixed list of who it may ask. **To look at:** reusing Claude Code's tools. Study how they work and what their interfaces are (names, parameters, results) before Loom writes more tools of its own. `search` already returns the result shape of Claude Code's WebSearch (`docs/milestones/1-mvp/decisions.md`).

### Hearsay and artifacts

Where Loom keeps what people and runs produce. Each store has one job. Which data goes where, and how fresh it must be, is in `docs/data.md`.

- **Journal:** every transition, model response and digest. Playback and the Lab read it. It lives with the kernel.
- **Artifact store:** directories, reports and raw sources, addressed by digest, in an OCI registry or S3.
- **Feedback store:** every feedback record exactly as given and never edited, attached to an artifact digest and the part it is about. It is the source of truth for feedback: Hearsay condenses it for recall, and the Lab scores against it.
- **Hearsay:** the project's knowledge of its decisions and the context around them. Sources arrive through connectors: gate verdicts (with who or what decided), Slack, meeting notes, documents and the comments people leave. A small model distills them when they are written; reads are structured lookups with no model involved. Every bundle served to an agent is filtered to what the person behind the run may see, and audited. Large artifacts go in as a document that links to the artifact store. Hearsay holds context about code, not the code itself; code lives in git.

Feedback matters most. It reaches the next runs in a project through recall, and the Lab scores changes to workflows, recall and context against it.

### loom-platform

The component in the cluster that runs loom-engine for many projects, collects the data and exposes it.

- **Projects and access:** each project is a tenant with its own data, members and remote cache, and each run has its own sandboxed Dagger engine. Members hold project roles (owner, architect, reviewer); a gate goes to a project role, not to a named person. A signed-in member who holds that project role answers it, and the run records who answered. A project shares data with another project only through an explicit grant.
- **Profiles:** each user says how they want to be involved: which optional gates they answer, which steps they take over, how much detail they see (a short plan, diagrams, a diff), and what they are notified about. The project sets the minimum: the gates that a project role must always answer. A profile can add involvement, but it never removes the minimum or loosens a `never_delegate` gate.
- **Catalog:** every versioned Source, Template and Workflow.
- **Automations:** workflows run on a schedule or on an event.
- **Triggers:** schedules, webhooks and platform events. A trigger starts a run, and the kernel advances it.
- **Lab (cross-project, after v1):** extends milestone 9's local Lab across projects. It selects recorded runs by workflow and version across projects, replays them from the start or from a fork at any step with one or more changes, repeats each variant, and scores the results against the feedback store.
- **Cost:** every run records tokens and cost, and each project has a budget.

### loom-frontend

The frontend rendering engine. It is separate so that future products can build on loom-platform and loom-frontend and reuse both.

It renders the gate cards a person answers and the steps they have taken over, feedback next to the part of an artifact it is about, the catalog, and views. A workflow step fills a view by picking a template and a region of it from the ones it is granted; it never arranges the layout.

The viewer of runs is not part of it. It shows the state, the journal and the replay of a run, and it lives in Loom as `loom view`, a page that the `loom` binary serves from its own store (ADR 0020).

## Risks

Found by comparing this design with the competition (`ai-platform/research/agent-workflow-platforms/report.md`), 2026-11-19. Each one lists what reduces it.

1. **The scope is larger than one builder.** v1 is three workflows, a platform on Kubernetes, a sandbox per run, Hearsay, a frontend and views. `docs/mvp.md` estimates 8 days for milestone 1 alone. What no rival offers (gates routed to a project role in a free edition, feedback that changes the next run, involvement per person) is also what a funded team can add in a quarter.
   - *Reduces it:* build first what no rival has, and borrow the rest (traces, cost tracking, sandbox isolation). Proposed, not yet in the roadmap: inside milestone 12, build profiles and the gates routed to a project role first, and show them to a second team before the sandboxes and Hearsay.
2. **Coding agents are gaining what Loom offers.** The problems "Routine work has no structure", "Nothing improves the loop" and "Every step pays frontier prices" are weaker than when they were first written. Claude Code, for one, now has scripted multi-agent workflows, scheduled runs, memory kept from corrections and a model per sub-agent. The competitor research did not cover these features. The two team problems still hold.
   - *Reduces it:* research this group next. Lead with what a coding agent's vendor is least likely to offer: gates shared by a team, self-hosting, and improvement measured on recorded runs.
3. **Feedback may not improve the next run, or the test may not show it.** It is the claim that matters most and has the least evidence. With 5 to 10 questions, a blind comparison detects only a large effect.
   - *Reduces it:* milestone 2 tests it straight after the MVP, against a pass mark set before the first run. Milestone 8 tests recall under realistic feedback and baselines before part two starts. If it fails, Loom's case rests on gates, involvement and self-hosting.
4. **Nobody but the owner has asked for involvement levels.** That no rival offers them can mean nobody built them, or that nobody wants them. No product in the competitor research lets each person choose, but the research did not search for this directly and did not cover app builders (`ai-platform/research/agent-workflow-platforms/report.md`).
   - *Reduces it:* ask two or three teams before milestone 12 builds profiles. Milestone 6 already tests the mechanism with one person.
5. **Loom depends on Dagger features that are in beta or untested.** Dagger v1 is a beta (`docs/mvp.md`, "Known weak spots"). Nobody has compared its agent loop with an established harness. Milestone 12 assumes a self-hosted remote cache, and an engine that can be stopped and restored with its run. Dagger v1 has no remote cache that can be self-hosted (see the note under milestone 12 in `docs/roadmap.md`). The engine restore has been read in source but never run (`ai-platform/research/dagger-substrate-sandboxing/report-engine-internals.md`).
   - *Reduces it:* milestone 6 compares the agent loop with a coding-agent harness, and the step envelope stays runner-neutral (`docs/loom-v1/runners.md`). Test the cache and the engine restore in a spike before milestone 12 starts.

## Open questions

The judge's review of kernel options (`ai-platform/research/durable-kernel-options/report.md`) had to assume answers to these. They are product decisions, not MVP work.

1. **Who operates Loom?** Assumed: a small team, with one person building the MVP.
2. **Is Loom also offered as a hosted service, or only self-hosted?** It affects which licences a dependency may have (for example Restate's BSL).
3. **Does the kernel ever run as several replicas?** Assumed: one kernel process through milestone 12. Restarts lose nothing, because waits hold no session.
4. **What happens when nobody answers a gate, or a person never finishes a step they took over?** No gate or taken-over step has a deadline, reminder or escalation, and "never answered" has no closed outcome.
5. **When several people ask for the same optional gate, who decides?** The first answer (as in Copilot Studio), or every one of them?
6. **Which milestone shows the two ends of involvement?** Milestone 6 tests two levels in between: approve the plan, and review each slice. No milestone runs the software factory with a person who only brings the idea, or with a person who takes over every build step and asks for a critique. Nothing yet measures whether back pressure lowers slop (the problem "Work is produced faster than it is checked").

