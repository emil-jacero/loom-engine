# Fact check: anchoring-credit.md

Checked 2026-11-26 against the cited sources. Each entry gives the claim, the verdict, the correct figure where it differs, and the source.

## Claims

### 1. Who&When: 53.5% agent accuracy, 14.2% step accuracy, 127 systems
- Verdict: confirmed as an abstract quote. Overstated in how the note uses it.
- The abstract gives these numbers. The paper's Table 1 (GPT-4o) shows more. The best step accuracy is 25.51% (step-by-step, algorithm-generated subset, with ground truth). Random guessing gets 19.06% on that subset and 4.16% on the hand-crafted one. All-at-once gets 12.50% and 5.26%, which is below random on the algorithm-generated subset.
- The dataset holds 184 failure logs: 126 algorithm-generated logs from 126 systems, and 58 hand-crafted logs, all from one system (Magentic-One). "127 systems" is 126 plus Magentic-One.
- Source: https://arxiv.org/abs/2505.00212 ; https://arxiv.org/html/2505.00212v3

### 2. Note's inference: "the best measured step-level attribution from automatic LLM judges is about 14%"
- Verdict: wrong.
- In the same paper, step accuracy ranges from 3.5% to 25.5% by method and subset. The point that matters is the comparison with random: on the algorithm-generated subset, the best method beats random by about 6 points. On the hand-crafted subset, it beats random by about 3 to 5 points. Later papers report 36% to 53% (see items 7 to 9).
- Source: https://arxiv.org/html/2505.00212v3 (Table 1)

### 3. Who&When tolerance analysis (±1: 14.66 / 13.79 / 12.07; ±5: 43.10 / 36.21 / 33.62)
- Verdict: confirmed (Table 2, hand-crafted subset). The note's "at ±0 or ±1 step-by-step is best" holds only for ±1. All-at-once leads from ±2 on (±2: 19.83 vs 16.38 vs 18.97).
- Source: https://arxiv.org/html/2505.00212v3

### 4. Who&When: stronger reasoning models (o1, R1) did not help
- Verdict: confirmed, and stronger than stated. Table 4 (hand-crafted subset): o1 raises step accuracy (all-at-once 4.39 to 10.34; step-by-step 7.90 to 13.79), but it lowers all-at-once agent accuracy (54.31 to 41.38). R1 is worse than GPT-4o in three of four cases. The o1 prompt was changed after a policy flag, so the comparison is not clean.
- Source: https://arxiv.org/html/2505.00212v3

### 5. Optimas Table 2: relative improvements (+14.3%, +1.8%, +22.1%, +12.4%, +9.0%) set beside unoptimized to Optimas
- Verdict: overstated framing. The raw values are confirmed.
- The note puts the relative gain right after "unoptimized baseline, Optimas", which reads as a gain over unoptimized. The paper computes it against the best baseline. For PubMedQA that baseline is LLMSelector (67.93), and for HotpotQA it is DSPy (44.90). The gains over unoptimized are much larger: PubMedQA +20.3%, STaRK-Prime +24.1%, HotpotQA +49.3%, BigCodeBench +6.1%. Amazon is the exception: its 14.3% equals the gain over unoptimized, but the best baseline there is HBC (21.55), which gives about +12.5%. So the paper's "11.92% average" depends on one value that does not follow its own rule. With +12.5% for Amazon, the average is about 11.6%.
- The note also leaves out the HBC baseline. Gains over the strongest baseline are small on PubMedQA (+1.8%) and on BigCodeBench (38.92 vs 36.67 unoptimized). The standard deviation on Amazon (±3.78 for unoptimized) is larger than the gap (3 points on 99 test items).
- Source: https://arxiv.org/html/2507.03041v3 (Table 2)

### 6. Optimas is "the only method that improved all five tasks"; DSPy gains on HotpotQA but drops on Amazon
- Verdict: confirmed by Table 2. TextGrad drops below unoptimized on Amazon, PubMedQA, HotpotQA (33.80 to 24.86) and BigCodeBench. DSPy drops on Amazon (21.21 to 18.18) and BigCodeBench. The note misses that TextGrad, as a credit-assignment baseline, made results worse on four of five compound systems in this paper.
- Source: https://arxiv.org/html/2507.03041v3

### 7. TextGrad numbers (GPQA 51.0 / 53.6 / 55.0; MMLU-ML 85.7 to 88.4; College Physics 91.2 to 95.1; LeetCode-Hard 0.26 / 0.31 ± 0.012 / 0.36 ± 0.018; prompt optimization rows; batch 3 x 12 iterations)
- Verdict: confirmed. The 53.6 GPQA figure is OpenAI's reported number at the GPT-4o release, not a baseline that the authors ran. The 0.26 LeetCode zero-shot figure comes from prior work. The text's 23% is GPT-4o zero-shot, and its 7% is GPT-4 zero-shot. So these are two models, not an inconsistency about one model; only 23% vs 0.26 is a real conflict. On Word Sorting and GSM8k, TextGrad only ties DSPy.
- Source: https://arxiv.org/html/2406.07496v1

