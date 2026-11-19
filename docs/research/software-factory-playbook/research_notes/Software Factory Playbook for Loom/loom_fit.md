# Software Factory Playbook for Loom: fit with Loom, Osmia and Hearsay

Scope: local files only, plus the gist `SKILL.md` (fetched with `gh gist view 88890d7e0eeefa5a8738bbe9fd5e20b8 -f SKILL.md`, 168 lines). Paths are absolute under `/home/emil/dev/ai-platform/` unless noted. Line numbers for `.md`/`.cue` files are file lines. The HTML reports are cited by section name, because their line numbers mean nothing after rendering.

**Read this first:** this is not the first time the playbook has been mapped onto Loom. Three things already exist:
1. `IDEA.md:40` names the gist as the basis of a planned flow, "Approved epic to feature branch" (Architecture refine, then Program Design refine, then vertical slices, then a final swarm review, each with optional user approval).
2. `loom-framework-tasks.md:102` links the gist from the task to inject "Architecture design documentation" and "Program design documentation" into the prompt layers.
3. A full analysis, "Loops of Loops" (6 Nov 2026, revision 5), mapped the playbook into a three-phase Design / Implementation / Delivery workflow with an alignment table. It is in `loom-framework-v0/docs/archive/loops-of-loops/report.md`, and the copy at `/home/emil/dev/osmia/loom-framework/docs/archive/loops-of-loops/report.md` is identical (`diff -q` was clean). The archive README marks it superseded and frozen (`loom-framework-v0/docs/archive/README.md:3-10`).

So the real question is less "should Loom adopt this" and more "what from this, and from that earlier mapping, survives into v1, where machines are Dagger modules and Osmia is the reference factory".

---

## 1. What Loom is, and does it already have gates, phases, state machines, approval steps and design docs?

### Takeaway
Yes, and they are enforced rather than requested in a prompt. Loom v0 (CUE) has a first-class `#Gate` decided by a person, a classifier or a program. Loom v1 (proposed, not built) is a durable Go state-machine kernel that runs Dagger module steps, with gates, seals and closed outcomes. Osmia, the reference software factory, already runs a feature state machine with an architect-drafted spec and slices, an adversarial committee, a ratify gate that seals the spec, per-unit build/check/review loops and an owner-only delivery gate. What Loom lacks is mostly *content*: product framing (Gate 1) and program design (Gate 3) as artifacts. It does not lack *mechanism*.

