## Report A

| # | Claim | Cited source | Finding | Primary source |
|---|---|---|---|---|
| 1 | Opus 4 lead with Sonnet 4 subagents beat a single Opus 4 agent by 90.2% on an internal eval | https://www.anthropic.com/engineering/multi-agent-research-system | supported | |
| 2 | Agents use about 4× chat tokens and multi-agent systems about 15×; token usage explains 80% of BrowseComp variance, and three factors explain 95% | same | supported | |
| 3 | Fits "heavy parallelization"; most coding tasks are a poor fit | same | supported | |
| 4 | Du et al.: 3 agents, 2 rounds; GSM8K 77.0→85.0, arithmetic 67.0→81.8, MMLU 63.9→71.1, biographies 66.0→73.8 | https://arxiv.org/html/2305.14325 | supported | |
| 5 | MetaGPT: HumanEval 85.9%, MBPP 87.7%; cites GPT-4 at 67%; 24.6k–31.3k tokens vs 19.3k for ChatDev | https://arxiv.org/html/2308.00352v7 | supported | |
| 6 | Cognition: parallel subagents are "fragile"; recommends single-threaded agents with context compression; gives no numbers | https://cognition.com/blog/dont-build-multi-agents | supported | |
| 7 | Kim et al.: 180 configurations, 4 benchmarks, mean −3.5% (CI −18.6% to +25.7%, SD 45) | https://arxiv.org/html/2512.08296v2 | supported | |
| 8 | Finance-Agent best +80.8% (centralized), worst +73.1% (hybrid) | same | not supported | |
| 9 | Token overhead 58/263/285/515%; turns 7.2 vs 27.7 and 44.3; efficiency 0.466 falls to 0.074 | same | supported | |
| 10 | 45% threshold; error amplification 17.2× vs 4.4×, not significant after controls; 87% of held-out configurations predicted | same | supported | |
| 11 | Tran & Kiela: at equal thinking-token budget, a single agent matches or beats multi-agent on multi-hop reasoning; Gemini 2.5 budget artifacts | https://arxiv.org/abs/2604.02460 | supported | |
| 12 | Jwalapuram et al.: automatic multi-agent systems "consistently underperform" CoT-SC at up to 10× cost; NeurIPS 2026 poster | https://arxiv.org/abs/2606.13003 ; https://neurips.cc/virtual/2026/poster/139826 | supported | |
| 13 | Zhang et al.: 5 methods, 9 benchmarks, 4 models; no debate method wins more than 20% of 36 scenarios against CoT | https://arxiv.org/html/2502.08788v3 | supported (the abstract states the general claim; the 20%/36 figure is in Figure 1 of the paper, and WebFetch did not show it) | https://arxiv.org/pdf/2502.08788 |
| 14 | Choi et al. (NeurIPS 2025): across 7 benchmarks, majority voting explains most of debate's gain | https://arxiv.org/abs/2508.17536v1 | supported (the venue is not on the arXiv page; neurips.cc confirms it) | https://neurips.cc/virtual/2025/poster/116557 |
| 15 | Cemri et al.: over 1,600 traces, 7 frameworks, 41–86.7% failure rates, 14 failure modes (about 44/32/24%), ChatDev fixes +9.4 and +15.6 | https://arxiv.org/html/2503.13657 | supported | |

8 — In v2, hybrid scores +73.1%, but it is not the lowest. The Figure 2 caption gives a range of "+57 to 81%" across the multi-agent variants, so the worst is independent at about +57%. v3 says the same: "+57% to +80.8%".

## Report B

