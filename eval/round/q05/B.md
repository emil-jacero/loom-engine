# Prompt caching at Anthropic, OpenAI and Google: how it works and what breaks it

## Summary

All three providers store the processed state of a prompt's opening tokens, called the KV (key-value) cache, and bill reused tokens at a steep discount. A hit needs the prompt to match exactly from the first token up to a cache point. Any earlier change, such as a timestamp, a reordered tool or a different model, makes everything after it miss.

- **Anthropic:** caching is opt-in through `cache_control` breakpoints. Entries live 5 minutes or 1 hour. Writes cost 1.25x or 2x input.
- **OpenAI:** caching is automatic. From GPT-5.6 it adds explicit breakpoints, write charges and 30-minute or 12-hour lifetimes. Caches sit on single machines, so heavy traffic can miss.
- **Google:** caching is implicit on Gemini 2.5 and newer. Explicit cache objects with paid storage exist only for Gemini 2.5 and 3.

One independent study measured 41–80% cost savings. Field reports show frequent unexplained misses.

## The shared mechanism

Each provider caches a prefix, meaning the prompt from its start up to some point. OpenAI states the rule plainly: "Cache reuse requires the entire rendered prefix to match" ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)). Anthropic requires the prompt to be 100% identical up to the marked block, images included ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)). Google treats cached content as a prefix and advises putting large shared content first ([Google Cloud](https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/context-cache/context-cache-overview)).

The practical rule is the same at all three:

- Put static content first: tools, instructions and reference documents.
- Put anything that changes per request last.

## Anthropic (Claude API)

**Turning it on.** Caching is opt-in on the Messages API, and there are two modes ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)):

- **Automatic caching:** one top-level `cache_control` field. The API places a breakpoint on the last cacheable block and moves it forward as the conversation grows.
- **Explicit caching:** `cache_control` on individual content blocks.

A request may carry up to 4 breakpoints. The automatic breakpoint uses one of the 4 slots. Adding it to 4 explicit breakpoints returns a 400 error.

**How the prefix is matched.** The prefix runs in a fixed order: tools, then system, then messages, up to and including the marked block. An entry is written only at a breakpoint. It is keyed by a hash of the prefix that ends there. On a read, the API checks back at most 20 block positions per breakpoint for an earlier entry. Placing a breakpoint on a block that changes every request, such as one holding a timestamp, means every request pays for a write and none gets a read ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

**Minimum length.** Prompts below the minimum are processed uncached and return no error ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)):

| Minimum | Models |
|---|---|
| 512 tokens | Claude 5 generation: Fable and Mythos 5/5.1/5.2, Opus 5 and 5.5, Sonnet 5.5, Haiku 5.5 |
| 1,024 tokens | Opus 4.8, Sonnet 5, Sonnet 4.6/4.5, Opus 4.1/4, Sonnet 4 |
| 2,048 tokens | Mythos Preview, Opus 4.7 |
| 4,096 tokens | Opus 4.6, Opus 4.5, Haiku 4.5 |

**Lifetime and price.**

- **Lifetime:** the default is 5 minutes, refreshed free on each use. The clock starts at the start of the request, so generation time uses up part of the window. Set `"ttl": "1h"` for one hour. When lifetimes are mixed, 1-hour entries must come before 5-minute ones ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).
- **Writes:** 1.25x base input for 5 minutes, 2x for 1 hour.
- **Reads:**
  - 0.1x for most models.
  - 0.05x for Opus 5.5 and Sonnet 5.5.
  - 0.025x for Fable and Mythos 5.1/5.2.
