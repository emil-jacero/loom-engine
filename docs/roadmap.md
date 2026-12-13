# Loom roadmap

This file says in what order Loom is built. `docs/design.md` says what Loom is and why, and it defines the problems, components and terms named here.

Each milestone builds on the one before it. v1 is all nine milestones, in two parts.

- **Part one, milestones 1 to 7: Loom for one person (the MVP target).** `loom-engine` runs on one machine, for one person and one project. Milestone 1 built the initial kernel MVP (completed 2026-11-26), and part one as a whole is the MVP target before platform and team features begin. No milestone of this part builds anything for a team or for the platform.
- **Part two, milestones 8 and 9: the platform.** Several people work in one project, on loom-platform and loom-frontend. This part starts only when the owner says that part one is complete enough and works (owner, 2026-12-12).

## 1. MVP: one workflow that survives a wait

The records of this milestone are in `docs/milestones/1-mvp/`.

Shows that the kernel works and that a structured workflow beats free-form prompting.

- The kernel runs locally on SQLite, for one project, against a local Dagger engine.
- One workflow, deep research: scope the question, a plan gate, research the angles in parallel inside one step, write the report. A revised plan loops back to scope.
- One person answers the gate from the command line.
- Every step ends in one of the closed outcomes, and budgets cap every model call and the revise loop.
- The topology is written by hand as JSON. The workflow builder comes in milestone 5.
- The journal records every transition and model response. The report and its raw sources are stored by digest in a local directory.

