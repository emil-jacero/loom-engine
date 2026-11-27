# Memory and recall of feedback injected into context

Scope: systems that store feedback, reflections or lessons and inject them into later runs' context. Coverage as of 2026-11-26. Dates are arXiv first-submission dates unless stated. Sources were checked with 2 full abstract fetches, 6 search summaries and 1 search on degradation; full PDFs and result tables were NOT read, so per-paper numbers below come from abstracts or search summaries and are marked as such. Systems not yet researched are listed under Gaps.

## Approaches that store reflections or lessons and inject them later

### Takeaway
Three families recur: (a) verbal self-reflection kept in an episodic buffer for retries on the same task (Reflexion), (b) cross-task insight or workflow stores distilled from many trajectories (ExpeL, AWM, Voyager, Dynamic Cheatsheet), and (c) curated, incremental "playbooks" that are edited by delta operations (ACE). Almost all of the measured gains come from benchmarks where a success signal (unit tests, environment reward, exact-match answer) is available without a human rater.

### Cited Findings
- **Reflexion (NeurIPS 2023; arXiv 2303.11366, March 2023).** Feedback is scalar or free-form, from the environment or self-generated. The agent writes a verbal reflection after each failed attempt and keeps it in an episodic memory buffer that is prepended to the next attempt; no weights change. Reported: 91% pass@1 on HumanEval vs 80% for GPT-4 (per abstract summary); +22% absolute on AlfWorld over strong baselines (per abstract summary). Authors note the method depends on the LLM's self-evaluation or heuristics and has no formal success guarantee.: [NeurIPS 2023 poster](https://neurips.cc/virtual/2023/poster/70114); [arXiv](https://arxiv.org/pdf/2303.11366); [code](https://github.com/noahshinn024/reflexion)
- **ExpeL (AAAI 2024; arXiv 2308.10144, first submitted 20 Aug 2023, v3 Dec 2024).** Gathers success and failure trajectories on training tasks into a pool, extracts natural-language insights, and at test time injects insights plus retrieved successful trajectories. Insight pool is edited with ADD, UPVOTE, DOWNVOTE, EDIT operations (per search summary; not verified in the paper text). Abstract claims "consistent enhancement" as experiences accumulate and some forward transfer from source tasks; the abstract gives no numbers. Experiments used closed API LLMs.: [arXiv abs](https://arxiv.org/abs/2308.10144); [AAAI](https://ojs.aaai.org/index.php/AAAI/article/view/29936)
- **Generative Agents (Park et al., arXiv 2304.03442, April 2023).** A natural-language memory stream scored on relevance, recency and importance. Reflections are triggered when the summed importance of recent events passes a threshold (150 in the authors' implementation); the model queries the 100 most recent memories and stores the reflection back in the stream with pointers to its sources. Reflections can reflect on reflections. Authors report that ablating reflection or planning makes agents less believable (qualitative/believability measure; exact numbers not retrieved).: [arXiv](https://arxiv.org/pdf/2304.03442)
- **Voyager (arXiv 2305.16291, May 2023; NeurIPS 2023).** Skill library of executable action programs, each indexed by an embedding of its description and retrieved for similar situations. Abstract reports 3.3x unique items, 2.3x distance, 15.3x faster tech-tree milestones vs prior SOTA. The NeurIPS listing gives 3.1x for items instead of 3.3x; the two sources disagree. Transfers to a new world on novel tasks. Compared against ReAct, Reflexion and AutoGPT in MineDojo.: [arXiv](https://arxiv.org/abs/2305.16291); [NeurIPS](https://neurips.cc/virtual/2023/79179)
- **Agent Workflow Memory (AWM; arXiv 2409.07429, 11 Sept 2024; ICML 2025).** An LM is prompted to extract common sub-routines from one or more past trajectories. Each workflow is a natural-language goal plus step sequence, stored separately. Works offline (induce from training data) or online (induce from test queries as they arrive). Evaluated on WebArena and Mind2Web; secondary summary reports higher success rate and fewer steps. Exact numbers were not retrieved from the paper and are not stated here.: [arXiv](https://arxiv.org/abs/2409.07429); [ICML](https://icml.cc/virtual/2025/poster/45496); [code](https://github.com/zorazrw/agent-workflow-memory)
- **Dynamic Cheatsheet (arXiv 2504.07952, 10 April 2025; EACL 2026).** Black-box LM with an external memory of concise heuristics and code snippets curated at test time from its own successes and failures; no labels or human feedback needed (per abstract). Retrieval by cosine similarity to the current query over past inputs (per search summary). Reported (abstract): Claude 3.5 Sonnet accuracy on AIME "more than doubled"; GPT-4o Game of 24 success from about 10% to 99% after reusing a Python solution; Balancing equations near-perfect with recalled code vs baselines "stagnated around 50%"; Claude +9% GPQA-Diamond and +8% MMLU-Pro (absolute vs relative not stated). Abstract names no sample sizes, variance or limitations.: [arXiv abs](https://arxiv.org/abs/2504.07952); [EACL](https://aclanthology.org/2026.eacl-long.333); [code](https://github.com/Bridge00/dynamic-cheatsheet)
- **ACE, Agentic Context Engineering (arXiv 2510.04618, first submitted 6 Oct 2025; v2 29 Jan 2026; v3 29 Mar 2026; ICLR 2026).** Generator, Reflector and Curator roles. The paper's stated failure modes are brevity bias (summaries drop detail) and context collapse (repeated full rewrites erode content). Curator applies incremental delta operations to bullets rather than rewriting the playbook (the ADD/UPDATE/REMOVE detail is from a secondary blog, not verified in the paper). Abstract claims +10.6% on agent benchmarks (AppWorld) and +8.6% on finance; claims it matches the top production-level agent on the AppWorld leaderboard overall and surpasses it on test-challenge, using a smaller open-source model. Claims lower adaptation latency and rollout cost but gives no figures. Works offline (system prompts) and online (agent memory), without labeled supervision, using execution feedback. Abstract names no baselines beyond "strong baselines"; sample sizes not stated.: [arXiv abs](https://arxiv.org/abs/2510.04618); [code](https://github.com/ace-agent/ace)
- **A-MEM (arXiv 2502.12110, Feb 2025; NeurIPS 2025).** Zettelkasten-style atomic notes with LLM-generated keywords, tags and context descriptions; new memories trigger link generation and rewrites of older notes. Authors claim gains across six foundation models and six metrics; numbers not retrieved. Code: [agiresearch/A-mem](https://github.com/agiresearch/A-mem).: [arXiv](https://arxiv.org/abs/2502.12110)
- **Mem0 (arXiv 2504.19413, 28 April 2025).** Extracts and consolidates facts from conversations into a store (the vector variant; Mem0g adds a graph). Evaluated on LOCOMO across single-hop, temporal, multi-hop and open-domain questions. Vendor-paper claims: beats listed memory systems on all four categories; 91% lower p95 latency and >90% token savings vs full-context; 26% relative LLM-as-judge improvement over OpenAI memory; graph variant about 2% overall above base. Note: this is the authors' own evaluation.: [arXiv](https://arxiv.org/abs/2504.19413)
- **Claude Code memory (vendor docs, [code.claude.com/docs/en/memory](https://code.claude.com/docs/en/memory)).** Two mechanisms: user-written CLAUDE.md files and Claude-written auto memory, both loaded at session start. The docs state these are context, not enforced configuration; blocking an action is pointed to a PreToolUse hook. Auto memory location and disable switches come from secondary sources (a third-party handbook) and must be checked against the official page. The "under 200 lines" advice comes from a LinkedIn post and is unverified. The current docs' statement on AGENTS.md support was inconsistent across cached versions.

### Inferences
- The lesson-storage unit differs: whole reflections (Reflexion, Generative Agents), trajectories plus extracted insights (ExpeL), executable code (Voyager, Dynamic Cheatsheet), workflows (AWM), bullets with deltas (ACE), atomic linked notes (A-MEM), extracted facts (Mem0).
- Most measured wins are on tasks with a machine-checkable success signal. None of the above (per abstracts read) evaluates learning from noisy human ratings or free-text corrections.

### Gaps
- Feedback type in these papers is mostly task success or environment reward, not user ratings, pairwise preferences or corrections. Not verified for every paper; full texts not read.
- ExpeL, AWM, A-MEM, Generative Agents ablations: numbers not retrieved.

## How a lesson is extracted, condensed, retrieved, deduplicated and expired

### Takeaway
Extraction is nearly always an LLM call over a trajectory (Reflexion, Generative Agents, AWM, ExpeL). Condensation is the main design choice: ACE and Dynamic Cheatsheet keep bullets or snippets rather than summaries to avoid collapse; Reflexion keeps the raw reflection text. Deduplication and expiry are the least documented area: ExpeL's UPVOTE/DOWNVOTE is the only explicit merge signal found, and no system surveyed clearly expires entries.

### Cited Findings
- ACE argues that full rewrites by an LLM erode detail over time ("context collapse") and proposes incremental curation (per abstract and the paper's stated motivation).: [arXiv](https://arxiv.org/abs/2510.04618)
- Dynamic Cheatsheet stores "concise, transferable snippets rather than entire transcripts" and retrieves by similarity to the current query (per abstract and search summary).: [arXiv](https://arxiv.org/abs/2504.07952)
- Generative Agents scores memories on relevance, recency and importance and triggers reflection on an importance-sum threshold (150 in the authors' code); reflections store pointers to their sources.: [arXiv](https://arxiv.org/pdf/2304.03442)
- Mem0 extracts and updates facts; A-MEM rewrites older notes when new links are created (per abstracts).: [Mem0](https://arxiv.org/abs/2504.19413); [A-MEM](https://arxiv.org/abs/2502.12110)
- SHIELDA's taxonomy proposes mitigations for outdated and misaligned memory reuse: attribute-based filtering and selective writing (cited via search summary).: [arXiv](https://arxiv.org/pdf/2508.07935)

### Inferences
- Expiry in the surveyed systems is mostly implicit (retrieval ranking, recency weighting in Generative Agents, or overwrite). None found that expires entries on a fixed rule and measures the effect.

### Gaps
- Deduplication and expiry rules for ExpeL, AWM and Reflexion buffers not verified from full text.

## Measured gains

### Takeaway
Reported gains are large on coding, math and embodied or web tasks with a checkable success signal, and smaller or unstated on memory-QA benchmarks. Almost all numbers are authors' own; no independent replication was found in this pass.

### Cited Findings
- Reflexion: HumanEval 91% vs 80% (GPT-4 baseline); AlfWorld +22% absolute (per abstract summary).: [NeurIPS](https://neurips.cc/virtual/2023/poster/70114)
- Dynamic Cheatsheet: GPQA-Diamond +9%, MMLU-Pro +8% (Claude); AIME more than doubled; Game of 24 10% to 99% (abstract). Sample sizes not stated.: [arXiv](https://arxiv.org/abs/2504.07952)
- ACE: +10.6% agents (AppWorld), +8.6% finance (abstract); no sample sizes or baselines named.: [arXiv](https://arxiv.org/abs/2510.04618)
- Voyager: 3.3x items (abstract) or 3.1x (NeurIPS listing), 2.3x distance, 15.3x milestones.: [arXiv](https://arxiv.org/abs/2305.16291)
- Mem0: 26% relative LLM-judge gain over OpenAI memory; 91% lower p95 latency vs full context; >90% token saving (authors' LOCOMO evaluation).: [arXiv](https://arxiv.org/abs/2504.19413)
- ExpeL: "consistent enhancement" as experiences accumulate; no numbers in abstract.: [arXiv](https://arxiv.org/abs/2308.10144)

### Inferences
- Gains reported for ACE and Dynamic Cheatsheet use the same authors' evaluation loop that also curates the memory, so they measure the whole loop, not memory alone. No ablation against a no-curation control was checked.

### Gaps
- No independent replication found for any of these numbers in this pass.
- Sample sizes, variance and significance tests not checked in any paper read.

## Pile-up, contradiction and degradation over time

### Takeaway
Recent (2025-2026) work reports that memory stores degrade when updated: stale facts are reused, consolidation can make useful memories worse than having no memory, and agents often ignore the newest fact even when it is retrieved. Evidence on feedback-derived lesson stores specifically (as opposed to fact stores) is thinner.

### Cited Findings
- FAMA / Memora (ACL Findings 2026; arXiv 2604.20006, April 2026): across four LLMs and six memory agents, frequent reuse of invalid memories and weak reconciliation of changing facts; memory agents give only marginal gains; LoCoMo and LongMemEval barely test updates.: [arXiv](https://arxiv.org/html/2604.20006v1); [ACL](https://aclanthology.org/2026.findings-acl.1337.pdf)
- STALE (arXiv 2605.06527, May 2026): 400 conflict scenarios; best model 55.2% overall accuracy; models accepted outdated assumptions in user queries.: [arXiv](https://arxiv.org/pdf/2605.06527)
- "Useful Memories Become Faulty When Continuously Updated by LLMs" (arXiv 2605.12978, May 2026; NeurIPS 2026 listing): LLM-consolidated memory first improves task utility, then degrades, sometimes below a no-memory baseline; authors attribute this to the consolidation step and recommend gating consolidation and keeping raw episodes.: [arXiv](https://arxiv.org/abs/2605.12978); [NeurIPS](https://neurips.cc/virtual/2026/174843)
- "When Does Memory Help?" (arXiv 2609.05441, Sept 2026): agent acted on the latest correct value in only 30 of 55 probe episodes on the hard tier; better retrieval barely changed that.: [arXiv](https://arxiv.org/pdf/2609.05441)
- MemEvoBench (arXiv 2604.15774, April 2026): substantial safety degradation under biased memory updates; static prompt defenses insufficient.: [alphaxiv](https://www.alphaxiv.org/abs/2604.15774)
- SHIELDA (arXiv 2508.07935, Aug 2025): taxonomy including "Outdated Memory" failure.: [arXiv](https://arxiv.org/pdf/2508.07935)
- ACE's own motivation (context collapse) describes the same degradation mechanism from the other side, under repeated full rewrites.: [arXiv](https://arxiv.org/abs/2510.04618)

### Inferences
- Retrieval quality is not the bottleneck for updates; the write or consolidation path is. This points to the write path (what gets stored and when it is rewritten) as the place where regressions enter.
- Pile-up without expiry is implied by the above, but no surveyed paper measured long-run pile-up on a feedback store directly.

### Gaps
- No longitudinal study found of a feedback-derived lesson store over many months.
- Preprints; peer-review status not checked beyond the listings shown.

## Attribution, regression control and rater overfitting

### Takeaway
Credit assignment in these systems is implicit: the LLM's own reflection or a success/failure label on the whole trajectory. None of the surveyed papers read measured per-step credit against a human rater, and rater overfitting was not studied. Regression control is mostly "keep the raw episode as evidence" (2605.12978) or gate writes (SHIELDA).

### Cited Findings
- Reflexion relies on the LLM's self-evaluation or heuristics and has no formal guarantee (authors' stated limitation).: [NeurIPS](https://neurips.cc/virtual/2023/poster/70114)
- 2605.12978 recommends gating consolidation and keeping raw episodes as evidence.: [arXiv](https://arxiv.org/abs/2605.12978)
- SHIELDA proposes selective writing and attribute-based filtering.: [arXiv](https://arxiv.org/pdf/2508.07935)
- Claude Code docs: memory is context, not enforced; hard blocks use a PreToolUse hook.: [docs](https://code.claude.com/docs/en/memory)

### Inferences
- The surveyed systems assign blame at trajectory level. Mapping a user complaint to the specific instruction that caused it (the credit-assignment question the user asked) is not solved in any system read.

### Gaps
- Per-step or per-rule credit assignment from user feedback: not found in this pass.
- Overfitting to one rater: not found in this pass.

## Gaps across the whole note
- Not yet researched: MemGPT/Letta, ChatGPT memory, Cursor rules and memories, Windsurf memories, Devin knowledge, GitHub Copilot custom instructions. Vendor product designs for these were not checked and are not described here.
- AWM, ExpeL, A-MEM and Generative Agents quantitative results were not read from full text.
- No independent (non-author) replication of any gain was found.
- Feedback types used by these systems beyond task success (human ratings, pairwise, corrections, free comments) are not established for any surveyed system.
