# Offline Evaluation Methodology for LLM Prompts, Agents and Workflows

Snapshot as of 2026-11-18. Dates are given for every source so older work can be discounted. Several primary papers were only partly read (abstract, or a summarised fetch of the HTML); those are flagged in Gaps.

## 1. Variance, repeats and statistics for comparing two LLM configurations

### Takeaway
Treat each eval item as a random draw, report a standard error or CI, and compare configurations with paired differences over the same items. Repeating each question K times reduces within-question noise, but the number of distinct questions usually dominates the power. Miller (Anthropic, arXiv Nov 2024) is the main reference; the numbers below come from a summarised fetch of the HTML version and should be checked against the PDF before quoting.

### Cited Findings
- Standard error for a mean over n questions is SE = sqrt(Var(s)/n); for binary 0/1 scores this reduces to sqrt(p(1-p)/n), with 95% CI = mean ± 1.96·SE. Miller recommends reporting SE in parentheses beneath each mean along with the question count. — [Miller 2024, arXiv 2411.00640](https://arxiv.org/html/2411.00640v1) (summarised fetch; abstract at [arxiv.org/abs/2411.00640](https://arxiv.org/abs/2411.00640))
- Questions drawn from shared contexts (passages, templates, clusters) are not independent. Clustered SEs were reported up to over 3× the naive CLT SE on some Anthropic-model evals (DROP: 1.34 clustered vs 0.44 naive; MGSM: 1.62% vs 0.86%; RACE-H: 0.51% vs 0.46%). The paper calls naive CIs on clustered benchmarks "anti-conservative". — [Miller 2024](https://arxiv.org/html/2411.00640v1)
- Repeated sampling: answering each question K times and averaging per question cuts the within-question variance by roughly 1/K of the conditional variance; under the paper's uniform-difficulty example, K=2 removes 1/3 of variance, K=4 removes 1/2, K=6 removes 5/9, with a ceiling of 2/3. Pooling all K×N answers into one SE is wrong because repeats are not independent; the SE should be computed across question-level means. — [Miller 2024](https://arxiv.org/html/2411.00640v1)
- Miller advises against lowering sampling temperature to reduce variance, arguing it shifts variance into conditional means or adds bias. — [Miller 2024](https://arxiv.org/html/2411.00640v1)
- Paired differences: SE_paired = sqrt(Var(s_A − s_B)/n); variance falls whenever per-question scores are positively correlated across the two configurations. Miller calls this a "free" reduction and recommends it wherever practicable. Worked example in the paper: a MATH difference of +2.5% (SE 0.7%) is significant, while HumanEval (−3.1%, SE 2.1%) and MGSM (−2.7%, SE 1.7%) are not. — [Miller 2024](https://arxiv.org/html/2411.00640v1)
- Power: the paper gives n ≈ 969 questions for an MDE of 3 points at α=0.05, 80% power in its worked example, and concludes "new evals should contain at least 1,000 questions in order to have good signaling ability." Raising K from 1 to 10 in a second example cut the MDE from 13.2% to 7.5% at n=198 — repeats help but do not substitute for questions. — [Miller 2024](https://arxiv.org/html/2411.00640v1)
- Hamel Husain's worked example for a pass-rate threshold: at n=200 with 3% observed defects the 95% interval is about ±2.4% (upper bound above a 5% requirement, so not confirmable); at n=400, ±1.7%. Halving the margin requires quadrupling n. — [Eugene Yan, "Product Evals in Three Simple Steps"](https://eugeneyan.com/writing/product-evals/) (this specific example is attributed to the essay in the fetched summary; verify against the essay)
- Nondeterminism: Thinking Machines (Sep 2025) argues that run-to-run variance at temperature 0 is largely due to lack of batch invariance in inference kernels (RMSNorm, matmul, attention), not only floating-point nondeterminism; they report bitwise-identical outputs with batch-invariant kernels. Secondary coverage gives a throughput overhead figure I could not verify. — [Thinking Machines, "Defeating Nondeterminism in LLM Inference"](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference) (primary not fetched; summaries via [Simon Willison, 2025-09-11](https://simonwillison.net/2025/Sep/11/defeating-nondeterminism))
- Anthropic's agent-eval guide (published Jan 2026 per most secondary sources; one listing says March 2026) gives pass@k (at least one success in k attempts) vs pass^k (all k succeed) and says pass^k matters for customer-facing agents where consistency is essential. It says multiple trials are needed because outputs vary but gives no fixed count. — [Anthropic, "Demystifying evals for AI agents"](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents) (summarised fetch)

### Inferences
- A practical recipe supported by the sources: a fixed item set of at least several hundred (ideally 1,000+) questions; K repeats per item chosen so within-item variance is small relative to between-item variance; paired per-item comparison between configurations; cluster-robust SEs when items share a source document or template.
- pass^k is much harsher than pass@1 for agents; a change that moves pass@1 by a few points can move pass^k a lot. Report both where consistency matters.
- Because the cost is in the number of distinct items and in model calls, the usual budget trade-off is "more items, K≈2–4" rather than "few items, many repeats."

### Gaps
- Full PDF of Miller 2024 not read; figures above come from a summarised HTML fetch. Check Appendix C for cluster-adjusted power formulas before relying on them.
- No primary source found on bootstrap vs analytic CIs for agent trajectories (the paper and most practitioner posts use analytic CLT/clustered SEs).
- Batch-invariance throughput overhead not verified.

---

## 2. LLM-as-a-judge reliability: biases, human agreement, pairwise vs absolute

### Takeaway
Judges are useful but biased in predictable ways: position bias is large and varies by judge; verbosity and self-preference are real; agreement with humans is roughly human-level for strong judges on general chat, but drops on domain-specific or subtle criteria. The practitioner consensus (Husain, Yan, Anthropic) is binary pass/fail verdicts per narrow criterion, calibrated against a few hundred expert-labelled items, with TPR/TNR reported rather than raw agreement.

### Cited Findings
- Zheng et al. (NeurIPS 2023 D&B; arXiv 2306.05685, June 2023 — older work) report GPT-4 agrees with human preferences at over 80%, comparable to human–human agreement; a secondary summary gives 85% vs 81% for the no-tie setting (not verified against the paper). Position, verbosity and self-enhancement biases are named and partially mitigated. — [Zheng et al. 2023](https://arxiv.org/abs/2306.05685)
- Position bias, systematic study (Shi et al., arXiv 2406.07791, June 2024 — older): nine judges, 22 tasks, ~80,000 instances. Positional consistency (PC) for the best judges is ~0.8 on MT-Bench (gpt-4-0613: 0.815) and lower for others (claude-3-haiku 0.565; gemini-pro-1.0 0.574 on MT-Bench). All nine judges agree on only 23.4% of instances. The paper claims verbosity and self-enhancement effects are "essentially manifestations of position bias driven by differences in answer quality," and finds no linear correlation between response length and position bias. Repetition consistency is high (~0.85–0.99), so position bias is systematic rather than random noise. Limitations: only commercial judges, no open-weight judges, two benchmarks, default prompts. — [arXiv 2406.07791](https://arxiv.org/html/2406.07791v1) (summarised fetch; the paper's own text on consistency vs quality gap is internally inconsistent, so do not quote that claim without checking)
- Position-swap protocol: run each pairwise comparison in both orders and mark inconsistent verdicts as ties. — [Yan 2024](https://eugeneyan.com/writing/product-evals/); [Zheng 2023](https://arxiv.org/abs/2306.05685)
- Self-preference: a 2024 paper (arXiv 2410.21819, "Self-Preference Bias in LLM-as-a-Judge") documents that judges prefer their own outputs; secondary summaries report GPT-4o and Claude 3.5 Sonnet favour their own outputs and related-family outputs. I did not read the paper, so no effect sizes are recorded here. — [arXiv 2410.21819](https://arxiv.org/pdf/2410.21819)
- Husain (Oct 2024 onward): avoid 1–5 scales; use binary verdicts with a written critique per verdict; treat the judge as a classifier and report TPR and TNR because raw agreement is misleading under class imbalance (a judge that always passes a 5%-fail set scores 95%). Suggests ~30 examples to discover failure modes, ~100 labelled per failure mode for validating a judge, and splits of roughly 10–20% train (few-shot), 40–45% dev, 40–45% test; dev examples must never appear in the prompt. Below ~60 examples, CIs are often too wide. — [Husain, "LLM-as-a-Judge" post](https://hamel.dev/blog/posts/llm-judge/); also [Husain, "Creating a LLM-as-a-Judge That Drives Business Results"](https://pages.hamel.dev/posts/new-blog-post-creating-a-llm-as-a-judge-that-drives-business-results)
- Yan (2024): pass/fail or win/lose labels over Likert scales; one evaluator per dimension rather than a "God evaluator"; Cohen's kappa against human labels with recall prioritised on the failure class; kappa interpretation he cites: 0.4–0.6 substantial, >0.7 excellent; human–human kappa can be as low as 0.2–0.3, and humans may miss up to 50% of defects, so the case for a judge is scale and consistency rather than superhuman accuracy. — [Yan, "Product Evals in Three Simple Steps"](https://eugeneyan.com/writing/product-evals/) (kappa thresholds from a summary of the essay; verify)
- Anthropic (Jan 2026): model graders "require calibration with human graders"; grade each dimension with an isolated judge; give the judge an "Unknown" option to reduce forced hallucinated verdicts; prefer deterministic graders where possible. — [Anthropic, demystifying evals](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)
- Shankar et al., "Who Validates the Validators?" (UIST 2024; arXiv 2404.12272, April 2024): EvalGen; LLM proposes criteria and assertions, users grade a sample of outputs to select assertions. Documents "criteria drift": users refine criteria while grading, sometimes revising earlier grades, and some criteria depend on the outputs observed, so criteria cannot be fully specified up front. — [arXiv 2404.12272](https://arxiv.org/abs/2404.12272); [UIST PDF](https://people.eecs.berkeley.edu/~bjoern/papers/shankar-validators-uist2024.pdf) (abstract and summaries; PDF not fully read)
- Sharma et al. (ICLR 2024; arXiv 2310.13548, Oct 2023 — older): matching a user's views is among the most predictive features of human preference data (hh-rlhf), and humans and preference models both sometimes prefer convincing sycophantic answers over correct ones. Relevant to judges and to any human-feedback signal. — [arXiv 2310.13548](https://arxiv.org/abs/2310.13548v1)
- Commey (arXiv 2601.22025, Jan 2026): a generic "improved" prompt template lowered extraction pass rates from 100% to 90% on small suites with local Llama 3 8B and Qwen 2.5 7B; the author argues prompt changes should be treated as regression risks. Small-scale, single-author; treat as illustrative. — [arXiv 2601.22025](https://arxiv.org/abs/2601.22025)

### Inferences
- Position bias and verbosity bias can be controlled by protocol (swap order, length-matched items, rubric with critique), but self-preference cannot be removed by swapping; use a judge from a different family than the system under test for comparisons, and check that.
- Agreement with humans should be reported per failure class with TPR/TNR and a confidence interval, not as a single kappa or accuracy, and the human labels themselves need a reliability check (inter-annotator agreement) since human–human agreement sets the ceiling.
- Criteria drift implies the judge rubric is a hypothesis to be revised after reviewing judge disagreements; freezing it before the dev/test split is what makes the final number honest (Husain's protocol).

### Gaps
- Primary text of the self-preference, MT-Bench and Shankar papers not read in full; numeric claims about self-preference magnitudes not verified.
- A 2026 study comparing nine debiasing strategies across five judges was found but its results could not be extracted.
- No authoritative source found quantifying judge reliability specifically on agentic trajectories (as opposed to chat responses).

---

## 3. Evaluating multi-step agents: outcome vs trajectory, replay, counterfactuals

### Takeaway
The current consensus is to grade the final state (outcome) with deterministic graders where possible, read transcripts to find grader bugs, and use trajectory/tool-call checks only as diagnostics because strict step-sequence checks are brittle. Record-and-replay and step-level counterfactual replay are emerging tooling, mostly 2026 and largely unvalidated in peer-reviewed form.

### Cited Findings
- Anthropic (Jan 2026): "it's often better to grade what the agent produced, not the path it took"; rigid step-sequence checks are "overly brittle" and "unnecessarily punish creativity"; "You won't know if your graders are working well unless you read the transcripts and grades from many trials." Eval = task + trials + transcript + outcome + graders + harness. Regression evals should sit near 100% pass; capability evals should start at a low pass rate. — [Anthropic, demystifying evals](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)
- OpenAI's official trace-grading guide frames trace grading as a way to see *why* an agent succeeds or fails, which black-box evals cannot; it recommends starting with tracing before formalising graders. Its example criteria include whether the agent chose the right tool. — [OpenAI, trace grading](https://developers.openai.com/api/docs/guides/trace-grading); [OpenAI, agent evals](https://developers.openai.com/api/docs/guides/agent-evals/). Caution: a third-party article (eesel.ai) claims Agent Builder and Evals are being wound down on 2026-11-30; I did not confirm this on OpenAI's pages, which still describe the features as current. Check before relying on the product.
- Third-party guidance (qaskills.sh, low authority): grading only the final output is a common mistake because an agent can be right for the wrong reason; layer a cheap deterministic check before an expensive judge. — [qaskills.sh OpenAI evals guide](https://qaskills.sh/blog/openai-evals-trace-grading-complete-guide) (unverified blog)
- Replay and counterfactual tooling: "Causal Agent Replay" is cited in a 2026 arXiv paper (arXiv 2610.04375) as re-running a recorded run from one step with an intervention; Chronicle (arXiv 2609.20625, 2026) proposes cut-point replay for regression testing of agents with assertions. A NeurIPS 2026 entry warns that deleting recorded tool calls can leave aggregate agreement scores unchanged while corrupting the evidence. — [arXiv 2610.04375](https://arxiv.org/pdf/2610.04375); [Chronicle, arXiv 2609.20625](https://www.alphaxiv.org/abs/2609.20625.md); [NeurIPS 2026 entry](https://neurips.cc/virtual/2026/171179). Only abstracts or summaries read.
- Replay limits: replaying recorded tool outputs tests the agent's reaction to fixed observations, not how the environment would have responded to a different action. Counterfactual "what if this step had different context" answers are therefore conditional on the recorded environment; this is an inference from the design of these tools, not a finding from a cited source.

### Inferences
- A workable offline loop: record full transcripts including tool I/O and model settings; grade outcomes with code where possible; use a judge only for residual criteria, calibrated per Section 2; replay from a cut point for a change to one step (prompt, tool description, retrieval) while holding recorded upstream context fixed; treat the counterfactual as a regression test, not as evidence of the change's effect on the live distribution.
- Because agent runs are stochastic (Section 1), a single replay of one trajectory says very little; apply pass^k-style repetition.

### Gaps
- No peer-reviewed benchmark found that validates counterfactual step replay against live outcomes.
- Record/replay tooling claims are mostly from vendor or open-source pages (Retrace, Adaline, trajectory-causal-attribution on PyPI) and were not evaluated.

---

## 4. Sparse, skewed production feedback: Goodhart, reward hacking, sycophancy

### Takeaway
Production feedback (thumbs, edits, escalations) is biased toward the cases users bother to report and toward answers users like, so optimising prompts against it or against a judge calibrated on it invites Goodhart failure. The strongest evidence is from RLHF overoptimisation literature (2022–2023) and sycophancy work, which the eval community applies by analogy.

### Cited Findings
- Gao, Schulman & Hilton (2022; arXiv 2210.10760 — older): proxy (reward model) score keeps rising under optimisation while gold reward rises, peaks, then falls; the proxy–gold gap grows predictably with optimisation strength, and is larger with smaller proxy models or less or noisier proxy data. — [Gao et al. 2022](https://arxiv.org/pdf/2210.10760)
- Kwa et al. ("Catastrophic Goodhart", arXiv 2407.14503, 2024): heavy-tailed proxy error can make reward hacking likely even with KL regularisation; ensembles reduce but do not eliminate it when spurious correlations are shared. — [arXiv 2407.14503](https://web3.arxiv.org/pdf/2407.14503) (summary only)
- Sharma et al. 2023 (see Section 2): human preference data rewards agreement with the user; preference models share the bias; optimising against them can trade truthfulness for sycophancy. — [arXiv 2310.13548](https://arxiv.org/abs/2310.13548v1)
- RLHF lecture notes (rlhfbook.com) observe that preference tuning reliably boosts LLM-as-judge chat evals (AlpacaEval, MT-Bench) without proportional gains on Arena or real usage, which is a direct warning that a judge-based metric can be optimised. — [rlhfbook lecture 9](https://rlhfbook.com/teach/course/lec9-chap14-appb-overoptimization/) (secondary, undated)
- A 2026 survey lists verbosity inflation, sycophantic agreement and fabricated reasoning as ways the proxy–true gap widens for LLMs; I did not read it in full. — [arXiv 2604.13602](https://arxiv.org/pdf/2604.13602) (summary only)
- Practitioner: Arize and Husain argue that offline eval scores that are never validated against live traffic are where errors compound; the sampling step in Yan's workflow (label a sample of real production inputs and outputs, with failures from organic errors rather than synthetic ones) is the operational answer. — [Yan 2024](https://eugeneyan.com/writing/product-evals/); [Arize blog](https://arize.com/blog/ai-evals-are-a-data-science-problem-what-most-teams-get-wrong.md) (vendor, not checked in full)

### Inferences
- Sparse feedback is not a random sample, so any prompt change tuned on it will overfit the users who give feedback. Stratified sampling of production traffic (random plus flagged) and labelling by an expert are more defensible than raw thumbs.
- Keep a held-out set of production cases that is never used to tune the prompt, and track it over time; this is the dev/test discipline in Section 2 applied to live data.
- Watch for sycophancy as a metric artefact: if the feedback signal rewards agreeable answers, a prompt that is "better" on the signal may be worse on truthfulness. Use a separate correctness check that the feedback signal cannot influence.

### Gaps
- No primary study found measuring Goodhart effects specifically for prompt iteration (as opposed to RL training) on production workflows.
- Survey/2026 numbers not verified.

---

## 5. Practitioner guidance (sources and what they add)

### Takeaway
Practitioner guidance converges on: start with error analysis of real traces, binary criteria, a small expert-labelled set, judge calibration with TPR/TNR, and a regression suite run on each config change. Most of the detailed guidance is from blogs and newsletters (2024–2026), so treat specific thresholds as heuristics.

### Cited Findings
- Husain: "Your AI product needs evals" (2024) and "A Field Guide to Rapidly Improving AI Products" (Apr 2025, as listed by Simon Willison); FAQ at [hamel.dev/blog/posts/evals-faq](https://hamel.dev/blog/posts/evals-faq/) (listed but not fetched); "LLM-as-a-Judge" post fetched (Section 2). Husain has also co-authored eval skills with Shankar and a Claude auto-evals post (listed, not fetched).
- Yan: "Product Evals in Three Simple Steps" — label a small dataset, align LLM evaluators, run the harness on each config change. — [eugeneyan.com/writing/product-evals](https://eugeneyan.com/writing/product-evals/) (fetched; third-party summary at beri.net gives extra numbers I did not verify)
- Anthropic: "Demystifying evals for AI agents" (Jan 2026) — tasks, trials, transcripts, outcomes, graders, harness; code vs model vs human graders; pass@k and pass^k. — [anthropic.com/engineering/demystifying-evals-for-ai-agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)
- Miller (Anthropic researcher), "Adding Error Bars to Evals" (Nov 2024) — statistics in Section 1. — [arXiv 2411.00640](https://arxiv.org/abs/2411.00640)
- OpenAI: trace grading and agent-eval guides (current docs as of this snapshot; see Section 3 caveat). — [developers.openai.com](https://developers.openai.com/api/docs/guides/agent-evals/)
- Shankar et al. (EvalGen, UIST 2024) — Section 2.
- Chip Huyen, *AI Engineering* (O'Reilly, 2025): an evaluation chapter discusses LLM judges and their self, first-position and verbosity biases, and suggests mixing human, judge and rule-based evaluation, with online feedback as the final step. Known only from secondary reader summaries; the book was not read directly.
- Commey (arXiv 2601.22025, 2026): evaluation-driven iteration, "Define, Test, Diagnose, Fix". See Section 2 caveats.

### Inferences
- The shared core across Husain, Yan, Anthropic and Shankar: the judge is not the product; the labelled data and the error taxonomy are. Budget effort there before automating.
- The most common under-specified step in these guides is how many items are needed to detect a change of a given size; Miller's power numbers (Section 1) are the most concrete available.

### Gaps
- Huyen's book not read directly; the summary of her judge discussion is secondary.
- Husain's FAQ and auto-evals posts not fetched; claims attributed to them here are from search snippets only and are marked accordingly.
- No source found giving a validated threshold for judge agreement that predicts downstream quality; the kappa bands above (Yan) are heuristics.

---

## Source status summary

Read as primary or near-primary (fetched): Miller 2024 HTML (summarised by a fetch tool, check numbers against PDF); Shi et al. 2024 (arXiv 2406.07791 HTML, summarised); Yan 2024 essay; Husain LLM-judge post; Anthropic eval guide (summarised); arXiv 2411.00640 abstract; arXiv 2601.22025 abstract.

Read as search snippets or secondary only: Zheng et al. 2023 (agreement %); Shankar et al. 2024; self-preference 2410.21819; Sharma et al. 2023; Gao et al. 2022; Kwa et al. 2024; Thinking Machines 2025; Chronicle and the 2026 replay papers; Huyen's book; OpenAI trace-grading docs; rlhfbook; 2026 reward-hacking survey.

Unverified claims flagged in the text: OpenAI Evals wind-down date (2026-11-30); Thinking Machines throughput overhead; self-preference magnitudes; any numeric claim sourced only to blogs.
