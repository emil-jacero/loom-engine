# Do multi-agent LLM systems beat a single agent on the same model?

**Summary.** Only sometimes, and the gain usually costs a lot more compute. The best-known vendor result is Anthropic's research system. It beat a single Claude Opus 4 agent by 90.2% on an internal evaluation, and it used about 15× the tokens of a chat, against about 4× for a single agent. Independent studies that give both sides the same budget mostly find no advantage. A single agent with chain-of-thought and self-consistency matches or beats multi-agent debate, and it beats automatically generated agent teams, which can cost up to 10× more. Google's controlled study of 180 configurations found an average effect of −3.5%. Results ranged from +81% on parallelizable financial analysis to −70% on sequential planning. The evidence for a gain is strongest on broad tasks that split into independent parts, such as research or browsing. It is also strong when the single agent is weak or has a small budget. Sequential planning, tool-heavy work and most coding show no gain.

## How to read the evidence

Many studies compare a multi-agent system against one prompt to one model. That design mixes two effects: the structure of the system and the extra compute it spends. The newer independent work tries to separate them. It does this either by matching token budgets or by comparing against strong single-agent baselines that also spend extra compute, such as self-consistency (sampling several answers and voting). The sections below follow the split the question asks for:

- **Vendor and author reports:** results from model vendors, framework companies, or the people who proposed the method.
- **Independent evaluations:** results from researchers testing other people's methods.

A Google-led study sits between the two groups and is treated separately.

## Vendor and framework-author reports

| Source | Setup | Reported gain | Cost reported |
|---|---|---|---|
| Anthropic, research system (2025) | Opus 4 lead with Sonnet 4 subagents vs single Opus 4 | +90.2% on internal research eval | ~15× chat tokens vs ~4× for a single agent |
| Du et al., multi-agent debate (MIT/Google Brain, 2023) | 3 gpt-3.5 agents, 2 debate rounds | GSM8K 77.0→85.0; arithmetic 67.0→81.8; MMLU 63.9→71.1 | Several generations per answer instead of one |
| MetaGPT (DeepWisdom et al.) | Role-based software team on GPT-4 | HumanEval 85.9%, MBPP 87.7% pass@1 | 24.6k–31.3k tokens per SoftwareDev task |
| Cognition (2025) | Position piece | Recommends against parallel multi-agent designs | None |

**Anthropic.** Anthropic's [engineering write-up](https://www.anthropic.com/engineering/multi-agent-research-system) is the result cited most often. The system uses a Claude Opus 4 lead agent with Claude Sonnet 4 subagents. It "outperformed single-agent Claude Opus 4 by 90.2%" on an internal research evaluation. The same post states the cost:

- agents use about 4× the tokens of chat, and multi-agent systems about 15×, so the multi-agent system spends roughly 3.75× what a single agent spends ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system));
- on BrowseComp, token usage alone explained 80% of the variance in performance, and token usage, tool calls and model choice together explained 95% ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system)).

Two points matter when reading this result. The comparison is not same-model, because the multi-agent system adds Sonnet 4 subagents. And Anthropic's own data suggest much of the gain comes from spending more tokens in parallel. Anthropic limits the claim to "tasks that involve heavy parallelization", where information exceeds one context window. It says the approach fits poorly where agents must share context or depend on each other, and it names "most coding tasks" as an example ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system)).

