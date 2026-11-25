# Raw, distilled, presented: how an LLM agent platform should store and use what it learns

Keep a complete, append-only raw record of every run: user messages, model calls, tool calls and results, artifacts and compaction points. Store content outside the telemetry system, with its own access rules and retention. That record is the source of truth for audit, replay and later re-processing.

Distil memory from it in the background, not while the user waits. Distil facts, preferences, episode records and lessons. Version each item, link it to its source, and mark it superseded rather than overwriting it.

At run time, load a small, relevant slice just in time. Long, cluttered context lowers accuracy.

Show users an editable list of memories with sources, project scoping and temporary chats. Give the model short, dated, typed memory blocks.

Gate memory writes against poisoning. Make erasure reach raw, derived and embedded copies.

## The design in brief

| Layer | What goes in | Form | Retention | Read by |
|---|---|---|---|---|
| Raw | User input, model requests and responses, tool calls and results, artifacts, compaction markers | Append-only events (JSON/JSONL), with content in separate storage and references on trace spans | The legal minimum where one applies. Otherwise short by default, longer for traces someone annotated | Auditors, evaluators, distillation jobs, replay |
| Distilled | Facts, preferences, episode summaries, procedures and lessons | Versioned records with validity times and links to source events | Until invalidated, expired or erased | Retrieval at run time |
| Presented | User: memory items, sources, scopes. Model: a pinned block plus retrieved snippets | Editable list. Dated, typed text blocks | Follows the distilled layer | People and the model |

Steps:

1. Write raw events first and synchronously, before any irreversible effect.
2. Never let compaction overwrite the only copy.
3. Run extraction asynchronously, at the end of a turn, at the end of a session, or at compaction.
4. Keep a provenance ID on every derived item.
5. Retrieve with hybrid keyword plus semantic search, and add time-aware filters.
6. Show users what was saved, and let them suppress it, edit it, or delete it together with its source.

## Raw layer: capture everything, append-only, under separate control

**Standards.** The OpenTelemetry GenAI semantic conventions are the vendor-neutral way to describe model and tool calls as spans. A span is one timed unit of work in a trace. The conventions now live in their own repository. Their first standalone release, v0.1.0, depends on semantic-conventions v1.45.0 ([changelog](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/CHANGELOG.md)). They are still in Development status, and the events signal is "not yet available in some languages" ([events spec](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-events.md)).

The conventions settle four points:

- **Capture is off by default.** Instrumentations should not capture prompts or outputs unless you opt in through `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT`. Its values are `NO_CONTENT` (the default), `SPAN_ONLY`, `EVENT_ONLY` and `SPAN_AND_EVENT` ([spans spec](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-spans.md)).
- **Content belongs in external storage.** For production, they recommend keeping content outside the telemetry backend and putting only references on spans, "to enable separate access controls" ([spans spec](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-spans.md)).
- **Retention is yours to set.** They do not prescribe the layout or the retention policy for that storage ([spans spec](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-spans.md)).
- **Compaction can be marked.** v0.1.0 adds `*_ref` attributes and `gen_ai.conversation.compacted`, which records when context was compacted ([changelog](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/CHANGELOG.md)).

