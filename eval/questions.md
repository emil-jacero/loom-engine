# MVP evaluation questions

Status: draft, 2026-11-18. MVP step 1 in `docs/mvp.md`. Fix this list, `judging.md` and the pass mark before any workflow report exists.

Questions 1 to 6 each have a deep-research report. It is a **reference for checking facts**, not the baseline. Questions 7 to 10 are new and have none. The owner has read no report on their topics, and does not research them before the scored round. The first baseline is one `claude -p` prompt per question, for all ten, saved in `baseline/`. The second baseline, below the table, answers questions 7 to 10 only, saved in `harness/`.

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
| 7 | Weigh the evidence | How well can an LLM classifier tell when it is wrong? Compare the ways to get a confidence score (token log-probabilities, asking the model for a number, repeated sampling, conformal prediction, a second model as verifier), what the published evidence says about how well calibrated each is, and how to set the threshold below which a decision goes to a person. | None. Cited sources. |
| 8 | Risk and defence | An LLM agent reads web pages that it fetched, then calls tools. How do current systems defend against instructions hidden in those pages (prompt injection), and what measured evidence shows that each defence works? Cover defences in the model, designs that separate reading from acting, and limits on what tools may do. | None. Cited sources. |
| 9 | Rules and compliance | Under the GDPR, how long may a company in the EU keep raw workplace chat messages and meeting transcripts that it stores as context for AI agents? What do the regulation, the EDPB and national regulators say about retention limits, employees' data and the right to erasure, and how do Slack, Microsoft Teams and meeting-note tools implement retention? | None. Cited sources. |
| 10 | Test a claim | Do AI coding tools make teams write code faster than they can review it, and does quality fall as a result? Separate vendor reports from independent studies, give the numbers, and say which review practices have measured evidence that they keep quality up. | None. Cited sources. |

## First baseline: one prompt

Run by `baseline.py`, which saves each report unread and records its cost, time and model.

- **Arm:** Claude Code in restricted mode, started from an empty directory outside this repo.
- **Tools:** WebSearch and WebFetch only. It has no subagents, files or shell. That matches Loom's MVP tools and keeps this arm to one agent loop, so it stays different from the second baseline.
- **Nothing personal:** no user settings, hooks, `CLAUDE.md`, skills or MCP servers. A plain `claude -p` loads the owner's global instructions, which would change every report (tested 2026-11-20).
- **Model and effort:** `claude-opus-5-5` at effort `high`. Decided by the owner, 2026-11-20. Every arm uses the same model version (`judging.md`). Effort is a Claude Code setting, so Loom's steps set their own thinking budget.

## Pass mark

Decided by the owner, 2026-11-19.

- **The mark:** Loom wins at least 9 of the 10 questions against the first baseline. A workflow no better than the baseline meets that by chance 1% of the time.
- **Ties and facts:** a tie counts as no win, and Loom loses none on wrong facts.
- **Checking facts:** on questions 1 to 6, against the reference report. On questions 7 to 10, by cited sources, as described under the second baseline. That check is weaker. It misses a wrong claim that no other report contradicts.

## Second baseline: an existing deep-research harness

Decided by the owner, 2026-11-19. One prompt is a weak opponent, so Loom's reports are also judged against a tool built for the job.

- **Harness:** Claude Code's built-in `/deep-research` workflow. It uses the same models and search tools as the `claude -p` baseline, so only the structure differs. If the owner changes their mind, the alternative is Open Deep Research (`github.com/langchain-ai/open_deep_research`) on the same Claude model.
- **How it runs:** `baseline.py --arm harness` saves each report unread and records its cost, time and models. The prompt is `/deep-research `, then the same prompt as the first baseline.
- **Arm:** Claude Code in safe mode with no settings files, started from an empty directory outside this repo. It loads no `CLAUDE.md`, hooks, plugins or MCP servers (tested 2026-11-20). Restricted mode cannot run it, because that mode has no workflows.
- **Tools:** WebSearch, WebFetch and Workflow, and Read for one folder. The workflow starts about 95 agents: 5 that search, up to 15 that read a source, 3 that vote on each of up to 25 claims, and 1 that merges the result. A long result comes back as a file under `/tmp/claude-<uid>/`, which the session may read. The session then writes the report.
- **Discarded run:** the first run of question 7 had no Read tool, so the session wrote its report from a result cut off at 8,177 characters. It was discarded on 2026-11-20 before anyone read it, and the question was run again. The report and the reason are in `harness/discarded/`.
- **Questions:** 7 to 10, not the six that have a reference. A new question has no reference report, so the harness cannot agree with its own answer key, and the owner has not read the answers. The harness's reports are saved unread until the judging.
- **Judging:** questions 7 to 10 have three reports each: Loom's, the `claude -p` baseline's and the harness's. The owner ranks the three blind in one pass, and the ranking gives both pairwise results. Two separate pairings would show Loom's report twice, so the second one would not be blind.
- **What it has to show:** parity, not a win. Loom wins or ties at least 2 of the 4 questions and loses none on wrong facts. Loom's case is the gate, the record and feedback, not better research than a free tool. With this few questions it is a check for a clear loss, not a measurement.
- **Checking facts without a reference:** where reports disagree on a fact, check the source each one cites. A report that is wrong loses that question to each report that is right.
- **If Loom loses:** step 4 of `docs/mvp.md` copies the harness's claim-verification step into Loom's workflow, and the comparison runs again. That second comparison is recorded as not blind (`judging.md`).

## Question 11, after the scored round

Decided by the owner, 2026-11-25. The scored round missed the pass mark, and step 4 of `docs/mvp.md` replaces the stop rule with a fix and one new question. The owner had read nothing on this topic before the runs. It needs at least 15 sources, and no single page answers it. Loom and the first baseline answer it under the rules below, the reports are blinded and fact-checked as in the round, and the owner judges. It passes when Loom wins and has no wrong fact that matters. One question is a smoke check, not a measurement.

| # | Type | Question | Reference |
|---|---|---|---|
| 11 | Survey a field | Which open-weight LLMs released in 2026 score highest on agentic coding benchmarks such as SWE-bench Verified and Terminal-Bench? For each, give its licence, the hardware it needs to serve at 8-bit precision, and how the vendor's own scores compare with independent leaderboards. | None. Cited sources. |

## Rules for every scored run

They apply to both baselines.

1. **Same output template.** Every arm gets the same instruction for the report's shape, so the layout does not show which report is which. Each arm's prompt is the question, an empty line, then the text of `template.md`, unchanged.
2. **Cost and time are recorded** for every report in every arm, with the models used. A tie where one report cost five times the other, or more, counts as a loss for the costlier one.
3. **No arm gets help from the owner.** Loom's first plan is approved unchanged, because the owner has read the reference reports and a revised plan would pass answers to Loom that the baselines never get. If the harness asks clarifying questions, the answer is "proceed as written". The revise loop is covered by the kernel's tests, not by the scored runs.
4. **No arm can read the reference reports.** They are in this repo, under `docs/research/`, so every arm starts from an empty directory outside it. If the repo is public when the scored runs happen, an arm with web search can find them.
5. **A Loom run is run again only when something outside Loom stopped it.** That is the model endpoint, the search API or the engine, including a launch that reaches its time limit, and also an angle that was not researched for one of these reasons (`angle_errors` in `qNN.json`). A run that Loom's own checks ended, as `invalid` or `limit`, stands, and Loom loses that question. A delivered report is never run again. Decided by the owner, 2026-11-23.
