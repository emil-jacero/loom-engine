# How well can an LLM classifier tell when it is wrong? Confidence scores, calibration and review thresholds

## Summary

An LLM classifier can partly tell when it is wrong, but its raw confidence is usually miscalibrated, often overconfident after instruction tuning. The label-token probability ranks right above wrong answers best where available: a November 2026 study of 11 open models found AUROC 0.74–0.77 for logit scoring, against 0.57–0.66 for stated numbers or sample voting. Stated numbers cluster at 90–95%. Sampling helps on reasoning tasks but costs 5–10 times as much and misses consistent errors. LLM judges often miss errors and share the classifier's blind spots. Many frontier APIs no longer return log-probabilities. Do not trust any raw score. Label a held-out set of hundreds to about 1,000 items, set the review threshold with a method that bounds error on accepted items, and recalibrate after any model or data change.

## How the methods compare

Two properties matter. AUROC measures how well a score separates correct from wrong answers: 0.5 is chance and 1.0 is perfect. ECE (expected calibration error) measures how far stated confidence is from actual accuracy. For routing decisions to people, AUROC matters more, because a threshold tuned on labelled data can absorb a miscalibrated scale.

| Method | Separating right from wrong (AUROC) | Raw calibration | Extra cost | Main weakness |
|---|---|---|---|---|
| Token log-probabilities | 0.74–0.77 on classification, open models ([Cook & Song 2026](https://arxiv.org/html/2611.25289)); 0.71–0.87 on medical MCQ ([Bentegeac 2025](https://pmc.ncbi.nlm.nih.gov/articles/PMC12396779/)) | Overconfident after instruction tuning | None | Often not exposed by frontier APIs |
| Asking for a number | 0.57–0.66 ([Cook & Song 2026](https://arxiv.org/html/2611.25289)); 0.52–0.68 ([Bentegeac 2025](https://pmc.ncbi.nlm.nih.gov/articles/PMC12396779/)) | Sometimes the lowest raw ECE | None | Values bunch at 90–95% |
| Repeated sampling | 0.73 average for GPT-3.5 with 5 samples ([Xiong et al. 2024](https://arxiv.org/html/2306.13063v2)) | Mixed | 5–10× | Blind to consistent errors |
| Second model / probe | Probes 0.83–0.95 within one task; P(True) 0.45–0.73 ([Orgad et al. 2025](https://arxiv.org/html/2410.02707)) | Judge ECE about 0.22 ([Jung et al. 2024](https://arxiv.org/html/2407.18370v1)) | One more call, or training | Shared blind spots; probes do not transfer |
| Conformal prediction | Not a score; it wraps one of the above | Gives a guarantee instead | A labelled calibration set | Guarantee is marginal and breaks under shift |

## Which score to use

- **Log-probabilities available** (open weights, or an API that returns them): use the normalised probability of the label tokens. This is the best-supported choice for a fixed label set.
- **No log-probabilities:** ask for the top two labels with a probability for each. Add a few samples if the cost is acceptable.

Set the threshold on labelled data in either case. The advice changes if your task is long-form or multi-step reasoning, where sampling did much better. It also changes if new studies of current API models confirm the claim that stated confidence now beats log-probabilities.

## Token log-probabilities

**Base models are well calibrated; tuned models are not.**
- Pre-trained models can be well calibrated on single-letter multiple-choice answers ([Kadavath et al. 2022](https://arxiv.org/html/2207.05221v4)).
- OpenAI reported that the GPT-4 base model was "highly calibrated" and that post-training reduced calibration ([GPT-4 report, 2023](https://arxiv.org/html/2303.08774v6)). This is a vendor statement, and the size of the drop appears only in a figure.
- Across 15 chat models, maximum softmax probability (MSP, the probability of the chosen answer) was consistently miscalibrated. It still predicted correctness, and more accurate models predicted it better ([Plaut et al. 2025](https://arxiv.org/html/2402.13213v4)).
- On census risk tasks, base models were underconfident and instruction-tuned models overconfident ([Cruz et al. 2024](https://arxiv.org/html/2407.14614)).

**Fixes help in varying amounts.**
- Temperature scaling divides the logits by a fitted constant. One temperature, T=2.5, "largely" fixed RLHF calibration on three tasks in a quick test ([Kadavath et al. 2022](https://arxiv.org/html/2207.05221v4)).
- On Llama-2 and Qwen chat models, plain temperature scaling helped only modestly: Llama-2-7b-Chat MMLU ECE went from 0.298 to 0.270. An adaptive method reached 0.125 ([Xie et al. 2024](https://ar5iv.labs.arxiv.org/html/2409.19817v1)).
- Contextual calibration corrects label bias using a content-free input. It raised GPT-3 few-shot accuracy by up to 30 points, but it targets accuracy, not ECE ([Zhao et al. 2021](https://ar5iv.labs.arxiv.org/html/2102.09690)).
- The same paper shows why tuning the threshold matters. A biased SST-2 prompt reached 94% accuracy at p(Positive)=0.68 rather than 0.5.

**Availability (vendor sources, 2025–2026):**
- OpenAI returns at most 20 top tokens. A token outside the top 20 shows −9999.0, so the full label set is visible only if all labels rank in the top 20 ([OpenAI API reference](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create.md)).
- OpenAI's current flagship, GPT-6.2, does not support `logprobs` ([migration guide](https://developers.openai.com/api/docs/guides/latest-model.md)). Reasoning models such as o1 and o3 gave none either ([Plaut et al. 2025](https://arxiv.org/html/2402.13213v4)).
- Anthropic's compatibility layer ignores `logprobs` and returns them empty ([Anthropic docs](https://docs.anthropic.com/en/api/openai-sdk)).
- Gemini 2.5 Flash on Vertex AI offered 1–20 alternatives ([Google, July 2025](https://developers.googleblog.com/unlock-gemini-reasoning-with-logprobs-on-vertex-ai/)). Gemini 3.x models no longer return them, according to a forum reply ([Google forum, Aug 2026](https://discuss.ai.google.dev/t/missing-logprobs-support-in-the-newest-gemini-models-3-1-pro-3-6-flash-on-vertex-ai-and-ai-studio/176557)).

## Asking the model for a number

**Stated confidence is coarse and overconfident.**
- Stated values fall mostly at 80–100%, in multiples of 5. GPT-4's average AUROC was 62.7% ([Xiong et al. 2024](https://arxiv.org/html/2306.13063v2)).
- Low ECE can hide useless ranking. GPT-4 reached ECE 0.064 on GSM8K by giving every answer 100% confidence.
- On classification, Qwen3-32B used only eight distinct values on SST-2, over half of them exactly 95%. That leaves few usable thresholds ([Merdjanovska et al. 2026](https://arxiv.org/html/2608.04899)).

**Evidence on whether it beats log-probabilities conflicts.**
- In favour: [Tian et al. (2023)](https://arxiv.org/html/2305.14975v2) found stated confidence better calibrated for GPT-3.5, GPT-4 and Claude. On TriviaQA, gpt-3.5-turbo ECE was 0.140 for label probability against 0.050 for top-2 stated confidence. However, their "label probability" was estimated from 10 samples, not real log-probabilities.
- Against: on medical questions, the answer-token probability beat stated confidence for all 9 models ([Bentegeac 2025](https://pmc.ncbi.nlm.nih.gov/articles/PMC12396779/)).
- Mixed: on four classification datasets with Qwen3-32B, stated top-2 confidence had AUROC 0.689 against 0.623 for log-probabilities. Weighting the stated digits by their token probabilities did best ([Merdjanovska et al. 2026](https://arxiv.org/html/2608.04899)).
- A single-author 2026 preprint claims stated confidence is now the better signal on post-2025 flagships for LLM-as-judge tasks ([Hsiao 2026](https://arxiv.org/html/2609.10996v1)).

**Prompt and scale choices change the result.**
- Wording matters. Small models do best with a simple "probability your answer is correct" prompt. Large models gain from few-shot prompts, reaching ECE about 0.1 at 70B or more ([Yang et al. 2026](https://arxiv.org/html/2412.14737v2)).
- A 0–20 scale beat 0–100 ([Dai & Wang 2026](https://arxiv.org/abs/2603.09309)).

**Reasoning models give conflicting results.**
- Open 32B reasoning models were better calibrated than their non-reasoning versions in 33 of 36 settings ([Yoon et al. 2025](https://arxiv.org/html/2505.14489v2)).
- o3-mini and others became more overconfident on wrong answers as reasoning effort rose ([Mei et al. 2025](https://arxiv.org/html/2506.18183)).

**Fine-tuning helps.** Training on about 1,000 graded examples beat prompting ([Kapoor et al. 2024](https://arxiv.org/html/2406.08391v2)). ConfTuner cut Llama-3.1-8B ECE from 0.277 to 0.108, though these are the method authors' own numbers ([Li et al. 2025](https://arxiv.org/html/2508.18847)).

## Repeated sampling

Sampling asks the same question several times and uses agreement as confidence.

**Strong on reasoning tasks.**
- With GPT-3.5 and 5 samples, AUROC on GSM8K rose from 54.8% to 92.7%. The average over five tasks was 73.0, but only 60.8 on StrategyQA ([Xiong et al. 2024](https://arxiv.org/html/2306.13063v2)).
- Semantic entropy averaged AUROC 0.790 against 0.691 for naive entropy. This used 10 samples at temperature 1 and is the authors' own result ([Farquhar et al. 2024](https://www.nature.com/articles/s41586-024-07421-0)).

**Cost.**
- Gains appear at 3–5 samples and saturate around 15–20 ([Lyu et al. 2026](https://arxiv.org/html/2402.13904)).
- Typical cost is 5–10 times a single answer ([Kossen et al. 2024](https://arxiv.org/html/2406.15927v1)).
- For reasoning models, each sample costs a full chain of thought. There, self-consistency lagged stated confidence at up to 8 samples ([Del et al. 2026](https://arxiv.org/html/2603.19118)).

**Weak on short answers.** For multiple-choice and short outputs, the LM-Polygraph benchmark recommends single-pass MSP over sampling ([Vashurin et al. 2025](https://arxiv.org/html/2406.15627v3)).

**The main failure is consistent errors.** If the model repeats the same wrong answer, agreement is high and sampling cannot flag it ([Hobelsberger et al. 2025](https://arxiv.org/html/2510.20460v1)). Self-consistency was near chance on SimpleQA for GPT-4o and Claude 3.7 ([Hamidieh et al. 2026](https://arxiv.org/html/2604.17112v1)).

**No single best temperature.** AUROC tended to peak at a sampling temperature of about 0.6–0.8 ([Hobelsberger et al. 2025](https://arxiv.org/html/2510.20460v1)).

## A second model as verifier

**Prompted LLM judges** are LLMs asked to check the classifier's answer.
- On the ReaLMistake benchmark, GPT-4 caught only 11.9–12.6% of GPT-4's errors, against 86–96% for experts. Voting and self-consistency did not help ([Kamoi et al. 2024](https://arxiv.org/html/2404.03602v2)).
- Judges show position bias. GPT-4 gave the same verdict after swapping answer order only 65% of the time ([Zheng et al. 2023](https://arxiv.org/html/2306.05685v4)).
- Judges favour their own text ([Panickssery et al. 2024](https://arxiv.org/html/2404.13076v1)). They also favour models whose mistakes resemble theirs, and errors grow more correlated as models improve ([Goel et al. 2025](https://arxiv.org/html/2502.04313v2)).

**P(True) self-evaluation** asks the model whether its own answer is true. It was poorly calibrated zero-shot ([Kadavath et al. 2022](https://arxiv.org/html/2207.05221v4)) and scored as low as 0.45 AUROC ([Orgad et al. 2025](https://arxiv.org/html/2410.02707)).

**Hidden-state probes** are small classifiers trained on the model's internal activations to predict correctness.
- They reached 0.83–0.95 AUROC within a task. They need white-box access and per-task labels, because they do not transfer across tasks ([Orgad et al. 2025](https://arxiv.org/html/2410.02707)).
- They miss confident, association-driven errors, scoring about 0.48–0.69 on those ([Cheang et al. 2026](https://arxiv.org/html/2510.09033v2)).

**Trained process reward models** (verifiers trained to find the wrong step in a solution) underperformed prompted critics outside their training data ([ProcessBench 2025](https://arxiv.org/abs/2412.06559)).

## Conformal prediction: what it guarantees

Conformal prediction is not a confidence score. It turns any score into a threshold with a statistical guarantee, given a labelled calibration set that is exchangeable with live data. Exchangeable means, roughly, drawn the same way.

**Prediction sets guarantee coverage on average only.**
- Split conformal guarantees that the label set contains the true label at the target rate, averaged over inputs. Errors can concentrate in one group ([Angelopoulos & Bates](https://arxiv.org/html/2107.07511v6)).
- On MMLU with LLaMA-13B, a 90% target gave 91–94% coverage. Sets averaged 2.4–3.7 of 4 options, which is too large to be useful. Coverage fell to about 83% when calibrating on one subject and testing on another ([Kumar et al. 2023](https://arxiv.org/html/2305.18404v3)).

**Error among accepted items needs other methods.** This is the routing question.
- Plain conformal prediction and conformal risk control cannot bound error on accepted items. Learn-then-Test can, with probability 1−δ ([Angelopoulos & Bates](https://arxiv.org/html/2107.07511v6)).
- Conformal Alignment controls the false discovery rate among auto-accepted outputs and sends the rest to humans. A few hundred labels gave good power. Simply thresholding self-confidence at 1−α failed ([Gui et al. 2024](https://arxiv.org/html/2405.10301v3)).
- Trust or Escalate guarantees human agreement on non-escalated items. It kept over 80% agreement at almost 80% coverage ([Jung et al. 2024](https://arxiv.org/html/2407.18370v1)).
- Conformal abstention bounds a joint rate over all queries, not the error among answered ones ([Yadkori et al. 2024](https://arxiv.org/html/2405.01563v1)).

**Guarantees fail under shift.**
- Unanimous wrong peers dropped coverage from 90% to 74% ([Hu & Su 2026](https://arxiv.org/abs/2609.04445)).
- Standard conformal prediction under-covers under domain shift ([Lin et al. 2026](https://arxiv.org/abs/2510.05566)).

**Tools.** [MAPIE v1.6.0](https://github.com/scikit-learn-contrib/MAPIE/releases) adds a Learn-then-Test controller for multiclass risk control. [crepes 0.9.1](https://github.com/henrikbostrom/crepes/releases) supports online recalibration.

## Setting the review threshold

1. **Price the outcomes.** Assign costs to an error and to a human review, with the error cost set to 1. The review cost must be below 1/K for K classes, and below 1 minus the majority-class frequency. Otherwise always guessing is cheaper than deferring ([Hendrickx et al. 2024](https://link.springer.com/article/10.1007/s10994-024-06534-x)).
2. **Check feasibility.** If base error μ exceeds the target error α, you must defer at least (μ−α)/(1−α) of inputs. For example, μ=0.24 and α=0.10 means at least 15.6% go to review. This comes from a non-peer-reviewed preprint ([Kotte 2026](https://arxiv.org/html/2606.29054v2)).
3. **Label a calibration set.**
   - About 1,000 items gives realised coverage of 0.88–0.92 at a 90% target.
   - 102 items gives ±5 points of slack.
   - 2,491 items gives ±1 point ([Angelopoulos & Bates](https://arxiv.org/html/2107.07511v6)).
   - As few as 20 items helped, but with no guarantee ([Plaut et al. 2025](https://arxiv.org/html/2402.13213v4)).
4. **Plot accuracy against coverage, then pick the threshold** with Learn-then-Test or selection with guaranteed risk ([Geifman & El-Yaniv 2017](https://arxiv.org/html/1705.08500v2)), so error on accepted items stays below α with high probability.
5. **Calibrate per class or segment** where errors may cluster. Each segment needs its own labels ([Angelopoulos & Bates](https://arxiv.org/html/2107.07511v6)). Check each task separately: on one of 18 labelling tasks, confidence carried no information ([Ibrahim & Zaki 2026](https://arxiv.org/html/2609.24574v1)).
6. **Recalibrate on change.**
   - Post-hoc calibration fails under shift ([Ovadia et al. 2019](https://arxiv.org/abs/1906.02530)).
   - Vendor versions drift: GPT-4's accuracy on prime-number questions went from 84% to 51% in three months ([Chen et al. 2023](https://arxiv.org/abs/2307.09009)).
   - Static calibration missed the target on 14 of 16 dataset transfers ([Kotte 2026](https://arxiv.org/html/2606.29054v2)).
   - Re-run steps 3–5 on any model update, and monitor live accuracy against the threshold with labelled spot checks.
7. **Do not assume reviewers fix deferred items.**
   - Wrong AI suggestions cut experienced radiologists' accuracy from 82% to 45.5% ([RSNA 2023](https://www.rsna.org/media/press/i/2432)).
   - On average, human–AI teams underperformed the better of human or AI alone ([Vaccaro et al. 2024](https://www.nature.com/articles/s41562-024-02024-1)).
   - Telling clinicians "the AI defers" still raised false negatives ([Jabbour et al. 2026](https://arxiv.org/html/2508.07617)).
8. **Meet legal duties.**
   - EU AI Act Article 14 requires overseers who can recognise automation bias and override outputs. It applies to Annex III systems from 2 December 2027 ([AI Act Art. 14](https://artificialintelligenceact.eu/article/14/)).
   - GDPR Article 22 limits decisions based solely on automated processing ([GDPR Art. 22](https://gdpr-info.eu/art-22-gdpr/)). Council changes are still only a negotiating position ([EU policy blog, Oct 2026](https://euinternetpolicy.wordpress.com/2026/10/23/the-councils-digital-omnibus-mandate-what-it-would-change-in-the-gdpr/)).

## What is uncertain

- **No independent calibration data for current frontier models.** No study measures log-probability calibration on GPT-5.x/6.x, Claude 4.x or Gemini 3.x, and most no longer expose log-probabilities. Which current OpenAI non-reasoning models still return them is undocumented. One preprint says GPT flagships still do, which conflicts with OpenAI's GPT-6.2 guide. Gemini's status keeps changing.
- **Stated confidence versus log-probabilities is unsettled.** Results differ by task, model and prompt. Tian et al.'s comparison used sampled frequencies, not true log-probabilities.
- **Temperature scaling evidence disagrees.** Kadavath (Anthropic 52B) found one temperature largely fixes RLHF miscalibration. Xie (Llama-2 and Qwen) found it leaves models overconfident. No Platt-scaling result for LLM classifiers was found.
- **Reasoning models' calibration conflicts** between Yoon et al. and Mei et al.
- **Consistent errors are not quantified.** No source says what share of errors are made consistently, which sampling and probes cannot catch.
- **No head-to-head on one classification task.** No study compares all five methods, or their conformal deferral rates, on the same LLM classification task.
- **Calibration-set size per segment is not established**, and neither is reviewer accuracy on items deferred by an LLM text classifier.
- **The deferral floor and shift-failure numbers come from single-author preprints** (Kotte; Ibrahim & Zaki) that have not been peer reviewed.
