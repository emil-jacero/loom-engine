# MVP evaluation questions

Status: draft, 2026-11-18. MVP step 1 in `docs/mvp.md`. Fix this list, `judging.md` and the pass mark before any workflow report exists.

Each question has a deep-research report. It is a **reference for checking facts**, not the baseline. The first baseline is one plain `claude -p` prompt per question, saved in `baseline/`. The second baseline, below the table, uses new questions.

Each question can be answered from its own text and the web. It does not refer to Loom's design, and where it needs a setting, it states one in a sentence. Each reference report closes with a section about Loom. That section is not part of the fact check.

| # | Type | Question | Fact-check reference |
|---|---|---|---|
| 1 | Choose between options | Temporal, Restate, DBOS or a hand-written SQLite journal for a small Go workflow kernel: what does each cost to self-host, and what does it lock you into? One person builds and runs the kernel, its workflows are defined as data, and a run can wait a day for a person's answer. Compare the options, then recommend one, with YAGNI as a core principle. | `docs/research/durable-kernel-options/report.md` |
| 2 | Survey a field | How do teams evaluate changes to LLM prompts and workflows offline, and how many runs does a result need before it can be trusted? How do systems like Langfuse work, and when is it worth building your own instead? | `docs/research/llm-workflow-evaluation/report.md` |
| 3 | How something works | How do Hypothesis, Google Docs and GitHub anchor comments to part of a document, and what happens when the document changes? Include all prior art. | `docs/research/comment-anchoring-prior-art/report.md` |
| 4 | Fit to your setting | How do existing open-source projects and commercial products score CVE severity for a specific deployment (reachability, EPSS, VEX), how accurate are they, and how do they use AI? Look closely at OpenSSF's work. | `docs/research/contextual-cve-scoring/report.md` |
| 5 | One you already know well | How does prompt caching work at Anthropic, OpenAI and Google, and what invalidates the cache? | `docs/research/llm-prompt-caching/report.md` |
| 6 | Survey a field | How should an LLM agent platform collect and store what people tell it and what its runs produce, and use the right data at the right time? What should be kept raw, what distilled, and what presented? | `docs/research/data-collection-and-recall/report.md` |

## Second baseline: an existing deep-research harness

Decided by the owner, 2026-11-19. One prompt is a weak opponent, so Loom's reports are also judged against a tool built for the job.

- **Harness:** Claude Code's built-in `/deep-research` workflow. It uses the same models and search tools as the `claude -p` baseline, so only the structure differs. If the owner changes their mind, the alternative is Open Deep Research (`github.com/langchain-ai/open_deep_research`) on the same Claude model.
- **Questions:** new ones, not the six above. A new question has no reference report, so the harness cannot agree with its own answer key, and the owner has not read the answers. The harness's reports are saved unread until the judging.
- **Judging:** Loom and the harness answer each new question, and the two reports are judged against each other, blind, with the same pairwise method as the first baseline.
- **What it has to show:** parity, not a win. Loom wins or ties at least half of the new questions and loses none on wrong facts. Loom's case is the gate, the record and feedback, not better research than a free tool. With this few questions it is a check for a clear loss, not a measurement.
- **Checking facts without a reference:** where the two reports disagree on a fact, check the source each one cites. The report that is wrong loses that question.
- **If Loom loses:** step 4 of `docs/mvp.md` copies the harness's claim-verification step into Loom's workflow, and the comparison runs again.

## Rules for every scored run

They apply to both baselines.

1. **Same output template.** Every arm gets the same instruction for the report's shape, so the layout does not show which report is which.
2. **Cost and time are recorded** for every report in every arm, with the models used. A tie where one report cost five times the other, or more, counts as a loss for the costlier one.
3. **No arm gets help from the owner.** Loom's first plan is approved unchanged, because the owner has read the reference reports and a revised plan would pass answers to Loom that the baselines never get. If the harness asks clarifying questions, the answer is "proceed as written". The revise loop is covered by the kernel's tests, not by the scored runs.
4. **No arm can read the reference reports.** They are in this repo, under `docs/research/`, so every arm starts from an empty directory outside it. If the repo is public when the scored runs happen, an arm with web search can find them.

## Open before the set is fixed

1. **The pass mark was "at least 7 of 10".** A workflow no better than the baseline meets that by chance 17% of the time. Use at least 9 of 10 (1%). With the six questions above it is 6 of 6 (2%), because 5 of 6 is met by chance 11% of the time. A tie counts as no win, and the workflow loses none on wrong facts. Either add 4 more questions or accept 6 of 6.
2. **The owner has read every reference report.** That makes fact-checking stricter but means the owner is not a blind reader of the topic. Record this in `judging.md`.
3. **How many new questions does the second baseline get?** Proposed: 4. With fewer than 3, "at least half" means little. They do not count toward the pass mark in point 1, because they have no reference report.
