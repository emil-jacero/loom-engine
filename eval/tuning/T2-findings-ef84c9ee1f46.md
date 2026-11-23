# T2: what `research` found

Run `r-397f9d`, module digest `ef84c9ee1f46`, 2026-11-22. The digest covers `modules/research`, not `modules/tools`.

- **Outcome:** `done`, in 263 seconds.
- **Output:** 82 findings, 31 gaps, 0 dropped findings, from 4 angles.
- **Tool calls:** 29 searches and 86 fetches. 87 sources are stored.
- **Tokens, `claude-opus-5-5`:** 61,117 output, 3,764,371 cache read, 576,151 cache write, 128 other input.
- **Tokens, `claude-haiku-5-5`:** 29 calls, 36,836 output.
- **Cost at list prices:** $4.86 for the researchers, $0.02 for the summaries, $0.14 for Brave.

## Angle 1

What do vendors and framework authors report about multi-agent LLM systems versus a single agent? Cover the Anthropic multi-agent Research system engineering post, OpenAI (Swarm, Agents SDK guidance), Microsoft AutoGen and Magentic-One, Google (ADK, AI co-scientist), MetaGPT, ChatDev, CAMEL, CrewAI and LangChain/LangGraph, and Cognition's 'Don't Build Multi-Agents' post. For each claim, record: the benchmark or internal eval used; the headline improvement number; whether the single-agent baseline used the same underlying model; any token, cost or latency multiplier stated (for example tokens per task relative to a chat or single agent); and the publication date. Include any newer vendor or framework posts from 2025–2026. Mark clearly that these are self-reported, and note whether the code or eval data was released.

- Vendor self-report from Anthropic's engineering post of 13 June 2025: on Anthropic's internal research eval, a multi-agent system with a Claude Opus 4 lead and Claude Sonnet 4 subagents beat single-agent Claude Opus 4 by 90.2%. The baseline was not the same model setup, because the subagents ran Sonnet 4. The eval set was not released.
  - <https://www.anthropic.com/engineering/multi-agent-research-system>
  - "We found that a multi-agent system with Claude Opus 4 as the lead agent and Claude Sonnet 4 subagents outperformed single-agent Claude Opus 4 by 90.2% on our internal research eval."
- Anthropic's June 2025 post (self-reported) gives the token cost: agents use about 4× the tokens of a chat, and multi-agent systems about 15×. The post also says token usage alone explained 80% of the performance variance on BrowseComp.
  - <https://www.anthropic.com/engineering/multi-agent-research-system>
  - "In our data, agents typically use about 4× more tokens than chat interactions, and multi-agent systems use about 15× more tokens than chats."
- Anthropic (June 2025, self-reported) says the gain comes mostly from spending more tokens. It names token usage, tool-call count and model choice as explaining 95% of the variance on BrowseComp, and states that coding is a poorer fit than research for multi-agent systems.
  - <https://www.anthropic.com/engineering/multi-agent-research-system>
  - "We found that token usage by itself explains 80% of the variance, with the number of tool calls and the model choice as the two other explanatory factors."
- Anthropic's article of 23 January 2026, 'When to use multi-agent systems', is self-reported. It says multi-agent setups typically use 3–10x more tokens than a single agent for the same task. It also says teams often find that a better-prompted single agent matches them, and that multi-agent systems often take longer overall. It lists the cases where multi-agent wins: context pollution, parallelizable tasks, and specialization.
  - <https://claude.com/blog/building-multi-agent-systems-when-and-how-to-use-them>
  - "In our testing, multi-agent implementations typically use 3-10x more tokens than single-agent approaches for equivalent tasks. This overhead stems from duplicating context across agents, coordination messages between agents, and summarizing results for handoffs."
- Anthropic's 'advisor strategy' post of 9 April 2026 is self-reported. Sonnet 4.6 with an Opus 4.6 advisor gained 2.7 points on SWE-bench Multilingual over Sonnet alone and cost 11.9% less per task. On BrowseComp, Haiku 4.5 with an Opus advisor scored 41.2% against 19.7% alone. This is a mixed-model comparison, not the same model throughout.
  - <https://claude.com/blog/the-advisor-strategy>
  - "On BrowseComp, Haiku with an Opus advisor scored 41.2%, more than double its solo score of 19.7%. Haiku with an Opus advisor trails Sonnet solo by 29% in score but costs 85% less per task."
