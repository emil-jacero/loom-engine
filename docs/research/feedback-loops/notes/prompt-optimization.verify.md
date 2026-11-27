# Fact check: prompt-optimization.md

Checked 2026-11-26 against arXiv abstract pages, the GEPA v2 HTML full text, the ICLR 2026 proceedings page, the NeurIPS 2022 listing and the current DSPy docs. Each verdict is one of confirmed, wrong, unsupported or overstated.

## Claims

### 1. GEPA vs GRPO: +6% average, up to +20%, up to 35x fewer rollouts, six tasks
Verdict: confirmed, with a units note. The v2 abstract says "outperforms GRPO by 6% on average and by up to 20%, while using up to 35x fewer rollouts". The ICLR proceedings abstract gives "6 percentage points on average" and "up to 19pp". So these are percentage points, not relative percent.
Source: https://arxiv.org/abs/2507.19457v2 ; https://proceedings.iclr.cc/paper_files/paper/2026/hash/0e9e708b6f48e14fd0ac29e167413f76-Abstract-Conference.html

### 2. GRPO baseline on HotpotQA used 24,000 rollouts on Qwen3 8B
Verdict: confirmed, but too narrow. Table 1 of v2 gives 24,000 GRPO rollouts on every one of the six tasks, not only HotpotQA. The six tasks are HotpotQA, IFBench, HoVer, PUPA, AIME-2025 and LiveBench-Math. The models are Qwen3 8B and GPT-4.1 Mini.
GEPA's total optimisation budgets in the same table are 1,839 to 7,051 rollouts per task (HotpotQA 6,871, IFBench 3,593, HoVer 7,051, PUPA 2,426, AIME-2025 1,839, LiveBench-Math 1,839). Against 24,000, the total-budget ratio is about 3.4x to 13x. The "35x" headline is a best case and does not describe total budgets. The paper also says most of GEPA's budget goes to tracking the validation set.
Source: https://arxiv.org/html/2507.19457v2

### 3. GEPA v1 reported a 10% average gain over four tasks
Verdict: confirmed. The v1 abstract says "outperforms GRPO by 10% on average and by up to 20%, while using up to 35x fewer rollouts", on four tasks.
Source: https://arxiv.org/abs/2507.19457v1

### 4. GEPA vs MIPROv2: more than 10 points overall, +12 on AIME-2025
Verdict: confirmed. The v2 abstract and the ICLR abstract both give "over 10%" (ICLR: percentage points) and +12 on AIME-2025.
Source: https://arxiv.org/abs/2507.19457v2

### 5. GEPA held-out results "not extracted"; generalisation unaddressed
Verdict: unsupported as a gap. Evidence exists. Table 1 reports test-split scores. Appendix H (Figure 16) measures the generalisation gap, defined as best validation score minus final test score, following Wan et al. (2024). The authors report that reflectively evolved instructions generalise better than few-shot exemplars. That reverses Wan et al.'s earlier finding, and the authors credit stronger recent models for the difference. The fetched text gave no numeric gap values. Split sizes are not stated: the paper says only that it uses a "standard train/validation/test split".
Two negative results are also in the paper. GEPA+Merge did worse than plain GEPA on Qwen3 8B on some tasks (IFBench 28.23 vs 38.61). The Table 1 caption says GEPA loses to GRPO on AIME, but the numbers in the table (51.95 vs 51.26) put GEPA ahead.
Source: https://arxiv.org/html/2507.19457v2

### 6. Inference: "Every method except TextGrad/Trace/GEPA needs a metric"
Verdict: wrong. GEPA optimises against a task metric on a validation set, and its Pareto frontier is built from per-instance scores. The note itself says "Signal = task metric plus natural-language reflection on rollouts". TextGrad and Trace also need an evaluator, a loss or test feedback. No method in the note works without some evaluation signal.
Source: https://arxiv.org/abs/2507.19457v2 ; https://arxiv.org/abs/2406.07496

### 7. APE: matches or beats humans on 21/24 (venue) vs 19/24 (other listings)
Verdict: confirmed, with the attribution corrected. The NeurIPS 2022 listing says 21/24. The current arXiv abstract says 19/24, not only DeepAI or Hugging Face. Use 19/24 as the current author version.
Source: https://arxiv.org/abs/2211.01910 ; https://neurips.cc/virtual/2022/59603

