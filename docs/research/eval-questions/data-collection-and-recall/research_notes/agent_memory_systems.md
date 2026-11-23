# Agent Memory Systems: Collection, Storage, Condensation, Retrieval

Status as of 2026-11-18. Sources are mostly 2025-2026 papers, vendor docs and blogs. Several claims come from secondary summaries and are flagged as such. Projects not covered in depth (LangMem, Cognee, OpenAI memory, MemoRAG details, Letta sleep-time compute) have thin sourcing and are marked in Gaps.

## Write-time vs read-time extraction, storage model, and consolidation

### Takeaway
Most production systems (Mem0, Zep/Graphiti, Letta) extract structured facts with an LLM at write time and keep them in a store, while keeping or linking the raw episode. Retrieval then runs hybrid search over the derived store. Consolidation and conflict handling are the least settled part: the main approaches are LLM-judged ADD/UPDATE/DELETE/NOOP (Mem0 paper), temporal invalidation rather than deletion (Zep), and agent self-editing of tiers (Letta).

### Cited Findings
- Mem0 uses a two-phase pipeline, extraction and update. Extraction uses conversation summaries plus recent messages to pull salient memories; the update phase compares each candidate to similar existing memories and applies operations via tool calls — [Mem0 summary (themoonlight)](https://www.themoonlight.io/review/mem0-building-production-ready-ai-agents-with-scalable-long-term-memory). The arXiv abstract page confirms the paper (arXiv 2504.19413, submitted 2025-04-28) and its LoCoMo claims, but not the operation details — [arXiv 2504.19413](https://arxiv.org/abs/2504.19413).
- Mem0 paper abstract, LoCoMo, relative figures only: ~26% relative LLM-as-judge gain over OpenAI baseline; ~91% lower p95 latency and >90% token savings vs full-context — [arXiv 2504.19413](https://arxiv.org/abs/2504.19413). The abstract gives no absolute accuracies.
- Mem0g (graph variant) stores memories as directed labeled graphs; one blog says its update step adds a Conflict Detector and Update Resolver for contradictory nodes/edges — [Mem0 summary (Medium/Dev)](https://medium.com/@zeng.m.c22381/mem0-overall-architecture-and-principles-8edab6bc6dc4) (secondary; not verified against the paper). The abstract says Mem0g is ~2% better overall than base — [arXiv 2504.19413](https://arxiv.org/abs/2504.19413).
- One secondary source claims Mem0 v3.0 dropped the LLM-driven update step in favor of single-pass ADD-only extraction, with deletion left to explicit API calls — [gitconnected article](https://levelup.gitconnected.com/choosing-an-ai-agent-memory-layer-lessons-from-mem0s-evolution-from-fde-pov-8b1268fa8735). Single unverified source; check Mem0 docs before relying on it. If true, it is a notable reversal: write-time LLM consolidation was replaced by append-only storage.
- Zep/Graphiti has three subgraphs: an episode subgraph (raw messages/text/JSON kept as non-lossy source), a semantic entity subgraph (entities and fact edges), and a community subgraph (label-propagation clusters with summaries) — [Zep paper, arXiv 2501.13956](https://arxiv.org/html/2501.13956). Episodic edges link each episode to the entities extracted from it.
- Zep entity extraction uses the current message plus the last 4 messages, a Reflexion-style reflection step, and entity summaries. Entity resolution uses 1024-d name embeddings with cosine match plus full-text, followed by an LLM duplicate decision. Graph writes use predefined Cypher queries, not LLM-generated queries — [Zep paper](https://arxiv.org/html/2501.13956).
- Zep handles contradictions by invalidation, not deletion. An LLM compares a new edge with related existing edges; on temporal overlap, the old edge's invalid time is set to the new edge's valid time, and the paper says it "consistently prioritizes new information." Edges carry four timestamps: created/expired (transactional timeline T′) and valid/invalid (real-world timeline T) — [Zep paper](https://arxiv.org/html/2501.13956). The paper is bi-temporal; this is the main provenance-friendly conflict model in the set.
- Letta/MemGPT tiers: memory blocks (core memory, pinned in context, edited by agent tools such as memory_insert, memory_replace, memory_rethink); recall memory (full conversation log, searched via conversation_search); archival memory (vector-DB table, archival_memory_search/insert). The v2 agent type merges recall and archival tools — [Letta docs](https://docs.letta.com/guides/agents/architectures/memgpt), [Letta memory management](https://docs.letta.com/advanced/memory-management). Letta is the clearest example of agent self-editing memory: the model decides what to write into core memory.
- Cognee pipeline: add, cognify (LLM entity/relationship extraction via Instructor, chunking, summarization, writes to graph and vector stores), search, memify (feedback-driven edge re-weighting). Defaults: SQLite metadata, LanceDB vectors, Kuzu graph; Neo4j and others supported. Default search is GRAPH_COMPLETION — [Cognee CLAUDE.md/README mirrors on Glama](https://glama.ai/mcp/servers/@topoteretes/cognee/blob/01810275317f20714cbdf82f11a8b6bfc19377be/CLAUDE.md). These are project mirrors, not primary docs (docs.cognee.ai).
- LangMem has two modes: hot path (agent calls memory tools during the conversation via create_manage_memory_tool and create_search_memory_tool) and background (memories extracted and consolidated asynchronously) — [LangMem background quickstart](https://langchain-ai.github.io/langmem/background_quickstart), [overview summary](https://rywalker.com/research/langmem). The background API name is inconsistent across sources (create_memory_store_manager vs create_memory_manager); check the API reference.
- Claude Code memory is file-based: CLAUDE.md files (user at ~/.claude/CLAUDE.md, project-level in source control) are re-read from disk and re-injected after compaction; auto memory writes markdown notes under ~/.claude/projects/, with an index file loaded at session start and topic files loaded on demand — [Claude Code memory overview](https://rajiv.com/blog/2025/12/12/how-claude-memory-actually-works-and-why-claude-md-matters/), [auto memory guide](https://claudefa.st/blog/guide/mechanics/auto-memory). Sources disagree on the auto-load limit (200 lines or 25KB per one source); the auto-memory launch date (v2.1.59, Feb 2026) is from a single source. These are secondary; verify against Anthropic's docs.
- ChatGPT memory has two layers: saved memories (explicit, user-requested entries, always in context, deletable individually) and chat history reference (system-selected key information from past chats, not full transcripts). Deleting a chat does not delete a saved memory derived from it — [OpenAI help center](https://help.openai.com/en/articles/8590148-memory-faq%5D%5BSource), [reference saved memories](https://help.openai.com/en/articles/11146739-how-does-reference-saved-memories-work). Plan availability reports conflict; treat as 2025 state.
- A-MEM (NeurIPS 2025, arXiv 2502.12110) is Zettelkasten-style: each memory becomes a note with context description, keywords and tags, linked to related past notes, and adding a note can rewrite older notes' attributes ("memory evolution") — [NeurIPS 2025 listing](https://proceedings.neurips.cc/paper_files/paper/2025/hash/19909c36f51abc4856b4560aff3d36d6-Abstract-Conference.html), [arXiv summary](https://aitopics.org/doc/arxivorg:2C746B2E). Evidence is the authors' own reporting across six foundation models.
- MemoRAG (arXiv 2409.05591, v3 Apr 2025): a light long-range LLM builds a global memory of the corpus and drafts answer-like "clues" that are used as retrieval queries; a heavier LLM answers from retrieved content — [arXiv 2409.05591 mirror](https://arxiv.org/html/2409.05591v2). This is a retrieval-architecture idea, not a per-user conversational memory system.

### Inferences
- Two write-time strategies are in tension: LLM-judged consolidation (Mem0 original, Zep invalidation) versus append-only plus read-time resolution (the unverified Mem0 v3 claim, Zep's keep-all-with-timestamps). Append-only with temporal metadata moves the conflict-resolution cost to read time.
- Keeping the raw episode alongside derived facts (Zep's episode subgraph, Cognee's chunks, Claude Code's CLAUDE.md-as-source) is the common hedge against bad extraction. Systems that keep only derived facts (Mem0 as described) cannot re-derive after extraction errors without the raw data.
- Procedural memory is mostly expressed as files or prompts (CLAUDE.md, Letta core blocks) rather than extracted facts; none of the systems above separate procedural from semantic memory in their storage model.

### Gaps
- Mem0 update-operation details, prompts and the v3 change: only the arXiv abstract was readable; the full paper and Mem0 docs were not fetched.
- Forgetting/decay policies: not established for any system here. Zep never deletes; Mem0 deletion is described as explicit API calls in the unverified v3 claim. Letta's policy for archival eviction was not checked.
- Cognee 1.0 "remember/recall/improve/forget" API: one unverified secondary source only.
- Letta sleep-time/background consolidation agents: not researched.

## Benchmarks: LoCoMo, LongMemEval, DMR, and their criticisms

### Takeaway
Vendor-reported numbers on LoCoMo are not comparable across papers, and the benchmark has documented answer-key errors and a judge that accepts many wrong answers. LongMemEval is the more rigorous but still-imperfect alternative. Full-context baselines are strong on the older benchmarks, so they may understate what memory systems must do.

### Cited Findings
- LongMemEval (ICLR 2025; arXiv 2410.10813): 500 questions across five abilities (information extraction, multi-session reasoning, temporal reasoning, knowledge updates, abstention); LongMemEval_S (~115k tokens) and _M (~500 sessions, ~1.5M tokens). Commercial systems and long-context LLMs show substantial drops — [arXiv 2410.10813](https://arxiv.org/pdf/2410.10813). Design findings: expanding index keys with extracted user facts improved recall ~4% and QA accuracy ~5%; time-aware query expansion improved temporal recall ~7-11% — [LongMemEval project page](https://xiaowu0162.github.io/long-mem-eval/) (as summarized by search; verify in paper). The authors argue LoCoMo does not test assistant-provided information or updated user info.
- Zep's LongMemEval_S table (self-reported, vendor): gpt-4o-mini full-context 55.4% (31.3 s, 115k tokens) vs Zep 63.8% (3.20 s, 1.6k tokens); gpt-4o full-context 60.2% vs Zep 71.2%. Zep dropped on single-session-assistant questions (−9.06% and −17.7%). The paper's headline gains (15.2%, 18.5%) do not exactly match the table's percentage-point differences (8.4, 11.0 pts; relative ~15.2% and ~18.3%) — [Zep paper](https://arxiv.org/html/2501.13956). Reviewer note: the 18.5% figure does not reproduce from the table as written.
- DMR (Deep Memory Retrieval, from the MemGPT paper): gpt-4-turbo full-conversation 94.4%, MemGPT 93.4%, Zep 94.8%; gpt-4o-mini full-conversation 98.0%, Zep 98.2% — [Zep paper](https://arxiv.org/html/2501.13956). Zep's own paper says the gains are marginal, DMR conversations are ~60 messages, and the benchmark is weak for enterprise use. Full-conversation prompting beats every memory system on DMR, which is the main criticism of the benchmark.
- LoCoMo answer-key audit (Penfield Labs, vendor-adjacent, authors' own): 1,540 questions reviewed; 99 (6.4%) score-corrupting errors including 24 speaker-attribution errors; an intentionally wrong but topically adjacent answer for each question was accepted by the LoCoMo judge (gpt-4o-mini) 62.81% of the time; implied ceiling ~93.6% — [Penfield audit](https://penfieldlabs.substack.com/p/we-audited-locomo-64-of-the-answer). Methodology for generating wrong answers is not described; "score-corrupting" is not defined in detail.
- Zep's critique of Mem0's LoCoMo claims (partisan, a competitor): argues Mem0's SOTA claim is wrong on the chosen benchmark, and that LoCoMo lacks questions testing knowledge updates — [Zep blog](https://blog.getzep.com/lies-damn-lies-statistics-is-mem0-really-sota-in-agent-memory/) (redirects to getzep.com; my fetch of the post did not complete, so only the search-snippet summary is used here).
- Community report (cited on a memory-tools guide, not verified): a model with no memory system (Gemini 2.5 Flash, full transcript) scores 72.8% on LoCoMo — [MemoryPlugin field guide](https://www.memoryplugin.com/wiki/evaluating.html). Treat as unverified; it is consistent with the full-context point above.
- A Dev.to critique accepts LoCoMo as a fair test of retrieving a relevant memory but says it does not systematically introduce contradicting information — [DEV critique](https://dev.to/esteyang/what-memory-benchmarks-dont-test-h9c). LoCoMo-Plus (arXiv 2602.10715, Feb 2026) argues benchmarks test surface factual recall and proposes implicit-constraint tests — [arXiv 2602.10715](https://arxiv.org/abs/2602.10715v1). Not read in full.
- Self-reported 2026 LoCoMo numbers differ by model and setup: Mem0 92.5% and Zep 94.7% per a Dakera write-up quoted on a Mem0 blog; the write-up says they are not directly comparable — [Mem0 benchmarks post](https://mem0.ai/blog/ai-memory-benchmarks). Secondhand; not verified.

### Inferences
- Any LoCoMo ranking below ~94% is within the audit's noise band, given the 93.6% implied ceiling. Differences of a few points should not be read as ranking.
- Full-context baselines are the honest comparator. The benchmarks that matter for memory (knowledge updates, abstention, assistant-side facts, cost at scale) are the ones where published numbers are thinnest.

### Gaps
- Could not read the Penfield or LongMemEval full papers; figures come from search-extracted summaries and the audit page fetch.
- No independent reproduction of Mem0 or Zep LoCoMo results was found.
- The 2026 successor-benchmark landscape is thin in this research; LoCoMo-Plus is only seen by abstract.

## Write-time distillation vs raw data; episodic, semantic, procedural memory

### Takeaway
Systems converge on keeping raw episodes as a non-lossy source and deriving entities/facts for retrieval. Episodic (raw events), semantic (entity facts) and procedural (instructions, skills) are represented differently: episodes in logs or episode subgraphs, facts in graphs or vector stores, procedures in files or core-memory blocks.

### Cited Findings
- Zep keeps raw episodes as the non-lossy source with episodic edges to derived entities — [Zep paper](https://arxiv.org/html/2501.13956).
- Letta keeps full recall history as a table, and a separate archival vector table for distilled long-term facts — [Letta docs](https://docs.letta.com/guides/agents/architectures/memgpt).
- LongMemEval found that adding extracted user facts as extra index keys improved recall (~4%) and QA accuracy (~5%) — [LongMemEval](https://xiaowu0162.github.io/long-mem-eval/); this supports keeping both raw and derived forms.
- Claude Code's CLAUDE.md is a human-written procedural file, while auto memory is model-written notes split into index and on-demand topic files — [Claude Code memory guide](https://rajiv.com/blog/2025/12/12/how-claude-memory-actually-works-and-why-claude-md-matters/) (secondary).

### Inferences
- The two-tier pattern (raw log plus derived index) is the dominant design. The main open cost is that derived facts can drift from the raw source with no re-derivation step in most systems.

### Gaps
- No source here directly compares write-time distillation with raw-only retrieval on the same task. The LongMemEval key-expansion result is the closest evidence.
- Procedural memory in the sense of learned skills or workflows (beyond CLAUDE.md-style instructions) was not researched.

## Multi-user and access control

### Takeaway
The systems surveyed enforce isolation through identity scoping (user_id, agent_id, run_id, app_id), not through a permission model. Authorization is the application's responsibility.

### Cited Findings
- Mem0 has no built-in user-permission model; scoping (user_id, agent_id, app_id, run_id) is the boundary — [Mem0 governance post](https://mem0.ai/blog/ai-agent-memory-governance-meaning-best-practices-for-secure-memory). Vendor source.
- Mem0 default null-matching: passing only user_id restricts results to records where agent_id, app_id and run_id are null; broader queries need explicit wildcards or filters — [Mem0 docs](https://docs.mem0.ai/platform/features/entity-scoped-memory) (surfaced in search; partially read via snippet).
- Mem0 AND-filter pitfall: a memory stored with only user_id does not match a search that ANDs user_id and agent_id — [Mem0 docs, entity-scoped memory](https://docs.mem0.ai/platform/features/entity-scoped-memory) per search summary; a third-party write-up says records carry user_id or agent_id, not both.
- A Microsoft Agent Framework PR separates storage scoping (stamped on write) from retrieval scoping (searched on read) to prevent cross-user retrieval — [GitHub PR 7531](https://github.com/microsoft/agent-framework/pull/7531). Search-snippet summary only.
- Several sources recommend the application check that the requester may access a user_id before calling search — [Mem0 multi-agent guide](https://guide.mem0.ai/task/faq/preventing-context-leaks-multiple-agents-user-thread). Mostly community sources.

### Inferences
- Storage-side and retrieval-side scoping must both be enforced; a bug in either leaks data. The null-default and AND-filter behavior shows how easily scope filters go wrong, so scope semantics need tests.

### Gaps
- No primary-source analysis of access control in Zep/Graphiti, Letta, Cognee, or LangMem was completed. Zep's multi-tenant model (group_id) was not checked.
- ChatGPT and Claude consumer memory isolation models were not researched.

## Source quality notes for the report writer
- Primary, read: Zep paper (arXiv 2501.13956, full HTML), Mem0 arXiv abstract (2504.19413), Penfield LoCoMo audit page, Letta docs (via search), LongMemEval (via search).
- Vendor or partisan: all Zep benchmark tables (self-reported), Zep's critique of Mem0, Mem0 blogs and governance post, MemoryPlugin guide.
- Secondary or unverified: Mem0 v3 ADD-only claim, Cognee 1.0 API, Claude auto-memory limits and dates, ChatGPT plan availability, Gemini 72.8% LoCoMo no-memory baseline, Dakera 2026 scores.
- Not covered due to scope limit (roughly 24 tool calls used, above the suggested ~15): MemoRAG details beyond abstract-level, Letta sleep-time agents, LangMem API specifics, OpenAI and Claude consumer memory internals, multi-user models for Zep/Letta/Cognee.
