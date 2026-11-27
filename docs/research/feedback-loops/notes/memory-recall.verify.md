# Fact check: memory-recall.md

Checked 2026-11-26 against the arXiv abstract pages, the arXiv HTML full texts where they exist, one PDF, and the vendor docs page. Verdicts: confirmed, wrong, unsupported, overstated.

## Claims

### 1. Reflexion: 91% pass@1 on HumanEval vs 80% for GPT-4
- Verdict: confirmed.
- The abstract gives both figures. The 80% is the earlier GPT-4 result that Reflexion is compared against, not a run of the same agent without reflection.
- Source: https://arxiv.org/abs/2303.11366

### 2. Reflexion: +22% absolute on AlfWorld (cited as "per abstract summary")
- Verdict: confirmed in figure, wrong in source.
- The abstract gives no AlfWorld number. The paper's introduction says "an absolute 22% in 12 iterative learning steps". Section 4.1: ReAct + Reflexion solves 130 of 134 tasks. HotPotQA: +20% in the introduction, +14% in the CoT (GT) setting of section 4.2.
- The note leaves out a negative result in the same paper: on WebShop the runs were stopped after four trials with no improvement, and the authors conclude Reflexion "is unable to solve tasks that require a significant amount of diversity and exploration" (Appendix B.1). Memory is also a sliding window with a fixed maximum.
- Source: https://arxiv.org/html/2303.11366

### 3. Dynamic Cheatsheet: Claude +9% GPQA-Diamond and +8% MMLU-Pro ("absolute vs relative not stated"); AIME "more than doubled"; Game of 24 10% to 99%; "sample sizes not stated"
- Verdict: overstated (by omission). The figures are right, but the note says the sample sizes are unknown, and they are in the paper.
- The gains are absolute points. GPQA-Diamond: 59.6% to 68.7% (Claude 3.5 Sonnet, DC-RS). The "MMLU-Pro +8%" is only the Physics subset: 74.0% to 82.0%. It is not all of MMLU-Pro.
- AIME 2024: 23.3% to 50.0% (DC-Cu), on 30 questions. AIME 2025: 6.7% to 36.7%, on 30 questions. A one-question change is 3.3 points. Game of 24: 100 examples. GPQA-Diamond: 198 questions.
- Negative result the note misses: GPT-4o-mini gains little or loses. AIME 2024 drops from 16.7% to 13.3%, and GPQA-Diamond drops from 34.3% to 32.3% under DC-RS. The authors say smaller models "benefit from DC in limited amounts".
- Source: https://arxiv.org/html/2504.07952

### 4. ACE: +10.6% on agents (AppWorld), +8.6% on finance; "no figures" for latency and cost; "no baselines named"; "sample sizes not stated"
- Verdict: the headline figures are confirmed. The rest is overstated by omission: the full text gives the baselines and the cost figures.
- Base: ReAct on DeepSeek-V3.1, AppWorld average 42.4. Baselines: ICL 46.0, GEPA 46.4, Dynamic Cheatsheet 51.9. ACE 59.4 with ground-truth labels, 59.5 without them.
- Finance, offline: 81.9 with ground-truth labels, 77.1 without them. Online without labels: FiNER drops 3.4 points. The paper says ACE and DC "may degrade" when reliable feedback is absent.
- Stated limitation: "A limitation of ACE is its reliance on a reasonably strong Reflector". When the Reflector extracts nothing useful, the context "may become noisy or even harmful".
- Cost: offline AppWorld latency is 82.3% lower and there are 75.1% fewer rollouts than with GEPA. FiNER latency is 91.5% lower than with DC. The average latency reduction is 86.9%.
- Curator: the paper describes "delta entries" merged by non-LLM logic, plus a grow-and-refine step with in-place counter updates and embedding-based deduplication. The named ADD/UPDATE/REMOVE operations are not in the paper text. This also contradicts the note's claim that "no system surveyed clearly" deduplicates beyond ExpeL: ACE deduplicates with embeddings.
- Source: https://arxiv.org/html/2510.04618

### 5. AWM: "Exact numbers were not retrieved ... not stated here"
- Verdict: unsupported gap. The numbers are in the abstract.
- The success rate is 24.6% higher on Mind2Web and 51.1% higher on WebArena (relative), with fewer steps on WebArena. Online AWM's lead over the baselines grows from 8.9 to 14.0 absolute points as the gap between training and test grows. The benchmarks hold 1000+ tasks in 200+ domains.
- Source: https://arxiv.org/abs/2409.07429

### 6. Voyager: 3.3x items, 2.3x distance, 15.3x milestones; "NeurIPS 2023"; the NeurIPS listing says 3.1x
- Verdict: the numbers are confirmed. The venue is overstated.
- The NeurIPS 2023 listing is a spotlight at the Agent Learning in Open-Endedness workshop, not a main-conference paper. The workshop version's abstract says 3.1x, which explains the mismatch.
- Sources: https://arxiv.org/abs/2305.16291 ; https://neurips.cc/virtual/2023/79179

### 7. Generative Agents: threshold 150, 100 recent memories, ablation numbers "not retrieved"
- Verdict: confirmed. The numbers can be found.
- Controlled evaluation, TrueSkill mu, with 100 Prolific raters ranking 25 agents: full architecture 29.89, no reflection 26.88, no reflection or planning 25.64, crowdworker human 22.95, no memory, planning or reflection 21.21.
- This is the only ablation in the note judged by human raters. It measures believability, not task success.
- Source: https://arxiv.org/html/2304.03442

