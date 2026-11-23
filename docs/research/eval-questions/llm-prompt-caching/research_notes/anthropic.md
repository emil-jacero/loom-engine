# Anthropic Prompt Caching

Scope: current state as of 2026-11-18. Primary sources are Anthropic's docs (platform.claude.com, fetched 2026-11-18), AWS and Google Cloud docs, and Anthropic's own posts. Where a figure comes only from a third-party site, it is marked. The fetched docs carry no explicit "last updated" date, so "current" means "as served on the fetch date".

## 1. cache_control, breakpoints, minimum length, TTLs, pricing

### Takeaway
Caching is opt-in per request. You mark prefix boundaries with `cache_control: {"type": "ephemeral"}`, either explicitly on blocks (up to 4) or once at the top level for automatic placement (uses 1 of the 4 slots). Writes cost 1.25x base input (5m) or 2x (1h); reads cost 0.1x (0.05x on Opus 5.5 and Sonnet 5.5; 0.025x on Fable/Mythos 5.1 and 5.2). Breakpoints themselves are free.

### Cited Findings
- `ephemeral` is the only supported cache type. Two modes: automatic (one top-level `cache_control`, placed on the last cacheable block and moved forward as the conversation grows) and explicit (on individual blocks). Combination rules: an explicit marker on the last block with the same TTL makes automatic a no-op; a different TTL on that block returns 400; 4 explicit breakpoints plus automatic returns 400. — [Anthropic prompt caching docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Max explicit breakpoints: 4 per request. Each marker writes exactly one entry, a cumulative hash of the prefix ending at that block. — [Anthropic prompt caching docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Lookback: on a read, the system checks at most 20 positions per breakpoint, counting the breakpoint as position 1. A run of consecutive `tool_use` blocks counts as one position, and so does a run of `tool_result` blocks. — [Anthropic prompt caching docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Minimum cacheable length (Claude API, Claude Platform on AWS, Claude on Google Cloud managed, Microsoft Foundry):
  - 512 tokens: Fable 5.2, Mythos 5.2, Fable 5.1, Mythos 5.1, Opus 5.5, Opus 5, Sonnet 5.5, Fable 5, Mythos 5, Haiku 5.5
  - 1,024: Opus 4.8, Sonnet 5, Sonnet 4.6, Sonnet 4.5 (deprecated), Opus 4.1, Opus 4, Sonnet 4
  - 2,048: Mythos Preview, Opus 4.7
  - 4,096: Opus 4.6, Opus 4.5, Haiku 4.5
  - Shorter prompts are processed without caching and no error is returned. Check `cache_creation_input_tokens` and `cache_read_input_tokens` to confirm. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- TTL: default 5 minutes, refreshed at no cost on each use. 1-hour is set with `"cache_control": {"type": "ephemeral", "ttl": "1h"}`. The lifetime is measured from the start of the request that reads or writes the entry, not from the end of its response. Mixed TTLs: longer-TTL entries must come before shorter ones. A request that reads a 5m entry restarts its 5m lifetime even if it sets `ttl: "1h"`. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Pricing (per MTok, from the pricing table; base / 5m write / 1h write / read):
  - Fable 5.2: $8 / $10 / $16 / $0.20
  - Fable 5: $10 / $12.50 / $20 / $1
  - Opus 5.5: $4 / $5 / $8 / $0.20
  - Opus 5: $5 / $6.25 / $10 / $0.50
  - Sonnet 5.5: $2 / $2.50 / $4 / $0.10
  - Sonnet 5: $2 / $2.50 / $4 / $0.20
  - Sonnet 4.6: $3 / $3.75 / $6 / $0.30
  - Haiku 5.5 (up to 100K tokens): $0.10 / $0.125 / $0.20 / $0.01
  - Haiku 5.5 (over 100K tokens): $0.50 / $0.625 / $1 / $0.05
  - Haiku 4.5: $1 / $1.25 / $2 / $0.10
  - Multipliers: 5m write 1.25x, 1h write 2x, read 0.1x (exceptions above). Multipliers stack with Batch discounts, long-context pricing and data residency. On models priced by prompt length, cache reads and writes count toward prompt length. — [Anthropic pricing](https://platform.claude.com/docs/en/about-claude/pricing); [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Break-even: a 5m write pays off after one read; a 1h write after two reads. — [Anthropic pricing](https://platform.claude.com/docs/en/about-claude/pricing) (the break-even arithmetic is also stated in the pricing page's summary; it follows directly from the multipliers)
- Data residency: for Claude 4.6 and later, US-only inference via `inference_geo` costs 1.1x on all token categories, including cache writes and reads. — [Anthropic pricing](https://platform.claude.com/docs/en/about-claude/pricing) (reported in a search-result summary of that page, not checked in the fetched table; treat as needing confirmation)
- Scope: caches are never shared across organizations. They are isolated per workspace on the Claude API, Claude Platform on AWS and Microsoft Foundry. Google managed and Bedrock use organization-level isolation only. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Vertex: caches are unique to a Google Cloud project. Matching requires identical content and the same `cache_control` placement. Caching can be disabled per project by asking support. — [Google Cloud Vertex docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching) (fetched after a redirect from cloud.google.com)

### Inferences
- The 4-breakpoint cap plus the 20-position lookback means long static prefixes need a breakpoint placed within 20 blocks of any reusable boundary, or a second breakpoint earlier in the prefix.
- Automatic caching is simplest but occupies one of the 4 slots, so it limits how many explicit boundaries you can add on the same request.

### Gaps
- Cache-write and read multipliers for the Fable/Mythos models were read from a 2026 pricing table fetched in a summarized form. The per-model rows are consistent with the stated multipliers, but the raw table was not inspected line by line.
- The Anthropic docs fetch did not show a last-updated date.

## 2. Prefix order and cache invalidation

### Takeaway
The prefix is built in the order tools, system, messages. A change at one level invalidates that level and everything after it. Tool-definition changes are the most destructive. Images and `tool_choice` invalidate tools and system but not messages.

### Cited Findings
- Order: "Cache prefixes are created in the following order: `tools`, `system`, then `messages`." — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Invalidation matrix (Anthropic docs):
  - Tool definitions (names, descriptions, parameters): invalidates tools, system, messages
  - Web search toggle: invalidates tools only
  - Citations toggle: invalidates tools only
  - Speed setting (`speed: "fast"` vs standard): invalidates tools only
  - `tool_choice`: invalidates tools and system
  - Images added or removed anywhere: invalidates tools and system
  - Thinking parameters: model-specific for tools and system; messages never
  - `output_config.effort`: model-specific for tools and system
  - Dropped thinking blocks: invalidates tools and system
  - Source: [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Thinking config (mode, and `budget_tokens` in extended mode) is rendered into the prompt, so changing it invalidates message blocks. Setting effort to the model default is the same as omitting it. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Appending a `{"role": "system"}` message to `messages` adds an instruction without invalidating the system or message caches on Fable 5.2, Mythos 5.2, Fable 5.1, Mythos 5.1, Fable 5, Mythos 5, Opus 5.5, Opus 5, Opus 4.8, Sonnet 5.5 and Haiku 5.5. Not available on Sonnet 5. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- The `inline-tools-2026-09-15` beta header allows adding or changing tools mid-conversation through a `tool_addition` block without editing `tools`. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Common misses listed by Anthropic: changing `tool_choice`; adding or removing images; changing thinking config or `output_config.effort`; unstable JSON key ordering in `tool_use` blocks (Swift and Go may randomize it); timestamps or per-request content placed before the breakpoint. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Cache hits require 100 percent identical prompt segments, including all text and images up to and including the block with `cache_control`. Caching does not change output. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Concurrency: "A cache entry only becomes available after the first response starts." Parallel requests should wait for the first response. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)

### Inferences
- Because changes to earlier layers cascade, the table implies a stability ordering: tool definitions should be the most stable element of a session. Anything that toggles per request (web search, citations, speed) should be treated as a cache dimension, not a free flag.
- The `{"role": "system"}` message exists as a way to inject mid-conversation instructions without a cache break, but only on newer models listed above.

### Gaps
- The docs table does not give the exact behaviour for every new model variant beyond the models named.

## 3. Extended thinking, tool-use loops, multi-turn agents, usage reporting

### Takeaway
Thinking blocks cannot take `cache_control` directly. They become cached content when passed back. Usage fields report the split between reads, writes and uncached input. Total input = `cache_read_input_tokens + cache_creation_input_tokens + input_tokens`.

### Cited Findings
- Thinking blocks cannot be marked with `cache_control`. They are cached as part of request content when passed back, typically during tool use. Thinking blocks read from cache count as input tokens. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- On Opus 4.5+, Sonnet 4.6+, Haiku 5.5 and all Fable and Mythos models, thinking blocks are preserved by default, so adding user content keeps the cache valid. On other models, adding non-tool-result user content strips earlier thinking blocks and invalidates the cache. Tool-result-only user messages keep the cache valid. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Tool-loop pattern: request 2 places `cache_control` on `tool_result_1`, so the cache covers the user message, `thinking_block_1`, `tool_use` block 1 and `tool_result_1`. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Usage object: `input_tokens` (after last breakpoint, uncached), `cache_creation_input_tokens`, `cache_read_input_tokens`, and `cache_creation` breakdown into `ephemeral_5m_input_tokens` and `ephemeral_1h_input_tokens`. `cache_creation_input_tokens` equals the sum of the breakdown. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Pre-warming: `max_tokens: 0` writes the cache with no output (`content: []`, `stop_reason: "max_tokens"`). Place the breakpoint on the last block shared with the follow-up request. Rejected with `stream: true`, extended thinking, `output_config.format`, `tool_choice` of `tool` or `any`, and in Message Batches. Preferred over the `max_tokens: 1` workaround. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- Cache hits are not deducted from rate limits, per the 1-hour section of the docs and the Bedrock docs. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching); [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Cache diagnostics exist to compare consecutive requests and report where the prefix diverged. — [Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)

### Inferences
- For a multi-turn agent on Opus 4.5+ or Sonnet 4.6+, keeping thinking blocks intact across tool calls is required for cache continuity. Stripping them (for example by a client-side history rewrite) silently costs a full re-write.
- Pre-warming is a practical way to make a parallel fan-out hit cache, because entries only exist after the first response starts.

### Gaps
- The docs did not describe how the thinking budget interacts with cache on models other than those named.

## 4. Bedrock and Vertex AI

### Takeaway
Bedrock supports the same explicit and 1h caching for Claude, with some differences: automatic caching is limited to specific models, and minimums and TTL support are listed per model. Vertex supports caching for Claude with a project scope, and the official page's model list is only partly visible in the fetched text.

### Cited Findings
- Bedrock explicit caching: `cachePoint` in Converse and `cache_control` in InvokeModel/Messages. Up to 4 checkpoints per request for Claude models. About 20 content blocks of lookback per checkpoint. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock minimums for Claude: 512 (Fable 5.2, Mythos 5.2, Haiku 5.5, Sonnet 5.5, Opus 5.5, Fable 5.1, Mythos 5.1, Fable 5, Mythos 5, Opus 5), 1,024 (Opus 4.8, Sonnet 5, Sonnet 4.6), 4,096 (Opus 4.7, Opus 4.6, Opus 4.5, Haiku 4.5). Note: Opus 4.7 is listed at 4,096 on Bedrock but 2,048 on the Anthropic API. This is a discrepancy. See Gaps. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock TTL: 5 minutes and 1 hour for the listed Claude models. Including `ttl` on a 5m-only model returns `ValidationException`. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock automatic caching (single top-level `cache_control`): supported on Haiku 4.5, Sonnet 4.6, Opus 4.7, Opus 4.8, Opus 5, Opus 5.5, Sonnet 5, Sonnet 5.5 and Haiku 5.5. Other models return `ValidationException`. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock usage: `cacheReadInputTokens` and `cacheWriteInputTokens` in Converse. `inputTokens` covers only uncached tokens, so total = `inputTokens + cacheReadInputTokens + cacheWriteInputTokens`. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock: prompt caching is supported only on on-demand endpoints, not the batch inference API. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock: a cache entry lives on the server that handled the request. Requests served by another Region, or sent before the first response starts, write a new entry instead of reading one. Cross-region inference can increase cache writes at peak. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock Converse: the 1h TTL is set as `"ttl": "1h"` on the `cachePoint` object, and `cacheDetails` reports the TTL used. — [AWS Bedrock docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Vertex: 5m writes are 25% more expensive than base input. 1h writes are 100% more expensive. Reads are 90% cheaper. — [Google Cloud Vertex docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching)
- Vertex: the 1h TTL is not supported on Claude 3.7 Sonnet, 3.5 Sonnet v2, 3.5 Sonnet and 3 Opus. — [Google Cloud Vertex docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching)
- Vertex: caching "automatically occurs" for matching requests, once `cache_control` is present in the same blocks. — [Google Cloud Vertex docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching)
- Vertex supported models (from a search summary of the Vertex page, not confirmed in the fetched text): Opus 4.1, Opus 4, Sonnet 4.5, Sonnet 4, 3.7 Sonnet, Haiku 4.5, 3.5 Haiku, 3 Haiku. — [Google Cloud search result](https://cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching) (search snippet only)
- Vertex: an automatic-caching or `inline-tools` feature is not documented on the Vertex page as fetched. Its minimum thresholds and breakpoint cap are not stated there. — [Google Cloud Vertex docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching)

### Inferences
- The Bedrock minimums for Opus 4.7 (4,096) and Haiku 4.5 may be stricter than the Anthropic API figures. Plan around the stricter value when running on Bedrock.
- Vertex's documentation is older and less granular than Anthropic's. Anthropic's own docs are the most current source for per-model behavior.

### Conflicting sources
- **Automatic caching on Bedrock.** The Anthropic docs state that automatic caching "is available on every platform except Amazon Bedrock (`bedrock-runtime`), which returns a 400 error for a top-level `cache_control`." The AWS docs state that automatic caching is supported on the Claude models listed above via InvokeModel/Messages and via Converse `additionalModelRequestFields`. These conflict. The AWS statement is the one that names specific models and an API surface, so it is the more detailed, but this should be verified against a live call before relying on it.
- **Opus 4.7 minimum.** Anthropic's docs say 2,048. AWS says 4,096. Either the figures diverge by platform or one of the pages is out of date.

### Gaps
- The Vertex minimum thresholds, breakpoint cap, and current supported-model list could not be confirmed from the fetched page.
- The AWS "Supported models" table lists GPT and Nova models alongside Claude. Only the Claude rows were used here.

## 5. Practical guidance from Anthropic and Claude Code

### Takeaway
Anthropic's own guidance treats caching as a prefix-stability discipline. Keep static content first, put changes in messages rather than the system prompt, keep tools and model fixed within a session, share the parent prefix in side calls (compaction, summarization), and monitor hit rate as an operational metric.

### Cited Findings
- Claude Code team post, "Lessons from building Claude Code: Prompt caching is everything" by Thariq Shihipar, dated Apr 30, 2026 per a claude.dev mirror. The post is on claude.com and redirects there. Its key recommendations were:
  - Order the prefix as static system prompt and tools first, then CLAUDE.md, then session context, then conversation messages. Past breakages included a timestamp in the static system prompt, non-deterministic tool ordering and changed Agent-tool parameters. — [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
  - Put stale or changing information (time, changed files) in the next user message or tool result, using `<system-reminder>` tags, rather than editing the system prompt. — [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
  - Caches are model-specific. Switching models mid-session forces a rebuild. Use subagents, with a hand-off message, to change models. Claude Code's Explore agents, which use Haiku, work this way. — [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
  - Never add or remove tools mid-session. Plan Mode keeps all tools present and uses `EnterPlanMode` and `ExitPlanMode` as tools. MCP tools are deferred with `defer_loading: true` stubs instead of being removed. — [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
  - Compaction must reuse the parent's cache. A summarization call with a different system prompt and no tools diverges at the first token and bills the full conversation uncached. The cache-safe approach uses the same system prompt, tools and context, prepends the parent's messages, and appends the compaction prompt as a new user message. — [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
  - Monitor hit rate like uptime. Claude Code alerts on it and declares SEVs when it is too low. A few percentage points of miss rate can significantly affect cost and latency. — [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
- Anthropic's Engineering post "Effective context engineering for AI agents", published Sep 29, 2025. It does not discuss caching directly. It covers compaction ("the first lever in context engineering"), tool result clearing ("one of the safest lightest touch forms of compaction"), and treating context as a finite "attention budget" with the goal of "the smallest possible set of high-signal tokens." — [Anthropic Engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- Anthropic's pricing post on reducing cost recommends maximizing hit rate and notes that Claude Console shows reasons for cache misses. — [Anthropic/Claude blog](https://claude.com/blog/reducing-cost-and-improving-performance-with-claude-platform) (search snippet only; not fetched)
- Third-party reports of a 92% Claude Code hit rate and an 81% cost reduction, and a ~14-point gain from moving dynamic content into the first user message. These are unverified. They do not appear in Anthropic's primary text. — [besthub.dev](https://www.besthub.dev/articles/how-claude-code-achieves-92-prompt-cache-hit-rate-and-cuts-costs-by-81-a-deep-dive-c36a967297aa) (third-party)
- Hit-rate formula used by third-party guides: cache reads / (cache reads + cache writes + uncached input). — [besthub.dev](https://www.besthub.dev/articles/how-claude-code-achieves-92-prompt-cache-hit-rate-and-cuts-costs-by-81-a-deep-dive-c36a967297aa) (third-party)

### Inferences
- The Claude Code post's advice generalizes to any multi-turn agent: keep the tool list and model fixed, route per-turn state through messages, and treat compaction and side calls as cache-sharing operations.
- The 92% and 81% figures should not be quoted as Anthropic numbers. Only the principles are sourced.

### Gaps
- The Claude Code post's TTL guidance was not in the fetched text. Its "TTL decisions" section is not confirmed.
- The "Reducing cost" post was seen only as a search snippet.
- No primary Anthropic source confirmed the 92% hit-rate or 81% cost claims.

## Source list
- [Anthropic prompt caching docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)
- [Anthropic pricing](https://platform.claude.com/docs/en/about-claude/pricing)
- [AWS Bedrock prompt caching](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- [Google Cloud Vertex prompt caching](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching)
- [Claude Code caching post](https://claude.dev/blog/lessons-from-building-claude-code-prompt-caching-is-everything/)
- [Anthropic Engineering: Effective context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
