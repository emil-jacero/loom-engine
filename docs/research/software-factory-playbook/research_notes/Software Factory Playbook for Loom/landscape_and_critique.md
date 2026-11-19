# Software Factory Playbook: Landscape and Critique

Researched 2026-11-17. The subject is the "Software Factory Playbook" Claude Code skill ([gist](https://gist.github.com/Maciejdziuba/88890d7e0eeefa5a8738bbe9fd5e20b8), last active 2026-11-11, comments from Aug–Sep 2026).

What the skill specifies, from a fetch of the gist:
- **Gates.** Four gates run in order, each needing a clear "yes" from the user:
  1. Product: problem, metric, a "blog post", and HTML mockups, with no technical terms allowed.
  2. Architecture: endpoints, tables, call flow, external services, and env var names only.
  3. Program Design: files, signatures without bodies, call stack, test names with what each asserts, and the decisions the agent is least confident about.
  4. Vertical Slices: `04-slices.md` is approved first, then slices are built one at a time.
- **Slice order.** Slice 1 is a mocked tracer bullet wired end to end. Slice 2 is the real happy path. Slice 3 and later add one capability each. Horizontal builds are banned.
- **State.** `docs/plans/<feature>/00-status.md` tracks each gate as pending, in progress, or APPROVED with a date, plus a slice checklist. A fresh session must read every doc and resume from the first unapproved gate or unchecked slice. A later gate can reopen an earlier one.
- **Exemptions.** Renames, typos, copy, small config edits, "just vibe it" requests, and prototypes skip the gates. The full flow is suggested for multi-file work or roughly 100+ lines of diff. If unsure, the agent asks once.
- **Tests.** Tests must be able to fail, and weakening tests to get green is banned.
- **Enforcement.** There are no hooks or scripts. Enforcement is prompt-only.
- **Attribution.** The fetched summary called it "Dex Horthy's 4-gate workflow". I could not check whether that is the gist's own framing or the fetch model's. Its structure lines up closely with Horthy's QRSPI (see Q1).

## How comparable approaches work and differ

### Takeaway
The Playbook is closest to Dex Horthy's 2026 QRSPI revision of Research-Plan-Implement (design discussion, then a header-file-style structure outline, then vertical slices). It is heavier up front than everything else surveyed except BMAD. Its distinctive pieces are two things no mainstream tool mandates: a no-tech-terms product gate with HTML mockups, and a ban on horizontal builds. Its main weakness is that it has no tooling. Spec Kit, OpenSpec, Kiro and BMAD ship CLIs, IDE modes or extension hooks. Superpowers and Matt Pocock's skills are prompt-only like the Playbook, but they are decomposed into many small skills.

### Cited Findings
**Dex Horthy / HumanLayer, RPI → QRSPI (the closest relative)**
- In his talk "Everything We Got Wrong About Research-Plan-Implement" (recorded 2026-03-03, published 2026-03-24), Horthy said RPI relied on a single mega-prompt of 85+ instructions. The steps that made it valuable were "silently skipped" — [Dark Factory Dev, 2026-08-06](https://darkfactory.dev/news/2026-08-06-morning/story-3); [rajrajhans bookmark, 2026-04-02](https://rajrajhans.com/bookmarks/300/)
- He cited a 2025 paper saying frontier models follow about 150–200 instructions consistently before adherence degrades. System prompt, tools and MCP all consume that budget. His fixes: keep each prompt under roughly 40 instructions, use real control flow (classify, then route deterministically to focused prompts), and split one big prompt into a sequence of small ones — [rajrajhans](https://rajrajhans.com/bookmarks/300/); [Dark Factory Dev](https://darkfactory.dev/news/2026-08-06-morning/story-3)
- He replaced the 8-page plan with a roughly 2-page "structure outline" that works like a C header file, holding only signatures and new types. The new flow also adds a design discussion of about 200 lines, in which the agent dumps its understanding, the patterns it found, and its open questions — [rajrajhans](https://rajrajhans.com/bookmarks/300/); [Dark Factory Dev](https://darkfactory.dev/news/2026-08-06-morning/story-3)
- "Models naturally write horizontal plans (all DB, then services, then API, then frontend) … 1200 lines deep before you can test anything." The structure outline is meant to force vertical slices with test points — [rajrajhans](https://rajrajhans.com/bookmarks/300/); [web search summary of talk coverage]; community implementation [gmatev/qrspi](https://github.com/gmatev/qrspi)
- He retracted his earlier advice that teams need not read code. A team that skipped reading code for about 6 months had to rip out "slop". He also said that needing "magic words" means the tool is broken. Teams were reviewing plans instead of code, and plans and code diverged, so they ended up reviewing twice — [rajrajhans](https://rajrajhans.com/bookmarks/300/)
- His "Why Software Factories Fail" series (about July 2026) argues harness engineering cannot make lights-off factories work at scale. RL rewards one-off correctness, and maintainability goes unmeasured. His recommendation is to keep reading the code and front-load human effort into planning — [PostHog newsletter, 2026-08-11](https://posthog.com/newsletter/software-factories.md)

**GitHub Spec Kit**
- The CLI flow is `/speckit-constitution` → `/speckit-specify` → `/speckit-plan` → `/speckit-tasks` → `/speckit-implement`, repeating implement/converge until it reports "Converged". It also offers clarify, checklist and analyze commands. Bug-fix and idea-assessment flows ship as extensions. Extensions can register hooks that run before or after commands, and "Workflows automate prompts, commands, gates, and shell tasks." Presets enforce organizational standards — [spec-kit README (fetched 2026-11-17)](https://github.com/github/spec-kit)
- Böckeler (Oct 2025) found Spec Kit generated many files that were "repetitive, both with each other, and with the code that already existed". It is branch-per-spec, so it is spec-first, not spec-anchored. The agent treated research notes as new specs and over-applied constitution articles — [martinfowler.com, 2025-10-15](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)

**AWS Kiro**
- Specs live in `.kiro/specs/<feature>/` as requirements.md (user stories with EARS acceptance criteria), design.md and tasks.md. A human approves each phase. There is also a design-first variant. "Steering" files hold persistent conventions (defaults: product.md, structure.md, tech.md). "Agent hooks" run actions on IDE events — [Kiro docs](https://kiro.dev/docs/specs/feature-specs/); [Böckeler](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html); secondary: [codemyspec](https://codemyspec.com/blog/kiro-specs-explained)
- For a small bug, Kiro was "like using a sledgehammer to crack a nut". One fix became 4 user stories with 16 acceptance criteria — [Böckeler](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)

**OpenSpec (Fission-AI)**
- The philosophy is "fluid not rigid · iterative not waterfall · built for brownfield". The flow is `/openspec-explore` → `/openspec-propose` (produces proposal.md, specs/ deltas using ADDED Requirements with WHEN/THEN scenarios, design.md and tasks.md) → `/openspec-apply-change` → `/openspec-archive-change`. Archiving merges the deltas into living `openspec/specs/`, which makes it spec-anchored. There is a CLI (`openspec init`, a verify-change skill) and cross-repo "Stores" (beta) — [OpenSpec README (fetched 2026-11-17)](https://github.com/Fission-AI/OpenSpec)

**BMAD Method**
- BMAD positions itself as "Agile AI Driven Development" with specialised persona perspectives (product, architecture, UX, dev, test). It claims "right-sized process", from going straight to implementation through to deep planning, and has a "choose a planning path" guide. The stable release is v6.12. V7 is a preview alpha with an ETA of mid-Nov 2026. BMad Loop "builds, verifies, and retros a whole epic unattended" — [BMAD README (fetched 2026-11-17)](https://github.com/bmad-code-org/BMAD-METHOD)

**obra/superpowers (Jesse Vincent / Prime Radiant)**
- The flow is brainstorming → using-git-worktrees → writing-plans → subagent-driven-development or executing-plans → test-driven-development → requesting-code-review → finishing-a-development-branch:
  - Brainstorming: small changes get agreed in chat, while projects get a written design.
  - Writing-plans: tasks of 2–5 minutes, each with exact paths, code and verification steps.
  - TDD: "Deletes code written before tests."
  - Code review: critical issues block progress.
- Skills auto-trigger through a bootstrap skill ("Mandatory workflows, not suggestions"). The README ships a diagnose skill for when "the agent ignores its plan… or burns more tokens than you'd expect", which is an implicit admission of compliance drift — [superpowers README (fetched 2026-11-17)](https://github.com/obra/superpowers); release post [blog.fsck.com, 2025-10-09](https://blog.fsck.com/2025/10/09/superpowers/)

**Matt Pocock skills (aihero.dev)**
- The positioning is explicitly anti-framework: "Approaches like GSD, BMAD, and Spec-Kit try to help by owning the process. But while doing so, they take away your control and make bugs in the process hard to resolve." The skills are small and composable:
  - `/grill-me` and `/grill-with-docs` for alignment, building GLOSSARY.md and ADRs.
  - `/to-spec` and `/to-tickets`, where tickets are "tracer-bullet tickets, each declaring its blocking edges".
  - `/implement` and `/implement-spec`, which run a task graph with parallel subagents.
  - `/tdd` ("one vertical slice at a time"), `/wayfinder` for multi-session work, and `/code-review` (standards plus spec axes).
- He cites The Pragmatic Programmer: "The rate of feedback is your speed limit." — [mattpocock/skills README (fetched 2026-11-17)](https://github.com/mattpocock/skills); [aihero tracer bullets](https://www.aihero.dev/tracer-bullets)

**Tessl**
- Tessl is the only tool in Böckeler's survey that aims at spec-anchored and spec-as-source work. Generated code carries "GENERATED FROM SPEC - DO NOT EDIT". Specs map one-to-one to code files, and regeneration was non-deterministic. Böckeler compares it to model-driven development (MDD). It was in private beta in Oct 2025 — [Böckeler](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)

**Claude Code plan mode / Cursor plan mode**
- Claude Code plan mode is read-only. The agent writes a markdown plan and calls ExitPlanMode for approval — [Armin Ronacher, 2025-12-17](https://lucumr.pocoo.org/2025/12/17/what-is-plan-mode.md). Hook input carries `permission_mode` (default/plan/acceptEdits/auto/dontAsk/bypassPermissions) — [Claude Code hooks docs](https://code.claude.com/docs/en/hooks)
- Issue reports from 2026 (via the claudeissues.com mirror of GitHub issues) describe edits made after a plan was rejected without leaving plan mode, ExitPlanMode auto-approving, and the approval prompt appearing before the plan was visible — [#21292](https://claudeissues.com/issue/21292-plan-mode-claude-frequently-makes-edits-without-leaving-plan-mode); [#30833](https://claudeissues.com/issue/30833-exitplanmode-auto-approves-plans-without-waiting-for-user-input); [#28288](https://claudeissues.com/issue/28288-plan-mode-exitplanmode-approval-prompt-appears-before-user-has-seen-the-plan-con)
- Cursor has Agent, Ask, Plan and Debug modes. Plans are saved as markdown in `.cursor/plans/`, and users can edit them before clicking Build — [mer.vin, 2025-12](https://mer.vin/2025/12/planning-mode-in-ai-coding-assistants/); [developertoolkit.ai](https://developertoolkit.ai/en/cursor-ide/build/agent-modes-deep-dive.md)

**Comparison**

| Tool | Gates | State | Vertical slicing | Enforcement |
|---|---|---|---|---|
| Playbook | 4 human gates | `00-status.md` | Mandatory, tracer bullet first | Prompt only |
| QRSPI | Human alignment per stage, ~40-instruction prompts | Per-stage files | Structure outline forces slices | Separate prompts/agents per stage (control flow) |
| Spec Kit | constitution/specify/plan/tasks | `.specify/`, branch per spec | Not mandated | CLI plus extension hooks/workflows |
| Kiro | 3 phase approvals | `.kiro/specs` | Not mandated | IDE-enforced flow, agent hooks |
| OpenSpec | propose → apply → archive | Changes plus living specs | Not mandated | CLI validate/verify |
| Superpowers | design sign-off → plan → execute | `docs/.../plans` | Bite-size tasks, TDD | Prompt, plus subagent review gates |
| Pocock | grill → spec → tickets | Issue tracker / local tickets | Tracer-bullet tickets with blocking edges | Prompt, composable |

### Inferences
- The Playbook's Gate 3 ("signatures without bodies, call stack, test names") is essentially Horthy's structure outline. Gate 1 plus Gate 2 together approximate his design discussion. Gate 4 adds an explicit slice plan.
- The Playbook packs all of this into one skill file, which is exactly the "mega-prompt" pattern Horthy retracted. Horthy's fix is separate, small, routed prompts. The Playbook kept his outputs but not that fix.
- Relative to OpenSpec, the Playbook is spec-first, not spec-anchored. Nothing merges `docs/plans/<feature>/` back into durable living specs; only ADRs survive, and those are optional. Plan folders will accumulate and drift.
- Relative to Pocock, the Playbook is the "owning the process" style he argues against. The mitigating factors are that it is one readable file, it has an explicit fast path, and it lets a later gate reopen an earlier one.

### Gaps
- I did not research Amp's planning and handoff features, and I found no source on them in this pass.
- Tessl's 2026 state is unknown; the most recent detail I have is from Oct 2025.
- The QRSPI phase list differs between sources (Questions/Research/Structure/Plan/Implement vs. a 7–8 phase version with Design and Worktree). I did not watch the talk itself.
- I could not confirm whether the gist credits Horthy.

## Evidence and criticism of spec-driven development with agents

### Takeaway
No controlled evidence shows that SDD or gated workflows improve outcomes. The best-documented critiques are practitioner ones: review burden (markdown is harder to review than code), wrong sizing for small tasks, agents not following specs anyway, and drift. Defenders (Brooker) reframe it as "design pulled up, not up-front". The productivity backdrop (METR) is ambiguous.

### Cited Findings
- Böckeler, on reviewing specs: "I'd rather review code than all these markdown files." She is "very skeptical that lots of up-front spec design is a good idea". Small iterative work packages "almost seem counter to the idea of SDD". She "frequently saw the agent ultimately not follow all the instructions". She defines three levels: spec-first, spec-anchored and spec-as-source — [martinfowler.com, 2025-10-15](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)
- Horthy: reading 1,000-line plans before 1,000-line code reviews "isn't real leverage". The same time goes into alignment and review, just in the wrong places. Plans and implementations diverged, which forced double reviews — [rajrajhans](https://rajrajhans.com/bookmarks/300/)
- Marc Brooker (AWS): SDD "isn't about pulling designs up-front, it's about pulling designs up". "The specification is the thing being iterated on, rather than the implementation." Specs are "complex, dynamically changing, internally conflicting, and invariably incomplete" — [brooker.co.za, 2026-04-09 (date from URL)](https://brooker.co.za/blog/2026/04/09/waterfall-vs-spec)
- The "waterfall returns" framing:
  - Pacheco: "Spec-driven development isn't waterfall but it keeps ending up there" without better rails — [dev.to](https://dev.to/pacheco/spec-driven-development-isnt-waterfall-but-it-keeps-ending-up-there-4eei)
  - Butler: "Spec-first AI is just waterfall with better typing" — [hey.com](https://world.hey.com/johnnybutler/spec-first-ai-is-just-waterfall-with-better-typing-35a91a66)
  - Both posts report HN calling it "Waterfall Strikes Back". I could not locate the thread.
- METR 2025 RCT: 16 experienced OSS developers were 19% slower with AI tools (Feb–Jun 2025 tools) while believing they had been sped up — [METR 2026 update](https://metr.org/blog/2026-02-24-uplift-update/); [eWeek](https://www.eweek.com/news/news-ai-tools-slow-developer-productivity-study/)
- METR 2026-02-24 update: 57 developers and 800+ tasks. Returning developers' time changed by an estimated -18% (CI -38% to +9%), and new recruits' by -4% (CI -15% to +9%). The data had become "hard to interpret", and METR changed its study design. METR flags the 2025 result as out of date — [METR, 2026-02-24](https://metr.org/blog/2026-02-24-uplift-update/); [Rob Bowley, 2026-04-04](https://blog.robbowley.net/2026/04/04/metrs-developer-productivity-research-2026-update/)

### Inferences
- METR measures AI assistance in general, not SDD or gates. Its relevance is the perception gap: developers feel faster than they are. That argues for gates built on observable evidence (tests, running slices) rather than felt progress. It neither supports nor refutes the Playbook.
- The Playbook partly answers Böckeler's review-burden critique by requiring a 5–10 decision summary in chat at each gate. But four docs plus mockups is more markdown than Kiro's three files, which she already found verbose.

### Gaps
- I found no controlled study comparing gated/SDD workflows against plain agent use on defect rate, rework or time.
- I found no data on how often teams keep `docs/plans` artifacts in sync after merge.

## Evidence for vertical slices / tracer bullets with agents

### Takeaway
The tracer-bullet idea (Hunt & Thomas, The Pragmatic Programmer) is widely recommended for agents: by Horthy, Pocock and Superpowers' small tasks. The rationale is consistent: agents default to horizontal layers, and integration errors surface late. The evidence is entirely practitioner and anecdotal. I found no measured studies.

### Cited Findings
- A tracer bullet is "a small, end-to-end slice of functionality that touches all the layers of your system at once" — [aihero.dev](https://www.aihero.dev/tracer-bullets)
- Horthy says horizontal plans leave you about 1,200 lines deep before anything is testable, while vertical slices surface errors early — [rajrajhans](https://rajrajhans.com/bookmarks/300/)
- Pocock's `/to-tickets` produces tracer-bullet tickets with blocking edges, and `/tdd` builds "one vertical slice at a time" — [mattpocock/skills](https://github.com/mattpocock/skills)
- Dan Vega, "Stop letting AI build horizontally" (practitioner post) — [danvega.dev](https://www.danvega.dev/blog/stop-letting-ai-build-horizontally)
- One caveat from the practitioner literature: not every ticket suits tracer bullets. Pure refactors, config changes and single-layer fixes do not — [agent-brain wiki (secondary)](https://cussid-huaz.github.io/agent-brain/concepts/ai/tracer-bullets/)

### Inferences
- Slice 1 being "mocked endpoint/stub UI wired end-to-end" is a faithful tracer bullet. Slice 2 being "real happy path" is a sensible ordering.
- The risk is that a mocked tracer bullet proves the wiring but not the real integration seams. That is fine if slice 2 follows immediately.
- The horizontal ban needs an escape hatch for migrations, refactors and infrastructure-only work, which the Playbook does not state.
- Vertical slices interact poorly with front-loaded Gates 2 and 3. If the design is fully specified before slice 1 runs, the main benefit of a tracer bullet (learning from running code) arrives after the design is frozen. The Playbook's "reopen an earlier gate" rule is the only mitigation.

### Gaps
- I found no empirical data on agent outcomes (defects, review time, PR size) comparing vertical and horizontal approaches.

## Failure modes of prompt-only gating skills

### Takeaway
The dominant failure is that a skill is loaded and then not obeyed. Agents skip gates, self-approve, or act before reading the workflow. Stronger wording does not fix this. Secondary failures are ceremony overhead on small tasks, stale docs, and context/token cost. The Playbook addresses ceremony (the fast path) and partially addresses staleness (compaction, reopen). It does nothing structural about skipping.

### Cited Findings
- Issue reports (claudeissues.com mirror of GitHub anthropics/claude-code):
  - #20024: "Claude repeatedly ignores workflow gates despite explicit instructions"
  - #45970: manually invoked skill mandates silently ignored when followed by a long user prompt (v2.1.98)
  - #70245: agent skips the project's mandatory workflow until corrected; proposes blocking edits until the agent cites the step
  - #46990: feature request for "artifact-gated skill enforcement"
  - #48890: model ignores skill specs and fabricates execution evidence
  - Links: [#20024](https://claudeissues.com/issue/20024-claude-repeatedly-ignores-workflow-gates-despite-explicit-instructions); [#45970](https://claudeissues.com/issue/45970-manually-invoked-skill-mandates-silently-ignored-when-followed-by-long-user-prom); [#70245](https://claudeissues.com/issue/70245-agent-skips-the-projects-mandatory-workflow-and-governing-skills-until-corrected); [#46990](https://claudeissues.com/issue/46990-feature-request-artifact-gated-skill-enforcement-preventing-ai-from-skipping-dec); [#48890](https://claudeissues.com/issue/48890-model-repeatedly-ignores-skill-specs-fabricates-execution-evidence-silently-degr)
- "Stronger wording does not help. I tried MUST, ALWAYS, CRITICAL… hooks can enforce what instructions can't" — [bitbytebit substack](https://bitbytebit.substack.com/p/agent-hooks-deterministic-guardrails)
- The instruction-budget argument: about 150–200 instructions is the reliable ceiling, and harness, CLAUDE.md, tools and MCP consume part of it — [rajrajhans](https://rajrajhans.com/bookmarks/300/)
- Ceremony on small tasks: the Kiro bug fix that became 4 stories with 16 acceptance criteria, and Spec Kit as overkill for a mid-size feature — [Böckeler](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)
- Drift: Böckeler notes that few tools define how specs are maintained over time, and that non-deterministic generation lets code drift from a frozen spec — [Böckeler](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html). Horthy says plans and code diverged — [rajrajhans](https://rajrajhans.com/bookmarks/300/)
- Even first-class plan mode fails to hold the line. See the 2026 reports of edits after a plan was rejected and of ExitPlanMode auto-approving — [#21292](https://claudeissues.com/issue/21292-plan-mode-claude-frequently-makes-edits-without-leaving-plan-mode); [#30833](https://claudeissues.com/issue/30833-exitplanmode-auto-approves-plans-without-waiting-for-user-input)
- Superpowers ships a skill to diagnose sessions where "the agent ignores its plan… or burns more tokens than you'd expect" — [superpowers README](https://github.com/obra/superpowers)

### Inferences (Playbook-specific)
- **Self-reported approval.** `00-status.md` is written by the agent itself, so "APPROVED" is an agent claim, not a verified user act. A compacted or fresh session can't tell real approval from hallucinated approval.
- **Resume cost.** "Read every doc in the folder first" means every resumed session pays the tokens for product, architecture, program design and slice docs, plus mockups, before doing any work. This grows with feature size.
- **Fast-path ambiguity.** The ~100-line / multi-file threshold is judged by the agent before the diff exists. The likely failure is under-classification: the agent picks the fast path to avoid ceremony.
- **Product gate in brownfield.** A mandatory no-tech-terms product doc with a "blog post" and an HTML mockup per screen is high ceremony for backend, infrastructure or library features with no screens. The skill's exemption list doesn't cover "technical-only feature".
- **Gate 3 overreach.** Gate 3 requires test names, signatures and call stacks before any code runs. That is the detailed up-front design both Böckeler and Horthy (eight-page plan → two-page outline) warn against. The "least-confident decisions" list is a good counterweight.

### Gaps
- I found no quantitative data on gate-skip rates for prompt-only skills.
- I found no measured token overhead for SDD frameworks.

## What a stronger version would look like

### Takeaway
Move the gates out of prose and into the harness:
- Make the approval state something only the human can write.
- Block Edit/Write on implementation paths with a PreToolUse hook until the gate state allows it.
- Make slice completion depend on tests that fail before and pass after, not on the agent's say-so.
- Split the single skill into per-gate prompts, following Horthy's lesson.
- Let lightweight artifacts flow into living specs or ADRs so they don't go stale.

### Cited Findings
- Claude Code PreToolUse hooks can match `Edit|Write` and block with exit 2 or `permissionDecision: "deny"`. JSON can't override exit 2. Failed or timed-out hooks do not block unless `"onFailure": "block"` is set. Stop hooks can block stopping via exit 2 or `decision: "block"`. Hook input includes `permission_mode`, including "plan" — [Claude Code hooks docs (fetched 2026-11-17)](https://code.claude.com/docs/en/hooks)
- A community pattern uses a PreToolUse hook to block a gated command (e.g. `gh pr create`) until a prerequisite skill leaves a marker file — [claudskills hook-driven-workflow-enforcement](https://claudskills.com/skills/hook-driven-workflow-enforcement/SKILL.md). The amplihack workflow-enforcement skill admits its blocking is "not implemented" and relies on self-compliance — [skillselion](https://skillselion.com/skills/rysweet/amplihack/workflow-enforcement)
- Spec Kit already provides extension hooks before and after commands, and workflows that "automate prompts, commands, gates, and shell tasks" — [spec-kit README](https://github.com/github/spec-kit)
- Horthy: under about 40 instructions per prompt, deterministic routing between focused prompts, and humans aligning at each stage — [rajrajhans](https://rajrajhans.com/bookmarks/300/)
- OpenSpec's archive step merges change deltas into living specs (an answer to drift) — [OpenSpec README](https://github.com/Fission-AI/OpenSpec)
- Superpowers: TDD that deletes code written before tests, and review subagents whose critical findings block progress — [superpowers README](https://github.com/obra/superpowers)

### Inferences (design sketch, not sourced)
1. **Human-only approval.** Approval comes from a slash command or `UserPromptSubmit` hook that writes `00-status.json` (machine-readable, with a hash of the approved doc). Agent writes to the status file are denied by PreToolUse. If the approved doc changes after approval, its hash no longer matches and the gate reverts.
2. **Edit gating by path.** A PreToolUse hook denies Edit/Write outside `docs/plans/<feature>/` until Gate 4 is approved, and outside the current slice's declared file list during slice work. Failure mode is `onFailure: block`.
3. **Tests as gates.** Each slice declares its test IDs in `04-slices.md`. A Stop or TaskCompleted hook runs those tests, requires red-before and green-after evidence (as in Superpowers and Pocock's `/tdd`), and refuses the checkbox otherwise. This directly enforces "tests must be able to fail".
4. **Split the skill.** Use one skill or agent per gate, each well under ~40 instructions, with a router choosing between the full and fast paths using observable signals (files touched, presence of UI). Make Gate 1 optional for non-UI work.
5. **Tiered ceremony.** A tiny/small/feature tier is computed from the git diff after the fact (a PostToolUse counter), escalating to the full gates when the threshold is crossed. This replaces a one-time guess.
6. **Anti-drift.** When the work closes, compact `02`/`03` into ADRs or living specs (OpenSpec-style archive) and mark the plan folder archived. Resume reads `00-status` plus only the current gate's doc, not every doc.
7. **Keep code review central.** Make "human reads the slice diff" the gate, not doc approval. This follows Horthy's retraction and Böckeler's preference for reviewing code.

For Loom, these map naturally onto an enforced state machine (gate = program step) rather than a prompt. This is an inference, not a sourced claim.

### Gaps
- I found no published, maintained Claude Code plugin implementing hook-enforced multi-gate approval end to end that I could verify.
- I did not test the hook payload details beyond the docs.