**Done when** a run waits overnight at the plan gate, survives a restart of the kernel and the Dagger engine, and finishes. On 5 to 10 real questions, its reports also beat what one coding-agent prompt produces, judged blind against a pass mark set before the first run. The pass mark is strict enough that a workflow no better than the prompt would meet it about 1 time in 100: 9 wins of 10. On new questions, its reports are also judged against those of an existing deep-research harness (Claude Code's `/deep-research` workflow), because one prompt is a weak opponent. That comparison has to show parity, not a win. The rules are in `docs/milestones/1-mvp/questions.md`.

The order of work is in `docs/mvp.md`.

## 2. Feedback

The records of this milestone are in `docs/milestones/2-feedback/`.

Shows that what people say about a result makes the next run better. It comes straight after the MVP because it is the claim most likely to fail. It runs on one machine.

- The feedback system, from the command line: a person comments on, rates and corrects an artifact, or one part of it (a line, a section, an item). Agreeing takes one command; disagreeing takes a reason.
- Each workflow declares, per artifact type, which fields can be rated or corrected.
- The feedback store keeps every record exactly as given.
- Recall: a distillation workflow reads the feedback and writes lessons. It runs on a person's command, and only then (ADR 0012). The lessons are a project artifact with revisions, and a person can read and edit each revision. A run reads one revision through a slot, bound with a flag at its start (the spec `workflow-slots`). Hearsay takes over the distilling in milestone 8.
- The run manifest records which recall set and which slot contents each run used.
- The CVE workflow, `cve-severity` (`docs/milestones/2-feedback/recall-test.md`): a run gets one CVE with its id, its title and its text, and rates it as low, moderate, important or critical. Its cases come from the Red Hat security data, and code picked them. 100 teaching cases became public in the first half of 2026, and 500 test cases from July to October 2026. Recall is tested on it, and deep research has no part in the test.

**Done when** a correction of one run's answer changes the next answer, and on the test cases of the CVE workflow, runs with recall give the Red Hat severity more often than runs without it. Code counts both halves against the severities of the Red Hat security data. The first half holds when, on the teaching cases that got a correction, the runs with recall give the Red Hat severity more often. The pass mark is set before the first run and is as strict as the MVP's: runs with recall that are no better than runs without it would meet it about 1 time in 100. The change `cve-recall-test` sets the pass mark and the other rules of the experiment.

**What happened.** Both halves held on look 1 of 2026-12-04 (`docs/milestones/2-feedback/cve-look-1/result.md`). On the 500 test cases, runs with recall gave the Red Hat severity on 263 and runs without it on 213. Recall won 78 of the 106 cases on which the two passes differ, and the pass mark was 66 wins. On the 49 corrected teaching cases, runs with recall gave the Red Hat severity on 47 and runs without it on none. One change gives most of the gain: the role rates fewer flaws as low. The role still rates most of the important test cases as moderate.

A second test, the policy test, ran from 2026-12-08 to 2026-12-11 (`docs/milestones/2-feedback/policy-look-1/result.md`). An agent sorts public notices into four bins by a policy that it never sees. Each correction states the clause of the policy that decides the notice. On 500 new notices, runs without lessons got 134 right, and runs with the lessons got all 500 right. The test has no pass mark, and it is no part of the done-when.

**Closed on 2026-12-12, by the owner, with one question open.** The done-when held on the CVE test. The owner said on that day that no test so far proves that feedback and recall work as the design claims: the results of the policy test are too good. Each correction of the policy test hands the rule over, so the score after one round of corrections was 96%, and the test could only end close to 100% or broken. It shows that a stated correction reaches the next run and that the agent follows it. It does not show how recall does when the feedback is sparse, wrong or silent on the rule. The tests go on in milestone 6 (`docs/milestones/6-recall-verification/`). `docs/milestones/2-feedback/README.md` lists what is left open.

The experiment is the first Lab experiment, run by hand. The design of the feedback system is in `docs/loom-v1/feedback.md`.

## 3. Modular workflow manifests

The records of this milestone are in `docs/milestones/3-workflow-manifests/`.

Splits workflows out of monolithic Python modules into declarative workflow folders and standalone per-step Dagger modules (ADR 0018, ADR 0019).

- A workflow is a folder under `workflows/<name>/` holding `workflow.json` (`loom.workflow/v1`) and optional local step modules. A workflow resolves by path or short name under `LOOM_WORKFLOWS` (default `workflows`).
- The kernel embeds `internal/kernel/schema/workflow.cue` and validates every manifest in-process with `cuelang.org/go` before running Go graph checks (entry exists, targets exist, all steps reachable, and every cycle capped with `max_visits > 0`).
- Each `agent` step is a standalone Dagger module exposing the fixed entry function `run`. An optional `config` JSON object on a step passes unchanged into `bundle.config`.
- `loom check <workflow>` validates a workflow folder with no store write and no Dagger call, and runs over every workflow under `workflows/` in `scripts/check.sh`.
- At `loom start`, Loom resolves and pins local step modules and pinned remote Git refs (`@ref`), stores the combined digest in `module_digest`, and records per-step refs and digests in `loom.run.start`. Remote `agent` modules launch with `--allow-llm`.
- Milestone 3 ships in two changes: `add-workflow-manifests` adds the manifest engine, `loom check`, and `workflows/stub/`; `migrate-workflows-to-manifests` migrated `deep-research`, `recall`, `cve` and `tender` into `workflows/` and removed legacy `workflow()` loading.

**Done when** every workflow in the repo runs as a CUE-validated manifest folder under `workflows/` with standalone step modules, `loom check` passes on all of them in `scripts/check.sh`, and legacy `workflow()` loading is removed.

**Closed on 2026-12-13, by the owner.** Both changes are archived, and the done-when held on that day. The five workflows under `workflows/` (`cve`, `deep-research`, `recall`, `stub` and `tender`) are manifest folders, `loom check` finds all five valid in `scripts/check.sh`, and `loom` refuses a module that has only a `workflow()` function. One gap stays open: a run's digest leaves out the modules that a step reaches through a Dagger client, such as `modules/tools` (`docs/program-design.md`). The owner put off its fix on 2026-12-13. It matters for milestone 4, which records what each run used.

## 4. Artifacts

Shows that Loom knows every thing that a run takes in or gives out: what it is, where it is kept and where it came from.

Milestone 2 gave every artifact a name and a list of revisions (ADR 0011). Its content is a file in one local directory, and only what a step returns is an artifact. This milestone makes the artifact system general.

- The artifact system stands in front of the places where things are kept. It keeps track of each thing and of the facts about it. A storage kind keeps the thing itself.
- Every thing outside a workflow that a run names is an artifact, whether the run takes it in or gives it out. The system leaves no such thing out.
- Each artifact records facts about itself: when it was added, who or what added it, in which run or session, and more. The set of facts is open, so a storage kind or a workflow adds its own.
- Every artifact has revisions. Loom tracks each revision, and a person or a run chooses which revision to use.
- Each artifact has one URL. The URL differs from artifact to artifact, and it is the same for every revision of one artifact.
- The storage kinds of this milestone:
  - **Local file:** anything that a local filesystem holds. It is built first.
  - **URL:** a thing at an outside address.
  - **Git commit.**
  - **OCI:** any OCI artifact, such as a container image, a CUE module, an OPM module or an ORAS artifact.
- Two storage kinds come later. **S3**, general blob storage, comes with the platform in part two. **Web server**, which launches and hosts a working item such as the git commit of a frontend or a pull request, comes much later.
- **To settle in the first change:** what a revision holds when the thing lives outside Loom and changes there, such as a URL, a tag or a branch. An artifact never changes (principle 9), and a gate seals what it approved.

**Done when** every thing that a run of each workflow in the repo takes in or gives out is an artifact with a URL, its facts and its revisions; a person lists the artifacts of a run and starts a run on a chosen revision of one; and one set of commands reads an artifact of each of the four storage kinds.

## 5. Second workflow

Shows that the kernel is general.

- The software factory (feature to signed PR) runs on the same kernel.
- What both workflows need becomes a loom-engine primitive: `process` and nested `workflow` step kinds, child runs, seals and classifier deciders.
- A typed workflow builder replaces hand-written manifests. It is designed from both workflows and produces the same `workflow.json` format.
- The kernel calls Dagger through the Go SDK. It replaces the MVP's `dagger api call` subprocess (ADR 0001).
- Playback rewinds the workspace to any tool call, and can fork a run at a step and resume it with changed inputs.
- Programs declare side effects, and calls to external tools are recorded, so a replay never acts on the outside world.
- Workflows declare optional gates and steps a person can take over. Locally, the one person picks them when starting a run.
- The software factory declares its feedback fields, so a correction to a plan or a slice reaches its next run through recall.

**Done when** both workflows run on one kernel that contains no code specific to either, and one person runs the software factory at two levels of involvement (approve the plan only, and also review each vertical slice) without changing the workflow.

Two measurements are taken as well. Neither has to come out one way, but both have to exist:

1. **Cost:** one routine step of a recorded run is forked onto a small open model, and its results are scored blind against the original. This is the first test of the problem "Every step pays frontier prices".
2. **Agent loop:** the software factory's builder role, on Dagger's agent loop, and a coding-agent harness (Claude Code or Codex) fix the same seeded bug. People will compare the software factory with those harnesses. What follows from the result is in `docs/loom-v1/runners.md`.

## 6. Recall verification

The records of this milestone are in `docs/milestones/6-recall-verification/`.

Shows that feedback and recall work as designed, closing the open question from milestone 2 before part two starts.

- Picks up the open points left at the close of milestone 2 (`docs/milestones/2-feedback/README.md`).
- Runs automated experiments that test recall when feedback is sparse, noisy, skewed, changing or silent on the rule, and when the wanted answer goes against what the model does by itself.
- Compares distilled lessons against simpler baselines (no recall, raw corrections and retrieved past corrections) and an oracle upper bound at matched total token cost (worker plus distiller), so each experiment separates what the distiller adds from the ceiling of the worker.
- Separates automated mechanism verification (high N, covering rule induction, prior override and stale-rule cleanup) from human-feedback evaluation on the software factory from milestone 5. The experiment designs and their pass marks are open (`docs/milestones/6-recall-verification/verification-methods.md`).

**Done when** the verification experiments decided for this milestone meet the pass marks set before their first runs.

## 7. Self-improving workflows and the Lab

The records of this milestone are in `docs/milestones/7-workflow-lab/`.

Shows that workflows can hold both rigid and flexible paths, that Loom's out-of-loop learning system can rewrite workflows, skills, tools and prompts themselves, and that the Lab checks candidate changes offline before release. Loom focuses on the out-of-loop system for now (owner, 2026-12-13; terms in `GLOSSARY.md`). Design notes are in `docs/milestones/7-workflow-lab/design-notes.md`.

- **Composable, flexible workflows (`workflow.json`):** keeps the outer graph deterministic and bounded (`max_visits`), while supporting non-rigid workflows (such as the software factory) through bounded in-step autonomy, explicit detour sub-workflows, and declarative step files (prompts, guardrails, skills and checker scripts) behind a shared generic agent runner.
- **Out-of-loop workflow improvement:** uses an optimizer workflow to analyse decisions and feedback against reviewed runs and rewrite declarative workflow files without touching kernel code, validated by `loom check`. Keeps a full problem-attempt ledger (diagnosis, edit rationale, predicted outcome, observed outcome including failures, and model/version context) so later iterations do not oscillate.
- **The Lab (local, one person):** replays recorded runs from the start or from a fork at a step, runs candidate changes to workflows, recall or context offline within a cost budget, and keeps the diagnosis set strictly separate from the held-out validation set.
- **Release gating:** a winning workflow version reaches the workflow owner at a gate only when it beats the incumbent on held-out quality within the token and latency budget.

**Done when** an optimizer workflow proposes a declarative workflow change from stored feedback and journals, the Lab scores it offline against a held-out replay set and cost budget, an ablation verifies the problem-attempt ledger against stateless or harness-only editing, and a winning version ships through a release gate.

## 8. Teams

Part two, the platform. It does not start before the owner says that part one is complete enough and works.

Shows that several people can work in one project.

- loom-platform on Kubernetes, with Postgres.
- Each run gets its own Dagger engine, inside its own sandbox (a microVM or equivalent). The sandbox is the trust boundary, so runs in one project cannot reach each other. The engine is stopped while the run waits and its state is saved with the run.
- A self-hosted remote cache per project, so a new engine starts warm.
  - **To look into: Loom's own remote cache.** Dagger v1 has none that can be self-hosted (read in its source at `fcce0f8`, 2026-11-18). The engine has a client for Dagger Cloud's cache service (`engine/remotecache`), switched on by `_EXPERIMENTAL_DAGGER_REMOTE_CACHE_URL` and a Dagger Cloud engine token. The service is not in the repo. Its protocol is (`engine/remotecache/protocol`), so one route is a Loom service that speaks it. The protocol is experimental and can change with any release. Compare that route with a snapshot of one engine disk per project, from which each run's engine starts. A cold cache costs time, not correctness (`ai-platform/research/dagger-substrate-sandboxing/report-engine-internals.md`).
- Projects, members and project roles. A gate goes to a project role.
- Profiles: each person picks which optional gates they answer and which steps they take over, above the minimum the project sets. Gate cards in loom-frontend.
- loom-frontend shows feedback on the artifact, next to the part it is about.
- Hearsay records gate verdicts as decisions, supplies context for the next turn, and takes over condensing feedback into recall.

**Done when** two people in one project each get the part of a software factory run their profiles ask for (one approves only the plan, the other also reviews each vertical slice), an agent step uses a decision a person made in an earlier run, and two runs in one project execute in separate sandboxes with a shared warm cache.

## 9. Automations and views

Part two, the platform.

Shows that Loom does routine work on its own and shows the results. Long-lived looping agents live outside `loom-engine`, in a separate system.

- Catalog, Sources, Triggers and Automations.
- Views, filled by workflow runs and programs from templates.
- Cost per run and a budget per project.
- A third workflow, CVE triage, triggered by an automation. It takes in advisories from a Source as they arrive, scores each one, and keeps them in order in a view.
- Corrections to an advisory's severity go through the feedback system, each with its reason.

**Done when** CVE triage runs as an automation that scores each advisory as it arrives and stays within its project budget, its scored advisories appear in a view, and later runs use the corrections people made to earlier scores.

## After v1

- **Cross-project Lab:** extends milestone 7's local Lab to select recorded runs across projects in loom-platform and roll a winning workflow version out to a share of runs first.
- **Other runners:** Pi, or another harness, in a container behind the same step envelope, chosen per role. Extremely low priority; revisited only if Dagger's agent loop falls short. The design is in `docs/loom-v1/runners.md`.
- **Model router:** part of loom-platform, between every role and the models. It sends each request to a model suited to the task, balances load across providers and the project's own models, and keeps each project within its budget. A role names a model, or what it needs from one, and the router picks.
- **Chat:** a free-form session that uses Loom's tools and workflows.
- Users designing their own view layouts.
- The BI platform.
