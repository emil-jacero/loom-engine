# OpenAI and Azure OpenAI Prompt Caching

Current state as of 2026-11-18. Primary sources were the OpenAI prompt caching guide, the OpenAI pricing page, and the Microsoft Learn Azure OpenAI prompt caching page (last updated 2026-11-06). Two OpenAI cookbook pages dated 2025 are marked as older. Where the OpenAI and Azure docs disagree, both are reported and the conflict is flagged.

Sources used:
- OpenAI guide: [developers.openai.com prompt-caching](https://developers.openai.com/api/docs/guides/prompt-caching)
- OpenAI pricing: [developers.openai.com pricing](https://developers.openai.com/api/docs/pricing)
- Azure: [learn.microsoft.com Foundry prompt caching](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- OpenAI cookbook, Responses API reasoning items (archived, about May 2025): [cookbook reasoning_items](https://developers.openai.com/cookbook/examples/responses_api/reasoning_items)
- OpenAI preserved reasoning guide: [preserved-reasoning](https://developers.openai.com/api/docs/guides/preserved-reasoning)

## Model generations and what applies

The docs split behavior into two generations. Most numbers below depend on which one a model belongs to.

- **GPT-5.6 and later** (including the GPT-6.x names listed in the pricing page): new retention control `prompt_cache_options.ttl`, explicit breakpoints, cache writes billed separately, no 128-token rounding.
- **GPT-5.5 and earlier**: automatic caching, `prompt_cache_retention` (`in_memory` or `24h`), no cache-write charge, `cached_tokens` rounded down to multiples of 128.

## Automatic caching: minimum length, increments, retention, discount

### Takeaway
Caching is on by default for supported models and needs no code change. Pre-5.6 models have no fixed 1,024-token minimum in the current OpenAI guide. The guide says the minimum "varies by request settings." Retention for those models is `in_memory` or `24h`, and the default depends on org Zero Data Retention (ZDR) status, which the two providers describe differently. Discounts vary by model from 50% to 95%.

### Cited Findings
- Prompt caching is "enabled by default for supported OpenAI models." — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- GPT-5.6 and later: "The minimum cacheable prompt length is 1,024 tokens," counted over visible input tokens only; hidden OpenAI system tokens do not count. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Earlier models: "the minimum cacheable input length varies with request settings, including tools, images, output schemas, reasoning effort, and verbosity." — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Azure's current page says "A request needs at least 1,024 tokens to qualify" and that "the first 1,024 tokens in the prompt must be identical." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching); contradicted in part by [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching) for pre-5.6 models (variable minimum).
- Increments, pre-5.6: Azure says "On GPT-5.5 and earlier models, cache hits after the first 1,024 tokens occur in 128-token increments." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching). OpenAI says GPT-5.5 and GPT-5.5 Pro use "implicit breakpoints at regular 2,048-token intervals," and other earlier models use "model-dependent intervals" — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching). **Conflict on GPT-5.5 increment size (128 vs 2,048).**
- Increments, GPT-5.6 and later: no rounding, and "no interval" in implicit mode, with a breakpoint at the end of the latest eligible message — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching).
- In-memory retention, pre-5.6: OpenAI says entries "typically remain active for around 5 to 10 minutes of inactivity, up to one hour." Azure says the same: "typically clears caches within 5 to 10 minutes of inactivity and always removes them within one hour of the cache's last use" — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching); [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching).
- 24h retention, pre-5.6: OpenAI says `24h` "typically keeps entries available for around 30 minutes and can retain them for up to 24 hours." Azure says "up to a maximum of 24 hours." The "around 30 minutes" typical lifetime is only in the OpenAI text — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching).
- Default retention, pre-5.6: OpenAI says "Organizations without Zero Data Retention enabled default to 24h" and "Organizations with Zero Data Retention enabled default to in_memory." — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching). Azure says "For gpt-5.4 and older models, if you don't specify a retention policy, the default is in_memory," and "For gpt-5.5, extended retention is enabled by default." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching). **Conflict on the default for pre-5.5 models (OpenAI: org-dependent, 24h without ZDR; Azure: in_memory).**
- Retention support, OpenAI list: gpt-5.5, gpt-5.5-pro, gpt-5.4, gpt-5.2, gpt-5.1-codex-max, gpt-5.1, gpt-5.1-codex, gpt-5.1-codex-mini, gpt-5.1-chat-latest, gpt-5, gpt-5-codex, gpt-4.1. GPT-5.5 and GPT-5.5 Pro support only `24h`. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching). Azure's list is similar but adds gpt-5.3-codex and omits gpt-5.5-pro and gpt-5.1-chat-latest — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching).
- Pricing for pre-5.6 models: OpenAI's pricing page gives "Model-dependent cached-input rate" in the guide and per-model cached input prices on the pricing page. Figures from the pricing page (per 1M input tokens, Standard tier, short context ≤272K): gpt-5 $1.25 input / $0.125 cached (90% off); gpt-5.4 $2.50 / $0.25 (90%); gpt-5.2 $1.75 / $0.175 (90%); gpt-4.1 $2.00 / $0.50 (75%); gpt-4o $2.50 / $1.25 (50%); gpt-4o-mini $0.15 / $0.075 (50%); o3 $2.00 / $0.50 (75%). — [OpenAI pricing](https://developers.openai.com/api/docs/pricing)
- No cache-write charge for pre-5.6 models: Azure says "Models before the GPT-5.6 family don't charge extra to write to the cache." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching); the OpenAI pricing table lists no cache-write price for these models ("-") — [OpenAI pricing](https://developers.openai.com/api/docs/pricing).
- Discount for GPT-5.6 and later: cache reads are "0.1× the ordinary input rate" on most models and 0.05× on GPT-6.2 Astra, GPT-6.2 Sol, GPT-6.1 Sol, and GPT-6.1 Terra. The guide says caching can be "discounted up to 95%." — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching). The pricing table shows gpt-5.6-sol cached input $0.40 vs $4.00 input (90%) and gpt-6.1-terra $0.05 vs $1.00 (95%) — [OpenAI pricing](https://developers.openai.com/api/docs/pricing).
- Azure's FAQ: extended retention on Azure "temporarily stores data on GPU machines" and stays in-region only for Regional Standard or Regional Provisioned deployments — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching).

### Inferences
- The 1,024-token floor is stated firmly only for GPT-5.6 and later. For earlier models, treat 1,024 as a common rule of thumb, not a guarantee; the documented minimum depends on tools, images, and output schemas.
- For the "is this a real hit" question, the GPT-5.5 increment conflict matters more than the minimum, because it sets the granularity of `cached_tokens`. A test on a specific deployment will settle it.
- The pricing table implies pre-5.6 discounts range from 50% (gpt-4o family) to 90% (gpt-5 family). Anything quoted as a single "75%" figure is model-specific.

### Gaps
- No official figure for the pre-5.6 minimum or increment that applies across all models. Would need a controlled test.
- Azure's Foundry docs and the OpenAI docs disagree on the default retention policy for pre-5.5 models. Not resolvable from docs alone. Check the org's ZDR setting and the actual `usage` output.
- Long-context (>272K) rates exist but were not extracted.

## prompt_cache_key, routing, prefix matching, and invalidation

### Takeaway
Matching is exact-prefix over the full rendered prompt. Caches live on individual machines, so routing matters. `prompt_cache_key` affects routing but does not pin a request to a machine or guarantee a hit. Anything that changes tools, the output schema, reasoning effort, verbosity, or the prefix bytes causes a miss from that point.

### Cited Findings
- "Cache reuse requires the entire rendered prefix to match." — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Settings that affect the prefix: `model`, `tools` (names, descriptions, schemas, ordering), `parallel_tool_calls`, `text.format` (Structured Outputs), `reasoning.effort`, `text.verbosity`, and `context_management` (compaction). — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Structured Outputs: Azure says "Structured output schema is appended as a prefix to the system message." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Images: Azure lists images in user messages as cacheable, and says "The detail parameter must be set the same across requests." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching). The OpenAI guide lists images as eligible prefix content and notes they affect the minimum length for earlier models, but does not list them as invalidators.
- Routing: "Caches live on individual machines. Traffic above 15 requests per minute can lead to overflow routing." Routing depends on machine load, a hash of the initial tokens after hidden content (including tool definitions), and any supplied `prompt_cache_key`. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- `prompt_cache_key`: "Keys influence routing; they do not pin requests to a machine or guarantee a cache hit." Earlier models: use a stable key, about 15 requests per minute per key, partitioned deterministically. GPT-5.6 and later: the key is optional and used for separate cache accounting, not optimization. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching); Azure gives the same ~15 RPM figure — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching).
- Caches are not shared across organizations or regional processing boundaries. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Azure: caches are not shared between Azure subscriptions. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Best practice: stable content first, dynamic content last, append-only conversation context. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching); [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Mid-conversation fixes: on GPT-6+ use `configuration_update` to change reasoning effort without rewriting the prefix — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching).
- Anecdotal: a community thread reports `cached_tokens=0` intermittently with the same static prefix and same `prompt_cache_key` — [OpenAI forum](https://community.openai.com/t/prompt-caching-returns-cached-tokens-0-intermittently-same-static-prefix-same-prompt-cache-key/1386029/2). Single report, not confirmed by docs.

### Inferences
- The effective hit rate for a shared prefix depends on request rate per (prefix, key). Above roughly 15 RPM per prefix+key, overflow routing can cause misses. Partitioning by key is the documented lever.
- Tool definitions are a common accidental invalidator: any change to tool ordering or descriptions (including dynamically generated ones) breaks the prefix even when the user text is identical.

### Gaps
- Whether the 15 RPM figure applies to pre-5.6 and 5.6+ equally; the docs state it for both only loosely.
- Exact byte-level details of "hidden system tokens" are not documented.
- The Azure community report that image content silently disables caching (cache_write_tokens=0) was not confirmed in official docs. The search turned up the thread only as a snippet, not as a fetched page, so no link is cited.

## Reasoning models and the Responses API (previous_response_id, encrypted reasoning items)

### Takeaway
OpenAI's current guidance is that reasoning items are part of the prefix and that changing an earlier prefix drops later reasoning items and reduces cache reuse. `previous_response_id` gives the model access to prior reasoning items when responses are stored. The 2025 cookbook says that omitting reasoning items from the prompt prevents a full cache hit. Current OpenAI text is less specific about exact mechanics. Verify on live traffic.

### Cited Findings
- Preserved reasoning: "the API will drop reasoning items that follow a prefix change as part of our safeguards." "A reasoning item's prefix is the conversation history that comes before it." "Keeping the prefix intact has long been a best practice for prompt caching." "a change to the prefix can cut cache reuse from that point onward." — [OpenAI preserved reasoning](https://developers.openai.com/api/docs/guides/preserved-reasoning)
- Preserved reasoning: dropping reasoning "can increase token usage, cost, and latency." — [OpenAI preserved reasoning](https://developers.openai.com/api/docs/guides/preserved-reasoning)
- Cookbook (archived, about May 2025): "cannot achieve a full cache hit, because those reasoning items are missing from the prompt." Also: "including them is harmless." — [OpenAI cookbook](https://developers.openai.com/cookbook/examples/responses_api/reasoning_items)
- Cookbook: add `["reasoning.encrypted_content"]` to `include` to receive encrypted reasoning items that can be passed back later. — [OpenAI cookbook](https://developers.openai.com/cookbook/examples/responses_api/reasoning_items)
- Cookbook: "If you use `previous_response_id` for multi-turn conversations, the model will automatically have access to all previously produced reasoning items." — [OpenAI cookbook](https://developers.openai.com/cookbook/examples/responses_api/reasoning_items)
- Cookbook: "For ZDR organizations, OpenAI enforces `store=false` automatically," and encrypted reasoning is "decrypted in-memory (never written to disk)." — [OpenAI cookbook](https://developers.openai.com/cookbook/examples/responses_api/reasoning_items)
- Cookbook test (archived): "switching from the Completions API to the Responses API boosted cache utilization from 40% to 80%." — [OpenAI cookbook](https://developers.openai.com/cookbook/examples/responses_api/reasoning_items). Single internal test, not a general guarantee.
- Current guide: top-level `instructions` "do not carry over with `previous_response_id`." — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Current guide: "All prompt caching features are compatible with Zero Data Retention (ZDR)." KV tensors may be stored as encrypted application state in GPU-local storage, with a maximum retention of 24 hours. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Current guide (GPT-6.2 and later): top-level `instructions` are appended after `input` and billed at the uncached rate. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Forum thread, unverified: a poster reports `include` of encrypted content does not work with `store: true`. Not found in official docs. — [OpenAI forum search snippet](https://community.openai.com/t/one-potential-cause-of-item-rs-xx-of-type-reasoning-was-provided-without-its-required-following-item-error-stateless-using-agents-sdk/1370540) (cited only as a pointer; the claim itself was not verified).

### Inferences
- With stored responses and `previous_response_id`, the server carries reasoning items forward, so the client does not have to echo them. That's the most reliable way to keep the prefix stable across turns.
- In stateless or ZDR mode (`store=false`), the client must pass encrypted reasoning items back in order. Any reordering or dropping of those items changes the prefix and breaks the hit.
- The "reasoning items cause misses" effect is strongest when the client rewrites or truncates history. Append-only history is the safe pattern.

### Gaps
- No official statement in the current docs on how `previous_response_id` interacts with cache hits specifically. The current preserved-reasoning guide discusses prefix and reasoning reuse, not cache hit rates directly.
- Whether the cookbook's "reasoning items ignored and removed" behavior for turn 1 still matches current API behavior. The cookbook is archived, so treat it as older.
- Whether `previous_response_id` changes billing for cached reasoning tokens. Not documented in the fetched pages.

## Cache hit reporting (cached_tokens in usage)

### Takeaway
Hits are reported in the usage object as cached input tokens. The field path differs between Responses and Chat Completions, and pre-5.6 values are rounded to 128-token multiples. Write counts appear only for GPT-5.6 and later.

### Cited Findings
- Responses API: `usage.input_tokens_details.cached_tokens`. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Chat Completions: `usage.prompt_tokens_details.cached_tokens`, shown in an Azure example that also includes `cache_write_tokens` on GPT-5.6 and later. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Write counts: `usage.input_tokens_details.cache_write_tokens`, with `cache_write_tokens_details.ttl_30m_tokens` and `ttl_12h_tokens` on GPT-5.6 and later Responses API. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Pre-5.6: `cached_tokens` excludes hidden system tokens, is measured to the last matched breakpoint, and is rounded down to a multiple of 128. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching); Azure gives the 128-token rounding — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- GPT-5.6 and later: reports the exact eligible boundary, excluding hidden tokens. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- "A single character difference in the first 1,024 tokens results in a cache miss, which is characterized by a `cached_tokens` value of 0." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Cached tokens still count toward tokens-per-minute rate limits. — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)
- Azure's dashboard and tooling: OpenAI's guide references a Prompt Caching Dashboard for hit rates and "Prompt Cache Diagnostics" for diagnosing misses (named in search snippets only, not fetched). — [OpenAI guide](https://developers.openai.com/api/docs/guides/prompt-caching)

### Inferences
- Logging `cached_tokens` per request, along with `prompt_cache_key` and the first divergence point, is the practical way to find invalidators. Diagnostics tools in the OpenAI guide exist for this.
- Because pre-5.6 values are rounded and exclude hidden tokens, a "cached_tokens=0" on a short prompt is not necessarily a miss; check the total against the minimum.

### Gaps
- The exact Chat Completions field name for OpenAI-direct (not Azure) was taken from the Azure example, not from an OpenAI-hosted schema page.
- Diagnostics tool output format not documented in fetched text.

## Azure OpenAI differences

### Takeaway
Azure follows the same automatic model and the same two retention modes. The main differences are deployment-type dependencies (Standard, Regional, Data Zone, PTU), a deployment-name substitution for `model`, a gating difference on breakpoints and `prompt_cache_options` for PTU, and data residency rules for extended retention. Azure's text on cache-write billing for GPT-5.6 and later starts November 1, 2026.

### Cited Findings
- Azure uses the same request structures as OpenAI, with `model` set to the deployment name. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Azure does not currently support `prompt_cache_options` or `prompt_cache_breakpoint` on models before GPT-5.6; requests with these return a 400. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- PTU-M: GPT-6 and newer support breakpoints on provisioned managed deployments; GPT-5.6 and earlier do not. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- On provisioned deployments, cached input tokens don't consume PTU capacity for models before GPT-6. GPT-6 and newer count cache reads and writes at normalized token weights. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- "Charges for 12-hour prompt cache writes apply to usage starting November 1, 2026." — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Data residency: in-memory caching is compatible with all data residency regions. Extended caching stays within the data zone for Data Zone Standard and Data Zone Provisioned, and within the region for Regional Standard and Regional Provisioned. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Azure's breakpoint limits: up to four new cache writes per request; `implicit` mode uses one slot for the latest message, leaving three for explicit breakpoints; reads consider up to the latest 50 breakpoints. — [Azure](https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/prompt-caching)
- Azure's older (outdated) page listed specific supported models (o1-preview, o1-mini, gpt-4o, gpt-4o-mini) and said there was no opt-out; the current page supersedes it. — [Azure older page cited in search results](https://learn.microsoft.com/en-us/azure/ai-services/openai/how-to/prompt-caching), not fetched.
- Azure Q&A (community, not official): one user reported OpenAI showed about 70% cached tokens while Azure showed 0.1% over ~50 calls; an answer said Azure takes time to surface cached tokens. Not verified.
- Azure semantic caching (APIM policy, preview since May 2024) is a separate feature based on embedding similarity, not prompt caching. — [Azure search result](https://mc.merill.net/message/AZ-public-preview-azure-openai-semantic-caching-policy-in-azure-api-management), not fetched.

### Inferences
- Azure's behavior on retention defaults for pre-5.5 models (in_memory per the Azure page) may differ from OpenAI-direct for ZDR-off orgs (24h). Anyone migrating between the two should set `prompt_cache_retention` explicitly.
- The Azure PTU cache-read exemption means cache effects on capacity planning differ materially between Standard and PTU for pre-GPT-6 models.

### Gaps
- Azure's Foundry text says `gpt-5.5` has extended retention enabled by default, while OpenAI's guide says GPT-5.5 supports only `24h`. Both agree GPT-5.5 is 24h-only in effect but disagree on wording; not a real conflict in behavior, but the exact default-setting logic was not verified against a live deployment.
- Exact Azure pricing for GPT-5.6 cache writes was not extracted (Azure says "see the pricing page").

## Conflicts and caveats (summary)

- Retention default for pre-5.6 models: OpenAI org-dependent (24h without ZDR) vs Azure in_memory.
- GPT-5.5 increment: Azure 128 tokens vs OpenAI 2,048 tokens.
- Minimum length for pre-5.6: OpenAI "varies by request settings" vs Azure fixed 1,024.
- The 2025 cookbook and search snippets have secondary-source prices (for example, a third-party listing of gpt-5.6-terra at $2.50 / $0.25 / $15.00). The official pricing table lists gpt-5.6-terra at $2.00 / $0.20 / $12.00. The official table was used here.
- Forum reports of intermittent zero hits, Azure image-caching disablement, and encrypted include with `store: true` are unverified.
