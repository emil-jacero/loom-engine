# Decisions of milestone 1

This file holds decisions of milestone 1 that are not architectural decisions. Each one was a record in `docs/adr/` until 2026-12-04. An ADR holds one architectural decision, so these moved here with their reasons. The text of each entry is the text of its old record.

## `search` uses Brave Search and a small model

Status: decided by the owner, 2026-11-21. MVP step 2 in `docs/mvp.md`. This entry was ADR 0002 until 2026-12-04.

**Context.** `research` needs web search. Loom's reports are judged against two baselines made with Claude Code. Its WebSearch tool is a call to a small model that uses Anthropic's web search tool: the harness runs' records showed all 172 searches under `claude-haiku-5-5` (archived in git history when `eval/` was removed). Anthropic's web search is reported to run on Brave Search, which has been on Anthropic's list of subprocessors since March 2025. `questions.md` says the arms use the same search tools, so that only the structure differs.

### Decided

1. **`search(query)` asks the Brave Search API,** with a plain HTTP request and no package.
2. **A small model (`claude-haiku-5-5`) reads the results and writes a short summary.** `search` returns the summary and the list of results (title and URL). That is the shape Claude Code's WebSearch returns.
3. **Brave's response is stored as a raw source.** Nothing in it is encrypted, so principle 5 holds for the small model's call too: its input, its output and its token count are on record.
4. **`fetch(url)` stays Loom's own HTTP request,** so the raw page can be stored under its digest (principle 9).

### Why

- **It is the closest match to the baselines' search that can be recorded.** As far as is known, the index is the same, and so is the model that reads the results.
- **Plain data.** Anthropic's own tool returns page text encrypted, so the journal could not hold what the small model saw.
- **Price does not decide.** Brave lists $5 per 1,000 searches, and a scored round is a few hundred searches.

### How far "the same" goes

- **The index is not proven to be the same.** The link to Brave rests on press reports from March 2025 and on sites that track Anthropic's list. The list itself loads only in a browser and was not read for this record. One site reports a second search subprocessor (turbopuffer) since May 2026.
- **The query is not the same.** Anthropic does not publish how many results its tool asks for, or what it does with them.
- **The small model's prompt is not the same.** Claude Code's prompt for its search model is not published.

A difference between the arms can therefore still come from search. It is smaller than with a different index.

### Considered

Prices as listed on 2026-11-21.

| Option | Per 1,000 searches | Why not |
|---|---|---|
| Anthropic's web search tool, through a small model | $10, plus tokens | It is exactly the baselines' search. Its page text comes back encrypted, so the call cannot be recorded whole. |
| Tavily | $8 | A different index |
| Exa | $7 | A different index |

### Consequences

- **A new vendor.** The owner needs a Brave Search API account and key before the `research` slice of step 4. Brave sees every search query.
- **The step's cost includes Brave's fee and the small model's tokens,** so the envelope counts both.
- **Checked in the scaffold:** a function that a model calls as a tool can make a model call of its own through the Dagger engine. So the tools module needs no model key and no package. The check ran on beta.28 against a local stand-in for the Anthropic API, not the real one. The call that `search` makes also carries Dagger's 13 built-in tools, about 5,000 tokens (`docs/program-design.md`, open point 7).
- **Set in step 4:** `search` uses Brave's web search endpoint (`/res/v1/web/search`) and asks for 10 results. Each result has a title, an address, a date and a snippet of about 250 characters. The owner's plan gives no extra snippets, and Brave's endpoint for page extracts (`/res/v1/llm/context`) is not in it. The number of results is tuned on the tuning questions, not on the ten.
- **The small model's call has a cap of 4,096 output tokens.** `claude-haiku-5-5` thinks by default, and a cap of 1,024 cut off most summaries (`docs/program-design.md`, open point 9).

### Review when

Anthropic's web search stops running on Brave, or a baseline is made again with another search tool.

## A step is launched at most twice

Status: decided by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`. This entry was ADR 0003 until 2026-12-04. Principle 2 in `docs/principles.md` states the rule in short.

**Context.** A step can be running when the kernel stops, and a launch can fail before it returns. Running a step again is hard to get right when the step leaves state behind, such as a worktree or half a journal, because the rules for picking that state up are hard to predict. Loom's steps leave nothing behind. A step has no worktree, and its output counts only when the kernel commits the end record.

### Decided

1. **A launch that returns no valid envelope is a failed launch.** That covers a crash, a timeout and bad JSON. It is not an outcome.
2. **A step gets at most two launches.** The kernel counts the start records since the run entered the step. After one failed launch it launches the step again from the same recorded inputs. After a second it ends the step as `invalid`.
3. **An envelope that says `limit` or `invalid` is final.** It is the step's own answer, so the step is not launched again.
4. **A restart is not a special case.** A kernel that starts and finds a run `running` treats the open launch as failed and applies rule 2. There is no resume mode.
5. **Only an unfinished step is launched again.** A step with an end record is never relaunched, and a run that has ended stays ended (principle 3).

### Considered

- **End the run when a launch fails.** It meets the MVP's "done when", which only needs a restart during a wait. Rejected: a `research` step costs dollars and minutes, and one network error would throw away the run and the person's answer at the gate.
- **Launch again without a limit.** Rejected: a step that always crashes would spend without end.

### Consequences

- **A failed launch leaves no conversation and no token count.** Its cost is spent and not recorded. When the kernel sees the failure, it records the error text.
- **A step can run twice, so the model provider can be paid twice.** `search` and `fetch` only read, so nothing outside Loom changes twice.
- **A crash between storing an artifact and the commit leaves a file that no record points to.** It is harmless, because its name is its digest.
- **The crash-injection tests check this rule** at each boundary inside a step (`docs/mvp.md`, test strategy).

### Review when

Steps get a workspace and stepped turns (milestone 3 in `docs/mvp.md`). Dagger runs each step in a container, so a failed launch still leaves nothing behind. If the kernel then records the conversation and a workspace digest after each turn, a second launch could continue from the last recorded turn instead of starting again. Not checked: whether the engine keeps a workspace that long, or the kernel has to export it.