- **Example:** Opus 5.5 is $4 per million input tokens, $5 for a 5-minute write, $8 for a 1-hour write and $0.20 for a hit.
- **Break-even and discounts:** caching pays off after one read with the 5-minute lifetime and after two with the 1-hour lifetime. The multipliers stack with the Batch API discount ([Anthropic pricing](https://platform.claude.com/docs/en/about-claude/pricing)).

**Usage fields.** `total_input_tokens = cache_read_input_tokens + cache_creation_input_tokens + input_tokens`. A `cache_creation` object splits writes into `ephemeral_5m_input_tokens` and `ephemeral_1h_input_tokens`. If both cache fields are 0, nothing was cached ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

**Other platforms.**

- **Amazon Bedrock:** caching uses `cachePoint` (Converse API) or `cache_control` (InvokeModel), with up to 4 checkpoints. An entry lives on the server that processed the request, so routing to another server or region writes a new entry. Automatic caching is listed only for some models ([AWS](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)).
- **Google Cloud:** caches are scoped to a project. Google states a flat "90% cheaper" read price and bills these models itself ([Google Cloud](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/partner-models/claude/prompt-caching)).

## OpenAI (API and Azure OpenAI)

**Default behavior.** Caching is on by default for supported models, with reused tokens "discounted up to 95%" ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)).

**Before GPT-5.6.** Caching is implicit only, and there is no write charge.

