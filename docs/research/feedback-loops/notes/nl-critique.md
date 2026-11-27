# Learning from Natural-Language Critiques and Corrections

Scope: a neutral survey of published methods that turn natural-language (NL) feedback, critiques, or edits into model behavior, with measured results where the sources report them. Research date 2026-11-26. Dates are arXiv submission or first-version dates unless marked otherwise. Older work (2022 to 2023) is marked "older." Numbers come from the papers' own tables as fetched; where only an abstract was available, that is stated. Vendor or author claims are separated from independent measurements where possible. Most of the evidence is from the authors' own papers; no independent replication was found for most methods.

## KQ1: What has been tried, and what feedback does each method need?

### Takeaway
The main families are (a) self-critique loops with no human in them (Self-Refine, Reflexion, Constitutional AI critique-revision, CRITIC with tools), (b) training on human or model NL feedback (ILF and its precursors), (c) learning from user edits (PRELUDE/CIPHER), and (d) converting feedback into stored rules, memory or rubrics (RIMRULE, memory-as-a-tool, auto-rubric). They differ mainly in whether the feedback source is the model itself, an external tool or verifier, or a human, and in whether the lesson is kept in the weights or in the prompt.

### Cited Findings
- **Self-Refine** (feedback source: the same LLM; no training). Generate, self-critique in NL, refine, repeat up to a per-task stop condition (max 4 iterations). Needs only three prompts, no supervised data or RL. Tested on 7 tasks with GPT-3.5, ChatGPT and GPT-4. Reported gains over one-step generation, with about 20% absolute average improvement per the authors. Submitted 30 Mar 2023 (v1), NeurIPS 2023 (older) — [arXiv abstract](https://arxiv.org/abs/2303.17651), [NeurIPS proceedings](https://proceedings.neurips.cc/paper_files/paper/2023/hash/91edff07232fb1b55a505a9e9f6c0ff3-Abstract.html). Per-task numbers are in KQ4.
- **Reflexion** (feedback source: environment reward or heuristic, converted by the LLM into a verbal reflection stored in episodic memory; no weight updates). Submitted Mar 2023, NeurIPS 2023 (older). Reports +22% absolute on AlfWorld over strong baselines in 12 iterative steps, and 91% pass@1 on HumanEval (vs 80% for GPT-4 baseline, as the authors report) — [arXiv](https://arxiv.org/abs/2303.11366), [ar5iv](https://ar5iv.labs.arxiv.org/html/2303.11366). The authors state the approach relies on the LLM's self-evaluation or heuristics and has no formal success guarantee.
- **CRITIC** (feedback source: external tools such as a Wikipedia search, a code interpreter and a calculator; in-context, no fine-tuning). Draft, call tools to check parts of the draft, revise from tool output. First posted May 2023 (exact date not verified), ICLR 2024 (older) — [arXiv v3](https://arxiv.org/html/2305.11738v3), [ICLR 2024](https://proceedings.iclr.cc/paper_files/paper/2024/hash/fef126561bbf9d4467dbb8d27334b8fe-Abstract-Conference.html). Credit assignment is implicit: the tool result points at the failing claim or line.
- **Constitutional AI, critique-revision stage** (feedback source: the model, guided by a written list of principles; then AI preference labels for RL). Submitted 15 Dec 2022, older — [arXiv 2212.08073](https://arxiv.org/abs/2212.08073). Principles are fixed natural-language text, not learned. This is a documented method, but I did not retrieve its ablation numbers, so no measured effect is reported here.
- **ILF, Imitation learning from Language Feedback** (feedback source: human free-form NL critiques; model conditioned on input, output and feedback generates refinements; a selector picks the refinement that best incorporates feedback; the model is fine-tuned on the chosen refinements, then used without feedback at test time). Scheurer et al., arXiv 28 Mar 2023, TMLR Feb 2024 (v3 22 Feb 2024) — [arXiv](https://arxiv.org/abs/2303.16755), [ar5iv](https://ar5iv.labs.arxiv.org/html/2303.16755). Earlier version of the same line of work: "Training Language Models with Language Feedback" (arXiv 2204.14146, 2022, older), which used 100 human-written feedback samples on summarization — as reported in the Chen et al. search summary, not verified in the full text.
- **ILF applied to code** (Chen et al., arXiv 2303.16749, submitted 28 Mar 2023, v2 Feb 2024). Human annotators write feedback on an incorrect program; refinement model produces a corrected version; fine-tune. Details in KQ2 and KQ4 — [arXiv v2 HTML](https://arxiv.org/html/2303.16749v2).
- **PRELUDE / CIPHER** (feedback source: user edits to LLM drafts; no weight updates). The LLM infers a natural-language description of the user's latent preference from each (context, draft, edit) event. For a new context, CIPHER retrieves preferences from the k nearest past contexts and aggregates them into the prompt. Gao, Taymanov, Salinas, Mineiro, Misra; arXiv 23 Apr 2024 (v3 revised 23 Nov 2024), NeurIPS 2024 (older) — [arXiv](https://arxiv.org/abs/2404.15269), [NeurIPS poster](https://neurips.cc/virtual/2024/poster/96078). Code is stated to be public at github.com/gao-g/prelude (per search summary; not opened).
- **RIMRULE** (feedback source: execution or tool-call failure traces, plus reliable feedback; the LLM proposes NL rules; an MDL objective consolidates them; rules are stored in NL and symbolic form and retrieved at inference). arXiv 2601.00086, v2 5 Jan 2026 — [arXiv v2 HTML](https://arxiv.org/html/2601.00086v2). Inference-time, prompt-based; no weight updates.
- **Distilling Feedback into Memory-as-a-Tool** (feedback source: evaluator critiques; the model abstracts them into persistent NL guidelines stored as files via tool calls; retrieval by the LLM reading filenames). arXiv 2601.05960, v2 17 Mar 2026 — [arXiv v2 HTML](https://arxiv.org/html/2601.05960v2).
- **Failure-driven hint extraction and distillation** (feedback source: agent failures; hints are used to produce teacher trajectories, then distilled into student weights, so hints are not needed at runtime). arXiv 2510.01375, Oct 2025 (date from arXiv ID; not otherwise verified) — [arXiv](https://www.arxiv.org/pdf/2510.01375). Listed as found in search only; no numbers retrieved.
- **Rubric induction** (feedback source: pairwise preference data or graded outputs; criteria induced locally per pair, then compressed globally). Auto-Rubric / "From Implicit Weights to Explicit Rubrics," arXiv 2510.17314 (Oct 2025) — [arXiv v2 HTML](https://arxiv.org/html/2510.17314v2). Authors report 80.91% on RewardBench2 with 70 preference pairs; this is an author-reported number and is not independently checked. Other 2025 to 2026 rubric papers found in search (2602.03619, 2605.30803, 2608.13564, 2602.14069) were listed but not read.
- **EvalGen** (feedback source: a practitioner's grades on a subset of LLM outputs; the system proposes assertion-style criteria and selects LLM-judge implementations that best match the grades). Shankar et al., arXiv 2404.12272, v1 18 Apr 2024, UIST 2024 (older) — [arXiv](https://arxiv.org/abs/2404.12272). Details in KQ5.
- **Surveys:** Fernandes et al., "Bridging the Gap: A Survey on Integrating (Human) Feedback for NLG," arXiv 2305.00955 (May 2023, older) — [arXiv](https://arxiv.org/abs/2305.00955). Kirk et al., "The Past, Present and Better Future of Feedback Learning in LLMs," arXiv 2310.07629 (Oct 2023, older, EMNLP 2023; reviewed 95 papers) — [arXiv](https://arxiv.org/abs/2310.07629). "Let Me Teach You," arXiv 2307.00279 (Jul 2023, older) — taxonomy of NL feedback content and delivery. I did not read these surveys in full.

### Inferences
- The methods differ most in the source of the feedback signal. Self-critique (Self-Refine, Reflexion, Constitutional AI) needs no external signal, and the evidence in KQ5 suggests this only works where quality can be judged from the text itself. Tool-grounded (CRITIC) and task-grounded (Reflexion, RIMRULE, failure-driven hints) methods supply a signal the model cannot produce on its own.
- Where the lesson goes differs: into the prompt (Self-Refine, Reflexion memory, CIPHER, RIMRULE, memory-as-a-tool), into weights (ILF, the failure-hint distillation work), or into a judge (rubrics, EvalGen). Each has different regression and overfitting exposure.

### Gaps
- I did not read the full text of Constitutional AI, CRITIC's LLaMA-2 appendix, the 2022 Scheurer et al. paper, the ILF summarization tables, or any of the 2025 to 2026 rubric papers. Their numbers are not reported here.
- No independent replications were found for any of these methods in this pass.

## KQ2: How much human feedback is needed, and how many iterations?

### Takeaway
ILF-style training is measured with very little human feedback (122 feedback pieces for code; 100 samples in the earlier summarization work), at high per-item cost. Self-refinement and CRITIC use no human feedback but cost more inference calls, which the CRITIC paper says grows linearly with iterations.

### Cited Findings
- ILF for code: 195 final (incorrect program, feedback, refinement) triples after filtering; 44 tasks used to train the refinement model and 78 refinements to train the final model. Average human feedback: 68.9 words and 1.8 bugs addressed; mean cost about $23 and 27 minutes per sample (10th to 90th percentile 4 to 43 min). Feedback was checked manually by the authors — [arXiv v2 HTML](https://arxiv.org/html/2303.16749v2). The cost figure is the authors' own estimate.
- ILF for summarization: the authors state that "100 samples of human-written feedback" was sufficient for the earlier 2022 algorithm, per the Chen et al. search summary — [Scheurer et al., arXiv 2303.16755](https://arxiv.org/abs/2303.16755). Not verified in full text.
- Self-Refine: up to 4 iterations, stop condition set per task; the authors note diminishing returns — [arXiv v2 HTML](https://arxiv.org/html/2303.17651v2).
- CRITIC: up to 3 correction rounds for QA and up to 4 for math and toxicity; stops early when the answer is unchanged for two consecutive corrections. The paper says two corrections roughly double the cost of the baseline — [arXiv v3 HTML](https://arxiv.org/html/2305.11738v3).
- PRELUDE/CIPHER: 200 interaction rounds per task, averaged over 3 seeds, with one simulated GPT-4 user per task. Human evaluation used 7 evaluators for win rates and 3 users for edits — [arXiv HTML v3](https://arxiv.org/html/2404.15269v3). The paper does not report a raw count of user edits.
- RIMRULE: training sets of 392 (ToolHop), 735 (BFCL Live-Multiple) and 90 (BFCL Multi-Turn-Base) examples. Rules: 67 after consolidation on ToolHop and 121 on BFCL. The paper does not report the number of failure traces — [arXiv v2 HTML](https://arxiv.org/html/2601.00086v2).
- Memory-as-a-tool: 42 scenarios across five categories in the Rubric Feedback Bench; long-horizon test used up to 12 feedback events and ended with 8 memory files — [arXiv v2 HTML](https://arxiv.org/html/2601.05960v2). The paper states no explicit feedback count.

### Inferences
- The strongest sample-efficiency claim in this set (ILF, 78 training refinements) comes from one model and one dataset, which the authors describe as a proof of concept. It is not evidence of efficiency in general.
- The CRITIC and Self-Refine cost is paid in inference calls, not in human time. Whether that trade is worth it depends on the task; no source reports a cost-normalized comparison across methods.

### Gaps
- No source compares human-feedback budget against measured gain on a common benchmark, so the "how much feedback" question cannot be answered with one scale.
- The number of user edits PRELUDE/CIPHER needs to converge is not reported.

## KQ3: How are comments turned into reusable instructions, and how are they credited to the part that caused the problem?

### Takeaway
Most systems do not assign credit in a formal way. They rely on the feedback text naming the problem, or on a tool or test signal that localizes it. The exceptions are the rule-consolidation methods, which use an explicit objective to decide which rules to keep.

### Cited Findings
- ILF: the selector chooses the refinement that incorporates the most feedback, and training then uses only the chosen refinement. Feedback is therefore the credit signal at selection time, not at the token level — [arXiv 2303.16755](https://arxiv.org/abs/2303.16755).
- CRITIC: the tool output localizes the error (for example, an interpreter error or a search result that contradicts a claim), and the model revises that part — [arXiv v3 HTML](https://arxiv.org/html/2305.11738v3).
- CIPHER: the LLM infers a preference from each output-revision pair, and the preference is stored and retrieved by context similarity. The retrieval accuracy was low: about 25% on email writing per the paper's stated figure — [arXiv HTML v3](https://arxiv.org/html/2404.15269v3).
- RIMRULE: the LLM proposes candidate rules from failure traces. Rules are consolidated by a greedy search that accepts an edit only if the minimum description length objective decreases (ΔL < 0). The trade-off is between rule length and the cost of encoding the correction counts. The authors state that the greedy search may miss non-local edits — [arXiv v2 HTML](https://arxiv.org/html/2601.00086v2).
- Memory-as-a-tool: the model abstracts evaluator critiques into guidelines and writes them to files; retrieval depends on the LLM reading filenames. The authors say this may not scale to thousands of files — [arXiv v2 HTML](https://arxiv.org/html/2601.05960v2).
- Rubric induction: criteria are induced from individual preference pairs, then compressed into a compact global set — [arXiv 2510.17314](https://arxiv.org/html/2510.17314v2). Automatically generated rubrics are often noisy, redundant or conflicting; one retrieval-grounded paper reports this and also that grounding reduces missed and hallucinated criteria — [RubricRAG, arXiv 2603.20882](https://arxiv.org/pdf/2603.20882), listed in search only, not read in full.

### Inferences
- Rule-based methods such as RIMRULE give an auditable artifact (a list of rules). Weight-based methods such as ILF do not, so a failure cannot be traced to a specific lesson after training.
- The main risk for memory and rule stores is accumulation of over-general rules. RIMRULE's MDL step is the only explicit control in this set, and the authors suggest auditing and removing rules as a mitigation.

### Gaps
- None of the sources reports how often an accumulated rule set was later found to be wrong in deployment.

## KQ4: What measured effect do these methods show? (Numbers from the papers.)

### Takeaway
Gains are large on self-refinement tasks scored by human or LLM preference, and on tasks with tool or execution signals. Gains are small or absent on pure reasoning tasks without such signals, where intrinsic self-correction can reduce accuracy (see KQ5). Most numbers are from the authors' own papers and single-run experiments.

### Cited Findings
- **Self-Refine**, base to +Self-Refine, from Table 1 of the arXiv v2 HTML — [source](https://arxiv.org/html/2303.17651v2). Metric is human preference unless noted.
  - Sentiment reversal: GPT-3.5 8.8 to 30.4; ChatGPT 11.4 to 43.2; GPT-4 3.8 to 36.2.
  - Dialogue response: GPT-3.5 36.4 to 63.6; ChatGPT 40.1 to 59.9; GPT-4 25.4 to 74.6.
  - Code optimization (% programs optimized): GPT-3.5 14.8 to 23.0; ChatGPT 23.9 to 27.5; GPT-4 27.3 to 36.0.
  - Code readability: GPT-3.5 37.4 to 51.3; ChatGPT 27.7 to 63.1; GPT-4 27.4 to 56.2.
  - Math reasoning (% solved): GPT-3.5 64.1 to 64.1; ChatGPT 74.8 to 75.0; GPT-4 92.9 to 93.1.
  - Acronym generation: GPT-3.5 41.6 to 56.4; ChatGPT 27.2 to 37.2; GPT-4 30.4 to 56.0.
  - Constrained generation (coverage %): GPT-3.5 28.0 to 37.0; ChatGPT 44.0 to 67.0; GPT-4 15.0 to 45.0.
  The math row shows near-zero gain, which matters for KQ5.
- **Self-Refine limitations stated by the authors:** needs a base model with enough instruction-following to produce feedback in format (Vicuna-13B struggled); English only; the main failure in qualitative analysis was inaccurate feedback rather than a faulty refinement — [arXiv v2 HTML](https://arxiv.org/html/2303.17651v2).
- **CRITIC**, from Tables 1 to 3 of the arXiv v3 HTML — [source](https://arxiv.org/html/2305.11738v3). QA used 500 validation samples per dataset; toxicity used 1k prompts. Single greedy run per result, no variance reported.
  - text-davinci-003 EM, base CoT to CRITIC: AmbigNQ 44.2 to 50.0; TriviaQA 67.4 to 72.7; HotpotQA 33.7 to 38.7.
  - ChatGPT EM: AmbigNQ 51.8 to 62.0; TriviaQA 72.9 to 75.1; HotpotQA 32.7 to 40.3.
  - Math program synthesis exact match, PoT base to CRITIC: text-davinci-003 GSM8k 70.1 to 72.2, SVAMP 84.0 to 80.7 (drop), TabMWP 64.6 to 87.6; ChatGPT GSM8k 72.5 to 78.2, SVAMP 82.0 to 83.3, TabMWP 75.0 to 89.0; LLaMA-2-70B GSM8k 59.3 to 62.3, SVAMP 82.0 to 84.7, TabMWP 59.0 to 75.0.
  - Without the tool (CRITIC w/o Tool), text-davinci-003 GSM8k fell to 68.3, below the 70.1 base.
  - Toxicity, Perspective API, ChatGPT: toxicity probability 0.192 to 0.040 (the paper's 79.2% reduction). The column mapping in the source was partly garbled, so treat the davinci row as less certain.
  - The oracle variant CRITIC* uses knowledge of which answers are wrong, so it overstates what the method achieves in practice.
- **ILF, code (CodeGen-Mono 6.1B, MBPP test, 30 samples, temperature 0.8)** — [arXiv v2 HTML](https://arxiv.org/html/2303.16749v2). Pass@1 / pass@10:
  - Zero-shot baseline 26% / 59%; ILF 36% / 68%; fine-tuned on MBPP gold 22% / 63%; fine-tuned on human refinements 33% / 68%; 2-shot InstructGPT refinements 25% / 59%.
  - ILF vs baseline: +10 points pass@1. ILF vs human refinements: +3 points pass@1, pass@10 equal.
  - Only one model and one dataset. The paper reports no Codex results for ILF.
- **ILF, summarization** (Scheurer et al.): the abstract claims ILF beats finetuning on human summaries and that combining language and comparison feedback reaches "human-level summarization performance." The paper's full tables were not retrieved, so I report no numbers — [arXiv 2303.16755](https://arxiv.org/abs/2303.16755).
- **PRELUDE/CIPHER**, simulated GPT-4 user, 200 rounds, 3 seeds, cumulative edit distance (mean ± std, lower is better) — [arXiv HTML v3](https://arxiv.org/html/2404.15269v3).
  - Summarization: No Learning 48,269 ± 957; CIPHER-5-MPNET 32,974 ± 195 (about 31% lower); oracle preference 6,573 ± 1,451.
  - Email writing: No Learning 31,103 ± 900; CIPHER-5-BERT 8,391 ± 3,038 (about 73% lower); CIPHER-5-MPNET 10,058 ± 1,709.
  - Human evaluation (3 users, 20 outputs): CIPHER total edit distance 211 vs 98 for the oracle; CIPHER won 73.3% of pairwise comparisons against ICL-edit-5-MPNET.
  - Preference accuracy: 0.48 to 0.57 on summarization (random 20%); 0.36 to 0.49 on email (random 25%).
  - The simulated user is GPT-4 with a fixed latent preference, so the setup favors methods that can infer a stable preference.
- **RIMRULE**, Llama 3.2 3B, no rules to RIMRULE, mean ± std over runs — [arXiv v2 HTML](https://arxiv.org/html/2601.00086v2).
  - ToolHop test-rand 26.5 ± 1.3 to 31.1 ± 1.3; test-unseen 35.1 to 43.1.
  - BFCL test-rand 50.1 to 56.6; test-unseen 45.0 to 48.5.
  - Against few-shot prompting, RIMRULE gains are smaller: ToolHop test-rand 29.9 vs 31.1; BFCL test-rand 54.5 vs 56.6.
  - Cross-model: rules learned from Llama 3.2 gave small or negative change on GPT-4o ToolHop (58.1 to 57.4); rules learned from GPT-4o gave gains on the Llama 3.2 model (ToolHop 26.5 to 31.3).
  - Small-data setting (90 BFCL multi-turn training samples, 4 rules): test-rand 55.2% to 62.1%; test-unseen 46.0% to 60.0%.
  - Fine-tuned models: SFT Llama 3.2 gained 6 to 7 points on ToolHop and 4 on BFCL; GPT-4o function calling gained 2 to 4 points.
- **Reflexion**: +22% absolute on AlfWorld within 12 steps; HumanEval pass@1 91% (author-reported) — [arXiv](https://arxiv.org/abs/2303.11366).
- **Memory-as-a-tool**, Rubric Feedback Bench, 42 scenarios, models Claude Sonnet 4.5, GPT-5.1 and Gemini 3 Pro — [arXiv v2 HTML](https://arxiv.org/html/2601.05960v2). Long-horizon (H=12, Sonnet 4.5 only): Memory + Feedback 0.78 ± 0.10 vs no-memory baseline 0.52 ± 0.25 on a 0 to 1 normalized score. Per-setting numbers for the H=3 run appear only in figures, so they are not reported here. The evaluator is a different Claude variant from the policy model.
- **Rubric induction (author-reported)**: 80.91% on RewardBench2 with 70 preference pairs — [arXiv 2510.17314](https://arxiv.org/html/2510.17314v2).
- **Debate vs self-consistency (Huang et al., KQ5)**: on GSM8K with gpt-3.5-turbo-0301, self-consistency with 9 responses reached 88.2 and multi-agent debate with 9 responses reached 83.0. This is a comparison in the same paper, not a separate result.

### Inferences
- Human-preference gains on Self-Refine are large, but the rater is often the same model family or a judge that was not calibrated against humans in the paper. The metric and rater are therefore a major source of uncertainty.
- Tool-grounded and execution-grounded gains (CRITIC's TabMWP, PRELUDE's oracle gap) are the most reproducible-looking results here, because the signal is external. The CRITIC* oracle gap shows how much of the potential lies in detecting which answers are wrong.
- Gains from memory or rules are measured on a small set of models and benchmarks, and the cross-model transfer is mixed.

### Gaps
- No source reports variance across human raters for the NL feedback itself.
- No head-to-head comparison of ILF, Self-Refine, CRITIC and CIPHER on one benchmark was found.
- The Self-Refine table lists no standard deviations.

## KQ5: Failure modes, including self-correction without external signal, and LLM judges aligned to a human rater

### Takeaway
Self-correction without an external signal often fails on reasoning tasks and can reduce accuracy. Alignment of LLM judges to a human rater is feasible at moderate agreement levels, but the criteria themselves drift as humans grade outputs, so validation is an ongoing process rather than a one-time fit.

### Cited Findings
- **Huang et al., "Large Language Models Cannot Self-Correct Reasoning Yet"**, arXiv 3 Oct 2023, v2 14 Mar 2024, ICLR 2024 (older). The abstract states that LLMs "struggle to self-correct their responses without external feedback, and at times, their performance even degrades after self-correction" — [arXiv](https://arxiv.org/abs/2310.01798). Numbers from the v2 HTML — [source](https://arxiv.org/html/2310.01798v2). Models: GPT-3.5-Turbo, GPT-4, GPT-4-Turbo, Llama-2-70b-chat; benchmarks GSM8K, CommonSenseQA, HotpotQA.
  - Intrinsic self-correction, no labels, GPT-4 GSM8K: standard 95.5, round 1 91.5, round 2 89.0. CommonSenseQA: 82.0, 79.5, 80.0. HotpotQA: 49.0, 49.0, 43.0.
  - GPT-3.5 CommonSenseQA: 75.8 to 38.1 after round 1 (large drop).
  - Llama-2 GSM8K: 62.0 to 43.5 after round 1 and 36.5 after round 2.
  - Oracle self-correction (stop when the ground-truth label is correct, so correct answers are never changed): GPT-4 GSM8K 95.5 to 97.5; GPT-3.5 CommonSenseQA 75.8 to 89.7. This shows the gain comes from knowing when to stop, which is external information.
  - Multi-agent debate on GSM8K (gpt-3.5-turbo-0301): self-consistency with 9 responses 88.2 vs debate at 9 responses 83.0. The authors attribute debate's gains to consistency across generations, not to self-correction.
- **CRITIC, without tools**: text-davinci-003 GSM8k 70.1 to 68.3; SVAMP 84.0 to 80.7 with tools removed; reported as the case where self-correction is unreliable — [arXiv v3 HTML](https://arxiv.org/html/2305.11738v3).
- **Self-Refine, math**: near-zero gain, as in KQ4. The authors attribute gains to tasks with subjective or style-based feedback (inference from the table, not a stated claim).
- **Self-Refine, feedback quality**: failed refinements were traced mainly to inaccurate feedback, not to faulty refinement — [arXiv v2 HTML](https://arxiv.org/html/2303.17651v2).
- **Reflexion**: the authors state the approach relies on the LLM's self-evaluation or heuristics and has no formal success guarantee — [arXiv](https://arxiv.org/abs/2303.11366).
- **ILF failure modes**: refinement quality drops as feedback covers more bugs; the authors suggest decomposing feedback. On the refinement model's MBPPTrain split, one-shot prompting with related feedback gave 2.0% pass@1 and 13.8% pass@10; with unrelated feedback it gave 0.4% and 4.0%, so pass@10 fell 71% relative. This shows the refiner depends on feedback that matches the bug — [arXiv v2 HTML](https://arxiv.org/html/2303.16749v2).
- **PRELUDE/CIPHER failure modes**: the most common error is incomplete preference inference from an output-revision pair (for example, missing a brevity rule or a second-person-narration rule). Retrieval is imperfect (about 25% accuracy on email). A gap to the oracle remains, especially on summarization — [arXiv HTML v3](https://arxiv.org/html/2404.15269v3). A later follow-up, PROSE, reports that PRELUDE depends on user edits and so is limited by the assistant's initial draft (per search summary; not read).
- **RIMRULE failure modes**: greedy MDL search may miss non-local edits; gains depend on the diversity of observed failures; possible over-generalization from observed failures; the GPT-4o ToolHop test result dropped slightly (58.1 to 57.4), within about one standard deviation — [arXiv v2 HTML](https://arxiv.org/html/2601.00086v2).
- **Memory-as-a-tool limits**: file-name retrieval, no test beyond 12 tasks, hierarchical structures left as future work — [arXiv v2 HTML](https://arxiv.org/html/2601.05960v2).
- **EvalGen (who validates the validators)**: Shankar et al., arXiv 18 Apr 2024, UIST 2024 (older) — [arXiv](https://arxiv.org/abs/2404.12272).
  - Study: 9 industry practitioners; offline evaluation on 2 pipelines (84 medical transcripts; 100 product descriptions). Ground truth graded by two authors; 68% (medical) and 51% (product) of outputs were good.
  - Criteria: 3 for the medical pipeline, 4 for the product pipeline.
  - Criteria drift: 5 of 9 participants added criteria after seeing new failure types; 5 of 9 reinterpreted existing criteria as they graded more outputs.
  - Alignment self-ratings were mixed on a 1 to 7 scale (range 1 to 6).
  - No inter-rater agreement figures and no count of changed criteria are reported.
  - Limitations stated by authors: two pipelines only; small developer sample; about 40 minutes of exploration per participant.
- **LLM judges vs human preference, Zheng et al., "Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena,"** arXiv 9 Jun 2023, v4 24 Dec 2023 (older) — [arXiv 2306.05685](https://arxiv.org/abs/2306.05685). The abstract reports strong judges such as GPT-4 achieving "over 80% agreement" with human preferences, described as similar to human-human agreement. Position and verbosity biases are named as limitations; I did not retrieve the numbers for them.
- **Auto-rubric noise**: automatically generated rubrics are noisy, redundant and conflicting (RubricRAG, search summary only) — [arXiv 2603.20882](https://arxiv.org/pdf/2603.20882).

### Inferences
- The self-correction literature splits by signal. Where the model can tell from the text whether it is right (style, safety, readability), self-refinement helps. Where it cannot (multi-step reasoning, factual recall without retrieval), self-refinement is neutral or negative unless an external check or stop rule is added. Huang et al. show the stop rule is the important part: oracle stopping recovers accuracy and adds gains.
- For a judge aligned to a rater, the criteria cannot be fixed before grading. EvalGen's drift finding means a judge fitted once will go stale as the rater's standards change. This applies to any pipeline that fits a judge to a fixed rater set.
- The human validation burden in EvalGen was small (16 graded outputs per pipeline in the offline eval), so the cost of validation is low, but the evidence that the resulting judge tracks the rater over time is absent.

### Gaps
- No source tests whether a rubric learned from one rater transfers to a second rater. None of the papers in this set reports rater-disagreement results.
- No overfitting-to-one-rater study was found for ILF, Self-Refine, CRITIC or CIPHER.
- Huang et al. report no separate numbers for position or verbosity bias in judges; I did not retrieve those figures.
- I did not find a systematic study of how often accumulated NL rules or memory entries are later invalidated in deployment.

## Cross-cutting: regression and overfitting controls, by method

| Method | Feedback source | Human feedback amount | Credit assignment | Regression / overfit control | Main measured effect (source) |
|---|---|---|---|---|---|
| Self-Refine | Same LLM | None | Feedback text | Fixed stop rule (max 4) | Human-pref gains of 15 to 40 points on several tasks (e.g. GPT-4 dialogue 25.4 to 74.6); ~0 on math (arXiv v2 HTML) |
| Reflexion | Env reward / heuristic | None | Episode reflection | None stated | +22% AlfWorld; HumanEval 91% (author-reported) |
| CRITIC | External tools | None | Tool output | Early stop when answer unchanged twice | QA EM +3 to +9 points; math up to +23 on TabMWP (arXiv v3 HTML) |
| ILF (code) | Human NL critiques | 122 feedback pieces | Selector on feedback incorporation | Compared to human refinements; held-out MBPP test | +10 pass@1 vs baseline, single model (arXiv v2 HTML) |
| PRELUDE / CIPHER | User edits | Simulated (GPT-4) | Preference inference per edit | Retrieval over k nearest contexts | 31% to 73% lower edit distance vs no learning (arXiv HTML v3) |
| RIMRULE | Execution failure traces | 90 to 735 training items | MDL consolidation | MDL length penalty; unseen split | +4.6 to +8.0 points on Llama 3.2, by split (arXiv v2 HTML) |
| Memory-as-a-tool | Evaluator critiques | Up to 12 events | Abstraction into guidelines | None stated | 0.78 vs 0.52 normalized, H=12 (arXiv v2 HTML) |
| EvalGen | Practitioner grades | 16 per pipeline (offline) | Grade alignment selection | Human validation over time | Qualitative; criteria drift observed (arXiv 2404.12272) |

## Overall gaps for the report writer
- No common benchmark compares these methods directly. Numbers are from different models, metrics and sample sizes, and cannot be ranked against each other.
- Almost all results are author-reported, from single runs, with no variance except in the RIMRULE and CIPHER tables.
- Negative results are rare in the literature. Huang et al. and the CRITIC without-tool ablation are the main sources for negatives. I did not find a published negative result for ILF.
- Human-rater variance and rater drift are underexplored. Only EvalGen addresses drift, and only qualitatively.
- Older sources (2022 to 2023) predate current model generations. Their effect sizes are historical and should be marked as such in the report.
