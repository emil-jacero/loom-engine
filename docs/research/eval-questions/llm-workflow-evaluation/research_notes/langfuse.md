# Langfuse: LLM Engineering and Evaluation Platform

Snapshot date: research performed 2026-11-18. Pages were read via fetch of the live docs and changelog; pricing and docs pages carry no visible version date, so treat them as "as of fetch." Items from search snippets only (not fetched) are marked.

## Key Question 1: Data model (traces, observations, generations, sessions, scores, datasets, prompts)

### Takeaway
Langfuse models an application run as a trace (one request or operation) containing nested observations (spans, generations, events, tool calls, retrieval steps). Sessions group traces into multi-turn interactions. Scores, datasets, experiments and prompts are separate first-class objects that attach to or reference this trace data.

### Cited Findings
- Observations are the individual steps (LLM calls, tool calls, retrieval); "observation" is the general term, with generation, event and span as observation types. Traces are "the logical grouping of all observations that share the same `trace_id`." — [Langfuse data model docs](https://langfuse.com/docs/observability/data-model)
- Sessions are optional groupings of traces, recommended for multi-turn conversations or workflows; a session contains one or more traces. — [Data model docs](https://langfuse.com/docs/observability/data-model)
- Attributes: environments, tags, user, metadata (free-form key-value), releases and versions. Trace-level attributes (`user_id`, `session_id`, `tags`, `metadata`) are propagated to every observation by the SDKs. Langfuse stores one observations table with a copy of trace-level attributes per row for query speed. — [Data model docs](https://langfuse.com/docs/observability/data-model)
- The data model page does not define scores or a detailed user model; those are on linked feature pages. — [Data model docs](https://langfuse.com/docs/observability/data-model)
- Datasets are reusable sets of test cases, buildable from production examples, used to run offline experiments before shipping. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- Dataset versioning: experiments can run against a specific dataset version (Feb 2026 changelog), described as enabling regression testing while the dataset keeps changing. Seen in search snippet, not fetched. — [Changelog 2026-02-11](https://langfuse.com/changelog/2026-02-11-versioned-dataset-experiments)
- Experiments were rebuilt as a top-level feature in April 2026; previously they were coupled to datasets. Seen in search snippet, not fetched. — [Changelog 2026-04-13](https://langfuse.com/changelog/2026-04-13-experiments-rebuild)
- Multi-modal datasets added June 2026 for SDK-based experiments (Python SDK 4.10.0+ or JS/TS @langfuse/client 5.6.0+); UI-based experiments do not yet support media attachments. Seen in search snippet, not fetched. — [Changelog 2026-06-23](https://langfuse.com/changelog/2026-06-23-multi-modal-datasets)
- Prompt management: prompts are stored, versioned and retrieved centrally; non-technical users edit in the UI while apps fetch the latest version. Version control uses labels (e.g., production) to manage deployments across environments. Prompts can be linked to traces to analyze performance by prompt version. SDKs cache prompts client-side. — [Prompt management overview](https://langfuse.com/docs/prompt-management/overview)
- Prompt management page does not describe a playground, A/B testing or percentage rollouts; label-based versioning is the only described deployment mechanism. — [Prompt management overview](https://langfuse.com/docs/prompt-management/overview)

### Inferences
- The trace/observation model is close to OpenTelemetry spans; the data model is a tracing model with evaluation layered on top, not an eval-first model. A team building its own "Lab" would likely reuse trace storage and treat datasets and runs as a separate schema.
- Experiments-as-dataset-runs is the closest Langfuse analogue to a "Lab run," but the run itself is a re-execution against dataset inputs, not a replay of a recorded production trace.

### Gaps
- Exact schema of dataset items, dataset run objects and score objects (fields, cardinality) was not retrieved; the API reference should be checked before any design decision.
- Whether a run can reference the exact recorded trace it came from was not verified.

## Key Question 2: Evaluation (LLM-as-judge, annotation, user feedback, experiments, replay)

### Takeaway
Langfuse covers the common eval loop: datasets, experiments (UI, SDK, OTel), LLM-as-judge evaluators on live traces, code evaluators, human annotation queues, and scores from any source. Experiment comparison is a side-by-side and summary-statistics view, with CI gating. It does not describe statistical significance tests, and it does not describe a replay or re-run-with-changes feature beyond running the application against a dataset.

### Cited Findings
- Experiments run the application on a dataset to compare prompt, model or code changes side by side, via UI, SDK, or OpenTelemetry. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- CI: the `langfuse/experiment-action` GitHub Action can fail a PR when a script raises `RegressionError` after a score crosses a threshold. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- LLM-as-a-judge: model-based evaluators score live production traces automatically. The page mentions decision-model evaluators and says a judge can be calibrated by checking agreement against human labels. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- Scores can come from the UI, API/SDK, LLM judges, code evaluators (deterministic checks), or human annotators. Text scores hold open-ended notes. Score Analytics shows trends over time and human-vs-AI agreement. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- Annotation queues let reviewers rate traces manually and review experiment answers; comparison results can be shared with QA teams. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- Oct 19, 2026 experiments update: score charting across runs; baseline comparison with per-score summary statistics showing improved/regressed; item-by-item comparison of two or more runs with selectable metric columns; threshold filtering of items below a score, within one run or across runs; keyboard-driven annotation (human score, corrected output, comment) from the comparison view. — [Changelog 2026-10-19](https://langfuse.com/changelog/2026-10-19-experiments)
- The Oct 2026 changelog states nothing about statistical significance, confidence intervals, re-running experiments, or replay. — [Changelog 2026-10-19](https://langfuse.com/changelog/2026-10-19-experiments)
- July 2026: public API endpoints to fetch experiments and items; MCP server exposes experiment results to AI agents. Seen in search snippet, not fetched. — [Changelog 2026-07-07](https://langfuse.com/changelog/2026-07-07-experiments-public-api-and-mcp)
- May 2026: experiments CI/CD integration and a launch-week mention of code evaluators and an LLM-as-judge calibration skill. Seen in search snippets only, not fetched. — [Launch Week 5 recap](https://langfuse.com/blog/2026-05-31-langfuse-may-update)
- Replay: the evaluation overview does not describe a replay feature. The closest match is running the existing application against a pre-defined dataset. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview)
- Competitor-authored comparisons (vendor positioning, treat as claims): LangChain says online deterministic evals were not yet available and annotation queue docs do not mention routing rules; Galileo says Langfuse lacks runtime intervention, proprietary eval models, and automated metric generation; Confident AI says non-technical users cannot run full eval cycles independently. — [LangChain comparison](https://www.langchain.com/articles/langsmith-vs-langfuse); [Galileo](https://galileo.ai/blog/best-langfuse-alternatives); [Confident AI](https://www.confident-ai.com/knowledge-base/top-langfuse-alternatives-and-competitors-compared)
- Note on conflict: LangChain's claim that online deterministic evals are unavailable may be stale given the code-evaluator and CI features above. Not resolved.

### Inferences
- Langfuse's evaluation is strong on score storage, comparison views and CI regression gating, and weaker on the explicit "fork and re-run this trace with a changed prompt, then compare" workflow. A team needing that would need to build it on top of the dataset-run API.
- Because comparisons are summary-statistic and threshold based, a team making decisions on small datasets would need to add its own significance testing (e.g., paired bootstrap or McNemar-style tests on item scores), which Langfuse does not appear to provide.

### Gaps
- No evidence found of significance testing, confidence intervals, or variance reporting in experiments. Not confirmed absent from the API either.
- Whether experiments can reuse the exact recorded inputs and tool-call sequences of a production trace (true replay) was not verified.
- Annotation queue routing, assignment and inter-rater agreement features were not detailed on the fetched page.

## Key Question 3: Architecture and self-hosting

### Takeaway
Self-hosting needs Langfuse Web, Langfuse Worker, PostgreSQL, ClickHouse, Redis/Valkey and S3-compatible blob storage. Kubernetes with Helm is the production path; Docker Compose is single-VM only. Resource sizing is not stated on the self-hosting page, and the stack is heavier than a pure-Postgres app.

### Cited Findings
- Components: Web (UI and APIs), Worker (async event processing), PostgreSQL (transactional data), ClickHouse (traces, observations, scores), Redis/Valkey (cache and job queue), S3/blob storage (raw events, multi-modal attachments, large exports). — [Self-hosting docs](https://langfuse.com/self-hosting)
- Optional: LLM provider API (BYO; used by Web for playground and by Worker for evaluations); Langfuse AI Gateway (beta). — [Self-hosting docs](https://langfuse.com/self-hosting)
- Deployment: Langfuse Cloud (managed); Docker Compose (local/single VM, explicitly no HA, scaling or backups); Kubernetes via Helm for production, with AWS, Azure, GCP as production options and Render and Railway as community-supported. — [Self-hosting docs](https://langfuse.com/self-hosting)
- Resource requirements (CPU, memory, storage sizing) are not on the self-hosting page; it links to per-component infra pages. — [Self-hosting docs](https://langfuse.com/self-hosting)
- OpenTelemetry: OTLP traces accepted at `/api/public/otel` over HTTP/JSON or HTTP/protobuf; gRPC not yet supported; Basic Auth with API keys. Header `x-langfuse-ingestion-version: 4` gives real-time display; without it, up to 10 minutes. Self-hosted requires v3.22.0+. — [OpenTelemetry docs](https://langfuse.com/docs/opentelemetry/get-started)
- GenAI semantic conventions map to Langfuse fields (`gen_ai.request.model` to model, `gen_ai.prompt`/`completion` to input/output, `gen_ai.usage.*` to usage). Explicit `langfuse.*` attributes take precedence. — [OpenTelemetry docs](https://langfuse.com/docs/opentelemetry/get-started)
- OTel caveats: trace-level attributes (userId, sessionId, metadata, tags) must be set on every span to be reliably filterable (use Baggage or SDK helpers); unprefixed attributes are not filterable; collector-side span filtering can produce incomplete traces because a root span is required; trace-level input/output deprecated in v4; legacy `/api/public/ingestion` endpoint replaced by OTLP. — [OpenTelemetry docs](https://langfuse.com/docs/opentelemetry/get-started)
- Langfuse has a Japan cloud region (April 2026 changelog banner). Seen in search snippet only. — [Changelog 2026-04-13](https://langfuse.com/changelog/2026-04-13-experiments-rebuild)

### Inferences
- The operational cost of self-hosting is dominated by ClickHouse and Postgres administration plus the worker queue. A team without ClickHouse experience should price that in, or use Cloud.
- OTel ingestion makes Langfuse usable as a trace sink for an existing OTel pipeline, which lowers lock-in on the instrumentation side but not on the eval side.

### Gaps
- No published sizing numbers for CPU, RAM, or ClickHouse storage in the fetched content. The infrastructure sub-pages were not fetched.
- Upgrade and migration paths for self-hosted ClickHouse schema changes were not checked.

## Key Question 4: Licensing and pricing

### Takeaway
The core repo is MIT with the `ee/` folders excluded, and enterprise-only features are gated by a license key. Cloud pricing is tiered from free (Hobby) to $2,499/month (Enterprise), with usage-based overage.

### Cited Findings
- Repository is "MIT licensed, except for the `ee` folders"; the `ee` license terms are in the LICENSE file and docs, not reproduced on the README. Star count shown at fetch: ~37.6k. — [GitHub repo](https://github.com/langfuse/langfuse)
- Self-hosting page: some add-on features require a license key; features marked (EE) include Organization Creators, Instance Management API and UI Customization. — [Self-hosting docs](https://langfuse.com/self-hosting)
- Cloud pricing (undated page): Hobby free, 50k units/month, no overage (usage stops), 30-day data access, 2 users. Core $29/month, 100k units, $8 per 100k overage, 90-day access, unlimited users. Pro $199/month, 100k units, $8 per 100k overage, 3-year access, unlimited annotation queues, SOC2/ISO27001 reports, HIPAA BAA available. Enterprise $2,499/month, audit logs, SCIM API, custom rate limits, SLAs, named lead support engineer. — [Pricing page](https://langfuse.com/pricing)
- Overage graduated per 100k units: $8.00 (100k to 1M), $7.00 (1M to 10M), $6.50 (10M to 50M), $6.00 (50M+). — [Pricing page](https://langfuse.com/pricing)
- Add-ons: Teams ($300/month on Pro) adds Enterprise SSO, SSO enforcement, fine-grained RBAC, protected prompt labels, project-level RBAC, scheduled export to blob storage. — [Pricing page](https://langfuse.com/pricing)
- Discounts: startups 50% off year one; open-source projects $300/month in credits in year one; non-profits $199/month credits. — [Pricing page](https://langfuse.com/pricing)

### Inferences
- The fine-grained RBAC, SSO and SCIM controls are paywalled; a team wanting an internal eval tool with SSO-by-default would hit the Teams or Enterprise tier, or self-host the MIT core and build around the `ee` gating.
- "Unlimited annotation queues" is a Pro-tier feature, which matters if annotation is a core workflow.

### Gaps
- Exact list of which features sit in `ee/` vs core was not enumerated.
- Pricing page has no visible date; current figures should be re-checked before a purchase decision.

## Key Question 5: Limits (what Langfuse does not do)

### Takeaway
Langfuse is a strong observability plus offline-eval-with-datasets tool. The documented gaps relevant to the "Lab" decision are: no described trace replay or fork-and-rerun, no described statistical significance testing, and a less opinionated eval pipeline that teams assemble themselves. Some competitor claims are dated or contested.

### Cited Findings
- No replay or re-run-with-changes feature described in evaluation docs or the Oct 2026 changelog. — [Evaluation overview](https://langfuse.com/docs/evaluation/overview); [Changelog 2026-10-19](https://langfuse.com/changelog/2026-10-19-experiments)
- No significance testing or confidence intervals described in the experiments changelog. — [Changelog 2026-10-19](https://langfuse.com/changelog/2026-10-19-experiments)
- No playground, A/B testing or rollout feature described on prompt management page. — [Prompt management overview](https://langfuse.com/docs/prompt-management/overview)
- Evaluation framework is less opinionated than LangSmith's, so teams assemble their own pipelines; self-hosting requires operational investment. — [CubeAPM comparison](https://cubeapm.com/?p=32646) (vendor-adjacent, treat as opinion)
- Vendor-specific assets such as prompt registries and eval suites do not automatically migrate between tools. — [Pydantic review](https://www.plushcap.com/content/pydantic/blog/pydantic-the-best-langfuse-alternatives-in-2026-honestly-compared) (secondary aggregator)
- OTel-specific limits: trace-level attributes need propagation; span-level collector filtering breaks traces; gRPC not supported. — [OpenTelemetry docs](https://langfuse.com/docs/opentelemetry/get-started)

### Inferences
- The most likely gap for a team building an offline Lab is the "re-run this recorded production workflow with a changed step, then diff outcomes with statistics" loop. Langfuse covers the dataset-plus-run-plus-score part, so a custom Lab would mainly add replay-from-trace, step-level forking and statistical comparison.
- Langfuse's experiment comparison (per-item diff, baseline, thresholds) may cover much of the day-to-day review need, so the build case rests on the replay and statistics gaps, not on comparison UI.

### Gaps
- No independent, high-volume user review data found. Gartner lists 5 ratings; AI Tools Atlas gives 5.7/10 (low confidence). [Gartner](https://www.gartner.com/reviews/product/langfuse-658437652/alternatives); [AI Tools Atlas](https://aitoolsatlas.ai/tools/langfuse/pros-cons)
- Competitor comparisons (Galileo, LangChain, Confident AI, PostHog, Braintrust-adjacent posts) are vendor positioning and were not independently verified.
- Did not verify whether Langfuse's "experiments" can be pointed at a trace's recorded tool outputs to simulate a replay.

## Sources not yet verified
- Langfuse docs for datasets, scores and annotation queues API (only summarized via the evaluation overview).
- Langfuse infra sizing pages (containers, PostgreSQL, ClickHouse, cache, blob storage).
- Full changelog for May 2026 CI integration (snippet only).
