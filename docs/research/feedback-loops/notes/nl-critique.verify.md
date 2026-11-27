# Fact check of nl-critique.md

Checked 2026-11-26 against the cited sources. Each entry gives the claim, the verdict, the correct figure where it differs, and the source.

## Claims

### 1. Self-Refine: about 20% absolute average gain, and the Table 1 numbers
- Verdict: confirmed for the numbers. Overstated for the metric label.
- All 21 base and refined pairs in the note match Table 1.
- The note says "Metric is human preference unless noted." Wrong label: sentiment reversal, dialogue and acronym generation use human and GPT-4 preference. Code optimization (% optimized), math (solve rate) and constrained generation (keyword coverage) are task metrics.
- The cross-cutting table says "gains of 15 to 40 points on several tasks." Wrong range: non-math gains run from +3.6 (ChatGPT code optimization) to +49.2 (GPT-4 dialogue).
- Missing detail that strengthens KQ5: in the failed cases the authors analyzed, about 61% came from feedback that suggested a wrong fix and about 33% from feedback that pointed at the wrong location. Only about 6% came from the refiner. The feedback step is the bottleneck.
- Source: https://arxiv.org/html/2303.17651v2

### 2. Reflexion: +22% absolute on AlfWorld in 12 steps; 91% HumanEval pass@1 vs 80% for GPT-4
- Verdict: confirmed for the numbers. Overstated by omission.
- AlfWorld: 130 of 134 tasks. HumanEval: 91.0 vs 80.1, the previous best result for GPT-4. The section text gives the baseline as 82%, so the paper is not consistent.
- The note omits the paper's own negative results. On MBPP Python, Reflexion scored below the GPT-4 baseline (77.1 vs 80.1). On WebShop, the authors stopped after four trials because the agent did not improve. Verbal self-reflection did not help where the feedback signal was vague.
- Source: https://ar5iv.labs.arxiv.org/html/2303.11366

### 3. CRITIC: QA, math and toxicity numbers
- Verdict: confirmed. Every QA, math and toxicity number checked matches Tables 1 to 3. Toxicity 0.192 to 0.040 is confirmed, with max toxicity 0.325 to 0.173.
- Source: https://arxiv.org/html/2305.11738v3

### 4. CRITIC without tools as the case where self-correction fails (KQ5)
- Verdict: overstated.
- The SVAMP drop (84.0 to 80.7) happens with tools as well as without them, so it does not isolate the effect of the tool.
- Without tools, math did not uniformly fall. ChatGPT went from 72.5 to 77.0 on GSM8k and from 75.0 to 87.0 on TabMWP. Text-davinci-003 went from 64.6 to 84.9 on TabMWP.
- Without tools, the clear failures are text-davinci-003 GSM8k (70.1 to 68.3) and QA. Text-davinci-003 AmbigNQ went from 44.2 to 42.0 (with tools: 50.0). ChatGPT QA kept small gains without tools (AmbigNQ 51.8 to 55.2), but much less than with tools (62.0).
- Correct reading: the tool adds most of the gain on QA. On math with code execution, much of the gain survives without the tool.
- Source: https://arxiv.org/html/2305.11738v3

### 5. CRITIC: "two corrections roughly double the cost of the baseline"
- Verdict: unsupported. The part of the paper that was fetched says only that time overhead "exhibits a linear relationship with the number of iterations" (Appendix A). No doubling figure was found.
- Source: https://arxiv.org/html/2305.11738v3

### 6. ILF for code: numbers, sample counts and cost
- Verdict: confirmed. Pass@1 / pass@10: zero-shot 26/59, ILF 36/68, gold 22/63, human refinements 33/68, 2-shot InstructGPT 25/59. 195 triples; 44 used for the refiner plus 78 for the final model, 122 in all. 68.9 words, 1.8 bugs, about $23 and 27 minutes per sample. Related vs unrelated feedback: 2.0/13.8 vs 0.4/4.0. No Codex results.
- Caveat: the zero-shot baseline is 26% on the MBPP test split and 31% on the full set (Table 1). The +10 point gain is measured against the 26%.
- Source: https://arxiv.org/html/2303.16749v2

### 7. ILF for summarization: "100 samples of human-written feedback" was sufficient
- Verdict: unsupported. The cited abstract (2303.16755) gives no sample count. It says only that ILF "scales well with the dataset size." The 100-sample figure would need the 2022 paper (arXiv 2204.14146) or the full text. It should not be cited to 2303.16755.
- Source: https://arxiv.org/abs/2303.16755

### 8. PRELUDE/CIPHER: edit distances, preference accuracy, retrieval accuracy, human evaluation
- Verdict: confirmed, but the retrieval figure is missing context.
- Edit distances match: summarization 48,269 to 32,974 (CIPHER-5-MPNET); email 31,103 to 8,391 (CIPHER-5-BERT). The note omits the oracle figure for email, which is 1,851 ± 243.
- Retrieval accuracy on email is 25.45% to 26.57%. That is the random-chance level for email (25%), so retrieval on email is no better than chance. On summarization it is 72% to 82%. The email gain therefore does not come from retrieving the right past preference.
- Human evaluation: CIPHER won 73.3% against ICL-edit, and only 23.7% against the oracle. The note omits the 23.7%. Zero-edit outputs: CIPHER 60%, oracle 76.7%.
- Source: https://arxiv.org/html/2404.15269v3

