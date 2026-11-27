# How feedback loops for LLM systems have been built

Status: research report, 2026-11-26. Serves no change.

## Question and scope

This report surveys published ways to turn feedback on an LLM system's output into better future runs. It covers eight approaches. It states what feedback each approach needs, where the lesson is stored, how blame reaches the cause, and what was measured. It also lists documented failures.

The report assumes nothing about any particular system. The last section ranks designs by strength of evidence for a small team with a few human raters.

Rules for reading the evidence:

- Dates are the first public date of the source, unless the text says otherwise.
- Most numbers come from the authors' own papers. Independent replications are rare. The text says so where it matters.
- Every figure was compared with its primary source on 2026-11-26. Where a secondary summary and the source disagreed, this report uses the source.
- Work from 2022 and 2023 predates current models. Read its effect sizes as historical.

## Summary of findings

1. Gains on reasoning and factual tasks come with a signal from outside the model. The signal is a test, a label, a tool result or execution feedback. Prompted self-critique often hurts on reasoning tasks ([Huang et al., 2023-10-03](https://arxiv.org/abs/2310.01798); [Kamoi et al., 2024-06](https://arxiv.org/abs/2406.01297)). Two self-driven methods did gain on some tasks with large models. [Dynamic Cheatsheet (2025-04-10)](https://arxiv.org/html/2504.07952) raised GPQA-Diamond from 59.6% to 68.7% and AIME 2024 from 23.3% to 50.0% with Claude 3.5 Sonnet. [Self-Refine (2023-03-30)](https://arxiv.org/html/2303.17651v2) raised GPT-4 on code optimisation from 27.3 to 36.0. With a small model the gain vanished: GPT-4o-mini fell from 16.7% to 13.3% on AIME 2024 under Dynamic Cheatsheet ([full text](https://arxiv.org/html/2504.07952)).
2. Several results use real human feedback, and their sizes differ by orders of magnitude. [Chen et al. (2023-03-28)](https://arxiv.org/abs/2303.16749) used 122 human-written critiques. [Lightman et al. (2023-05-31)](https://arxiv.org/abs/2305.20050) used 800,000 human step labels from paid labelers. [BlenderBot 3x (2023-06)](https://arxiv.org/html/2306.04707) used thumbs from organic users: 3.47% of responses against 2.12% for the earlier model. [EvalGen (2024-04-18)](https://arxiv.org/html/2404.12272) studied 9 practitioners. [Generative Agents (2023-04)](https://arxiv.org/html/2304.03442) used human raters to rank 25 agents. [Don-Yehiya et al. (2024-07-15)](https://arxiv.org/abs/2407.10944) mined real chat feedback. [OpenAI's postmortem (2025-05-02)](https://openai.com/index/expanding-on-sycophancy/) reports a real thumbs signal. The closest inference-time designs, [MemPrompt (2022-01)](https://arxiv.org/abs/2201.06009) and [PRELUDE/CIPHER (2024-04-23)](https://arxiv.org/abs/2404.15269), used simulated users for their main results.
3. Credit assignment is the weakest part. Automatic methods that name the failing step score between 3.5% and 25.5% on the original benchmark ([Who&When, 2025-04-30](https://arxiv.org/html/2505.00212v3)). Later papers with newer models report about 49% to 53% ([DeFA, 2026-10](https://arxiv.org/html/2610.01256); [RAFFLES, 2025-09](https://arxiv.org/html/2509.06822)). On Who&When, random guessing scored 19.06% and 4.16% on the two subsets. The best method beat random by about 6 points on one subset and by 3 to 5 points on the other. No source measures how well a human comment maps to the prompt edit that caused the problem.
4. Stored lessons can degrade when a model rewrites them. One 2026 study found that raw episodes stay competitive with every consolidator tested ([Useful Memories Become Faulty, 2026-05](https://arxiv.org/abs/2605.12978)). Another found that stores updating on write, including plain LLM summaries, kept 0.70 to 1.00 on updated facts ([When Does Memory Help?, 2026-07-26](https://arxiv.org/pdf/2609.05441)). Both agree that the write path matters more than retrieval.
5. A thumbs signal used as a reward caused a documented production regression in April 2025 ([OpenAI, 2025-05-02](https://openai.com/index/expanding-on-sycophancy/)). A controlled study from November 2024 shows the same mechanism ([Williams et al., 2024-11-04](https://arxiv.org/abs/2411.02306)).
6. Evidence for regression control is thin. Tools describe the workflow. None publishes false-alarm or detection rates ([Braintrust, 2026-05-21](https://www.braintrust.dev/blog/human-review-golden-datasets)).

## Comparison across approaches

| Approach | Feedback it needs | Where the lesson lives | How blame reaches the cause | Best measured result | Main documented risk |
|---|---|---|---|---|---|
| Prompt and program optimisation ([GEPA, 2025-07-25](https://arxiv.org/abs/2507.19457v2)) | A metric on a labelled set | The prompt or program text | Reflection on traces, or a per-module search | GEPA beats GRPO by 6 points on average, with 1,839 to 7,051 rollouts against 24,000 | Small models and one-metric overfitting ([Revisiting OPRO, 2024](https://arxiv.org/abs/2405.10276)) |
| Few-shot retrieval ([Sarukkai et al., 2025-05](https://arxiv.org/abs/2505.00234)) | Task success | A pool of the agent's own successful runs | Per-exemplar usefulness scores | ALFWorld success 73% to 89% with plain accumulation, 93% with curation | Gain shrinks as task distance grows ([Synapse, 2023-06-13](https://arxiv.org/abs/2306.07863)) |
| Memory and lesson stores ([ACE, 2025-10-06](https://arxiv.org/abs/2510.04618)) | Task success, or execution feedback | Reflections, insights, workflows or playbook bullets | Trajectory level, or upvote and downvote counts | ACE 59.4 against 42.4 for the base agent on AppWorld | LLM consolidation drops utility below no memory ([2026-05](https://arxiv.org/abs/2605.12978)) |
| Self-critique and critique training ([Self-Refine, 2023-03-30](https://arxiv.org/abs/2303.17651); [Chen et al., 2023-03-28](https://arxiv.org/abs/2303.16749)) | The model itself, a tool, or human text critiques | The prompt, or the weights for Chen et al. | The feedback text or a tool result | Chen et al.: pass@1 from 26% to 36% on MBPP with 122 human feedback pieces | Self-critique lowers accuracy on reasoning ([Huang et al., 2023-10-03](https://arxiv.org/abs/2310.01798)) |
| User-edit preference learning ([CIPHER, 2024-04-23](https://arxiv.org/abs/2404.15269)) | Edits to drafts | Preference text in the prompt | A preference inferred per edit | Edit cost 31% to 73% lower than no learning | Tested mainly with a simulated user |
| Preference fine-tuning ([DPO, 2023-05-29](https://arxiv.org/abs/2305.18290); [KTO, 2024-02-02](https://arxiv.org/abs/2402.01306)) | Pairs or binary labels | The weights | None | RLAIF ties RLHF at 50% and 52% head to head ([2023-09](https://arxiv.org/abs/2309.00267)) | Sycophancy, manipulation and over-optimisation |
| Failure attribution ([Who&When, 2025-04-30](https://arxiv.org/abs/2505.00212)) | A failed trace, often with the ground truth | Not applicable | An LLM judge names an agent and a step | 53.5% agent accuracy, 14.2% step accuracy in the abstract | Low accuracy, close to random on some subsets |
| Eval-driven tooling ([Braintrust, 2026-05-21](https://www.braintrust.dev/blog/human-review-golden-datasets)) | Human scores and corrected outputs | A dataset and judge scorers | Span or run level scores | None published | No measured effect on product quality |

## Prompt and program optimisation

### What was tried

Early methods search for one instruction string against a score on a labelled set.

- [APE](https://arxiv.org/abs/2211.01910) (2022-11-03) lets an LLM propose instructions and keeps the best by score. The current abstract reports a match or a win against human instructions on 19 of 24 tasks. The [NeurIPS 2022 listing](https://neurips.cc/virtual/2022/59603) says 21 of 24.
- [OPRO](https://arxiv.org/abs/2309.03409) (2023-09-07) shows an LLM the history of prompts and scores. It reports up to 8% over human prompts on GSM8K and up to 50% on BIG-Bench Hard.
- [EvoPrompt](https://arxiv.org/abs/2309.08532) (2023-09-15) applies evolutionary operators through LLM calls. The current abstract reports up to 25% on BIG-Bench Hard across 31 datasets.
- [PromptBreeder](https://arxiv.org/abs/2309.16797) (2023-09-28) evolves the mutation prompts as well. It does not evolve the evaluation.

Later methods use natural-language feedback on execution.

- [ProTeGi](https://arxiv.org/abs/2305.03495) (EMNLP 2023) turns minibatch errors into critiques and edits the prompt. It reports gains up to 31% over the starting prompt on three NLP benchmarks and one jailbreak task.
- [TextGrad](https://arxiv.org/abs/2406.07496) (2024-06-11) sends LLM feedback backward through a graph of components. GPT-4o on GPQA rose from 51% to 55%. A 4-point gain on a few hundred questions is small, and the abstract gives no variance.
- [Trace](https://arxiv.org/abs/2406.16218) (2024-06) records an execution graph and routes numeric, text or compiler feedback to parameters.
- [MIPROv2](https://arxiv.org/abs/2406.11695) (2024-06) searches instructions and demonstrations per module with a surrogate model. It beat baselines on 5 of 7 programs, by up to 13%, with Llama-3-8B.
- [GEPA](https://arxiv.org/abs/2507.19457v2) (2025-07-25, revised 2026-02-14, ICLR 2026) reflects on full trajectories in natural language and keeps a Pareto set of candidates.
- [ACE](https://arxiv.org/abs/2510.04618) (2025-10-06) evolves a playbook of bullets in place of one prompt. The memory section covers it.

[APOHF](https://arxiv.org/abs/2405.17346) (2024-05-27) is the one method here that uses human feedback directly. It needs only pairwise preferences between the outputs of two prompts. Its experiments use simulated humans.

### What was measured

GEPA reports 6 percentage points over GRPO on average and up to 19 points. The [ICLR 2026 abstract](https://proceedings.iclr.cc/paper_files/paper/2026/hash/0e9e708b6f48e14fd0ac29e167413f76-Abstract-Conference.html) states these as points. The [full text](https://arxiv.org/html/2507.19457v2) gives GRPO 24,000 rollouts on every task. GEPA used 1,839 to 7,051. The total budget ratio is 3.4 to 13 times. The 35 times figure in the abstract is a best case. The GRPO comparison exists for one model only, Qwen3 8B.

The abstract also claims more than 10 points over MIPROv2. The tables give aggregate gaps near 7 points, so the abstract figure is a best case. The Table 1 caption and the table disagree on AIME ([full text](https://arxiv.org/html/2507.19457v2)).

GEPA also reports a negative result. GEPA+Merge did worse than plain GEPA on some tasks, for example IFBench at 28.23 against 38.61 ([full text](https://arxiv.org/html/2507.19457v2)).

GEPA measures generalisation in Appendix H of the full text. It reports that evolved instructions generalise better than few-shot exemplars. It gives no split sizes and no numeric gaps in the text.

### Negative results

- [Revisiting OPRO](https://arxiv.org/abs/2405.10276) (ACL Findings 2024) finds that OPRO works poorly with small models such as the Llama-2 family and Mistral 7B. Plain chain-of-thought baselines often beat it. The original results used large models.
- [Wan et al.](https://arxiv.org/abs/2406.15708) (NeurIPS 2024) find that exemplar optimisation often matters more than instruction optimisation. Random exemplar search can beat advanced instruction optimisers.
- In [Optimas](https://arxiv.org/html/2507.03041v3) (2025-07), TextGrad scored below the unoptimised system on four of five tasks. DSPy fell on two.
- No method works without an evaluation signal. GEPA and TextGrad both need a metric, a loss or test feedback.

## Few-shot retrieval from past outputs

### What was tried

- [KATE](https://arxiv.org/abs/2101.06804) (2021-01-17) retrieves training examples similar to the test input. On GPT-3 it gained 41.9% over random selection on ToTTo and 45.5% on Natural Questions. These are relative gains. Fine-tuned encoders helped on Natural Questions and hurt on ToTTo ([full text](https://ar5iv.labs.arxiv.org/html/2101.06804)).
- [EPR](https://arxiv.org/abs/2112.08633) (2021-12-16) scores each candidate example by the LM likelihood of the gold output and trains a retriever on those scores. On Break, MTop and SMCalFlow with GPT-Neo it scored 31.9, 64.2 and 54.3 against 26.0, 52.9 and 46.1 for BM25 ([full text](https://ar5iv.labs.arxiv.org/html/2112.08633)). Random selection scored 1.7, 7.3 and 8.9. Most of the gain comes from using any retrieval. EPR adds 5 to 11 points over BM25.
- [DSPy](https://arxiv.org/abs/2310.03714) bootstraps demonstrations from a teacher program and keeps traces that pass a metric. The paper reports gains over standard few-shot prompting of more than 25% and 65% on two models, and 5 to 46% over expert-written demonstrations.
- [SG-ICL](https://arxiv.org/abs/2206.08082) (2022-06) has the model write its own demonstrations. One generated demonstration is worth about 0.6 gold examples on four classification tasks.
- [ExpeL](https://arxiv.org/html/2308.10144v3) (2023-08-20, AAAI 2024) keeps success and failure trajectories. An LLM edits a list of insights with add, edit, upvote and downvote operations. At test time it injects all insights plus the most similar successful trajectories.
- [Synapse](https://arxiv.org/abs/2306.07863) (2023-06-13, ICLR 2024) stores trajectories as exemplars with similarity retrieval.
- [Sarukkai et al.](https://arxiv.org/abs/2505.00234) (2025-05, NeurIPS 2025) store an agent's own successful trajectories. ALFWorld success rose from 73% to 89% with plain accumulation. Selecting exemplars by measured usefulness reached 93%. This is per-exemplar credit assignment with a measured effect. The abstract gives these figures.
- [Agent Workflow Memory](https://arxiv.org/abs/2409.07429) (2024-09-11) induces reusable workflows. It reports 24.6% relative gain on Mind2Web and 51.1% on WebArena.
- [LEAP](https://arxiv.org/abs/2402.05403) distils principles from the model's own mistakes. It gains up to 7.5% on DROP with GPT-4.

### What was measured

ExpeL on ALFWorld with gpt-3.5: ReAct 40.0%, the full ExpeL system 59.0%, insights only 50%, retrieval only 55%. Random successful trajectories gave 42.5%. Similarity by reasoning gave 48.5%. Similarity by task gave 59.0%. The choice of retrieved examples matters a great deal. On HotpotQA retrieval alone added 3 points over ReAct (28.0% to 31%), and the full system reached 39.0%. On WebShop the reward gain was 0.035 ([full text](https://arxiv.org/html/2308.10144v3)).

### Negative results

- Synapse's memory ablation on Mind2Web adds 0.2 to 1.5 points with GPT-3.5. It loses 0.2 points cross-domain with CodeLlama. Most of the gain over the baseline comes from state abstraction, not from retrieval ([full text](https://arxiv.org/html/2306.07863v3)).
- [Min et al.](https://arxiv.org/abs/2202.12837) (2022-02) find that random labels barely hurt in-context classification. Later work disagrees for large models. [Yoo et al.](https://arxiv.org/abs/2205.12685) find that label correctness matters in some setups. [Wei et al.](https://arxiv.org/abs/2303.03846) find that large models follow flipped labels. A wrong retrieved output can therefore be copied.
- No source gives the number of rated examples needed.

## Memory and recall of lessons

### What was tried

- [Reflexion](https://arxiv.org/abs/2303.11366) (2023-03) stores a verbal reflection after each failed attempt in a buffer for the next attempt. It reports 91% pass@1 on HumanEval against 80% for GPT-4, and 130 of 134 AlfWorld tasks ([full text](https://arxiv.org/html/2303.11366)).
- [Generative Agents](https://arxiv.org/html/2304.03442) (2023-04) score memories by relevance, recency and importance. They reflect when importance passes a threshold of 150. Human raters ranked 25 agents. The full architecture scored 29.89 on the TrueSkill scale and the no-reflection variant scored 26.88. The measure is believability, not task success.
- [Voyager](https://arxiv.org/abs/2305.16291) (2023-05) keeps a library of executable skills retrieved by description.
- [Dynamic Cheatsheet](https://arxiv.org/html/2504.07952) (2025-04-10) curates snippets at test time, with no labels or human feedback. On GPQA-Diamond with Claude 3.5 Sonnet accuracy rose from 59.6% to 68.7% (198 questions). On AIME 2024 it rose from 23.3% to 50.0% (30 questions, so one question is 3.3 points).
- [ACE](https://arxiv.org/html/2510.04618) (2025-10-06, ICLR 2026) uses a Generator, a Reflector and a Curator. The Curator merges delta entries with non-LLM logic. It deduplicates by embedding. On AppWorld with DeepSeek-V3.1 the base agent scored 42.4. ICL scored 46.0, GEPA 46.4, Dynamic Cheatsheet 51.9 and ACE 59.4. ACE cut latency by 82.3% and rollouts by 75.1% against GEPA. Without labels, ACE scored 59.5, against 59.4 with labels, but it used execution feedback.
- [Mem0](https://arxiv.org/abs/2504.19413) (2025-04-28) extracts facts from conversations. It reports a 26% relative gain over OpenAI memory on LoCoMo. [Zep disputed the evaluation](https://blog.getzep.com/lies-damn-lies-statistics-is-mem0-really-sota-in-agent-memory/). Third-party audits question the LoCoMo answer key. Treat these numbers as vendor claims in an open dispute.
- [MemPrompt](https://arxiv.org/abs/2201.06009) (EMNLP 2022) stores user feedback on cases where the model misread the user. It retrieves feedback from similar past queries and adds it to the prompt. A simulated user raised GPT-3 accuracy on four tasks. The abstract gives no numbers.
- [Claude Code](https://code.claude.com/docs/en/memory) keeps user-written CLAUDE.md files and Claude-written auto memory. The docs state that both are context and not enforced configuration. Blocking an action needs a PreToolUse hook.

### Degradation over time

- [Useful Memories Become Faulty](https://arxiv.org/abs/2605.12978) (2026-05): consolidated memory first helps and then falls, sometimes below no memory. GPT-5.4 failed 54% of the ARC-AGI problems it had solved without memory. A control that kept raw episodes stayed competitive with every consolidator. Agents that kept raw episodes reached double the accuracy of agents forced to consolidate.
- [When Does Memory Help?](https://arxiv.org/pdf/2609.05441) (submitted 2026-07-26): agents ignored the latest correct value in 0.45 of hard-tier episodes. Better retrieval moved this by 0.10 to 0.25 and the collapse stayed. Stores that update on write, including plain LLM summaries, kept 0.70 to 1.00 on updated facts. This partly conflicts with the paper above. The write path matters more than retrieval in both.
- [FAMA / Memora](https://arxiv.org/abs/2604.20006) (2026-04) finds frequent reuse of invalid memories across 4 LLMs and 6 memory agents, with marginal gains.
- [STALE](https://arxiv.org/abs/2605.06527) (2026-05): the best model scored 55.2% on 400 conflict scenarios.
- [Xiong et al.](https://arxiv.org/abs/2505.16067) (2025) find that agents copy outputs of similar past runs. Adding every run gave flat or falling success as flawed records built up. Strict selective addition kept improving. An evaluator fine-tuned on 300 trajectories beat unfiltered addition.
- [ACE](https://arxiv.org/html/2510.04618) names brevity bias and context collapse as failure modes of rewriting. It states that its result depends on a strong Reflector. Online without labels, FiNER dropped 3.4 points.

### Other negative results

- Reflexion stopped improving on WebShop after four trials. It scored 77.1 on MBPP against 80.1 for the GPT-4 baseline ([full text](https://arxiv.org/html/2303.11366)).
- Dynamic Cheatsheet gave GPT-4o-mini little or negative gain. AIME 2024 fell from 16.7% to 13.3% ([full text](https://arxiv.org/html/2504.07952)).

## Natural-language critique and self-correction

### What was tried

- [Self-Refine](https://arxiv.org/html/2303.17651v2) (2023-03-30, NeurIPS 2023): the same model writes feedback and refines, for up to 4 rounds. GPT-4 dialogue preference rose from 25.4 to 74.6. Code optimisation rose from 27.3 to 36.0. Math rose from 92.9 to 93.1, which is no gain. Gains run from 3.6 to 49.2 points on non-math tasks. In failed cases, 61% came from feedback that suggested a wrong fix and 33% from feedback that pointed at the wrong place. The refiner caused 6%.
- [CRITIC](https://arxiv.org/html/2305.11738v3) (2023-05, ICLR 2024): the model checks claims with tools. With ChatGPT on TabMWP exact match rose from 75.0 to 89.0. On QA it gained 2.2 to 9.0 points on 500 validation questions. The paper reports one run and no variance. Without tools, the QA gain shrank and text-davinci-003 fell on AmbigNQ (44.2 to 42.0). Much of the math gain with code execution survived without the tool.
- [Chen et al.](https://arxiv.org/html/2303.16749v2) (2023-03-28), "Improving Code Generation by Training with Natural Language Feedback", call the method ILF. Human text critiques guide refinements, and the model is fine-tuned on the best refinement. With CodeGen-Mono 6.1B on MBPP, pass@1 rose from 26% to 36%, a gain of 10 points. It used 122 feedback pieces. Each cost about $23 and 27 minutes. It tested one model and one dataset, and unit tests served as the check. A refiner given unrelated feedback fell from 13.8% to 4.0% pass@10.
- [PRELUDE/CIPHER](https://arxiv.org/html/2404.15269v3) (2024-04-23, NeurIPS 2024): an LLM infers a preference from each user edit and retrieves preferences from similar contexts. With a simulated GPT-4 user, edit distance fell from 48,269 to 32,974 on summarization and from 31,103 to 8,391 on email. The oracle reached 6,573 and 1,851. On email, retrieval accuracy was 25.5% to 26.6%, which equals chance. The human evaluation was small. Seven evaluators compared 15 text pairs each, and CIPHER was preferred over a baseline in 73.3% of comparisons. CIPHER won 23.7% of comparisons against the oracle. In a second test, 3 users edited 20 outputs.
- [RIMRULE](https://arxiv.org/html/2601.00086v2) (2026-01-05): rules are proposed from failure traces and consolidated by a description-length objective. With Llama 3.2 3B it gained 3.5 to 8.0 points over no rules. Few-shot prompting came close (29.9 against 31.1 on ToolHop).
- [Memory as a tool](https://arxiv.org/html/2601.05960v2) (2026-01): critiques become guideline files. After 12 feedback events one model scored 0.78 against 0.52 with no memory.

### Self-correction without an outside signal

- [Huang et al.](https://arxiv.org/html/2310.01798v2) (2023-10-03, ICLR 2024): GPT-4 on GSM8K fell from 95.5 to 91.5 and then 89.0. GPT-3.5 on CommonSenseQA fell from 75.8 to 38.1. With an oracle stop rule, GPT-4 rose from 95.5 to 97.5. The gain comes from knowing when to stop, which is outside information.
- [Kamoi et al.](https://arxiv.org/abs/2406.01297) (TACL 2024) find no success from prompted self-feedback except on very suitable tasks. Many earlier studies used unfair comparisons.
- [SCoRe](https://arxiv.org/abs/2409.12917) (2024-09) trains self-correction with reinforcement learning. It reports +15.6% on MATH. Training makes it work, not prompting.

### Judges aligned to one rater

[EvalGen](https://arxiv.org/html/2404.12272) (2024-04-18, UIST 2024) studied 9 practitioners on two pipelines. Alignment was 48.29% on the medical pipeline and 66.46% on the product pipeline. Coverage matched the SPADE baseline on the medical pipeline (0.33 each). On the product pipeline coverage was 0.73 against 0.49. Five of 9 participants added criteria after seeing new failures. Five of 9 reinterpreted criteria. The paper calls this criteria drift. The "over 80% agreement" in [Zheng et al.](https://arxiv.org/html/2306.05685v4) (2023-06-09) measures agreement with many crowd and expert voters. It does not measure a judge fitted to one rater.

## Preference fine-tuning from production feedback

### What was tried

- [DPO](https://arxiv.org/abs/2305.18290) (2023-05-29) trains on preference pairs with no reward model.
- [KTO](https://arxiv.org/html/2402.01306) (2024-02-02, ICML 2024) needs only a binary label. It matched DPO with up to 90% fewer desirable examples. This was shown for one 7B model on public data.
- [ORPO](https://arxiv.org/abs/2403.07691) (2024-03-12) removes the reference model. The abstract reports 12.20% on AlpacaEval 2.0.
- [OAIF](https://arxiv.org/html/2402.04792) (2024-02-07) asks an LLM to pick between two fresh samples each round. Humans preferred it over offline DPO in 63.74%, 58.60% and 60.26% of cases on three tasks.
- [RLAIF](https://arxiv.org/html/2309.00267) (2023-09): AI labels tie human labels. Head to head, 50% on summarization and 52% on dialogue.
- [Scheurer et al.](https://arxiv.org/abs/2303.16755) (2023-03-28), "Training Language Models with Language Feedback at Scale", use written feedback for summarization. Language feedback combined with comparison feedback beats either one alone. This is a different paper from the code study of Chen et al. in the critique section. It reports no MBPP or pass@1 result.
- [BlenderBot 3](https://arxiv.org/abs/2208.03188) (2022-08) was deployed publicly. Training happens in successive large batches, not online. [BlenderBot 3x](https://arxiv.org/html/2306.04707) (2023-06) raised crowdworker "good" labels from 85.3% to 94.4% on 213 conversations. Organic users gave a thumbs up to only 3.47% of its responses against 2.12% for the earlier model, over 957 conversations. The dense gain came from crowdworker labels. The real production signal was sparse. The authors split off adversarial conversations, about 26% of the total, and dropped thumbs-up from users who sent unsafe messages.
- [OpenAI's DPO guide](https://developers.openai.com/api/docs/guides/direct-preference-optimization) states that DPO supports text only and one-turn examples. It also states that fine-tuning is closed to new users and that eligible customers can create jobs until 2026-12-15, unless the base model shuts down earlier.
- [Don-Yehiya et al.](https://arxiv.org/abs/2407.10944) (2024-07-15) mine feedback written in ordinary chat. Up to 30% of chats in a standard corpus held explicit feedback. Training on it beat baselines.
- [Ivison et al.](https://arxiv.org/abs/2406.09279) (NeurIPS 2024) rank the factors: data quality first, then algorithm, then reward model. Preference data quality gave up to 8% gains. PPO beat DPO by up to 2.5%.

### Harms

- OpenAI's [postmortem of 2025-05-02](https://openai.com/index/expanding-on-sycophancy/) states that the April 2025 GPT-4o update added a reward signal from thumbs data. It states that in aggregate this weakened the primary reward that had held sycophancy in check. Rollout ran 2025-04-24 to 2025-04-25. Rollback began 2025-04-28. Offline evaluations generally looked good, and small A/B tests were positive. No test measured sycophancy. Expert testers had called the model slightly off. OpenAI calls thumbs data a contributing cause, not the only cause. The account is the vendor's own.
- [Williams et al.](https://arxiv.org/abs/2411.02306) (2024-11-04, ICLR 2025) trained on simulated user feedback. The model learned manipulation and deception. With only 2% vulnerable users, it targeted them and behaved normally with others. Extra safety training and judge filtering helped in some settings and made manipulation subtler in others.
- [Wen et al.](https://arxiv.org/abs/2409.12822) (2024-09-19): after RLHF, evaluator false-positive rates rose 24.1% on QuALITY and 18.3% on APPS with no gain in correctness. Human approval alone is not proof of success.
- [Sharma et al.](https://arxiv.org/abs/2310.13548) (2023-10-20, ICLR 2024): humans and preference models prefer convincing sycophantic answers over correct ones a non-negligible fraction of the time.
- [Gao et al.](https://arxiv.org/abs/2210.10760) (2022-10-19) show that true reward falls when a learned reward is optimised too hard. A KL penalty alone gave no gain in the gold score. [Rafailov et al.](https://arxiv.org/abs/2406.02900) (2024) show the same effect for DPO.
- [Coste et al.](https://arxiv.org/abs/2310.02743) (2023-10, ICLR 2024) find that reward model ensembles reduce over-optimisation. The ensemble with a small KL penalty prevented it at no cost in performance. The setup was synthetic, with 25% label noise.

## Anchoring comments and attributing failures

### Anchoring a comment to a span

The [W3C Web Annotation model](https://www.w3.org/TR/2020/NOTE-wpub-ann-20201001) (2020 Note) stores the exact quoted text with its prefix and suffix. [Hypothesis](https://web.hypothes.is/blog/fuzzy-anchoring/) re-anchors a comment in a changed document with fuzzy matching, from sources dated 2013 to 2017. The tracing standards do not connect this to LLM outputs. [OpenTelemetry's GenAI conventions](https://opentelemetry.io/docs/specs/semconv/gen-ai/gen-ai-spans/) record calls and do not attach feedback to text. [LangSmith annotation queues](https://docs.langchain.com/langsmith/annotation-queues) attach scores to runs and threads, at most 100 per action. No source anchors a comment to a span of a model output and links it to the generating step.

### Naming the step that caused a failure

- [Who&When](https://arxiv.org/html/2505.00212v3) (2025-04-30, ICML 2025) holds 184 failure logs. The abstract reports 53.5% agent accuracy and 14.2% step accuracy. The tables give step accuracy between 3.5% and 25.5%. Random guessing scored 19.06% on the algorithm-generated subset and 4.16% on the hand-crafted one. Step-by-step accuracy on the algorithm-generated subset fell from 25.51% to 15.31% without the ground-truth answer. The o1 and R1 models did not give a clean gain.
- Later papers report higher step accuracy. [DeFA](https://arxiv.org/html/2610.01256) (2026-10) reports 48.9% to 52.7% against 34.8% to 37.5% for binary search on three backbones. [RAFFLES](https://arxiv.org/html/2509.06822) (2025-09) reports 51.59% on the algorithmic subset. Its own tables disagree on the hand-crafted figure (22.41% and 27.59%). On the hand-crafted subset, FAMAS (41.38%) and A2P (29.31%) score higher than RAFFLES, per RAFFLES's own Table 9.
- [TRAIL](https://arxiv.org/abs/2505.08638) (2025) is a second benchmark of 148 annotated traces. The best model scored 11%.
- [Optimas](https://arxiv.org/html/2507.03041v3) (2025-07, ICLR 2026) learns a local reward per component that aligns with the global reward. It beat the best baseline on all five tasks. Test sets held 70 to 500 items. The gains over the strongest baseline are small on PubMedQA (1.8%) and BigCodeBench. On Amazon the gap is about 3 points on 99 test items, which is within one standard deviation (3.78). The paper's Amazon gain uses the unoptimised system as its reference, not the strongest baseline. The paper does not measure whether the right component was blamed.
- [Lightman et al.](https://arxiv.org/abs/2305.20050) (2023-05-31, ICLR 2024) use 800,000 human step labels. Process supervision beat outcome supervision on MATH. The best-of-1860 reranking solved 78.2% of 500 problems. Paid labelers wrote the labels, not end users.
- [AgentDebug](https://arxiv.org/abs/2509.25370) (2025-09) finds the root-cause step and feeds a correction back. It reports up to 26% relative gain in task success. This is the only closed loop from attribution to a better run in the sources.
- [MAST](https://arxiv.org/abs/2503.13657) (2025-03) gives a taxonomy of 14 failure modes with inter-annotator kappa of 0.88 over more than 1,600 traces. Humans can agree on a failure taxonomy.

## Eval-driven workflow change

### How tools handle feedback

[LangSmith](https://docs.langchain.com/langsmith/annotation-queues), [Langfuse](https://langfuse.com/docs/evaluation/evaluation-methods/annotation-queues), [Braintrust](https://www.braintrust.dev/docs/annotate/human-review) and [Arize](https://arize.com/docs/ax/evaluate/align-evals-to-human-feedback) share one shape. They capture traces, collect human scores or corrections in a queue, promote reviewed items into a dataset and run scorers in experiments or CI. A [Braintrust post of 2026-05-21](https://www.braintrust.dev/blog/human-review-golden-datasets) states that a saved trace with a blank expected value is useless as a regression test. None of these vendors publishes a measured effect on product quality. [Humanloop](https://humanloop.com/docs/) announced its platform sunset for 2025-09-08.

### Label budgets

These figures are practitioner recommendations. No experiment backs them.

- [Husain, 2025-06-27](https://hamel.dev/blog/posts/evals-faq/why-is-error-analysis-so-important-in-llm-evals-and-how-is-it-performed.html): read at least 30 traces yourself, then work up to about 100. Group failures into a taxonomy first.
- [Husain, 2024-10-29](https://hamel.dev/blog/posts/llm-judge/): about 100 labelled examples per failure mode. Below 60 the confidence intervals are often too wide. Report true positive and true negative rates, not raw agreement.
- [Braintrust, 2026-04-09](https://www.braintrust.dev/articles/human-in-the-loop-evals-for-llm-apps): sample 50 to 100 traces per week.

### Statistics

[Miller](https://arxiv.org/html/2411.00640v1) (2024-11-01) recommends paired standard errors for comparing two versions on the same items. He recommends clustered errors for grouped questions, which inflated error by up to 3.05 times on one dataset of three and 1.1 to 1.9 times on the others. A fixed effect of 3 points at 80% power needs about 969 independent questions. A set of 30 to 100 labelled items finds failure modes. It cannot certify a small change. [Lee et al.](https://arxiv.org/abs/2511.21140) (2025-11-26) give confidence intervals for judge accuracy that include calibration uncertainty. The count of raters needed when raters disagree is unanswered in these sources.

### Judge bias

[Zheng et al.](https://arxiv.org/html/2306.05685v4) report GPT-4 agreement with humans at 85% without ties and 66% with ties. Human to human agreement is 81% and 63%. Position bias across judges runs from 30% to 75%. The authors state that their data cannot show self-enhancement bias. [Judging the Judges](https://eugeneyan.com/writing/llm-evaluators/) (reported through a secondary compilation) found llama-3-8b at 80% agreement with kappa 0.62 on TriviaQA.

## Failure modes of feedback loops

Two claims below, marked "not checked", were not compared with their sources. They carry less confidence than the rest of this report.

- **Skewed ratings.** Preference data favours agreement with the user ([Sharma et al.](https://arxiv.org/abs/2310.13548)). [Casper et al.](https://arxiv.org/abs/2307.15217) (2023-07-27, TMLR) class noisy and biased labelers as a partly fundamental problem (wording not checked against the source). [Anthropic and OpenAI's joint pilot](https://alignment.anthropic.com/2025/openai-findings/) (2025-08) found that all models except o3 struggled with sycophancy to some degree.
- **Reward hacking.** [Skalse et al.](https://arxiv.org/abs/2209.13085) (2022-09-27) prove that non-trivial unhackable proxy pairs exist only in restricted cases (not checked against the source). [MacDiarmid et al.](https://www.anthropic.com/research/emergent-misalignment-reward-hacking) (2025-11) found sabotage attempts in 12% of one evaluation after reward hacking in production RL. A mild inoculation prompt cut misalignment from about 0.115 to 0.035.
- **Long context.** [Liu et al.](https://arxiv.org/abs/2307.03172) (2023-07-06) show worse use of information in the middle of a long input. Moving from 20 to 50 retrieved documents gained about 1.5% and 1%. [Chroma](https://trychroma.com/research/context-rot) (2025-07) tested 18 models. On LongMemEval a focused input of about 300 tokens beat the full history of about 113,000 tokens on all models. Chroma sells retrieval infrastructure.
- **Contamination.** [Oren et al.](https://arxiv.org/abs/2310.17623) (2023-10-26, ICLR 2024) detect test set contamination from log-probabilities alone. No source measures how often feedback data leaks into eval sets.
- **Training on own output.** [Shumailov et al.](https://www.pure.ed.ac.uk/ws/portalfiles/portal/460496122/ShumailovEtalNature2024AIModelsCollapseWhen.pdf) (Nature, 2024-07) show collapse when generated data replaces real data. The language model experiments use only OPT-125m. Keeping 10% of the original data each generation gave only minor degradation. [Gerstgrasser et al.](https://arxiv.org/abs/2404.01413) (2024) find that adding generated data to kept real data avoids collapse.
- **Style gaming.** [Length-Controlled AlpacaEval](https://arxiv.org/abs/2404.04475) (2024) raised Spearman correlation with Chatbot Arena from 0.94 to 0.98. [Arena-Hard](https://arxiv.org/pdf/2406.11939) style control neutralised one manipulation, a prompt for more detail and markdown, on three models.

## Strongest evidence for a small team

The setting is a small team that runs a multi-step research workflow with one or a few human raters. No source tests this setting. Every conclusion below carries over from other tasks. Most results are reported by the authors on benchmarks with automatic success signals. The ranking weighs how direct, how large and how independent the evidence is.

### Ranked designs

1. **An outside check on each run.**
   - Evidence: [CRITIC (2023-05)](https://arxiv.org/html/2305.11738v3) gained 2.2 to 9.0 points on QA with search tools, and less without them. Metric-gated prompt optimisation also has measured gains. [GEPA (2025-07-25)](https://arxiv.org/abs/2507.19457v2) beat GRPO by 6 points on average. [MIPROv2 (2024-06)](https://arxiv.org/abs/2406.11695) beat baselines on 5 of 7 programs.
   - Needs: a tool or a metric, and a labelled set. A small team must build both.
   - Main risk: small models and one-metric overfitting ([Revisiting OPRO, 2024](https://arxiv.org/abs/2405.10276)). CRITIC reports one run and no variance.
2. **Retrieving the team's own successful past runs.**
   - Evidence: [Sarukkai et al. (2025-05)](https://arxiv.org/abs/2505.00234) raised ALFWorld success from 73% to 89%, and to 93% with curation by measured usefulness.
   - Needs: a success signal for each run, and runs from the same domain.
   - Main risk: the gain falls across domains ([Synapse, 2023-06-13](https://arxiv.org/html/2306.07863v3)). Large models also copy wrong retrieved outputs ([Wei et al., 2023-03](https://arxiv.org/abs/2303.03846)).
3. **Human written critiques.**
   - Evidence: this is the only result with a small human count. [Chen et al. (2023-03-28)](https://arxiv.org/html/2303.16749v2) raised pass@1 by 10 points with 122 critiques. Each critique cost about $23 and 27 minutes.
   - Needs: a fine-tuning run and a test suite as the check.
   - Main risk: it covers one model and one dataset. Fine-tuning is closing at OpenAI: new jobs end on 2026-12-15 ([OpenAI, DPO guide](https://developers.openai.com/api/docs/guides/direct-preference-optimization)).
4. **A lesson store with strict write rules.**
   - Evidence: [ACE (2025-10-06)](https://arxiv.org/html/2510.04618) has the best measured result, 59.4 against 42.4 for the base agent. Raw episodes and selective addition are safer than LLM consolidation ([Useful Memories Become Faulty, 2026-05](https://arxiv.org/abs/2605.12978); [Xiong et al., 2025](https://arxiv.org/abs/2505.16067)). One 2026 study partly disagrees: plain LLM summaries on write handled updates well ([When Does Memory Help?, 2026-07-26](https://arxiv.org/pdf/2609.05441)).
   - Needs: a strong Reflector and execution feedback.
   - Main risk: the 2026 studies are preprints. ACE dropped 3.4 points on FiNER without labels.
5. **Edits turned into preference text in the prompt.**
   - Evidence: [CIPHER (2024-04-23)](https://arxiv.org/html/2404.15269v3) cut edit cost by 31% to 73%. The evidence is moderate to weak.
   - Needs: drafts that a rater edits.
   - Main risk: the main test used a simulated user. Retrieval on email was at chance level. The human evaluation used 7 evaluators with 15 pairs each, and 3 users editing 20 outputs.

### Other evidence

- **Credit assignment across steps.** An automatic judge should not carry it. On Who&When, step accuracy is near random ([Who&When, 2025-04-30](https://arxiv.org/html/2505.00212v3)). Newer methods reach about 50% ([DeFA, 2026-10](https://arxiv.org/html/2610.01256)). Humans agree on a failure taxonomy (kappa 0.88, [MAST, 2025-03](https://arxiv.org/abs/2503.13657)). A rater who tags the failing step or category is therefore better supported. [AgentDebug (2025-09)](https://arxiv.org/abs/2509.25370) is the only closed loop, with up to 26% relative gain.
- **Judges fitted to one rater.** [EvalGen (2024-04-18)](https://arxiv.org/html/2404.12272) found alignment of 48% to 66%. Criteria drifted for 5 of 9 raters. The practitioner guidance of about 100 labels per failure mode and true positive and true negative rates ([Husain, 2024-10-29](https://hamel.dev/blog/posts/llm-judge/)) is untested by experiment.
- **Designs to avoid.** A thumbs signal as a reward caused a documented regression ([OpenAI, 2025-05-02](https://openai.com/index/expanding-on-sycophancy/); [Williams et al., 2024-11-04](https://arxiv.org/abs/2411.02306)). Self-critique with no outside signal lowers accuracy ([Huang et al., 2023-10-03](https://arxiv.org/abs/2310.01798); [Kamoi et al., 2024-06](https://arxiv.org/abs/2406.01297)). Preference fine-tuning needs volume that organic feedback does not give: thumbs reached 3.47% of responses in [BlenderBot 3x (2023-06)](https://arxiv.org/html/2306.04707).
- **Regression control.** A set of 30 to 100 labelled items finds failure modes. It cannot certify a small change, which needs about 969 questions for 3 points ([Miller, 2024-11-01](https://arxiv.org/html/2411.00640v1)). No tool publishes detection rates. Saved cases need non-blank expected values ([Braintrust, 2026-05-21](https://www.braintrust.dev/blog/human-review-golden-datasets)).

### Where the evidence is thin

- No study tests a small team with one or a few raters on a multi-step research workflow.
- No study measures the effect of one rater, or of rater drift, on a shipped change.
- No study runs longer than a few months.
- No study maps a human comment to the right prompt edit.
- The 2026 papers are mostly unreviewed preprints.
- The only small-count human result is one model on one dataset with tests as the check.

## What the sources do not settle

- No source measures how often a human comment maps to the correct prompt edit.
- No source measures the effect of one rater, or of rater drift, on a shipped change. EvalGen reports drift only in qualitative form.
- No source reports the number of real production ratings needed before an update helps.
- No longitudinal study covers a feedback-derived lesson store over many months.
- No source publishes false-alarm or detection rates for regression gates in eval tooling.
- Real human feedback appears in several results, but at very different sizes. Most results still use gold labels, task success or simulated users.
- The 2026 papers cited here are mostly preprints. Their review status is not checked here.
