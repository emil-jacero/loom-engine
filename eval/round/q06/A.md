# Raw, Distilled, Presented: How Agent Platforms Should Capture, Store, and Use What They Learn

**Summary.** Use three tiers. First, an append-only **raw** record of everything users said and runs produced: messages, tool calls, outputs and errors. Store it outside the model, with access controls. Second, a **distilled** layer: facts, past episodes and learned procedures pulled from the raw record. Each item is versioned, timestamped and linked back to its source. Third, a small **presented** context assembled for each model call from distilled memory and raw data fetched when needed. Never dump history into the prompt by default. Accuracy falls as input grows ([Chroma](https://research.trychroma.com/context-rot)), so the presented layer should hold the fewest high-signal tokens that will do the job ([Anthropic](https://anthropic.com/engineering/effective-context-engineering-for-ai-agents)). Keep raw data so you can audit, reprocess and recover. Distil so you can recall things later and personalise. Present only what the current step needs. Every distilled item needs provenance, so that deletions and corrections reach it, and so that injected memories can be found and removed.

## Why three tiers: the context window is a scarce resource

Bigger context windows do not remove the need for curation. Chroma tested 18 models in July 2025 and found that "performance grows increasingly unreliable as input length grows." Where and how information appears in the context matters, not just whether it is there ([Chroma](https://research.trychroma.com/context-rot)). Its long-conversation test compared about 300 tokens of relevant history with about 113k tokens of full history, at the same task difficulty ([Chroma](https://research.trychroma.com/context-rot)). LongMemEval reports that commercial assistants and long-context LLMs lose about 30% accuracy when they must remember information across sustained interactions ([Wu et al., ICLR 2025](https://arxiv.org/abs/2410.10813v2)). Anthropic calls this "context rot." It frames the job as finding "the smallest possible set of high-signal tokens that maximize the likelihood of some desired outcome" ([Anthropic](https://anthropic.com/engineering/effective-context-engineering-for-ai-agents)).

This sets the overall design. Storage is cheap and close to unlimited, while attention is not. MemGPT put it in operating-system terms in 2023: a bounded "main context" acts like RAM, an unbounded "external context" acts like disk, and the system pages data between them ([Packer et al.](https://arxiv.org/abs/2310.08560v2)). A 2026 survey generalises this into a "write–manage–read loop." It names write-path filtering, contradiction handling, latency budgets and privacy governance as the main engineering problems ([Du, 2026](https://arxiv.org/abs/2603.07670)).

## Tier 1 — Raw: keep the full record, but outside the prompt

**What to keep raw:**
- User messages and uploaded files, stored exactly as received.
- Every model input and output, including system prompt versions and tool definitions.
- Tool calls with their arguments, results, errors and stack traces.
- Artifacts the run produced: files, diffs, commits, URLs visited.
- Timing, cost and model and version identifiers.

**Why keep it raw:** distillation loses information, and extraction methods keep improving. A raw log lets you re-run extraction later with a better method, audit what the agent actually saw, and recover state after a crash. Manus treats the file system as "the ultimate context… unlimited in size, persistent by nature." It argues that any compression should be *restorable*: you can drop a page's content from the context if you keep its URL, or drop a document if its path stays available ([Manus, July 2025](https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus)).

**How to store it:** OpenTelemetry's GenAI conventions are still in Development status. They give a defensible default for traces. Instrumentations "SHOULD NOT capture [prompt and completion content] by default," and the capture setting defaults to `NO_CONTENT`. For production, the recommended pattern is to upload content to external storage and record only references such as `gen_ai.input.messages_ref` on spans, so that access controls can be kept separate. The spec warns that this content "is likely to contain sensitive information including user/PII data" ([OpenTelemetry GenAI spans](https://raw.githubusercontent.com/open-telemetry/semantic-conventions-genai/main/docs/gen-ai/gen-ai-spans.md)). The practical split is:
- **Telemetry spans** hold structure, timing and IDs.
- **A content store with access controls** holds the actual text.

**Record two times, not one.** Zep's graph tracks a timeline T, for when events happened, and a separate timeline T′, for when the system ingested them ([Rasmussen et al., 2025](https://arxiv.org/html/2501.13956v1)). This lets you answer "what did we believe on date X?" as well as "what was true on date X?" Both matter for audits and for correcting facts that turn out to be wrong.

## Tier 2 — Distilled: memory that can be retrieved, revised and traced

Distilled memory is what makes cross-session behaviour possible. The LangGraph documentation, drawing on the CoALA framing, splits it into three kinds ([LangChain docs](https://docs.langchain.com/oss/python/concepts/memory)):

| Memory type | What it holds | Typical form | Written from |
|---|---|---|---|
| Semantic | Facts about users, the domain or projects | Profile document or a collection of fact records | User statements, confirmed outputs |
| Episodic | What happened in past runs | Episode summaries; few-shot examples of successful runs | Run traces |
| Procedural | How to act | System prompt, rules, skills; rarely weights | Reflection on outcomes, feedback |

**Profiles versus collections.** LangChain notes that a single profile that keeps being updated becomes more error-prone as it grows. A collection of separate documents "tends to lead to higher recall downstream" ([LangChain docs](https://docs.langchain.com/oss/python/concepts/memory)). Collections make it harder to pick what to retrieve. Profiles are easy to present but go stale.

**Extraction and update.** Mem0 runs a dedicated extraction and update step on conversations. It reports 91% lower p95 latency and more than 90% token savings compared with sending the full context, plus a graph variant that adds about 2% ([Chhikara et al., April 2025](https://arxiv.org/abs/2504.19413)). These are the authors' own numbers on LOCOMO. LongMemEval's ablations point to the same design moves for indexing: break sessions into smaller units, expand keys with extracted facts, and expand queries with time awareness ([Wu et al.](https://arxiv.org/abs/2410.10813v2)).

**Reflection.** Generative Agents scored each memory for importance, then periodically combined memories into higher-level "reflections" and wrote them back into the memory stream ([Park et al., 2023](https://arxiv.org/abs/2304.03442)). This is the model for procedural and summary memory: insights drawn from many episodes, stored as memories of their own.

**Run state as distilled memory.** For long-running agents, Anthropic found the most reliable approach was a progress file plus git commits with descriptive messages. Each new session reads the log and progress file before doing anything ([Anthropic, Nov 2025](https://anthropic.com/engineering/effective-harnesses-for-long-running-agents)). Its memory-tool docs recommend marking a feature complete only "after end-to-end verification." This keeps distilled state from recording claims that were never checked ([Claude docs](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)).

**Rules for the distilled tier:**
1. Each item links back to the raw records it came from.
2. Each item carries the time the fact was valid and the time it was written.
3. When a new fact contradicts an old one, mark the old one superseded rather than overwriting it.
4. Each item records its source (a user statement, an agent inference or a tool output) and a confidence level.

## Tier 3 — Presented: assemble context for each step, just in time

The presented layer is rebuilt for every model call. Main practices:

**Retrieve just in time, not up front.** Anthropic recommends keeping lightweight identifiers such as file paths and queries, and letting the agent load data when it needs it. Claude Code works this way instead of loading whole codebases ([Anthropic](https://anthropic.com/engineering/effective-context-engineering-for-ai-agents)). Anthropic's memory tool follows the same idea. The agent checks a `/memories` directory before starting, reads the files that matter, and writes as it works. The tool runs on the client side, so the application decides where the data lives ([Claude docs](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)).

**Rank by more than similarity.** Generative Agents combined recency, importance and relevance (embedding cosine similarity) into one weighted score ([Park et al.](https://arxiv.org/abs/2304.03442)). Chroma found that degradation speeds up when the query and the target information are less semantically similar ([Chroma](https://research.trychroma.com/context-rot)). Similarity search alone will therefore miss exactly the items that are hardest to find. Time-aware and structured (graph) lookups help with these cases ([Wu et al.](https://arxiv.org/abs/2410.10813v2); [Zep](https://arxiv.org/html/2501.13956v1)).

**Clear and compact as the context grows.** Anthropic's context editing removes stale tool results as the context approaches its limit, and the agent is warned so it can save what matters to memory first. Anthropic reports 29% better performance from context editing alone and 39% with memory added, both on its own evaluations ([Anthropic](https://www.anthropic.com/news/context-management)). Server-side compaction summarises the whole conversation. Anthropic's advice is to use both: "compaction keeps the active context small… and memory preserves the information that must survive summarization" ([Claude docs](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)).

**Design for the cache and for attention** ([Manus](https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus)):
- Keep the prompt prefix stable, with no timestamps at the top.
- Append rather than edit, and serialise data deterministically. Manus calls KV-cache hit rate "the single most important metric for a production-stage AI agent."
- Keep re-stating a running todo list near the end of the context, so the goal stays where attention is strongest.
- Leave failed actions and stack traces visible, so the model updates its beliefs and does not repeat mistakes.
- Vary the formatting of repeated examples so the agent does not fall into imitation loops.

## Comparing memory architectures

| Approach | Raw kept? | Distillation | Presentation | Strengths | Weaknesses |
|---|---|---|---|---|---|
| Full context (no memory layer) | In the prompt | None | Everything | Simple, nothing lost | Context rot; cost and latency ([Chroma](https://research.trychroma.com/context-rot); [Mem0](https://arxiv.org/abs/2504.19413)) |
| OS-style paging ([MemGPT/Letta](https://arxiv.org/abs/2310.08560v2)) | External store | Agent-managed core memory | Agent pages data in and out with function calls | Agent controls its own context | Depends on the agent's judgement |
| File-based memory ([Claude memory tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)) | App-controlled | Agent-written files | Agent reads files on demand | Easy to inspect and edit; developer owns storage | Clutter; developer must handle security and expiry |
| Extracted fact store ([Mem0](https://arxiv.org/abs/2504.19413)) | Optional | LLM extraction and update | Top-k facts | Large token savings (author-reported) | Errors introduced at extraction time |
| Temporal knowledge graph ([Zep/Graphiti](https://arxiv.org/html/2501.13956v1)) | Episode subgraph | Entities, edges, communities | Graph and semantic search | Two timelines; handles changing facts | More complex; reported 94.8% vs 93.4% on DMR is a narrow margin |
| Consumer assistant memory ([ChatGPT](https://help.openai.com/en/articles/8590148-memory-faq)) | Chat history | Saved memories plus history reference | Automatic | User-facing controls | Deleting a chat does not delete memories derived from it |

## Governance: provenance, deletion and poisoning

**Deletion has to reach derived data.** OpenAI's help page says that deleting a chat does not remove a memory created from it. Users must delete both. OpenAI may also keep logs of deleted memories for up to 30 days ([OpenAI Help](https://help.openai.com/en/articles/8590148-memory-faq)). A platform that links every distilled item to its raw source can let a deletion flow down to everything derived from it, instead of putting that work on the user. The same applies to temporary or incognito modes: OpenAI's Temporary Chats neither read nor create memories ([OpenAI Help](https://help.openai.com/en/articles/8590148-memory-faq)).

**Memory is a way into the system.** MINJA shows that an attacker who can only send queries can still plant malicious records in an agent's memory. It reports 98.2% injection success and 76.8% attack success ([Dong et al., 2025–26](https://arxiv.org/abs/2503.03704)). Distilled memory therefore needs:
- labels for where each item came from;
- separate namespaces for each user and tenant;
- review or confidence gates before an agent's inferences become procedural memory;
- the ability to trace back from a bad memory to the run that wrote it.

**Basic hygiene for file-backed memory.** Anthropic's docs ask developers to:
- strip sensitive data before writing;
- cap file sizes and how much a `view` returns;
- expire files that have not been accessed in a long time;
- canonicalise every path to block traversal, such as `/memories/../../secrets.env` ([Claude docs](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)).

**Telemetry is not consent.** OpenTelemetry's opt-in default for content capture ([OTel](https://raw.githubusercontent.com/open-telemetry/semantic-conventions-genai/main/docs/gen-ai/gen-ai-spans.md)) suggests treating raw content capture as a policy decision. Make it explicit, give it a retention period, and keep it separate from operational metrics.

## Putting it together: what goes where

- **Keep raw:** user inputs, files, tool I/O, errors, artifacts and model and prompt versions, in an append-only log with two timelines. Place it behind access controls and link traces to it by reference.
- **Distil:** facts about users and projects (semantic), summaries of runs and examples that worked (episodic), and rules and skills drawn from feedback (procedural). Also distil task state into progress files and commits. Each item is versioned, timestamped, linked to its source and deletable.
- **Present:** a stable system prefix, a few retrieved memories ranked by relevance, recency and importance, the current plan restated near the end, recent turns, recent errors, and pointers (paths, URLs, IDs) rather than full bodies. Clear and compact as the context grows, and save to memory before anything is cleared.
- **Timing:** read memory at session start and before decisions. Write memory at verified milestones and before context is cleared. Run reflection and consolidation in the background, not in the critical path of a response.

## What is uncertain

- **Benchmark reliability.** Most headline gains are self-reported by the companies that build the systems: Mem0's latency and token savings and LOCOMO wins, Zep's DMR margin, Anthropic's 29% and 39%. They were measured on different benchmarks, and none are independently replicated head to head.
- **Profiles versus collections versus graphs.** The sources give reasons for each but no controlled comparison across task types, so the right default representation is still an open question.
- **Why context rot happens.** Chroma attributes it to architecture and attention but says the detailed mechanisms "remain unknown" ([Chroma](https://research.trychroma.com/context-rot)). Future models may change how much curation matters.
- **Forgetting and consolidation.** The 2026 survey lists learned forgetting, continual consolidation and trustworthy reflection as unsolved ([Du](https://arxiv.org/abs/2603.07670)). Anthropic's "delete files not accessed in a long time" is a heuristic, not a validated policy.
- **Defending against memory poisoning.** MINJA shows the attack works. The sources do not establish which defences, such as provenance gating, review or anomaly detection, actually work.
- **Deletion and compliance.** The sources describe vendor behaviour, such as OpenAI's 30-day log retention. They do not settle how erasure obligations apply to derived memories, embeddings or KV caches.
- **Telemetry standards.** The OpenTelemetry GenAI conventions are still in Development, so attribute names and capture patterns may change.
