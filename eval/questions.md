# MVP evaluation questions

Status: draft, 2026-11-18. MVP step 1 in `docs/mvp.md`. Fix this list, `judging.md` and the pass mark before any workflow report exists.

Each question has a deep-research report. It is a **reference for checking facts**, not the baseline. The baseline is one plain `claude -p` prompt per question, saved in `baseline/`.

| # | Type | Question | Fact-check reference |
|---|---|---|---|
| 1 | Choose between options | Temporal, Restate, DBOS or a hand-written SQLite journal for a small Go workflow kernel: what does each cost to self-host, and what does it lock us into? Compare the options, then critique them against our design, with YAGNI as a core principle. | `docs/research/durable-kernel-options/report.md` |
| 2 | Survey a field | How do teams evaluate changes to LLM prompts and workflows offline, and how many runs does a result need before it can be trusted? How do systems like Langfuse work, and why would we build this ourselves? | `ai-platform/research/llm-workflow-evaluation/report.md` |
| 3 | How something works | How do Hypothesis, Google Docs and GitHub anchor comments to part of a document, and what happens when the document changes? Include all prior art. | `ai-platform/research/comment-anchoring-prior-art/report.md` |
| 4 | Fit to your setting | How do existing open-source projects and commercial products score CVE severity for a specific deployment (reachability, EPSS, VEX), how accurate are they, and how do they use AI? Look closely at OpenSSF's work. | `ai-platform/research/contextual-cve-scoring/report.md` |
| 5 | One you already know well | How does prompt caching work at Anthropic, OpenAI and Google, and what invalidates the cache? | `ai-platform/research/llm-prompt-caching/report.md` |
| 6 | Survey a field | How should a platform collect and store data efficiently, and use the right data at the right time? What should be kept raw, what distilled, and what presented? | `ai-platform/research/data-collection-and-recall/report.md` |

## Open before the set is fixed

1. **The pass mark was "at least 7 of 10".** A workflow no better than the baseline meets that by chance 17% of the time. Use at least 9 of 10 (1%). With the six questions above it is 6 of 6 (2%), because 5 of 6 is met by chance 11% of the time. A tie counts as no win, and the workflow loses none on wrong facts. Either add 4 more questions or accept 6 of 6.
2. **The owner has read every reference report.** That makes fact-checking stricter but means the owner is not a blind reader of the topic. Record this in `judging.md`.
3. **Questions 1 to 4 and 6 are partly about Loom itself.** The MVP's tools are web search and fetch only, so neither the workflow nor the baseline can read the Loom design docs. Either drop the Loom-specific parts of the wording, or paste the relevant design text into the question for both runs.
4. **The second baseline is not chosen.** One `claude -p` prompt is a weak opponent, so the reports are also compared with an existing deep-research harness. Open: which harness, and what the comparison has to show. One constraint: the reference reports above were written by a deep-research harness in Claude Code. The same harness as a baseline would agree with its own answer key, and the owner has read its reports.