**Multi-agent debate (the method's authors).** In [Du et al.](https://arxiv.org/html/2305.14325), three gpt-3.5-turbo agents debated for two rounds. The gains over a single agent were:

- GSM8K: 77.0% → 85.0%
- arithmetic: 67.0% → 81.8%
- MMLU: 63.9% → 71.1%
- biography factuality: 66.0 → 73.8

The baseline was one sample from one agent. It was not a single agent given the same number of samples.

**MetaGPT.** The [MetaGPT paper](https://arxiv.org/html/2308.00352v7) comes mostly from authors at DeepWisdom, whose CEO is the corresponding author. It reports 85.9% on HumanEval and 87.7% on MBPP. For comparison, it cites GPT-4's published 67% on HumanEval, while its own GPT-4 runs averaged 72.4–81.2%. Its token comparison is against another multi-agent system, not a single agent: 24.6k–31.3k tokens per task versus 19.3k for ChatDev.

**Cognition.** Cognition is a vendor that argues the other way. Its June 2025 post ["Don't Build Multi-Agents"](https://cognition.com/blog/dont-build-multi-agents) says parallel subagents are "fragile" because they lack shared context and make conflicting implicit decisions. It recommends single-threaded agents with context compression. The post gives no benchmark numbers.

## The Google-led controlled study

[Kim et al. (2025), "Towards a Science of Scaling Agent Systems"](https://arxiv.org/html/2512.08296v2) is led by Google Research, with MIT co-authors. It tests models from OpenAI, Google and Anthropic, so it does not promote one vendor's model. It covers 180 configurations: a single agent against four multi-agent designs (independent, decentralized, centralized and hybrid), on four benchmarks.

| Benchmark | Best multi-agent result vs single agent | Worst |
|---|---|---|
| Finance-Agent | +80.8% (centralized) | +73.1% (hybrid) |
| BrowseComp-Plus | +9.2% (decentralized) | about −35% (independent) |
| Workbench (tool use) | +5.7% (decentralized) | −1.2% |
| PlanCraft (sequential planning) | −39.1% (hybrid) | −70.1% (independent) |

Averaged over all configurations, multi-agent systems changed performance by **−3.5%**, with a 95% confidence interval of −18.6% to +25.7% and a standard deviation of 45 points ([Kim et al.](https://arxiv.org/html/2512.08296v2)).

The cost is high ([Kim et al.](https://arxiv.org/html/2512.08296v2)):

- **Token overhead:** 58% (independent), 263% (decentralized), 285% (centralized) and 515% (hybrid).
- **Turns:** a single agent averaged 7.2 turns, against 27.7 for centralized and 44.3 for hybrid.
- **Success per unit of overhead:** falls from 0.466 for a single agent to 0.074 for hybrid.

Other findings from the same study ([Kim et al.](https://arxiv.org/html/2512.08296v2)):

- Once a single agent reaches about **45% accuracy**, adding coordination gives diminishing or negative returns.
- Tool-heavy tasks pay an extra coordination penalty.
- Errors spread 17.2× in independent designs and 4.4× when an orchestrator checks the work. That term was not significant after controlling for the other metrics.
- A model built on coordination metrics picked the best architecture for 87% of held-out configurations.

## Independent studies

| Study | Comparison | Finding | Cost |
|---|---|---|---|
| Tran & Kiela (2026) | Single agent vs 5 multi-agent designs, equal thinking-token budget | Single agent matches or beats multi-agent on multi-hop reasoning | Budget matched |
| Jwalapuram et al. (2026) | Auto-generated multi-agent systems vs CoT with self-consistency | Multi-agent "consistently underperform" | Up to 10× more |
| Zhang et al. (2025) | 5 debate methods, 9 benchmarks, 4 models | Debate rarely beats CoT; win rate no higher than 20% | "Significantly more" compute |
| Choi et al. (NeurIPS 2025) | Debate split into voting and discussion | Majority voting explains most of the gain | — |
| Smit et al. (2023/24) | Debate vs self-consistency and ensembling | Debate does not reliably win; very sensitive to tuning | — |
| Wang et al. (2024) | Discussion vs a single agent with strong prompts | Single agent nearly equal; discussion wins only without examples in the prompt | — |
| Cemri et al. (2025) | Traces from 7 frameworks | 41–86.7% failure rates | — |

**Equal budgets.** [Tran & Kiela](https://arxiv.org/abs/2604.02460) (April 2026 preprint) gave single and multi-agent setups the same thinking-token budget. They tested Qwen3, DeepSeek-R1-Distill-Llama and Gemini 2.5. The single agent matched or beat multi-agent systems on multi-hop reasoning. Multi-agent became competitive only when the single agent's use of its context was degraded, or when more compute was spent. They also found artifacts that can inflate apparent multi-agent gains. One is in API budget control: Gemini 2.5 under-spends its stated thinking budget in single-agent mode. Another is in standard benchmarks.

**Automatically designed teams.** ["The Illusion of Multi-Agent Advantage"](https://arxiv.org/abs/2606.13003) (Jwalapuram et al., June 2026; listed as a [NeurIPS 2026 poster](https://neurips.cc/virtual/2026/poster/139826)) compared automatically generated multi-agent systems against a single agent using CoT with self-consistency. The generated systems "consistently underperform" that baseline while costing up to 10× more. The authors trace this to "architectural bloat". Expert-designed systems did better on a synthetic task built to reward splitting the work, separating context and running parts in parallel.

**Debate.** The debate gains above do not hold up against fair baselines:

- [Zhang et al.](https://arxiv.org/html/2502.08788v3) tested 5 debate methods on 9 benchmarks with 4 models. Debate often failed to beat CoT and self-consistency "even when consuming significantly more inference-time computation". Against CoT, no debate method won more than 20% of the 36 model-benchmark scenarios.
- [Choi et al.](https://arxiv.org/abs/2508.17536v1) (NeurIPS 2025) split debate into its two parts, voting and discussion. Across seven NLP benchmarks, majority voting explained most of the gain.
- [Smit et al.](https://arxiv.org/abs/2311.17371) found debate does not reliably beat self-consistency or ensembling. It can win only after tuning, such as adjusting how readily the agents agree.
- [Wang et al.](https://arxiv.org/abs/2402.18272) found a single LLM with strong prompts nearly equals the best discussion framework. Discussion won only when the prompt had no worked examples.

So most of the "multi-agent" gain in reasoning comes from sampling several answers. It does not come from agents talking to each other. That fits [Li et al.](https://arxiv.org/abs/2402.05120) (TMLR), who report that plain sampling-and-voting improves as more agents are added.

**Failure analysis.** [Cemri et al.](https://arxiv.org/html/2503.13657) (UC Berkeley) start from the observation that multi-agent systems often show "minimal" gains on popular benchmarks. They annotated more than 1,600 traces from seven frameworks, including MetaGPT, ChatDev, Magentic-One and AG2, and found failure rates of 41–86.7%. They grouped 14 failure modes into three categories:

- system design (about 44% of failures);
- misalignment between agents (about 32%);
- weak verification (about 24%).

Targeted fixes to ChatDev raised task success by 9.4 and 15.6 points, but completion rates stayed low.

**Benchmarking practice.** [Kapoor et al.](https://arxiv.org/abs/2407.01502) (Princeton) argue that agent benchmarks that score only accuracy have produced agents that are "needlessly complex and costly". They also argue this has led to wrong conclusions about where accuracy gains come from, and they call for reporting cost and accuracy together.

## What the gain costs

| Source | Multi-agent cost relative to the single-agent comparison |
|---|---|
| Anthropic | ~3.75× tokens (15× chat vs 4× chat) |
| Kim et al. | +58% to +515% tokens; 1.6–6.2× turns |
| Jwalapuram et al. | Up to 10× vs CoT with self-consistency |
| Zhang et al. | "Significantly more" compute, with no gain over CoT |

The pattern is consistent. Wherever a gain appears, it comes with roughly 1.5× to 10× more tokens. When budgets are matched, the gain mostly disappears ([Tran & Kiela](https://arxiv.org/abs/2604.02460); [Anthropic's own variance analysis](https://www.anthropic.com/engineering/multi-agent-research-system)).

## Where the published evidence shows a gain

The published evidence supports a gain in these cases:

- **Broad research and browsing that splits into independent parts**, including work whose information exceeds one context window: the Anthropic +90.2% result and the Kim et al. Finance-Agent results of +73% to +81% ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system); [Kim et al.](https://arxiv.org/html/2512.08296v2)). On BrowseComp-Plus the gain was small (+9.2%) and depended on the design ([Kim et al.](https://arxiv.org/html/2512.08296v2)).
- **Weak base performance or small budgets:** below about 45% single-agent accuracy ([Kim et al.](https://arxiv.org/html/2512.08296v2)), at the smallest token budgets, or when the single agent uses its context poorly ([Tran & Kiela](https://arxiv.org/abs/2604.02460)).
- **Reasoning answered by voting:** gains over a single sample are real, but sampling-and-voting with one agent captures most of them ([Choi et al.](https://arxiv.org/abs/2508.17536v1); [Li et al.](https://arxiv.org/abs/2402.05120)).

It shows no gain, or a loss, in these cases:

- **Sequential planning:** −39% to −70% on PlanCraft ([Kim et al.](https://arxiv.org/html/2512.08296v2)).
- **Tool-heavy workplace tasks:** about −1% to +6% on Workbench ([Kim et al.](https://arxiv.org/html/2512.08296v2)).
- **Multi-hop reasoning at equal budget** ([Tran & Kiela](https://arxiv.org/abs/2604.02460)).
- **Coding with tightly coupled subtasks**, according to vendors' own guidance ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system); [Cognition](https://cognition.com/blog/dont-build-multi-agents)).

## What is uncertain

- **No independent replication of the largest gain.** Anthropic's +90.2% comes from an internal evaluation that has not been published. It also mixes models (Opus 4 lead with Sonnet 4 subagents), so it is not a strict same-model comparison.
- **Few benchmarks.** The broadest controlled study, Kim et al., covers four benchmarks. Its 45% threshold and other effects are estimates from a fitted model, and the confidence interval on the average effect spans −18.6% to +25.7%.
- **Equal-budget work is still thin.** The 2026 equal-budget studies focus on multi-hop reasoning and synthetic tasks. Tran & Kiela was a preprint at the time of its listing.
- **No settled cost measure.** Token counts, turns, calls and dollars are used interchangeably across studies, and budget controls in vendor APIs can be unreliable ([Tran & Kiela](https://arxiv.org/abs/2604.02460)).
- **Coding evidence is mostly opinion.** Vendors say multi-agent designs fit coding poorly, but no controlled same-model, equal-budget study of coding was found among these sources.
- **Unclear future.** Kim et al. found gains shrink as single agents get stronger, but it is not settled whether better orchestration or training of agent teams will change that.