**Compaction is the main risk to the raw record.** In the OpenAI Agents SDK, `OpenAIResponsesCompactionSession` "clears and rewrites the session history" ([OpenAI sessions](https://openai.github.io/openai-agents-python/sessions/)). The Claude Agent SDK takes the safer approach. After auto-compaction, a store holding 503 raw entries may return only 18 messages, but `store.load()` still returns the full raw history ([Anthropic session storage](https://code.claude.com/docs/en/agent-sdk/session-storage)). Its mirror writes are best-effort, though: a batch that fails after retries is dropped, and a `mirror_error` message is emitted ([same](https://code.claude.com/docs/en/agent-sdk/session-storage)). Alert on that message, or write to your own log first.

**Vendor formats are not archives.** Claude Code transcripts are JSONL files whose entry format "is internal… and changes between versions". They also have a 30-day default cleanup ([Claude Code sessions](https://code.claude.com/docs/en/sessions)). Convert them to your own schema.

**Tracing defaults.** OpenAI Agents SDK tracing is on by default and stores full generation and function inputs and outputs unless `trace_include_sensitive_data=False` is set ([OpenAI tracing](https://openai.github.io/openai-agents-python/tracing/)). It is unavailable under Zero Data Retention (ZDR), so ZDR customers need their own exporters ([same](https://openai.github.io/openai-agents-python/tracing/)).

| Tool | Data model | Default retention (vendor docs) | Published price | Full-run replay |
|---|---|---|---|---|
| OpenAI Agents SDK | Session items. Traces of nested spans, with `group_id` per conversation ([tracing](https://openai.github.io/openai-agents-python/tracing/)) | Responses API state 30 days by default. `/v1/conversations` kept until deleted. Trace retention not stated ([OpenAI data](https://developers.openai.com/api/docs/guides/your-data)) | Not in sources | Sessions resume. Compaction rewrites history |
| Claude Agent SDK | JSONL session. `SessionStore` with `append`/`load` to S3, Redis or Postgres ([session storage](https://code.claude.com/docs/en/agent-sdk/session-storage)) | 30 days locally (`cleanupPeriodDays`) ([sessions](https://code.claude.com/docs/en/sessions)) | Not in sources | Raw history via `store.load` |
| LangSmith | Run → trace (max 25,000 runs) → thread ([concepts](https://docs.langchain.com/langsmith/observability-concepts)) | Cloud: 14 days base, 180 extended. Self-hosted: 14/400. Datasets kept indefinitely ([billing](https://docs.langchain.com/langsmith/usage-and-billing)) | Plus $39/seat/month, 10k base traces included | Not documented |
| Langfuse | Traces, observations, scores, media | No deletion without a policy (3-day minimum). View window 30 days, 90 days or 3 years by plan ([retention](https://langfuse.com/docs/administration/data-retention)) | $8 per 100k units over 100k | Not documented |
| Arize Phoenix (open source) | Traces per project | Indefinite. Age- or count-based purge from 9.0 ([Phoenix](https://arize.com/docs/phoenix/settings/data-retention)) | Self-hosted | Not documented |

LangSmith's tiering is a useful pattern to copy. Traces "that nobody interacts with should cost an order of magnitude less", and annotated traces are upgraded to longer retention ([LangSmith](https://docs.langchain.com/langsmith/usage-and-billing)).

**Event sourcing.** In an event-sourced design, an append-only log is the source of truth and current state is rebuilt from it. In ESAA, an independent academic design, every event is logged before any irreversible effect, and the read model is checked by replay plus a SHA-256 hash. Its evidence is only two case studies of 49 and 86 events ([ESAA](https://arxiv.org/html/2602.23193v1)). ActiveGraph, described by its own author, caches model responses under a hash of the whole request, so a run can be replayed without new model calls ([ActiveGraph](https://arxiv.org/html/2605.21997)).

## Distilled layer: extract in the background, keep provenance, invalidate rather than overwrite

| System | Memory types | When extraction runs | Updates and conflicts | Link to raw | Published price |
|---|---|---|---|---|---|
| Google Memory Bank | Facts by topic, preferences, task outcomes | Background is recommended ([Google](https://docs.cloud.google.com/gemini-enterprise-agent-platform/scale/memory-bank/generate-memories)) | Consolidation creates, updates or deletes | Immutable revisions keep the raw extraction and a source label. Rollback possible. 365-day default ([revisions](https://docs.cloud.google.com/gemini-enterprise-agent-platform/scale/memory-bank/revisions)) | $0.30/GiB-month, from a secondary source and unconfirmed ([Beri](https://www.beri.net/article/gemini-enterprise-memory-bank-sessions-metered-revision-storage-ttl)) |
| AWS AgentCore Memory | Semantic, preference, summary, episodic | Strategies run automatically on raw events ([AWS](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory-strategies.html)) | Not documented | Not documented | $0.75 per 1,000 records/month (built-in), $0.25 (override). Ingestion $1.00/GB. Retrieval $0.50 per 1,000 calls ([pricing](https://aws.amazon.com/bedrock/agentcore/pricing/)) |
| Mem0 | Facts plus built-in entity linking (v2.0.0) | Asynchronous ([add](https://docs.mem0.ai/core-concepts/memory-operations/add)) | Additive writes. Separate "Dream" pass merges and prunes, Custom plan only ([changelog](https://docs.mem0.ai/changelog/highlights)) | Unconfirmed | Free tier: 50,000 adds and 10,000 retrievals/month with your own LLM key ([pricing](https://mem0.ai/pricing)) |
| Zep / Graphiti | Bi-temporal knowledge graph (facts carry validity times) | Not confirmed | Facts invalidated, not deleted | Every fact traces to its source episode ([Graphiti](https://github.com/getzep/graphiti)) | Flex $125/month for 50,000 credits ([Zep](https://www.getzep.com/pricing)) |
| Letta | Git-backed Markdown files (MemFS) | "Dreaming" subagents after a set number of steps or at compaction ([Letta](https://docs.letta.com/configuration/memory)) | Each edit is a git commit ([MemFS](https://docs.letta.com/concepts/memfs)) | Version history | Pro $20/month ([pricing](https://docs.letta.com/pricing)) |
| Claude memory tool | Files under `/memories` | The model writes during the run | Left to the developer | None built in | Runs in your storage ([docs](https://docs.claude.com/en/docs/agents-and-tools/tool-use/memory-tool)) |

**Extract off the hot path.** The hot path is the work done while the user waits. Writing memories there adds latency the user notices ([LangMem](https://langchain-ai.github.io/langmem/concepts/conceptual_guide/)). Procedural memory is worth distilling too. AgentCore's episodic strategy runs background "reflections" across episodes to draw out successful patterns and failure modes ([AWS](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/episodic-memory-strategy.html)).

**Why raw must stay.** A 2026 study of 12 memory systems found that each layer of abstraction discards information. For time-dependent questions, raw long-context retrieval beat most memory-backed approaches ([arXiv 2606.24775](https://arxiv.org/html/2606.24775)). The same study found that graph methods handled knowledge updates most reliably, while append-only stores returned stale facts. Forgetting is unsolved: on multi-hop selective forgetting, every method in MemoryAgentBench scored at most 28% ([MemoryAgentBench](https://arxiv.org/html/2507.05257v4)). Distilled memory is therefore a lossy index over the raw log, not a replacement for it.

Prefer designs that version and time-stamp facts, as Graphiti and Memory Bank do.

## Retrieval: the right data at the right time

**Less, more relevant context wins.** Chroma tested 18 models in July 2025 and found performance "grows increasingly unreliable as input length grows". Chroma sells a vector database, but its replication code is public. On LongMemEval, a focused prompt of about 300 tokens beat the full history of about 113k tokens for every model family. Even one similar-but-wrong passage hurt accuracy ([Chroma](https://www.trychroma.com/research/context-rot)).

**Load just in time.** Anthropic recommends keeping lightweight references and loading data through tools when needed. It adds that a hybrid with some context loaded up front suits less dynamic domains ([Anthropic](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)). Claude Code follows this pattern: the first 200 lines or 25KB of a memory index load at session start, and topic files are read as needed ([Claude Code memory](https://code.claude.com/docs/en/memory)).

**Index raw history smartly.** The LongMemEval authors (ICLR 2025) report large gains from three techniques ([LongMemEval](https://arxiv.org/abs/2410.10813)):

- splitting sessions into finer units;
- adding extracted facts to the index keys;
- time-aware query expansion.

**Use keyword search, not embeddings alone.** In MemoryAgentBench (GPT-4o-mini backbone), plain BM25 keyword retrieval scored 41.5. That is close to the long-context agent's 42.2 and above every embedding-based agent (29.8–38.2) ([MemoryAgentBench](https://arxiv.org/html/2507.05257v4)). The 2026 study found that explicit query planning plus balanced hybrid search worked best ([arXiv 2606.24775](https://arxiv.org/html/2606.24775)).

**Compact for recall first.** Anthropic advises tuning compaction prompts for recall, then precision ([Anthropic](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)). In its internal evals, the memory tool plus context editing gave +39%, context editing alone +29%, and token use fell 84% ([Anthropic](https://www.anthropic.com/news/context-management)).

**Sub-agents trade tokens for breadth.** In Anthropic's internal eval, multi-agent research beat a single agent by 90.2% at about 15× the tokens, and is a poor fit for most coding ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system)). Cognition argues for one thread plus history compression ([Cognition](https://cognition.com/blog/dont-build-multi-agents)).

**Do not choose a memory vendor on vendor benchmarks.**

- Mem0 reports 92.5 on LoCoMo and 94.4 on LongMemEval ([Mem0](https://mem0.ai/blog/state-of-ai-agent-memory-2026)).
- Zep says Mem0 misconfigured Zep in Mem0's paper. Zep's own rerun gives 75.14% against the 65.99% Mem0 reported. Zep also notes that full context (~73%) beat Mem0's best (~68%) ([Zep](https://blog.getzep.com/lies-damn-lies-statistics-is-mem0-really-sota-in-agent-memory/)).
- Independently, Mem0 scored 21.1 overall in MemoryAgentBench, with a 4,096-token chunk caveat ([MemoryAgentBench](https://arxiv.org/html/2507.05257v4)). Zep led LongMemEval at only 48.0 in the 2026 study ([arXiv 2606.24775](https://arxiv.org/html/2606.24775)).

## Presented layer: what users and the model see

**Users need item-level control.**

- **Editing.** Claude lists memory as topics, and each can be edited or deleted ([Claude Help](https://support.claude.com/en/articles/11817273-use-claude-s-chat-search-and-memory-to-build-on-previous-context)). Gemini has no list: deleting a remembered fact means deleting every chat that contains it ([Gemini Help](https://support.google.com/gemini/answer/16598469?co=GENIE.Platform%3DDesktop)).
- **Separate actions.** ChatGPT keeps "Don't mention this again", deleting a memory, and deleting its source as three different actions ([OpenAI](https://help.openai.com/en/articles/8590148-memory-in-chatgpt)). Copy that separation.
- **Provenance.** ChatGPT shows "Sources" under a response, though possibly not every factor ([OpenAI](https://help.openai.com/en/articles/8590148-memory-in-chatgpt)). Claude's past-chat search cites and links the original chats ([Claude Help](https://support.claude.com/en/articles/11817273-use-claude-s-chat-search-and-memory-to-build-on-previous-context)).
- **Scoping.** Shared ChatGPT projects are forced to project-only memory ([OpenAI Projects](https://help.openai.com/en/articles/10169521-projects-in-chatgpt)). Each Claude project has its own memory and never reads other projects' memory.
- **Temporary chats.** In ChatGPT they never create or update memories ([OpenAI](https://help.openai.com/en/articles/8590148-memory-in-chatgpt)). Google still keeps Gemini temporary chats for up to 72 hours ([Google](https://blog.google/products-and-platforms/products/gemini/temporary-chats-privacy-controls/)).

**Research supports visible saving and consent.**

- In 2,050 ChatGPT memories donated by 80 users, 96% were created without the user asking, and 52% contained psychological inferences ([Dash et al.](https://arxiv.org/html/2602.01450)).
- Most of 20 interviewees were negatively surprised by what ChatGPT remembered ([CHI 2026](https://pgl.jp/papers/69dcad7555a355001e07432b)).
- Users want consent at the moment a memory is created ([Zhang et al.](https://arxiv.org/html/2508.07664v1)).
- An editable dashboard raised average trust but did not reduce the penalty for intrusive memory ([Frontiers](https://www.frontiersin.org/journals/psychology/articles/10.3389/fpsyg.2026.1934857/full)). Relevance matters more than control surfaces.

**For the model, use small, typed, dated blocks.** Claude Code tags each memory file with a type (user, feedback, project or reference) and keeps an index ([Claude Code](https://code.claude.com/docs/en/memory)). The Claude memory tool adds a memory protocol to the system prompt automatically ([Anthropic](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)). Two third-party reverse-engineering reports describe the consumer products, without vendor confirmation:

- ChatGPT injects saved memories as dated items, plus about 40 recent chats with timestamps ([Embrace The Red](https://embracethered.com/blog/posts/2025/chatgpt-how-does-chat-history-memory-preferences-work/)).
- Claude injects a `<userMemories>` block and fetches past chats on demand as snippets carrying `updated_at` ([Gupta](https://manthanguptaa.in/posts/claude_memory/)).

## Legal and security constraints

**EU AI Act.** For high-risk systems only:

- Article 12 requires automatic logging over the system's lifetime ([Art. 12](https://artificialintelligenceact.eu/article/12/)).
- Providers must keep logs for at least six months, unless data-protection law provides otherwise ([Art. 19](https://artificialintelligenceact.eu/article/19/)). Deployers have the same duty ([Art. 26](https://artificialintelligenceact.eu/article/26/)).
- Application dates are 2 December 2027 for Annex III systems and 2 August 2028 for Annex I systems ([Art. 12](https://artificialintelligenceact.eu/article/12/)). The Digital Omnibus postponed them; it entered into force on 27 July 2026 ([Omnibus](https://artificialintelligenceact.eu/ai-act-explorer/digital-omnibus/)).

**GDPR.** It requires erasure without undue delay ([Art. 17](https://gdpr-info.eu/art-17-gdpr/)), and keeping identifiable data no longer than necessary ([Art. 5](https://gdpr-info.eu/art-5-gdpr/)). The EDPB treats anonymity case by case ([EDPB](https://www.edpb.europa.eu/news/news/2024/edpb-opinion-ai-models-gdpr-principles-support-responsible-ai_en)). Text, including full names, can be recovered from embeddings ([Morris et al.](https://arxiv.org/abs/2310.06816)). Treat memories and vectors as personal data. Provenance links are what make cascading erasure possible.

**Provider retention.**

- OpenAI keeps abuse logs for up to 30 days. ZDR forces `store=false`, and stateful endpoints such as `/v1/conversations` are not ZDR-eligible ([OpenAI](https://platform.openai.com/docs/guides/your-data)).
- A court order once made OpenAI keep non-ZDR content indefinitely; it ended on 26 September 2025 ([OpenAI](https://openai.com/index/response-to-nyt-data-demands/)). Legal holds can override provider retention promises.
- Anthropic: Claude Managed Agents is not covered by ZDR, and its transcripts persist until deleted ([Anthropic](https://platform.claude.com/docs/en/manage-claude/api-and-data-retention.md)).

**Attacks.**

- MINJA poisons shared memory through queries alone ([MINJA](https://arxiv.org/abs/2503.03704)).
- AgentPoison exceeded 80% attack success with a poison rate below 0.1% ([AgentPoison](https://arxiv.org/abs/2407.12784)). Existing legitimate memories sharply weakened MINJA in realistic tests ([Sunil et al.](https://arxiv.org/abs/2601.05504)).
- MEXTRA extracts other users' stored interactions ([MEXTRA](https://arxiv.org/abs/2502.13172)).
- Real incidents: prompt injection wrote persistent exfiltration instructions into ChatGPT memory ([Rehberger 2024](https://embracethered.com/blog/posts/2024/chatgpt-macos-app-persistent-data-exfiltration/)) and poisoned Gemini memory through a document ([Rehberger 2025](https://embracethered.com/blog/posts/2025/gemini-memory-persistence-prompt-injection/)).

**Mitigations.** OWASP lists validating data before storing it, per-user and per-session isolation, expiry and size limits, sensitive-data audits, and integrity checks ([OWASP](https://cheatsheetseries.owasp.org/cheatsheets/AI_Agent_Security_Cheat_Sheet.html)). Rehberger recommends user confirmation before persisting a memory when untrusted content is in context.

## What is uncertain

- **Standards maturity.** The OTel GenAI conventions are in Development status. The release year of v0.1.0 is not shown on its release page.
- **Reasoning traces.** Whether LangSmith, Langfuse, Phoenix or the SDKs store raw reasoning content was not established.
- **Replay.** No vendor documents deterministic replay of a full agent run. Only research designs claim it, and one of those is self-reported.
- **Prices.** LangSmith overage prices and Google Memory Bank prices are unconfirmed on official pages. The OpenAI Traces dashboard retention is unpublished.
- **Anthropic retention.** Its Privacy Center says API data is deleted within 30 days. Its platform docs say content is not retained by default, except for Covered Models.
- **Provenance and conflict handling.** For AgentCore, Mem0 core and ChatGPT these are undocumented.
- **Benchmarks.** Vendor scores (Mem0, Zep, Letta) are not independently replicated, and independent scores are far lower. Protocols differ, so the figures cannot be reconciled.
- **Context management.** No independent controlled test exists of compaction quality, of sub-agents against single-agent compaction, or of hybrid against single-signal retrieval.
- **Law.** Whether a typical agent platform is high-risk under the AI Act is not settled. How the six-month log minimum interacts with GDPR erasure is not settled. No regulator text addresses erasure from embeddings directly.
