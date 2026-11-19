# Gemini and Other Providers: Prompt Caching (state as of Nov 2026)

Scope: Gemini (Gemini API / AI Studio and Vertex AI), other hosted providers, open-source inference servers, and gateways. Figures are as reported by the fetched pages. Items marked **[unverified]** come from a single fetch with no independent confirmation, or conflict with another source. Items marked **[older]** describe launch-era or superseded information.

## Gemini: implicit vs explicit caching (Gemini API and Vertex AI)

### Takeaway
Gemini has two modes. Implicit caching is on by default for 2.5-and-newer models, with no storage fee; the Vertex page gives a 90% discount on cached tokens, while OpenRouter's table lists 0.25x (75% off) for the same tier, so the discount figure is unresolved. Explicit caching (the CachedContent object) adds a per-hour storage fee, a configurable TTL, and a stronger guarantee. Minimum-token thresholds and some prices differ between the AI Studio and Vertex pages, so check the live pages before quoting a number.

### Cited Findings

**Implicit caching**
- Enabled by default for all Gemini 2.5 and newer models. No configuration needed. Cost savings pass through automatically on a hit. Supports stateful (`previous_interaction_id`) and stateless conversations. — [AI Studio caching docs](https://aistudio.google.com/docs/caching) (redirect target of ai.google.dev/gemini-api/docs/caching)
- Minimum input tokens per the AI Studio page: Gemini 4 Carbon / Argon / Hydrogen 4,096; Gemini 3.8 Flash 4,096; Gemini 3.6 Flash 4,096; Gemini 3.1 Pro Preview 4,096; Gemini 2.5 Flash 2,048; Gemini 2.5 Pro 2,048. — [AI Studio caching docs](https://aistudio.google.com/docs/caching)
- Vertex page gives different minimums: Gemini 3 (with exceptions) and Gemini 4 at 4,096; Gemini 3.0 Flash Preview, 3.1 Pro Preview, 3.7 Flash and 3.8 Flash at 6,144 (implicit only); Gemini 2 family at 2,048. **[unverified / conflicting]** — [Vertex context caching overview](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)
- Launch-era minimums (May 2025): 1,024 for 2.5 Flash and 2,048 for 2.5 Pro, per the launch announcement. **[older]** — [Gemini 2.5 implicit caching launch](https://developers.googleblog.com/en/gemini-2-5-models-now-support-implicit-caching/); the search result for this query also reported an older docs version listing 1,024 / 4,096. **[older]**
- Implicit cache lifetime: up to 24 hours per the Vertex page. Vertex also says prefixes can be evicted before the 24h maximum. — [Vertex overview](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview). OpenRouter's doc, however, says the implicit TTL "is on average 3-5 minutes, but will vary." **[conflicting]** — [OpenRouter prompt caching](https://openrouter.ai/docs/guides/best-practices/prompt-caching)
- Best-practice guidance from the AI Studio page: put large common content at the start of the prompt and send requests with similar prefixes close together in time.
- Gemini 4 multi-turn/agent loops (AI Studio page): the full previous request is cached only if the new request adds at least 2,050 tokens. Model output, thoughts and function results count toward that. Smaller additions reprocess the last 2,050 tokens at standard input rate. — [AI Studio caching docs](https://aistudio.google.com/docs/caching)
- Implicit caching storage: no separate storage charge (Vertex page). The Vertex page says the implicit discount is 90%. OpenRouter lists Gemini 2.5+ implicit reads at 0.25x (i.e., 75% off), which conflicts with the 90% figure. **[conflicting]**

**Explicit caching (CachedContent)**
- Default TTL 60 minutes; no maximum; minimum TTL 1 minute. TTL is updated by setting an expiration time on the cache object. — [Vertex overview](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)
- Storage is billed by how long the cache is kept. Read discount per the Vertex page: 90% on Gemini 2.5+ and 75% on Gemini 2.0. — [Vertex overview](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)
- Explicit caching is not supported in the Interactions API or for Gemini 4 models. It is available on supported Gemini 3 and 2.5 models through generateContent. — [AI Studio caching docs](https://aistudio.google.com/docs/caching)
- Vertex: starting Jan 12, 2027, Gemini 4 Hydrogen and later will have TTL configuration and cache writes billed by default at 1.25x standard input price; longer retention costs more. Scheduled change, not yet in effect. **[unverified]** — [Vertex overview](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)
- Explicit-cache minimum tokens and storage prices per model are not stated on the AI Studio caching page. The Vertex page is the source for the thresholds above.

**Invalidation**
- Explicit: cache expires or is deleted. Changes to the underlying Cloud Storage objects before the cache expires can make it unusable. — [Vertex overview](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/context-cache/context-cache-overview)
- Implicit: prefix mismatch (exact prefix match needed); eviction before the stated maximum lifetime (per the Vertex page).

**Usage reporting**
- AI Studio page: hits appear in `usage.total_cached_tokens` (Python and JavaScript). It does not mention `cachedContentTokenCount`. **[conflicting naming]**
- Vertex page: `cachedContentTokenCount` in response metadata.

**Pricing (Standard tier, USD per 1M tokens, AI Studio pricing page)** — [AI Studio pricing](https://aistudio.google.com/docs/pricing)

| Model | Cached input (read) | Storage per 1M tokens per hour |
|---|---|---|
| Gemini 4 Carbon / Argon | $0.10 through Nov 30 2026; $0.20 from Dec 1 2026 | not listed (implicit only) |
| Gemini 4 Hydrogen | $0.075 (no date) | not listed (implicit only); free on Free tier |
| Gemini 3.8 Flash / 3.6 Flash | $0.075 through Dec 31 2026; $0.15 from Jan 1 2027 | $0.50 through Dec 31 2026; $1.00 from Jan 1 2027 |
| Gemini 3.5 Flash-Lite | $0.03 | $1.00 |
| Gemini 3.1 Flash-Lite | $0.025 text/image/video; $0.05 audio | $1.00 |
| Gemini 3.1 Pro Preview | $0.20 (<=200k prompt); $0.40 (>200k) | $4.50 |
| Gemini 3 Flash Preview | $0.05 text/image/video; $0.10 audio | $1.00 |
| Gemini 2.5 Pro (deprecated) | $0.125 (<=200k); $0.25 (>200k) | $4.50 |
| Gemini 2.5 Flash (deprecated) | $0.03 text/image/video; $0.10 audio | $1.00 |
| Gemini 2.5 Flash-Lite | $0.01 text/image/video; $0.03 audio | $1.00 |

Batch, Flex and Priority tiers have their own cache rates. The AI Studio pricing page does not state an implicit-caching discount as a percentage. The page was truncated after about 100k characters, so later models were not read. Model names including "Gemini 4" and "Gemini 3.8" are as reported by the fetched page; they were not independently confirmed.

### Inferences
- Gemini's explicit-cache model (time-billed storage, configurable TTL) is structurally different from Anthropic's (write premium, 5m/1h TTL, no storage fee) and OpenAI's (no write fee before GPT-5.6, fixed retention). The comparison should keep the storage-hour term separate.
- Implicit caching is the default path on Gemini 2.5+; the explicit path is mostly needed when the team wants a guarantee or a long TTL. The threshold conflicts above mean any cost model should use the live numbers.

### Gaps
- Could not read the explicit-caching section of the AI Studio caching page in full; the thresholds above come from the Vertex page, which disagrees with AI Studio on several models.
- Implicit-cache discount (90% vs 75%) and implicit lifetime (24h vs 3-5 min) need confirmation from a Google-owned source.
- Gemini 4 model details could not be checked against an independent source.

---

## DeepSeek (disk context caching)

### Takeaway
DeepSeek caching is automatic and on by default, with no code changes. Cache hits are billed at roughly 0.1x of the miss price on the models I could find, but the prices changed several times in 2026. Official DeepSeek pages could not be fetched (connection refused), so the figures below come from third-party sources and are not confirmed.

### Cited Findings
- Cache uses a distributed disk array for content expected to be reused; unused entries are cleared after a period; billing is by actual hits. — [DeepSeek API news, Aug 2024](https://api-docs.deepseek.com/news/news0802.md) (this is the 2024 launch post; **[older]**)
- Caching described as best-effort, with no guaranteed hit rate; one third-party source says a hit requires a full match of a persisted prefix unit. — [Sacra/search summary](https://sacra.com/chat/h/f3d83eec-eca9-4018-a0f4-980bf35d5a4d/) **[unverified]**
- Third-party pricing conflicts: V3.2 cache hit $0.028 vs miss $0.28 per 1M; V4 Pro $0.044 cached vs $1.32 uncached in a September 2026 table; another source gives $0.0145 for V4 Pro hits. — [BenchLM DeepSeek API pricing](https://www.benchlm.ai/deepseek/api-pricing) **[conflicting, unverified]**
- Peak vs off-peak pricing was mentioned in one search summary. **[unverified]**

### Inferences
- The cache hit price is consistently described as about 0.1x of miss price in the older-generation figures, which matches DeepSeek's 2024 launch claim of an order-of-magnitude reduction. The V4-era discount figures vary too much to quote.

### Gaps
- DeepSeek's official pricing and caching docs (api-docs.deepseek.com/guides/kv_cache and /quick_start/pricing) refused the connection. Official numbers were not obtained. Verify before use.
- DeepSeek usage field names (`prompt_cache_hit_tokens` / `prompt_cache_miss_tokens`) were not verified this session.

---

## Other hosted providers

### AWS Bedrock (all models)
- Two modes: implicit (best effort, no request changes) and explicit (cache checkpoints). Support varies by model and API. Explicit caching does not guarantee a hit; the cache entry lives on the server that handled the request, and a request routed elsewhere (including another region) writes a new entry. — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Explicit-cache minimums per checkpoint: 512 to 4,096 tokens depending on model. Amazon Nova: 1K minimum, max 20K, 5-minute TTL, up to 4 checkpoints. Nova also has implicit caching that is not reported in usage fields and not billed as cache reads. — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- TTL: 5 minutes default; 1 hour on supported models via `ttl: "1h"`. Entries with longer TTL must come before shorter TTLs. Cache is not used for batch inference. — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Cache-write billing can be higher than standard input. Cache reads are billed at the model's cache-read rate. — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Usage: `inputTokens` excludes cached tokens; total = inputTokens + cacheReadInputTokens + cacheWriteInputTokens (Converse). — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- OpenAI models on Bedrock: GPT-5.5 and earlier have automatic caching with a 1,024-token minimum and no write fee. GPT-5.6 and later add explicit breakpoints (`prompt_cache_breakpoint`), up to 4 cache writes per request, 1,024-token minimum, 30-minute TTL (only `30m` supported), and cache writes at 1.25x input. — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)
- Bedrock's cache lookback checks about 20 content blocks before a checkpoint. — [Bedrock prompt caching docs](https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html)

### xAI Grok
- Automatic caching is listed as supported. Official caching guide returned 404 at docs.x.ai/docs/guides/caching; minimums, TTL, and header details were not verified. — [OpenRouter prompt caching](https://openrouter.ai/docs/guides/best-practices/prompt-caching) (lists Grok as automatic; writes free, reads 0.25x per OpenRouter's table) **[unverified]**

### Mistral
- Cache hits reported in `usage.prompt_tokens_details.cached_tokens`. Cache blocks are 64 tokens, so cached counts are multiples of 64; prompts under 64 tokens cannot hit. Cached input billed at 10% of standard input. `prompt_cache_key` raises hit chance but does not guarantee one. — [Mistral prompt caching docs](https://docs.mistral.ai/inference/conversations/advanced/prompt-caching) (from search summary; the page itself was not fetched directly)
- Cache lifetime not stated on the official page per the search summary. **[gap]**

### Groq
- Automatic. No extra fee for caching; 50% discount on cached input tokens. Cached data expires after 2 hours without use. Batch discount does not stack with caching (batch tokens billed at 50% regardless of cache). — [Groq prompt caching docs](https://console.groq.com/docs/prompt-caching) (from search summary, not fetched directly). Listed by OpenRouter as automatic for Kimi K2 models; writes free, reads 0.5x per OpenRouter table.

### Fireworks
- Enabled by default for all models and deployments. Default discount 50% on serverless, varying by model. Response headers expose `fireworks-prompt-tokens` and `fireworks-cached-prompt-tokens`. One secondary source says batch and cache discounts combine (additional 50%); not verified against Fireworks docs. — [Fireworks prompt caching docs](https://docs.fireworks.ai/guides/prompt-caching) (search summary only)

### Together AI
- Automatic on serverless and dedicated inference. Discount is model-specific; only models with a cached-input price in the pricing table get the discount. Some third-party guides say Together has no caching; those look outdated against the official doc. — [Together prompt caching docs](https://docs.together.ai/docs/inference/chat/prompt-caching) (search summary only)

### Inferences
- The hosted market has converged on three patterns: automatic prefix caching with a fixed percentage discount (Groq, Fireworks, DeepSeek, Grok, OpenAI pre-5.6), explicit breakpoints with write premiums (Anthropic, Bedrock Claude, Gemini explicit, OpenAI 5.6+ on Bedrock), and time-billed storage (Gemini explicit only in this set).

### Gaps
- Not verified: xAI minimums/TTL; Mistral cache lifetime; Groq/Fireworks/Together exact prices and eligibility from their own pages (only search summaries read).

---

## Open-source inference servers

### Takeaway
All three main open-source servers reuse KV cache for shared prefixes, but at different granularities. vLLM uses hashed fixed-size blocks; SGLang uses a radix tree over tokens; llama.cpp reuses per-slot KV state. Prefix caching only reduces prefill time, not decode.

### Cited Findings

**vLLM automatic prefix caching (APC)**
- APC caches the KV cache of existing queries. A new query that shares a prefix can reuse it and skip recomputing the shared part. Most useful for repeated queries over the same long document and multi-turn conversations. Reduces prefill only, not decoding. — [vLLM APC docs](https://docs.vllm.ai/en/latest/features/automatic_prefix_caching.html) (page dated Nov 12 2026, labeled latest developer preview)
- Enabled with `enable_prefix_caching=True`. The page does not state the default. — [vLLM APC docs](https://docs.vllm.ai/en/latest/features/automatic_prefix_caching.html)
- Hybrid Mamba models: state is stored only at Mamba block boundaries, so hits resume only at block boundaries. Flag `--enable-mamba-shared-prefix-checkpoint` (off by default) adds a checkpoint at the shared-prefix junction under specific conditions. — [vLLM APC docs](https://docs.vllm.ai/en/latest/features/automatic_prefix_caching.html)
- Block size, hashing scheme, LRU eviction, sliding-window and multimodal handling were not on the page (it points to a design doc). **[gap]**

**SGLang RadixAttention**
- RadixAttention caches and reuses prefix KV caches using idle GPU memory. Each radix tree node holds the KV cache for a consecutive span of tokens in GPU memory. Matching is at page granularity when page size > 1. Nodes split to create exact boundaries. — [SGLang HiCache design doc](https://docs.sglang.io/advanced_features/hicache_design.html) (describes RadixAttention as background only)
- Original paper: arXiv:2312.07104 (Zheng et al.; v2 June 6 2024). Abstract claims up to 6.4x throughput over state-of-the-art systems across several workloads. This is a throughput claim across workloads, not a caching-only claim. — [SGLang arXiv abstract](https://arxiv.org/abs/2312.07104) **[older, 2023 paper]**
- Eviction policy (LRU) and cache-aware scheduling for RadixAttention were not confirmed; the HiCache page mentions LRU only for a file backend. **[gap]**

**llama.cpp server prompt cache**
- `--cache-prompt` is on by default. Per-request `cache_prompt` defaults to true and reuses KV cache from a previous request so only the differing suffix is processed. — [llama.cpp server README](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
- Caveat from the docs: with `cache_prompt` enabled, results can be nondeterministic, since logits may not match exactly across batch sizes. — [llama.cpp server README](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
- Slot matching: `-sps` (slot prompt similarity) default 0.10; `-kvu` unified KV is on when slot count is automatic; `--cache-idle-slots` on by default (requires `--cache-ram`); `-cram` cache cap default 8192 MiB; `-ctxcp` 32 checkpoints per slot; `-cms` minimum spacing 8192 tokens. — [llama.cpp server README](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
- `--cache-reuse` (default 0, disabled) sets the minimum chunk size reusable via KV shifting. `tokens_cached` response field counts prompt tokens reused. — [llama.cpp server README](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)

### Inferences
- The shared underlying mechanism is the same: KV tensors for a token prefix are stored and reused when a new request's prefix matches. The differences are block vs tree matching, eviction policy, and whether the cache survives across requests and slots.

### Gaps
- vLLM hash and eviction details; SGLang eviction and scheduling detail (sources above did not contain it). Could fetch the vLLM design doc and SGLang RadixAttention blog in a follow-up.

---

## Gateways and routers

### LiteLLM
- Supports caching passthrough for OpenAI, Anthropic, Google AI Studio, Vertex AI, Bedrock, DeepSeek, and xAI. Uses `cache_control: {"type": "ephemeral"}` markers; for Bedrock it translates them to `cachePoint`. — [LiteLLM prompt caching docs](https://docs.litellm.ai/docs/completion/prompt_caching)
- Silent skip: caching is silently skipped below the provider minimum, with no error. Check the response to confirm. — [LiteLLM prompt caching docs](https://docs.litellm.ai/docs/completion/prompt_caching)
- Gemini/Vertex: `cache_control` makes LiteLLM create an explicit `cachedContents` object (min 1,024 tokens per LiteLLM's note), which moves the marked prefix out of implicit caching and adds storage charges. — [LiteLLM prompt caching docs](https://docs.litellm.ai/docs/completion/prompt_caching)
- Usage fields: `prompt_tokens`, `prompt_tokens_details.cached_tokens`, and `cache_creation_input_tokens` (Anthropic only). Cost via `completion_cost()` or `x-litellm-response-cost` header. — [LiteLLM prompt caching docs](https://docs.litellm.ai/docs/completion/prompt_caching)

### OpenRouter
- Explicit `cache_control` breakpoints supported on Anthropic, Alibaba, Gemini, and OpenAI GPT-5.6+. Automatic/implicit on OpenAI, Grok, Moonshot, Groq (Kimi K2), DeepSeek, Z.AI, and Gemini 2.5+. — [OpenRouter prompt caching](https://openrouter.ai/docs/guides/best-practices/prompt-caching)
- Sticky routing: follow-up requests go to the same provider after a cached request, expiring after 60 minutes of inactivity. Only active when the provider's cache reads are cheaper than regular prompt pricing. Disabled with manual `provider.order`. `session_id` sets the routing key. — [OpenRouter prompt caching](https://openrouter.ai/docs/guides/best-practices/prompt-caching)
- Write/read pricing in OpenRouter's table (may lag provider changes): Anthropic writes 1.25x (5m) or 2x (1h), reads 0.1x; OpenAI reads 0.25x or 0.5x; Grok/Moonshot writes free, reads 0.25x; Groq writes free, reads 0.5x; DeepSeek writes at input price, reads 0.1x; Gemini 2.5+ implicit reads 0.25x; Gemini explicit writes input price plus storage for 5 min, reads 0.25x. — [OpenRouter prompt caching](https://openrouter.ai/docs/guides/best-practices/prompt-caching) **[conflicts with Gemini 90%-off claim on the Google pages; flagged above]**
- Usage fields: `cached_tokens` (reads), `cache_write_tokens` (writes), in `prompt_tokens_details`; `cache_discount` per response. — [OpenRouter prompt caching](https://openrouter.ai/docs/guides/best-practices/prompt-caching)

### Inferences
- Gateways pass the provider's model of caching through rather than unifying it. The caching semantics (TTL, write premium, explicit vs implicit) are still per-provider; the gateway's job is marker translation plus, in OpenRouter's case, routing affinity. That routing affinity is a real cost lever and a source of hit-rate variance that is invisible at the application layer.

### Gaps
- LiteLLM's handling of Gemini explicit-cache TTL and minimums is not described beyond the 1,024 figure.

---

## Cross-cutting notes for the comparison

- **Minimums vary widely**: Gemini 2,048 to 6,144 (implicit, per conflicting pages); Bedrock explicit 512 to 4,096; OpenAI 1,024; Mistral 64-token blocks; LiteLLM says Anthropic 512 to 4,096.
- **Default TTLs**: Gemini implicit "up to 24h" (Google) vs "3-5 min" (OpenRouter); Gemini explicit 60 min default; Bedrock Claude 5m default with 1h option; OpenAI pre-5.6 in-memory ~5-10 min per LiteLLM, OpenAI explicit 30m (5.6+ on Bedrock); Groq 2h idle expiry; Mistral not stated; DeepSeek "unused entries cleared after a period" (length not stated).
- **Invalidation**: Gemini explicit depends on storage object changes and expiration; Bedrock's Converse order (tools -> system -> messages) means changing earlier sections invalidates later caches.
- **Hit guarantees**: Bedrock, DeepSeek, Mistral's `prompt_cache_key`, and OpenAI 5.6+ all document that a cache hit is not guaranteed. Treat reported cached-token counts as the only source of truth.
- **Storage-time billing** is unique to Gemini explicit in this set; every other provider prices writes as a per-token premium or nothing.

## Source status and overall gaps
- Not verifiable this session: DeepSeek official pages (connection refused); xAI caching page (404); Gemini "Gemini 4" and "Gemini 3.8" model names and dated price changes (single source, future-dated relative to Nov 2026).
- Several provider rows (Mistral, Groq, Fireworks, Together, DeepSeek prices) came from search summaries, not direct page reads.
- Researched with about 20 tool calls, past the suggested ~15 budget, to get the Gemini and Bedrock pages.