### 8. DeFA: step accuracy 52.7%; baselines 17.9 / 27.2 / 31.5 step and 62.5 / 46.7 / 54.9 agent
- Verdict: confirmed, with a missing condition. The numbers are for the GLM-5.2 backbone, with both Who&When subsets pooled. The baselines were re-run by the DeFA authors. DeFA's agent accuracy is 72.3%. Across three backbones, DeFA's step accuracy is 48.9% to 52.7%, against 34.8% to 37.5% for the best baseline (binary search). So binary search on newer models already beats the original paper's best result.
- Source: https://arxiv.org/html/2610.01256

### 9. Causal inference method (2509.08682): reaches 36.2 / 18.2 step accuracy
- Verdict: partly confirmed. The abstract says "up to 36.2%" step accuracy and that baselines are "less than 15%". The baseline triples in the note (12.50/5.26, 25.51/7.02, 23.98/6.90) are the Who&When Table 1 values with ground truth. 25.51 is above 15, so the abstract's "less than 15%" baseline claim and those numbers do not agree. I did not verify the 18.2 figure.
- Source: https://arxiv.org/abs/2509.08682

### 10. RAFFLES: Claude Sonnet 4 step accuracy rose from 38.10% to 51.59% (algorithmic) and from 18.20% to 27.59% (hand-crafted)
- Verdict: wrong.
- 38.10 is not a Claude Sonnet 4 baseline. It is a different method from the literature (CORRECT, with GPT-5). 18.20 is another paper's result (the Causal Framework). Against the paper's own baselines with Claude Sonnet 4 (Table 1), the best baseline is binary search: 33.33 to 51.59 on the algorithmic subset, and 20.69 to 22.41 on the hand-crafted subset. The paper is inconsistent with itself: Tables 1 and 8 give 22.41 for hand-crafted, while the introduction, Table 4, Table 9 and the conclusion give 27.59. Its own Table 9 lists FAMAS (41.38) and A2P (29.31) above 27.59 on hand-crafted. The abstract claims only "over 20% and 50%".
- Source: https://arxiv.org/html/2509.06822

### 11. Lightman et al.: process supervision beats outcome supervision; 78% of a MATH subset; active learning about 2.6x data efficiency; about 800,000 labels
- Verdict: confirmed. Exact: 78.2% best-of-1860 on 500 MATH test problems. PRM800K has 800K step labels across 75K solutions to 12K problems. Active learning is "approximately 2.6x more data efficient". The labels are human step-level labels from paid labelers, not end-user feedback. The 78% is a reranking result (pick the best of 1,860 samples), not a better single pass.
- Source: https://arxiv.org/abs/2305.20050 (PDF body checked)

### 12. LangSmith: at most 100 runs or threads per action; no span-level anchoring
- Verdict: confirmed. The docs say "You can add at most 100 runs or threads to an annotation queue in a single action." The page does not mention annotating a span of text.
- Source: https://docs.langchain.com/langsmith/annotation-queues

## Missing

- **TRAIL (Patronus AI, arXiv 2505.08638, 2025).** A benchmark of 148 human-annotated agent traces for finding errors in traces. The best model, Gemini 2.5 Pro, scores 11%. This is a second, independent negative result on LLM judges finding errors in long traces, so the low Who&When numbers do not come from one benchmark alone. https://arxiv.org/abs/2505.08638
- **MAST, "Why Do Multi-Agent LLM Systems Fail?" (arXiv 2503.13657).** 1,600+ annotated traces across 7 frameworks. It gives a taxonomy of 14 failure modes in 3 categories, with inter-annotator kappa 0.88. A failure taxonomy that humans agree on is a way to structure human feedback before attribution. https://arxiv.org/abs/2503.13657
- **AgentDebug / AgentErrorBench (arXiv 2509.25370).** This paper closes the loop from attribution to a better run, which the note's sources do not do. It finds the root-cause step and feeds a correction back, and it reports up to 26% relative gain in task success on ALFWorld, GAIA and WebShop. It also reports 24% higher all-correct accuracy and 17% higher step accuracy than the strongest baseline. These are the authors' own results. https://arxiv.org/abs/2509.25370
- **Huang et al., "Large Language Models Cannot Self-Correct Reasoning Yet" (arXiv 2310.01798, ICLR 2024).** A negative result. Without external feedback, LLMs struggle to self-correct, and revising can make results worse. Any loop where the model judges and fixes itself needs an outside signal, such as a human, a test or ground truth. https://arxiv.org/abs/2310.01798
- **FAMAS and A2P.** RAFFLES's own Table 9 lists these as attribution methods that score higher on the hand-crafted subset (41.38 and 29.31). The note does not name them. Source: https://arxiv.org/html/2509.06822
- **Ground truth.** Who&When reports results with and without the ground-truth answer given to the judge. Without it, step accuracy drops (step-by-step on the algorithm-generated subset goes from 25.51 to 15.31). In a real loop, a human correction is the only ground truth the judge gets, so this ablation matters more than the headline number. https://arxiv.org/html/2505.00212v3
