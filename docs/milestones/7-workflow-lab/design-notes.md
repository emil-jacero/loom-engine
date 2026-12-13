# Design notes: composable workflows, self-improvement, and the Lab

Status: note, 2026-12-13. Not yet decided by the owner. This note evaluates Google Research's `harness2` (`google-research/harness2`, `arXiv:2610.14224`) and Self-Improvement Memory (`SIM`, `arXiv:2611.18856v1`) against Loom's architecture, and maps them onto three goals: flexible workflows, workflow self-improvement, and an offline Lab.

## Goals

Loom uses two loop terms (`GLOSSARY.md`): **in loop** steers what is built inside a fixed workflow version (design decisions, bound slots such as recall, or looping back to an earlier step), while **out of loop** analyses decisions and feedback against reviewed results to improve workflows, skills, tools, prompts, and guardrails into a new workflow version. Loom focuses on the out-of-loop system for now (owner, 2026-12-13).

1. **Composable and flexible workflows (`workflow.json`).** Support both rigid workflows (such as CVE triage) and non-rigid workflows (such as a software factory), where steps can step off the happy path when quality demands it.
2. **Out-of-loop workflow improvement.** Use the same learning loop to rewrite workflows, skills, tools, and prompts themselves, improving quality or alignment without touching kernel code.
3. **The Lab.** Run offline experiments that test candidate workflow or recall changes, gauge whether they improve the workflow within a cost budget, and gate new workflow versions for release.

## What `SIM` and `Harness²` show, and where Loom must diverge

| Research | What it proves | Where Loom must diverge |
| --- | --- | --- |
| **SIM (`arXiv:2611.18856v1`)** | A persistent problem-attempt ledger (diagnosis, edit rationale, predicted outcome, observed outcome including failures, and model/dataset context) beats carrying forward only the winning harness (`+2.36` points paired on coding; `+3.6` to `+11.3` points on cross-model transfer from Opus to Gemini). Root-cause-only memory performed worse than harness-only (`18.79` vs `20.61` on coding), showing that failed attempts and observed outcomes are load-bearing. | SIM was built for the out-of-loop workflow optimizer with an automatic benchmark score filling in `observed`. Loom's current recall artifact (`openspec/specs/lesson-distilling/spec.md`) drops failed lessons to `set_aside` instead of keeping the full problem-attempt ledger sketched in `docs/research/loom-v1/feedback-architecture.md`. |
| **Harness² (`google-research/harness2`, `arXiv:2610.14224`)** | Treating the harness around a frozen model as 8 plain-text editable components (system prompts, guardrails, memory, tool guidance, helper scripts, subagent configs, skills, hooks) outperforms prompt-only editing and lets weaker models beat stronger default baselines. Its two recursion levels (task-level and cross-task) match Loom's intra-run loops and cross-run improvement. | Live task-level `Propose-Probe-Compose` runs up to `4k` full rollouts per task (up to 20x compute and latency), validates itself contrastively without ground truth (risking hallucinated progress), and requires relaxed sandboxing so an agent can rewrite its own scripts. |

Loom already has Dagger sandboxes, immutable digests, deterministic checks, human gates, and recorded run journals. Loom should adopt `Harness²`'s plain-text editable harness surfaces and `SIM`'s full problem-attempt ledger, while moving `Propose-Probe-Compose` strictly offline into the Lab and keeping human gates plus deterministic checks in charge of validation.

## 1. Flexible `workflow.json` without losing determinism

Do not turn the kernel into a free-form dynamic planner. Keep the outer graph in `internal/kernel/schema/workflow.cue` deterministic, bounded (`max_visits`), and replayable, and put flexibility in three seams:

- **Bounded autonomy inside a step.** Give software-factory steps (such as diagnosis or slice implementation) flexible tools, skills, and a turn budget inside their container, while requiring every step to exit through Loom's closed outcomes (`done`, `ask`, `escalate`, `limit`, `invalid`).
- **Explicit detour transitions and nested workflows.** Route `escalate` (or a dedicated closed outcome) to bounded recovery sub-workflows (such as `spike-prototype`, `prerequisite-refactor`, or `deep-research`) that return to the main path under `max_visits`. A workflow can step outside the normal path when needed while preserving playback, seals, and loop caps.
- **Declarative step files instead of buried Python.** Today, step prompts, guardrails, and tool guidance live inside Python code under `workflows/<name>/modules/<step>/`. Promoting a shared generic agent runner module (left open in `docs/milestones/3-workflow-manifests/decisions.md`) parameterized by plain files inside the workflow folder (`workflow.json`, prompt markdown, skill and guardrail files, checker scripts) makes workflows easier to author and gives the learning loop a clean editable surface.

## 2. Rewriting workflows with the same learning system

Once a workflow folder holds declarative files (manifest, prompts, skills, guardrails, checker scripts) rather than per-step Dagger SDK boilerplate, an optimizer workflow can edit a workflow folder directly as plain files with no `dagger generate` step, validate every candidate statically with `loom check`, and present a clean git diff at a human release gate. Kernel code stays untouched.

Two design rules keep workflow rewriting from oscillating:

- **Keep the full `SIM` problem-attempt ledger.** Record every problem cluster, proposed workflow diff, rationale, predicted metric change, observed Lab outcome (including failed and regressed attempts), and setting (model, workflow version, dataset). Never drop failed attempts from the optimizer's history.
- **Keep in-loop and out-of-loop changes distinct by scope.** Project-specific taste and local exceptions stay in-loop in `recall` slots. Recurring structural failures (lessons whose linked complaints keep coming back across runs) graduate into out-of-loop workflow-edit proposals for the Lab.

## 3. The offline Lab and release gating

Move contrastive probing (`Propose-Probe-Compose`) offline into the Lab. Instead of paying `4k` rollouts on every live run, pay exploration cost once offline on a curated replay set (recorded runs forked at a step, past failures, and regression cases), then release one winning version.

Three guards keep Lab results honest:

- **Strict separation between diagnosis and judgment (`SIM` rule 5).** Split recorded runs into a diagnosis set (the optimizer reads traces and feedback to propose edits) and a held-out validation set (only the Lab runner scores candidates against it, never exposed to the optimizer).
- **Pareto gating on quality and cost.** A candidate workflow version reaches the release gate only when it beats the incumbent on held-out quality without exceeding the token and latency budget.
- **Verify the optimizer with `SIM`'s own ablation.** Compare `Cold start`, `Harness-only`, `Problem-only`, and `Full SIM` on both held-out cases and a model swap (for example, changing worker model tier or generation) to verify that the attempt ledger beats ad-hoc workflow editing.
