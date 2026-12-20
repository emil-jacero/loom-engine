# Recall verification methods and experiment proposal

Status: note, 2026-12-13. Not yet decided by the owner. This note records why the two milestone 2 tests left Loom's recall claim unproven, which methods ML research uses to verify feedback-and-recall systems, and a concrete proposal for the next experiment.

## Why milestone 2 left the claim unproven

Both milestone 2 experiments sat at opposite extremes of the internal-versus-external validity trade-off:

- **CVE look 1** (`docs/milestones/2-feedback/cve-look-1/result.md`) had an unknown Bayes ceiling (Red Hat's ratings depend on unexposed product context) and noisy statements. Overall accuracy rose 10 points (42.6% to 52.6%), but macro-averaged per-class accuracy rose only 1.1 points (35.8% to 36.9%). Sixty of 78 wins came from one prior shift (`low` to `moderate`), while `important` stayed flat (57 to 55). Between revisions 1 and 2, the distiller oscillated and revision 2 of the CVE lessons memorized lists of named teaching precedents that matched no disjoint test component.
- **Policy look 1** (`docs/milestones/2-feedback/policy-look-1/result.md`) fixed the unknown ceiling, but made the learning problem degenerate. Every wrong answer received the exact clause verbatim, the bin names (`alder`, `birch`, `cedar`, `maple`) carried no pretraining prior to overcome, and every condition checked clean structured fields. That verified the plumbing (feedback reaches the slot, the distiller sorts 10 clauses by precedence, Haiku follows an explicit table) rather than rule induction, noise rejection, or judgment on free text.

Neither test included competitive baselines or an upper-bound oracle, and both evaluated the distiller on a single trajectory (N = 1 for the learner, even with 500 test items).

## Methods ML research uses to verify feedback-and-recall systems

In continual learning, in-context memory (MemPrompt, ExpeL, ACE), and interactive preference learning (PRELUDE and CIPHER, reviewed in `docs/research/feedback-loops/report.md`), comparing the full system against no memory is only a smoke test. Verification relies on six standard methods:

| Method | What it isolates | Typical protocol and metrics |
| --- | --- | --- |
| **Lower, competitive, and oracle bracketing** | Whether distillation earns its keep over simpler memory, and how much learnable headroom it captures | Run five arms on identical test items: (1) zero-shot baseline, (2) token-matched raw correction log, (3) top-k retrieved past corrections (BM25 or embedding k-NN), (4) distilled lessons, (5) oracle (true hidden rubric in the `recall` slot). Report normalized gain: `(Recall - Base) / (Oracle - Base)`. |
| **Component ablation** | Which mechanism inside the recall loop causes the gain | Hold data and worker fixed while toggling one distiller choice at a time: Loom's stateful `keep`/`change`/`drop` against full-rewrite; with against without outcome counts (`docs/milestones/2-feedback/decisions.md`); with against without `setAside`. |
| **Feedback-channel stress matrix** | Where the system breaks under realistic human feedback | Degrade the feedback channel systematically along three axes: informativeness (label-only, concrete local observation, explicit rule), sparsity and skew (20% to 30% review rate; asymmetric corrections on misses with zero accepts), and noise (10% to 20% one-off exceptions or wrong labels). |
| **Continual-learning stability vs. plasticity** | Whether later updates fix new errors without breaking mastered rules or leaving stale rules behind | Track Backward Transfer (accuracy change on previously mastered slices after later revisions, measuring oscillation like CVE revision 1 to 2) and belief revision (flip one rule mid-stream and count rounds until the old lesson is dropped or changed and counterfactual probes invert). |
| **Counter-prior (knowledge-conflict) evaluation** | Whether recall overrides strong pretraining priors instead of filling an empty slate | Use tasks with meaningful semantics where the base model has strong instincts and the hidden rubric intentionally contradicts them on defined slices, paired with minimal-edit counterfactual probes (like the twins in `docs/milestones/2-feedback/policy-test.md`). |
| **Multi-policy replication and slice metrics** | Generalization of the distiller itself, and immunity to class-prior gaming | Replicate across 3 to 5 distinct hidden policies or personas (so N > 1 for the learner). Report macro-F1 and worst-slice accuracy alongside paired discordant-pair tests (exact McNemar, as in `docs/milestones/2-feedback/recall-test.md`), plus sample-efficiency learning curves (score against feedback count). |

Two points matter most for Loom. First, the **oracle arm** prevents both failure modes of milestone 2 at once. It separates the worker's execution ceiling (`100% - Oracle`) from the distiller's learning gap (`Oracle - Recall`), so a task on messy prose where the oracle scores around 88% cannot look ambiguously broken or trivially solved. Second, **raw-buffer and top-k retrieval baselines** test the open risk recorded in `docs/research/feedback-loops/report.md` (where raw episodes matched or beat LLM consolidation in `Useful Memories Become Faulty`). Without those baselines, a gain over zero-shot does not prove that the distiller itself adds value.

For generative workflows such as deep research or the software factory in milestone 6, ML research pairs these automated benchmarks with a small **human edit-distance** check (how much a reviewer must edit a draft, as in PRELUDE) or a **blind pairwise win-rate** comparison.

## Proposed next experiment: counter-prior contextual triage

One automated experiment design answers the open points in `docs/milestones/2-feedback/README.md` together and aligns directly with contextual CVE triage in milestone 11 (`docs/roadmap.md`).

### 1. Task and ground truth

Use real post-cutoff CVEs from Red Hat's 2026 security data, keeping the disjoint-component split between teaching and test cases from `docs/milestones/2-feedback/recall-test.md` so memorizing component names gives zero credit on test cases.

Compute each case's ground-truth label deterministically from **hidden structured metadata** in the upstream feed (CVSS vector fields `AV`, `PR`, `UI`, `C`/`I`/`A`, CWE class, and component category such as browser or GUI, kernel or container, edge proxy, library) passed through a hidden 6-to-8-rule **company risk policy**. Strip all structured metadata before the run starts. The agent sees only the CVE id, title, and prose description.

Make half of the policy rules **oppose the model's pretraining prior**. For example, for a headless multi-tenant container SaaS:

- Remote memory corruption or RCE in desktop, browser, or GUI software maps to `low` (not deployed on headless servers).
- Local kernel or container-namespace flaws map to `critical` (untrusted multi-tenant workloads).
- Unauthenticated network DoS in edge parsers maps to `important`, while authenticated or internal-only DoS maps to `low`.
- Standard severity holds elsewhere.

Because the agent judges prose rather than enum fields, the oracle ceiling sits naturally below 100% (around 85% to 92%), leaving a realistic middle ground.

As a cheaper dry run with a familiar dataset, the same feedback degradations and five-arm comparison can run first on TED procurement notices (as described in `docs/milestones/2-feedback/policy-look-1/data.md`) by hiding the structured `fields` block for clauses inferable from prose (such as `works`, `supplies`, `health`, `education`, and `IRL`).

### 2. Realistic, non-leaking feedback across three regimes

Never state the abstract policy clause in a correction. Run three progressive regimes on the same data:

- **Regime A (local concrete reasons, dense):** Each wrong answer gets a realistic engineer note naming only the local fact for that case (for example, "Downgrading to low: Firefox is a desktop app, not on our prod servers"). The distiller must induce the abstract category (GUI and desktop software map to `low`) and transfer it to unseen test components (such as Thunderbird, GIMP, or LibreOffice).
- **Regime B (sparse, skewed, and noisy):** Review only 25% to 30% of teaching runs. Skew reviews toward corrections (few or zero accepts) to test resistance to prior-shift collapse. Inject 10% to 15% one-off waivers ("Keep moderate this week, customer X requested an exception") or mislabeled outliers to test whether the distiller puts them in `setAside` instead of poisoning global lessons.
- **Regime C (mid-stream concept drift):** After round 3, flip one rule (for example, user-namespace isolation ships, moving local kernel bugs from `critical` to `moderate`) and run 2 more rounds. Measure how fast the distiller uses `change` or `drop` to update the lesson and whether Backward Transfer on the unchanged rules stays near zero.

### 3. Five arms, replicated across policies

Evaluate five arms on the held-out disjoint-component test set plus counterfactual twin probes (minimal prose edits that flip one rule condition):

1. **No recall:** exposes strong pretraining priors (high on standard rules, near 0% on counter-prior rules).
2. **Raw corrections:** most recent corrections placed in the `recall` slot up to the same word or token cap as the lessons.
3. **Top-k retrieved corrections:** BM25 or embedding k-NN over stored teaching corrections at the same token budget. Tests whether distillation beats episodic retrieval.
4. **Loom recall:** lessons produced by the recall workflow.
5. **Oracle:** the true company policy placed directly in the `recall` slot.

Run across **3 distinct hidden company profiles** (for example, headless multi-tenant SaaS, enterprise desktop vendor, and embedded appliance) with about 250 held-out test cases each (750 test cases total, comparable in cost to one look of `docs/milestones/2-feedback/policy-look-1/result.md` on Haiku).

### 4. Diagnostic and pass criteria

Judge the result on four metrics rather than raw accuracy alone:

- **Normalized macro-F1 gain** `(Recall - Base) / (Oracle - Base)` and **worst counter-prior rule accuracy**, which rule out majority-class shifting.
- **Distiller margin** over both raw corrections and top-k retrieval at matched token budget. This proves distillation beats simpler memory, or shows where a derivation workflow should use retrieval or hybrid memory instead (`docs/loom-v1/feedback-architecture.md` keeps those candidates open).
- **Noise rejection rate** (share of injected one-offs routed to `setAside`) and **Backward Transfer** across rounds (stability under updates and concept drift).
- **Counterfactual probe accuracy** on the flipped rules, confirming rule application rather than surface correlation.
- **Total token cost (worker plus distiller).** Track alignment and accuracy per 1,000 total tokens against raw corrections and top-k retrieval so rule maintenance proves it pays for its own token overhead. Avoid continuous LLM auditing: gate distillation on batch counts or cheap deterministic staleness counters in code (such as linked-complaint recurrence and per-scope changes).

## Reusable external benchmarks

Before building a full custom dataset, existing open-source benchmarks cover parts of both verification angles (alignment gain at matched tokens, and protecting valid rules while pruning stale ones):

| Benchmark | What it tests | Reuse effort for Loom | Fit vs. gap |
| --- | --- | --- | --- |
| **MemoryAgentBench** (`HUST-AI-HYZ/MemoryAgentBench`; HuggingFace `ai-hyz/MemoryAgentBench`) | Accurate Retrieval, Test-Time Learning (new classification rules against priors), Long-Range Understanding, and Conflict Resolution (overwriting stale facts) | Low. Plain JSON chunk-and-query format fits a 1-step Loom workflow | Strong drop-in test of rule induction and stale-rule cleanup, though framed as text chunks rather than artifact feedback |
| **PRELUDE / CIPHER** (`gao-g/prelude`) | Learning latent user preferences from edits to generated drafts across shifting contexts, bracketed by No-learning and Oracle | Low to medium. Text tasks with automated edit-cost scoring | Closest structural match to Loom's feedback loop (draft, correction, distilled rule, next draft) |
| **Continual Learning Bench** (`pgasawa/continual-learning-bench`) | Multi-episode tasks with shared hidden structure across 6 domains, including software engineering; scores `Gain = Stateful - Stateless` | Medium. Python CLI harness with execution feedback | Directly relevant to the software factory; found naive in-context history often beats complex memory managers |
| **AgentMemoryBench** (`solomoon313/AgentMemoryBench`) | Unified continual memory across 6 tasks and 5 modes (online, replay, transfer, repair, catastrophic forgetting checks) | Medium. Interactive environments need a Loom adapter | Measures Backward Transfer and rule repair directly |
| **Continual Orchestration Bench** (`amazon-science/continual_orchestration_bench`) | Multi-step workflows with mid-stream policy shocks (unannounced rule changes) and stale-rule interference | High as a full harness (226 tools), low if borrowing only its policy-shock protocol | Strong model for testing stale-rule interference in multi-step workflows |
| **LongMemEval** (`knowledge-update`) and **PrefEval** | Retaining and updating user facts and preferences over long histories | Low. Plain JSON datasets | Useful sanity check for belief revision, though mostly fact lookup rather than rule application |

## Two-experiment structure

Proving both the recall mechanism and real-world software-factory value takes two separate experiments:

- **Experiment 1 (automated, high N):** Proves rule induction, prior override, noise/sparsity handling, stale-rule cleanup, and distiller margin over raw corrections and top-k retrieval under matched token budgets. Candidates are counter-prior contextual triage, wrapped `MemoryAgentBench` / `PRELUDE` splits, or a hidden-charter coding/review harness judged by deterministic AST and lint checks.
- **Experiment 2 (human feedback on the software factory, small N):** Runs after Experiment 1 passes and milestone 6 builds the software factory. Measures whether real human comments reduce gate revise loops, lower human edit distance on plans and diffs, or win blind pairwise comparisons against runs without recall.