### 9. RIMRULE: main results and the cross-cutting "+4.6 to +8.0 points"
- Verdict: the per-split numbers are confirmed. The cross-cutting range is wrong.
- Gains by split: ToolHop rand +4.6, ToolHop unseen +8.0, BFCL rand +6.5, BFCL unseen +3.5. The correct range is +3.5 to +8.0.
- Cross-model results are confirmed (GPT-4o ToolHop 58.1 to 57.4 with rules from Llama). Every other transfer case improved, including Llama 4 and o1, so "mixed" overstates the negative side.
- Small-data results (55.2 to 62.1, 46.0 to 60.0, 4 rules) are confirmed. The rule counts are 72 generated and 67 kept on ToolHop, and 151 generated and 121 kept on BFCL.
- The fetched text does not state the number of runs behind the standard deviations. The SFT and GPT-4o function-calling claims were not checked.
- Source: https://arxiv.org/html/2601.00086v2

### 10. Memory-as-a-tool: 0.78 ± 0.10 vs 0.52 ± 0.25 at H=12
- Verdict: confirmed. One model (Sonnet 4.5) and one long-horizon run.
- The note omits the abstract's main claim: memory-augmented models "rapidly match the performance of test-time refinement pipelines while drastically reducing inference cost." That claim is shown only in figures.
- Source: https://arxiv.org/html/2601.05960v2

### 11. Auto-Rubric: 80.91% on RewardBench2 with 70 preference pairs
- Verdict: confirmed, with missing detail. The judge is Qwen3-8B. The rubrics were induced from HelpSteer3 with Qwen3-32B. The 70 pairs were used to build the rubric, not to evaluate it. Rubrics built from UltraFeedback scored 80.54%.
- Source: https://arxiv.org/html/2510.17314v2

### 12. Huang et al.: intrinsic self-correction, oracle stop, debate vs self-consistency
- Verdict: confirmed. GPT-4 GSM8K 95.5 / 91.5 / 89.0. GPT-3.5 CommonSenseQA 75.8 to 38.1. Llama-2 GSM8K 62.0 / 43.5 / 36.5. Oracle: GPT-4 GSM8K 97.5, GPT-3.5 CommonSenseQA 89.7. Self-consistency at 9 responses 88.2 vs debate 83.0.
- Additional figures: GPT-4 HotpotQA with the oracle 49.0 to 59.0. GPT-4-Turbo recovers partly in round 2 (GSM8K 91.5 / 88.0 / 90.0).
- Source: https://arxiv.org/html/2310.01798v2

### 13. EvalGen, and the takeaway that a judge aligned to a rater is "feasible at moderate agreement levels"
- Verdict: the study facts are confirmed. The takeaway is overstated.
- Confirmed: 9 practitioners; 84 medical and 100 product outputs; 68% and 51% good; 3 and 4 criteria; 16 graded outputs per pipeline; criteria drift in 5 of 9 participants.
- The note says EvalGen is "qualitative" and reports no alignment figures. It does report them. Medical pipeline: alignment 48.29%, coverage 0.33, false failure rate 0.10. That is no better than the SPADE baseline. Product pipeline: alignment 66.46%, coverage 0.73, false failure rate 0.39.
- The "moderate agreement" claim rests on Zheng et al.'s "over 80% agreement." That figure is aggregate agreement with crowd and expert preferences on pairwise chatbot comparisons. It is not a judge fitted to one rater's criteria. For that setting, the only measured figure in the note's sources is EvalGen's 48% to 66%.
- Sources: https://arxiv.org/html/2404.12272, https://arxiv.org/abs/2306.05685

## Missing

- **Kamoi et al., "When Can LLMs Actually Correct Their Own Mistakes?" (TACL 2024, arXiv 2406.01297).** This is a critical survey. It finds no successful self-correction from prompted self-feedback, except in tasks that suit it exceptionally well. Self-correction works with reliable external feedback or with large-scale fine-tuning for self-correction. It also finds that many earlier studies used unfair comparisons that overstate the gains. This is the strongest general negative result in the area. https://arxiv.org/abs/2406.01297
- **SCoRe (Kumar et al., arXiv 2409.12917, 2024).** This method trains self-correction with multi-turn RL on self-generated data. It reports +15.6% on MATH and +9.1% on HumanEval self-correction for Gemini models. It supports Kamoi's point that training, not prompting, makes self-correction work. https://arxiv.org/abs/2409.12917
- **GEPA (Agrawal et al., arXiv 2507.19457, 2025).** This optimizer reflects on NL feedback from execution traces to evolve prompts. It reports +6% on average and up to +20% over GRPO with up to 35x fewer rollouts, and over 10% above MIPROv2. It is the direct prompt-optimization route for turning NL feedback into better future runs, and the note does not cover that family (DSPy, TextGrad). https://arxiv.org/abs/2507.19457
- **ACE, Agentic Context Engineering (arXiv 2510.04618, 2025).** This approach keeps an evolving playbook of lessons in the prompt. It names two failure modes of memory and rule stores that rewrite themselves: "brevity bias" (summaries drop domain insight) and "context collapse" (repeated rewriting erodes details). It reports +10.6% on agent tasks and +8.6% on finance through incremental updates. These failure modes bear directly on the note's concern about rule accumulation. https://arxiv.org/abs/2510.04618
- **Xiong et al., "How Memory Management Impacts LLM Agents" (arXiv 2505.16067, 2025).** This is a negative result for memory and experience stores. It finds "experience-following" (similar inputs copy past outputs), error propagation (bad stored experiences compound and degrade later runs) and misaligned replay. It recommends quality control on memory additions and deletions, using later task outcomes as labels. https://arxiv.org/abs/2505.16067
- **Reflexion's own negatives (MBPP, WebShop).** These are in the cited paper but left out of the note. See claim 2.
