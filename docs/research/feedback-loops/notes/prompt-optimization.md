# Automatic prompt and program optimisation

Scope: what has been tried for automatically improving prompts and LLM programs, what signal each method optimises against, and what measured evidence exists. Current date 2026-11-26. Sources are dated; "older" marks anything before 2025. Most numbers below come from arXiv abstracts or search snippets, not full-paper reads (see Gaps). Vendor or tooling-doc claims are marked as such.

Verification status: 17 tool calls. Fetched in full: GEPA arXiv abstract (v2). Everything else: search-result snippets or abstracts. Treat per-method numbers as "as reported in abstract/snippet, not independently re-checked".

## Method inventory and optimisation signal

### Takeaway
Early methods (APE, OPRO, EvoPrompt, PromptBreeder, ProTeGi) optimise a single instruction string against a scalar score on a labelled dev set. The 2024-2026 line (TextGrad, Trace, MIPRO, GEPA) moves to whole pipelines and to natural-language feedback on execution traces. The signal is almost always a task metric on labelled examples; natural-language critique is used to propose edits, not as the selection criterion.

### Cited Findings
- **APE** (Zhou et al., arXiv 2211.01910, submitted 2022-11-03, older): LLM proposes instruction candidates; candidates are selected by a score function on labelled demonstrations. Signal = labelled set + score. [arXiv](https://arxiv.org/abs/2211.01910); venue listings [NeurIPS 2022](https://neurips.cc/virtual/2022/59603), [ICLR 2023](https://iclr.cc/virtual/2023/poster/10850).
- **OPRO** (Yang et al., arXiv 2309.03409, submitted 2023-09-07, v3 2024-04-15; ICLR 2024, older): the LLM is given the task description plus a history of (prompt, score) pairs and proposes new prompts. Signal = scalar score only; no gradient or critique. Code: [google-deepmind/opro](https://github.com/google-deepmind/opro) (per search snippet). [arXiv](https://arxiv.org/abs/2309.03409)
- **ProTeGi** (Pryzant et al., EMNLP 2023, older): minibatch errors are turned into natural-language "textual gradients" criticising the prompt; the prompt is edited in that direction; beam search with bandit-style candidate selection over expansions. Signal = labelled minibatch errors + LLM critique. [ACL Anthology](https://aclanthology.org/2023.emnlp-main.494); [arXiv](https://arxiv.org/pdf/2305.03495). Official code in Microsoft LMOps, prompt_optimization (per search snippet).
- **PromptBreeder** (Fernando et al., arXiv 2309.16797, submitted 2023-09-28, ICML 2024, older): population of task-prompts mutated by LLM-generated mutation-prompts that also evolve (self-referential). Fitness = externally specified metric on a training set. The authors note it does not evolve the evaluation itself. [arXiv](https://arxiv.org/abs/2309.16797); [PMLR](https://proceedings.mlr.press/v235/fernando24a.html).
- **EvoPrompt** (Guo et al., arXiv 2309.08532, submitted 2023-09-15, ICLR 2024, older): genetic/differential-evolution operators implemented by LLM calls over a prompt population; selection on a development set. Black-box (no model internals). [arXiv](https://arxiv.org/abs/2309.08532); [ICLR listing](https://iclr.cc/virtual/2024/poster/18405).
- **TextGrad** (Yuksekgonul et al., arXiv 2406.07496, submitted 2024-06-11; published in Nature, 2025-03-19 per the project README, newer): reverse-mode-style "backprop" in which an LLM writes textual feedback on each node of a computation graph and variables are updated from it. Signal = natural-language feedback from an LLM judge or evaluator. [arXiv](https://arxiv.org/abs/2406.07496); [repo](https://github.com/zou-group/textgrad); [Stanford HAI](https://hai.stanford.edu/news/textgrad-autograd-text).
- **Trace / OptoPrime** (Cheng, Nie, Swaminathan; arXiv 2406.16218, June 2024; NeurIPS 2024): records an execution graph of a Python workflow; feedback (numeric, natural-language, or compiler error) is propagated to heterogeneous parameters (prompts, code, hyperparameters). OptoPrime is the LLM-based optimiser. Per a 2025 Microsoft leave-behind, Trace also supports TextGrad- and OPRO-style optimisers (secondary source). [arXiv](https://arxiv.org/abs/2406.16218); [Microsoft leave-behind, 2025](https://www.microsoft.com/en-us/research/wp-content/uploads/2025/01/WEF-2025_Leave-Behind_TRACE.pdf).
- **MIPRO / MIPROv2** (Opsahl-Ong et al., arXiv 2406.11695, June 2024): jointly proposes instructions for each module and selects few-shot demonstrations, searching over bootstrapped traces with a surrogate or Bayesian-style search over candidate combinations. Signal = labelled set + task metric. Implemented as `dspy.MIPROv2`; the DSPy docs (vendor/tooling doc) say the default `num_trials` is 30 and recommend the `auto` flag. [arXiv](https://arxiv.org/html/2406.11695v2); [DSPy docs](https://dspy.ai/api/optimizers/MIPROv2/). Note: the DSPy deep-dive page is marked outdated by its authors.
- **SIMBA** (DSPy optimiser; tooling docs, no independent paper found): samples minibatches, flags examples with high output variance, and either asks the LLM to write self-reflective improvement rules or adds successful traces as demonstrations. Constructor defaults per docs: minibatch size 32, 6 candidates per iteration, 8 steps. Signal = metric + LLM self-reflection. [DSPy SIMBA docs](https://dspy.ai/api/optimizers/SIMBA/).
- **GEPA** (Agrawal, Khattab et al., arXiv 2507.19457, submitted 2025-07-25, revised v2 2026-02-14; ICLR 2026 oral, newer). "Genetic-Pareto": samples full trajectories (reasoning, tool calls, tool outputs), has the LLM reflect on them in natural language to diagnose failures and propose prompt edits, and keeps a Pareto frontier of candidates so selection is not greedy on one best prompt. Signal = task metric plus natural-language reflection on rollouts. [arXiv abs v2](https://arxiv.org/abs/2507.19457v2); [ICLR proceedings](https://proceedings.iclr.cc/paper_files/paper/2026/hash/0e9e708b6f48e14fd0ac29e167413f76-Abstract-Conference.html); code gepa-ai/gepa (per search snippet).

### Inferences
- Two families by signal: (a) scalar-score search (OPRO, EvoPrompt, PromptBreeder, APE), (b) natural-language credit from traces or critiques (ProTeGi, TextGrad, Trace, GEPA, SIMBA). Family (b) is where "which part caused the problem" is addressed.
- Every method except TextGrad/Trace/GEPA needs a metric; the natural-language signal is a proposal mechanism, not a replacement for a metric.

### Gaps
- Did not verify MIPROv2's proposal and search algorithm details from the full paper.
- BootstrapFewShot not examined (no source fetched).
- Whether the Nature TextGrad version differs from the preprint not checked (noted by the search itself).

## Sample and rollout budgets

### Takeaway
The only head-to-head budget figure found is GEPA vs GRPO: up to 35x fewer rollouts for the same or better accuracy (vendor-authored paper, not independently replicated). Budgets for APE, OPRO, ProTeGi, EvoPrompt and TextGrad were not extracted.

### Cited Findings
- GEPA abstract (v2): "Across six tasks, GEPA outperforms GRPO by 6% on average and by up to 20%, while using up to 35x fewer rollouts.": [arXiv abs v2](https://arxiv.org/abs/2507.19457v2)
- ICLR proceedings abstract reports the peak gap as 19 points rather than 20 (version discrepancy).: [ICLR proceedings](https://proceedings.iclr.cc/paper_files/paper/2026/hash/0e9e708b6f48e14fd0ac29e167413f76-Abstract-Conference.html)
- GRPO baseline on HotpotQA used 24,000 rollouts on Qwen3 8B (per search snippet of the GEPA paper; not fetched).: [arXiv](https://arxiv.org/pdf/2507.19457v2)
- GEPA v1 reported a 10% average gain over four tasks; v2 reports 6% average over six tasks. The earlier figure is superseded.: [arXiv v1](https://arxiv.org/html/2507.19457v1)

### Inferences
- "35x fewer rollouts" compares GEPA's rollout count to GRPO's, which is a weight-update method; it is not a like-for-like compute comparison with other prompt optimisers.

### Gaps
- Absolute rollout or LLM-call counts for APE, OPRO, ProTeGi, EvoPrompt, PromptBreeder, MIPROv2 and TextGrad: not found in this pass.
- Minimum labelled-set sizes per method: not found. A third-party guide suggests SIMBA suits roughly 50-500 examples (tooling-vendor opinion, not measured).

## Multi-stage pipelines and credit assignment

### Takeaway
Credit to a stage is assigned in three ways: (1) per-module instruction plus demo search (MIPRO), (2) computation-graph backpropagation of text feedback (TextGrad, Trace), (3) reflection on full trajectories (GEPA, SIMBA). Only the first two are explicitly about per-node parameters; the third is per-trajectory.

### Cited Findings
- MIPRO paper: prior optimisers could not tune instructions for multi-prompt pipelines; the proposal space grows with the number of modules. Reports gains over baselines on five of seven tasks, up to 13% accuracy.: [arXiv 2406.11695](https://arxiv.org/html/2406.11695v2) (snippet)
- TextGrad: feedback is propagated through a computation graph to optimise each variable (prompts, code snippets, molecules).: [arXiv](https://arxiv.org/abs/2406.07496)
- Trace: execution traces are treated as analogous to backprop gradients, tying feedback to heterogeneous parameters including orchestration code.: [arXiv](https://arxiv.org/abs/2406.16218)
- GEPA: reflects on sampled trajectories to diagnose which step failed and proposes updates.: [arXiv abs v2](https://arxiv.org/abs/2507.19457v2) (fetched)

### Inferences
- Trace-based and TextGrad-based credit depends on the graph being observable. Pipelines with opaque tool or model calls give weaker credit signals. Not tested in the sources found.

### Gaps
- No measured comparison of credit-assignment accuracy across methods was found.

## Generalisation and overfitting to the training set

### Takeaway
Little measured evidence was found in this pass. The one explicit mechanism is GEPA's Pareto frontier, which the authors present as avoiding greedy overfitting to one prompt; its held-out results were not extracted. Regression and rater-bias handling is largely unaddressed in the sources read.

### Cited Findings
- GEPA keeps a Pareto frontier of candidates and combines lessons from it rather than greedily taking the top scorer (per abstract).: [arXiv abs v2](https://arxiv.org/abs/2507.19457v2)
- PromptBreeder authors note that only the externally specified fitness function is used; the method does not evolve evaluation.: [arXiv](https://arxiv.org/abs/2309.16797)

### Inferences
- Single-rater or single-metric optimisation is the default in all methods read; the risk of over-fitting the judge is therefore unaddressed by design.

### Gaps
- Held-out / test-split numbers for ProTeGi, OPRO, EvoPrompt, MIPROv2, GEPA: not extracted.
- No independent replication of overfitting claims found.

## Measured gains vs baselines

### Takeaway
Reported gains are in the 5-50% range depending on task and baseline, and every headline number comes from the method's own paper. GEPA vs GRPO and GEPA vs MIPROv2 are the most directly comparable pair; the independent evidence is thin.

### Cited Findings
- APE: matches or beats human-written instructions on most tasks; counts differ by version (21/24 at NeurIPS/ICLR listings, 19/24 in DeepAI/HF).: [arXiv 2211.01910](https://arxiv.org/pdf/2211.01910); [NeurIPS](https://neurips.cc/virtual/2022/59603)
- OPRO: optimised prompts beat human prompts by up to 8% on GSM8K and up to 50% on BIG-Bench Hard.: [arXiv 2309.03409](https://arxiv.org/abs/2309.03409) (snippet)
- ProTeGi: gains up to 31% over the initial prompt.: [EMNLP 2023](https://aclanthology.org/2023.emnlp-main.494) (snippet)
- EvoPrompt: up to 25% over human-engineered prompts and up to 14% over prior automatic methods, across 31 datasets.: [arXiv 2309.08532](https://arxiv.org/pdf/2309.08532) (snippet)
- TextGrad (preprint): GPT-4o zero-shot GPQA accuracy 51% to 55%; ~20% relative gain on LeetCode-Hard solutions.: [arXiv 2406.07496](https://arxiv.org/html/2406.07496v1) (snippet)
- MIPRO: up to 13% accuracy improvement; better on 5 of 7 tasks.: [arXiv 2406.11695](https://arxiv.org/html/2406.11695v2) (snippet)
- SIMBA: one tutorial agent went from 35% to 60% accuracy; single example, not a benchmark.: [DSPy SIMBA docs](https://dspy.ai/api/optimizers/SIMBA/) (vendor)
- GEPA vs GRPO: +6% average, up to +20% (v2) or +19 points (ICLR listing), with up to 35x fewer rollouts, six tasks.: [arXiv abs v2](https://arxiv.org/abs/2507.19457v2)
- GEPA vs MIPROv2: >10 points overall; +12 points on AIME-2025.: [arXiv abs v2](https://arxiv.org/abs/2507.19457v2)
- Trace: "often competitive with specialised optimisers" across numeric, prompt, hyperparameter, robot, and debugging tasks; no figures in snippet.: [arXiv 2406.16218](https://arxiv.org/abs/2406.16218)

### Inferences
- The GEPA-vs-MIPROv2 margin and the MIPRO vs baseline margin are both reported by their authors on different task sets; they are not directly comparable.
- Gains across methods are mostly on reasoning or QA benchmarks with a fixed evaluation; transfer to open-ended tasks is not shown in these sources.

### Gaps
- No independent replication of GEPA, MIPROv2, SIMBA or TextGrad numbers found.
- Sample sizes and variance / seeds were not extracted from any paper in this pass.
- Failed or negative results: none found in the sources read. This is a limitation of the search, not evidence that none exist.

## 2025-2026 successors and surveys

### Takeaway
GEPA (ICLR 2026 oral) is the most prominent recent method. Surveys from 2025 classify the field by feedback type (numeric score, LLM feedback, human feedback). A 2026 survey (arXiv 2607.13104, "Self-Improvements in Modern Agentic Systems") was surfaced but not read.

### Cited Findings
- Surveys (2025): "A Systematic Survey of Automatic Prompt Optimization Techniques" (arXiv 2502.16923) splits feedback into numeric score, LLM and human [arXiv](https://arxiv.org/abs/2502.16923); "Automatic Prompt Optimization via Heuristic Search: A Survey" (arXiv 2502.18746, revised July 2025) [arXiv](https://arxiv.org/pdf/2502.18746); "A Survey on the Optimization of LLM-based Agents" (arXiv 2503.12434, 2025) [arXiv](https://arxiv.org/pdf/2503.12434).
- "Self-Improvements in Modern Agentic Systems" (arXiv 2607.13104): classifies prompt refinement into four paradigms by learning signal, including scalar-feedback and qualitative-feedback refinement. Date inferred from ID only, unverified. [arXiv](https://arxiv.org/pdf/2607.13104)

### Inferences
- The field has split into scalar-score search versus natural-language reflection, and the survey taxonomies now reflect that split.

### Gaps
- 2607.13104 not read; its abstract, date and claims are unverified.
- No 2026 measured comparison beyond GEPA was found in this pass.
- Did not check whether MIPROv2 or GEPA have newer versions in DSPy as of 2026-11.

## Sources (fetched or seen in results)
- GEPA: https://arxiv.org/abs/2507.19457v2 ; https://arxiv.org/html/2507.19457v1 ; https://proceedings.iclr.cc/paper_files/paper/2026/hash/0e9e708b6f48e14fd0ac29e167413f76-Abstract-Conference.html
- APE: https://arxiv.org/abs/2211.01910 ; https://neurips.cc/virtual/2022/59603
- OPRO: https://arxiv.org/abs/2309.03409
- ProTeGi: https://aclanthology.org/2023.emnlp-main.494 ; https://arxiv.org/pdf/2305.03495
- PromptBreeder: https://arxiv.org/abs/2309.16797 ; https://proceedings.mlr.press/v235/fernando24a.html
- EvoPrompt: https://arxiv.org/abs/2309.08532
- TextGrad: https://arxiv.org/abs/2406.07496 ; https://github.com/zou-group/textgrad
- Trace: https://arxiv.org/abs/2406.16218 ; https://www.microsoft.com/en-us/research/wp-content/uploads/2025/01/WEF-2025_Leave-Behind_TRACE.pdf
- MIPRO: https://arxiv.org/html/2406.11695v2 ; https://dspy.ai/api/optimizers/MIPROv2/
- SIMBA: https://dspy.ai/api/optimizers/SIMBA/
- Surveys: https://arxiv.org/abs/2502.16923 ; https://arxiv.org/pdf/2502.18746 ; https://arxiv.org/pdf/2503.12434 ; https://arxiv.org/pdf/2607.13104

## Priority gaps for a follow-up pass
1. Read the GEPA full paper: task list, rollout budgets, held-out results, Pareto selection detail, limitations.
2. Read MIPRO full paper for the search algorithm and sample sizes.
3. Read the TextGrad Nature version and its eval sizes.
4. Find any independent replication of GEPA or MIPROv2 numbers.
5. Read arXiv 2607.13104 to confirm date and claims.
