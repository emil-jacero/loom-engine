# Offline Evaluation of LLM Prompts and Workflows: Methods, Run Counts, Langfuse, and When to Build Your Own

## Summary

Teams evaluate prompt and workflow changes offline in four steps. They review real outputs, turn the failures they see into a test set drawn from production traces, and score with code checks where they can. They use LLM judges only after checking those judges against human labels. About 20–50 tasks catch the large effects of early changes. Detecting a 2–5 point difference takes hundreds to thousands of items, paired comparisons and repeated runs, because outputs vary even at temperature 0. Treat a few-point gap from one run on a few hundred items as noise until a paired test says otherwise.

Langfuse is an MIT-licensed tracing, prompt and experiment platform. It runs on web and worker containers, Postgres, ClickHouse, Redis and S3. It does not yet show repeated runs per test item. Most teams should adopt a platform and build thin custom tools on top of it.

## How teams evaluate changes offline

**Start with error analysis, not infrastructure.** Hamel Husain and Shreya Shankar advise spending 30 minutes reviewing 20–50 outputs after any significant change ([FAQ, Sept 2026](https://hamel.dev/blog/posts/evals-faq/)). This order matters. A UC Berkeley study found "criteria drift": people cannot fully define grading criteria until they have seen outputs ([Shankar et al., 2024](https://arxiv.org/abs/2404.12272)).

**Build the dataset from real traces.** Practitioner heuristics, not measured results, give these sizes:
- Start with about 100 diverse traces and annotate at least 30 yourself.
- Label 100–200 examples per failure mode to validate a judge.
- Expect regression sets to grow past 100 items ([Husain/Shankar](https://hamel.dev/blog/posts/evals-faq/)).

Anthropic's guidance, a vendor view, says 20–50 tasks drawn from real failures is enough to start, because early changes have large effects ([Anthropic, Jan 2026](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)).

**Use code assertions first.** Rechat's assistant relies on hundreds of unit tests run in CI, such as regex checks that no internal IDs leak into answers. The team updates these tests as new failures appear ([Husain, 2024](https://hamel.dev/blog/posts/evals/)). GitHub Copilot runs more than 4,000 offline tests, mostly in CI, on its own platform built on GitHub Actions ([GitHub, Jan 2025](https://github.blog/ai-and-ml/generative-ai/how-we-evaluate-models-for-github-copilot/)).

**Use LLM-as-judge for subjective qualities, and validate it.** An LLM judge is a model prompted to grade outputs. There are two main formats:
- *Single-answer rubric scoring.* GPT-4 rubric scores closely matched pairwise and human verdicts, with more ties and sometimes slightly worse accuracy, but this format scales better ([Zheng et al., 2023](https://arxiv.org/html/2306.05685v4)).
- *Pairwise comparison.* The judge picks the better of two answers.

At Honeycomb, a judge reached more than 90% agreement with a domain expert's pass/fail labels in three prompt iterations. Husain warns that raw agreement misleads on imbalanced data, so report true-positive and true-negative rates. He also says fewer than 60 labeled examples gives confidence intervals too wide to use ([Husain](https://hamel.dev/blog/posts/llm-judge/)). Anthropic recommends a separate judge for each rubric dimension, calibrated against human experts ([Anthropic](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)).

**Agents: outcome or steps?** The sources disagree:
- Anthropic says checking a fixed sequence of tool calls is brittle, and that teams should grade "what the agent produced, not the path it took" ([Anthropic](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)).
- Husain and Shankar agree on starting end-to-end. They then add step-level checks where error analysis shows failures, testing "the tool name, arguments, result, and resulting state as separate checks" ([FAQ](https://hamel.dev/blog/posts/evals-faq/)).

No study compares the two approaches. A workable default is to grade outcomes and add step checks only for failure points you have observed.

## How far LLM judges can be trusted

| Study | What it measured | Result |
|---|---|---|
| [Zheng et al., NeurIPS 2023](https://arxiv.org/abs/2306.05685) | GPT-4 vs human preferences | Over 80% agreement, the same as human-human agreement |
| [Zheng et al.](https://arxiv.org/html/2306.05685v4) | Agreement by gap between compared models | 70% for close pairs, rising to nearly 100% for very different pairs |
| [Zheng et al.](https://arxiv.org/html/2306.05685v4) | Position bias | Only GPT-4 stayed consistent when answer order was swapped in more than 60% of cases |
| [Zheng et al.](https://arxiv.org/html/2306.05685v4) | Verbosity attack | All judges prone to it; GPT-4 resisted best |
| [Panickssery et al., 2024](https://arxiv.org/html/2404.13076v1) | Self-preference; order flips | Models favored their own summaries; GPT-4, GPT-3.5 and Llama 2 reversed preference on swap 25%, 58% and 89% of the time |
| [Thakur et al., 2025](https://arxiv.org/abs/2406.12624) | 13 judges on an easy QA task | Only the largest aligned reasonably, still "quite far behind inter-human agreement" |
| [JUDGE-BENCH, ACL 2025](https://arxiv.org/abs/2406.18403) | 11 LLMs on 20 datasets | Reliability varies widely by task and annotator expertise |
| [Dubois et al., COLM 2024](https://arxiv.org/abs/2404.04475) | Length bias in AlpacaEval | Controlling for length raised correlation with Chatbot Arena from 0.94 to 0.98 |

The point that matters for prompt changes: small changes produce close pairs, and close pairs are where judges agree least with humans. Mitigations from these sources:
- Run pairwise judgments in both orders and count a win only if both calls agree.
- Control for length.
- Validate each judge against your own labels.

## How many runs and items a result needs

**Outputs are not repeatable, even at temperature 0.**
- Qwen3-235B on vLLM gave 80 distinct completions to 1,000 identical temperature-0 requests. The cause is server batch size changing with load ([Thinking Machines, Sept 2025](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)).
- Five models run 10 times at temperature 0 with a fixed seed varied in accuracy by up to 15% across runs ([Atil et al., 2025](https://arxiv.org/html/2408.04667)).
- On SWE-Bench-Verified, single-run pass@1 moved 2.2–6.0 points depending on which run was picked, with standard deviation above 1.5 points at temperature 0 ([Bjarnason et al., Feb 2026](https://arxiv.org/html/2602.07150v1)). Pass@1 is the share of tasks solved on one attempt.
- On 30–40-question sets, the standard deviation across seeds was 5–15 points ([Hochlehnert et al., COLM 2025](https://arxiv.org/html/2504.07086v2)).

**Wording changes scores too.** Meaning-preserving format changes shifted accuracy by up to 76 points on LLaMA-2-13B ([Sclar et al., ICLR 2024](https://arxiv.org/abs/2310.11324)). Rephrased instructions moved one model from best to worst ([Mizrahi et al., TACL 2024](https://arxiv.org/html/2401.00595v3)).

**Statistical guidance** from Anthropic's Evan Miller ([arXiv 2411.00640](https://arxiv.org/html/2411.00640); [summary](https://www.anthropic.com/research/statistical-approach-to-model-evals)):
- **Pair the comparison.** Score both versions on the same items and test the per-item differences. If the two versions' scores correlate at 0.5, pairing cuts variance by a third.
- **Cluster standard errors** when items come in related groups, such as several questions on one document. Clustered errors were over 3x the naive ones on real evals.
- **Size with power analysis.** Under assumed parameters (paired test, 5% significance, 80% power), detecting a 3-point difference needs about 969 independent questions. Hence the suggestion of at least 1,000. This is a calculation, not a measurement.
- **Resample each item K times** and compute errors over per-item means. With 198 questions, raising K from 1 to 10 shrank the smallest detectable effect from 13.2 to 7.5 points. Returns diminish as K grows.
- **Do not lower temperature** to reduce variance unless you deploy at that temperature.

For small sets, standard formulas based on the central limit theorem (CLT) "dramatically" underestimate uncertainty below a few hundred items. Use Wilson or Bayesian intervals instead ([Bowyer et al., ICML 2025](https://arxiv.org/html/2503.01747)).

For whole-benchmark reruns on 500 tasks, Bjarnason et al. estimate:

| Improvement to detect | Full runs needed per agent |
|---|---|
| 5 points | 2–3 |
| 2 points | about 9 |
| 1 point | about 36 |

These figures assume normally distributed run scores ([Bjarnason et al.](https://arxiv.org/html/2602.07150v1)).

MLflow's documentation states the practical upshot: "with LLM judges and evaluation sets of a few hundred rows, a 3-point gain is often within run-to-run variation" ([MLflow](https://mlflow.org/docs/latest/genai/eval-monitor/comparing-evaluation-runs/)). It recommends an **A/A run**: evaluate the same version twice to see how much difference noise alone produces.

**Agents need consistency metrics.** Pass@k means at least one of k trials succeeds. Pass^k means all k succeed, which suits customer-facing agents ([Anthropic](https://www.anthropic.com/research/demystifying-evals-for-ai-agents); [τ-bench](https://arxiv.org/abs/2406.12045)). One agent scored 34.4% pass@1, 52.9% pass@5 and only 15.5% pass^5 ([Bjarnason et al.](https://arxiv.org/html/2602.07150v1)). Isolate trials. Leftover files and caches correlate failures and break the independence that repeated-trial statistics assume ([Anthropic](https://www.anthropic.com/research/demystifying-evals-for-ai-agents)).

**A working recipe:**
1. Use 20–50 failure-derived items to catch large regressions.
2. Run an A/A comparison to measure noise.
3. Compare versions with paired tests and 3–10 samples per item.
4. Use Wilson intervals below a few hundred items.
5. Trust 2–3 point gains only with roughly 1,000 items or many repeated runs.

## How Langfuse works

**Version.** The latest server release is v4.86.0, published 24 Nov 2026 ([GitHub](https://github.com/langfuse/langfuse/releases)). v4 became generally available on August 17, 2026. Cloud has been v4-only since November 16, 2026, and v3 gets security patches through January 2027 ([Langfuse](https://langfuse.com/docs/v4)).

**Architecture.**
- The web container receives traces in batches, writes them to S3 and puts a reference on a Redis queue. The worker then loads them into ClickHouse ([self-hosting docs](https://langfuse.com/self-hosting)).
- PostgreSQL holds projects, users, prompts, datasets and score configs ([v4 upgrade guide](https://langfuse.com/self-hosting/upgrade/upgrade-guides/upgrade-v3-to-v4)).
- v4 requires ClickHouse 25.12, PostgreSQL 15 and Redis 7.0 or later (same guide).
- A single-VM Docker setup needs at least 4 cores and 16 GiB of RAM, with no high availability or backups ([Docker Compose docs](https://langfuse.com/self-hosting/deployment/docker-compose)).

**Ingestion.** Langfuse accepts OpenTelemetry traces over HTTP, not gRPC. Its Python and JS SDKs wrap the OpenTelemetry client ([docs](https://langfuse.com/integrations/native/opentelemetry)).

**Data model.**
- *Observations* are single steps such as LLM calls, tool calls or retrievals.
- A *trace* groups the observations of one request.
- A *session* optionally groups traces, such as one chat thread ([data model](https://langfuse.com/docs/observability/data-model)).
- A *score* attaches to a trace, observation, session or dataset run. It can be numeric, categorical, boolean or text ([scores](https://langfuse.com/docs/evaluation/scores/data-model)).

**Prompt management.** Prompts get automatic version numbers. Labels such as `production` act as deployment pointers, so rollback means moving the label ([prompt docs](https://langfuse.com/docs/prompt-management/features/prompt-version-control)).

**Experiments.**
- Datasets hold items with an input and an optional expected output. Each run creates a trace per item ([experiments](https://langfuse.com/docs/evaluation/experiments/data-model)).
- The SDK runner executes your task and evaluator functions in your own process and can run in CI ([SDK docs](https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk)).
- LLM-as-judge evaluators run in the worker, with a default concurrency of 5 ([docs](https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge)).
- In-app code evaluators are limited to the standard library, with no network access and a 2-second limit ([docs](https://langfuse.com/docs/evaluation/evaluation-methods/code-evaluators)).

**Key limitation.** Langfuse assumes each dataset item appears once per experiment ([docs](https://langfuse.com/docs/evaluation/experiments/data-model)). One user ran 23 cases 3 times. All 69 traces were stored, but the run table showed 23 rows, so "variance… is invisible" ([#5855](https://github.com/langfuse/langfuse/issues/5855)). If you resample items, compute the statistics yourself.

**License, price and ownership.**
- Everything outside the `ee/` directories is MIT-licensed ([LICENSE](https://github.com/langfuse/langfuse/blob/main/LICENSE)).
- Project-level role-based access control, retention policies and audit logs require Enterprise, bundled with a ClickHouse commercial plan ([self-host pricing](https://langfuse.com/pricing-self-host)).
- Cloud plans: Hobby is free with 50k units/month; Core is $29/month and Pro $199/month. A unit is any trace, observation or score, including those that experiments and judges create ([pricing](https://langfuse.com/pricing)).
- ClickHouse acquired Langfuse on January 16, 2026 ([ClickHouse](https://clickhouse.com/blog/clickhouse-raises-400-million-series-d-acquires-langfuse-launches-postgres)). Langfuse says no licensing changes are planned ([Langfuse](https://langfuse.com/blog/joining-clickhouse)). That is a statement of intent, not a guarantee.

## Alternatives compared

Details below come from vendor pages in late 2026.

| Tool | License | Self-hosting | OTel ingest | Free tier | Entry paid |
|---|---|---|---|---|---|
| Langfuse | MIT core | Yes, free | Yes (HTTP) | 50k units/mo | $29/mo |
| [LangSmith](https://www.langchain.com/pricing) | Proprietary | [Enterprise add-on only](https://docs.langchain.com/langsmith/self-hosted) | [Yes](https://docs.langchain.com/langsmith/trace-with-opentelemetry) | 1 seat, 5k traces, 14-day retention | $39/seat/mo |
| [Braintrust](https://www.braintrust.dev/pricing) | [Proprietary](https://www.braintrust.dev/docs/admin/self-hosting) | Enterprise; hybrid self-hosting now called "legacy" | [Yes](https://www.braintrust.dev/docs/integrations/sdk-integrations/opentelemetry) | 1 GB, 10k scores | $249/mo |
| [Arize Phoenix](https://github.com/Arize-ai/phoenix) / [AX](https://arize.com/pricing/) | Phoenix: Elastic License 2.0 (source-available) | Phoenix yes; AX Enterprise only | Yes | AX: 25k spans | AX $50/mo |
| [W&B Weave](https://github.com/wandb/weave) | SDK Apache-2.0; server closed | Dedicated or Self-Managed W&B | [Yes](https://docs.wandb.ai/weave/guides/tracking/otel) | [1 GB/mo](https://wandb.ai/site/pricing/) | $60/mo (under 50 staff) |
| [promptfoo](https://github.com/promptfoo/promptfoo) | MIT (owned by OpenAI) | Yes | Not documented | [All eval features](https://www.promptfoo.dev/pricing/) | Custom |
| [DeepEval](https://github.com/confident-ai/deepeval) / [Confident AI](https://www.confident-ai.com/pricing) | DeepEval Apache-2.0 | Confident AI on-prem: Enterprise | Not confirmed | 5 test runs/week | $200/mo |
| [MLflow](https://mlflow.org/docs/latest/genai/tracing/opentelemetry/ingest/) | Open source | Yes | Yes (3.6.0+) | Free | n/a |

Some tools support repeated trials per item, which Langfuse lacks:
- Braintrust runs repeated "trials" and posts pull-request comments on regressions ([docs](https://docs.braintrust.dev/evaluate/compare-experiments)).
- Weave has a `trials` parameter ([docs](https://docs.wandb.ai/weave/guides/core-types/evaluations)).
- MLflow 3.18 adds paired McNemar and Wilcoxon tests and an `assert_improved` CI gate ([docs](https://mlflow.org/docs/latest/genai/eval-monitor/comparing-evaluation-runs/)).

One independent comparison says Langfuse, LangSmith, Phoenix and Braintrust all ingest OpenTelemetry GenAI conventions ([dev.to, Apr 2026](https://dev.to/gabrielanhaia/langfuse-vs-langsmith-vs-phoenix-vs-braintrust-the-honest-2026-comparison-253p)). Its claim that LangSmith and Braintrust cannot be self-hosted conflicts with their current docs.

## When to build your own

**Recommendation.** Adopt a platform for tracing, prompt versions and datasets. Build only the thin layers it lacks:
- a custom annotation viewer
- bulk export
- paired statistics with per-item resampling

Instrument with OpenTelemetry so you can switch backends later.

Choose by situation:
- **Small team, no data restrictions:** Langfuse Cloud Hobby or Core.
- **Data must stay in-house:** self-hosted Langfuse (MIT) or Phoenix. LangSmith and Braintrust allow self-hosting only on Enterprise plans.

**Why build thin, not whole.**
- Husain and Shankar call a custom annotation tool "the single most impactful investment," buildable in hours with AI coding tools ([FAQ, 2025](https://hamel.dev/blog/posts/evals-faq/should-i-build-a-custom-annotation-tool-or-use-something-off-the-shelf.html)).
- Husain finds vendor core features very similar and chooses mainly on support ([FAQ](https://hamel.dev/blog/posts/evals-faq/whats-your-favorite-eval-vendor.html)).
- He expects to fill gaps such as bulk export himself ([FAQ](https://hamel.dev/blog/posts/evals-faq/what-gaps-in-eval-tooling-should-i-be-prepared-to-fill-myself.html)).
- Notion runs Braintrust with custom code on top, in a vendor-written account ([Braintrust](https://www.braintrust.dev/customers/notion)).
- Khan Academy adopted Langfuse to avoid hosting its own tracing ([Langfuse case study](https://langfuse.com/users/khan-academy)).
- Merck self-hosts Langfuse to keep data in-house ([Langfuse case study](https://langfuse.com/users/merckgroup)).

**Why running the full stack is costly.**
- Langfuse's own ClickHouse nodes grew 15x in a year and still hit out-of-memory errors ([Langfuse, Mar 2026](https://langfuse.com/blog/2026-03-10-simplify-langfuse-for-scale)).
- Production needs at least 3 ClickHouse replicas, and the schema is "not a stable API contract" ([docs](https://langfuse.com/self-hosting/deployment/infrastructure/clickhouse)).
- One self-hoster reported about 325 GB of ClickHouse storage after 66 days ([#13013](https://github.com/orgs/langfuse/discussions/13013)).
- Another found deleted rows still occupied disk until a manual cron job removed them ([#13969](https://github.com/orgs/langfuse/discussions/13969)).
- GlassFlow, a competitor, estimates $310–430/month for a single node and $760–970/month for high availability at 10M traces/month ([GlassFlow](https://www.glassflow.ai/blog/cost-self-hosting-your-agent-observability-stack)).

**The standard is still moving.** OpenTelemetry moved the GenAI conventions to a separate repository in June 2026, where they remain in development ([v1.42.0](https://github.com/open-telemetry/semantic-conventions/releases/tag/v1.42.0)). By default they capture no prompt content ([OTel blog](https://opentelemetry.io/blog/2026/genai-observability/)).

**Build the whole system** only when all three hold:
- You already run telemetry infrastructure at scale, as GitHub does for Copilot ([GitHub](https://github.blog/ai-and-ml/generative-ai/how-we-evaluate-models-for-github-copilot/)).
- You need workflows that platforms lack.
- You can staff ClickHouse operations.

**What would change this advice:**
- Langfuse adding native repetitions would remove the main gap for evaluation statistics.
- An independent cost study, or a change in Langfuse's license or ownership terms, would shift the build-or-buy balance.

## What is uncertain

- **Test-set sizes.** No independent study measures how large product eval sets should be. The figures of 20–50, 100 and 100–200 items are heuristics.
- **Judge bias today.** The bias data comes mostly from 2023–2024 models. How far it persists in current judges is unmeasured.
- **Agent judges.** No peer-reviewed study measures judge agreement on agent trajectories or intermediate RAG steps.
- **Self-preference.** Zheng et al. could not establish it, while Panickssery et al. found it. Whether it matters for narrow pass/fail judges is unsettled.
- **Small-set statistics.** CLT intervals and Wilson or Bayesian intervals conflict for 20–50-item suites. Run-count formulas assume normal scores, which Atil et al. found do not hold.
- **Judge noise.** No source measures how much LLM-judge variance adds to overall eval variance.
- **Outcome vs step grading.** No empirical comparison exists for agents.
- **Self-hosting cost.** No independent total-cost figure exists. Available estimates come from vendors with competing products.
- **Building vs buying.** No first-hand, named account of a team moving between a platform and an in-house system was verified, and no source gives a team-size or volume threshold.
- **Vendor claims.** Langfuse's speed claims for v4 and its no-license-change commitment are vendor statements. Braintrust's docs conflict internally on self-hosting.
