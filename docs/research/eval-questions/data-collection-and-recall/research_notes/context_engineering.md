# Context Engineering: Selecting, Compressing and Presenting Information

Research date: 2026-11-18. Most sources below are 2025 publications; dates marked "(date unverified)" were not confirmed from the page itself. No 2026 primary update to the Anthropic, Manus or LangChain posts was found. Search coverage was about 19 tool calls, so the Cognition and human-factors sections are thinner than the agent sections.

## Practitioner frameworks for what goes into agent context

### Takeaway
Practitioners converge on a shared vocabulary: treat context as a finite resource, keep the smallest high-signal set of tokens, keep bulky material outside the window with references, and isolate sub-tasks into separate windows. The main disagreement is whether to keep failure traces in context (Manus says yes) and how much to preload versus fetch on demand.

### Cited Findings

**Anthropic, "Effective context engineering for AI agents"** ([Anthropic](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents), fetched; date unverified, 2025)
- Defines context engineering as curating the tokens a model sees during inference, beyond prompt wording. Goal: "the smallest possible set of high-signal tokens" that makes the desired outcome likely.
- Context rot: recall degrades as the window fills, described as a gradient rather than a cliff. Cites the n² pairwise-relationship argument for attention cost.
- System prompts should sit at "the right altitude," between brittle hardcoded logic and vague guidance. Start minimal, add instructions based on observed failures.
- Tools should be self-contained, token-efficient and unambiguous. "If a human engineer can't definitively say which tool should be used... an AI agent can't be expected to do better."
- Examples: a small set of diverse canonical examples, not an exhaustive list of edge cases.
- Just-in-time retrieval: keep lightweight references (paths, queries, links) and load content at runtime. Claude Code uses head/tail and glob/grep for this.
- Hybrid approach: Claude Code loads CLAUDE.md up front and uses glob/grep for everything else. The post suggests hybrids for less dynamic domains such as legal or finance.
- Long-horizon techniques: compaction (summarize a near-full window and restart; tool-result clearing is the lightest form, and "maximize recall first, then improve precision"), structured note-taking (NOTES.md, to-do lists, persisted outside the window), and sub-agents that return condensed summaries of roughly 1,000–2,000 tokens.
- Post reports sub-agents "substantially improved" complex research but gives no figure.