| # | Claim | Cited source | Finding | Primary source |
|---|---|---|---|---|
| 1 | +90.2% (Opus 4 + Sonnet 4 vs Opus 4); ~15× chat tokens; "work mainly because they help spend enough tokens"; 80% of variance from tokens | https://www.anthropic.com/engineering/multi-agent-research-system | supported | |
| 2 | Anthropic guide (Jan 2026): 3–10× tokens vs single agent; better single-agent prompting matched multi-agent; coding subagents spent more tokens on coordination than on work | https://claude.com/resources/articles/building-multi-agent-systems-when-and-how-to-use-them | supported | |
| 3 | Red Team (Aug 2026), Mythos Preview: swarm found 266 vs 21 vulnerabilities, using 27M vs 6.5M tokens | https://www.anthropic.com/research/multiagent-systems | supported | |
| 4 | ChatDev: quality 0.3953 vs 0.1419; ~22,949 vs 7,182 tokens; ChatGPT-3.5 on SRDD | https://arxiv.org/html/2307.07924v5 | supported | |
| 5 | Huang et al.: debate 83.2% at 6 responses; self-consistency 85.3% at 6 and 88.2% at 9 | https://arxiv.org/html/2310.01798v2 | supported | |
| 6 | Choi et al.: voting 0.7691, best debate 0.7377, single agent 0.7205 (Qwen2.5-7B) | https://arxiv.org/html/2508.17536v1 | supported | |
| 7 | Ferreira et al.: 23 small models; debate +3–7 over a single call; ties or loses to self-consistency at 3.4× tokens and 1.6× wall-clock | https://arxiv.org/abs/2609.35875 | supported | |
| 8 | Wunderlich et al.: on MMLU-Pro with Llama 3.1 70B, debate +1.3 and MoA +2.7 over self-consistency at comparable compute | https://arxiv.org/html/2605.01566v1 | supported | |
| 9 | Synthesis: single author; 516 configurations from 9 studies; −0.042 vs matched baselines; multi-agent not ahead in 74% of contrasts | https://arxiv.org/html/2611.17610 | supported | |
| 10 | Gao et al.: Gemini-2.0-Flash; edge shrinks from ~10% to ~3%; ~80% ties; AIME a consistent win; 4–220× input and 2–12× output tokens | https://arxiv.org/html/2505.18286v1 | supported (the ~3% is for one setup; the others fell to 1.2% and 0.8%) | |
| 11 | Nature MI: SWE-bench Verified −1.3% to −12.8% for every architecture; Terminal-Bench +6.0 and −20.0; 20 tasks per cell; 1.6–6.2× turns; rule matched the sign in 94% of 16 configs | https://www.nature.com/articles/s42256-026-01268-y | supported (it loaded only after a cookie redirect) | |
| 12 | Kim v3: six benchmarks, mean −0.3% (CI −58.7% to +77.2%); BrowseComp-Plus 0.347 vs 0.318; Finance 0.631 vs 0.349 | https://arxiv.org/html/2512.08296v3 | supported | |
| 13 | Successes per 1K tokens: 67.7 for single vs 13.6–23.9 for multi-agent | same | not supported | |
| 14 | WideSearch (o3): multi-agent 5.1% success and F1 57.3 vs 4.5% and 52.6; about 2–3× the searches and browses; no token counts | https://arxiv.org/html/2508.07999v1 | supported | |
| 15 | Vals: Opus 4.8 scores 88.60% in mini-SWE-agent ($1.92) vs 85.80% in Claude Code ($0.67); updated 9/1/2026; archived as saturated; subagent use not stated | https://www.vals.ai/benchmarks/swebench | supported | |

13 — The multi-agent range in v3 is 13.6 (hybrid) to 42.4 (independent). Decentralized is 23.9 and centralized 21.5, so the upper end of 23.9 leaves out the independent design.

## Contradictions between the reports

| Topic | What each report says | Which is right | Primary source |
|---|---|---|---|
| Kim et al.: size and overall mean | A: 180 configurations, 4 benchmarks, mean −3.5% (CI −18.6% to +25.7%). B: six benchmarks, mean −0.3% (CI −58.7% to +77.2%). | Each matches the arXiv version it cites (A uses v2, B uses v3). The published Nature MI version reports 260 configurations, six benchmarks and a mean of 0.0% (CI −58.7% to 77.2%), so A's figures come from a superseded preprint. B's −0.3% matches v3 but not the published mean. | https://www.nature.com/articles/s42256-026-01268-y ; https://arxiv.org/html/2512.08296v3 |
| Finance-Agent: lowest multi-agent gain | A: worst is +73.1% (hybrid). B: +57% to +80.8% across all architectures. | B is right. v2's own Figure 2 caption says "+57 to 81%", with independent the lowest, and v3 says the same. | https://arxiv.org/html/2512.08296v2 ; https://arxiv.org/html/2512.08296v3 |
