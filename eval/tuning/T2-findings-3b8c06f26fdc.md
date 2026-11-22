# T2: what `research` found

Run `r-3776d1`, module digest `3b8c06f26fdc`, 2026-11-22. The digest covers `modules/research`, not `modules/tools`.

- **Outcome:** `done`, in 266 seconds.
- **Output:** 65 findings, 26 gaps, 0 dropped findings, from 4 angles.
- **Tool calls:** 30 searches and 79 fetches. 82 sources are stored.
- **Tokens, `claude-opus-5-5`:** 44,314 output, 3,094,628 cache read, 549,297 cache write, 114 other input.
- **Tokens, `claude-haiku-5-5`:** 30 calls, 36,621 output.
- **Cost at list prices:** $4.25 for the researchers, $0.02 for the summaries, $0.15 for Brave.

## Angle 1

What have LLM vendors and agent-framework authors published, as of late 2026, about how multi-agent systems compare with a single agent on the same underlying model? Cover sources such as Anthropic's engineering post on its multi-agent Research system (the reported gain over single-agent Claude Opus and the reported token multiplier), Cognition's 'Don't Build Multi-Agents' post, OpenAI (Swarm and the Agents SDK), Microsoft AutoGen and Magentic-One, Google's Agent Development Kit and A2A materials, LangChain/LangGraph benchmark blog posts, CrewAI, and the MetaGPT and ChatDev papers. Also look for newer 2026 vendor or framework posts. For each, record: the claimed performance gain as a number, the baseline used (was it the same model as a single agent?), the benchmark or internal evaluation, the reported token, cost or latency multiplier, the publication date, and whether the evaluation is internal or reproducible.

- Anthropic (engineering post, 13 June 2025) says its multi-agent Research system beat single-agent Claude Opus 4 by 90.2% on an internal research eval. The baseline was not the same model setup: the multi-agent system paired an Opus 4 lead with Sonnet 4 subagents. The eval is internal and not reproducible.
  - <https://www.anthropic.com/engineering/built-multi-agent-research-system>
  - "We found that a multi-agent system with Claude Opus 4 as the lead agent and Claude Sonnet 4 subagents outperformed single-agent Claude Opus 4 by 90.2% on our internal research eval."
- In the same post, Anthropic gives its token multipliers: agents use about 4x the tokens of a chat interaction, and multi-agent systems about 15x. It says the extra cost only pays off for high-value tasks.
  - <https://www.anthropic.com/engineering/built-multi-agent-research-system>
  - "In our data, agents typically use about 4× more tokens than chat interactions, and multi-agent systems use about 15× more tokens than chats. For economic viability, multi-agent systems require tasks where the value of the task is high enough to pay for the increased performance."
- Anthropic's own analysis says the gain comes mainly from spending more tokens. On BrowseComp, token usage alone explained 80% of performance variance, and three factors together explained 95%.
  - <https://www.anthropic.com/engineering/built-multi-agent-research-system>
  - "Multi-agent systems work mainly because they help spend enough tokens to solve the problem. In our analysis, three factors explained 95% of the performance variance in the [BrowseComp](https://openai.com/index/browsecomp/) evaluation"
- Anthropic (2025) says multi-agent systems suit breadth-first research but are a poor fit for most coding tasks and for tightly coupled work where agents must share context.
  - <https://www.anthropic.com/engineering/built-multi-agent-research-system>
  - "For instance, most coding tasks involve fewer truly parallelizable tasks than research, and LLM agents are not yet great at coordinating and delegating to other agents in real time."
- An Anthropic/Claude best-practices article (23 January 2026) says multi-agent setups typically use 3-10x more tokens than a single agent for the same task. It also says they often take longer overall, and that teams have found better prompting on a single agent gave equivalent results.
  - <https://claude.com/blog/building-multi-agent-systems-when-and-how-to-use-them>
  - "In our testing, multi-agent implementations typically use 3-10x more tokens than single-agent approaches for equivalent tasks. This overhead stems from duplicating context across agents, coordination messages between agents, and summarizing results for handoffs."
- The same January 2026 Anthropic article names three situations where multiple agents consistently beat one: context pollution, parallelizable tasks, and specialization. Outside these, it says, coordination costs usually exceed the benefits. No numbers are given.
  - <https://claude.com/blog/building-multi-agent-systems-when-and-how-to-use-them>
  - "we've identified three situations where multiple agents consistently outperform a single agent: when context pollution degrades performance, when tasks can run in parallel, and when specialization improves tool selection or task focus. Outside these situations, the coordination costs typically exceed the benefits."
- Anthropic (Claude Platform article, 22 October 2026) reports that across several enterprise deployments, a single agent with skills often beat subagent designs on quality, cost and latency. One customer measured roughly 2x faster runtime with a single agent loop. These are internal, anecdotal comparisons.
  - <https://claude.com/resources/articles/building-agents-when-to-fold-subagents-into-your-main-agent-loop>
  - "One customer that evaluated their multi-agent harness against a single agent loop saw a roughly 2x faster runtime with the latter."
- Anthropic Frontier Red Team (13 August 2026) compared a coordinating 45-agent swarm with independent parallel agents, not with a single agent, on vulnerability finding with Claude Mythos Preview. The swarm found 266 vulnerabilities using 27M tokens; the parallel method found 21 using 6.5M tokens. Restricted to core directories, tokens per vulnerability were comparable.
  - <https://www.anthropic.com/research/multiagent-systems>
  - "For Mythos Preview, the simple independent parallelized method produces 21 vulnerabilities over a 6.5 million token run, while the coordinating agent swarm found 266 vulnerabilities over a 27 million token run."
