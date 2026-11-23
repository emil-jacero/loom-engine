# Prompt caching at Anthropic, OpenAI and Google: how it works and what breaks it

All three providers cache the processed state of a repeated prompt **prefix**. A later request gets a hit only if its opening tokens match a cached entry exactly. Anthropic lets you mark cache points with `cache_control`, either automatically or with up to 4 explicit breakpoints. Writes cost extra (1.25× for a 5-minute TTL, 2× for 1 hour) and reads are steeply discounted. OpenAI caches automatically and routes requests by a prefix hash. Its newest models add priced writes and 30-minute or 12-hour TTLs. Google has automatic "implicit" caching on Gemini 2.5 and newer, plus "explicit" cache objects with a TTL and a storage fee. Explicit caches are not available on Gemini 4. At all three, the cache breaks when anything changes before the cache point: tool definitions, system text, images, model, or some request settings. It also breaks when the entry expires or is evicted, or when traffic lands on a different machine.

## The shared mechanism: exact prefix matching

All three systems reuse work on the start of a prompt, not on arbitrary repeated text.

- **Anthropic** caches a prefix made of `tools`, then `system`, then `messages`, in that order, up to and including the block marked with `cache_control`. A hit requires "100% identical prompt segments up to the breakpoint," and caching does not change the response ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).
- **OpenAI** states that "the prompt cache stores key-value (KV) tensors, not the tokens themselves." The entire rendered prefix must match up to a breakpoint, and caching is on by default for supported models ([OpenAI docs](https://developers.openai.com/api/docs/guides/prompt-caching)).
- **Google** tells developers to put large, common content at the start of the prompt and to send requests with similar prefixes close together in time ([Gemini API caching docs](https://aistudio.google.com/docs/caching)).

The practical rule is the same everywhere. Put stable content first (tools, system instructions, documents) and variable content (the user's question, timestamps) last.

## Comparison at a glance

| Aspect | Anthropic (Claude API) | OpenAI | Google (Gemini API / Vertex AI) |
|---|---|---|---|
| How you turn it on | Top-level `cache_control` (automatic) or up to 4 block-level breakpoints ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)) | On by default; optional `prompt_cache_key` ([source](https://developers.openai.com/api/docs/guides/prompt-caching)) | Implicit is on by default for Gemini 2.5+; explicit uses `cachedContents` objects ([source](https://aistudio.google.com/docs/caching?generate-content=true)) |
| Minimum length | 512 to 4,096 tokens depending on model ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)) | 1,024 visible tokens on GPT-5.6+; varies on earlier models ([source](https://developers.openai.com/api/docs/guides/prompt-caching)) | 2,048 (Gemini 2.5) or 4,096 (Gemini 3/4 listed) ([source](https://aistudio.google.com/docs/caching)) |
| Lifetime | 5 min (default, refreshed on use) or 1 h ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)) | Older: `in_memory` (~5–10 min, up to 1 h) or `24h`; GPT-5.6+: `30m` default or `12h` ([source](https://developers.openai.com/api/docs/guides/prompt-caching)) | Implicit: up to 24 h, usually less (Vertex); explicit: 1 h default, no min/max bounds ([Vertex](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview), [Gemini API](https://aistudio.google.com/docs/caching?generate-content=true)) |
| Write cost | 1.25× (5 min) or 2× (1 h) base input ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)) | None on older models; 1.25× (30 min) or 2.5× (12 h) on GPT-5.6+ ([source](https://developers.openai.com/api/docs/guides/prompt-caching)) | Standard input price; Vertex adds 1.25× writes for Gemini 4 Hydrogen+ from Jan 12, 2027 ([source](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)) |
| Read cost | 0.1× by default; 0.05× or 0.025× on some models ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)) | "Up to 95%" off; 0.1× (0.05× some) on GPT-5.6+ ([source](https://developers.openai.com/api/docs/guides/prompt-caching)) | 90% off on Gemini 2.5+, 75% on 2.0 (Vertex) ([source](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)) |
| Storage fee | None | None | Explicit caches only, billed per token-hour ([source](https://aistudio.google.com/docs/pricing)) |
| Isolation | Per organization; per workspace on some platforms ([source](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)) | Per organization and regional boundary ([source](https://developers.openai.com/api/docs/guides/prompt-caching)) | Per project on Vertex ([source](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)) |
| Usage field | `cache_creation_input_tokens`, `cache_read_input_tokens` | `usage.input_tokens_details.cached_tokens` (+ `cache_write_tokens` on newer models) | `usage.total_cached_tokens` (Interactions API); `cachedContentTokenCount` in metadata ([source](https://aistudio.google.com/docs/caching)) |

## Anthropic

**Turning it on.** Automatic caching uses one top-level field, `{"cache_control": {"type": "ephemeral"}}`. The system "automatically applies the cache breakpoint to the last cacheable block and moves it forward as conversations grow." Explicit breakpoints go on individual content blocks, with a maximum of 4, and automatic caching takes one of those slots. Automatic caching is not available on Amazon Bedrock's `bedrock-runtime`, which returns a 400 error ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

**How lookups work.** "Cache writes occur only at your breakpoint," and each one stores a cumulative hash of the prefix. "Cache reads look backward" from the breakpoint one block at a time, but "the lookback window is 20 blocks." In a long, growing conversation, a single breakpoint at the end can therefore move past every earlier write. The docs recommend adding a second, earlier breakpoint ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

**Lifetime.** The default 5-minute TTL "is refreshed for no additional cost each time the cached content is used." A 1-hour TTL (`"ttl": "1h"`) costs more. The TTL starts at the *start* of the request, so after a 4-minute streamed response a follow-up has about one minute left. When TTLs are mixed, 1-hour entries must come before 5-minute ones ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

**Pricing and thresholds.** Writes cost 1.25× base input (5 min) or 2× (1 h). Reads cost 0.1× by default, 0.05× for Opus 5.5 and Sonnet 5.5, and 0.025× for the Fable/Mythos 5.1–5.2 models. These multipliers stack with batch and long-context pricing. The minimum cacheable length is 512 tokens on current models (Opus 5.5, Sonnet 5.5, Haiku 5.5 and others), 1,024 on Sonnet 5 and Opus 4.8, 2,048 on Opus 4.7, and 4,096 on Opus 4.5/4.6 and Haiku 4.5. Prompts below the minimum are processed without caching, and no error is returned ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

**Other behaviors.** A cache entry becomes available only after the first response starts, so parallel requests fired at once will all miss. You can pre-warm a cache by sending `max_tokens: 0` with a breakpoint on the shared prefix, and no output tokens are billed for it ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

## OpenAI

**Routing is the key detail.** Caches live on individual machines. Requests are routed by machine load and by a hash of the initial tokens, including tool definitions, plus the optional `prompt_cache_key`. Traffic above roughly 15 requests per minute can overflow to other machines. The guidance is to "aim for about 15 requests per minute in total across all prefixes using each key." Before GPT-5.6, a stable key improves routing but "doesn't guarantee a hit." On GPT-5.6 and later, the key is not needed for hit rates, but it helps separate cache accounting per user and prevents cache-hit probing across users ([OpenAI docs](https://developers.openai.com/api/docs/guides/prompt-caching)).

**Two generations of controls.** On earlier models, `prompt_cache_retention` offers `in_memory` (entries "typically last about 5 to 10 minutes of inactivity, up to one hour") or `24h`. Organizations without Zero Data Retention default to `24h`, and those with ZDR default to `in_memory`. Writes are free and reads get a model-specific discount. GPT-5.6 and later replace this with `prompt_cache_options.ttl` set to `"30m"` (the default) or `"12h"`, with writes at 1.25× or 2.5× and reads at 0.1× (0.05× on some models). The write price replaces the uncached rate rather than adding to it ([OpenAI docs](https://developers.openai.com/api/docs/guides/prompt-caching)).

**Accounting.** Earlier models report `cached_tokens` rounded down to a multiple of 128. GPT-5.6 and later report the exact boundary. Cached tokens still count toward tokens-per-minute rate limits, and caches cannot be cleared manually. Cached data is stored as encrypted KV tensors in GPU-local storage for at most 24 hours and is compatible with ZDR ([OpenAI docs](https://developers.openai.com/api/docs/guides/prompt-caching)).

## Google Gemini

**Implicit caching** "is enabled by default for all Gemini 2.5 and newer models." It requires at least 2,048 tokens on Gemini 2.5 Flash/Pro and 4,096 on the Gemini 3 and 4 models listed. The Gemini API caching page says only that "we automatically pass on cost savings" and that there is no cost-saving guarantee ([Gemini API caching docs](https://aistudio.google.com/docs/caching?generate-content=true)). Vertex AI documents a "90% discount on cached tokens." Implicit prefixes there expire within 24 hours at most, and most are evicted sooner ([Vertex AI docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)).

There is a Gemini 4 rule for agent loops: "Gemini caches the full previous request only if the new request adds at least 2,050 tokens." When less is added, the last 2,050 tokens of the previous request are reprocessed at the standard rate ([Gemini API caching docs](https://aistudio.google.com/docs/caching)).

**Explicit caching** means you create a `cachedContents` object (`client.caches.create()` or POST `v1beta/cachedContents`) with the model, system instruction and contents. You then pass its `name` as `cached_content`. "If not set, the TTL defaults to 1 hour," and "there are no minimum or maximum bounds on the TTL." Explicit caching works on Gemini 3 and 2.5 through `generateContent`. It is not supported on Gemini 4 or in the Interactions API ([Gemini API caching docs](https://aistudio.google.com/docs/caching?generate-content=true)).

Billing has three parts: cached tokens, storage time (billed by TTL), and normal input/output. "Implicit caching doesn't apply when a request uses an explicit cache," so any extra tokens sent with an explicit cache are billed at the standard rate ([Gemini API caching docs](https://aistudio.google.com/docs/caching?generate-content=true)). Google's pricing page lists storage at $1.00 per 1M tokens per hour for most Flash/Flash-Lite models and $4.50 for Gemini 3.1 Pro Preview and 2.5 Pro. Gemini 3.8/3.6 Flash storage is $0.50 through Dec 31, 2026, doubling to $1.00 from Jan 1, 2027 ([Gemini pricing](https://aistudio.google.com/docs/pricing)). On Vertex, explicit reads get 90% off on Gemini 2.5+ and 75% on 2.0. Caches are isolated by project number and "never shared across projects" ([Vertex AI docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)).

## What invalidates the cache

### Anthropic: a hierarchy

A change at one level invalidates that level and every level after it (tools → system → messages) ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)):

| Change | Tools cache | System cache | Messages cache |
|---|---|---|---|
| Tool definitions (names, descriptions, parameters) | Invalidated | Invalidated | Invalidated |
| Web search, citations or speed (`fast`) toggle | Kept | Invalidated | Invalidated |
| `tool_choice`, or images added or removed anywhere | Kept | Kept | Invalidated |
| Dropped thinking blocks | Kept | Kept | Invalidated |
| Thinking parameters, `effort` | Model-specific | Model-specific | Invalidated |

Other ways to lose the cache on Anthropic ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)):

- **A breakpoint on content that changes every request**, such as a block containing a timestamp. The docs call this a "common mistake." Automatic caching fails the same way if the last block changes each time.
- **Unstable key order** in serialized `tool_use` input, a known risk in languages like Swift or Go.
- **Growth beyond the 20-block lookback** without an earlier breakpoint.
- **Thinking blocks stripped** on older models when a new user turn that is not a tool result is added. Opus 4.5+, Sonnet 4.6+, Haiku 5.5 and the Fable/Mythos models keep them by default.
- **TTL expiry**, timed from the start of the request.

Mid-conversation `role: "system"` messages can add instructions *without* invalidating earlier caches on supported models, but not on Sonnet 5 ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

### OpenAI

The documented invalidators ([OpenAI docs](https://developers.openai.com/api/docs/guides/prompt-caching)):

- Changing the **model**.
- Changing **tool names, descriptions, schemas or ordering**, or `parallel_tool_calls`.
- Changing `text.format` (structured output schema), `reasoning.effort` or `text.verbosity`. On GPT-6+, appending a format update keeps the original schema in the prefix.
- **Compaction** through `context_management`.
- Any content change before the breakpoint.
- **Extending an existing message** instead of appending a new one, because the old boundary no longer falls at a message end.
- Switching to explicit-only mode without a breakpoint at the matching boundary.
- Separately, **overflow routing** above about 15 requests per minute per key, and eviction after the retention window.

### Google

- **Prefix changes.** Implicit hits depend on a shared opening, so reordering or editing early content defeats them ([Gemini API caching docs](https://aistudio.google.com/docs/caching)).
- **Eviction.** Implicit entries are evicted automatically "when capacity is reclaimed" ([Vertex AI docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)).
- **Small turns on Gemini 4.** Turns that add fewer than 2,050 tokens lose part of the cache ([Gemini API caching docs](https://aistudio.google.com/docs/caching)).
- **Explicit caches are immutable.** Only the TTL or `expire_time` can be updated, so changing contents means creating a new cache. Caches end on TTL expiry or manual deletion ([Gemini API caching docs](https://aistudio.google.com/docs/caching?generate-content=true)).
- **Changed Cloud Storage sources.** On Vertex, modifying a Cloud Storage object a cache was built from "can make the cache unusable" ([Vertex AI docs](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)).

## Practical guidance

- **Order content from stable to volatile:** tools, system, reference documents, conversation history, then the new user turn. All three providers reward this.
- **Freeze tool definitions and their serialization order.** Tool changes invalidate everything at Anthropic and are named invalidators at OpenAI.
- **Keep request-level settings fixed within a session.** Effort, verbosity, output schema, `tool_choice` and thinking parameters all affect caching.
- **Choose a TTL to match traffic gaps.** A 5-minute (Anthropic) or 30-minute (OpenAI GPT-5.6+) default suits chat. Longer TTLs cost more per write. Google's explicit caches charge for every hour they are stored.
- **Check the usage fields** rather than assuming hits. Anthropic notes that if both cache fields are 0, nothing was cached ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).

## What is uncertain

- **Gemini API discount.** The Gemini API caching page gives no discount percentage for implicit hits. The 90% figure comes from Vertex AI, and whether it applies identically to the Gemini Developer API is not stated ([Gemini API caching docs](https://aistudio.google.com/docs/caching)).
- **Gemini minimum lengths.** The two Google sources disagree. The Gemini API page lists 4,096 tokens for Gemini 3.8 Flash and 3.1 Pro Preview ([source](https://aistudio.google.com/docs/caching)), while Vertex AI lists 6,144 for those models ([source](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)). Explicit-cache minimums are described only as varying "by model."
- **Gemini 4 pricing.** Storage prices for Gemini 4 models are not listed. Gemini 4 Carbon/Argon cache prices change on Dec 1, 2026 ([Gemini pricing](https://aistudio.google.com/docs/pricing)). Vertex's 1.25× cache-write charge from Jan 12, 2027 has no stated equivalent on the Gemini Developer API.
- **Google invalidation rules.** Google publishes no list of which request settings (tools, generation config, safety settings) break an implicit cache, unlike Anthropic and OpenAI.
- **Exact eviction timing.** OpenAI gives "typical" retention figures. Google says implicit entries are mostly evicted before 24 hours. Neither guarantees how long an entry survives.
- **Anthropic's "model-specific" cells.** The docs mark the effects of thinking and effort changes as "model-specific" without listing each model's behavior in the summarized portion ([Anthropic docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)).
- **Isolation on the Gemini Developer API.** Per-project isolation is documented for Vertex AI. The equivalent boundary for Gemini API keys is not stated in the sources.
