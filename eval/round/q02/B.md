# Offline evaluation of LLM prompt and workflow changes: methods, run counts, and Langfuse vs. building your own

**Summary.** Teams test a prompt or workflow change offline by running the old and new versions on the same fixed dataset. They score each output with code checks, LLM judges or human reviewers, and compare the results question by question. A result is trustworthy when its confidence interval excludes zero, not after some fixed number of runs. What matters most is the number of distinct test cases. Repeated runs per case only remove within-case noise. Small datasets of 20–50 cases catch large effects. Detecting a 5-point change usually takes hundreds to over a thousand cases. LLM judges are noisy too and may need around 11 repeated verdicts. Langfuse is an MIT-licensed tracing and evaluation platform. It stores traces in ClickHouse, links datasets to experiment runs, and attaches scores to both. Building your own tooling pays off mainly for review interfaces and app-specific evaluators. Rebuilding storage and tracing rarely does.

## How teams evaluate changes offline

The standard loop has four parts: a dataset of test cases, a task function that runs your application on each case, evaluators that score each output, and a comparison across versions. Langfuse describes it this way: a *dataset item* has an input and an optional expected output, and an *experiment run* is "one execution of your task against every item in a dataset" ([Langfuse core concepts](https://langfuse.com/docs/evaluation/core-concepts)). Offline evaluation runs this before release. Online evaluation scores live production traces. Interesting production examples are then fed back into datasets ([Langfuse evaluation overview](https://langfuse.com/docs/evaluation/overview)).

Anthropic's agent-eval guidance (January 2026) adds several working rules ([Anthropic, Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)):

- **Start small and real.** "20-50 simple tasks drawn from real failures is a great start." Early changes tend to have large effects, so small samples can detect them.
- **Split capability from regression.** Capability evals should start with a low pass rate. Regression suites should sit near 100%. Tasks that become reliably solved "graduate" into the regression suite.
- **Prefer deterministic graders.** Code checks are fast and reproducible but brittle. Model graders are flexible but non-deterministic and need calibrating against humans. Human graders are the gold standard and are used sparingly, mainly to calibrate the others.
- **Isolate trials.** Leftover state between trials can cause correlated failures or inflate scores. In one case, Claude read git history from earlier trials.
- **Read transcripts.** "You won't know if your graders are working well unless you read the transcripts and grades from many trials." A 0% pass rate across many trials usually means the task is broken.

Practitioners Hamel Husain and Shreya Shankar describe a minimum viable setup with even less infrastructure. Spend about 30 minutes reviewing 20–50 outputs after each significant change. Have one domain expert make the quality calls. Do the analysis in a notebook ([Husain & Shankar, minimum viable evaluation setup](https://hamel.dev/blog/posts/evals-faq/whats-a-minimum-viable-evaluation-setup.html)).

## Where the noise comes from

An offline result has at least four sources of variance. It helps to keep them apart, because each one has a different fix.

1. **Which test cases you picked.** Anthropic's Evan Miller treats eval questions as drawn from an unseen "question universe." The score is then an estimate of underlying skill, with a standard error ([Anthropic, A statistical approach to model evaluations](https://www.anthropic.com/research/statistical-approach-to-model-evals); [arXiv:2411.00640](https://arxiv.org/abs/2411.00640)). This is usually the largest source, and only more cases reduce it.
2. **Sampling randomness in the model.** Each answer to the same question has a random component. Anthropic's guidance treats this as the reason to run multiple trials ([Anthropic, Demystifying evals](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)).
3. **Inference nondeterminism even at temperature 0.** Thinking Machines (September 2025) sampled 1,000 completions at temperature 0 from Qwen3-235B and got 80 unique completions. With batch-invariant kernels, all 1,000 were identical ([Thinking Machines, Defeating nondeterminism in LLM inference](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)). Hosted APIs generally don't offer that guarantee, so setting temperature 0 does not make a single run reproducible.
4. **Grader noise.** LLM judges disagree with themselves. A 2025 EMNLP Findings paper reports "low intra-rater reliability" across repeated runs with identical settings ([Haldar & Hockenmaier, Rating Roulette](https://aclanthology.org/2025.findings-emnlp.1361)). An April 2026 preprint ran 50 pairwise trials per question and found that verdicts flipped 13.6% of the time on average. It also found that semantically equivalent prompt templates changed majority outcomes in 25% of tested cases ([Yagubyan, The Coin Flip Judge?](https://arxiv.org/abs/2606.13685)). A judge can also be consistent without being correct: high self-consistency did not imply agreement with human raters ([arXiv:2609.13824](https://arxiv.org/pdf/2609.13824)).

Benchmark research reaches the same conclusion. Meta-affiliated authors note that teams "rarely quantify the variance in our evaluation benchmarks." That variance decides whether a performance difference means anything ([Madaan et al., Quantifying Variance in Evaluation Benchmarks](https://arxiv.org/abs/2406.10229)).

## How many runs before a result can be trusted

There is no universal number. "Runs" can mean distinct test cases or repeated attempts per case, and the two do different jobs.

**Report a standard error, not just a score.** Miller recommends reporting the standard error of the mean (SEM) with every score. The 95% interval is the mean ± 1.96 × SEM ([Anthropic](https://www.anthropic.com/research/statistical-approach-to-model-evals)). A change counts as trustworthy when the interval for the *difference* excludes zero.

**Compare versions question by question.** Old and new prompts answer the same cases, so test the per-question differences rather than two separate averages. Miller found per-question scores of frontier models correlated at 0.3–0.7, which makes paired analysis a "free" variance reduction ([arXiv:2411.00640](https://arxiv.org/abs/2411.00640)).

**Cluster related cases.** Some cases share a source, such as several questions about one document or several turns of one conversation. Naive standard errors are then too small. On popular evals, clustered errors were more than three times the naive ones ([Anthropic](https://www.anthropic.com/research/statistical-approach-to-model-evals)).

**Repeat attempts per case, then average.** Resampling several answers per question and averaging per question shrinks the within-question noise. Inspect's `epochs` parameter does this ([Anthropic](https://www.anthropic.com/research/statistical-approach-to-model-evals)). Inspect averages scores across epochs by default, with optional reducers ([Inspect reference](https://inspect.aisi.org.uk/reference/inspect_ai.html)). Repeats cannot fix having too few distinct cases.

**Do the power analysis before running.** Miller recommends stating the effect you want to detect, for example a 3-point gain, and computing the number of questions needed ([Anthropic](https://www.anthropic.com/research/statistical-approach-to-model-evals)). The standard two-sided test at 5% significance and 80% power gives these figures for a pass/fail eval with a baseline around 70%:

| Effect to detect | Independent comparison | Paired (per-question correlation 0.5) |
|---|---|---|
| 20 points | ~80 cases | ~40 cases |
| 10 points | ~330 cases | ~165 cases |
| 5 points | ~1,300 cases | ~660 cases |

These figures are illustrative, not from a source. They show why 20–50 cases are enough for early, large changes ([Anthropic, Demystifying evals](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)), and why prompt tweaks worth a few points need far larger sets or heavy pairing.

**Pick the right metric for repeats.** pass@k is the chance that at least one of k attempts succeeds. pass^k is the chance that all k succeed. At a 75% per-trial rate, pass^3 is about 42% ([Anthropic, Demystifying evals](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)). For user-facing agents, pass^k across 3–5 trials shows inconsistency that a single run hides.

**Repeat judges when they decide close calls.** In one study, about 11 repeated judge verdicts were needed for a majority vote to recover the 50-trial reference verdict with 95% probability. High-variance questions needed 15 ([Yagubyan](https://arxiv.org/abs/2606.13685)). That study covered two OpenAI judges on 29 tasks, so treat the number as an order of magnitude.

## How Langfuse works

**Data model.** Langfuse records traces of your application, including nested observations such as LLM calls, tool calls and retrieval steps. Scores can be attached to traces or experiment runs. Scores come from LLM-as-a-judge evaluators, deterministic code evaluators, human annotation queues, user feedback, or the API/SDK. Experiments compare prompt, model or code versions side by side on the same dataset, and can be launched from the UI, the SDK, or OpenTelemetry ([Langfuse evaluation overview](https://langfuse.com/docs/evaluation/overview)). In the SDK, you supply a task function and evaluators, and Langfuse builds comparison tables for runs on the same dataset ([Langfuse core concepts](https://langfuse.com/docs/evaluation/core-concepts)). For CI, the `langfuse/experiment-action` GitHub Action fails a pull request when your script raises `RegressionError` below a score threshold ([Langfuse evaluation overview](https://langfuse.com/docs/evaluation/overview)).

**Architecture.** Langfuse v3 runs two containers, Web (UI and API) and Worker (asynchronous processing), on top of four stores ([Langfuse self-hosting](https://langfuse.com/self-hosting); [architecture handbook](https://langfuse.com/handbook/product-engineering/architecture)):

- **Postgres** for transactional data.
- **ClickHouse** for traces, observations and scores.
- **Redis/Valkey** for queues and caching.
- **S3/blob storage** for raw events, multimodal inputs and exports.

Ingestion is decoupled. Web writes batches to S3 and queues a reference in Redis, and the Worker loads them into ClickHouse. The Worker also runs evaluations. Langfuse moved to this design because Postgres became a bottleneck at millions of tracing rows by mid-2024 ([Langfuse v3 infrastructure evolution](https://langfuse.com/blog/2024-12-langfuse-v3-infrastructure-evolution)).

**Licensing and ownership.** On June 4, 2025, Langfuse open-sourced its remaining product features under MIT, including LLM-as-a-judge, annotation queues, prompt experiments and the playground. Only enterprise security features such as SCIM, audit logs and data-retention policies stayed commercial ([Langfuse blog](https://langfuse.com/blog/2025-06-04-open-sourcing-langfuse-product)). ClickHouse acquired Langfuse on January 16, 2026. It said Langfuse stays open source under MIT and Langfuse Cloud keeps running ([Langfuse joins ClickHouse](https://langfuse.com/blog/joining-clickhouse); [InfoWorld](https://www.infoworld.com/article/4118621/clickhouse-buys-langfuse-as-data-platforms-race-to-own-the-ai-feedback-loop.html)).

## Comparing the main options

| Tool | Source / license | Self-hosting | Notes |
|---|---|---|---|
| Langfuse | MIT core; enterprise security features paid ([Langfuse](https://langfuse.com/blog/2025-06-04-open-sourcing-langfuse-product)) | Free; Postgres + ClickHouse + Redis + S3 ([docs](https://langfuse.com/self-hosting)) | Owned by ClickHouse since January 2026 |
| LangSmith | Closed source | Enterprise plan only; license key; egress to a license endpoint unless air-gapped ([LangChain docs](https://docs.langchain.com/langsmith/self-hosted); [Kubernetes guide](https://docs.langchain.com/langsmith/kubernetes)) | Tight LangChain integration |
| Braintrust | Closed source | Enterprise only; you host the data plane, Braintrust runs the control plane ([Braintrust docs](https://braintrust.dev/docs/admin/self-hosting)) | Data plane sends only health and system metrics, no traces ([architecture](https://braintrust.dev/docs/admin/self-hosting/architecture)) |
| Arize Phoenix | Elastic License 2.0 | Free self-hosting, no feature gates ([Arize](https://arize.com/docs/phoenix/self-hosting/license)) | ELv2 bars offering it as a managed service |
| promptfoo | Open-source CLI/library | Runs locally / in CI | OpenAI announced its acquisition on March 9, 2026 and said it would keep improving the open-source project ([OpenAI](https://openai.com/index/openai-to-acquire-promptfoo/); [TechCrunch](https://techcrunch.com/2026/03/09/openai-acquires-promptfoo-to-secure-its-ai-agents/)) |
| Inspect | Open source (UK AISI) | Library | First-class `epochs` and reducers for repeated trials ([Inspect](https://inspect.aisi.org.uk/reference/inspect_ai.html)) |

## When to build your own

**Build the review interface.** Husain and Shankar call a custom annotation tool "the single most impactful investment you can make for your AI evaluation workflow." They report that teams with one iterate about 10x faster, and AI coding assistants can build one in hours ([Husain & Shankar, custom annotation tool](https://hamel.dev/blog/posts/evals-faq/should-i-build-a-custom-annotation-tool-or-use-something-off-the-shelf.html)).

**Build the evaluators.** The same authors say to "be prepared to build most of your evaluators from scratch," because generic hallucination or helpfulness scores rarely capture what matters. They also say teams should expect to build failure clustering and error-analysis workflows themselves ([Husain & Shankar, tooling gaps](https://hamel.dev/blog/posts/evals-faq/what-gaps-in-eval-tooling-should-i-be-prepared-to-fill-myself.html)).

**Buy or self-host the storage and tracing layer.** Langfuse's own history shows the cost of doing this yourself: it outgrew Postgres and re-architected around ClickHouse, S3 and queues to handle trace volume ([Langfuse v3](https://langfuse.com/blog/2024-12-langfuse-v3-infrastructure-evolution)). Recreating trace capture, prompt versioning, dataset/run linking and comparison views is rarely a differentiator.

**Build more of the stack in these cases:**

- Your trace volume is small enough that a table plus a notebook is enough. Husain's minimum setup is exactly that ([Husain & Shankar](https://hamel.dev/blog/posts/evals-faq/whats-a-minimum-viable-evaluation-setup.html)).
- Data-residency rules rule out vendor clouds, and closed tools offer self-hosting only on enterprise plans ([LangChain](https://docs.langchain.com/langsmith/self-hosted); [Braintrust](https://braintrust.dev/docs/admin/self-hosting)). Self-hosted Langfuse or Phoenix usually still beats a full rebuild here.
- You need statistics the platforms don't offer, such as paired tests, clustered errors and power analysis. These are a few dozen lines on top of exported scores. Platforms with good bulk export make this easy, and Husain flags weak bulk export as a common tool gap ([Husain & Shankar, tooling gaps](https://hamel.dev/blog/posts/evals-faq/what-gaps-in-eval-tooling-should-i-be-prepared-to-fill-myself.html)).

A common pattern is a hybrid: use an open platform for traces, datasets and run history, and build your own review UI and your own statistical comparison on top of it.

## What is uncertain

- **No standard number of repeats per case.** Anthropic's agent guidance says to run multiple trials but gives no number ([Anthropic](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)). The right count depends on how large the within-case variance is relative to the between-case variance.
- **How far judge-reliability figures generalize.** The "~11 votes" figure comes from one single-author preprint using two OpenAI judges on 29 tasks ([Yagubyan](https://arxiv.org/abs/2606.13685)). Flip rates vary widely by task, model and protocol.
- **Whether hosted APIs are nondeterministic.** The Thinking Machines result concerns self-served inference ([Thinking Machines](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)). Hosted providers' nondeterminism isn't documented in these sources.
- **Applying the statistics to open-ended app evals.** Miller's methods were developed for benchmark-style evals ([arXiv:2411.00640](https://arxiv.org/abs/2411.00640)). How well they transfer to small, hand-built application datasets with judge-based scores isn't settled.
- **Langfuse's long-term direction under ClickHouse.** The MIT commitment is stated ([Langfuse](https://langfuse.com/blog/joining-clickhouse)), but how it plays out is still open. So is how promptfoo's open-source scope develops inside OpenAI.
- **Evidence for the build-vs-buy claims.** The "10x faster iteration" claim is practitioner experience, not a controlled study ([Husain & Shankar](https://hamel.dev/blog/posts/evals-faq/should-i-build-a-custom-annotation-tool-or-use-something-off-the-shelf.html)). Much of the published tool comparison comes from vendors comparing themselves to competitors.
