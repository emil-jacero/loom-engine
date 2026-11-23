# How Well Can an LLM Classifier Tell When It Is Wrong? Confidence Scores, Their Calibration, and Setting a Hand-Off Threshold

**Summary.** An LLM classifier can tell when it is wrong only partly, and how well depends on how the confidence score is produced. Token probabilities are well calibrated in base models but get worse after RLHF tuning. Confidence the model states in words clusters at 80–100% and barely separates right answers from wrong ones. Sampling several answers and measuring how much they agree separates them much better, at several times the inference cost. A small probe fine-tuned on about 1,000 labelled examples beats prompting. A second model acting as judge is also overconfident unless it is calibrated. Conformal prediction is not a better score. It is a way to turn any score into a threshold with a finite-sample error guarantee, and the guarantee holds only if new data looks like the calibration data. In practice: pick the best score you can afford, recalibrate it on labelled in-domain data, and set the hand-off threshold with a risk-control procedure aimed at a target error rate. Then keep checking it as the data shifts.

## Two questions: calibration and discrimination

"Knowing when it is wrong" covers two different properties:

- **Calibration:** among items given 80% confidence, about 80% are correct. It is usually measured as expected calibration error (ECE).
- **Discrimination:** wrong answers get lower scores than right ones. It is measured by AUROC, or by the risk–coverage curve used in selective classification ([Geifman & El-Yaniv 2017](https://arxiv.org/abs/1705.08500)).

The hand-off decision depends mostly on discrimination. A threshold only helps if errors cluster below it. Calibration matters because it lets the threshold be read as a probability and priced. A score can have low ECE and still be useless for routing. [Xiong et al. (ICLR 2024)](https://arxiv.org/html/2306.13063) found that better prompts reduced ECE while failure prediction stayed close to random (AUROC around 0.5).

## Method 1: Token log-probabilities

Here the score is the probability the model assigns to the label token, or the mean log-probability of the answer sequence.

**Evidence.**
- Large pretrained models are "well-calibrated on diverse multiple choice and true/false questions" when the question is in the right format ([Kadavath et al. 2022](https://arxiv.org/abs/2207.05221)).
- The GPT-4 report shows near-perfect calibration on an MMLU subset for the pretrained model (ECE 0.007). After post-training with PPO, ECE rose to 0.074 ([OpenAI 2023](https://arxiv.org/abs/2303.08774)).
- For RLHF-tuned chat models (ChatGPT, GPT-4, Claude), confidence stated in words "often" cut ECE by about 50% relative to token probabilities ([Tian et al. 2023](https://arxiv.org/abs/2305.14975)).
- With LLaMA-13B on MMLU, softmax ECE ranged from about 1% to 7% across subjects. Maximum calibration error was large, meaning the model was over- or under-confident at particular confidence levels ([Kumar et al. 2023](https://arxiv.org/html/2305.18404)).
- In few-shot classification, label probabilities are skewed by the prompt format, the order of examples and the label wording. A simple "contextual calibration" correction recovers much of the lost accuracy ([Zhao et al. 2021](https://arxiv.org/abs/2102.09690)).

**In practice.** This is the cheapest signal: one forward pass. For a closed label set where you have logit access, it is a good starting point, especially after temperature scaling on held-out data ([Guo et al. 2017](https://arxiv.org/abs/1706.04599)). It is weaker for free-text output, where sequence probability mixes up "how to phrase it" with "what to say". Many hosted APIs expose only partial log-probabilities or none.

## Method 2: Asking the model for a number

Here the prompt asks the model to state its confidence in words, for example "Confidence: 0–100".

**Evidence.**
- Models mostly report confidence "between 80% and 100%, often in multiples of 5" ([Xiong et al.](https://arxiv.org/html/2306.13063)).
- Average failure-prediction AUROC for this vanilla prompt was 51.3 (GPT-3) to 62.7 (GPT-4). Average ECE was 37.7 for GPT-3.5 and 18.0 for GPT-4 ([Xiong et al.](https://arxiv.org/html/2306.13063)).
- Prompts that ask for the top-k answers or self-probing reduce overconfidence, but returns shrink for stronger models ([Xiong et al.](https://arxiv.org/html/2306.13063)).
- Prompting alone is "insufficient to achieve good calibration." Fine-tuning on about 1,000 graded correct and incorrect answers beat the baselines. Probes trained on the model's internal features worked best, and such estimators could judge other models' outputs too ([Kapoor et al. 2024](https://arxiv.org/abs/2406.08391)).
- Reasoning models are better at this. Across six models and six datasets, reasoning models were better calibrated than their non-reasoning counterparts in 33 of 36 settings ([Yoon et al., NeurIPS 2025](https://arxiv.org/html/2505.14489v2)). A separate study found the gains clearer on reasoning benchmarks than on factual ones, and saw some small reasoning models do worse ([EMNLP 2025](https://arxiv.org/html/2504.06564v3)).
- In social-science annotation, verbalized confidence did track accuracy well enough to cut the number of human labels needed by over 25% while keeping inference valid ([Gligorić et al. 2024](https://arxiv.org/html/2408.15204v2)).

**In practice.** Stated confidence works with any API and costs almost nothing. As a raw number it is a weak score. It becomes usable once remapped (for example with isotonic regression on labelled data), or when the model is a reasoning model or has been fine-tuned to report confidence.

## Method 3: Repeated sampling (consistency)

Here you sample N answers at temperature above zero and use their agreement as the score. Options include the share that match the majority, entropy over answers, or *semantic* entropy over clusters of answers that mean the same thing.

**Evidence.**
- On GPT-3.5, five samples with consistency aggregation raised average AUROC from 56.4 to 73.0. On GSM8K it rose from 54.8 to 92.7 ([Xiong et al.](https://arxiv.org/html/2306.13063)).
- Consistency-based calibration beat existing post-hoc methods on nine reasoning datasets, and more samples helped ([Lyu et al. 2024](https://arxiv.org/abs/2402.13904)).
- Semantic entropy with ten generations reached an average AUROC of 0.790 across 30 model–task pairs. Naive entropy scored 0.691, P(True) 0.698 and embedding regression 0.687 ([Farquhar et al., *Nature* 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750)).
- The *Nature* authors state that the method "explicitly does not directly address situations in which LLMs are confidently wrong," and does not help "when LLM outputs are systematically bad" ([Farquhar et al.](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750)). A model that gives the same wrong answer every time looks certain.
- Follow-up work matched the detection quality with 53% of the samples ([2025 preprint](https://arxiv.org/pdf/2504.03579v2.pdf)).

**In practice.** Of the black-box scores, sampling is the strongest at ranking errors, but it costs N times as much inference. For a classifier with a closed label set, the share agreeing with the majority vote is simple to compute and needs no clustering. Expect the biggest gains on tasks where errors are random rather than systematic.

## Method 4: A second model as verifier or judge

Here a separate model (or the same model in a separate call) judges whether the label is correct. Options include P(True), an LLM-as-judge prompt, or a trained verifier.

**Evidence.**
- Self-evaluation with P(True) showed "encouraging performance, calibration, and scaling," and improved when the evaluator first saw several of its own samples ([Kadavath et al.](https://arxiv.org/abs/2207.05221)).
- As a standalone score in the semantic-entropy comparison, P(True) trailed sampling (0.698 vs 0.790 AUROC) ([Farquhar et al.](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750)).
- LLM judges show a "pervasive" overconfidence, with stated confidence "significantly" above their actual accuracy ([Tian et al. 2025](https://arxiv.org/html/2508.06225v2)).
- Much of judges' apparent self-preference may come from the judge's own uncertainty rather than real bias ([Roytburg et al. 2026](https://arxiv.org/pdf/2601.22548v3)).
- The strongest positive result is *Trust or Escalate*. It calibrates judge confidence (by simulating a panel of annotators), sends uncertain cases on to stronger models, and *provably* guarantees human agreement at a chosen level. On a Chatbot Arena subset it guaranteed over 80% human agreement with almost 80% coverage. GPT-4 alone almost never reached 80% agreement ([Jung et al., ICLR 2025](https://arxiv.org/abs/2407.18370)).
- In annotation work, combining confidence thresholds with disagreement between models cut human effort by 24–45% without notable loss of quality ([Tavakoli & Zamani 2025](https://arxiv.org/abs/2507.00543)).

**In practice.** A verifier is most useful when it is *different* from the classifier: another model family, or a model given different context such as retrieved evidence. That way its errors are less correlated with the classifier's. A raw judge score needs calibrating just like any other score.

## Method 5: Conformal prediction

Conformal prediction is a different kind of tool. It takes *any* score, including the four above, and a labelled calibration set, and outputs a prediction set or an accept/reject threshold. The guarantee is that the error rate stays at or below α on average, provided calibration and test data are exchangeable, meaning they come from the same distribution ([Angelopoulos & Bates](https://arxiv.org/abs/2107.07511)).

**Evidence.**
- With LLaMA-13B on MMLU at a 90% target, coverage came out at 91–94%. Set size was strongly negatively correlated with accuracy, so a set with more than one label is a natural signal to send the item to a person ([Kumar et al.](https://arxiv.org/html/2305.18404)).
- When calibration used one subject and testing used another, coverage fell to about 83%. This is a direct demonstration of what happens when exchangeability fails ([Kumar et al.](https://arxiv.org/html/2305.18404)).
- In robot planning, conformal sets were used so the robot asks a human for help only when the set contains more than one option ([Ren et al. 2023](https://arxiv.org/abs/2307.01928)).
- For free text, conformal factuality makes outputs less specific until they meet 80–90% correctness guarantees ([Mohri & Hashimoto 2024](https://arxiv.org/abs/2402.10978)).
- Conformal Alignment picks a data-dependent threshold so that a set fraction of *auto-accepted* outputs meet the quality criterion. That is exactly the question a hand-off rule asks ([Gui et al. 2024](https://arxiv.org/abs/2405.10301)).

**In practice.** Conformal prediction does not make a weak score discriminate better. A poor score simply produces large sets, which means more cases go to people. What it adds is an error guarantee you can defend, on the items the model decides alone.

## Comparison

| Method | Access needed | Extra cost | Calibration out of the box | Ability to separate errors | Main failure mode |
|---|---|---|---|---|---|
| Token log-probs | Logits | ~none | Good in base models; worse after RLHF ([OpenAI](https://arxiv.org/abs/2303.08774)) | Moderate; sensitive to prompt and format ([Zhao et al.](https://arxiv.org/abs/2102.09690)) | Not available on many APIs; miscalibrated after tuning |
| Stated confidence | Black box | ~none | Poor: 80–100% clustering ([Xiong et al.](https://arxiv.org/html/2306.13063)) | Near chance (AUROC ~0.51–0.63) | Overconfidence; better with reasoning models or fine-tuning |
| Fine-tuned probe | Weights or LoRA | ~1,000 labels, one-off ([Kapoor et al.](https://arxiv.org/abs/2406.08391)) | Good | Beats prompting baselines | Needs open weights; drifts under shift |
| Repeated sampling / semantic entropy | Black box | ×5–10 inference | Fair, better after remapping | Best black-box (AUROC ~0.73–0.79) ([Farquhar et al.](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750)) | Misses errors the model repeats every time |
| Second-model verifier | Black box | ×1–2 inference | Overconfident if raw ([Tian et al.](https://arxiv.org/html/2508.06225v2)) | Good with calibration and cascading ([Jung et al.](https://arxiv.org/abs/2407.18370)) | Errors correlated with the classifier |
| Conformal layer | Any score + labelled set | Calibration labels | Guaranteed coverage or risk if exchangeable | Inherits the score | Guarantee breaks under shift ([Kumar et al.](https://arxiv.org/html/2305.18404)) |

## Setting the threshold for human review

1. **Fix the target first.** Decide what you are controlling: the maximum acceptable error rate among auto-decided items, or the share of items that must be decided automatically. Better still, put a price on the trade-off. If a wrong automatic decision costs *C_err* and a human review costs *C_rev*, send the item to a person when P(wrong) × *C_err* > *C_rev*. That comparison is only meaningful if the score is calibrated.
2. **Build a labelled set from the deployment data.** Use recent production traffic, labelled by the people who will do the reviewing. About 1,000 examples was enough to train strong probes ([Kapoor et al.](https://arxiv.org/abs/2406.08391)). Conformal sets with fewer than about 50 calibration points showed visible variance from trial to trial ([Kumar et al.](https://arxiv.org/html/2305.18404)).
3. **Choose the score by its risk–coverage curve,** not by ECE. Plot error on accepted items against the share accepted, for each candidate score (log-prob, majority-vote share, verifier, or a combination). Combining scores often helps: in Xiong et al., merging stated confidence with consistency gave the best results ([Xiong et al.](https://arxiv.org/html/2306.13063)).
4. **Recalibrate on one split and set the threshold on another.** Fit a temperature or isotonic mapping on one part of the data. Then choose the threshold with a finite-sample procedure such as conformal risk control ([Angelopoulos et al.](https://arxiv.org/abs/2208.02814)), Learn-then-Test ([Angelopoulos et al.](https://arxiv.org/abs/2110.01052)), or the Conformal Alignment selection rule ([Gui et al.](https://arxiv.org/abs/2405.10301)). Choosing the point on the empirical curve where error looks low enough tends to overfit the calibration set.
5. **Set thresholds per class or segment when errors differ in cost.** Even with good average calibration, MMLU subjects had large maximum calibration error ([Kumar et al.](https://arxiv.org/html/2305.18404)). A threshold that works on average can be unsafe for a rare, expensive class.
6. **Consider a cascade.** A cheap model decides confident cases, a stronger model takes the next tier, and humans see the rest. Cascades kept guarantees while covering most items ([Jung et al.](https://arxiv.org/abs/2407.18370)) and cut human effort by a quarter to nearly half in annotation ([Tavakoli & Zamani](https://arxiv.org/abs/2507.00543)).
7. **Monitor and recalibrate.** Calibration of neural models degrades under distribution shift ([Ovadia et al. 2019](https://arxiv.org/abs/1906.02530)), and the conformal guarantee depends on exchangeability. Audit a random sample of auto-decided items continuously, not only the ones below the threshold. Re-fit when the measured error goes above the target. A model or prompt change counts as a new model and needs new calibration.

## What is uncertain

- **Few LLM *classification* benchmarks.** Most evidence comes from question answering, MMLU-style multiple choice, and maths. How well these results carry over to domain classifiers (support tickets, moderation, medical coding) is mostly unmeasured. The annotation studies are the closest match.
- **Fast-changing model generations.** Many key figures come from models of 2022–2024 (GPT-3.5, GPT-4, LLaMA-2). Reasoning models appear better calibrated in stated confidence, but results vary by task ([EMNLP 2025](https://arxiv.org/html/2504.06564v3)). No source settled whether the RLHF calibration penalty still applies to current frontier models.
- **Errors the model is confident about.** Sampling-based methods admit they miss them ([Farquhar et al.](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750)). No source showed a black-box method that reliably catches systematic errors without external labels or evidence.
- **How independent the verifier is.** How much a second model's errors overlap with the first model's, and whether mixing model families fixes that, was argued but not measured in a way that generalizes.
- **Guarantees under drift.** Conformal and risk-control guarantees assume exchangeability, and the evidence shows coverage drops when the topic shifts. How often production data drifts enough to break them, and how much calibration data is needed to restore them, was not settled.
- **Benchmarks for combined scores.** No head-to-head study compared every method under one protocol on the same classification tasks and costs. The rankings in the table are pieced together from separate papers with different metrics.
- **Unverified preprints.** Some 2025–2026 preprints cited here (on judge overconfidence and self-preference) were seen only as abstracts. Their specific numbers need checking against the full texts.
