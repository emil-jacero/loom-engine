# Feedback, human-in-the-loop, and replay: who closes the loop (as of Nov 2026)

Scope note: research was run with a tool budget of roughly 20 calls, so this is a first pass. Several products were checked only via search snippets, and those are marked. "Not found" means I did not find it, not that it does not exist. The strict test used throughout: "stores feedback" is not "feedback changes later runs". Each product is tagged with one of:
- STORE: feedback is recorded and can be scored or filtered.
- MANUAL-IMPROVE: a human uses the feedback to change prompts, datasets, or evaluators.
- AUTO-IMPROVE: the platform itself uses feedback to change later runs without a human step.

---

## 1. Does feedback change later runs automatically? (key question across products)

### Takeaway
Nearly every observability and eval platform stores human feedback and uses it for datasets, judge calibration, or manual prompt edits. Only a few have a documented automatic path from feedback to changed prompts, and most of those are optimizers the user must start. I found no product in this pass where feedback automatically changes the next run of a project with no user action. Loom's recall-set idea is therefore not a documented standard feature of any product checked here.

### Cited Findings
- LangSmith annotation queues have single-run and pairwise queues, and rubric items attach feedback forms to a queue. — [LangSmith annotation queues](https://docs.langchain.com/langsmith/annotation-queues) (search snippet of official docs; not fetched)
- LangChain's conceptual guide describes a loop: collect traces, add evals and human feedback, find failure patterns, change, validate. It recommends routing production traces to annotation queues by filters such as low scores or thumbs-down. — [LangChain conceptual guide](https://www.langchain.com/conceptual-guides/traces-start-agent-improvement-loop) (snippet)
- The LangChain "Self Learning GPTs" experiment used LangSmith feedback to build few-shot examples that were added back into the prompt. — [LangChain blog](https://www.langchain.com/blog/self-learning-gpts) (snippet; it is an experiment write-up, not a product feature)
- Promptim is an open-source LangChain prompt optimizer that works with LangSmith datasets. Human feedback is optional and runs through annotation queues. — [Promptim](https://www.langchain.com/blog/promptim) (snippet; Nov 2024, not checked for 2026 releases)
- LangSmith Align Evaluator uses human labels to calibrate LLM-as-judge evaluators. This is a separate step from prompt optimization. — [LangSmith aligning evaluator tutorial](https://docs.smith.langchain.com/evaluation/tutorials/aligning_evaluator) (snippet)
- Braintrust human review scores are created in settings or inline on a trace. They can be categorical, continuous (0–100%), or free-form. The docs describe them as recorded on traces, logs and experiments, and used for QC, labelling and curation. The docs describe no mechanism that changes prompts or later runs automatically. Any effect is a manual step (build datasets, run evals). — [Braintrust human review docs](https://docs.braintrust.dev/annotate/human-review/index.md) (fetched; the older URL redirects to this one)
- Braintrust's Loop assistant can suggest prompt edits from failure patterns, and playground thumbs and notes can feed those suggestions. The docs describe playground annotations as separate from the review workflow. — [Braintrust human review docs](https://docs.braintrust.dev/annotate/human-review/index.md) (fetched)
- OpenAI's agent evals docs say the prompt optimizer uses "your dataset to automatically improve your prompts." The page gives no detail on what counts as input or whether the step is triggered by the user. — [OpenAI agent evals](https://developers.openai.com/api/docs/guides/agent-evals/) (fetched)
- Opik has an open-source Agent Optimizer SDK that tunes prompts, tools and agent workflows. A Comet changelog mentions GEPA support. The user starts the optimizer. — [Opik changelog, Oct 2025](https://www.comet.com/docs/opik/changelog/2025/10/3.md) (snippet; not fetched). A third-party review says it needs pre-labelled datasets. — (secondary, unverified)
- Letta's Skill Learning post describes a reflection step over past trajectories that learns from mistakes or human feedback. The post describes it as a direction and experiment, not a documented general API. — [Letta skill learning](https://letta.com/blog/skill-learning) (snippet)

### Inferences
- The clear pattern is STORE plus MANUAL-IMPROVE, with AUTO-IMPROVE limited to optimizers that the user runs. A user who wants feedback to change the next run without an explicit optimization step would need to build it.
- Several products that frame themselves as "closing the loop" (Braintrust, LangSmith) are explicit in their docs that the loop closes through a human acting on the data. This is a weaker claim than Loom's, and the difference is worth stating carefully in any comparison.

### Gaps
- DSPy (MIPRO, GEPA, etc.) was not researched in this pass. It is a library, not a platform, but it is the usual reference for "feedback changes prompts."
- Letta's documented mechanism for how corrections are stored and applied was not verified. The search returned only blog posts.

---

## 2. Evaluation and observability platforms

### LangSmith (LangChain)
- **Licence:** Proprietary hosted product. Self-hosting is an enterprise option. Not verified in this pass. Gap.
- **Feedback attaches to:** runs and traces. Single-run and pairwise annotation queues exist, with rubric items. Attachment to a span is implied by run/trace granularity. Not verified for sub-field annotation. Gap.
- **Feedback effect:** STORE and MANUAL-IMPROVE (datasets, evaluator alignment, prompt experiments). The docs and blog describe few-shot and prompt changes as human or experiment steps. No documented AUTO-IMPROVE path found.
- **Orchestrates workflows?** Observes and evaluates; LangGraph is the orchestrator. Time travel in LangGraph is separate (see section 4).
- **Biggest difference from Loom:** LangSmith ties feedback to runs and evaluators, not to a project-level recall set that the next run reads. Its loop is built around datasets and evals.
- Sources: [annotation queues](https://docs.langchain.com/langsmith/annotation-queues); [conceptual guide](https://www.langchain.com/conceptual-guides/traces-start-agent-improvement-loop); [self-learning GPTs](https://www.langchain.com/blog/self-learning-gpts).

### Langfuse
- **Licence:** MIT for the open-source core. As of 4 June 2025, annotation queues, LLM-as-judge and prompt experiments were open-sourced under MIT. Enterprise-only code is limited to enterprise security and platform features such as SCIM, audit logs and data retention. Source: [Langfuse, 4 June 2025](https://langfuse.com/blog/2025-06-04-open-sourcing-langfuse-product) (fetched). Older docs that marked annotation queues as enterprise-only predate this change.
- **Self-hosting:** Yes. [Langfuse self-host pricing](https://langfuse.com/pricing-self-host.md) (snippet).
- **Ownership (unverified):** A Langfuse FAQ snippet says ClickHouse acquired Langfuse in January 2026 and that it stays open source. Source: [Langfuse clarifications](https://langfuse.com/resources/engineering/clarifications) (snippet only; confirm before using).
- **Feedback attaches to:** traces and observations (spans), with scores. Sub-field attachment not verified. Gap.
- **Feedback effect:** STORE and MANUAL-IMPROVE (datasets, experiments). AUTO-IMPROVE not found.
- **Orchestrates workflows?** No. Observes.
- **Biggest difference from Loom:** Langfuse is observability-first and open source. It has no workflow engine and no documented automatic path from feedback to the next run.

### Braintrust
- **Licence:** Proprietary (hosted; self-host not checked). Gap.
- **Feedback attaches to:** traces and logs, with scores and free-form notes that can be written to `metadata` or `expected`. Source: [human review docs](https://docs.braintrust.dev/annotate/human-review/index.md) (fetched).
- **Feedback effect:** STORE and MANUAL-IMPROVE. Scores drive datasets and evals. The vendor describes prompt optimization as a loop of scoring, finding failures, editing, and rescoring. That is manual. Source: [Braintrust prompt-optimization loop](https://www.braintrust.dev/articles/prompt-optimization-loop) (vendor article, snippet). The docs say unlimited human review scorers need Pro or Enterprise. A vendor case study reports a result from 2.1 to 4.3; this is vendor-reported and unverified.
- **Orchestrates workflows?** No. Observes and evaluates.
- **Biggest difference from Loom:** Braintrust is the closest in shape (human review, datasets, prompt iteration in one tool). It is not automatic: a person edits the prompt.

### Arize Phoenix
- **Licence:** Open source (Elastic License 2.0 is the usual licence for Phoenix; not verified in this pass). Self-hosting is available. Gap for exact licence.
- **Feedback attaches to:** spans. Annotations can be created in the UI, through the REST API, or through the Python and TypeScript clients. Annotation types are set under Settings. Annotators can be Human, LLM or Code. Source: [Phoenix annotations concept page](https://docs.arize.com/phoenix/tracing/concepts-tracing/concepts-annotations) and [feedback and annotations](https://docs.arize.com/phoenix/tracing/how-to-tracing/feedback-and-annotations) (snippets).
- **Feedback effect:** STORE, plus MANUAL-IMPROVE. Annotations are used as ground truth to tune LLM-as-judge evaluators, and the docs point to DSPy and Zenbase for judge calibration. Source: [Arize annotation cookbook](https://arize.com/docs/phoenix/cookbook/human-in-the-loop-workflows-annotations/using-human-annotations-for-eval-driven-development.md) (snippet). AUTO-IMPROVE not found.
- **Orchestrates workflows?** No.
- **Biggest difference from Loom:** Span-level annotation is the closest match to Loom's "part of an output" idea, but the labels are used for evaluator tuning, not for changing the next run.

### Weights & Biases Weave
- **Licence:** Weave SDK is Apache-2.0 (not verified in this pass); W&B platform is proprietary. Gap.
- **Feedback attaches to:** traces, with human annotation scorers. Annotations are stored as structured metadata on traces. Annotation queues exist. The feedback API uses an `annotation_ref`. Source: [Weave feedback](https://docs.wandb.ai/weave/guides/tracking/feedback) and [annotation queues](https://docs.wandb.ai/weave/guides/tracking/annotation-queues) (snippets). The two doc versions disagree on a method name (save vs publish), so check the installed SDK.
- **Feedback effect:** STORE and MANUAL-IMPROVE (export to datasets). AUTO-IMPROVE not found.
- **Orchestrates workflows?** No.
- **Biggest difference from Loom:** Weave is a tracking and scoring layer inside the W&B ecosystem. Feedback is structured metadata on traces.

### Opik (Comet)
- **Licence:** Apache-2.0. Self-hosting of the full platform is free. Source: [Opik README](https://cdn.jsdelivr.net/gh/comet-ml/opik@main/README.md) (snippet; licence line from search summary, not fetched).
- **Feedback attaches to:** traces and spans, with feedback score definitions. Annotation queues route traces or threads to reviewers. Source: [Opik docs](https://www.comet.com/docs/opik/changelog/2025/10/3.md) (snippet).
- **Feedback effect:** STORE, plus the Agent Optimizer, a separate SDK that the user runs to tune prompts, tools and workflows (GEPA support). It is not triggered by feedback alone. AUTO-IMPROVE not found.
- **Orchestrates workflows?** No.
- **Biggest difference from Loom:** Opik is the open-source option closest to "observability plus optimizer." Feedback goes to an optimizer that the user starts, not to the next run.

### Humanloop
- **Status (verified):** The standalone platform was shut down on 8 September 2025. The announcement was dated 13 August 2025. "After this date, the platform and all data will be permanently inaccessible." Source: [Humanloop changelog](https://humanloop.com/docs/changelog) (fetched).
- **Deal structure (uncertain):** Sources conflict. Some call it an acquisition by Anthropic, and others describe an acqui-hire of the team. One source says the deal excluded IP. Source: [W&B report on the Anthropic deal](https://wandb.ai/onlineinference/genai-research/reports/Anthropic-acquires-Humanloop-Your-alternative-is-Weights-Biases---VmlldzoxMzk5ODY5Nw) (snippet). Do not treat the deal terms as settled.
- **Relevance:** Humanloop is not a current option. Its evaluation-driven design is gone. Mention only as a cautionary example of a product that closed.

---

## 3. Human-in-the-loop infrastructure for agents

### HumanLayer
- **Licence:** Apache-2.0 (the README says so; a few vendored folders keep MIT). Source: [github.com/humanlayer/humanlayer](https://github.com/humanlayer/humanlayer) (fetched).
- **Current state (verified from README):** The README now describes running coding agents (Claude Code, Codex, OpenCode, Pi) on users' own machines so a team can steer them from one place. It has desktop and web apps. The repo's About line is about coding agents. The page does not mention CodeLayer or a pivot. A third-party source says the team pivoted to CodeLayer. Not confirmed.
- **Approval mechanism (snippet):** `@hl.require_approval()` blocks a function call until a human approves; a denial feedback goes back to the LLM. `hl.human_as_tool()` asks a human for an answer or advice. Source: [PyPI humanlayer](https://pypi.org/project/humanlayer/) (snippet). Confirm against current SDK docs before relying on it.
- **Feedback effect:** Feedback is returned to the LLM in the same run (denial reason). It does not change later runs. STORE is not documented.
- **Orchestrates workflows?** Partly: it gates tool calls inside an agent. It does not run the workflow graph.
- **Biggest difference from Loom:** It is an approval gate with a human channel. It has no feedback store, no recall set and no replay. Its current focus appears to be coding-agent orchestration.

### Other approval services (snippets only, unverified)
- **awaithumans:** Open-source, Apache-2.0 (per a directory listing), Python and TypeScript. Pauses an agent to ask a human through Slack, email or a web dashboard, then resumes with the answer. Source: [enterprisedna directory](https://enterprisedna.co/directories/open-source/awaithumans) (directory listing; not fetched). Gate only, no learning.
- **Squidbrake:** Self-hosted approval gateway, described as fully open source. Source: [aiindigo listing](https://aiindigo.com/tool/squidbrake) (snippet). Gate only.
- **withHuman:** Hosted, with a self-hostable open-source core per a listing. Pricing unclear. Source: [withHuman MCP listing](https://mcpservers.org/servers/withhuman-ai) (snippet). Gate only.
- **gotoHuman:** Not found. Searches returned nothing relevant. Gap: check the product site directly.

### Inferences
- The approval-gate category (HumanLayer, awaithumans, Squidbrake, withHuman) is well covered by open-source options. None of them documented in this pass store feedback for later runs. The gap is in the learning step, not the gate.

---

## 4. Replay and fork of agent runs

### LangGraph time travel (LangChain)
- **Licence:** LangGraph is MIT (not verified in this pass). Self-hostable as a library. LangSmith deployment is the hosted option.
- **Replay:** You call invoke with a prior checkpoint's config. Nodes before the checkpoint are not re-run. Nodes after it are re-run, including LLM and API calls, which can return different results. Replaying from the final checkpoint does nothing. Source: [LangGraph time travel](https://docs.langchain.com/oss/python/langgraph/use-time-travel) (fetched).
- **Fork:** You call update_state on a prior checkpoint to create a new branch with changed state, then invoke with None. The original history is kept. Nodes after the checkpoint run again. Source: same (fetched).
- **Interrupts:** Re-triggered during time travel. Source: same (fetched).
- **Limits:** You can only resume from a checkpoint (a super-step boundary). A subgraph inherits the parent's checkpointer unless it has its own, so time travel inside it is not possible by default. Source: [LangGraph time travel](https://docs.langchain.com/oss/python/langgraph/use-time-travel) (fetched).
- **Feedback effect:** None. Time travel changes state for a re-run. It does not learn from feedback.
- **Orchestrates workflows?** Yes (LangGraph is a runtime).
- **Biggest difference from Loom:** Closest on fork semantics: it re-runs from a point with changed state, which is Loom's Lab fork. It has no feedback store and no recall set. Replay re-executes live LLM calls, so results are not reproducible unless the model outputs are recorded. Loom should treat this as a warning for its Lab design.

### OpenAI Agent Builder and Evals (wind-down, see note)
- **Status (conflicting):** The AgentKit page carries the note "Update on June 3, 2026: OpenAI is winding down the Agent Builder and Evals products." Source: [OpenAI AgentKit](https://openai.com/index/introducing-agentkit/) (quoted in search snippet; the page returned HTTP 403 on fetch, so I could not read the page directly). Third-party write-ups give these dates: existing evals read-only from 31 October 2026, Agent Builder and the Evals dashboard and API shut down 30 November 2026. Sources: [mcp.directory deprecation guide](https://mcp.directory/blog/openai-agentkit-deprecation-2026) and [spotdev](https://www.spotdev.co.uk/blog/agent-builder-wind-down-what-to-do) (secondary, not verified against OpenAI's deprecations page). The official agent-evals docs page (fetched) still describes the optimizer as automatic and gives no deprecation notice, so the primary sources conflict.
- **Trace grading:** Official docs describe grading selected traces to check tool choice and end-to-end behaviour after a prompt or routing change. Source: [OpenAI trace grading](https://developers.openai.com/api/docs/guides/trace-grading.md) (snippet).
- **Replacement suggested (secondary):** Agents SDK, ChatGPT Workspace Agents, and Promptfoo for evals. Source: secondary sources above.
- **Biggest difference from Loom:** Not a candidate for a dependency. Relevant as evidence that a vendor's feedback-driven optimizer product was shut down or is being shut down in 2026. Confirm against OpenAI's deprecations page before stating it as fact.

### AgentOps, Temporal reset
- Not researched in this pass. Gap.

---

## 5. Summary table (as checked)

| Product | Licence (checked) | Self-host | Feedback changes later runs? | Feedback on a span/part? | Orchestrates? | Biggest difference from Loom |
|---|---|---|---|---|---|---|
| LangSmith | Proprietary (not checked) | Enterprise (not verified) | No automatic path found; manual and optimizer steps | Runs/traces; sub-field not verified | No (LangGraph does) | Feedback lives on runs and eval datasets, not a project recall set |
| Langfuse | MIT core (2025 change) | Yes | No automatic path found | Traces/observations | No | Observability-first, open source, no workflow engine |
| Braintrust | Proprietary | Not checked | Manual only (docs) | Traces/logs; scores on traces | No | Closest in shape, but a person edits the prompt |
| Arize Phoenix | Not verified (ELv2 expected) | Yes | Labels tune judges; no auto path found | Spans | No | Span-level annotation, used for evaluator tuning |
| W&B Weave | Apache-2.0 SDK (not verified) | Not checked | No auto path found | Traces (metadata) | No | Feedback as structured trace metadata |
| Opik | Apache-2.0 | Yes | Optimizer is user-run, not feedback-triggered | Traces/spans | No | Open-source observability plus a user-run optimizer |
| Humanloop | n/a | n/a | n/a | n/a | n/a | Shut down 8 Sep 2025 (verified) |
| HumanLayer | Apache-2.0 | Yes | No; denial reason goes to the LLM in-run | Tool call | Gates tool calls only | Gate only; repo now centred on coding agents (unconfirmed pivot) |
| OpenAI Agent Builder/Evals | Proprietary | No | Optimizer described as automatic (2026 docs) | Trace grading | Yes (Agent Builder) | Wind-down reported for Nov 2026 (conflicting sources) |
| LangGraph time travel | MIT (not verified) | Yes (library) | No; re-runs state | Checkpoint level | Yes | Fork and replay exist; no feedback store; replay re-runs live LLM calls |

---

## 6. Points that bear on Loom's design

1. No product checked here documents a path where stored feedback silently changes the next run in a project. Loom's recall set would be a novel step, and the claim should be stated as such, not as a common pattern.
2. The common pattern is feedback to datasets to evaluators or a user-started optimizer. Loom should decide whether its recall step is automatic or reviewed by a human before it reaches the next run. The sources suggest that a human-reviewed step is what the market is doing.
3. Replay in LangGraph re-executes live LLM calls. A Lab that forks recorded runs needs to store model outputs, or it will not compare like with like.
4. Span-level annotation exists in Phoenix, Langfuse and Weave (trace-level). Sub-field annotation (a line or a field) was not verified in any product. This is a possible differentiator, but only if confirmed.
5. Approval gates are cheap and open-source (HumanLayer, awaithumans, Squidbrake). Role-based routing of gates is not verified in any of them.

---

## 7. Gaps and next steps

- Not researched: DSPy (library), AgentOps replay, Temporal reset, Letta corrections mechanism in docs, Opik optimizer docs, Phoenix licence line, LangSmith self-hosting terms, Braintrust self-host.
- Not found: gotoHuman (no results for the product).
- Conflicting: OpenAI wind-down (AgentKit note vs official agent-evals docs), Humanloop deal terms, HumanLayer pivot to CodeLayer.
- Snippet-only, not fetched: LangSmith annotation queues, Weave feedback, Phoenix annotations, Opik, Letta, awaithumans, Squidbrake, withHuman, HumanLayer SDK decorators, Langfuse ClickHouse acquisition.
- Re-check before use: OpenAI deprecations page (primary), LangSmith changelog for 2026 optimization features, Promptim 2026 releases, HumanLayer SDK docs.