### 8. Mem0: 26% relative LLM-judge gain over OpenAI, 91% lower p95 latency, >90% token savings, graph about 2% better
- Verdict: confirmed as the authors' own claims.
- The results are disputed. Zep published a rebuttal saying Mem0 evaluated Zep wrongly and that Zep beats Mem0 on LoCoMo. Mem0 published a counter-rebuttal. Third-party audits question LoCoMo itself, for example its answer key, and note that full-context baselines score about 73%. Treat the numbers as vendor claims in a dispute that is not settled.
- Sources: https://arxiv.org/abs/2504.19413 ; https://blog.getzep.com/lies-damn-lies-statistics-is-mem0-really-sota-in-agent-memory/

### 9. FAMA / Memora: four LLMs, six memory agents, invalid-memory reuse, marginal gains; "LoCoMo and LongMemEval barely test updates"
- Verdict: mostly confirmed. The benchmark claim is unsupported by the abstract.
- 4 LLMs and 6 memory agents, "frequent reuse of invalid memories", and "marginal improvements" are in the abstract (ACL 2026 Findings). The abstract criticizes existing benchmarks in general. It does not name LoCoMo or LongMemEval.
- Source: https://arxiv.org/abs/2604.20006

### 10. STALE: 400 scenarios, best model 55.2%, outdated assumptions accepted
- Verdict: confirmed. The full scale adds 1,200 queries, over 100 topics and contexts up to 150K tokens.
- Source: https://arxiv.org/abs/2605.06527

### 11. "Useful Memories Become Faulty": utility rises then falls, can fall below no-memory; keep raw episodes, gate consolidation
- Verdict: confirmed. This is the strongest negative result in the note, and the abstract has numbers the note leaves out.
- GPT-5.4 fails 54% of the ARC-AGI problems it had solved without memory, even when it consolidates from ground-truth solutions. An episodic-only control (raw trajectories) stays competitive with every consolidator tested. In ARC-AGI Stream, agents that keep raw episodes by default reach double the accuracy of agents forced to consolidate.
- Source: https://arxiv.org/abs/2605.12978

### 12. "When Does Memory Help?": acted on the latest value in 30 of 55 hard-tier episodes; better retrieval barely changed it; "Sept 2026"
- Verdict: confirmed (section 5.4). The date is wrong: v1 was submitted 26 Jul 2026.
- Ignore rate 0.45 (0.53 in the first generation). Keyword to embedding retrieval gives +0.10 to +0.25 on the hard tier, but "the hard-tier collapse persists". Update-on-write stores, including plain LLM summarization, stay at 0.70 to 1.00 on updated facts. The hybrid is worse than the fact store alone. Swapping the implementation moves task success by up to 60 points. Scale: 23,440 episodes.
- This supports the note's inference that the write path matters more than retrieval. Note that it partly cuts against claim 11: here LLM summarization on write works well for updated facts.
- Source: https://arxiv.org/pdf/2609.05441

### 13. MemEvoBench: "substantial safety degradation"; static prompt defenses insufficient
- Verdict: the defense claim is confirmed. "Substantial degradation" is unsupported by the abstract, which gives no figures. Scale: 7 domains, 36 risk types and 20 Agent-SafetyBench environments.
- Source: https://arxiv.org/abs/2604.15774

### 14. Claude Code memory: context, not enforced; PreToolUse for blocking; location, switches and the 200-line advice "unverified"
- Verdict: confirmed. The parts marked unverified are now verified on the official page.
- Quote: "They aren't enforced configuration. To block an action regardless of what Claude decides, use a PreToolUse hook."
- The official docs say: "target under 200 lines per CLAUDE.md file". Auto memory lives in `~/.claude/projects/<project>/memory/`. Only the first 200 lines or 25KB of `MEMORY.md` load at session start. It turns off with `autoMemoryEnabled: false` or `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`. Claude Code reads AGENTS.md directly from v2.1.281.
- Source: https://code.claude.com/docs/en/memory

## Cross-cutting correction

The note says "None of the above evaluates learning from noisy human ratings or free-text corrections." That is true of the systems it lists. It is false of the field: see MemPrompt and PRELUDE/CIPHER below. Both store human feedback, or simulated human feedback, in memory and retrieve it later. The note leaves out the one research line that matches the question.

## Missing

- **MemPrompt** (Madaan et al., EMNLP 2022, arXiv 2201.06009). This is memory of user feedback on cases where the model misunderstood the user. Feedback from similar past queries is retrieved and added to the prompt, with no retraining. A simulated user raises GPT-3 accuracy on 4 tasks (the abstract gives no numbers). It is the closest prior work to "a human correction becomes a better future run". https://arxiv.org/abs/2201.06009
- **PRELUDE / CIPHER** (Gao et al., arXiv 2404.15269, 2024). The system learns a latent user preference from the user's edits of agent output. CIPHER infers a preference description per edit, retrieves the k nearest past contexts and aggregates their preferences into the prompt. It reaches the lowest edit-distance cost among the baselines at small query overhead, with a GPT-4 simulated user on summarization and email writing. This is human feedback in the form of corrections, not task reward. https://arxiv.org/abs/2404.15269
- **Negative result: intrinsic self-correction** (Huang et al., ICLR 2024, arXiv 2310.01798). Without external feedback, LLMs fail to correct their reasoning, and performance sometimes gets worse. This bounds Reflexion-style loops: a reflection is only as good as its feedback signal. ACE's admission that it relies on a strong Reflector, and its results without labels, say the same. https://arxiv.org/abs/2310.01798
- **Negative result within Reflexion itself**: no improvement on WebShop (see claim 2). https://arxiv.org/html/2303.11366
- **Negative result within Dynamic Cheatsheet itself**: no gain or a loss for GPT-4o-mini (see claim 3). https://arxiv.org/html/2504.07952
- **Benchmark dispute over Mem0 and LoCoMo** (see claim 8). https://blog.getzep.com/lies-damn-lies-statistics-is-mem0-really-sota-in-agent-memory/