- OpenAI places breakpoints at model-specific intervals, for example 2,048 tokens for GPT-5.5.
- `cached_tokens` is rounded down to a multiple of 128.
- The minimum length "varies by request settings."
- **Retention:** `in_memory` typically keeps entries 5–10 minutes idle, up to one hour. `24h` typically keeps them about 30 minutes, up to 24 hours ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)).
- **Defaults, per the changelog:**
  - Since May 29, 2026, `24h` is the default for organizations without Zero Data Retention (ZDR).
  - GPT-5.5 supports only extended caching (Apr 24, 2026).

  ([OpenAI changelog](https://developers.openai.com/api/docs/changelog.md))

**GPT-5.6 and later.** Explicit controls arrived on Jul 9, 2026 ([changelog](https://developers.openai.com/api/docs/changelog.md)).

- **Minimum:** 1,024 tokens.
- **Modes:** `prompt_cache_options.mode` is `implicit` or `explicit`. In explicit mode with no breakpoints, nothing is cached. A request can create up to four cache writes.
- **Writes:** 1.25x input for the default 30-minute lifetime, and 2.5x for 12 hours in the Responses API.
- **Reads:** 0.1x, or 0.05x on GPT-6.2 Astra, GPT-6.2 Sol, GPT-6.1 Sol and GPT-6.1 Terra ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)).
- **12-hour caching** launched on Oct 20, 2026 ([changelog](https://developers.openai.com/api/docs/changelog.md)).
- **Example:** gpt-6.2-sol lists $2.00 input, $0.10 cached, $2.50 for a 30-minute write and $5.00 for a 12-hour write per million tokens ([OpenAI pricing](https://developers.openai.com/api/docs/pricing.md)).

**Routing.** Cached state lives on individual machines. Traffic above about 15 requests per minute can overflow to machines without the entry ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)).

- Before GPT-5.6, send a stable `prompt_cache_key` to route related requests together. Keep each key to about 15 requests per minute and split heavier traffic across keys.
- From GPT-5.6, routing is automatic. The key only separates cache accounting, which also helps prevent cache-hit probing across users.

**Usage fields.** Hits appear in `usage.input_tokens_details.cached_tokens` (Responses API). Writes appear in `cache_write_tokens`, split into `ttl_30m_tokens` and `ttl_12h_tokens`. Chat Completions uses `usage.prompt_tokens_details` ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)).

**Azure OpenAI** (page updated 2026-11-06) differs in several ways ([Microsoft](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)):

- Retention defaults to `in_memory` for gpt-5.4 and older.
- 12-hour write charges apply from November 1, 2026.
- Caches are not shared between Azure subscriptions.

## Google (Gemini API and Vertex AI)

**Two mechanisms.** Google's Gemini Developer API guide describes ([Google](https://aistudio.google.com/docs/caching.md?generate-content=true)):

- **Implicit caching:** automatic on Gemini 2.5 and newer, with no guaranteed saving.
- **Explicit caching:** manual, on Gemini 3 and 2.5, with a guaranteed saving. It is not supported for Gemini 4.

The Interactions API supports only implicit caching ([Google](https://ai.google.dev/gemini-api/docs/caching.md.txt)).

**Implicit minimums.** The two Google platforms disagree for some models:

- **Gemini API:** 4,096 tokens for Gemini 4 models, 3.8 Flash, 3.6 Flash and 3.1 Pro Preview; 2,048 for 2.5 Flash and Pro ([Google](https://aistudio.google.com/docs/caching.md?generate-content=true)).
- **Vertex AI** (now called Gemini Enterprise Agent Platform, page updated 2026-11-24): 6,144 tokens for 3.0 Flash Preview, 3.1 Pro Preview, 3.7 Flash and 3.8 Flash; 4,096 for other Gemini 3 and 4 models; 2,048 for Gemini 2 ([Google Cloud](https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/context-cache/context-cache-overview)).

**Implicit discounts and lifetime on Vertex AI.**

- Discounts are 95% for Gemini 4, 90% for Gemini 3 and 2.5, and 75% for Gemini 2.
- Two tiers, in-memory and durable, are both on by default.
- An entry lasts at most 24 hours, and most are evicted sooner ([Google Cloud](https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/context-cache/context-cache-overview)).

**Gemini 4 conversations.** The full previous request is cached only if the new request adds at least 2,050 tokens. Otherwise the last 2,050 tokens are re-processed at full price ([Google](https://aistudio.google.com/docs/caching.md?generate-content=true)).

**Usage fields.** Hits appear in `cachedContentTokenCount` on generateContent, and in `usage.total_cached_tokens` on the Interactions API ([Google](https://ai.google.dev/gemini-api/docs/caching.md.txt)).

**Explicit caching** (v1beta on the Gemini API) ([Google](https://aistudio.google.com/docs/caching.md?generate-content=true)):

- **Create:** `client.caches.create` or `POST /v1beta/cachedContents`.
- **Use:** pass `cached_content` in the request.
- **Lifetime:** the TTL defaults to 1 hour.
- **Manage:** caches can be listed, inspected and deleted. Only `ttl` or `expire_time` can be updated.
- **Billing:** implicit caching does not apply alongside an explicit cache, so extra input tokens are billed at the standard rate.
- **Locked fields:** the API reference marks `model`, `systemInstruction`, `tools` and `toolConfig` as immutable. A cache works only with the model it was created for ([API reference](https://aistudio.google.com/api-reference/caching.md)).
- **On Vertex AI:** do not re-specify those fields in a request that uses the cache. After expiry, a cache cannot be used or updated and must be recreated ([Google Cloud](https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/context-cache/context-cache-use)).

**Pricing on the Gemini API.**

- Gemini 2.5 Pro: cached tokens cost $0.125 per million (≤200k-token prompts) and $0.25 above that. Storage is $4.50 per million tokens per hour.
- Gemini 4 Carbon: implicit cached input is $0.10 per million through Nov 30, 2026, and $0.20 from Dec 1, 2026 ([Google pricing](https://ai.google.dev/gemini-api/docs/pricing.md.txt)).

## Side-by-side

| | Anthropic | OpenAI | Google |
|---|---|---|---|
| Default | Opt-in | Automatic | Implicit automatic (2.5+) |
| Explicit control | `cache_control`, up to 4 breakpoints | GPT-5.6+: explicit mode, up to 4 writes per request | CachedContent objects (2.5/3 only) |
| Minimum | 512–4,096 by model | 1,024 (GPT-5.6+) | 2,048–6,144 by model and platform |
| Lifetime | 5 min (refreshed) or 1 h | 30 min or 12 h (5.6+); in_memory/24h earlier | Implicit ≤24 h (Vertex); explicit TTL, default 1 h |
| Write cost | 1.25x / 2x | 1.25x / 2.5x (5.6+); none earlier | Standard input; storage per hour for explicit |
| Read cost | 0.1x, 0.05x or 0.025x | 0.1x or 0.05x (5.6+) | 75–95% off by generation |
| Hit field | `cache_read_input_tokens` | `cached_tokens` | `cachedContentTokenCount` |

Sources: [Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching), [OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md), [Google Cloud](https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/context-cache/context-cache-overview).

## What invalidates the cache

**Anthropic.** Anthropic's documentation ranks invalidations by how much of the cache they break ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)):

- **Everything (tools, system and messages caches):**
  - Changing tool names, descriptions or parameters.
  - Changing the model, since the cache is per-model ([diagnostics](https://platform.claude.com/docs/en/build-with-claude/cache-diagnostics)).
- **System and messages caches:**
  - Toggling web search or citations.
  - Switching between fast and standard speed.
  - Toggling web fetch ([tool-use page](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-use-with-prompt-caching)).
- **Messages cache only:**
  - Changing `tool_choice` or `disable_parallel_tool_use`.
  - Adding or removing images.
- **Thinking settings:** any change to the thinking configuration or the effort level should be treated as invalidating the whole cache ([Thinking](https://platform.claude.com/docs/en/build-with-claude/thinking)).
- **Older models:** on models outside Opus 4.5+, Sonnet 4.6+, Haiku 5.5, Fable and Mythos, adding non-tool-result user content strips earlier thinking blocks and invalidates the messages cache.
- **Other causes:**
  - Parallel requests sent before the first response starts.
  - JSON keys serialized in random order, as in Go and Swift.

**OpenAI.** Settings that break the prefix ([OpenAI](https://developers.openai.com/api/docs/guides/keep-prefix-unchanged.md)):

- The model.
- Tools: names, descriptions, schemas and ordering.
- `parallel_tool_calls`.
- The Structured Outputs schema (`text.format`).
- `reasoning.effort` and `text.verbosity`.
- Compaction.
- Truncating old tool outputs, downsizing earlier images, or editing earlier developer messages.

Prompt Cache Diagnostics also reports `prompt_cache_key_changed` and `service_tier_changed` ([diagnostics](https://developers.openai.com/api/docs/guides/prompt-caching/diagnostics.md)). Three less obvious misses ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)):

- Extending an existing message moves its breakpoint inside the message.
- Switching to explicit-only mode skips implicit entries written earlier.
- Overflow routing above about 15 requests per minute sends requests to machines without the entry.

Azure adds that image `detail` must match across requests ([Microsoft](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)).

**Google.** Google publishes no single list of invalidation causes. From its docs, the causes are:

- Any change to the prefix.
- Expiry.
- For explicit caches, a different model, system instruction, tools or tool config, all of which are fixed at creation ([API reference](https://aistudio.google.com/api-reference/caching.md)).

**What independent tests show.**

- **Savings:** PwC researchers (Jan 2026, over 500 agent sessions) measured 41–80% cost savings and 13–31% faster time to first token ([arXiv](https://arxiv.org/html/2601.06007v2)).
  - By model: 79–81% for GPT-5.2, 78–79% for Claude Sonnet 4.5, and 28–41% for Gemini 2.5 Pro.
  - Caching dynamic tool results made GPT-4o's latency 8.8% worse.
  - They name timestamps, session IDs and user data in the system prompt as common cache-breakers.
- **Timestamps and key order:** Manus (Jul 2025) reports that a timestamp at the start of the system prompt "kills your cache hit rate," and that unstable JSON key order breaks the cache silently ([Manus](https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus)).
- **Tool reordering:** in a Claude Code report, reordering tools caused about 56k-token misses on every resume. Sorting the list cut writes from 56,296 tokens to 32 ([GitHub](https://github.com/anthropics/claude-code/issues/49038)).
- **Lifetime too short for idle gaps:** a Claude Code user estimated 17.1% overpayment after writes moved to the 5-minute lifetime. Anthropic said the change lowers total cost ([GitHub](https://github.com/anthropics/claude-code/issues/46829)).
- **Misses on identical prefixes at OpenAI:** a user saw `cached_tokens` intermittently at 0 on byte-identical prefixes. OpenAI Support said hits are not guaranteed ([forum](https://community.openai.com/t/prompt-caching-returns-cached-tokens-0-intermittently-same-static-prefix-same-prompt-cache-key/1386029)).
- **Model switch:** switching from gpt-5.4-mini to gpt-5.4-nano dropped hits from over 90% to 0% on the same prompts ([forum](https://community.openai.com/t/switching-to-gpt5-4-nano-results-in-0-cache-hit-rate/1379973)).
- **Gemini prompt size:** Vercel maintainers saw Gemini 3 Flash Preview miss at 1,271 tokens and hit at 5,091, with tools ruled out as the cause ([GitHub](https://github.com/vercel/ai/issues/11513)).
- **Gemini hit-rate swings:** a gemini-3.5-flash-lite user's hit rate fell from about 89% to about 0% between October 10 and 27, 2026 ([forum](https://discuss.ai.google.dev/t/has-anyone-gotten-implicit-caching-to-work/142699)).

## Scope and isolation

- **Anthropic:** caches are never shared between organizations. On the Claude API, Claude Platform on AWS and Foundry, they are also separated by workspace. On Bedrock and Google-managed Google Cloud, they are separated by organization only. Anthropic says the KV cache is held in memory only and is eligible for ZDR ([Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).
- **OpenAI:** caches are not shared across organizations or regional processing boundaries. Encrypted KV tensors may sit in GPU-local storage for up to 24 hours ([OpenAI](https://developers.openai.com/api/docs/guides/prompt-caching.md)).
- **Google:** caches are isolated by project on both Vertex AI and the Gemini API. On Vertex AI, the durable tier stores KV data at rest for up to 24 hours and can be turned off ([Google Cloud](https://docs.cloud.google.com/gemini-enterprise-agent-platform/resources/zero-data-retention)).
- **Independent audit:** Stanford researchers' timing tests in 2024 confirmed per-organization sharing at Anthropic and OpenAI, matching their documentation ([arXiv](https://arxiv.org/html/2502.07776v2)).

## What is uncertain

- **Gemini minimums conflict.** The Gemini API says 4,096 tokens for 3.8 Flash and 3.1 Pro Preview, while Vertex AI says 6,144. Users observed first hits at about 4,192 tokens on Flash previews and about 8,161 on 3.1 Pro preview ([forum](https://discuss.ai.google.dev/t/has-anyone-gotten-implicit-caching-to-work/142699)). A gateway test, run by the gateway's own company, saw no hits below 5,000 tokens on 3.8 Flash ([LaoZhang](https://blog.laozhang.ai/en/posts/gemini-context-caching)).
- **Opus 4.7 minimum.** Anthropic lists 2,048 tokens; AWS's Bedrock table lists 4,096. The sources do not say whether this is a real platform difference.
- **Claude read prices on Google Cloud.** Google's flat 90% read discount does not match Anthropic's 0.05x and 0.025x rates for newer models.
- **OpenAI 12-hour caching in Chat Completions** is unresolved. The request-level `ttl` accepts only `30m`, but the per-breakpoint `ttl` accepts `12h`. The breakpoint lookback is also inconsistent: "first 2 and latest 50" in the guide versus "latest 80" in the API reference ([reference](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create.md)).
- **`prompt_cache_key` isolation is contested.** One user saw about 45% hits with a distinct key on every call ([forum](https://community.openai.com/t/does-prompt-cache-key-guarantee-that-two-calls-will-have-distinct-caches/1389870)).
- **Gemini model changes.** No Google page says whether a model alias moving to a new version, such as the announced Dec 1, 2026 rerouting, breaks existing caches.
- **Gemini implicit misses.** A Google maintainer filed an internal bug about random implicit misses. Routing across instances is suspected but not confirmed ([GitHub](https://github.com/googleapis/python-genai/issues/1880)).
- **Dates.** Most vendor pages carry no update date. No large independent measurement of production hit rates exists for any of the three providers.