### Cited Findings
**What Loom is**
- Loom is a platform package on Kubernetes. It orchestrates workflows across projects and manages project data, and the data explicitly includes "architectural design documentation, program design documentation, agent reports, agent reviews" — [loom-engine/docs/design.md:9-10](/home/emil/dev/ai-platform/loom-engine/docs/design.md)
- loom-framework is "the workflow execution engine that is built on top of Dagger": "the more opinionated agent harness and execution engine on top of" Dagger, with Sandbox, Playback, Insight, Context-aware prompts and Tools — [loom-engine/docs/design.md:18-28](/home/emil/dev/ai-platform/loom-engine/docs/design.md)
- A flow "defines prompts, skills, tools, gates, etc." and ships as a versioned OCI artifact. Flows aim to be "more deterministic than if we just let AI do whatever it wanted" — [IDEA.md:36,45](/home/emil/dev/ai-platform/IDEA.md)
- Loom v1 design: "A kernel owns time. Dagger owns work." The kernel is a Go service with a durable store. Each working state is one short Dagger call, and "while an item waits for a person or for its child items, nothing holds a Dagger session open." Status: proposal, nothing built or run — [loom-engine/docs/research/loom-v1/report.html, Overview](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- v1 has seven primitives: Machine, Item, Step, Outcome (done/ask/escalate/limit/invalid), Role, Gate (closed answers, a decider chain of program, then classifier above a threshold, then person; the view; the artifacts it seals) and Bundle (context rebuilt from the record each turn) — [loom-framework-v1 report, "Seven primitives"](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- The durability rule: "Make it a machine state" for anything that can wait on a person or the outside world (plan approval is the example). "Write it as code inside a step" for anything short — [loom-framework-v1 report, "One rule decides where durability starts"](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- Seal: "When a gate approves, it records the digests of the artifacts it approved. A later state can declare requires: sealed("plan"), and the kernel refuses to run it if that digest has changed." — [loom-framework-v1 report, "Two Osmia ideas"](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- `loom check` in v1 verifies "every outcome has a transition, every terminal state is reachable… a gate writes every seal that a state requires" — [loom-framework-v1 report, "What this gives you"](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- The user profile "overrides each gate's decider chain and the view a person sees. It can never loosen a never_delegate gate." — [loom-framework-v1 report, "Generalizing"](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- The v1 report's software-factory machine column: items "feature → units (spawned from plan.slices, with dependencies)". Roles: chief, architect, committee (3 perspectives), mason. Gates: "ratify (seals the spec), unit review, delivery (never handed off)" — [loom-framework-v1 report, machine-package table](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)

**v0 gates (CUE prototype)**
- `#Gate` is "a point in a run where something decides whether the run goes on". `by!: "person" | "classifier" | "program"`, `answers` defaults to `["approved","changes"]` and `pass` to `["approved"]` — [loom-framework-v0/schema/gate.cue:9-89](/home/emil/dev/ai-platform/loom-framework-v0/schema/gate.cue)
- The v0 flow `build_from_plan` is already a playbook-shaped flow. A `size` classifier gate sorts the plan into `fits`/`too-big` (line 48-55). `spec-ok` is a `block.#PersonReviewed` loop that asks "Is this what should be built?" (line 60-64). `prepare` writes tests and docs in parallel from the spec (line 74-78). A `#BuildVote` classifier gate votes on spec plus both diffs (line 15-19) — [loom-framework-v0/flow/flows/build_from_plan.cue](/home/emil/dev/ai-platform/loom-framework-v0/flow/flows/build_from_plan.cue)
- The person review surface can be Plannotator (`--review-with plannotator`) — [loom-framework-v0/examples/build-from-plan/run.sh:8-11](/home/emil/dev/ai-platform/loom-framework-v0/examples/build-from-plan/run.sh); [loom-framework-v0/GLOSSARY.md:209](/home/emil/dev/ai-platform/loom-framework-v0/GLOSSARY.md)
- v0 ADR 0014: "A run does not resume… Every end is final." — [loom-framework-v0/docs/adr/0014-a-run-does-not-resume.md:1-12](/home/emil/dev/ai-platform/loom-framework-v0/docs/adr/0014-a-run-does-not-resume.md). Also tasked as removing `loom run --resume` — [loom-framework-tasks.md:81-84](/home/emil/dev/ai-platform/loom-framework-tasks.md)
- An open task: "Design a way to express the amount of autonomy a #Flow shall have… How much of the flow different gates should be decided by person vs classifier?… Should it be a simple max 200 word plan? diagrams? code snippets? a pure git diff?" — [loom-framework-tasks.md:46-53](/home/emil/dev/ai-platform/loom-framework-tasks.md)

**Osmia (the software factory) and Hearsay (memory)**
- The Osmia feature states are handed → sketched → in-shed → ratified → building → assembled → delivered. The architect drafts, the committee debates, masons and reviewers build, and there is a final review. The ratify gate is owner or Jev, and the approve gate is owner only. "Osmia never merges." — [research/osmia-hearsay-architecture/report.html, "From handin to merged PR"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html) (citing Osmia README.md:31-43, docs/architecture.md:111, docs/design.md §5.1)
- Osmia: "A Go state machine drives every transition. Models only work inside a turn." — [osmia-hearsay report, Overview](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- The architect "Drafts the spec, graph, slices and plans… Write code: never". The committee is "One role with three prompts. In the shed, adversaries of the spec and plan. On a unit, the reviewer. At the end, one reads the whole branch against the spec's intent and the charter." — [osmia-hearsay report, Roles table](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html) (docs/design.md §2.2)
- "The spec says what must be true when the feature is done, as numbered acceptance criteria that reviewers can cite. It is not a description of the codebase." The shed is bounded by `shed.max_rounds = 3` — [osmia-hearsay report, "Drafted and debated"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- The seal is "the pair of the upstream main commit and the spec's hash recorded at ratification". The mason bundle refuses a spec whose hash differs from the seal (`ErrStaleSpec`). "An approved amendment re-seals the spec." — [osmia-hearsay report, "Why the stale-spec guard exists"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html) (internal/bundle/mason.go:87-190)
- The unit loop runs planned → ready → implementing → checking → reviewing → approved → merged, with bounces up to `max_bounces` (default 3) and waiting/contested overlays — [osmia-hearsay report, "The unit loop"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- Jev auto-decides a gated card when confidence ≥ `jev.decision_threshold` (0.9). "Delivery approval, charter amendments and anything needing your own words are never put to Jev." "Confidence comes from the answer's distribution and is not a verified probability." — [osmia-hearsay report, "Gates: inbox cards and Jev"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- Osmia state lives in SQLite traces outside the repo: "No factory state is ever committed to the target repository. The repo sees a feature branch and a PR under your name." "Every document is a revision… You edit the charter, spec and plan through osmia edit or the web UI, never as files." — [osmia-hearsay report, "Persistence and the loop guard"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- Hearsay's best fit for "A conclusion agents should act on" is "A decision with outcome, rationale, rejected options and decider". Hearsay is "not a general file store" — [osmia-hearsay report, Hearsay station 1](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- The Osmia architect "has no repo copy, no search and only a paged file reader" — [research/graphify/report.html, summary](/home/emil/dev/ai-platform/research/graphify/report.html)

**Design docs / canvas rule**
- The design canvas "must show what the system is, not how it was decided… the decision record lives in loom-platform-tasks.md and loom-framework-tasks.md" — [user memory: canvas-shows-design-not-decisions.md](/home/emil/.claude/projects/-var-home-emil-dev-ai-platform/memory/canvas-shows-design-not-decisions.md)
- The platform plans "the object a gate shows a person (a plan, a spec, a report to approve) is published when the gate opens, so a Needs you item always points at a stored artifact". "Plan, spec and similar documents are artifacts. A diff is not." — [loom-platform-tasks.md:80,86](/home/emil/dev/ai-platform/loom-platform-tasks.md) (V0 material, per memory)
- Gate verdicts and corrections "are the labels the Lab scores against. They must be first class in the manifest" — [loom-framework-tasks.md:160-161](/home/emil/dev/ai-platform/loom-framework-tasks.md)

### Inferences
- Loom already does better than the playbook on its own stated weakness. The earlier analysis put it this way: "the gates are prose instructions. No tool blocks code before approval, and the agent writes its own status file. A gate holds only if the model obeys it." ([loops-of-loops/report.md:202](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/report.md)). In v1, a state with `requires: sealed(...)` cannot run, and the agent does not write its own approval. That structural gap is the main reason to treat the playbook as content and heuristics, not as an execution model.
- Osmia already covers Gate 2 (spec and plan), half of Gate 4 (slices into units with dependencies, built one unit at a time with checks and review) and backtracking (amendments re-seal). What it visibly lacks: (a) a product-framing artifact before the architect drafts, and (b) a program-design artifact, since the spec is deliberately "not a description of the codebase". I did not open the Osmia design doc to confirm (a). It is inferred from the stations, which go straight from "Handed" to "architect drafts".

### Gaps
- I did not read Osmia's own `docs/design.md` to confirm whether the "sketched" state or the chief's brief contains anything like a problem statement or success metric. Only the local report was read, and the Osmia clone under `/home/emil/dev/osmia/` holds only `loom-framework`.
- I did not confirm whether Osmia's slice plan has an ordering rule such as "slice 1 is a tracer bullet". The report mentions slices with dependencies, not tracer ordering.
- `loops-of-loops/decisions.md` and `conflicts.md` were only skimmed for gate rulings.

---

## 2. Mapping each gate, the status file, the compaction rule and vertical slicing onto Loom/Osmia

### Takeaway
The playbook maps almost one-to-one onto a v1 machine. Each gate becomes a gate state with a seal, `00-status.md` becomes the kernel's item store and journal, and the compaction rule is already built in because the Bundle is rebuilt from the record every turn. Loom is stronger on enforcement, backtracking and context. The playbook is stronger on two artifacts Loom does not yet produce (product framing and program design) and on the tracer-bullet ordering rule. The direct conflicts are the in-repo `docs/plans/` folder, approval after every slice, and "explicit user approval at every gate" versus Loom's configurable autonomy.

### Cited Findings (mapping table, built from the sources below)

| Playbook element | Loom v1 / Osmia equivalent | Verdict |
|---|---|---|
| Gate 1 Product (problem, success metric, launch post, HTML mockups, no tech) | No Osmia state for this; it goes from handed straight to architect. Loops-of-Loops "Frame" step: "Problem, launch post, success number, an example of use… Ends with kill or go" | Gap in Osmia; the earlier design already adapted it |
| Gate 2 Architecture (fit, endpoints, data, flow, external) | Osmia architect drafts spec + graph + plan; committee shed; ratify gate seals spec | Loom stronger (adversarial shed, seal); but Osmia architect cannot search the repo |
| Gate 3 Program Design (files, signatures, call stack, test plan, least-confident list) | None in Osmia: spec is acceptance criteria, "not a description of the codebase". Loops-of-Loops "Specify": "signatures at repo contracts, acceptance lines and its least confident decisions" | Real gap; playbook is the improvement |
| Gate 4 slice plan + tracer bullet | Osmia `plan.slices` → units with dependencies; v1 `spawn … over="plan.slices"` | Mechanism exists; tracer-bullet ordering rule is not evidenced |
| Approval protocol ("Approve Gate N, or what should change?", only clear yes passes) | Gate with closed answers (`approve`/`revise`), decider chain, Plannotator surface, Jev ≥0.9 | Loom stronger and configurable; conflicts with "always human" |
| Backtracking (reopen earlier gate) | Osmia amendments re-seal; v1 transitions back with `max_visits`; seal blocks stale downstream | Loom stronger (mechanical) |
| `00-status.md` | Kernel item store + journal; Osmia SQLite trace, revisioned documents | Reject as file; Loom already better |
| Resume rule | v1: every turn rebuilt from the record; v0: run does not resume (ADR 0014) | Loom's v1 kernel subsumes it |
| Compact at every boundary ("dumb zone") | Bundle rebuilt fresh each turn; budgets (`max_api_calls`) | Mostly subsumed; residual risk inside long turns |
| After every slice: prove it, check it off, ask "continue or re-steer?" | Osmia: checks + reviewer per unit; owner sees only delivery. Loops-of-Loops: "One re-steer after slice 1 replaces approval after every slice" | Adapt; per-slice human approval rejected earlier |
| Real tests only (a test must be able to fail) | v0 writes tests before build from spec; Loops-of-Loops "blind test agents… a lock on spec and tests" | Loom intends stronger; can be made mechanical |
| ADRs / `docs/external/` | Hearsay decisions with rejected options + decider; Osmia charter | Adapt into Hearsay/charter |

- Gate 2 template and the rule "Read the relevant existing code before writing this doc — never design against an imagined codebase" — [gist SKILL.md:92-113](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8)
- Gate 3 is "the decisions the agent would otherwise make silently mid-implementation", with sections Files, Types & signatures ("NO implementation bodies… read these in seconds and say 'right' or 'wrong'"), Call stack, Test plan and Least confident decisions — [gist SKILL.md:117-139](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8)
- Slice 1 is a tracer bullet ("a mocked/hardcoded endpoint and a stubbed UI… wired end to end"), slice 2 is the real happy path, and slice 3+ adds one capability each. Horizontal building is banned — [gist SKILL.md:143-152](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8)
- After every slice: prove it works, check it off in `00-status.md`, ask "Continue to slice N+1, or re-steer?" — [gist SKILL.md:154-158](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8)
- Compaction rule: "At the end of every gate and every slice, make sure the docs contain everything decided — nothing important may exist only in chat… a new session must be able to continue from the docs alone" — [gist SKILL.md:162](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8). The "dumb zone" framing is from the gist README as summarized in [loops-of-loops/report.md:198](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/report.md)
- Status file and resume rule: "Create `00-status.md` first… Update it at every gate approval and every slice completion." Resume reads every doc in the folder and continues from the first unapproved gate — [gist SKILL.md:36-54](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8)
- Real tests: "Never write a test that passes against the pre-change code… Never comment out, skip, or weaken a test" — [gist SKILL.md:164](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8)
- Bundle: "The context for one turn, rebuilt from the record every time, each part with a ref and a digest". The kernel rule: "Context is rebuilt from the record on every turn, and each part records where it came from." — [loom-framework-v1 report, primitives and "Generalizing"](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- Osmia bundle: "read-only, built fresh from the trace each time… nothing is cached between calls" — [osmia-hearsay report, "The bundle"](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- Open v1 risk: "Keeping a conversation across a long wait is unsolved… A role that keeps one conversation across a two-day wait (Osmia's mason after an ask) needs either a harness whose session file you snapshot, or replaying the history as text" — [loom-framework-v1 report, Risks](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- Loops-of-Loops alignment verdicts. "Same: Decide before code, gate order, vertical slices, tracer bullet first, stop and reopen." "Stronger than Dex: Blind test agents, a lock on spec and tests, spikes on the real system, cross-repo compatibility, review that scales with risk." "Adapted: Gate 3 keeps signatures at repo contracts and the least confident list. The code agent's list of structural choices covers the rest after the code exists." "Different on purpose: One re-steer after slice 1 replaces approval after every slice. An example of use replaces HTML mockups on systems with few screens. One design document with per-repo changes replaces the single plans folder." — [loops-of-loops/report.md:158-163](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/report.md)
- Loops-of-Loops slice planning asks the owner three questions: "What must slice 1 prove? Which slices need a release first, and which cannot be undone? Is any slice too large or too risky for an autonomous run?" It also adds a Feature gate "because slices can pass alone and fail together" — [loops-of-loops/report.md:102-133](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/report.md)
- Loops-of-Loops routes findings: "Wrong specification or design → Design, reopened → Always [human stop]". Code bug or bad test go to a new agent, with a human stop after three loops — [loops-of-loops/report.md:135-140](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/report.md)
- The Loom repo's own agent skills already carry tracer-bullet slicing: `to-tickets` breaks a plan "into a set of tracer-bullet tickets, each declaring its blocking edges" and makes "wide refactors… the exception to vertical slicing", sequenced as expand–contract. `tdd` bans horizontal slicing — [/home/emil/dev/osmia/loom-framework/.agents/skills/to-tickets/SKILL.md:3,9,40](/home/emil/dev/osmia/loom-framework/.agents/skills/to-tickets/SKILL.md); [tdd/SKILL.md:32](/home/emil/dev/osmia/loom-framework/.agents/skills/tdd/SKILL.md)
- Skip rule in the gist: trivial tweaks, an explicit "just vibe it", or throwaway code. If unsure, "ask once" — [gist SKILL.md:12-20](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8). The v0 equivalent is a `size` classifier gate with answers `fits`/`too-big` — [build_from_plan.cue:48-55](/home/emil/dev/ai-platform/loom-framework-v0/flow/flows/build_from_plan.cue)

### Inferences
- **Where Loom already does better:**
  - Enforcement: seal plus `requires`, and `loom check` proves every path.
  - Backtracking is a typed transition with a budget, not an honour-system "set the gate back to in progress".
  - Context hygiene: the per-turn Bundle makes "compact at every boundary" a property of the kernel, not a discipline the model follows.
  - Adversarial review: Osmia's three-perspective shed versus the playbook's single human reader.
  - Decider chains: Jev or a classifier for low-stakes gates, `never_delegate` for delivery.
- **Where the playbook improves on Loom/Osmia:**
  - Gate 3 Program Design has no counterpart in Osmia. Osmia's spec is acceptance criteria only, so file placement, signatures and call stacks are decided silently by the mason. This is exactly the failure the playbook names.
  - The "Least confident decisions" list is a cheap, high-signal prompt for where the human (or Jev) should spend attention.
  - Gate 1's launch-post test and single success metric give a kill-or-go check before the architect spends tokens. They also give the Lab a business-level metric that gate verdicts alone do not provide (`loom-platform-tasks.md:144` scores against gate verdicts and an AI judge).
  - Tracer-bullet ordering as an explicit, checkable rule on the slice plan.
- **Where it conflicts:**
  - `docs/plans/<feature>/` in the target repo conflicts with Osmia's "No factory state is ever committed to the target repository" and with Osmia's revisioned documents edited "never as files".
  - A model-written `00-status.md` duplicates the journal and can drift from it.
  - "Explicit user approval at every gate" and "after every slice" conflict with Loom's design goal of per-user autonomy profiles (`loom-framework-tasks.md:46-53`, `IDEA.md:91-96`) and with the Loops-of-Loops ruling of one re-steer after slice 1.
  - HTML mockups as throwaway files conflict with Loom routing gate objects through the artifact store (`loom-platform-tasks.md:80`). They would need to become artifacts.
- **The canvas rule** suits the Least-confident list and the options in each gate doc. These are decision material, so they belong in the gate's artifact, in Hearsay decisions (outcome, rationale, rejected options, decider) and in task files, never on the design canvas. The approved Gate 2/3 content (the design itself) is what a canvas may show.
- **Gate 2's "read the existing code first"** cannot be satisfied by Osmia's architect today, which has no repo copy and no search (Graphify report). Adding a Program Design gate makes this worse: signatures and file lists need code access. Either the architect gets read/search tools in that state, or Program Design is drafted by a role that holds a read-only workspace.

### Gaps
- No evidence was found locally on how often Osmia masons make "silent" structural decisions that a reviewer later bounces. That would measure Gate 3's value. Only PR #20 (a README line) exists as a completed run, per the Graphify report.
- I do not know whether Plannotator can render a signatures-only code block review in a useful way. The v0 notes say only that its output `{approved, feedback, annotations}` fits `#Verdict` ([loops-of-loops/decisions.md:87](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/decisions.md)).

---

## 3. Concrete recommendations: adopt, adapt, reject; as what; risks

### Takeaway
Lift the *artifacts and checks*, not the *process shell*. Concretely:
- Add a Program Design state (artifact type, gate, seal) to the v1 software-factory machine, between ratify and building.
- Add an optional Frame (Gate 1) state with a launch post and a success metric.
- Encode tracer-bullet ordering and "tests must fail on base" as program-gate checks.
- Reject `00-status.md`, the in-repo plans folder and mandatory per-slice human approval. The kernel, the seal and the autonomy profile already cover them better.
- Keep a thin Claude Code skill version for the "run Loom alongside Claude Code" use case, where no kernel exists.

### Cited Findings
- v1 machines declare gates with answers, deciders and seals, for example `.gate("plan", answers=["approve","revise"], deciders=["classifier>=0.9","owner"], seals=["plan"], …)`, and later states use `requires=["sealed:plan"]` — [loom-framework-v1 report, main.py sketch](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- "An artifact type is a plain Dagger object type". Typed submit tools come from function signatures (`Critic.submit(coverage, open_questions, summary) -> Assessment`) — [loom-framework-v1 report, tools/critic/main.py](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- The bundle has "named project slots (architecture, charter) that roles declare and the platform fills" — [loom-framework-v1 report, Build or reuse table](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html). The matching task asks to inject project architecture and program design docs into L0–L2 — [loom-framework-tasks.md:98-102](/home/emil/dev/ai-platform/loom-framework-tasks.md)
- Structured review output (summary, findings, recommendation, severity) is a wanted artifact shape — [loom-framework-tasks.md:7-8](/home/emil/dev/ai-platform/loom-framework-tasks.md). The platform starter templates include "question (a gate that needs an answer…)" and "review (findings with severity and a recommendation)" — [loom-platform-tasks.md:188](/home/emil/dev/ai-platform/loom-platform-tasks.md)
- A quality-of-life task asks to run the harness alongside Claude Code and to "Create a new SKILL that i can invoke after i have performed a task that i want to replicate and turn into a flow" — [loom-framework-tasks.md:40-44](/home/emil/dev/ai-platform/loom-framework-tasks.md)
- v1 risk: "Don't build the generic layer from one example… Build the software factory and deep research on the same kernel in v1. Promote something to a primitive only when both machines need it." — [loom-framework-v1 report, Risks](/home/emil/dev/ai-platform/loom-engine/docs/research/loom-v1/report.html)
- Jev confidence "is not a verified probability" — [osmia-hearsay report, Gates](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- Hearsay accepts only `owner`, `chief_of_staff` and `committee` as deciders. "A decision Jev made is never recorded as yours." — [osmia-hearsay report, Hearsay sources](/home/emil/dev/ai-platform/research/osmia-hearsay-architecture/report.html)
- Graphify "most likely cannot parse" loom-framework's ~291 CUE files — [graphify report, summary](/home/emil/dev/ai-platform/research/graphify/report.html)

### Inferences (recommendations; all are proposals, none tested)

**Adopt (lift as is, into machine content):**
1. **Program Design state + artifact type** in the v1 software-factory machine, after `ratify` and before `spawn units`.
   - As a Dagger object type `ProgramDesign {files: [FileIntent], signatures: [CodeBlock], call_stacks: [Flow], test_plan: [TestCase{name, asserts}], least_confident: [Decision{claim, why_unsure, alternative}]}`, submitted through a typed `submit` tool by the architect role.
   - Then a gate `program-design` with answers `approve|revise` and `seals=["program_design"]`. Mason states declare `requires=["sealed:spec","sealed:program_design"]`.
   - This fills Osmia's real gap and reuses the existing seal and stale-guard machinery without changing it.
   - The committee's shed can target the `least_confident` list first. That gives the adversaries a focus and bounds the shed.
2. **Least-confident decisions as a first-class field on every design gate artifact,** not only Gate 3. Route it three ways:
   - (a) The gate view shows it at the top. This also answers the open "what should the person be presented with" question in `loom-framework-tasks.md:48-53`.
   - (b) A non-empty list above some size, or a high-risk item, can block classifier/Jev delegation. This is a program decider in front of the classifier.
   - (c) On approval, each resolved item goes to Hearsay as a decision with rejected options and decider.
3. **Tracer-bullet ordering rule** as a program check on the slice plan: slice 1 must be marked `tracer: true` and depend on nothing. Plus the `to-tickets` expand–contract exception for wide refactors, which the repo already has. This is cheap as a `program` decider ahead of the plan gate.

**Adapt:**
4. **Gate 1 Product → an optional `frame` state** with a `Frame {problem, success_metric{name, how_measured}, launch_post, example_of_use, screens?}` artifact and a kill-or-go gate.
   - Use the Loops-of-Loops variant: an example of use instead of mandatory HTML mockups.
   - Mockups, where UI exists, become artifacts in the store, not repo files.
   - The success metric is also something the Lab can score against later.
   - Make the state skippable via the user profile and a size classifier (the v0 `size` gate pattern).
5. **"Real tests only" → a program gate, not a prompt rule:** run the unit's new tests against the base commit in a Dagger container and require that they fail (and pass on the candidate). This makes "a test that can't fail" mechanically detectable. It pairs with Loops-of-Loops' blind test agents (tests written from the sealed spec and program design without seeing code).
6. **Per-slice approval → profile-driven.** The default is one human re-steer after slice 1 (the tracer bullet), as already ruled in Loops-of-Loops. Later slices use Osmia's check + reviewer loop. A feature gate reviews the whole branch. Users who want the playbook's every-slice approval set it in their profile. It must never be below `never_delegate` on delivery.
7. **Program-design drift check:** after a unit lands, a program step compares implemented exported signatures against the sealed `signatures`. A mismatch is either an amendment (re-seal) or a bounce. This is harder for CUE than for Go/TS, and Graphify won't help with CUE.
8. **ADR / `docs/external/` habit → Hearsay decisions + Osmia charter.** Approved gate decisions that outlive the feature go to Hearsay. Durable project facts go to the charter, which the bundle already pushes into every turn.
9. **Claude Code skill (for the "alongside Claude Code" mode only).** Where no kernel runs, a slimmed skill with Gate 1–4 templates is reasonable. The templates should be generated from the same Dagger artifact types, so the skill and the machine do not drift. The skill should write to a scratch folder outside the target repo, or accept the repo folder only for solo work.

**Reject:**
10. `00-status.md` as state. The kernel item store and journal are the status, and a model-maintained mirror can only disagree with them. If a human-readable status is wanted, render it from the journal (this fits `loom-framework-tasks.md:11-13`, "render a #Flow + values in a human readable format").
11. `docs/plans/<feature>/` committed to the target repo, for Osmia and Loom machines. It conflicts with Osmia's no-factory-state-in-repo rule and the revisioned document store.
12. "Explicit user approval at every gate" as a hard rule. It conflicts with the autonomy-profile design and invites approval fatigue. Keep it as the *default profile* for new users instead.
13. The resume rule as written. In v1 every turn is rebuilt from the record. In v0 ADR 0014 removed resume on purpose.

**Risks:**
- **Ceremony on small work.** Four gates plus a shed is expensive for the "README line" class of change (Osmia's only completed run). The size classifier must be cheap and conservative. Measure gate overhead (tokens, wall time, human minutes) per feature in the Lab.
- **Rubber-stamp approval.** Four human gates per feature trains people to click approve, which hollows out the seal's meaning. The least-confident list is the mitigation, but only if it is short and specific.
- **Self-reported confidence is poorly calibrated.** Both the least-confident list and Jev's threshold rely on model self-assessment ("not a verified probability"). Don't use list emptiness alone to justify auto-ratify.
- **Program design requires code access** that the Osmia architect lacks. Without read/search tools, the signatures will be designed against "an imagined codebase", which the playbook itself warns against.
- **Over-generalising from one machine.** Per the v1 risk, keep Frame and Program Design as software-factory machine content. Promote only "an artifact with a least-confident list" or "a program decider before a classifier" to kernel primitives if deep research or CVE triage also needs them. Deep research plausibly does need the first: the critic's `open_questions` is the same shape.
- **Seal granularity.** Adding a second sealed artifact means an amendment to the spec may need to invalidate the program design too. The kernel needs a declared dependency (program_design derived from spec) or the stale guard will let a mason build against a program design written for an old spec.
- **Archived prior work.** The Loops-of-Loops mapping predates the v1 kernel and is frozen. Anyone acting on this should reconcile against it, or explicitly supersede it, rather than re-derive it.

### Gaps
- No measurements exist locally for any of this. Every benefit claim above is reasoned, not observed. The Loops-of-Loops report says the same about itself ([loops-of-loops/report.md:204](/home/emil/dev/ai-platform/loom-framework-v0/docs/archive/loops-of-loops/report.md)).
- Unverified: whether Dagger object types can be Env outputs directly (a v1 spike, "Typed outputs", 2 hours). The `ProgramDesign` artifact-type recommendation depends on it or on the `withJSONValueOutput` fallback.
- Unverified: how a signatures-only artifact renders in the gate view or Plannotator, and whether the "question"/"review" card templates in `loom-platform-tasks.md:188` can carry it.
- The gist's README (podcast background, "dumb zone" wording) was not fetched directly. It is cited via the archived summary.
