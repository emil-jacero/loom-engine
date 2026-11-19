# MVP evaluation questions

Status: draft, 2026-11-18. MVP step 1 in `docs/mvp.md`. Fix this list, `judging.md` and the pass mark before any workflow report exists.

Questions 1 to 6 each have a deep-research report. It is a **reference for checking facts**, not the baseline. Questions 7 to 10 are new and have none. The first baseline is one plain `claude -p` prompt per question, for all ten, saved in `baseline/`. The second baseline, below the table, answers questions 7 to 10 only.

The six reference reports live together in `docs/research/eval-questions/`, one folder per question, so `docs/research/` stays uncluttered. The paths in the table point there. They were moved on 2026-11-19; older notes may still use `docs/research/<name>/`.

Each question can be answered from its own text and the web. It does not refer to Loom's design, and where it needs a setting, it states one in a sentence. Each reference report closes with a section about Loom. That section is not part of the fact check.

| # | Type | Question | Fact-check reference |
|---|---|---|---|
| 1 | Choose between options | Temporal, Restate, DBOS or a hand-written SQLite journal for a small Go workflow kernel: what does each cost to self-host, and what does it lock you into? One person builds and runs the kernel, its workflows are defined as data, and a run can wait a day for a person's answer. Compare the options, then recommend one, with YAGNI as a core principle. | `docs/research/eval-questions/durable-kernel-options/report.md` |
| 2 | Survey a field | How do teams evaluate changes to LLM prompts and workflows offline, and how many runs does a result need before it can be trusted? How do systems like Langfuse work, and when is it worth building your own instead? | `docs/research/eval-questions/llm-workflow-evaluation/report.md` |
| 3 | How something works | How do Hypothesis, Google Docs and GitHub anchor comments to part of a document, and what happens when the document changes? Include all prior art. | `docs/research/eval-questions/comment-anchoring-prior-art/report.md` |
| 4 | Fit to your setting | How do existing open-source projects and commercial products score CVE severity for a specific deployment (reachability, EPSS, VEX), how accurate are they, and how do they use AI? Look closely at OpenSSF's work. | `docs/research/eval-questions/contextual-cve-scoring/report.md` |
| 5 | One you already know well | How does prompt caching work at Anthropic, OpenAI and Google, and what invalidates the cache? | `docs/research/eval-questions/llm-prompt-caching/report.md` |
| 6 | Survey a field | How should an LLM agent platform collect and store what people tell it and what its runs produce, and use the right data at the right time? What should be kept raw, what distilled, and what presented? | `docs/research/eval-questions/data-collection-and-recall/report.md` |
| 7 to 10 | | Not written yet. | None. Facts are checked by cited sources. |

## Pass mark

Decided by the owner, 2026-11-19.

- **The mark:** Loom wins at least 9 of the 10 questions against the first baseline. A workflow no better than the baseline meets that by chance 1% of the time.
- **Ties and facts:** a tie counts as no win, and Loom loses none on wrong facts.
- **Checking facts:** on questions 1 to 6, against the reference report. On questions 7 to 10, by cited sources, as described under the second baseline. That check is weaker. It misses a wrong claim that no other report contradicts.

## Second baseline: an existing deep-research harness

Decided by the owner, 2026-11-19. One prompt is a weak opponent, so Loom's reports are also judged against a tool built for the job.

- **Harness:** Claude Code's built-in `/deep-research` workflow. It uses the same models and search tools as the `claude -p` baseline, so only the structure differs. If the owner changes their mind, the alternative is Open Deep Research (`github.com/langchain-ai/open_deep_research`) on the same Claude model.
- **Questions:** 7 to 10, not the six that have a reference. A new question has no reference report, so the harness cannot agree with its own answer key, and the owner has not read the answers. The harness's reports are saved unread until the judging.
- **Judging:** questions 7 to 10 have three reports each: Loom's, the `claude -p` baseline's and the harness's. The owner ranks the three blind in one pass, and the ranking gives both pairwise results. Two separate pairings would show Loom's report twice, so the second one would not be blind.
- **What it has to show:** parity, not a win. Loom wins or ties at least 2 of the 4 questions and loses none on wrong facts. Loom's case is the gate, the record and feedback, not better research than a free tool. With this few questions it is a check for a clear loss, not a measurement.
- **Checking facts without a reference:** where reports disagree on a fact, check the source each one cites. A report that is wrong loses that question to each report that is right.
- **If Loom loses:** step 4 of `docs/mvp.md` copies the harness's claim-verification step into Loom's workflow, and the comparison runs again.

## Rules for every scored run

They apply to both baselines.

1. **Same output template.** Every arm gets the same instruction for the report's shape, so the layout does not show which report is which.
2. **Cost and time are recorded** for every report in every arm, with the models used. A tie where one report cost five times the other, or more, counts as a loss for the costlier one.
3. **No arm gets help from the owner.** Loom's first plan is approved unchanged, because the owner has read the reference reports and a revised plan would pass answers to Loom that the baselines never get. If the harness asks clarifying questions, the answer is "proceed as written". The revise loop is covered by the kernel's tests, not by the scored runs.
4. **No arm can read the reference reports.** They are in this repo, under `docs/research/`, so every arm starts from an empty directory outside it. If the repo is public when the scored runs happen, an arm with web search can find them.

## Open before the set is fixed

1. **Questions 7 to 10 are not written.** Each follows the rule above the table. Each is on a topic that has no report in `docs/research/` and that the owner has read no report on.
