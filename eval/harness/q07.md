# How well an LLM classifier can tell when it is wrong: confidence signals, how well each is calibrated, and where to set the human-review threshold

**Summary.** An LLM classifier can spot its own errors only moderately well. Most published error-detection AUROCs fall between about 0.55 and 0.80. Every signal misses errors the model makes confidently and repeats on every sample. Token probabilities can be well calibrated in clean multiple-choice formats, but they drift with format, task and output length. Numbers the model states for its own confidence tend to be overconfident, and RLHF makes this worse. Repeated sampling is the best-tested way to rank errors. A different model's disagreement catches some confident errors. When an LLM judges answers, its own confidence is overconfident. Conformal prediction is not a separate confidence score. It is a way to set the threshold, with a statistical guarantee on the error rate among the items the system handles alone. It is the most defensible threshold method, as long as you calibrate on labeled data from the deployed task and recalibrate when anything changes.

## Calibration and error ranking are different properties

A confidence score can fail in two separate ways:

- **Miscalibration:** answers given "90%" are right much less than 90% of the time. Expected calibration error (ECE) measures this.
- **Poor ranking:** wrong answers do not score lower than right ones. AUROC and risk-coverage curves measure this.

Deciding which items a person sees depends mostly on ranking. A NeurIPS 2025 study of 80 LLMs, from 0.6B to 671B parameters, found ECE and AUROC only weakly correlated. It concluded that ["good calibration does not imply strong discriminative ability, and vice versa"](https://arxiv.org/abs/2505.23854). The same study found that [high accuracy does not imply reliable uncertainty](https://arxiv.org/abs/2505.23854). Calibration still matters when a threshold is meant as a probability or an error budget. Ranking decides how much work must go to people to reach that budget.

## The methods compared

| Method | What you need | Calibration evidence | Error-ranking evidence | Main blind spot |
|---|---|---|---|---|
| Token log-probabilities | Logit access | Good with lettered multiple-choice options; RLHF models needed a temperature fix ([Kadavath 2022](https://arxiv.org/abs/2207.05221)); opposite miscalibration in different domains ([Shrestha & Kim 2026](https://arxiv.org/html/2603.00924v2)) | Gets worse as outputs get longer ([Yadkori 2024](https://arxiv.org/abs/2405.01563)) | Format, domain, length |
| Stated number ("80% sure") | Text only | Overconfident ([Xiong 2024](https://arxiv.org/abs/2306.13063)); RLHF pushes it up ([Leng 2025](https://arxiv.org/abs/2410.09724)); still better than conditional probabilities for ChatGPT, GPT-4 and Claude ([Tian 2023](https://arxiv.org/abs/2305.14975)) | Ranks well but takes only a few distinct values ([Sun 2026](https://arxiv.org/abs/2606.22179)) | Coarse and inflated |
| Hedging words, mapped to a score | Text plus a mapping model | Best on average across 80 models on MMLU-Pro ([Tao 2025](https://arxiv.org/abs/2505.23854)) | Same study | Tested on one benchmark |
| Repeated sampling / semantic entropy | k samples plus clustering | Not a probability by itself | Mean AUROC 0.79 ([Farquhar 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750)) | Wrong answers that repeat consistently |
| Different-model disagreement | Several models | Not reported | Adds about 0.05–0.11 AUROC to sampling ([Hamidieh 2026](https://arxiv.org/abs/2604.17112)) | Errors the models share |
| LLM as judge or verifier | A second model | Judges cluster at 90–100% confidence ([Tian 2025](https://arxiv.org/abs/2508.06225)) | GPT-4 verifier false-negative rate up to 97% on some tasks ([Stechly 2024](https://arxiv.org/abs/2402.08115)) | Unsound verification |
| Conformal prediction | A labeled calibration set | Guarantees coverage or risk when future data resemble the calibration data ([Kumar 2023](https://arxiv.org/abs/2305.18404); [Yadkori 2024](https://arxiv.org/abs/2405.01563)) | Only as good as the score it wraps | Distribution shift |

## Token log-probabilities

The foundational 2022 Anthropic study found that large models were [very well calibrated on multiple-choice questions when shown visible lettered answer options](https://arxiv.org/abs/2207.05221). It also found this calibration fragile: replacing one option with "none of the above" [significantly reduced both accuracy and calibration](https://arxiv.org/abs/2207.05221). RLHF policies [looked miscalibrated but became fairly well calibrated after a simple temperature adjustment](https://arxiv.org/abs/2207.05221).

When the model rates its own answer, P(True), the score was [well calibrated few-shot but less so zero-shot](https://arxiv.org/abs/2207.05221). Adding few-shot examples mainly improved calibration rather than AUROC. A trained "do I know this?" probe, P(IK), [partly generalized across tasks but struggled with calibration on new tasks](https://arxiv.org/abs/2207.05221). That is the first warning that a threshold set on one task may not carry over to another.

Later work supports that warning:

- **Different domains, opposite errors.** In a 2026 medical-extraction study, the same span-level log-probability confidence was [underconfident on structured FDA drug labels and overconfident on free-text radiology reports](https://arxiv.org/html/2603.00924v2). Radiology ECE reached 0.525.
- **Long outputs.** In a DeepMind paper, log-probability quality [degraded as responses grew longer](https://arxiv.org/abs/2405.01563). On short TriviaQA answers it was competitive with sampling-based scores.
- **Few distinct values.** In black-box classification, raw log-probabilities [added little ranking over a stated number, and most of their mass sat above 0.99](https://arxiv.org/html/2606.22179). Temperature scaling did not change the ranking, but it spread the scores out.

## Asking the model for a number

The evidence here conflicts, and the outcome depends on what stated confidence is compared against.

- **For ChatGPT, GPT-4 and Claude**, on TriviaQA, SciQ and TruthfulQA, stated confidences were [typically better calibrated than the models' conditional probabilities, often cutting ECE by about half](https://arxiv.org/abs/2305.14975) (EMNLP 2023).
- **In absolute terms**, an ICLR 2024 benchmark of five LLMs found stated confidence [tends to be overconfident](https://arxiv.org/abs/2306.13063). Prompting strategies, sample consistency and aggregation helped only partly. [No technique consistently won, and all struggled on tasks requiring professional knowledge](https://arxiv.org/abs/2306.13063).
- **RLHF is one cause.** An ICLR 2025 paper found that RLHF-trained models [concentrate stated confidence in the high bins](https://arxiv.org/abs/2410.09724). The reward models used in PPO [favor high-confidence responses regardless of quality](https://arxiv.org/abs/2410.09724).
- **The wording matters.** Across 80 models on MMLU-Pro, confidence expressed in hedging words [beat both stated numbers and token probabilities by roughly 10% on AUROC and ECE](https://arxiv.org/abs/2505.23854).

A 2026 study of black-box classifiers adds a practical limit. A single stated number, converted to a class probability, [ranks cases surprisingly well yet takes only a handful of distinct values](https://arxiv.org/abs/2606.22179), a median of about six across 25 model-dataset pairs. That leaves an operator only a few coarse thresholds to choose from. Making ten queries per input and aggregating them [helps weak models but can degrade already-strong ones](https://arxiv.org/abs/2606.22179).

## Repeated sampling

Semantic entropy samples ten answers, groups them by meaning and measures how spread out the groups are. In *Nature* (2024) it reached [a mean AUROC of 0.790 across 30 task-model pairs, against 0.691 for naive entropy and 0.698 for P(True)](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750). It also gave the [highest accuracy while more than 80% of questions were still answered](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750). P(True) edged ahead only at stricter rejection rates, so the best signal can depend on where the threshold sits.

A cheaper variant, answer instability over five samples, reached [AUROC 0.64–0.80 by model, and 0.963 on constraint-following but 0.656 on multiple choice](https://aclanthology.org/2026.acl-srw.72.pdf) in a small 2026 workshop study.

The limit is shared across all sampling methods. Semantic entropy's authors say it [does not address situations in which LLMs are confidently wrong](https://pmc.ncbi.nlm.nih.gov/articles/PMC11186750). In the 2026 study, [9.5% of outputs where all five samples agreed were still wrong, against 61.6% where samples disagreed](https://aclanthology.org/2026.acl-srw.72.pdf). An Oxford preprint names a [model-dependent "confidently wrong regime" of low-entropy hallucinations](https://arxiv.org/abs/2603.21172). In a fact-checking pipeline, [53 of 61 calibration items had all ten samples agreeing](https://ceur-ws.org/Vol-4307/paper33.pdf), which left the sampling score uninformative for most items.

## Conformal prediction

Conformal prediction turns any score into a decision rule with a statistical guarantee, given a labeled calibration set that resembles future data.

- **The guarantee held in a clean setting.** On MMLU with LLaMA-13B, the coverage guarantee [held across all subjects](https://arxiv.org/abs/2305.18404). The size of the answer set [correlated tightly with accuracy](https://arxiv.org/abs/2305.18404), so set size can itself flag uncertain items.
- **No logits needed.** A conformal method built only on repeated API sampling [mostly outperformed logit-based conformal baselines](https://arxiv.org/abs/2403.01216) (EMNLP Findings 2024).
- **Error budgets.** DeepMind's conformal abstention chooses the cutoff so that the error rate among answered queries stays under a chosen bound. It [reliably bounded the hallucination rate](https://arxiv.org/abs/2405.01563), and it abstained far less than log-probability baselines on long answers.

Three findings limit the guarantee in practice:

1. **Shift breaks it.** Calibrating on one MMLU subject and testing on another gave [about 83% coverage against a 90% target](https://arxiv.org/abs/2305.18404).
2. **The score decides the cost.** In the medical study, at a 10% error target, [Llama-4-Maverick sent 19.6% of radiology extractions to review and GPT-4.1 sent 59.3%](https://arxiv.org/html/2603.00924v2), despite similar extraction quality. At a 5% target, [both models sent everything to review](https://arxiv.org/html/2603.00924v2), because their baseline error of 15–20% made the guarantee impossible.
3. **Global thresholds hide failures.** A single global threshold accepted everything on FDA labels. Per-section thresholds [rejected 59.8% of Drug Interactions and 100% of Pediatric Use](https://arxiv.org/html/2603.00924v2).

## A second model as verifier

Using the same model to check itself is weak. Without external feedback, self-correction [lowered accuracy on every benchmark tested](https://arxiv.org/abs/2310.01798) (ICLR 2024). The authors trace this to models that [cannot properly judge the correctness of their reasoning](https://arxiv.org/abs/2310.01798).

GPT-4 used as a verifier of candidate solutions had [false-negative rates of 95.8% on graph coloring and 97% on Mystery Blocksworld](https://arxiv.org/abs/2402.08115). It rejected valid solutions often enough to hurt overall performance. A sound external verifier gave [large gains](https://arxiv.org/abs/2402.08115).

LLM judges show a ["pervasive Overconfidence Phenomenon"](https://arxiv.org/abs/2508.06225): predictions cluster at 90–100% confidence while accuracy falls well below that. An ensemble judge improved calibration in that preprint.

Different models work better as a source of *disagreement* than as judges. Adding disagreement among five different models to self-consistency raised error-detection AUROC on SimpleQA [from 0.59 to 0.70 for GPT-4o and from 0.53 to 0.58 for Claude 3.7 Sonnet](https://arxiv.org/abs/2604.17112). It flagged confident failures that sampling missed.

## Setting the human-review threshold

The evidence supports a procedure rather than a fixed number.

1. **Turn costs into an error budget.** A fact-checking study set escalation by cost ratio. One rule won [whenever a wrong published verdict costs more than 2.5 times a human review](https://ceur-ws.org/Vol-4307/paper33.pdf). For calibrated binary scores, a two-threshold policy works well: auto-accept above one cutoff, auto-reject below another, and send the middle band to review. In one entity-resolution system it reached [F1 above 0.985 with under 3% of pairs reviewed](https://arxiv.org/abs/2601.05974).
2. **Label a calibration set from the real task, model and prompt.** Calibration [does not transfer across tasks](https://arxiv.org/abs/2207.05221), and it [flips direction across domains](https://arxiv.org/html/2603.00924v2). Small labeled sets suffice. DeepMind used [about 1,000 to 4,000 pairs](https://arxiv.org/abs/2405.01563).
3. **Pick the score by its risk-coverage curve, not by ECE**, because the two [barely correlate](https://arxiv.org/abs/2505.23854). Check how many distinct values the score takes, since a stated number may offer [only a few usable thresholds](https://arxiv.org/abs/2606.22179).
4. **Set the cutoff with conformal risk control.** Choose the most permissive threshold whose guaranteed error among automated items stays at or below α ([Yadkori 2024](https://arxiv.org/abs/2405.01563)). Set separate thresholds for distinct segments, because a global one [hides failing categories](https://arxiv.org/html/2603.00924v2). If the baseline error rate is above α, no threshold exists, and the system [sends everything to review](https://arxiv.org/html/2603.00924v2).
5. **Plan for confident errors.** Send any disagreement between samples to a person. Audit a random sample of unanimous outputs, since [9.5% of them can still be wrong](https://aclanthology.org/2026.acl-srw.72.pdf). Consider adding a [different model's disagreement](https://arxiv.org/abs/2604.17112).
6. **Watch class balance.** Selective abstention raised accuracy in the fact-checking study but [cut macro recall from 0.517 to 0.342](https://ceur-ws.org/Vol-4307/paper33.pdf), because minority-class items were escalated wholesale.
7. **Recalibrate after any model, prompt or data change.** The guarantee [fails under shift](https://arxiv.org/abs/2305.18404), and training choices [move confidence](https://arxiv.org/abs/2410.09724).

## What is uncertain

- **Whether stated confidence beats token probabilities for current chat models.** The [2023 result](https://arxiv.org/abs/2305.14975) favors stated confidence. The [80-model result](https://arxiv.org/abs/2505.23854) favors hedging words over both, but token probabilities won for some individual models.
- **How often confident, consistent errors occur in real classification work.** The 9.5% figure comes from [520 prompt-model pairs](https://aclanthology.org/2026.acl-srw.72.pdf), and no general rate exists.
- **Whether thresholds tuned on entropy alone meet strict error targets.** A [2026 preprint](https://arxiv.org/abs/2603.21172) raises doubts, but its strongest claims about a "risk floor" were limited to specific settings.
- **How far conformal guarantees survive real drift.** Evidence comes from MMLU subject swaps and two clinical domains. The [multi-module case has no joint guarantee](https://ceur-ws.org/Vol-4307/paper33.pdf).
- **Head-to-head comparisons are missing.** No source compares all five approaches on the same classification task.
- **LLM-judge calibration fixes** such as ensemble judges come from [unreviewed preprints](https://arxiv.org/abs/2508.06225).
- **The age and size of the evidence.** Much of it uses 7–13B models, single benchmarks, or 2026 preprints and workshop papers. The foundational token-probability results date from [2022](https://arxiv.org/abs/2207.05221).
- **Unattended high-stakes use.** No source shows any signal reliable enough for it. The best mean AUROCs reported are around 0.8.
