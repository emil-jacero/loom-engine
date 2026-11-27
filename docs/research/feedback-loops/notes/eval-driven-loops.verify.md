# Fact check: eval-driven-loops.md

Checked 2026-11-26 against the cited sources. Fetches went through a summarizing fetch tool, so table values below are as that tool read them. Verdicts: confirmed, wrong, unsupported, overstated.

## Claims

### 1. Husain error analysis: "at least 30 traces", "roughly 100 diverse traces", first failure, saturation
- Verdict: **confirmed.** All quoted phrases appear verbatim. Published 2025-06-27, modified 2026-09-01.
- Caveat the note already gives: these are recommendations, not measured results.
- Source: https://hamel.dev/blog/posts/evals-faq/why-is-error-analysis-so-important-in-llm-evals-and-how-is-it-performed.html

### 2. Husain LLM judge: 30 to start, about 100 per failure mode, "Below 60 examples", 10-20 / 40-45 / 40-45 split, 30-50 per label, TPR/TNR, 95% agreement at 5% error, "> 90% agreement" in three iterations
- Verdict: **confirmed.** Every figure matches the page text.
- Source: https://hamel.dev/blog/posts/llm-judge/

### 3. EvalGen vs SPADE: defect recall 0.73 vs 0.49, false failure rate 0.39 for both, 84 medical (68% passed), 100 product (51% passed)
- Verdict: **confirmed against the primary paper (Table 1), but the note's use of it in KQ4 is overstated.**
- Primary figures: medical (84 outputs, 27 bad): coverage 0.33 vs 0.33, FFR 0.10 vs 0.10, assertions 3 vs 5. Product (100 outputs, 49 bad): coverage 0.73 vs 0.49, FFR 0.39 vs 0.39, assertions 4 vs 9. The paper calls the metric "coverage", and its own summary is "the same or greater alignment with fewer functions".
- So the recall gain is on one of two pipelines; on the other it ties. KQ4's "reports a defect-recall gain over SPADE" should say "on one of two pipelines, tie on the other". The gain also rests on one pipeline of 100 outputs.
- The user study had **9** industry practitioners. The note's gap "participant counts not available" is now closed.
- Sources: https://arxiv.org/html/2404.12272 ; https://eugeneyan.com/writing/llm-evaluators/

### 4. Zheng et al.: strong judges reach "over 80% agreement, the same level of agreement between humans"; 85% vs 81%
- Verdict: **confirmed, with a missing qualifier.** 85% (GPT-4 vs human) and 81% (human vs human) are the no-tie figures on MT-Bench. With ties counted, GPT-4 vs human is 66% and human vs human is 63% (first turn).
- The note's "around 80-85% agreement" (KQ5) holds only when ties are dropped. Agreement including ties is about two thirds.
- Source: https://arxiv.org/html/2306.05685v4

### 5. Position bias "gpt-3.5 50%, claude-v1 70%"; KQ4 "position bias 50-70% in tested judges"
- Verdict: **overstated precision / partly wrong.** The Yan compilation says 70% for claude-v1. The primary paper's Table 2 (default prompt) gives claude-v1 **75.0%** biased toward the first position (23.8% consistent), gpt-3.5 50.0% biased to first (46.2% consistent), and GPT-4 30.0% biased to first (65.0% consistent). So the range across tested judges is 30% to 75%, not 50% to 70%.
- Source: https://arxiv.org/html/2306.05685v4

### 6. Self-enhancement bias "gpt-4 +10%, claude-v1 +25%", used in KQ4 as evidence of how a judge favours a style
- Verdict: **overstated.** The figures are right, but the authors write that their study "cannot determine whether the models exhibit a self-enhancement bias" because the differences are small and data is limited. The note presents it as established bias.
- Source: https://arxiv.org/html/2306.05685v4

### 7. KQ5: "agreement ... falls to kappa 0.62 for a weaker model at the same percent (Zheng et al. 2023, secondary Yan table)"
- Verdict: **wrong attribution.** The kappa 0.62 (llama-3-8b, 80% agreement) comes from "Judging the Judges" (400 TriviaQA questions), not from Zheng et al. It is a different task (exact-answer QA, not pairwise chat preference), so "at the same percent" compares unlike settings. The figure itself is correct as KQ2 states it: GPT-4 kappa 0.84, llama-3-70b 0.79, human-human 0.97, llama-3-8b 80% agreement but kappa 0.62 (secondary, Yan; primary paper not fetched).
- Source: https://eugeneyan.com/writing/llm-evaluators/

### 8. Miller, "Adding Error Bars to Evals": about 969 questions, at least 1,000; clustered SE up to 3x; MDE 13.2% to 7.5% for K = 1 to 10
- Verdict: **confirmed.** n = (z0.025 + z0.20)^2 (1/9) / 0.03^2 ≈ 969 with sigma^2 = 0; "at least 1,000 questions" is the paper's round figure. Cluster adjustment "up to 3X" (Table 4: DROP 3.05, MGSM 1.88, RACE-H 1.10). MDE 13.2% to 7.5% at n = 198, sigma^2 = 1/6, omega^2 = 1/9; recomputation gives about 13.3% and 7.6%, a rounding difference.
- Note: the clustered inflation is 3x on one dataset of three; on the others it is 1.1x and 1.9x.
- Source: https://arxiv.org/html/2411.00640v1

