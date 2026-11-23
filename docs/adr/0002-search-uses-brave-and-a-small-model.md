# `search` uses Brave Search and a small model

Status: decided by the owner, 2026-11-21. MVP step 2 in `docs/mvp.md`.

**Context.** `research` needs web search. Loom's reports are judged against two baselines made with Claude Code. Its WebSearch tool is a call to a small model that uses Anthropic's web search tool: the harness runs' records show all 172 searches under `claude-haiku-5-5` (`eval/harness/*.json`). Anthropic's web search is reported to run on Brave Search, which has been on Anthropic's list of subprocessors since March 2025. `eval/questions.md` says the arms use the same search tools, so that only the structure differs.

## Decided

1. **`search(query)` asks the Brave Search API,** with a plain HTTP request and no package.
2. **A small model (`claude-haiku-5-5`) reads the results and writes a short summary.** `search` returns the summary and the list of results (title and URL). That is the shape Claude Code's WebSearch returns.
3. **Brave's response is stored as a raw source.** Nothing in it is encrypted, so principle 5 holds for the small model's call too: its input, its output and its token count are on record.
4. **`fetch(url)` stays Loom's own HTTP request,** so the raw page can be stored under its digest (principle 9).

## Why

- **It is the closest match to the baselines' search that can be recorded.** As far as is known, the index is the same, and so is the model that reads the results.
- **Plain data.** Anthropic's own tool returns page text encrypted, so the journal could not hold what the small model saw.
- **Price does not decide.** Brave lists $5 per 1,000 searches, and a scored round is a few hundred searches.

## How far "the same" goes

- **The index is not proven to be the same.** The link to Brave rests on press reports from March 2025 and on sites that track Anthropic's list. The list itself loads only in a browser and was not read for this ADR. One site reports a second search subprocessor (turbopuffer) since May 2026.
- **The query is not the same.** Anthropic does not publish how many results its tool asks for, or what it does with them.
- **The small model's prompt is not the same.** Claude Code's prompt for its search model is not published.

A difference between the arms can therefore still come from search. It is smaller than with a different index.

## Considered

Prices as listed on 2026-11-21.

| Option | Per 1,000 searches | Why not |
|---|---|---|
| Anthropic's web search tool, through a small model | $10, plus tokens | It is exactly the baselines' search. Its page text comes back encrypted, so the call cannot be recorded whole. |
| Tavily | $8 | A different index |
| Exa | $7 | A different index |

## Consequences

- **A new vendor.** The owner needs a Brave Search API account and key before the `research` slice of step 4. Brave sees every search query.
- **The step's cost includes Brave's fee and the small model's tokens,** so the envelope counts both.
- **Checked in the scaffold:** a function that a model calls as a tool can make a model call of its own through the Dagger engine. So the tools module needs no model key and no package. The check ran on beta.28 against a local stand-in for the Anthropic API, not the real one. The call that `search` makes also carries Dagger's 13 built-in tools, about 5,000 tokens (`docs/program-design.md`, open point 7).
- **Set in step 4:** `search` uses Brave's web search endpoint (`/res/v1/web/search`) and asks for 10 results. Each result has a title, an address, a date and a snippet of about 250 characters. The owner's plan gives no extra snippets, and Brave's endpoint for page extracts (`/res/v1/llm/context`) is not in it. The number of results is tuned on the tuning questions, not on the ten.
- **The small model's call has a cap of 4,096 output tokens.** `claude-haiku-5-5` thinks by default, and a cap of 1,024 cut off most summaries (`docs/program-design.md`, open point 9).

## Review when

Anthropic's web search stops running on Brave, or a baseline is made again with another search tool.