- Cognition (Walden Yan, 'Don't Build Multi-Agents', 12 June 2025) argues against multi-agent architectures and names OpenAI Swarm and Microsoft AutoGen as pushing the wrong approach. The post is a practitioner opinion: it gives no benchmark numbers and recommends a single-threaded linear agent.
  - <https://cognition.ai/blog/dont-build-multi-agents>
  - "it is evident that in 2025, running multiple agents in collaboration only results in fragile systems. The decision-making ends up being too dispersed and context isn’t able to be shared thoroughly enough between the agents."
- Cognition's follow-up of 22 April 2026, 'Multi-Agents: What's Actually Working', is self-reported. It says Devin Review catches an average of 2 bugs per PR, about 58% of them severe, even on PRs that Devin wrote. It concludes that multi-agent setups work when writes stay single-threaded. No single-agent baseline or token figures are given.
  - <https://cognition.com/blog/multi-agents-working>
  - "multi-agent systems work best today when writes stay single-threaded and the additional agents contribute intelligence rather than actions."
- LangChain's framework-author benchmark of 10 June 2025 ran single agent, swarm and supervisor setups, all on gpt-4o, over the first 100 retail tasks of a modified τ-bench with added distractor domains. The single agent did slightly better with one distractor domain and fell off sharply with two or more. The supervisor needed fixes, worth 'nearly 50%', before it performed well. The code and data were released.
  - <https://blog.langchain.com/benchmarking-multi-agent-architectures/>
  - "We see that the single agent baseline falls off sharply when there are two or more distractor domains. When there is only a single distractor domain the single agent performs slightly better."
- In LangChain's June 2025 benchmark (self-reported), the single agent's token use kept rising as distractor domains were added, while supervisor and swarm stayed flat. The supervisor used more tokens than the swarm because it relays, or 'translates', between subagents and the user.
  - <https://blog.langchain.com/benchmarking-multi-agent-architectures/>
  - "We see that the single agent uses consistently more tokens as the number of distractor domains grows, while supervisor and swarm remain flat."
- OpenAI's 'A practical guide to building agents' (the web page is dated 15 January 2026) is vendor guidance with no benchmark numbers. It recommends getting the most out of a single agent before splitting work across several. The Swarm repo, an educational framework with no benchmark, has been replaced by the Agents SDK.
  - <https://openai.com/business/guides-and-resources/a-practical-guide-to-building-ai-agents/>
  - "Our general recommendation is to maximize a single agent’s capabilities first. More agents can provide intuitive separation of concepts, but can introduce additional complexity and overhead, so often a single agent with tools is sufficient."
- Microsoft's Magentic-One technical report (November 2024, self-reported) compared the system with leaderboard SOTA and with GPT-4 alone taken from the literature. There was no same-model single-agent baseline. It scored 38.0% on the GAIA test set with GPT-4o plus o1, and 32.3% with GPT-4o only. The report admits that multi- versus single-agent gains are unquantified, and its ablation shows a 31% drop without the Orchestrator ledgers.
  - <https://arxiv.org/html/2411.04468>
  - "Understanding and quantifying the empirical advantages of multi- vs. single-agent setups constitutes a key question for future research."
- The Magentic-One report (Microsoft, 2024) did not formally measure cost. It says the system needs dozens of LLM calls per task, costing perhaps several US dollars and tens of minutes. The code and the AutoGenBench evaluation tool were open-sourced.
  - <https://arxiv.org/html/2411.04468>
  - "Magentic-One requires dozens of iterations and LLM calls to solve most problems. The latency and cost of those calls can be prohibitive, incurring perhaps several US dollars, and tens of minutes per task."
- Google Research and collaborators published 'Towards a Science of Scaling Agent Systems' (arXiv 2512.08296, v3 of 8 April 2026), a controlled study that holds tools, prompts and compute fixed. Relative to a single agent, multi-agent results ranged from +80.8% on Finance-Agent to −70.0% on PlanCraft planning. The authors are vendor-affiliated, but the study is not a product claim.
  - <https://arxiv.org/abs/2512.08296>
  - "Relative performance change compared to single-agent baseline ranges from +80.8% on decomposable financial reasoning to -70.0% on sequential planning, demonstrating that architecture-task alignment determines collaborative success."
- Google's blog on that study (28 January 2026) reports two more results. Every multi-agent variant degraded sequential planning by 39–70%. Independent multi-agent systems amplified errors 17.2x, against 4.4x for centralized ones.
  - <https://research.google/blog/towards-a-science-of-scaling-agent-systems-when-and-why-agent-systems-work/>
  - "Conversely, on tasks requiring strict sequential reasoning (like planning in PlanCraft), every multi-agent variant we tested degraded performance by 39-70%."
- Google's AI co-scientist blog (19 February 2025, self-reported) says the multi-agent Gemini 2.0 system beat other models on 15 expert-curated goals. That comparison rests on the system's own Elo auto-rating. Human expert review covered only 11 goals. No token or cost multiplier is stated, and access is through a Trusted Tester program.
  - <https://research.google/blog/accelerating-scientific-breakthroughs-with-an-ai-co-scientist/>
  - "The Elo is an auto-evaluation and is not based on an independent ground truth."
- Google Research's /teamwork post of 13 November 2026 (self-reported) describes a loop of 30 specialized agents with a spectral simulator for NMR structure solving. It reached 95% top-1 accuracy, which Google says nearly doubles single-agent performance. The post gives no token cost or baseline details.
  - <https://research.google/blog/advancing-science-engineering-with-antigravitys-teamwork-feature/>
  - "By organizing 30 specialized agents into a self-correcting loop with /teamwork and a physics-informed spectral simulator, we achieved 95% top-1 exact match and 100% top-3 accuracy on complex benchmark molecules, nearly doubling single-agent performance."
- The ChatDev paper (framework authors, all runs on ChatGPT-3.5 with shared settings) reports a Quality score of 0.3953, against 0.1419 for the single-agent GPT-Engineer and 0.1523 for MetaGPT. ChatDev used about 22,949 tokens and 148 s per task, against GPT-Engineer's 7,183 tokens and 15.6 s, roughly 3.2x the tokens and 9.5x the time. The evaluation uses the authors' own SRDD dataset and metrics.
  - <https://arxiv.org/html/2307.07924>
  - "the multi-agent paradigm, despite being slower and consuming more tokens than the single-agent method, yields a greater number of code files and a larger codebase"
- The MetaGPT paper (framework authors) reports 85.9% on HumanEval and 87.7% on MBPP pass@1 with GPT-4. In its role ablation on the authors' own SoftwareDev set, cost per task rose from $0.915 with an Engineer alone (executability 1.0) to $1.385 with four agents (executability 4.0).
  - <https://arxiv.org/html/2308.00352>
  - "While more roles slightly increase the expenses, the overall performance improves noticeably, demonstrating the effectiveness of the various roles."
- In the CAMEL paper (NeurIPS 2023, framework authors), the two-agent gpt-3.5-turbo role-play won 76.3% of human-judged comparisons against a single-shot gpt-3.5-turbo answer on 100 AI Society tasks, and 76.0% under GPT-4 judging on Code. The CAMEL output was first summarized by GPT-4, so the baseline was a single shot, not a single agent. No token cost is given.
  - <https://arxiv.org/html/2303.17760v2>
  - "Then, we employ the GPT4 model to summarize the content of the CAMEL conversation-based solution, presenting a consolidated final solution. Particularly, a GPT4 is used since it possesses a larger token limit which is suitable for summarization."

**Gaps**

- CrewAI: no primary CrewAI blog or doc with a crew-versus-single-agent benchmark was found. Search results gave only third-party pages repeating unsourced claims (e.g. '90.2%', '67% token efficiency'). Treat any CrewAI number as unverified.
- Google ADK: the multi-agent docs page redirected (adk.dev/workflows) and was not read. No ADK benchmark or token-cost claim was found.
- Microsoft AutoGen: the original AutoGen paper (2023) was not fetched. Only Magentic-One numbers are covered, and none of them come from a same-model single-agent ablation.
- OpenAI: neither the Swarm README nor the Agents SDK docs give any benchmark or token multiplier. The fetched guide page carries a date of 15 January 2026. The original PDF release date (believed to be 2025) could not be confirmed because the PDF could not be read.
- Anthropic's internal research eval, its prompts and its data are not released (the post says it started with about 20 queries). The 90.2% figure cannot be reproduced independently, and its token multiplier is stated relative to chat, not to a single agent.
- Token multipliers conflict across vendor sources: Anthropic gives 15x vs chat in June 2025 and 3–10x vs single agent in January 2026. LangChain found multi-agent used fewer tokens than a single agent as distractor domains grew. ChatDev used about 3.2x the tokens of GPT-Engineer, and MetaGPT about 1.6x those of ChatDev. These measure different baselines and cannot be reconciled directly.
- No token or cost figures were found for the Google AI co-scientist or the /teamwork NMR result. The /teamwork single-agent baseline is described only as 'nearly doubling'.
- The ChatDev and MetaGPT papers contradict each other on which system is better: MetaGPT reports beating ChatDev on its SoftwareDev set, and ChatDev reports beating MetaGPT on its SRDD set. Each authoring team favors its own system.

## Angle 2

What do independent, peer-reviewed or preprint studies find when they compare multi-agent debate, discussion or voting with a single agent on the same model for reasoning, math, factual QA and knowledge tasks (for example GSM8K, MATH, MMLU, TruthfulQA, StrategyQA)? Look especially for studies that match compute or token budgets against single-agent baselines such as chain-of-thought, self-consistency or best-of-n sampling. Examples include 'Rethinking the Bounds of LLM Reasoning: Are Multi-Agent Discussions the Key?' (Wang et al. 2024), 'Should we be going MAD? A Look at Multi-Agent Debate Strategies', 'More Agents Is All You Need', and any 2025–2026 replications or evaluations of multi-agent debate. For each study, record: the models; the tasks; accuracy for multi-agent and for single-agent; the token or call counts for each; whether the gain survives at equal compute; and the authors and their affiliation.

- Framework-author claim (Du, Li, Torralba, Tenenbaum, Mordatch; arXiv 2305.14325, May 2023): these authors proposed multi-agent debate. They say it significantly improves math and strategic reasoning and factual validity over single-model responses. This is a claim by the method's own authors, not an independent evaluation.
  - <https://arxiv.org/abs/2305.14325>
  - "Our findings indicate that this approach significantly enhances mathematical and strategic reasoning across a number of tasks. We also demonstrate that our approach improves the factual validity of generated content, reducing fallacious answers and hallucinations that contemporary models are prone to."
- Independent preprint (Zhang, Cui, Chen, X. Wang, Q. Zhang, Z. Wang, Wu, Hu; Penn State, Shanghai AI Lab, Northwestern Polytechnical, Nanjing, SMU; arXiv 2502.08788 v3, June 2025). It tested 5 MAD methods on 9 benchmarks with 4 base models. MAD often failed to beat Chain-of-Thought or Self-Consistency even though it used much more inference compute.
  - <https://arxiv.org/abs/2502.08788>
  - "This paper presents a systematic evaluation of 5 representative MAD methods across 9 benchmarks using 4 foundational models. Surprisingly, our findings reveal that MAD often fail to outperform simple single-agent baselines such as Chain-of-Thought and Self-Consistency, even when consuming significantly more inference-time computation."
- Same Zhang et al. 2025 study: mixing different base models (model heterogeneity) was the one thing the authors found to consistently improve MAD. So the gain they report comes from using different models, not from several copies of the same model.
  - <https://arxiv.org/abs/2502.08788>
  - "To advance MAD research, we further explore the role of model heterogeneity and find it as a universal antidote to consistently improve current MAD frameworks."
- Independent study by Wang, Wang, Su, Tong, Song (Zhejiang Univ., HKUST, UIUC; arXiv 2402.18272, Feb 2024). Models were ChatGPT-3.5 (gpt-35-turbo-0613), Gemini Pro and Bard, on ECQA, GSM8K (100-item subsets) and FOLIO-wiki. A single agent with strong prompts nearly matched the best discussion framework. Discussion beat a single agent only when the prompt had no demonstration.
  - <https://arxiv.org/abs/2402.18272>
  - "our results show that a single-agent LLM with strong prompts can achieve almost the same performance as the best existing discussion approach on a wide range of reasoning tasks and backbone LLMs. We observe that the multi-agent discussion performs better than a single agent only when there is no demonstration in the prompt."
- Wang et al. 2024, Table 2 (ChatGPT-3.5), single-agent row: ECQA 63/67, GSM8K 69/83, FOLIO-wiki 70.22/76.09, average 67.41/75.63 (without/with demo). In the same table, the with-demo averages for multi-agent methods were lower: Debate (3 agents) 73.88, CMD (6 agents) 74.46, MAD (3 agents) 70.04. Without demos, Debate (3 agents) averaged 71.67 against 67.41 for the single agent. No token counts are reported.
  - <https://arxiv.org/html/2402.18272v1>
  - "Single Agent | 63.00 | 67.00 | 69.00 | 83.00 | 70.22 | 76.09 | 67.41 | 75.63"
- Independent study (Smit, Grinsztajn, Duckworth, Barrett, Pretorius; InstaDeep London; ICML 2024; arXiv 2311.17371 v3). With GPT-3.5-turbo on MedQA, PubMedQA, MMLU-clinical, CosmosQA, CIAR, GPQA and Chess, MAD did not reliably beat self-consistency or ensembling. Some MAD systems (e.g., Multi-Persona) did better after hyperparameter tuning.
  - <https://arxiv.org/abs/2311.17371>
  - "we find that multi-agent debating systems, in their current form, do not reliably outperform other proposed prompting strategies, such as self-consistency and ensembling using multiple reasoning paths. However, when performing hyperparameter tuning, several MAD systems, such as Multi-Persona, perform better."
- Smit et al. 2024 on cost (GPT-3.5): accuracy was plotted against dollar cost and number of API calls per question. Some MAD strategies did not beat the cheaper non-debate Medprompt even with optimized prompts. Best MedQA scores: Medprompt 0.65, Society of Mind (debate) 0.64, Self-Consistency 0.60, single agent 0.60.
  - <https://arxiv.org/html/2311.17371v3>
  - "Notably, some MAD strategies do not consistently outperform more cost-effective non-debating approaches like Medprompt, even with optimized prompting. This suggests that, beyond a certain threshold, additional computing does not guarantee better results"
- Independent peer-reviewed study (Choi, Zhu, Li; University of Wisconsin-Madison; NeurIPS 2025 Spotlight; arXiv 2508.17536). Models were Qwen2.5-7B-Instruct and Llama3.1-8B-Instruct, with 5 agents. Tasks were Arithmetics, GSM8K, MMLU (Pro. Med., Formal Logic), HellaSwag, CommonsenseQA and HH-RLHF. MAD beat a single agent but not plain majority voting over the same number of agents.
  - <https://arxiv.org/html/2508.17536v2>
  - "Interestingly, while MAD consistently outperforms the single-agent baseline, it does not reliably surpass the much simpler majority voting strategy. Notably, in most cases, majority voting performs on par with MAD."
- Choi et al. 2025, Table 1 (Qwen2.5-7B-Instruct, averages): single agent 0.7205, Decentralized MAD with 2 rounds 0.7377, Sparse MAD with 2 rounds 0.7330, Centralized MAD with 2 rounds 0.6551. Majority voting over 5 agents with no debate scored 0.7691, including 0.99 on Arithmetics and 0.94 on GSM8K. More debate rounds (T=5) did not help: Decentralized MAD fell to 0.7050.
  - <https://arxiv.org/html/2508.17536v2>
  - "Majority Voting | 0.9900 | 0.9400 | 0.7941 | 0.5397 | 0.8033 | 0.8300 | 0.4867 | 0.7691"
- Independent preprint by Yang, Yi, Ko, Lee, Jin, Yun (KAIST AI, MPI for Intelligent Systems, Univ. of Toronto, Vector Institute; arXiv 2505.22960, June 2025). Each method had the same maximum of 16 generations per problem, on Qwen2.5 1.5B–32B, GPT-4o-mini and GPT-4o. Self-consistency with 16 samples was best on MATH500 at every model scale. Examples: Qwen2.5-32B scored SC 84.0 vs best MAD 83.6; GPT-4o scored SC 79.8 vs MAD 79.2.
  - <https://arxiv.org/html/2505.22960v2>
  - "Across all scales, SC outperforms the others on the MATH500 dataset, demonstrating that it is the most effective test-time scaling method for easier question sets."
- Yang et al. 2025: MAD gained most on the hardest problems (AIME 2024/2025) and with smaller models. For Qwen2.5-3B, AIME accuracy was SC 8.9 vs MAD (4 agents × 4 rounds) 11.1. For larger models, MAD was roughly equal to 16-sample self-consistency.
  - <https://arxiv.org/html/2505.22960v2>
  - "smaller models (e.g., from 1.5B to 7B) gain significantly more from MAD, likely due to their limited reasoning ability. For example, MAD doubles the AIME accuracy for Qwen2.5-3B. In contrast, for larger models like Qwen2.5-32B, MAD yields less significant performance gains, often performing similarly to SC with 16 samples."
- Yang et al. 2025, safety tasks (Anthropic Harmful Prompts, MultiJail): with identical models, collaborative refinement in MAD raised attack success rate compared with zero-shot prompting, though less than self-refinement did.
  - <https://arxiv.org/html/2505.22960v2>
  - "For safety tasks, sequential scaling through collaborative refinement leads to a higher attack success rate for MAD compared to zero-shot prompting (Takeaway 5.1 and 5.2), although it is less vulnerable than self-refinement."
- Independent preprint by Tran and Kiela (Stanford; arXiv 2604.02460 v2, April 2026). Thinking-token budgets were matched on multi-hop QA (FRAMES, MuSiQue 4-hop) with Qwen3, DeepSeek-R1-Distill-Llama and Gemini 2.5. Single agents matched or beat five multi-agent architectures, including debate. The authors also found that budget control through the Gemini 2.5 API can inflate apparent MAS gains.
  - <https://arxiv.org/abs/2604.02460>
  - "We find that SAS consistently match or outperform MAS on multi-hop reasoning tasks when reasoning tokens are held constant. Beyond aggregate performance, we conduct a detailed diagnostic analysis of system behavior and evaluation methodology. We identify significant artifacts in API-based budget control (particularly in Gemini 2.5)"
- Re-analysis of Tran & Kiela in a Nov 2026 evidence synthesis (arXiv 2611.17610). The MAS advantage appears only at a 100-token budget, where both systems' reasoning was cut short. From 500 thinking tokens upward, multi-agent minus single-agent accuracy is negative.
  - <https://arxiv.org/html/2611.17610>
  - "The pattern depends on budget: at 100 thinking tokens MAS averages +0.077+0.077, where the source authors document truncated reasoning outputs for both systems; from 500 tokens upward the mean difference is negative"
- Independent evidence synthesis by a single author, Sajjadi Mohammadabadi (Univ. of Nevada, Reno; arXiv 2611.17610 v1, 13 Nov 2026; preprint, not a systematic search). It pooled 9 studies and 516 multi-agent configurations. Against baselines matched on sample count or budget, multi-agent systems averaged −0.042 accuracy and were at or below baseline in 74% of contrasts.
  - <https://arxiv.org/html/2611.17610>
  - "When evaluated against baselines matched on sample count (Category B) or resource budget (Category C), multi-agent systems average −0.042-0.042 in accuracy, and multilevel random effects modeling on the log odds scale remains negative across sensitivity checks. Multi-agent accuracy equals or falls below the baseline in 74% of these comparable contrasts"
- The same 2026 synthesis on token and dollar cost: dollar cost ratios were reported only by Jwalapuram et al. There, multi-agent systems cost a median 8.1× (mean 27.1×, up to 225×) more than greedy chain-of-thought, and 1.6× more than 5-sample CoT-SC. Their mean accuracy difference was −0.007 against CoT and −0.041 against CoT-SC.
  - <https://arxiv.org/html/2611.17610>
  - "multi-agent systems incur median dollar costs 8.1×8.1\times higher than greedy chain-of-thought (mean 27.1×27.1\times, ranging up to 225×225\times). Against greedy CoT, the unweighted accuracy difference averages Δ¯=−0.007\bar{\Delta}=-0.007"
- Contrary evidence, independent (Wunderlich, Kaesberg, Wahle, Ruas, Gipp; arXiv 2605.01566, May 2026; accepted at ACL 2026 SRW). On MMLU-Pro and BBH at equal compute, debate beat self-consistency by 1.3 points and mixture-of-agents by 2.7 points. Inference scaling added up to +7.1 points over CoT at 20× the CoT compute.
  - <https://arxiv.org/abs/2605.01566>
  - "Notably, inference scaling improves accuracy by up to +7.1% points over chain-of-thought at the highest evaluated budgets (20x the CoT compute budget) on MMLU-Pro. With an equal computing budget, debate and mixture-of-agents outperform self-consistency by 1.3% and 2.7% points, respectively. While self-consistency saturates earlier, multi-agent gains persist, particularly on more complicated tasks."
- The 2026 synthesis gives the model and numbers behind the Wunderlich result: Llama-3.1-70B on MMLU-Pro (N=1,000), CoT 64.3%, 10-sample SC 68.7%, debate 70.0%, MoA 71.4%. It calls this the only positive exception at comparable compute among the studies it pooled.
  - <https://arxiv.org/html/2611.17610>
  - "Among extracted studies in our corpus, Wunderlich et al. is the sole positive exception, at comparable compute read off Pareto fronts."
- Framework/proponent study by Li, Zhang, Yu, Fu, Ye (Tencent; 'More Agents Is All You Need', TMLR, arXiv 2402.05120 v2, Oct 2024). Plain sampling plus majority voting with 40 agents raised Llama2-13B on GSM8K from 0.35 to 0.59. Debate was capped at 10 agents because of its communication overhead.
  - <https://arxiv.org/html/2402.05120v2>
  - "However, when integrating our method with the Debate Du et al. (2023), the ensemble size is limited to 1010 due to the significant computational overhead introduced by the communication architecture."
- More Agents Is All You Need, Table 3 (Llama2-13B): standalone Debate scored 0.38 on GSM8K, 0.05 on MATH, 0.18 on Chess, 0.37 on MMLU and 0 on HumanEval. These are no better than CoT (GSM8K 0.39, MMLU 0.42). The voting-only method alone scored 0.59 on GSM8K.
  - <https://arxiv.org/html/2402.05120v2>
  - "Debate Du et al. (2023) 0.38 0.48 (+0.10) 0.05 0.07 (+0.02) 0.18 0.19 (+0.01) 0.37 0.39 (+0.02) 0 0"
- The 2026 synthesis's conclusion on which tasks can gain: communication among same-model agents that share the same evidence adds no information. Positive returns need partitioned evidence, external verification, or error diversity across models.
  - <https://arxiv.org/html/2611.17610>
  - "Because communication adds no information when agents share identical evidence, positive returns require partitioned evidence, external verification, or error diversity across models."

**Gaps**

- Per-benchmark accuracy and token counts for Zhang et al. 2025 ('Stop Overvaluing MAD') could not be read: the arXiv HTML of v1 and v3 returned only the abstract and references. The 2611.17610 synthesis says Zhang et al.'s tables do not report matched tokens or cost, and gives its mean as −0.058 vs CoT and −0.073 vs SC.
- Few studies report actual token counts. Yang et al. match generations (16), Choi et al. match agent count (N=5, debate adds T rounds), Tran & Kiela match thinking tokens only, and Smit et al. plot dollar cost and API calls only in figures. Dollar-cost ratios exist only for Jwalapuram et al., via the synthesis; that primary paper was not fetched.
- No independent study read here covers TruthfulQA or StrategyQA directly. Du et al.'s own numbers for debate (e.g., biographies, MMLU, GSM8K) were not fetched; only their abstract claim was read.
- Contradiction: Wunderlich et al. (2026) find debate and MoA ahead of self-consistency at equal compute on MMLU-Pro and BBH (+1.3 and +2.7 points). Most other compute- or sample-matched studies (Choi, Yang, Tran & Kiela, Smit, Zhang) find no gain or a loss. The two sides match different resources (Pareto compute vs generations vs thinking tokens), so the disagreement cannot be settled directly.
- Yang et al.'s text says MAD 'doubles the AIME accuracy for Qwen2.5-3B', but their Table 1 shows SC 8.9 vs MAD 11.1. The 'doubling' may be relative to a different baseline; this is unclear.
- The 2611.17610 synthesis is a single-author preprint with no systematic search. Its pooled numbers lean heavily on Zhang et al. (180 of 516 configurations), though the author reports that the sign holds without them. Studies it cites (Kim et al. in Nature Machine Intelligence, Ferreira et al., Jwalapuram et al., Nguyen et al., Bertalanič & Fortuna) were not fetched to check their numbers.
- Wang et al. 2024 used only 100-item subsets of ECQA and GSM8K. The paper's text describing which column is 'direct' and which is 'demo' appears swapped relative to the table header, which adds slight uncertainty about the with- and without-demo numbers.

## Angle 3

What does independent evidence show for multi-agent versus single-agent setups on the same model for agentic tasks: software engineering (SWE-bench Verified, HumanEval and similar), web browsing and deep research (GAIA, BrowseComp, WebArena), and tool use? Include third-party leaderboards that report cost alongside accuracy, such as the Princeton Holistic Agent Leaderboard (HAL) and the SWE-bench leaderboard, as well as academic ablations that compare multi-agent and single-agent scaffolds. Use the most current results available as of late 2026. Report: the accuracy numbers; the dollar cost or tokens per task; the model versions; and which source published each result.

- Google Research/MIT (arXiv 2512.08296 v3, 8 Apr 2026) ran controlled tests with tools, prompts and compute held equal. On SWE-bench Verified every multi-agent design scored slightly below the single agent (SAS mean 0.522): Hybrid 0.511 (−2.1%), Centralized 0.506 (−3.1%), Decentralized 0.494 (−5.4%), Independent 0.444 (−14.9%). The models were GPT-5 family, Gemini 2.x and Claude Sonnet 4/4.5. The authors say most models already score above the 45% single-agent level at which coordination gains turn negative. The authors work at Google, which does not sell any of these multi-agent setups.
  - <https://arxiv.org/html/2512.08296v3>
  - "On SWE-bench Verified, all MAS architectures show slight degradation relative to SAS (mean 0.522)"
- In the same Google/MIT v3 study, Terminal-Bench results were mixed (SAS mean 0.344). Independent multi-agent gained slightly (+1.7%, 0.350) and Centralized dropped sharply (−19.2%, 0.278).
  - <https://arxiv.org/html/2512.08296v3>
  - "On Terminal-Bench (SAS mean 0.344, below the threshold), results are mixed: Independent shows marginal gains"
- Google/MIT v3 found small gains on web browsing (BrowseComp-Plus): Decentralized +9.2% (0.347 vs 0.318) and Centralized +0.2%. On Workbench (tool-using workplace tasks) Decentralized gained +5.6% and Centralized and Hybrid lost 1.2%.
  - <https://arxiv.org/html/2512.08296v3>
  - "On BrowseComp-Plus, improvements remain modest: Decentralized achieves +9.2% (0.347 vs. SAS 0.318), with Centralized essentially flat at +0.2%."
- Google/MIT v3 found the biggest multi-agent gain on decomposable financial reasoning (Finance-Agent, Centralized +80.8%: 0.631 vs 0.349). Every multi-agent design lost ground on sequential planning (PlanCraft −39% to −70%). Across six benchmarks the aggregate multi-agent change was about −0.3%, with a very wide spread.
  - <https://arxiv.org/html/2512.08296v3>
  - "On Finance Agent, MAS achieve substantial improvements: Centralized reaches +80.8% (mean 0.631 vs. SAS 0.349)"
- Google/MIT v3 measured coordination overhead as inter-agent message exchanges relative to the single agent: Independent 58%, Decentralized 263%, Centralized 285%, Hybrid 515%. The paper's cost-versus-performance plot covers only 4 benchmarks and leaves out SWE-bench Verified and Terminal-Bench.
  - <https://arxiv.org/html/2512.08296v3>
  - "yielding empirical values ranging from 0% (SAS) to 515% (Hybrid), with Independent at 58%, Decentralized at 263%, and Centralized at 285% relative to the single-agent baseline"
- BenchAgent (arXiv 2606.05670, Westlake/Duke Kunshan et al., 2026) ran everything on GPT-4.1 (gpt-4.1-2025-04-14) with a shared loader, tools and evaluator. Across ten benchmarks, including HumanEval, MBPP and HotpotQA, at most one of six multi-agent systems beat the single-agent anchor, and that one (EvoAgent, +1.44 points) was within one-run noise.
  - <https://ar5iv.labs.arxiv.org/html/2606.05670>
  - "the remaining five trail by 2.56–11.29 points and occupy more expensive accuracy–cost trade-offs"
- BenchAgent's token figures (GPT-4.1, average tokens per instance): single agent 74.12% average accuracy at 27,435 tokens; EvoAgent 75.56% at 34,154; LLM-Debate 71.56% at 36,669; ChatEval 68.84% at 105,838; Camel 66.37% at 8,470.
  - <https://ar5iv.labs.arxiv.org/html/2606.05670>
  - "ChatEval is far more token-intensive while trailing the baseline; Camel and Jarvis are lighter and faster but lose accuracy."
- In BenchAgent, debate helped on coding: LLM-Debate scored 93.89% on HumanEval against 84.73% for the single agent (GPT-4.1). The authors say multi-agent setups help when proposals can be checked and hurt elsewhere.
  - <https://ar5iv.labs.arxiv.org/html/2606.05670>
  - "LLM-Debate leads on HumanEval and MATH, where proposals are easy to check; ChatEval scores highest on IFEval but collapses on AIME."
- On GAIA validation with a GPT-4.1 backend, BenchAgent's single agent scored 37.56% at about 459,653 tokens per task. The best fixed multi-agent system (Jarvis) scored 46.66% at about 332,286 tokens. A Claude-Code-style subagent workflow scored 66.72% at about 52,985 tokens, but the authors say this comparison does not isolate which mechanism produced the gain.
  - <https://ar5iv.labs.arxiv.org/html/2606.05670>
  - "On the PAE GAIA snapshot, a Claude-Code-style runtime workflow reaches 66.72% overall and 69.23% on Level 3, more than 20 points above the strongest non-Claude baseline (Jarvis, a fixed MAS)."
- Tran & Kiela (Stanford, arXiv 2604.02460, Apr 2026) matched thinking-token budgets on multi-hop QA (FRAMES, MuSiQue) with Qwen3-30B, DeepSeek-R1-Distill-Llama-70B and Gemini 2.5 Flash/Pro. Single agents matched or beat five multi-agent designs. Multi-agent designs became competitive only when the single agent's context was heavily corrupted.
  - <https://arxiv.org/html/2604.02460v1>
  - "We find that SAS consistently match or outperform MAS on multi-hop reasoning tasks when reasoning tokens are held constant."
- Gao et al. (arXiv 2505.18286, May 2025) studied agentic applications and found that the advantage of multi-agent over single-agent systems shrinks as models get stronger, citing o3 and Gemini-2.5-Pro.
  - <https://arxiv.org/abs/2505.18286>
  - "We find that the benefits of MAS over SAS diminish as LLM capabilities improve, and we propose efficient mechanisms to pinpoint the error-prone agent in MAS."
- Princeton HAL ran HF Open Deep Research on GAIA. In the code, that scaffold is a manager CodeAgent that hands web browsing to a separate 'search_agent' sub-agent, so it is a two-agent team.
  - <https://raw.githubusercontent.com/huggingface/smolagents/main/examples/open_deep_research/run_gaia.py>
  - "A team member that will search the internet to answer your question."
- HAL is an independent leaderboard run by Princeton. On GAIA (165 validation questions) with Claude Sonnet 4.5 (Sep 2025), the HAL Generalist Agent scored 74.55% overall (L1 82.07%, L2 72.68%, L3 65.39%) for a total of $178.20 over 2 runs. HAL does not confirm that the Generalist is a single agent; the HAL paper only says it is built on smolagents.
  - <https://hal.cs.princeton.edu/gaia>
  - "74.55% (-0.00/+0.00) | 82.07% | 72.68% | 65.39% | $178.20 (-9.17/+9.17) | 2 |"
- On HAL's GAIA board, multi-agent HF Open Deep Research with the same Claude Sonnet 4.5 (Sep 2025) scored 30.91% overall for $451.84. That is far lower accuracy than the HAL Generalist (74.55%, $178.20) at about 2.5x the cost.
  - <https://hal.cs.princeton.edu/gaia>
  - "30.91% | 37.74% | 31.40% | 15.38% | $451.84 | 1 |"
- With GPT-5 Medium (Aug 2025) on HAL's GAIA board the result goes the other way. Multi-agent HF Open Deep Research scored 62.80% for $359.83 against 59.39% for $104.75 for the HAL Generalist: about 3.4 points more for roughly 3.4x the cost.
  - <https://hal.cs.princeton.edu/gaia>
  - "62.80% | 73.58% | 62.79% | 38.46% | $359.83 | 1 |"
- HAL warns that its dollar and token costs are overstated, some rows by exactly 2x and others not at all, and costs do not account for caching. HAL has also paused adding new models, so the newest models on the board date from late 2025.
  - <https://hal.cs.princeton.edu/gaia>
  - "Reported costs and token counts are overstated. Nested trace spans counted the same API response twice, so affected models are inflated by exactly 2×. Models logged as a single span are unaffected"
- HAL's SWE-bench Verified Mini board (50 tasks) lists only two scaffolds, SWE-Agent and the HAL Generalist, and no multi-agent scaffold, so it gives no same-model multi- versus single-agent comparison. The HAL paper (ICLR 2026) reports that the task-specific scaffold beat the generalist in 11 of 12 same-model runs. The top entry is SWE-Agent with Claude Sonnet 4.5 High at 72% for $463.90.
  - <https://arxiv.org/html/2510.11977>
  - "A similar gap appears on SWE-bench Verified Mini (11 of 12). The generalist scaffolds also cost less in 20 of 24 model comparisons, but the accuracy penalty is substantial."
- HAL's paper also shows that scaffold choice alone moves cost a great deal. On Online Mind2Web, two scaffolds were about 9x apart in cost for only a 2-point difference in accuracy.
  - <https://arxiv.org/html/2510.11977>
  - "on Online Mind2Web, SeeAct with GPT-5 Medium costs $171 while Browser-Use with Claude Sonnet 4 costs $1,577: a 9x difference in cost despite just a two-percentage-point difference in accuracy"
- The MAST study (UC Berkeley, arXiv 2503.13657, 2025) examined seven multi-agent frameworks across more than 200 traces. It says multi-agent gains over single-agent frameworks are often minimal and that ChatDev reached only 33.33% correctness on ProgramDev.
  - <https://arxiv.org/html/2503.13657v2>
  - "Despite growing enthusiasm for Multi-Agent LLM Systems (MAS), their performance gains across popular benchmarks often remain minimal compared to single-agent frameworks."
- Framework authors' own claim, not independently verified: icat-agent (arXiv 2606.25514, Jun 2026), a decentralized multi-agent scaffold, beat SWE-agent, mini-SWE-agent and Claude Code on the same models. A machine review on Pith noted the paper has no significance tests or ablations.
  - <https://pith.science/paper/2606.25514>
  - "improving by 3.6-8.4% on SWE-bench Verified and 6.3-18.5% on SWE-bench Pro. icat-agent is also computationally efficient, reducing the average cost by $1.18 per instance compared with the multi-agent Claude Code baseline."

**Gaps**

- No independent, same-model, cost-matched multi- versus single-agent result was found on the official SWE-bench leaderboard (swebench.com). The only independent SWE-bench Verified ablation found is Google/MIT v3, and it has no cost data for SWE-bench or Terminal-Bench.
- No independent same-model comparison was found on WebArena or the original BrowseComp. Only BrowseComp-Plus (Google/MIT) and GAIA (HAL, BenchAgent) have usable numbers.
- HAL's GAIA comparison, HF Open Deep Research (a multi-agent team, confirmed in code) against the HAL Generalist, confirms only that one side is multi-agent. HAL never describes the Generalist as single-agent, and the two scaffolds also differ in prompts and tools. The direction of the result flips by model: the multi-agent scaffold loses badly with Sonnet 4.5 and wins slightly with GPT-5 Medium.
- HAL cost figures are known to be inflated by up to 2x, unevenly across rows, and not yet corrected (notice dated 5 Oct 2026). HAL also stopped adding new models, so no late-2026 frontier models appear.
- BenchAgent's large GAIA gain for the Claude-Code-style workflow mixes subagent delegation with context management, verification and tooling. Its authors say it is not evidence for multi-agent coordination as such, and the results are single runs (pass@1).
- Sources disagree on SWE-bench: Google/MIT finds every multi-agent design slightly worse at matched compute, while icat-agent's authors report +3.6–8.4% at lower cost. The icat-agent result is unablated and from the system's own authors, and nothing available here settles the conflict.
- Vendor claims such as Anthropic's +90.2% for its multi-agent research system and roughly 15x token use were cited only second-hand in the papers read and were not checked against the primary source here.
- Google/MIT matched compute by 'maximum total iterations' and token budgets, but the agent counts and per-agent budgets per configuration (Table 5) were not read.
- Xu et al. (arXiv 2601.12307, Jan 2026) report that a single agent can match homogeneous multi-agent workflows with lower cost through KV-cache reuse. Only the abstract was read, so there are no per-benchmark numbers.

## Angle 4

What do systematic surveys, meta-analyses and failure-analysis studies of multi-agent LLM systems conclude about when multi-agent beats a single agent on the same model? Include 'Why Do Multi-Agent LLM Systems Fail?' (Cemri et al. 2025, the MAST taxonomy), surveys of LLM-based multi-agent systems, and 2025–2026 studies of how the gain changes as the base model gets stronger. Gather: failure rates; the conditions identified as favoring multi-agent (task decomposability, parallelizable breadth, context-window limits, model strength); the conditions identified as favoring a single agent; any aggregate token-overhead figures; and the authors and dates.

- Cemri et al. (UC Berkeley; arXiv 2503.13657, v3 dated 26 Oct 2025), an independent failure-analysis study, report failure rates of 41% to 86.7% for 7 open-source multi-agent frameworks (ChatDev, MetaGPT, HyperAgent, AppWorld, AG2, Magentic-One, OpenManus), measured on 1,642 annotated traces that mostly used GPT-4o and Claude-3.7-Sonnet.
  - <https://arxiv.org/html/2503.13657v3>
  - "Our empirical analysis reveals 41% to 86.7% failure rate on 7 state-of-the-art (SOTA) open-source MAS detailed in Figure 5 (Appendix B)."
- The MAST taxonomy (Cemri et al., v2, April 2025) sorts failures into three categories: specification/system design 41.77%, inter-agent misalignment 36.94% and task verification 21.30%. The largest single modes were step repetition (17.14%) and reasoning–action mismatch (13.98%).
  - <https://arxiv.org/html/2503.13657v2>
  - "The distribution of failures across MAST’s categories is relatively balanced (FC1: 41.77%, FC2: 36.94%, FC3: 21.30%, Figure 2)."
- Cemri et al. (April 2025) found that targeted fixes such as better role specification and an added high-level verifier helped only modestly (+9.4% and +15.6% for ChatDev). They conjecture that stronger base models alone will not remove these failures, because many come from organizational and coordination design.
  - <https://arxiv.org/html/2503.13657v2>
  - "While interventions yield some improvements (e.g., +15.6% for ChatDev), the results show that simple fixes are still insufficient for achieving reliable MAS performance."
- MAST (Cemri et al., April 2025) does not count inefficiency as a failure. Even so, the authors saw redundant inter-agent exchanges in the traces raise token cost and latency by 10x or more in some cases. This is an observation from traces, not a measured aggregate.
  - <https://arxiv.org/html/2503.13657v2>
  - "Such inefficiencies can lead to dramatically increased costs (token usage) and latency (runtime), sometimes by factors of 10x or more."
- Kim et al. (Google Research/DeepMind/MIT; arXiv 2512.08296, v3 April 2026; published in Nature Machine Intelligence, 24 July 2026) ran 260 controlled configurations with prompts, tools and compute matched. The change relative to a single agent ranged from +80.8% on decomposable financial reasoning (Finance-Agent, centralized) to −70.0% on sequential planning (PlanCraft, independent). The authors work at a model vendor, but the study is a controlled research paper and does not promote a product.
  - <https://arxiv.org/abs/2512.08296>
  - "Relative performance change compared to single-agent baseline ranges from +80.8% on decomposable financial reasoning to -70.0% on sequential planning, demonstrating that architecture-task alignment determines collaborative success."
- Averaged over all six agentic benchmarks and four multi-agent architectures, Kim et al. (v3, 2026) found a mean multi-agent improvement of −0.3%, with a very wide 95% CI of about −58.7% to +77.2% (σ=37.5%). In other words, there is no universal gain, only trade-offs that depend on the domain.
  - <https://arxiv.org/html/2512.08296v3>
  - "the overall mean MAS improvement is −0.3-0.3% (95% CI: [−58.7-58.7%, +77.2+77.2%]), reflecting substantial performance heterogeneity with high variance"
- Kim et al. (2026) report where multi-agent gains appeared. Finance-Agent, a decomposable task with parallel information streams, rose from SAS 0.349 to 0.631 under centralized coordination. Dynamic web navigation (BrowseComp-Plus) gained only +9.2% (decentralized), and Workbench gained +5.6%. Every multi-agent variant degraded PlanCraft (−39% to −70%), and every variant degraded SWE-bench Verified slightly (−2.1% to −14.9%).
  - <https://arxiv.org/html/2512.08296v3>
  - "Centralized reaches +80.8% (mean 0.631 vs. SAS 0.349), Decentralized achieves +74.5% (0.609), and Hybrid reaches +73.1% (0.604), driven by opportunities for distributed financial reasoning across multiple agents."
- Kim et al. (Nature Machine Intelligence, July 2026) found a capability-saturation threshold: when the single-agent baseline is above about 45%, multi-agent gains are zero or negative. The rule predicted the sign of the gain in 94% of 16 SWE-bench Verified/Terminal-Bench configurations. The authors call it a selection rule, not a confirmed scaling law, because the underlying interaction does not survive cluster-robust correction.
  - <https://www.nature.com/articles/s42256-026-01268-y>
  - "In the separately fitted baseline-by-team-size decision rule, baselines above approximately 45% predict zero-to-negative multi-agent gains, and in an additional validation analysis the rule matches the sign of the multi-agent gain in 94% of 16 SWE-bench Verified and Terminal-Bench model × benchmark configurations."
- In the peer-reviewed version (Nature Machine Intelligence, July 2026), Kim et al. say the tool-coordination trade-off (tool-heavy tasks suffer from multi-agent overhead) and the capability-performance relation are directional only and do not survive cluster-robust correction. The preprint presented the tool trade-off as significant (β=−0.096, p=0.002). Error amplification was 17.2× for independent agents and 4.4× under centralized coordination.
  - <https://www.nature.com/articles/s42256-026-01268-y>
  - "three additional patterns are directionally consistent across all six benchmarks but do not survive cluster-robust correction at α = 0.05: a tool-coordination trade-off where tool-heavy workflows incur higher coordination overhead"
- Kim et al. (v3, 2026) measured coordination overhead as extra turns and messages relative to a single agent, not tokens: Independent 58%, Decentralized 263%, Centralized 285%, Hybrid 515%.
  - <https://arxiv.org/html/2512.08296v3>
  - "yielding empirical values ranging from 0% (SAS) to 515% (Hybrid), with Independent at 58%, Decentralized at 263%, and Centralized at 285% relative to the single-agent baseline"
- Gao et al. (UIUC; arXiv 2505.18286, May 2025), an independent study, re-ran framework papers' own setups with Gemini-2.0-Flash in place of ChatGPT. The multi-agent advantage shrank: MetaGPT-HumanEval went from +10.7 to +3.0 points, SelfCollab-MBPP from +16.0 to +1.2, and MathDebate-GSM8K from +9 to +0.8.
  - <https://arxiv.org/html/2505.18286v1>
  - "As shown in Table 2, MAS fails to maintain its advantage over the SAS, and the accuracy improvement diminishes from 10% to 3%. Such a drop is consistent among tasks and frameworks."
- Gao et al. (May 2025) measured token overhead on code, math, finance and RAG datasets. Multi-agent systems used 4–220× more input (prefill) tokens and 2–12× more output (decode) tokens than the single agent. The largest gap was on AIME, at 220× prefill.
  - <https://arxiv.org/html/2505.18286v1>
  - "MAS consumes 4–220×\times more input (prefill) tokens than its SAS counterpart. Even assuming perfect context reuse where we directly reuse upstream outputs as downstream inputs without repeating the prefill phase, MAS still requires 2–12×\times more tokens for response generation (decoding)."
- Gao et al. (May 2025) found that about 80% of examples were ties between single and multi-agent setups (both pass or both fail), and that stronger models raised 'both pass' without raising multi-agent wins. The exception was the hardest dataset, AIME, where the multi-agent setup consistently won. On simple tasks multi-agent setups can do worse because of overthinking.
  - <https://arxiv.org/html/2505.18286v1>
  - "There are exceptions like AIME, which is considered the most difficult math dataset. As such, MAS is able to consistently outperform SAS on this dataset, illustrating its ability to solve extremely difficult tasks."
- Tran & Kiela (Stanford; arXiv 2604.02460, April 2026), an independent study, compared single and multi-agent setups at equal thinking-token budgets on FRAMES and MuSiQue with Qwen3, DeepSeek-R1-Distill-Llama and Gemini 2.5. The single agent matched or beat all five multi-agent architectures at every budget except the smallest (100 tokens). They also found API budget-control artifacts in Gemini 2.5 that can inflate apparent multi-agent gains.
  - <https://arxiv.org/abs/2604.02460>
  - "We find that SAS consistently match or outperform MAS on multi-hop reasoning tasks when reasoning tokens are held constant."
- Tran & Kiela (April 2026) also tested degraded context (Qwen3-30B, MuSiQue, 1,000-token budget). When the context was heavily masked or substituted (α=0.7), the sequential multi-agent setup overtook the single agent. Added distractor sentences did not flip the result. Their conclusion is that multi-agent setups help when the context is corrupted, not simply when it is long.
  - <https://arxiv.org/html/2604.02460v2>
  - "these results suggest that MAS is most helpful not simply when context is longer, but when it becomes harder for a single reasoning trajectory to distinguish relevant from misleading information."
- Sajjadi Mohammadabadi (Univ. of Nevada, Reno; arXiv 2611.17610, 13 Nov 2026) pooled 9 studies covering 516 multi-agent configurations in a quantitative synthesis. Against sample-matched or budget-matched single-agent baselines, multi-agent systems averaged −0.042 accuracy and were equal or worse in 74% of contrasts. The author says the study selection was not a systematic search and does not claim completeness.
  - <https://arxiv.org/html/2611.17610>
  - "Multi-agent accuracy equals or falls below the baseline in 74% of these comparable contrasts, and study means are nonpositive in almost all evaluated studies."
- The same 2026 synthesis argues that communication adds nothing when agents share identical evidence. Gains need partitioned evidence, external verification, or error diversity across models. Its one positive exception at comparable compute was MMLU-Pro, where debate beat self-consistency by +1.3 points and mixture-of-agents by +2.7. In the one study with audited costs (Jwalapuram et al.), multi-agent systems cost a median 8.1× (mean 27.1×) more than greedy chain-of-thought.
  - <https://arxiv.org/html/2611.17610>
  - "Because communication adds no information when agents share identical evidence, positive returns require partitioned evidence, external verification, or error diversity across models."
- Zhang et al. (arXiv 2502.08788, v3 June 2025) evaluated 5 multi-agent debate methods on 9 benchmarks with 4 models, independently. Debate often failed to beat chain-of-thought or self-consistency, even with more compute. Using different models for different agents was the one change that consistently helped.
  - <https://arxiv.org/abs/2502.08788>
  - "our findings reveal that MAD often fail to outperform simple single-agent baselines such as Chain-of-Thought and Self-Consistency, even when consuming significantly more inference-time computation."
- Wang et al. (arXiv 2402.18272, Feb 2024; ACL 2024), an earlier independent study, found that a single agent with strong prompts nearly matched the best multi-agent discussion method on reasoning tasks. Multi-agent discussion won only when the prompt contained no demonstrations.
  - <https://arxiv.org/abs/2402.18272>
  - "We observe that the multi-agent discussion performs better than a single agent only when there is no demonstration in the prompt."
- Xu et al. (UT Austin/Amazon et al.; arXiv 2601.12307, Jan 2026) tested seven benchmarks. One agent playing all roles in a multi-turn conversation matched multi-agent workflows that run one model in every role, and was cheaper through KV-cache reuse. Only workflows that mix different models cannot be reproduced this way.
  - <https://arxiv.org/html/2601.12307v1>
  - "Our results show that a single agent can reach the performance of homogeneous workflows with an efficiency advantage from KV cache reuse, and can even match the performance of an automatically optimized heterogeneous workflow."
- Vendor self-report (Anthropic engineering blog, 13 Jun 2025): on Anthropic's internal research eval, an Opus 4 lead agent with Sonnet 4 subagents beat a single Opus 4 by 90.2%. The two arms do not use the same model. Anthropic says token usage alone explains 80% of BrowseComp variance, and that multi-agent systems use about 15× the tokens of a chat.
  - <https://www.anthropic.com/engineering/multi-agent-research-system>
  - "There is a downside: in practice, these architectures burn through tokens fast. In our data, agents typically use about 4× more tokens than chat interactions, and multi-agent systems use about 15× more tokens than chats."
- In the same post (Jun 2025), Anthropic as vendor says multi-agent setups suit breadth-first, parallelizable tasks, information that exceeds one context window, and work with many complex tools. Tasks with shared context or many dependencies between agents, including most coding, fit poorly.
  - <https://www.anthropic.com/engineering/multi-agent-research-system>
  - "For instance, most coding tasks involve fewer truly parallelizable tasks than research, and LLM agents are not yet great at coordinating and delegating to other agents in real time. We’ve found that multi-agent systems excel at valuable tasks that involve heavy parallelization, information that exceeds single context windows, and interfacing with numerous complex tools."

**Gaps**

- No formal, pre-registered systematic review or meta-analysis was found. The only quantitative synthesis (arXiv 2611.17610, Nov 2026) is a single-author preprint with hand-picked studies (5 initial plus 4 screened in), and 180 of its 516 configurations come from one study (Zhang et al.).
- The general LLM multi-agent surveys found (Tran et al. 2501.06322, Jan 2025; Guo et al., IJCAI 2024) are descriptive taxonomies. Their full text was not read, and the search summaries showed no quantitative conclusions on when multi-agent beats a single agent.
- No aggregate token-overhead figure exists across studies. Figures are measured differently: Gao et al. give token ratios (4–220× prefill, 2–12× decode), Kim et al. give turn/message overhead (58–515%), the synthesis gives dollar cost (median 8.1× in one study), MAST gives an anecdotal 10x+, and Anthropic reports a vendor ~15× vs chat. They should not be pooled.
- Kim et al.'s tool-coordination trade-off conflicts between versions. The arXiv preprint reports it as significant (β=−0.096, p=0.002); the Nature MI version says it does not survive cluster-robust correction. The preprint's capability-ceiling coefficients also differ between v1 (β=−0.408) and v3 (β=−0.236).
- The direction of the model-strength effect has an exception. Gao et al. and Kim et al. find gains shrink as models get stronger, but Kim et al.'s own data show the largest SWE-bench gain on the weakest model (gpt-5-nano 5%→35%). Anthropic, as vendor, claims multi-agent systems become more valuable 'once intelligence reaches a threshold'. No study tests frontier models from 2026.
- MAST failure rates are per framework, on different benchmarks, and the authors say they are not directly comparable. They measure task failure of multi-agent systems, not the multi-agent-vs-single-agent gap on the same model.
- The task-type evidence is thin. Gains appear on decomposable or parallel information gathering (Finance-Agent, BrowseComp-type research), the hardest math (AIME, in Gao et al.), heavily corrupted context (Tran & Kiela), and setups that mix different models. Each rests on a few benchmarks; Finance-Agent and PlanCraft each used 50–100 instances per configuration, and SWE-bench/Terminal-Bench used only 20 instances per cell.