- Cognition (Walden Yan, 12 June 2025, 'Don't Build Multi-Agents') argues against multi-agent architectures such as OpenAI Swarm and Microsoft AutoGen on reliability grounds and recommends a single-threaded linear agent. It gives no benchmark numbers.
  - <https://cognition.ai/blog/dont-build-multi-agents>
  - "it is evident that in 2025, running multiple agents in collaboration only results in fragile systems. The decision-making ends up being too dispersed and context isn't able to be shared thoroughly enough between the agents."
- Cognition's follow-up (22 April 2026) says multi-agent setups now work for it only when writes stay single-threaded, as in a clean-context code reviewer or a 'smart friend' model. Its one number is internal: Devin Review catches about 2 bugs per PR, roughly 58% of them severe. There is no single-agent baseline or token figure.
  - <https://cognition.com/blog/multi-agents-working>
  - "even on PRs written by Devin, Devin Review catches an average of 2 bugs per PR, of which roughly 58% are severe (logic errors, missing edge cases, security vulnerabilities)."
- LangChain (10 June 2025) benchmarked a single agent against swarm and supervisor multi-agent designs, all on gpt-4o (same model), on the first 100 tau-bench retail tasks with distractor domains added. With one distractor domain the single agent did slightly better. With two or more it fell off sharply, and its token use kept growing while the multi-agent designs stayed flat. Code is public in the mabench repo.
  - <https://blog.langchain.com/benchmarking-multi-agent-architectures/>
  - "We see that the single agent baseline falls off sharply when there are two or more distractor domains. When there is only a single distractor domain the single agent performs slightly better."
- LangChain's post also reports that its supervisor implementation improved by nearly 50% after changes to handoff and message forwarding. The figure compares two supervisor versions, not multi-agent against single agent.
  - <https://blog.langchain.com/benchmarking-multi-agent-architectures/>
  - "Finally, we discuss improvements we made to our [“supervisor” implementation](https://github.com/langchain-ai/langgraph-supervisor-py?ref=blog.langchain.com) that yielded a nearly 50% increase in performance on this benchmark."
- OpenAI's 'A practical guide to building agents' (page dated 15 January 2026) recommends maximizing a single agent before adding agents. It gives no performance or token numbers.
  - <https://openai.com/business/guides-and-resources/a-practical-guide-to-building-ai-agents/>
  - "Our general recommendation is to maximize a single agent’s capabilities first. More agents can provide intuitive separation of concepts, but can introduce additional complexity and overhead, so often a single agent with tools is sufficient."
- Google Research and academic co-authors ('Towards a Science of Scaling Agent Systems', arXiv 2512.08296 v3, 8 April 2026) ran 260 controlled configurations across six benchmarks and three model families, with tools, prompts and compute standardized against a single-agent baseline on the same model. Relative change ranged from +80.8% on Finance-Agent to -70.0% on PlanCraft. This is vendor-affiliated research, not a product claim.
  - <https://arxiv.org/abs/2512.08296>
  - "Relative performance change compared to single-agent baseline ranges from +80.8% on decomposable financial reasoning to -70.0% on sequential planning, demonstrating that architecture-task alignment determines collaborative success."
- The same Google paper's per-benchmark results: BrowseComp-Plus gains were modest (Decentralized +9.2%; Independent -35%); Workbench ranged from -11% to +6%; SWE-bench Verified degraded slightly (-15% to -2%); Terminal-Bench was mixed (+2% Independent, -19% Centralized). Coordination overhead relative to a single agent ranged from 58% (Independent) to 515% (Hybrid).
  - <https://arxiv.org/html/2512.08296v3>
  - "(e) SWE-bench Verified shows slight degradation across all MAS architectures (from -15% to -2%), consistent with high single-agent baselines (>>45%) for most models."
- The Google paper's overhead figures in its own words: inter-agent message exchanges per task relative to the single-agent baseline.
  - <https://arxiv.org/html/2512.08296v3>
  - "yielding empirical values ranging from 0% (SAS) to 515% (Hybrid), with Independent at 58%, Decentralized at 263%, and Centralized at 285% relative to the single-agent baseline"
- The Google Research blog on the paper (28 January 2026) reports error amplification: independent multi-agent systems amplified errors 17.2x, and centralized ones 4.4x.
  - <https://research.google/blog/towards-a-science-of-scaling-agent-systems-when-and-why-agent-systems-work/>
  - "We found that independent multi-agent systems (agents working in parallel without talking) amplified errors by 17.2x. Without a mechanism to check each other's work, errors cascaded unchecked. Centralized systems (with an orchestrator) contained this amplification to just 4.4x."
- Google Research (13 November 2026, Antigravity /teamwork) says a 30-agent self-correcting loop with a spectral simulator reached 95% top-1 accuracy on NMR molecular-structure benchmarks, 'nearly doubling single-agent performance'. This is a vendor claim with no token cost given.
  - <https://research.google/blog/advancing-science-engineering-with-antigravitys-teamwork-feature/>
  - "By organizing 30 specialized agents into a self-correcting loop with /teamwork and a physics-informed spectral simulator, we achieved 95% top-1 exact match and 100% top-3 accuracy on complex benchmark molecules, nearly doubling single-agent performance."
- Microsoft's Magentic-One paper (arXiv 2411.04468, experiments August-October 2024) reports GAIA 38.00%, but compares only against leaderboard systems and an ablation. It has no same-model single-agent baseline. The authors say quantifying multi- vs single-agent advantages is future work, and that cost and latency were not formally evaluated.
  - <https://arxiv.org/html/2411.04468v1>
  - "Understanding and quantifying the empirical advantages of multi- vs. single-agent setups constitutes a key question for future research."
- On cost, the Magentic-One authors say it needs dozens of LLM calls per task, which may cost several US dollars and take tens of minutes. They give no token multiplier.
  - <https://arxiv.org/html/2411.04468v1>
  - "Magentic-One requires dozens of iterations and LLM calls to solve most problems. The latency and cost of those calls can be prohibitive, incurring perhaps several US dollars, and tens of minutes per task."
- The ChatDev authors (arXiv 2307.07924 v5, June 2024; all methods on ChatGPT-3.5) report a Quality score of 0.3953 for ChatDev against 0.1419 for single-agent GPT-Engineer, measured on their own SRDD dataset. ChatDev used about 3.2x the tokens (22,949 vs 7,182) and about 9.5x the time (148s vs 15.6s).
  - <https://arxiv.org/html/2307.07924>
  - "Furthermore, the software statistics presented in Table 3 indicates that the multi-agent paradigm, despite being slower and consuming more tokens than the single-agent method, yields a greater number of code files and a larger codebase"
- The MetaGPT authors (arXiv 2308.00352 v7, November 2024) report 85.9% HumanEval and 87.7% MBPP Pass@1 with GPT-4, but against GPT-4 alone, not a single agent with tools. In their own role ablation, going from 1 agent to 4 agents raised expense from $0.915 to $1.385 and executability from 1.0 to 4.0.
  - <https://arxiv.org/html/2308.00352v7>
  - "When MetaGPT collaborates with GPT-4, it significantly improves the Pass⁡@​k\operatorname{Pass}@k in the HumanEval benchmark compared to GPT-4. It achieves 85.9% and 87.7% in these two public benchmarks."

**Gaps**

- Google Agent Development Kit and A2A materials: I did not fetch ADK or A2A docs. Neither appears to publish a multi-agent vs single-agent benchmark; Google's quantitative evidence is the Research paper and the /teamwork post.
- CrewAI: I found no primary CrewAI benchmark comparing a crew with a single agent. Figures such as '90.2% accuracy / 67% token efficiency' appear only in third-party commentary, which attributes them to CrewAI internal evaluations, and are unverified.
- OpenAI Swarm and the Agents SDK: OpenAI publishes design guidance ('maximize a single agent first') but no performance or token numbers comparing multi- and single-agent setups.
- Microsoft AutoGen/Magentic-One: there is no same-model single-agent baseline. The ablation shows a 31% drop without the orchestrator's ledgers and 21-39% drops when individual agents are removed, but compares variants of the multi-agent system, not multi vs single.
- Anthropic's 90.2% compares an Opus 4 lead with Sonnet 4 subagents against single-agent Opus 4, so the model mix differs. The eval set is internal, and no token budget is reported for the matched single-agent run. Anthropic gives two multipliers: about 15x vs chat (2025 post) and 3-10x vs a single agent (2026 article). They have different baselines and should not be merged.
- Contradiction: Anthropic's 2025 research post says parallelism cut research time by up to 90%. Its January 2026 article says multi-agent systems 'often take longer overall' than single agents, and a customer in its October 2026 article saw a single agent run about 2x faster. These measure different baselines and I could not reconcile them.
- The Google paper has two abstract versions: v1/blog say 180 configurations and four benchmarks, v3 says 260 configurations and six. The headline numbers differ slightly: blog +80.9%, v3 +80.8%; the predictive model's R^2 is 0.513 on the blog and 0.373 in v3.
- LangChain gave exact tau-bench scores and token counts only in charts I could not read, so the numeric gap between single agent and swarm is not in the text.
- ChatDev's and MetaGPT's numbers come from author-built datasets (SRDD, SoftwareDev) with metrics they designed. Each paper reports the other unfavorably: ChatDev beats MetaGPT in ChatDev's paper and MetaGPT beats ChatDev in MetaGPT's paper. No independent reproduction was found.

## Angle 2

What do independent (non-vendor, peer-reviewed or academic preprint) studies find when they compare multi-agent setups with a single agent on the same model for reasoning, math, and knowledge question-answering tasks? Cover multi-agent debate, role-play and voting setups. Examples include Du et al. multi-agent debate, Smit et al. 'Should we be going MAD?', Wang et al. 'Rethinking the Bounds of LLM Reasoning: Are Multi-Agent Discussions the Key?', Li et al. 'More Agents Is All You Need', and 2025–2026 follow-ups. For each study, record: the benchmarks (e.g., GSM8K, MATH, MMLU, GPQA), the models, the accuracy for the single agent and the multi-agent setup, whether the baselines were matched for compute or tokens (self-consistency, best-of-n, single agent with a strong prompt), the token or call counts reported, the authors, the venue and the date.


**Gaps**

- This angle was not researched: the budget ran out before the model gave its reply: a reply was cut off (model finished: max_tokens).

## Angle 3

What do independent (non-vendor) studies find when they compare multi-agent systems with a single agent on the same model for agentic and long-horizon tasks? Cover software engineering (e.g., SWE-bench, HumanEval-style code generation), web browsing and deep research (e.g., GAIA, BrowseComp, WebArena), tool use, and planning. Include 2025–2026 papers and independent replications of framework results such as ChatDev, MetaGPT, AutoGen and Magentic-One. For each study, record: the task and benchmark, the model, the success rates for the single agent and the multi-agent system, the tokens, dollar cost or latency per task, whether the budgets were matched, the authors and the date.

- Kim et al. ('Towards a Science of Scaling Agent Systems', arXiv 2512.08296v1, 9 Dec 2025; authors from Google Research, Google DeepMind and MIT, so partly model-vendor affiliated) compared one single-agent and four multi-agent architectures on Finance-Agent, BrowseComp-Plus, PlanCraft and Workbench. They used OpenAI, Google and Anthropic models in 180 configurations, with tools, prompts and token budgets standardized.
  - <https://arxiv.org/html/2512.08296v1>
  - "we perform a controlled evaluation spanning 180 configurations, standardizing tools, prompt structures, and token budgets to isolate architectural effects from implementation confounds."
- Kim et al. (Dec 2025) found large multi-agent gains only on the parallelizable financial-analysis task Finance-Agent. The centralized team scored 0.631 against 0.349 for the single agent, a relative gain of +80.9%.
  - <https://arxiv.org/html/2512.08296v1>
  - "On Finance Agent, MAS achieve substantial improvements: Centralized reaches +80.9% (mean 0.631 vs. SAS 0.349), Decentralized achieves +74.5% (0.609), and Hybrid reaches +73.2% (0.604)"
- In Kim et al. (Dec 2025), multi-agent gains on web browsing (BrowseComp-Plus) and on the 16-tool workplace benchmark (Workbench) were small or negative. The best gain on BrowseComp-Plus was +9.2% relative (0.347 vs 0.318). Centralized coordination was flat on BrowseComp-Plus and -1.2% on Workbench.
  - <https://arxiv.org/html/2512.08296v1>
  - "On Workbench, multi-agent systems show minimal gains: Decentralized achieves +5.7% (0.664 vs. SAS 0.629), while Centralized and Hybrid both slightly underperform at -1.2%. On BrowseComp-Plus, improvements remain modest: Decentralized achieves +9.2% (0.347 vs. SAS 0.318), with Centralized essentially flat at +0.2%."
- In Kim et al. (Dec 2025), every multi-agent variant lowered performance on the sequential planning task PlanCraft, by 39% to 70% relative to a single agent that scored 0.568. Averaged over all benchmarks and architectures, the mean multi-agent change was -3.5%, with a 95% CI of -18.6% to +25.7%.
  - <https://arxiv.org/html/2512.08296v1>
  - "Centralized declines to -50.4% (0.282 vs. SAS 0.568), Decentralized to -41.4% (0.332), Hybrid to -39.0% (0.346), and Independent to -70.0% (0.170)."
- Kim et al. (Dec 2025) report that adding agents gave negative returns once the single-agent baseline exceeded about 45% accuracy. They also found that tool-heavy tasks suffer most from coordination overhead under fixed budgets.
  - <https://arxiv.org/html/2512.08296v1>
  - "tasks where single-agent performance already exceeds 45% accuracy experience negative returns from additional agents, as coordination costs exceed diminishing improvement potential."
- Kim et al. (Dec 2025) measured coordination overhead relative to the single agent as 58% (independent), 263% (decentralized), 285% (centralized) and 515% (hybrid). Their Table 5 gives success per 1K tokens of 67.7 for the single agent against 13.6–42.4 for the multi-agent systems, and mean success of 0.466 for the single agent against 0.370–0.477 for the teams.
  - <https://arxiv.org/html/2512.08296v1>
  - "Multi-agent architectures incur substantial overhead: independent (58%), centralized (285%), decentralized (263%), and hybrid (515%)"
- Kim et al. (Dec 2025) say their single- and multi-agent configurations were matched on total reasoning tokens, about 4,800 per trial. The same paper also describes multi-agent overhead as 1.6–6.2x token budgets, so how the budgets were matched is not fully consistent within the paper.
  - <https://arxiv.org/html/2512.08296v1>
  - "All MAS and SAS configurations were matched for total reasoning-token budget (mean 4,800 tokens per trial) and tool-call access to isolate coordination effects."
- Fu et al. ('Do More Agents Help?', BenchAgent, arXiv 2606.05670v2, Oct 2026; academic authors from BUPT, Westlake, Zhejiang and Duke Kunshan) re-implemented six multi-agent workflows on GPT-4.1 against one single-agent controller over 10 benchmarks and three runs. Only EvoAgent beat the single agent on pooled accuracy (79.70% vs 76.65%). AutoGen, CAMEL, Jarvis, LLM-Debate and ChatEval trailed by 1.71–8.76 points.
  - <https://arxiv.org/html/2606.05670>
  - "EvoAgent reaches 79.70% mean pooled accuracy versus 76.65% for Core and exceeds Core in all three runs; the other five MAS trail by 1.71–8.76 percentage points."
- In Fu et al. (2026, GPT-4.1), multi-agent workflows won on single benchmarks but lost overall, at higher token cost. LLM-Debate gained 9.67 points on HumanEval but used 1.39x the tokens. ChatEval used 4.34x the tokens, about 103k against about 23.7k per instance. Token budgets were not matched; only step limits were shared.
  - <https://arxiv.org/html/2606.05670>
  - "LLM-Debate gains 9.67 points on HumanEval but loses 1.96 points in pooled accuracy while consuming 1.39 times the tokens of Core. ChatEval gains 22.25 points on IFEval but trails Core in pooled accuracy with 4.34 times its token consumption."
- Fu et al. (2026) did not set a token quota. Each workflow's token spending was an outcome of shared step limits (15 manager steps and 10 search-helper steps per Core execution), so the budgets were not matched.
  - <https://arxiv.org/html/2606.05670>
  - "Recorded token expenditure is an outcome of this execution under shared step limits, rather than a workflow-level token quota."
- On GAIA validation (165 tasks, single run, GPT-4.1), Fu et al. (2026) found the Jarvis/HuggingGPT multi-agent workflow scored 46.67% against 37.58% for the single agent. Jarvis also used fewer tokens: about 332k against 460k per task. ChatEval used about 1.89M tokens per task and scored 38.18%.
  - <https://arxiv.org/html/2606.05670>
  - "Jarvis has the highest overall accuracy at 46.67%, compared with 37.58% for Core."
- In Fu et al.'s (2026) GAIA check with a second model, Qwen3-32B (single run), every multi-agent workflow scored below the single agent's 30.91%. The GAIA result therefore depends on the model.
  - <https://arxiv.org/html/2606.05670>
  - "With Qwen3-32B, all evaluated fixed and evolving MAS workflows trail BenchAgent Core in overall GAIA accuracy. This check covers one run on a second backend."
- Nandi et al. (arXiv 2611.12953, 7 Nov 2026; Amazon and University of Washington) held the model (Claude Opus 4.8), tasks and tools fixed across 13 enterprise SOPs (2,124 tasks per arm). Per the abstract, coordinated arms cost 1.4–4.7x the tokens and 2.6–5.8x the latency of a single agent, usually for small, non-significant gains. A first orchestrator scored 58.2% against 67.4% for the single agent; only a redesigned orchestrator significantly beat it, at 75.6%.
  - <https://arxiv.org/html/2611.12953>
  - "Second, cost, not accuracy, separates the architectures, making the single agent the efficient default. Third, implementation quality outweighs the single- versus multi-agent choice: a poorly built orchestrator loses to the single agent, while a targeted fix makes it the only arm to significantly beat the baseline."
- Gao et al. (UIUC, arXiv 2505.18286, May 2025) independently re-ran framework comparisons from the original papers with a stronger model. With Gemini-2.0-Flash, MetaGPT on HumanEval scored 93.2% against 90.2% for a single agent, far below the originally reported 87.7% vs 67.0% with ChatGPT. Gains for SelfCollaboration on MBPP and math debate on GSM8K fell to about 1%.
  - <https://arxiv.org/html/2505.18286v1>
  - "As shown in Table 2, MAS fails to maintain its advantage over the SAS, and the accuracy improvement diminishes from 10% to 3%. Such a drop is consistent among tasks and frameworks."
- Gao et al. (May 2025) measured multi-agent systems using 4–220x more input (prefill) tokens and 2–12x more output tokens than the single agent. Examples include AIME (220x prefill), GSM8K (34.7x) and HumanEval (5.1x). They also found that about 80% of examples were ties, where both systems passed or both failed.
  - <https://arxiv.org/html/2505.18286v1>
  - "This increase is inherent to the MAS paradigm, which involves extensive conversations, debates, and reflections among LLM agents, resulting in excessive message generation and thus runtime latency and cost."
- Xu et al. (arXiv 2601.12307, Jan 2026; UT Austin with Amazon co-authors) ran AFlow/OneFlow multi-agent workflows with GPT-4o-mini. Executing the same workflows inside one agent as a multi-turn conversation matched multi-agent accuracy on HumanEval, MBPP, GSM8K, MATH, HotpotQA, DROP and the tool-using TravelPlanner, at lower cost. For example, AFlow on HotpotQA cost $0.530 as one agent against $1.438 as a team. These KV-cache costs were simulated for the API model.
  - <https://arxiv.org/html/2601.12307v1>
  - "A single LLM executing the AFlow and OneFlow workflows matches the task success rate of their original multi-agent counterparts while incurring lower inference cost."
- Tran and Kiela (arXiv 2604.02460, Apr 2026) held reasoning tokens equal across Qwen3, DeepSeek-R1-Distill-Llama and Gemini 2.5. Single agents matched or beat multi-agent systems on multi-hop reasoning. They also found that artifacts in API budget control, especially in Gemini 2.5, can inflate apparent multi-agent gains.
  - <https://arxiv.org/abs/2604.02460>
  - "We find that SAS consistently match or outperform MAS on multi-hop reasoning tasks when reasoning tokens are held constant."
- Cemri et al. ('Why Do Multi-Agent LLM Systems Fail?', UC Berkeley, arXiv 2503.13657v2, Apr 2025) studied seven multi-agent frameworks, including MetaGPT, ChatDev, HyperAgent (SWE-bench Lite), AG2, Magentic-One (GAIA) and OpenManus. They found ChatDev only 33.33% correct on their ProgramDev benchmark, and targeted fixes added only +15.6%.
  - <https://arxiv.org/html/2503.13657v2>
  - "Our empirical analysis reveals high failure rates even for state-of-the-art (SOTA) open-source MAS; for instance, ChatDev (Qian et al. 2023) achieves only 33.33% correctness on our ProgramDev benchmark (Figure 1)."
- Framework-author claim, from Microsoft Research (Magentic-One paper, Nov 2024): the multi-agent Magentic-One reached 38% on GAIA, 32.8% on WebArena and 27.7% on AssistantBench. The authors call this statistically competitive with the state of the art; it is not compared with a single agent on the same model.
  - <https://arxiv.org/html/2411.04468v1>
  - "We observed task-completion rates of 38% on GAIA [29] and 32.8% on WebArena [79]; and attained an accuracy of 27.7% on AssistantBench [71]."
- Soni et al. (CMU/All Hands AI, arXiv 2506.03011, Jun 2025; authors of the OpenHands framework, so not neutral) built OpenHands-Versa, a single agent. On Claude 3.7 Sonnet it scored 51.16% on the GAIA test set, against Magentic-One's 37.87% (GPT-4o + o1) and OpenDeepResearch's 49.83% (o1). The models differ, so this is not a same-model comparison.
  - <https://arxiv.org/html/2506.03011>
  - "On GAIA, \AgentNameoutperforms complex, multi-agent systems which use specially designed agents for distinct skills/sub-tasks, with each agent using a separate LLM."
- Soni et al. (Jun 2025) also report that the multi-agent OWL-roleplaying scored 58.18% on GAIA validation but only a 4% full-completion score on The Agent Company. Their single agent scored 33.14% there.
  - <https://arxiv.org/html/2506.03011>
  - "It is one of the top performing agents on GAIA validation set with a 58.18% resolve rate, but does not report performance on GAIA test set. However it fails to generalize to The Agent Company with a poor full completion score of 4% and partial completion score of 11.0%."
- On software engineering, Xia et al. (UIUC, Agentless, Jul/Oct 2024) found a fixed three-phase non-agent pipeline outperformed all open-source software agents on SWE-bench Lite: 32.00% resolved at $0.70 per issue. This shows simple scaffolds can beat complex agent systems on code repair.
  - <https://arxiv.org/abs/2407.01489>
  - "the simplistic Agentless is able to achieve both the highest performance (32.00%, 96 correct fixes) and low cost ($0.70) compared with all existing open-source software agents!"
- Yin et al. (CAS/USTC, arXiv 2511.00872, Nov 2025) evaluated seven agent frameworks on SRDD software development, vulnerability detection and SWE-bench Lite repair. Multi-agent token cost concentrated in planning and reflection, while single agents spent mostly on execution and editing. AgentOrchestra was the most resource-intensive.
  - <https://arxiv.org/html/2511.00872v1>
  - "Breakdown analyses further reveal that planning and reflection stages dominate multi-agent workflows, in contrast to single-agent systems that concentrate their costs on execution and editing stages."

**Gaps**

- No independent same-model, budget-matched single- vs multi-agent comparison on SWE-bench (Lite/Verified) with resolve rates and token costs was found. Yin et al. 2025 compares frameworks but not cleanly as single vs multi on the same model, and its numbers were not extracted.
- No independent replication of Magentic-One against a same-model single agent on GAIA, WebArena or AssistantBench was found. OpenHands-Versa compares across different models and comes from framework authors. Fu et al. 2026 re-implements AutoGen-style workflows, not Magentic-One itself.
- No independent same-model comparison on WebArena was found. BrowseComp evidence comes only from BrowseComp-Plus in Kim et al. 2025, which is Google-affiliated.
- Dollar cost per task was rarely reported. Kim et al. give cost in figures only, Fu et al. give tokens only, Nandi et al. give token and latency multiples, and Xu et al. give simulated USD costs. Latency per task is mostly missing outside Nandi et al. (2.6–5.8x).
- Budget matching differs between studies. Kim et al. and Tran & Kiela match tokens; Fu et al. match step limits only; Gao et al. and Nandi et al. do not match tokens. Kim et al. say budgets were matched yet also report 1.6–6.2x token overhead, which is unresolved within the paper.
- The GAIA results conflict. With GPT-4.1, Jarvis beat the single agent (46.67% vs 37.58%) at fewer tokens; with Qwen3-32B, every multi-agent workflow lost. Both are single runs, so model dependence is unresolved.
- Most 2026 papers found (Fu et al., Nandi et al., Tran & Kiela, Xu et al.) are arXiv preprints, apparently not peer-reviewed. Nandi et al. and Xu et al. have Amazon authors, and Kim et al. has Google authors, so these are model or cloud vendors though not authors of the frameworks tested.
- I did not fetch the Anthropic multi-agent research system claims (90.2% gain, about 15x tokens) or Li 2026 ('single agent with skills'). The other studies cite them but did not verify them here.

## Angle 4

What do systematic reviews, meta-analyses, scaling studies and failure analyses from 2025–2026 conclude about when multi-agent LLM systems beat a single agent on the same model, and when they do worse? Examples include 'Why Do Multi-Agent LLM Systems Fail?' (Cemri et al., the MAST taxonomy), Google/academic work on scaling agent systems (e.g., 'Towards a Science of Scaling Agent Systems'), and surveys comparing single-agent and multi-agent performance under equal compute. Record: the task properties linked to gains or losses (e.g., how parallel the task is, the tool count, how strong the base model is), the measured failure rates, the measured coordination overhead in tokens, any rules of thumb with numbers, the authors and the dates. Note where these findings conflict with vendor claims.

- Kim et al. (Google Research/MIT/DeepMind), 'Towards a Science of Scaling Agent Systems', arXiv v3 of 8 Apr 2026, ran 260 configurations on six agentic benchmarks with three LLM families. Tools, prompts and compute were held equal. Against a single agent on the same model, the relative change ran from +80.8% to -70.0% depending on the task.
  - <https://arxiv.org/abs/2512.08296>
  - "Relative performance change compared to single-agent baseline ranges from +80.8% on decomposable financial reasoning to -70.0% on sequential planning, demonstrating that architecture-task alignment determines collaborative success."
- In Kim et al. (arXiv v3, 2026), the mean multi-agent change across all six benchmarks and architectures was about zero (-0.3%, 95% CI -58.7% to +77.2%). Multi-agent systems gave no gain overall, only gains in some domains.
  - <https://arxiv.org/html/2512.08296v3>
  - "Aggregating across all six benchmarks and architectures, the overall mean MAS improvement is −0.3-0.3%"
- Per benchmark in Kim et al.: multi-agent setups gained a lot on the decomposable Finance Agent task (Centralized +80.8%, 0.631 vs 0.349 for the single agent). Every multi-agent variant lost on the sequential PlanCraft planning task (-39% to -70%). The authors explain this by whether the task splits into parallel information streams.
  - <https://arxiv.org/html/2512.08296v3>
  - "coordination overhead becomes counterproductive when coordination complexity exceeds task complexity (PlanCraft), but provides substantial gains when tasks naturally decompose into parallel information streams (Finance Agent)."
- Kim et al. found small or no gains on web browsing and coding. On BrowseComp-Plus, Decentralized gained +9.2% and Centralized +0.2%. On SWE-bench Verified, every multi-agent architecture was slightly worse than the single agent (Hybrid -2.1% to Independent -14.9%; single-agent mean 0.522). The authors tie this to single-agent baselines above 45%. SWE-bench and Terminal-Bench used only 20-instance subsets.
  - <https://arxiv.org/html/2512.08296v3>
  - "This is consistent with the capability-saturation threshold: most models achieve single-agent baselines above 45%, leaving limited room for coordination gains."
- Coordination overhead measured by Kim et al. (Table 5, 2026; reasoning tokens matched at a mean of 4,800 per trial): 58% extra for Independent, 263% for Decentralized, 285% for Centralized and 515% for Hybrid. That is 1.6–6.2x the single-agent budget. In the same table, success per 1K tokens was 67.7 for the single agent against 13.6–42.4 for the multi-agent variants.
  - <https://arxiv.org/html/2512.08296v3>
  - "Multi-agent architectures incur substantial overhead: independent (58%), centralized (285%), decentralized (263%), and hybrid (515%), representing 1.6–6.2"
- Kim et al. found that the number of turns grows super-linearly with agent count (exponent 1.724). Hybrid systems needed 6.2x as many turns as the single agent (44.3 vs 7.2). Their rule of thumb is that under a fixed budget, coordination swamps reasoning beyond 3–4 agents.
  - <https://arxiv.org/html/2512.08296v3>
  - "The implication is clear: under fixed computational budgets, per-agent reasoning capacity becomes prohibitively thin beyond 3–4 agents, creating a hard resource ceiling where communication cost dominates reasoning capability."
- The peer-reviewed version of Kim et al. (Nature Machine Intelligence, published 24 July 2026) gives a ~45% rule of thumb. If the single agent already scores above about 45%, extra agents give zero or negative gains. This rule predicted the sign of the gain in 94% of 16 SWE-bench Verified and Terminal-Bench configurations. The authors present it as a selection rule, not a universal law.
  - <https://www.nature.com/articles/s42256-026-01268-y>
  - "baselines above approximately 45% predict zero-to-negative multi-agent gains, and in an additional validation analysis the rule matches the sign of the multi-agent gain in 94% of 16 SWE-bench Verified and Terminal-Bench model"
- The Nature Machine Intelligence version (July 2026) weakens a claim from the arXiv preprint. The tool-coordination trade-off (tool-heavy tasks suffering from multi-agent overhead) is reported only as a directional pattern, because it does not survive cluster-robust correction. In the arXiv v3 it was stated as significant (β=-0.096, p=0.002).
  - <https://www.nature.com/articles/s42256-026-01268-y>
  - "three additional patterns are directionally consistent across all six benchmarks but do not survive cluster-robust correction at α = 0.05: a tool-coordination trade-off where tool-heavy workflows incur higher coordination overhead"
- Error amplification at the trace level, from Kim et al. (Nature Machine Intelligence, 2026): independent agents with no verification amplify errors 17.2x, against 4.4x for centralized orchestration with a validation bottleneck.
  - <https://www.nature.com/articles/s42256-026-01268-y>
  - "A trace-level analysis ranks the four MAS variants consistently, from independent (amplification 17.2×) to centralized (4.4×), illustrating that validation bottlenecks intercept errors before aggregation."
- Cemri et al. (UC Berkeley), 'Why Do Multi-Agent LLM Systems Fail?' (MAST), arXiv v3 of 26 Oct 2025, NeurIPS 2025 Datasets & Benchmarks track. Across 1,642 annotated traces, 7 popular open-source multi-agent frameworks (e.g., ChatDev, MetaGPT, AG2, Magentic-One) failed on 41% to 86.7% of tasks. Most runs used GPT-4o or Claude 3.7 Sonnet.
  - <https://arxiv.org/html/2503.13657v3>
  - "Our empirical analysis reveals 41% to 86.7% failure rate on 7 state-of-the-art (SOTA) open-source MAS detailed in Figure 5 (Appendix B)."
- How often MAST system-design failures occur (Cemri et al., 2025): step repetition 15.7%, failure to recognise task completion 12.4%, disobeying task specification 11.8%. Inter-agent misalignment includes a mismatch between reasoning and action at 13.2%. Verification failures: incorrect verification 9.1%, missing or incomplete verification 8.2%, premature termination 6.2%.
  - <https://arxiv.org/html/2503.13657v3>
  - "These include failing to follow task requirements (FM-1.1, 11.8%) or agent roles (FM-1.2, 1.5%), step repetitions (FM-1.3, 15.7%), context loss (FM-1.4, 2.80%), or not recognizing task completion (FM-1.5, 12.4%)."
- Cemri et al. (2025) report that changing the system design while keeping the same model helped, but only partly. Better role specification gave +9.4% for ChatDev, and a high-level verification step gave at most +15.6%. Task completion rates still stayed low.
  - <https://arxiv.org/html/2503.13657v3>
  - "With the same underlying model, we achieve max improvements of 15.6%. This highlights that MAS failures can be address with better system designs."
- Tran & Kiela (Stanford), arXiv 2604.02460 v2, April 2026, held thinking tokens equal on multi-hop QA (FRAMES, MuSiQue 4-hop) with Qwen3-30B, DeepSeek-R1-Distill-Llama-70B and Gemini 2.5 Flash/Pro. A single agent matched or beat five multi-agent architectures (Sequential, Subtask-parallel, Parallel-roles, Debate, Ensemble) at every budget except 100 tokens, and used fewer thinking tokens.
  - <https://arxiv.org/html/2604.02460v2>
  - "Across model families and datasets, SAS is the best-performing system or statistically indistinguishable from the best for all budgets except the lowest one (100 tokens), in which case the model does not produce a useful reasoning trace at all"
- Tran & Kiela (2026) found the boundary of the single-agent advantage. When they corrupted the context heavily (masking or substitution at α=0.7), the Sequential multi-agent pipeline beat the single agent. They also found that API budget-control artifacts in Gemini 2.5 and benchmark weaknesses can inflate apparent multi-agent gains.
  - <https://arxiv.org/html/2604.02460v2>
  - "these results suggest that MAS is most helpful not simply when context is longer, but when it becomes harder for a single reasoning trajectory to distinguish relevant from misleading information."
- Gao et al. (UIUC), arXiv 2505.18286, May 2025, re-ran framework papers' own setups on Gemini-2.0-Flash. The multi-agent gain shrank as models got stronger: MetaGPT-HumanEval went from +10.7% (ChatGPT) to +3.0%, SelfCol-MBPP from +16.0% to +1.2%, and MathDebate-GSM8K from +9% to +0.8%. AIME was an exception where the multi-agent setup kept winning.
  - <https://arxiv.org/html/2505.18286v1>
  - "As shown in Table 2, MAS fails to maintain its advantage over the SAS, and the accuracy improvement diminishes from 10% to 3%. Such a drop is consistent among tasks and frameworks."
- Gao et al. (2025) measured the token cost: multi-agent systems used 4–220x more input (prefill) tokens than a single agent across datasets (220x on AIME, 34.7x on GSM8K). Even with perfect context reuse, they needed 2–12x more output (decode) tokens.
  - <https://arxiv.org/html/2505.18286v1>
  - "Even assuming perfect context reuse where we directly reuse upstream outputs as downstream inputs without repeating the prefill phase, MAS still requires 2–12"
- An evidence synthesis by Sajjadi Mohammadabadi (Univ. of Nevada, Reno), arXiv 2611.17610 of 13 Nov 2026, single author, not peer reviewed. It pooled 9 studies and 516 multi-agent configurations. Against baselines matched on samples or budget, multi-agent systems averaged -0.042 accuracy and were at or below the baseline in 74% of 474 contrasts. The author argues that gains require partitioned evidence, external verification, or error diversity across models.
  - <https://arxiv.org/html/2611.17610>
  - "Multi-agent accuracy equals or falls below the baseline in 74% of these comparable contrasts, and study means are nonpositive in almost all evaluated studies."
- Independent studies of multi-agent debate from 2025. Zhang et al. (arXiv 2502.08788, v3 June 2025) tested 5 debate methods on 9 benchmarks with 4 models. Debate often failed to beat chain-of-thought or self-consistency while using more compute. Choi, Zhu & Li (NeurIPS 2025 Spotlight) found that majority voting alone explains most debate gains.
  - <https://arxiv.org/abs/2502.08788>
  - "our findings reveal that MAD often fail to outperform simple single-agent baselines such as Chain-of-Thought and Self-Consistency, even when consuming significantly more inference-time computation."
- Counter-evidence: Wunderlich et al. (arXiv 2605.01566, May 2026; ACL 2026 Student Research Workshop) swept compute budgets on MMLU-Pro and BBH. At equal compute, debate beat self-consistency by 1.3 points and mixture-of-agents by 2.7 points. Self-consistency saturated earlier, and the multi-agent gains held on harder tasks.
  - <https://arxiv.org/abs/2605.01566>
  - "With an equal computing budget, debate and mixture-of-agents outperform self-consistency by 1.3% and 2.7% points, respectively. While self-consistency saturates earlier, multi-agent gains persist, particularly on more complicated tasks."
- Vendor claim: Anthropic (engineering blog, 13 June 2025) reports that its multi-agent Research system beat a single Claude Opus 4 agent by 90.2% on an internal eval. The comparison was not on the same model (Opus 4 lead plus Sonnet 4 subagents) and was not compute-matched. Anthropic itself says token usage explains 80% of BrowseComp variance and that multi-agent systems use about 15x the tokens of chat. This fits the independent finding that gains track compute.
  - <https://www.anthropic.com/research/multi-agent-research-system>
  - "We found that a multi-agent system with Claude Opus 4 as the lead agent and Claude Sonnet 4 subagents outperformed single-agent Claude Opus 4 by 90.2% on our internal research eval."

**Gaps**

- No independent, compute-matched replication of Anthropic's 90.2% research-eval claim was found. That claim compares a mixed Opus 4 + Sonnet 4 system with a single Opus 4 and does not hold compute equal, so it cannot be read as a same-model, equal-compute result.
- Kim et al. come from Google Research, DeepMind and MIT, so they are vendor-affiliated, though not promoting a product. MAS-Orchestra (Ke et al., ICML 2026, arXiv 2601.14652) comes from Salesforce authors and reports that gains depend on task structure, verification and orchestrator/subagent capability. Only its abstract was read; its MASBENCH numbers were not.
- Studies define 'equal compute' in different ways: matched maximum iterations (Kim et al.), matched thinking tokens (Tran & Kiela), matched sample count, or Pareto sweeps (Wunderlich et al.). Results are therefore not strictly comparable. Wunderlich et al. find a positive multi-agent effect at equal compute on MMLU-Pro and BBH, while Tran & Kiela and the Nov 2026 synthesis find null or negative effects. Nothing settles this beyond differences in task and benchmark.
- Kim et al.'s arXiv v3 calls the tool-count trade-off significant (p=0.002) and uses the 45% threshold as a decision boundary. The Nature version (July 2026) demotes the tool trade-off to directional only and says the baseline-by-team-size interaction does not survive cluster-robust correction. The 45% threshold rests on a thin base: 94% sign accuracy on only 16 configurations.
- MAST failure rates (41–86.7%) come from 2024–2025 open-source frameworks (ChatDev, MetaGPT, AG2, etc.), mostly on GPT-4o or Claude 3.7 Sonnet. They are not compared with failure rates of a single agent on the same tasks, so they do not show that multi-agent systems fail more than single agents. A search snippet said an ICLR listing describes 18 modes in 4 categories, but that page was not verified.
- The evidence synthesis (arXiv 2611.17610, Nov 2026) is a single-author preprint pooling only 9 studies. It cites further studies (Ferreira et al., 23 models; Bertalanič & Fortuna, 2.1–3.4x tokens for consensus; Nguyen et al., self-consistency ≥ debate in 93% of settings) whose primary pages were not read.
- Little controlled evidence exists for coding agents. Kim et al.'s SWE-bench Verified and Terminal-Bench results use 20-instance subsets, and no compute-matched multi-agent vs single-agent study of production coding agents was found.
- Token-cost figures differ in kind. Anthropic's 15x is relative to chat, not to a single agent. Kim et al.'s 58–515% is measured in turns or messages under matched reasoning tokens. Gao et al.'s 4–220x is prefill tokens on 2024-era frameworks. No single cross-study figure for the cost of the gain was found.
