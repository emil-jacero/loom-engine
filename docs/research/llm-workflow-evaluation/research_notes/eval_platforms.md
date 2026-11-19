# Evaluation platforms for offline evaluation of LLM prompt, model, tool, and workflow changes

Research cutoff note: sources date to roughly mid-2026 (search results and a few pages). Anything marked "unverified" came only from a search snippet or a third-party page. Live-doc claims were checked with a fetch where stated.

## Key Question 1: Per tool, data model, experiment comparison, human feedback, LLM-as-judge, self-hosting, license

### Takeaway
Every mainstream tool models an evaluation as dataset + task + scorers producing a named experiment/run, and compares experiments side by side on a shared dataset. The differences that matter for this project are self-hosting and license: LangSmith self-hosting requires an Enterprise add-on, Phoenix is source-available (ELv2), Opik and promptfoo are permissive open source, and OpenAI's hosted Evals is being retired.

### Cited Findings

**LangSmith**
- Experiments run on a named dataset; experiments sharing an `experiment_prefix` can be compared in a side-by-side view with regression/improvement coloring against a baseline (the first selected experiment by default) and per-output diffs. [LangSmith compare docs](https://docs.langchain.com/langsmith/compare-experiment-results)
- Self-hosting is "an add-on to the Enterprise plan"; trial needs a license key from sales. Base install runs on Kubernetes; includes observability, evaluation, prompt engineering. [LangSmith self-hosted docs](https://docs.langchain.com/langsmith/self-hosted) (fetched)
- Human feedback, LLM-as-judge, and data model details beyond the above: not verified in this pass (gap).

**Braintrust**
- Offline eval = run a task over a fixed dataset; each run is saved as an experiment; scorers can be code-based or LLM-as-judge. [Braintrust evaluate docs](https://www.braintrust.dev/docs/evaluate) (search snippet)
- The CLI reportedly has a local mode (`--no-send-logs`) for running evals without uploading logs. [Braintrust evaluate docs](https://www.braintrust.dev/docs/evaluate/index.md) (search snippet). Conflicting third-party claim that Braintrust is cloud-first and offline use breaks: [Neural Base review](https://theneuralbase.com/confident-ai/learn/advanced/vs-braintrust-similar-bracket/). The `--no-send-logs` claim is unverified; my fetch of the run-evaluations page was redirected to docs.braintrust.dev and not completed. Verify before relying on it.
- Braintrust's own comparison page says W&B lacks native CI/CD gating on eval results. [Braintrust vs W&B](https://www.braintrust.dev/articles/braintrust-vs-weights-and-biases) (vendor claim)
- License and self-hosting: not verified (gap).

**Arize Phoenix**
- Prompt Playground can replay production traces ("Replay in Playground"), change model/params, and rerun. Also can run a dataset through the playground or attach it to an Experiment. [Phoenix playground (mintlify mirror)](https://mintlify.com/Arize-ai/phoenix/features/playground); [Arize production replay docs](https://docs.arize.com/arize/develop/prompt-playground/production-replay) (search snippet, not fetched)
- License: Elastic License 2.0. Fetched the LICENSE file directly; it prohibits offering the software to third parties as a hosted or managed service, so it is source-available, not OSI open source. [Phoenix LICENSE](https://github.com/Arize-ai/phoenix/blob/main/LICENSE) (fetched)
- Human feedback and LLM-as-judge: not verified in this pass (gap).

**W&B Weave**
- Leaderboards rank models or prompts across evaluations and metrics; the Compare evaluations view (Evals section, check 2+ evals) shows a Summary tab with aggregate charts per metric, a baseline setting, and drill-down to per-example outputs and scores. [Weave compare evals](https://docs.wandb.ai/weave/guides/evaluation/compare_evals); [leaderboards](https://docs.wandb.ai/weave/guides/core-types/leaderboards) (search snippets)
- Reports also cover latency and token usage. [Weave announcement](https://wandb.ai/wandb_fc/product-announcements-fc/reports/Make-evaluations-count-Comparing-AI-application-evaluation-results-using-W-B-Weave--VmlldzoxNDYxMTI4Mg) (search snippet)
- License/self-hosting: not verified (gap).

**Helicone**
- Apache 2.0 per the vendor's docs and README. [Helicone open source](https://docs.helicone.ai/references/open-source) (search snippet). One third-party page claims MIT; treat as wrong unless LICENSE says so.
- Self-hosting via docker-compose, and Docker or Kubernetes per a Mintlify listing. [Helicone self-host docs](https://docs.helicone.ai/getting-started/self-host/manual.md) (search snippet)
- Prompt experiments: a Mintlify listing describes testing prompt iterations on production data; a community guide describes A/B via different prompt IDs. Whether this is in the self-hosted build is unverified. One third-party code read suggests self-hosted features may be gated by an organization tier field. Unverified.

**promptfoo**
- MIT-licensed CLI/library, free to self-host, no license key required, per several secondary sources and a README claim. Check the repo LICENSE before relying on it (not fetched).
- OpenAI announced its acquisition of Promptfoo in March 2026 and said it would remain open source under the current license. (secondary source; unverified against primary)
- Self-hosting limits: the self-hosted path has a local web viewer but no shared team dashboards or access-controlled history; horizontal scaling not supported. (third-party; Railway page)
- Cloud: reported free individual tier, team features about $50/month. (review site, possibly stale)

**OpenAI Evals**
- Hosted Evals dashboard, API, and graders for eval workflows are read-only with shutdown on Nov 30, 2026; notice date Jun 3, 2026; recommended replacement is Promptfoo. [OpenAI deprecations page](https://developers.openai.com/api/docs/deprecations) (fetched; primary source)
- The openai/evals GitHub repo status is unclear; one source says it remains public, another (theneuralbase.com) says archived January 2025. Treat the archive claim as unreliable. openai/simple-evals is deprecated (July 2025 per search snippet).

**UK AISI Inspect**
- Open-source framework for LLM evals built from datasets, solvers (chained steps including generate() and agent scaffolding), and scorers (including model-graded). A Task combines dataset, solver, scorer. [Inspect docs](https://inspect.aisi.org.uk) (search snippet); llms-guide at https://inspect.aisi.org.uk/llms-guide.txt
- License: MIT per European Commission OSOR article (secondary). [OSOR article](https://interoperable-europe.ec.europa.eu/collection/open-source-observatory-osor/news/inspect-uk-government-backed-open-source-ai-testing-platform)
- Inspect is a code-first framework, not a hosted platform; the human feedback and UI story is thin (inference, not verified).

**DeepEval / Confident AI**
- DeepEval is open source (pytest-style, runs in CI with `deepeval test run`). Confident AI is the hosted platform for production monitoring, trace review, and turning failing traces into eval datasets. [DeepEval/Confident search](https://deepeval.com/); [Confident AI launch HN](https://hn.svelte.dev/item/43116633)
- Metrics are mostly LLM-as-judge (G-Eval, DAG). Confident AI says judge reliability is still a weak point. Datasets can be synthetic, from production traces, or BYO; domain experts can edit datasets in the platform.
- License (believed Apache 2.0, not verified). Self-hosting of Confident AI: unverified.

**Humanloop (status)**
- Sunset. Changelog: "Humanloop joins Anthropic," dated Aug 13, 2025; platform sunset Sept 8, 2025; billing stopped July 30, 2025; prorated refunds for yearly plans. [Humanloop changelog](https://humanloop.com/docs/changelog) (search snippet)
- Deal terms disputed: an Anthropic spokesperson reportedly said assets and IP were not acquired (tech.co); other reports say only founders and staff moved. Do not use Humanloop as an option.

**Opik (Comet)**
- Apache 2.0 for server, web app, tracing, datasets, experiments, evals, prompt management, online eval, and agent optimization, per PyPI listing (vendor-written). [Opik PyPI](https://pypi.org/project/opik/)
- Self-host via cloning the GitHub repo and a start script. Comet.com cloud has a free tier. The claim that LangSmith and W&B require enterprise plans for self-hosting is a vendor claim (LangSmith part is confirmed above).

### Inferences
- For a self-hosted, permissively licensed stack, Opik, promptfoo, Inspect, and DeepEval (OSS side) are the candidates. LangSmith self-hosting needs an enterprise contract; Phoenix is ELv2 (fine for internal use, not for offering as a hosted service).
- OpenAI's own migration path points at promptfoo, which is a signal, but it is an acquisition-driven choice, not an evaluation of fit.

### Gaps
- Data model specifics (dataset/example/run schema, how traces map to examples) for Braintrust, Weave, Opik, and Helicone: not researched in depth.
- Human-feedback mechanics (annotation queues, rubric UIs) for most tools: not verified.
- License and self-hosting for Braintrust, W&B Weave, and DeepEval/Confident AI self-host: not verified.

---

## Key Question 2: Which tools replay recorded traces with a change, or fork an agent run at a step and resume?

### Takeaway
LangGraph is the clearest case of native fork-and-resume: checkpoints at super-step boundaries, `update_state` on a past checkpoint to create a branch, then resume with `None`. Phoenix Playground supports replaying a production trace with changed model or prompt. The other tools mostly rerun datasets rather than fork recorded runs.

### Cited Findings
- LangGraph replay restarts from an earlier checkpoint using its config; fork calls `update_state` on that checkpoint with modified state, then invokes with `None`. Resumption works only from super-step boundaries; interrupts re-trigger on replay/fork. Subgraphs with a shared (inherited) checkpointer cannot be time-traveled to between nodes; subgraphs with their own checkpointer get finer history. [LangGraph time travel](https://docs.langchain.com/oss/python/langgraph/use-time-travel) (search snippet; not fetched)
- Checkpointers are documented in [LangGraph checkpointers](https://docs.langchain.com/oss/python/langgraph/checkpointers).
- Third-party `langgraph-replay` on PyPI offers record, replay, fork with a SQLite-backed dashboard, not an official LangGraph product. [PyPI](https://pypi.org/project/langgraph-replay/) (search snippet; unverified)
- Phoenix: trace replay loads production traces into Playground with different model/params. [Phoenix playground](https://mintlify.com/Arize-ai/phoenix/features/playground); [Arize production replay](https://docs.arize.com/arize/develop/prompt-playground/production-replay) (search snippets)
- LangSmith and Braintrust: no replay-and-fork feature found in this pass. LangSmith has human-in-the-loop time travel docs ([LangSmith HITL time travel](https://docs.langchain.com/langsmith/human-in-the-loop-time-travel)) which appear to tie to LangGraph checkpoints; not fetched.

### Inferences
- A replay-with-change tool needs a recorded run that includes the exact inputs and tool results at each step. Tools that only log final outputs cannot fork mid-run. LangGraph works because state is persisted per super-step.
- Replaying LLM steps with a changed prompt and frozen tool results is a different operation from re-executing tools. Nothing found separates these explicitly; this is worth checking in the LangGraph docs.

### Gaps
- Whether LangGraph replay re-invokes or replays cached tool results: not verified.
- Replay features in Braintrust, W&B Weave, Opik, and promptfoo: not found.

---

## Key Question 3: Multiple simultaneous changes (factorial/A-B) and cost budgets

### Takeaway
Searches did not surface specific factorial-design or cost-budget features for any tool. Multi-variant comparison is handled as multiple experiments on one dataset (LangSmith, Weave), and cost appears as summary metrics. Factorial sweeps probably need to be built by the user as a cross product of configs.

### Cited Findings
- LangSmith compares two or more experiments on one dataset; metric regressions vs baseline are highlighted. [LangSmith compare](https://docs.langchain.com/langsmith/compare-experiment-results)
- W&B Weave compares evals with aggregate per-metric summaries and a baseline; Weave reports cover token usage and latency. [Weave compare evals](https://docs.wandb.ai/weave/guides/evaluation/compare_evals); [Weave announcement](https://wandb.ai/wandb_fc/product-announcements-fc/reports/Make-evaluations-count-Comparing-AI-application-evaluation-results-using-W-B-Weave--VmlldzoxNDYxMTI4Mg)
- Phoenix can run a template change over a dataset to sweep inputs (secondary summary). Playground can test prompts against multiple versions per Arize AX docs ([Arize test-a-prompt](https://phoenix.arize.com/docs/ax/improve/test-a-prompt), search snippet).

### Inferences
- Factorial designs (2+ simultaneous changes with interaction effects) are not native in any tool found. Expect to generate the grid yourself and treat each cell as an experiment. Statistical analysis of interactions is absent from the sources.
- Cost budgets: not found in any tool's documentation in this pass.

### Gaps
- Explicit factorial/DOE support: none found for any tool.
- Cost budget enforcement (hard caps per experiment): none found. Token/cost tracking exists in Weave reports; other tools unverified.
- promptfoo has a "matrix" style of config but I did not verify this in its docs.

---

## Key Question 4: Using production feedback to improve prompts (prompt optimization, DSPy-style optimizers)

### Takeaway
Searches did not cover this area well. The clearest data point is Opik, whose Apache-licensed components list "agent optimization" among its features, and DeepEval/Confident AI's workflow of turning failing production traces into eval datasets. No DSPy-style optimizer integration was verified for any of the listed tools.

### Cited Findings
- Confident AI: production traces can be turned into new evals; datasets can be built from traces. [DeepEval/Confident search](https://deepeval.com/)
- Opik license listing includes "agent optimization" and "online evaluation" as Apache-2.0 components. [Opik PyPI](https://pypi.org/project/opik/) (vendor-written)
- Humanloop, which had evaluation-driven prompt iteration, is discontinued (see Key Question 1).

### Inferences
- The closest pattern to "production feedback -> prompt change" in this set is: sample production traces, label or score them, add failing ones to a dataset, then run experiments on candidate prompts. Tools differ in how they label. This is an inference from the Confident AI and Humanloop descriptions, not from a verified tool feature.

### Gaps
- DSPy/GEPA-style optimizers: not researched in this pass. Need a separate search for DSPy and integrations with LangSmith, Opik, Phoenix, or Weave.
- Human feedback capture mechanics (thumbs, annotation queues) per tool: not verified.

---

## Cross-cutting caveats
- Recency: sources cluster in 2025 to mid-2026. Vendor product pages change quickly; the OpenAI Evals shutdown date (Nov 30, 2026) is from an official page, and the promptfoo acquisition (March 2026) is from secondary sources.
- Several third-party pages conflict with each other or with vendor docs (Helicone license, Braintrust offline mode, openai/evals archive status). Where this happened, the conflict is noted above.
- Most claims about data model, human feedback, and factorial/cost features are unverified and should not be used as design inputs without checking vendor docs.

## Sources consulted (primary where noted)
- https://docs.langchain.com/langsmith/compare-experiment-results
- https://docs.langchain.com/langsmith/self-hosted (fetched)
- https://www.braintrust.dev/docs/evaluate (redirects to docs.braintrust.dev)
- https://theneuralbase.com/confident-ai/learn/advanced/vs-braintrust-similar-bracket/ (third-party)
- https://mintlify.com/Arize-ai/phoenix/features/playground (mirror)
- https://docs.arize.com/arize/develop/prompt-playground/production-replay
- https://github.com/Arize-ai/phoenix/blob/main/LICENSE (fetched)
- https://docs.wandb.ai/weave/guides/evaluation/compare_evals
- https://docs.helicone.ai/references/open-source
- https://docs.helicone.ai/getting-started/self-host/manual.md
- https://developers.openai.com/api/docs/deprecations (fetched)
- https://inspect.aisi.org.uk
- https://interoperable-europe.ec.europa.eu/collection/open-source-observatory-osor/news/inspect-uk-government-backed-open-source-ai-testing-platform
- https://deepeval.com/
- https://humanloop.com/docs/changelog
- https://pypi.org/project/opik/
- https://docs.oss.langchain.com / https://docs.langchain.com/oss/python/langgraph/use-time-travel
- https://pypi.org/project/langgraph-replay/ (third-party)
