# Evaluation-driven workflow change in production tooling

Survey date: 2026-11-26. Each source carries its date. Items marked **(older)** predate 2025. Vendor claims are kept apart from independent measurements. Where a number came through a secondary compilation rather than the primary paper, that is stated.

Method note: several vendor pages were only reachable through search snippets or a summarizing fetch. Where a claim rests on that, it is flagged "(search snippet)" or "(summarized fetch)". Verify those before relying on them.

## KQ1. How do tools turn human feedback into datasets, regression tests and workflow changes?

### Takeaway
Every surveyed tool follows the same shape: capture traces, attach human scores, comments or corrections through a queue, promote reviewed items into a dataset, and run the same scorers in experiments or CI. None of the vendor docs reviewed reports a measured effect of this loop on product quality. The published evidence is about judge alignment, not about end-to-end improvement.

### Cited Findings
- **LangSmith** supports single-run and pairwise annotation queues, with rubric forms (feedback configs) attached per queue, and a queue can have a default dataset for "Add to Dataset" (search snippet, undated, [LangChain annotation queues docs](https://docs.langchain.com/langsmith/annotation-queues); [LangChain queue announcement](https://www.langchain.com/blog/announcing-data-annotation-queue)). The same docs describe using LLM-as-judge evaluators to bootstrap labels, then refining with human annotation (search snippet, [LangSmith evaluation page](https://www.langchain.com/langsmith/evaluation)).
- **Langfuse** annotation queues collect scores (configured score dimensions), comments and corrected outputs. Items are added from traces, observations or sessions. The page says queues help align LLM-as-a-Judge with human labels. It does not say how queue items become dataset items and does not describe regression or experiment comparison features (summarized fetch, undated; the video filename suggests about 2025-12-19, which is an inference). Source: [Langfuse annotation queues](https://langfuse.com/docs/evaluation/evaluation-methods/annotation-queues).
- **Braintrust** human review: review scores are configured per project; a reviewer's scores are stored separately and numeric scores are averaged on the parent span. Reviewed rows can be "promoted" into golden datasets (search snippet and docs, undated; [Braintrust human review](https://www.braintrust.dev/docs/annotate/human-review)). A Braintrust blog post dated **2026-05-21** describes the cycle: reviewers copy a notable trace into a golden dataset and write an `expected` value; rows then run in experiments and CI; reviewed patterns become heuristic or LLM-judge scorers calibrated to human labels. It reports **no metrics** (summarized fetch; vendor-authored; [Braintrust golden datasets post](https://www.braintrust.dev/blog/human-review-golden-datasets)).
- **Braintrust** article dated **2026-04-09** (vendor-authored, promotional wording) recommends sampling "50 to 100 traces per week, weighted toward priority samples and edge cases," and 0-3 or pass/fail scales over 1-10. It gives **no** count of human labels, no inter-rater agreement and no measured improvement. It calls 50-100 a "practical starting point," not tested (summarized fetch; [Braintrust human-in-the-loop article](https://www.braintrust.dev/articles/human-in-the-loop-evals-for-llm-apps)).
- **Arize Phoenix / Arize AX** docs describe the loop: annotate a sample, build an evaluator on it, run experiments, keep changes that measurably help. Annotations are stored as dataset-row metadata. For alignment they recommend a fixed sample of "typically 50 to a few hundred" labelled examples including edge cases, comparing evaluator labels to humans with accuracy, bias, and per-label precision/recall, stratified by slice (search snippet, undated; [Arize align evals to human feedback](https://arize.com/docs/ax/evaluate/align-evals-to-human-feedback); [Phoenix cookbook](https://www.arize.com/docs/phoenix/cookbook/human-in-the-loop-workflows-annotations/using-human-annotations-for-eval-driven-development.md)). The Phoenix concept page URL returned 404 at fetch time, so Phoenix-specific specifics are not verified.
- **Weights & Biases Weave** requires creating a "Human Annotation" scorer (boolean or integer type) before annotating; feedback can be emoji reactions, comments, or structured data; datasets can be built from traces and evaluations in the UI (search snippet, undated, mostly marketing pages; [W&B Weave feedback docs](https://docs.wandb.ai/weave/guides/tracking/feedback)).
- **Humanloop** (older, now closed): its docs carry a sunset notice that the platform "will be sunset on September 8th, 2025," with a migration guide for exporting data. As of 2026-11-26 that date has passed, so this is a negative data point about vendor longevity for the tooling layer, not a design finding (summarized fetch; [Humanloop docs](https://humanloop.com/docs/)).

### Inferences
- The consistent design across vendors is queue-based labelling, then promotion into a dataset, then scorers run in CI. The differences are in the granularity of the scored unit (run, span, trace, session) and whether pairwise comparison is offered.
- Vendor docs describe the mechanism but almost none report outcome measurements. The mechanism is therefore well documented and its effect is largely unmeasured in public.
- Calibrating an LLM judge against human labels is presented as the step that makes automated scorers trustworthy, so most tools treat human labels as ground truth for judges rather than as direct training signal.

### Gaps
- None of the vendor docs reviewed states how credit is assigned to the component that caused a failure (prompt, retrieval step, tool call). Span-level scores are the closest thing, and no doc shows how they map to a specific prompt edit.
- How a queue item becomes a regression test, and what counts as a regression, is not specified in the Langfuse docs. The LangSmith and Braintrust docs describe it only at a workflow level.
- Phoenix product docs were not reachable as a primary page during this survey.

---

## KQ2. What do practitioners recommend for the loop: error analysis, failure taxonomies, small labelled sets, judges calibrated to humans?

### Takeaway
The practitioner consensus is to start from manual error analysis of real traces, build a failure taxonomy by open coding, and only then write evaluators. Judges are calibrated to a labelled human set and reported as TPR/TNR, not raw agreement. The numbers in these write-ups are recommendations, not measured results.

### Cited Findings
- **Hamel Husain (with Shreya Shankar)** calls error analysis the most important activity in evals and says it determines which evals to write. The process: build a dataset of representative traces (synthetic if none exist); a single domain expert open-codes them, annotating "at least 30 traces yourself before reviewing suggestions from an agent," focusing on the first failure in each trace; axial coding groups notes into a failure taxonomy and counts each category; iterate until "theoretical saturation." He cites "roughly 100 diverse traces" as a working pool for the human-agent loop (summarized fetch; published **2025-06-27**, last modified 2026-09-01 per the page; [Husain, error analysis](https://hamel.dev/blog/posts/evals-faq/why-is-error-analysis-so-important-in-llm-evals-and-how-is-it-performed.html)).
- **Husain** warns against writing a rubric before looking at data (search snippet; [Husain, Automating Error Analysis](https://hamel.dev/notes/llm/ai-product-engineering/evals-error-analysis.html)).
- **Husain, LLM judge post** dated **2024-10-29** (last modified 2026-09-01): discovery sample of about 30 examples, then keep labelling until no new failure modes appear. Validation: about **100 labelled examples per failure mode**, with "Below 60 examples, the confidence intervals are often too wide." Split 10-20% train (few-shot), 40-45% dev, 40-45% test, aim for 30-50 Pass and 30-50 Fail in dev and test. Report TPR and TNR separately, since a judge that always predicts Pass gets 95% agreement on a 5% error rate. One reported case reached "> 90% agreement" with a domain expert in three iterations on a roughly balanced set, with no TPR/TNR given (summarized fetch; [Husain, LLM judge](https://hamel.dev/blog/posts/llm-judge/)).
- **Shankar et al., "Who Validates the Validators?"** (arXiv:2404.12272, submitted **2024-04-18**; UIST 2024). EvalGen asks users to grade a subset of outputs, then selects the LLM-generated evaluator implementation (prompt or code) that best matches those grades. Qualitative study: overall support, alignment described as subjective and iterative. Coined "criteria drift": grading outputs changes the criteria users hold. Some criteria depend on which outputs were seen. The abstract reports **no** accuracy or agreement figures (fetched abstract; [arXiv abstract](https://arxiv.org/abs/2404.12272)). A compiled comparison table (secondary; Yan survey, below) gives EvalGen vs SPADE on product evals: defect recall **0.73 vs 0.49**; false failure rate 0.39 for both; sample sizes 84 (medical, 68% passed) and 100 (product, 51% passed). Not checked against the paper's tables.
- **Eugene Yan**, "An LLM-as-Judge Won't Save The Product" (dated **April 2025**, search snippet): argues process matters more than the judge; write evals first, then build systems that pass them; human oversight still needed. Source: [Yan, eval process](https://eugeneyan.com/writing/eval-process/).
- **Eugene Yan**, "Evaluating the Effectiveness of LLM-Evaluators" (dated **2024-08-18**). The page is a compilation of many studies. Numbers below come from the compiled table in the fetch and are **secondary**; check each against its primary paper before use:
  - Human expert vs average human correlation 0.8-0.9; LLM vs human 0.3-0.6 (ChatGPT summarization study).
  - gpt-4 average Spearman vs humans 0.514 (G-Eval).
  - Prometheus Pearson 0.897 vs gpt-4 0.882; 58.6% human preference over gpt-4.
  - MT-Bench / Chatbot Arena: gpt-4 to human agreement 85% (excluding ties) vs 81% human-human; position bias gpt-3.5 50%, claude-v1 70%; self-enhancement gpt-4 +10%, claude-v1 +25%.
  - "Judging the Judges" (400 TriviaQA): Cohen's kappa gpt-4 0.84, llama-3-70b 0.79, human-human 0.97; llama-3-8b 80% agreement but kappa 0.62. This shows raw agreement overstating chance-corrected agreement.
  - Fine-tuned judges (JudgeLM, PandaLM, Auto-J, Prometheus) underperformed gpt-4 on generalizability and fairness; some fell below chance on fairness (LLMBar).
  - Panel of judges (PoLL): one-seventh the cost of gpt-4, higher human correlation, reported with Cohen's kappa.
- **Judging LLM-as-a-judge** (Zheng et al., arXiv:2306.05685, submitted **2023-06-09**, **(older)**): abstract claims strong judges reach "over 80% agreement, the same level of agreement between humans"; names position, verbosity and self-enhancement bias; no figures in abstract, full numbers are in the HTML version. Source: [arXiv abstract](https://arxiv.org/abs/2306.05685).
- **Braintrust** (2026-05-21, see KQ1) advises that long rubrics increase reviewer inconsistency, so start small, and that judge-human alignment "can drift and needs periodic recalibration."

### Inferences
- The practitioner recipe is a funnel: about 30 traces to discover failure modes, about 100 to validate per failure mode, then a judge tested on a held-out split. This is the most concrete labelling-budget guidance found, but it is a recommendation without a cited experiment behind the specific numbers.
- Reporting TPR/TNR or Cohen's kappa instead of percent agreement is supported by the arithmetic in the Husain post and by the Judging-the-Judges figures (llama-3-8b: 80% agreement vs kappa 0.62).
- The EvalGen "criteria drift" finding implies that a fixed, pre-written evaluator can encode criteria that change once people see outputs. This argues against freezing the rubric early.

### Gaps
- No independent measurement compares error-analysis-first workflows against rubric-first workflows on a shared outcome. The practitioner claim that error analysis is the "most important" step is not backed by a reported experiment in the sources read.
- The Yan table is a compiled secondary source; individual figures were not checked against the primary papers in this survey.
- The Shankar paper's user-study participant counts and quantitative results were not available from the abstract.

---

## KQ3. How many labels or runs are needed before a change can be trusted, and how are regressions caught?

### Takeaway
Statistical methods for comparing two models on a fixed eval set are published and specific (paired standard errors, power formulas). The minimum-label guidance for judges is practitioner-set (about 60 for CIs, about 100 per failure mode) and not derived from a published power analysis. Regression detection is described in vendor docs as CI-gated scorers, with no published false-alarm or detection-rate measurement found.

### Cited Findings
- **Miller, "Adding Error Bars to Evals"** (arXiv:2411.00640, submitted **2024-11-01**, stat.AP). Recommends reporting standard errors beside means; **paired** standard errors when comparing models ("We therefore recommend using the paired version of the standard error estimate wherever practicable"); clustered SEs when questions are grouped (up to about 3x the naive error on the paper's datasets); resampling each question K times to lower variance. Power formula (Eq. 9) and minimum detectable effect (Eq. 10) are given. Worked example: to detect a fixed effect of δ = 0.03 at 80% power and alpha 0.05 with ω² = 1/9 and no per-question noise, about **969 independent questions**, so the paper concludes new evals should contain at least 1,000 questions. Resampling K from 1 to 10 lowered the minimum detectable effect from 13.2% to 7.5% in the paper's example (my recalculation from Eq. 10 gives about 7.6%, which the paper may have rounded). Source: [arXiv HTML v1](https://arxiv.org/html/2411.00640v1); the formulas were read from the summarized HTML fetch and should be checked against the PDF before use.
- **Paired tests on the same items** are the recommended tool for before/after prompt comparisons: McNemar's test (search snippet, practitioner blog, undated), and paired bootstrap CIs on judge-minus-human differences (search snippet, 2026 preprint). Source leads only: [Judging-judge CI write-up](https://dev.to/maya_andersson_dev/your-llm-as-judge-eval-set-is-too-small-here-is-the-math-2iac); [Calibration set size](https://dev.to/maya_andersson_dev/calibration-set-size-for-llm-as-judge-when-50-traces-is-enough-and-when-200-is-mandatory-d1d). Both are unvetted blog posts.
- A blog rule of thumb says that with kappa around 0.6 and a 95% CI width no more than 0.10, about **200 paired labels** are needed. The derivation was not verified; treat as unvetted.
- A search snippet reports that many published LLM-as-judge benchmarks give kappa point estimates with sample sizes too small to detect 0.05-0.10 differences between judges, so published judge rankings may be within sampling noise (search snippet; [arXiv 2508.12792](https://arxiv.org/html/2508.12792v2); not fetched).
- A 2025 paper proposes confidence intervals for judge accuracy that account for both test-set and calibration-set uncertainty, with adaptive allocation of calibration samples (search snippet; [arXiv 2511.21140](https://arxiv.org/html/2511.21140v3) listed as "How to Correctly Report LLM-as-a-Judge Evaluations"; not fetched).
- Regression catching in vendor docs: Braintrust's 2026-05-21 post runs golden-dataset rows in CI/CD and says reviewed rows should have a non-blank `expected`, since a blank one "makes a saved trace useless as a regression test" (summarized fetch). Langfuse and Weave pages do not describe regression gates (summarized fetch / search snippet).

### Inferences
- Under Miller's formula, a few dozen to a few hundred items can only detect large differences. A small human-labelled set (30-100) is enough to find failure modes and to sanity-check a judge, not to certify a 2-5 point change in pass rate.
- Pairing matters: the paper's paired SE is what lets a small set detect changes between two versions on the same items, whereas unpaired comparison wastes that. This supports re-running both versions on the same traces before judging a change.
- No source found quantifies how many human raters are needed when raters disagree. The "few raters" question in the brief is effectively unanswered in this survey.

### Gaps
- No published measurement of false-positive or false-negative regression alarms from any vendor CI gate. This is the main missing piece for the "how are regressions caught" question.
- Statistical power with a small number of raters (inter-rater variance, rater-specific bias) is not covered in any primary source read. The 60, 100 and 200 thresholds are practitioner rules of thumb.
- The Miller power example assumes independent questions with zero per-question variance in the model and a sample of 1,000. It does not apply directly to labelled failure-mode sets of 30-100.

---

## KQ4. How do workflow or prompt changes get credit assignment and avoid overfitting to one rater?

### Takeaway
Credit-assignment work mostly comes from prompt optimization research (text-feedback optimizers), not from annotation tools. Its reported gains come from benchmark settings with automatic metrics, not human-rater feedback. Overfitting to one rater is addressed in the judging literature by calibration to several annotators and held-out splits, but no source measured the effect of single-rater bias on a shipped change.

### Cited Findings
- **TextGrad** (arXiv:2406.07496, submitted **2024-06-11**, **(older)**): treats LLM-written textual feedback as a gradient propagated backward through a compound system to revise prompts or code. Reported in its abstract: GPT-4o zero-shot accuracy on Google-Proof QA rose from 51% to 55%; about 20% relative gain on LeetCode-Hard. Other applications have no numbers in the abstract. Source: [arXiv abstract](https://arxiv.org/abs/2406.07496).
- **GEPA** (arXiv:2507.19457, submitted **2025-07-25**; v2 **2026-02-14**): reflective prompt evolution from natural-language traces. Abstract reports outperforming GRPO by 6% on average and up to 20%, outperforming MIPROv2 by over 10% (including +12% on AIME-2025), and using up to 35x fewer rollouts than GRPO. The fetch did not confirm whether the 6% and 20% are percentage points or relative gains, and did not name all six tasks. Source: [arXiv abstract](https://arxiv.org/abs/2507.19457). Note: these are automatic-metric benchmark results, not human-feedback results.
- **EvalGen** (Shankar et al., 2024-04-18; see KQ2) is the only source found that uses human grades to choose among automatically generated evaluators, and it reports a defect-recall gain over SPADE (0.73 vs 0.49, secondary).
- **Judge bias evidence** (Zheng et al. 2023 and the Yan compilation): position bias 50-70% in tested judges; self-enhancement +10% to +25%; these are the main ways a judge can favour one system's style regardless of quality (see KQ2).
- **Braintrust** (2026-05-21): recommends calibrating LLM-judge scorers "against human labels" and recalibrating periodically (summarized fetch; vendor-authored).

### Inferences
- Credit assignment is handled at the span or step level by vendors (scores on spans) and by optimizers (textual gradients per component), but no source shows a human-labelled failure being traced to a specific prompt edit and verified.
- Overfitting to one rater is an unmeasured risk in the sources read. The fixes described are multi-annotator labels and held-out splits, which are standard ML practice rather than LLM-specific evidence.

### Gaps
- No primary source measured rater-specific overfitting in a prompt-change loop.
- TextGrad's and GEPA's gains are on automatic-metric benchmarks. Transfer to human-labelled production failure modes is not measured in any source read.
- The GEPA percentage-point ambiguity is unresolved in this survey.

---

## KQ5. Limitations and negative or contested results

- **Judges are not interchangeable with humans.** Strong judges reach around 80-85% agreement with humans on pairwise judgments, but agreement is measured in percent and falls to kappa 0.62 for a weaker model at the same percent (Zheng et al. 2023, secondary Yan table). Source: [arXiv 2306.05685](https://arxiv.org/abs/2306.05685).
- **Fine-tuned judges underperform** general judges on generalization and fairness (secondary Yan table).
- **Criteria are not fixed.** Shankar et al. find grading changes the criteria users hold (criteria drift), and some criteria depend on the outputs seen (2024-04-18).
- **Judge-human agreement drifts** and needs periodic recalibration (Braintrust 2026-05-21, vendor).
- **Long rubrics increase reviewer inconsistency** (Braintrust 2026-05-21, vendor, no numbers).
- **Vendor tooling can disappear.** Humanloop's sunset date was 2025-09-08 (summarized fetch).
- **Published effects are mostly absent.** Of the vendor and practitioner sources read, none reports a measured improvement in a product from the human-feedback loop. The GEPA and TextGrad gains are on benchmarks.

## Source list (dated)

- Shankar et al., arXiv:2404.12272, submitted 2024-04-18 (abstract): https://arxiv.org/abs/2404.12272
- Zheng et al., arXiv:2306.05685, submitted 2023-06-09, **(older)**, v4 2023-12-24 (abstract): https://arxiv.org/abs/2306.05685
- Yan, "Evaluating the Effectiveness of LLM-Evaluators," dated 2024-08-18 (secondary compilation): https://eugeneyan.com/writing/llm-evaluators/
- Yan, "An LLM-as-Judge Won't Save The Product," dated April 2025: https://eugeneyan.com/writing/eval-process/
- Husain, LLM judge calibration post, 2024-10-29 (modified 2026-09-01): https://hamel.dev/blog/posts/llm-judge/
- Husain, error analysis FAQ, 2025-06-27 (modified 2026-09-01): https://hamel.dev/blog/posts/evals-faq/why-is-error-analysis-so-important-in-llm-evals-and-how-is-it-performed.html
- Miller, arXiv:2411.00640, submitted 2024-11-01: https://arxiv.org/abs/2411.00640
- TextGrad, arXiv:2406.07496, submitted 2024-06-11, **(older)**: https://arxiv.org/abs/2406.07496
- GEPA, arXiv:2507.19457, submitted 2025-07-25, v2 2026-02-14: https://arxiv.org/abs/2507.19457
- Braintrust, golden datasets post, 2026-05-21 (vendor): https://www.braintrust.dev/blog/human-review-golden-datasets
- Braintrust, human-in-the-loop article, 2026-04-09 (vendor): https://www.braintrust.dev/articles/human-in-the-loop-evals-for-llm-apps
- Langfuse annotation queues docs, undated: https://langfuse.com/docs/evaluation/evaluation-methods/annotation-queues
- LangSmith annotation queues docs, undated: https://docs.langchain.com/langsmith/annotation-queues
- Arize align evals to human feedback, undated: https://arize.com/docs/ax/evaluate/align-evals-to-human-feedback
- W&B Weave feedback docs, undated: https://docs.wandb.ai/weave/guides/tracking/feedback
- Humanloop docs sunset notice (sunset 2025-09-08): https://humanloop.com/docs/

## Bottom line for the loop question

The sourced evidence supports this sequence: error analysis on real traces (about 30 to start, about 100 per failure mode to validate), a judge calibrated on a held-out split and reported as TPR/TNR or kappa, and before/after comparisons on the same items with paired standard errors. The evidence does not establish how many raters are needed, how regressions should be gated, or that any of this improves a product, and the human-feedback-to-prompt-change step is the least measured part of the chain.