**Manus, "Context Engineering for AI Agents: Lessons from Building Manus"** ([Manus](https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus), fetched; date unverified, 2025)
- KV-cache hit rate is "the most important metric" for a production agent. Average input-to-output ratio about 100:1. Cited prices: cached Claude Sonnet input $0.30/MTok vs $3/MTok uncached (10x).
- Keep prompt prefixes stable (avoid second-precision timestamps), make context append-only, and serialize deterministically (stable JSON key order).
- Do not add or remove tools mid-task, since that invalidates the cache and confuses references to missing tools. Instead mask token logits to restrict selectable actions, using consistent name prefixes (`browser_`, `shell_`) for group-level masking. Describes Auto, Required and Specified function-calling modes.
- File system as external memory: unlimited, persistent, agent-operable. Even 128K windows are described as insufficient and long inputs as degrading performance and cost.
- Recitation: the agent keeps rewriting a todo.md so the global plan sits near the end of the context. Typical task about 50 tool calls, so goal drift is the stated risk.
- Keep failed actions, observations and stack traces in context so the model updates beliefs. Presents error recovery as underrepresented in benchmarks.
- Avoid few-shot ruts: add controlled variation to serialization templates and phrasing. Example: a batch of 20 resumes caused drift when context was repetitive.
- Restorable compression: drop bulky content (web page bodies, documents) if a reference (URL, path) remains. Argued as preferable to irreversible summarization.
- Secondary summary ([Tian Pan, 2026-03-02](https://tianpan.co/blog/2026/03/02/context-engineering-lessons-from-manus)) reports the tension between keeping cache-stable prefixes and keeping error traces; treat as secondhand.

**LangChain, "Context engineering for agents"** ([LangChain](https://www.langchain.com/blog/context-engineering-for-agents), fetched; July 2025 per search snippet). Framing by Lance Martin ([his June 2025 post](https://rlancemartin.github.io/2025/06/23/context_engineering), not fetched).
- **Write** (save outside window): scratchpads (Anthropic's multi-agent researcher saved its plan to memory to survive truncation); memories (Reflexion, Generative Agents, ChatGPT/Cursor/Windsurf cross-session memory).
- **Select** (pull in): scratchpad reads; memory types (episodic few-shot, procedural instructions, semantic facts); always-loaded files (CLAUDE.md, Cursor/Windsurf rules); tool-description RAG, with cited papers reporting about 3x better tool-selection accuracy; code retrieval. Windsurf reports embedding search becomes unreliable as codebases grow, so it combines grep, knowledge graphs and re-ranking.
- **Compress**: summarization (Claude Code auto-compacts above 95% of the window per the post; Cognition uses a fine-tuned summarizer); trimming (heuristics; Provence as a trained pruner).
- **Isolate**: sub-agents with separate tools, instructions and windows. Anthropic reported up to 15x more tokens than chat for multi-agent runs. HuggingFace CodeAgent runs code in a sandbox and returns only selected values to the LLM, keeping images and large objects out of context. State schemas can hold fields the LLM never sees each turn.
- Failure modes cited (attributed to Drew Breunig): poisoning, distraction, confusion, clash.
- Post is a vendor (LangGraph/LangSmith) piece and maps each strategy to its own product features, so it is partly positioning.

**Anthropic, "Equipping agents for the real world with Agent Skills"** (see progressive disclosure section; dated October 2025 per secondary sources, date unverified on page).

**Claude Code memory docs** ([Claude Code docs, "How Claude remembers your project"](https://code.claude.com/docs/en/memory), fetched; current as of the fetch)
- CLAUDE.md is loaded every session. Auto memory's MEMORY.md loads only the first 200 lines or 25KB.
- Size guidance: target under 200 lines per CLAUDE.md. Longer files "consume more context and reduce adherence." Path-scoped rules (`.claude/rules/`) load only for matching files. `@` imports organize content but do not reduce context cost, since imports load with the importing file.
- Subdirectory CLAUDE.md or on-demand rules over their per-file limit are truncated: the agent receives the start plus a note to read the rest.
- Docs state CLAUDE.md is context, not enforced configuration. Use a PreToolUse hook for hard blocks. "The more specific and concise your instructions, the more consistently Claude follows them."

**Subagents** ([Claude Code subagents docs](https://code.claude.com/docs/en/subagents), search snippet only)
- Subagents run in their own context windows and return a result; the main conversation is not flooded with exploration output (plan mode routes codebase research to the Plan subagent). Docs warn when combined non-built-in subagent descriptions exceed 15,000 tokens. Third-party claims about nesting depth and `isolation: worktree` were not verified against the official page.

**Cognition, "Don't Build Multi-Agents"** ([Cognition](https://cognition.ai/blog/dont-build-multi-agents), not fetched; date unverified)
- Per secondary summaries (e.g. [jxnl.co, 2025-09-11](https://jxnl.co/writing/2025/09/11/why-cognition-does-not-use-multi-agent-systems/)): Cognition argues for sharing full context and avoiding parallel sub-agents that make conflicting write decisions. Follow-up "Multi-Agents: What's Actually Working" ([Cognition](https://cognition.com/blog/multi-agents-working)) says context engineering becomes very hard in multi-agent setups with parallel write actions.
- Cognition has called context engineering "effectively the #1 job of engineers building AI agents" (quoted via LangChain's post).
- Summarization is hard when specific decisions in a trajectory must be preserved (Cognition, via secondary summary).

### Inferences
- Anthropic and Manus agree on tiered memory: a small always-loaded layer (CLAUDE.md, system prompt, todo file) plus files and references fetched on demand. They disagree on error traces: Anthropic's compaction guidance favors summaries, while Manus keeps raw failures. A plausible reconciliation is that keep-raw applies within a task and summarize applies at window boundaries, but no source states this directly.
- The "under 200 lines" and "25KB" limits in Claude Code are product-specific engineering constraints, not general research results. The reported adherence effect is an assertion from the docs, not measured here.
- The cache-cost argument (Manus) is pricing-dependent and will shift as provider caching changes. The architectural lesson (stable prefixes, append-only history) is more durable than the 10x figure.

### Gaps
- No controlled comparison of compaction vs note-taking vs sub-agents on task success was found. Anthropic and LangChain publish architecture claims and anecdotes, not ablations.
- The Anthropic "Effective context engineering" date and the Manus post date were not confirmed from the pages.
- The Cognition primary post was not fetched; its content is from secondary summaries.
- Sourcegraph (Amp) practice was not searched.

## Progressive disclosure: skills, on-demand tool descriptions, summaries linking to sources

### Takeaway
Progressive disclosure is now the standard pattern for skills: a short metadata layer always loaded, a body loaded on relevance, and bundled files or scripts loaded only when needed. Summaries that keep a path or URL can be dropped from context without permanent loss.

### Cited Findings

**Anthropic, "Equipping agents for the real world with Agent Skills"** ([Anthropic](https://www.anthropic.com/engineering/equipping-agents-for-the-real-world-with-agent-skills), fetched; dated October 2025 per secondary sources)
- Progressive disclosure is "the core design principle that makes Agent Skills flexible and scalable."
- Level 1: `name` and `description` from YAML frontmatter loaded at startup, "just enough information" to decide relevance.
- Level 2: full SKILL.md read when relevant.
- Level 3+: bundled files (e.g. `forms.md`) read only when the task calls for them. Claude "can choose to navigate and discover only as needed."
- Scripts run as tools without loading their source into context, which keeps the workflow deterministic.
- Gives no token budgets. Advises splitting unwieldy SKILL.md files and keeping mutually exclusive contexts on separate paths. Bundled context is "effectively unbounded" with filesystem and code-execution tools.
- Secondary summaries cite about 50 tokens (metadata), about 500 (full skill) and over 2,000 (references). These are unverified and not from the Anthropic post.

**Manus** (see above): restorable compression and file-system memory are the same principle applied to a different medium.

**Progressive discovery critique.** Phil Whittaker ([DEV Community](https://dev.to/phil-whittaker/progressive-discovery-a-better-mental-model-for-agent-skills-51bd)) argues "progressive discovery" fits better because the agent actively decides what to load. Terminology only; no evidence either way.

**Origin of the pattern.** Progressive disclosure is a UI pattern formalized by Nielsen Norman Group; secondary sources credit that lineage ([Swirl AI](https://www.newsletter.swirlai.com/p/agent-skills-progressive-disclosure)). One aggregator dates the term to 2023 in an Anthropic context; that page is unreliable.

**Tool descriptions.** Anthropic's guidance: tools must be unambiguous and token-efficient, and bloated overlapping tool sets are a failure mode (see first section). LangChain cites about 3x tool-selection gains from retrieving tool descriptions, from cited papers (not verified).

### Inferences
- The skill design is a two-stage router: a cheap always-loaded index (name + description) decides relevance, and the description quality is therefore the main lever. This matches the Claude Code guidance that CLAUDE.md adherence depends on specificity.
- Restorable compression (keep the URL, drop the body) is the agent analogue of linking a summary to its raw source. Lossy summaries are the risky case.

### Gaps
- No independent evaluation of skill-description triggering accuracy was found. Anthropic has published qualitative guidance only in what was fetched.
- The 50/500/2000-token figures could not be verified against a primary source.

## Presenting information to humans: dashboards, digests, on-demand

### Takeaway
The evidence base here is weak for the agent-design question. The clearest quantitative evidence on alert fatigue comes from clinical alarms, and the widely quoted interruption-cost numbers come from a consultancy with contested assumptions. No source found compares dashboards, digests and on-demand views head to head for knowledge workers.

### Cited Findings

**Clinical alarm fatigue.** A 2022 systematic review in Frontiers in Digital Health ([Frontiers](https://www.frontiersin.org/articles/10.3389/fdgth.2022.843747)) reports 72–99% of clinical alarms as false or clinically irrelevant, mixing technically false and non-actionable alarms. A 2017 nursing review attributes the 72–99.4% range to Sendelbach and Funk (2013) ([Academia.edu copy](https://www.academia.edu/98739208/Nurses_Attitudes_Related_To_Alarm_Fatigue_in_Critical_Care_Units_A_Systematic_Review)). Paine et al. (Journal of Hospital Medicine) defines non-actionable alarms and says evidence for alarm fatigue is "emerging" ([Paine et al., via zendy.io](https://zendy.io/title/10.1002/jhm.2520)). Another systematic review found interventions reduce false alarms but none measured alarm fatigue directly ([PMC](https://pmc.ncbi.nlm.nih.gov/articles/PMC10621293/)).
- No pooled meta-analytic false-alarm rate was found. The 72–99% figure is a range across a limited body of evidence, largely anecdotal, safety-database and small-study data.

**Interruptions and information overload (knowledge work).**
- Basex (2005): unnecessary interruptions consume about 28% of a knowledge worker's day; $588B/year US cost, based on an assumed $21/hour salary. Later Basex figure: $997B (2010). Basex sells research and tools; no independent replication of these totals was found. Treat as rough.
- CHI 2008 (Mark et al.), as cited in a secondary blog: about 23 minutes recovery after an interruption. Not fetched.
- CHI 2011 (Dabbish, Mark, González): 889 hours of observed behavior, 44% of interruptions self-generated. Via secondary source; not fetched.
- Journal of Management 2022 (Bush et al.): work interruptions increased engagement and collaboration, challenging the blanket "interruptions hurt" assumption. Via secondary source.

### Inferences
- The self-generated interruption finding (44%) supports pull-based presentation (on-demand, digest with user control) over push, but this is one observational study, and the same source implies the design lever is user-initiated checking rather than fewer alerts.
- Alert-fatigue evidence from clinical settings suggests a precision problem: when most alerts are non-actionable, users stop attending. This transfers as a design principle (raise precision, show actionability) rather than as a specific dashboard-vs-digest answer.

### Gaps
- No direct study found comparing dashboards, daily digests and on-demand queries for decision quality or attention cost.
- CHI studies and the Bush et al. paper were not fetched; numbers are from secondary summaries.
- No HCI evidence on digest length, summarization accuracy, or whether condensed summaries cause users to miss material.

## Provenance and trust: citations and links from condensed statements to raw records

### Takeaway
Anthropic's Citations API provides machine-generated grounding for claims drawn from supplied documents, which is the closest available practitioner tool. A citation shows where a claim came from but not that it was read correctly. The agent-practice analogue is restorable compression: keep a path or URL with every summary.

### Cited Findings

**Anthropic Citations API** ([Anthropic announcement](https://anthropic.com/news/introducing-citations-api); [Claude blog](https://claude.com/blog/introducing-citations-api), search snippets; 2025 launch)
- Developers attach source documents (PDF and plain text) to a request; Claude cites claims inferred from them. Documents are chunked into sentences.
- Pricing per Anthropic: normal input-token rates for documents; no output tokens charged for quoted text.
- Available on the Anthropic API, Vertex AI and later Amazon Bedrock. Model support has likely changed; check current docs. Official docs were not retrieved.

**Restorable compression** (Manus, see above): keep the reference, drop the bulk. This is provenance by design rather than by citation.

**Caveat on citations.** A third-party article notes a cited answer can still misread its source (secondary; not a primary finding).

### Inferences
- Provenance in agents currently comes in two forms: (a) model-generated citations to supplied documents, which verify location but not interpretation, and (b) structural references (paths, URLs, memory keys) kept alongside compressed content, which allow re-fetching. Form (b) is what Manus, Anthropic's note-taking, and LangChain's scratchpad patterns imply, but none of them evaluates whether agents re-fetch in practice.

### Gaps
- No measured data on how often citations or references are misread or ignored.
- Anthropic's official Citations documentation was not retrieved; the field names and current model support are unverified.
- No evidence on human trust effects of condensed-with-link vs full-text presentation was found.

## Source list (fetched or read)
- https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents (fetched)
- https://www.anthropic.com/engineering/equipping-agents-for-the-real-world-with-agent-skills (fetched)
- https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus (fetched)
- https://www.langchain.com/blog/context-engineering-for-agents (fetched)
- https://code.claude.com/docs/en/memory (fetched)
- https://cognition.ai/blog/dont-build-multi-agents (not fetched; via summaries)
- https://www.frontiersin.org/articles/10.3389/fdgth.2022.843747 (search snippet)
- https://anthropic.com/news/introducing-citations-api (search snippet)