### 8. OPRO: up to 8% on GSM8K, up to 50% on BIG-Bench Hard over human prompts
Verdict: confirmed (abstract).
Source: https://arxiv.org/abs/2309.03409

### 9. ProTeGi: up to 31% over the initial prompt
Verdict: confirmed (abstract). It was tested on three NLP benchmarks and a jailbreak-detection task, so the evidence is narrow. The arXiv title calls the method APO.
Source: https://arxiv.org/abs/2305.03495

### 10. EvoPrompt: up to 25% over human prompts and up to 14% over prior methods, across 31 datasets
Verdict: overstated, because the note mixes two versions. The v1 abstract has "up to 25% and 14% respectively" on 9 datasets. The current abstract has 31 datasets and gives only "up to 25% on BBH", with no 14% figure.
Source: https://arxiv.org/abs/2309.08532v1 ; https://arxiv.org/abs/2309.08532

### 11. TextGrad: GPT-4o zero-shot GPQA 51% to 55%; ~20% relative gain on LeetCode-Hard
Verdict: confirmed (abstract). A 4-point gain on a benchmark of a few hundred questions is small, and the abstract gives no variance.
Source: https://arxiv.org/abs/2406.07496

### 12. MIPRO: better on 5 of 7 programs, up to 13% accuracy
Verdict: confirmed (abstract). Add that this was with Llama-3-8B. The abstract also names a surrogate model learned from stochastic mini-batch evaluations, which settles part of the note's first gap.
Source: https://arxiv.org/abs/2406.11695

### 13. SIMBA: defaults bsize 32, 6 candidates, 8 steps; one tutorial agent went from 35% to 60%
Verdict: defaults confirmed; the 35% to 60% figure is unsupported. The current DSPy SIMBA page has no accuracy numbers. The old URL now only redirects to /current/. The algorithm description matches.
Source: https://dspy.ai/current/api/optimizers/SIMBA/

### 14. arXiv 2607.13104 "Self-Improvements in Modern Agentic Systems", date inferred
Verdict: confirmed. Submitted 2026-07-14. Ren, Chen, Guo et al., with Schmidhuber. It organises work by what is updated (model parameters or scaffold: prompts, memory, tools, control logic) and by the update signal. The fetched abstract did not mention the "four paradigms" of prompt refinement, so that detail is still unverified.
Source: https://arxiv.org/abs/2607.13104

### 15. "Failed or negative results: none found"
Verdict: wrong as a description of the field. See Missing.

## Missing

- **Revisiting OPRO (Zhang, Yuan, Avestimehr; ACL Findings 2024).** Negative result. OPRO works poorly with small models (LLaMa-2 family, Mistral 7B). Zero-shot or few-shot CoT baselines often beat it. Its gain depends heavily on hand-written meta-prompts. The original OPRO results used large models (GPT-4, text-bison). https://arxiv.org/abs/2405.10276 ; https://aclanthology.org/2024.findings-acl.100
- **Large Language Models Cannot Self-Correct Reasoning Yet (Huang et al.; ICLR 2024).** Negative result. Without external feedback, models cannot reliably fix their own reasoning, and they sometimes get worse. This bears directly on reflection-only loops: the reflection needs a grounded signal. https://arxiv.org/abs/2310.01798
- **Teach Better or Show Smarter? (Wan, Sun, Nakhost, Arik; NeurIPS 2024).** Exemplar optimisation often matters more than instruction optimisation. Even random-search exemplar selection can beat state-of-the-art instruction optimisers that start from unoptimised seeds. The two combined do best. This is the work GEPA's Appendix H answers. https://arxiv.org/abs/2406.15708
- **Prompt Optimization with Human Feedback, APOHF (Lin et al.; arXiv 2405.17346, May 2024).** This is the one item here that uses human feedback directly. It uses only pairwise preferences between the outputs of two prompts, with dueling-bandit selection of the next pair. It needs no labelled set or numeric score. The note's question is about human feedback, yet it lists no method in this family. https://arxiv.org/abs/2405.17346
- **ACE, Agentic Context Engineering (Zhang et al.; arXiv 2510.04618, Oct 2025, v3 Mar 2026).** It evolves a growing "playbook" context in place of rewriting one prompt. It names two failure modes of prior rewrite-based optimisers: "brevity bias" (insights dropped for concise prompts) and "context collapse" (iterative rewriting erodes detail). It reports +10.6% on agent tasks and +8.6% on finance. https://arxiv.org/abs/2510.04618
