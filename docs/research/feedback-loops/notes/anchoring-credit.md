# Anchoring feedback to parts of an output and tracing it to the causing step

Scope: neutral survey of (a) how comments are anchored to a span of an output, (b) how feedback on a final output is credited to the step, prompt, or tool call that caused it, and (c) measured accuracy of automatic failure attribution. Dates are publication or version dates as shown by the source. "Vendor claim" marks product documentation. Search date: 2026-11-26. Items marked "secondary" come from search-result snippets, not from a fetched full text.

## Key question 1: How are comments anchored to a span or section of an output?

### Takeaway
Anchoring standards store a quote of the anchored text plus its surrounding prefix and suffix, and optionally a position. Resolution is fuzzy, because the document changes after the comment is made. The W3C model is the reference; Hypothesis is the best-documented production implementation I found, though its sources are mostly old.

### Cited Findings
- W3C Web Annotation model: the Selectors and States Note says the Web Annotation Data Model remains the authoritative source on inconsistencies, and it lists a Fragment Selector (section 3.1) and a Text Quote Selector (section 3.4). A Web Publications annotation note shows a TextQuoteSelector refining a fragment, with `exact`, `prefix` and `suffix` fields: [W3C Selectors and States Note](https://www.w3.org/TR/selectors-states/selectors-states.epub); [W3C Web Annotation Extensions for Web Publications, 2020 Note](https://www.w3.org/TR/2020/NOTE-wpub-ann-20201001). Date: 2020 (Note). I did not fetch the normative Data Model text, so the exact property rules are not verified here: [W3C Web Annotation Extensions for Web Publications](https://www.w3.org/TR/wpub-ann/).
- The EPUB Annotations 1.0 working draft (2026) states that its Fragment Selector has the same structure as the Web Annotation Data Model's Fragment Selector, restricted to certain media types. Working draft, may change: [W3C EPUB Annotations 1.0 WD](https://www.w3.org/TR/2026/WD-epub-anno-10-20260407/).
- Hypothesis (search summary, sources dated 2013 to 2017): the W3C model's TextQuoteSelector and TextPositionSelector are the core. The position selector is character offsets into the full document text; the quote selector matches the highlighted passage, and the position mainly disambiguates repeated quotes: [Hypothesis, Fuzzy Anchoring blog](https://web.hypothes.is/blog/fuzzy-anchoring/) (secondary: via search summary). Earlier anchoring inherited from Annotator used XPath range descriptions plus string offsets; fuzzy anchoring was added in 2013 because documents change often (secondary).
- Fallback matching in Hypothesis is staged: search near the expected position for the stored prefix and suffix with fuzzy matching, then a last-resort fuzzy search for the quote alone. Fuzzy matching is built on a modified diff-match-patch (Bitap matching and Myers' diff) (secondary, same source family).
- `dom-anchor-text-quote` (2015) provides text-position and text-quote anchors. It was later reported as slow when many annotations were affected by content changes, which led to a replacement called anchor-quote (secondary; reported in the same search summary, which I could not verify against the repository).
- Apache Annotator's support for the fragment selector proposal is reported in a 2019 public-webapps mailing-list post, which is community discussion, not a specification: [W3C public-webapps list](https://lists.w3.org/Archives/Public/public-webapps-github/2019Aug/0325.html).
- LangSmith (vendor claim, undated current docs): annotation queues group runs and threads, prescribe rubrics, and track reviewer progress. Feedback is stored as scores on individual runs, and a single action can add at most 100 runs or threads: [LangSmith annotation queues docs](https://docs.langchain.com/langsmith/annotation-queues). The anchor granularity is the run or thread, not a span of the output text. I did not find a document describing span-level anchoring of a comment within an LLM output in LangSmith.
- OpenTelemetry GenAI conventions (in development; spans moved to a separate repository): inference spans are named `{gen_ai.operation.name} {gen_ai.request.model}` with span kind CLIENT, and `gen_ai.provider.name` is required. Agent and framework spans are defined on a separate page that extends the base spans: [OpenTelemetry GenAI spans](https://opentelemetry.io/docs/specs/semconv/gen-ai/gen-ai-spans/); [GenAI semconv repo](https://github.com/open-telemetry/semantic-conventions-genai). These conventions define how calls are recorded, not how feedback is attached to text. Stability: Development status; the default emission is unchanged and a `gen_ai_latest_experimental` opt-in exists.

### Inferences
- Among the sources checked, anchoring to output text is a solved problem for document annotation (quote plus prefix/suffix, fuzzy re-anchoring). For LLM outputs, the same mechanism would need a stable character range in the rendered output, which is not described in the tracing standards I found. The trace standard and the annotation standard are separate layers; I found no source that connects them.

### Gaps
- No measured numbers found on anchor resolution rates in Hypothesis or any other annotation tool.
- No source found that anchors a comment to a span of a model output and links that span to the generating trace step.
- The W3C Data Model normative text on TextQuoteSelector was not fetched.

## Key question 2: How is feedback on a final output traced back to the step, prompt, tool call, or source that caused it?

### Takeaway
Three families exist: (1) learned or backpropagated textual feedback (TextGrad), (2) local per-component reward learned to align with the global reward (Optimas), and (3) LLM-based failure attribution over traces (Who&When and follow-ups). Measured accuracy for step-level attribution is low (about 14% in the original benchmark), and most reported improvements come from the authors' own papers.

### Cited Findings

**TextGrad (arXiv 2406.07496, submitted 2024-06-11; Yuksekgonul et al., Stanford/Zou group)**: [arXiv](https://arxiv.org/abs/2406.07496); [HTML](https://arxiv.org/html/2406.07496v1); [code](https://github.com/zou-group/textgrad)
- Feedback needed: a scalar or textual objective, often an LLM evaluation. The objective need not be differentiable: unit tests, simulators, or external tools are allowed.
- Credit assignment: the system is a computation graph. Each variable receives natural-language feedback from every downstream use, aggregated recursively from the loss backward (Eq. 11). At most one LLM call per edge per iteration. A separate update step then rewrites each variable (Eq. 12). This is a metaphor for gradients, not literal differentiation.
- Overfitting and regression controls: the paper does not discuss overfitting directly. Mechanisms present: minibatches of 3 examples over 12 iterations (sampled with replacement, 36 examples in total) for prompt optimization; prompt kept only if the validation set improves; a ground-truth-free test-time loss for solution refinement; majority voting over three test-time updates (GPQA). Variance reduction is listed as future work.
- Measured results (authors' own, gpt-4o unless noted):
  - GPQA zero-shot: CoT 51.0, best reported baseline 53.6, TextGrad 55.0. Number of questions not stated.
  - MMLU Machine Learning: CoT 85.7, TextGrad 88.4. MMLU College Physics: CoT 91.2, TextGrad 95.1.
  - LeetCode-Hard completion rate (5 seeds): zero-shot 0.26; Reflexion 0.31 ± 0.012; TextGrad 0.36 ± 0.018. The paper's zero-shot figures are inconsistent across the text (7% and 23%).
  - Prompt optimization (gpt-3.5-turbo-0125, gpt-4o as feedback engine): Object Counting CoT 77.8, DSPy 84.9, TextGrad 91.9; Word Sorting 76.7 / 79.8 / 79.8; GSM8k 72.9 / 81.1 / 81.1. BBH splits 50/100/100.
  - Molecule optimization (58 DOCKSTRING targets) and radiotherapy (5 patients): qualitative or figure-only results in the text read.
- Limitations: small test sets, no variance reported for most rows, no measured attribution accuracy. The paper measures end-task accuracy, not whether the right component was blamed.
- Secondary note: one third-party summary describes TextGrad as fine-tuning; this conflicts with the paper and README, which describe prompt and solution optimization without weight updates. I relied on the paper.

**Optimas (arXiv 2507.03041, July 2025; ICLR 2026 poster; Wu, Sarthi, Zhao et al.)**: [arXiv HTML v3](https://arxiv.org/html/2507.03041v3); [ICLR 2026](https://iclr.cc/virtual/2026/poster/10011068); project page optimas.stanford.edu (secondary)
- Feedback needed: a user-defined global reward scoring the final output, a training set and a validation set. Per-component preference pairs are built automatically: for component C_k, sample two outputs and prefer the one with higher expected downstream global reward (Monte Carlo through downstream components).
- Credit assignment: each component gets a Local Reward Function (LRF). LRFs share one LLM backbone with a linear head per component, trained with a pairwise log-sigmoid ranking loss. The paper gives an informal theorem that the loss maximizer is locally aligned (higher local score implies higher expected global reward). Each iteration picks one component, updates its LRF on a small batch with a buffer of earlier data, and optimizes only that component.
- Regression and overfitting controls: an update is kept only if global reward improves on the validation set; reward-model early stopping (patience 512 steps); conservative step limits instead of an explicit trust region.
- Compute: 8 A100 GPUs, 2 to 8 hours per optimization. Average about 0.71k full-system runs for Optimas vs 0.80k TextGrad and 0.79k DSPy; LLMSelector about 2.8k.
- Measured results (Table 2; authors' own; unoptimized baseline, Optimas, relative improvement):
  - Amazon (accuracy): 21.21 ± 3.78 → 24.24 ± 0.82; +14.3%. Train/val/test 335/60/99.
  - PubMedQA (accuracy): 57.46 ± 0.75 → 69.13 ± 0.33; +1.8%. Split 475/25/500.
  - STaRK-Prime (MRR): 40.73 ± 0.64 → 50.54 ± 0.70; +22.1%. Split 495/51/96. The appendix describes the metric as Hit@1, which conflicts with the table.
  - HotpotQA (F1): 33.80 ± 1.51 → 50.48 ± 1.48; +12.4%. Split 1000/250/100.
  - BigCodeBench (pass): 36.67 ± 1.35 → 38.92 ± 0.36; +9.0%. Split 500/25/70.
  - The mean of the five relative gains is 11.92%, which matches the abstract. The paper says Optimas is the only method of those compared that improved all five tasks; DSPy gains on HotpotQA but drops on Amazon.
- Limitations: small test sets (96 to 500); baselines include TextGrad and DSPy, but baseline tuning details are not reported in the text I read; the local-global alignment claim rests on an informal theorem; no independent replication found.

**Who&When: "Which Agent Causes Task Failures and When?" (arXiv 2505.00212; v1 2025-04-30, v3 2025-06-02; ICML 2025 spotlight)**: [arXiv](https://arxiv.org/abs/2505.00212); [ICML poster](https://icml.cc/virtual/2025/poster/45823); [code](https://github.com/ag2ai/Agents_Failure_Attribution)
- Task: given a failed multi-agent trajectory, output the responsible agent and the decisive step. Benchmark: failure logs from 127 LLM multi-agent systems (hand-crafted and algorithm-generated subsets). Three automated methods: all-at-once, step-by-step, binary search, each using an LLM judge over the log (the judge sees the full trajectory and, in some variants, ground truth).
- Measured results (abstract, verbatim): "The best method achieves 53.5% accuracy in identifying the failure-responsible agents but only 14.2% in pinpointing failure steps, with some methods performing below random." Stronger reasoning models (o1, R1) did not reach practical step-level accuracy in the authors' experiments (search summary of the paper).
- Tolerance analysis (hand-crafted subset; secondary, from search summary of the paper): at ±0 or ±1 step, step-by-step is best (14.66% at ±1, vs binary search 13.79% and all-at-once 12.07%). At ±5, all-at-once reaches 43.10%, binary search 36.21%, step-by-step 33.62%.
- Credit-assignment problem named by the paper: distinguishing the true root cause from downstream symptoms.
- Limitations: no trajectory or agent counts in the abstract I read; the full PDF was not fetched, so per-method tables are secondary.

**Follow-up attribution methods (all secondary, from search summaries; numbers differ by model and subset, so not directly comparable to Who&When):**
- DeFA (arXiv 2610.01256): on Who&When, step accuracy 17.9% (all-at-once), 27.2% (step-by-step), 31.5% (binary search); DeFA 52.7% step accuracy; agent accuracy 62.5% / 46.7% / 54.9% for the three baselines.
- Causal inference method (arXiv 2509.08682, Sep 2025): counterfactual impact estimation. Step accuracy on Algo/Hand subsets: baselines 12.50/5.26 (all-at-once), 25.51/7.02 (step-by-step), 23.98/6.90 (binary search); the method reaches 36.2/18.2.
- RAFFLES (arXiv 2509.06822, Sep 2025): Claude Sonnet 4 step-level accuracy rose from 38.10% to 51.59% (algorithmic subset) and from 18.20% to 27.59% (hand-crafted subset). Vendor-neutral academic paper; the model choice is the main confound.
- Spectrum analysis (arXiv 2509.13782) and hierarchical causal graphs (arXiv 2602.23701, Feb 2026): method papers; I did not extract their numbers.
- A 2026 paper, "Can Failed Trajectories Reveal Where Agents Go Wrong?" (arXiv 2610.13105, Oct 2026 metadata): attribution without step-level labels. I could not read its text, so I report no numbers from it.

**Process reward models vs outcome rewards (Lightman et al., "Let's Verify Step by Step", arXiv 2305.20050, submitted 2023-05-31; ICLR 2024)**: [arXiv](https://arxiv.org/abs/2305.20050); [PRM800K repo](https://github.com/openai/prm800k)
- Feedback needed: step-level correctness labels (PRM800K, about 800,000 labels on model-generated MATH solutions). Outcome supervision needs only the final answer.
- Credit: each reasoning step is scored, so the first wrong step is localized.
- Measured: process supervision significantly outperforms outcome supervision on MATH; the process-supervised model solves 78% of a representative MATH test subset. Active learning improves data efficiency about 2.6x.
- Limitations: the labels are per step, which is expensive; the setting is single-model math, not multi-agent systems or tool use. This is the main reference point for step-level credit with human or expert labels, and it does not measure attribution from end-user feedback.

### Inferences
- The best measured step-level attribution from automatic LLM judges is about 14% (original Who&When, abstract). Follow-ups report higher numbers on subsets with stronger models, but no independent benchmark gives a clean comparison; model and subset choices dominate.
- Methods that learn per-component reward from global outcome (Optimas) avoid asking an LLM judge to name the cause, and they report gains on end metrics. Their attribution accuracy is not measured against labeled causes, so the gain does not show the right component was blamed.
- TextGrad-style feedback is closest to "trace the comment back through the graph," but the measured results are end-task accuracy only.
- Process-level labels (PRM800K) give the strongest localization evidence, at the cost of step-level labeling.

### Gaps
- No measured accuracy of any method at attributing feedback on a final output to a span of that output (not just a step).
- No independent replication of Optimas or TextGrad credit assignment found.
- Who&When per-method tables and trajectory counts were not read in full.
- No measured data on user feedback (ratings, corrections, free comments) as the input for these methods; all reported inputs are task labels, reward functions, or LLM judges.
- LangSmith and OpenTelemetry documentation give capture and review workflows, not measured effects.

## Sources read
- arXiv 2505.00212 (Who&When), abstract page fetched; per-method numbers from secondary search summaries.
- arXiv 2406.07496 (TextGrad), HTML v1 fetched (first 100k of 162k characters).
- arXiv 2507.03041 (Optimas), HTML v3 fetched (first 100k of 103k characters).
- arXiv 2305.20050 (Lightman et al.), search summary.
- W3C Selectors and States Note, Web Annotation Extensions, EPUB Annotations 1.0 WD, search summaries.
- Hypothesis fuzzy anchoring blog and related 2013 to 2017 mailing-list material, search summaries.
- OpenTelemetry GenAI spans docs and semconv repo, search summary.
- LangSmith annotation queues docs, search summary.
- arXiv 2610.13105: PDF retrieved, body not readable.