### 9. TextGrad: GPT-4o GPQA zero-shot 51% to 55%; 20% relative gain on LeetCode-Hard
- Verdict: **confirmed** (abstract wording matches, the LeetCode figure is stated as relative).
- Source: https://arxiv.org/abs/2406.07496

### 10. GEPA: beats GRPO by 6% on average and up to 20%; beats MIPROv2 by over 10% (+12% on AIME-2025); up to 35x fewer rollouts
- Verdict: **abstract quoted correctly; the MIPROv2 figures are not reproducible from the tables, so they are overstated as stated.**
- Resolution of the note's open point: the GRPO gains are **percentage points**. Table 1 (Qwen3 8B): aggregate GRPO 48.91 vs GEPA 54.85 (5.94 points, about 12% relative). Largest gap HotpotQA 62.33 vs 43.33 (19.0 points).
- The six tasks: AIME-2025, LiveBench-Math, HotpotQA, IFBench, HoVer, PUPA. Models: Qwen3 8B (with GRPO) and GPT-4.1 Mini (no GRPO row). GRPO budget: 24,000 rollouts per task.
- MIPROv2: aggregate gaps read from the tables are about 7.0 points (Qwen3 8B) and 6.6 points (GPT-4.1 Mini), not "over 10%". AIME-2025 gaps are about 5 points (Qwen3 8B) and 8 points (GPT-4.1 Mini), not 12. The text cites "margins as high as 11.1%". Treat the MIPROv2 abstract figures as best-case and check the PDF before citing.
- The GRPO comparison exists for one model only.
- Source: https://arxiv.org/html/2507.19457v2

### 11. Braintrust 2026-04-09: "50 to 100 traces per week", 0-3 or pass/fail over 1-10, no measured results
- Verdict: **confirmed.** Dated 9 April 2026. The article reports no study results.
- Source: https://www.braintrust.dev/articles/human-in-the-loop-evals-for-llm-apps

### 12. Humanloop sunset on 2025-09-08
- Verdict: **confirmed.** "The Humanloop platform will be sunset on September 8th, 2025."
- Source: https://humanloop.com/docs/

### 13. arXiv 2508.12792: "published LLM-as-judge benchmarks give kappa point estimates with sample sizes too small to detect 0.05-0.10 differences"
- Verdict: **unsupported (likely miscited).** 2508.12792 is "Bridging Human and LLM Judgments: Understanding and Narrowing the Gap" (Maia Polo et al., NeurIPS 2025). Its abstract proposes a statistical model (Bridge) that maps LLM judge scores to latent human preference and improves agreement on BigGen Bench and Chatbot Arena. It does not mention kappa, power or benchmark sample sizes. Drop the claim or find its real source.
- Source: https://arxiv.org/abs/2508.12792

### 14. arXiv 2511.21140: CIs for judge accuracy covering test and calibration uncertainty, adaptive calibration allocation
- Verdict: **confirmed.** "How to Correctly Report LLM-as-a-Judge Evaluations" (Lee et al.). Correct the date: submitted 2025-11-26, latest revision v4 2026-05-31. It corrects bias from the judge's imperfect sensitivity and specificity, which supports the note's TPR/TNR recommendation.
- Source: https://arxiv.org/abs/2511.21140

## Missing

The note covers eval tooling and judge calibration. It barely covers approaches that feed human feedback directly into later runs, and it omits a key negative result.

- **Feedback memory at inference time (MemPrompt).** Madaan et al., "Memory-assisted prompt editing to improve GPT-3 after deployment", EMNLP 2022 (arXiv 2201.06009, older). A growing memory of past misunderstandings plus the user's clarification is retrieved for similar new queries and added to the prompt. No retraining. A simulated user "substantially" raised accuracy on four tasks; the abstract gives no figures and the feedback is simulated. This is the most direct published form of "human feedback makes the next run better", and the note does not mention it. https://arxiv.org/abs/2201.06009
- **Prompt optimization from human preferences only (APOHF).** Lin et al., "Prompt Optimization with Human Feedback", 2024-05-27 (arXiv 2405.17346, older). Tunes a black-box LLM's prompt using only pairwise preference judgments and picks which prompt pair to ask about next. Reported to find good prompts with few preference queries. Negative caveat: the "human" feedback in all experiments is simulated from exemplar datasets or a reward model. https://arxiv.org/abs/2405.17346
- **Learning from natural-language feedback by finetuning (ILF).** Scheurer et al., "Training Language Models with Language Feedback at Scale", TMLR (arXiv 2303.16755, older). Generate refinements conditioned on written feedback, select the best, finetune on it. Language feedback plus comparison feedback beats either alone and reaches human-level summarization. Relevant as the weight-update alternative to prompt or memory edits. https://arxiv.org/abs/2303.16755
- **Negative result: self-correction without external feedback fails.** Huang et al., "Large Language Models Cannot Self-Correct Reasoning Yet", ICLR 2024 (arXiv 2310.01798, older). Without an external signal, models fail to correct their reasoning and sometimes get worse after revising. Implication for the loop: the improvement signal has to come from outside the model (humans, tests, or a calibrated judge); a model reviewing itself is not a substitute. https://arxiv.org/abs/2310.01798
