# Dagger and Container-use for agentic workflows

Date: 2026-11-16. Raw data: `raw/workflow-result.json` (synthesized result), `raw/journal.jsonl` (every agent's output).

## Bottom line

- **Dagger is not a harness.** It is a container-based workflow engine with an LLM primitive. You build your own agent loop on it.
- **Container-use is not a harness either.** It is an MCP server and CLI that sandboxes an existing harness (Claude Code, Cursor, Goose, VS Code, and others). It is a separate project from the Dagger Engine, built by the Dagger team and powered by Dagger.
- **Sandbox strength is ordinary container isolation.** The host kernel is shared. No source gives a threat model.
- **Evidence is thin.** Nearly all of it is vendor-sourced. Container-use calls itself experimental. No independent benchmarks or production reports were found.

## 1. What Dagger can do for agents

- LLMs are a native type in the Dagger API. Providers: OpenAI, Anthropic, Google, Ollama.
- Chain calls with `withPrompt`, `withPromptFile`, `withEnv`, `withModel`, and loop.
- You write ordinary Dagger functions and expose them through an `Env`. Each function on a Dagger object in the Env becomes a tool automatically. No separate tool schema.
- Outputs are read back as typed Dagger objects.
- MCP servers can be attached (`with_mcp_server`). Individual functions can be blocked from the tool list.
- A "build-an-agent" example exists (a coding agent called Doug). v0.19 is described as including a build-an-agent theme (secondary source, 2-1 vote).
- Evals-as-code is a documented pattern.
- Confidence: high on the mechanism. Medium on the staging: it was experimental around v0.17-0.18.

## 2. How well does it do it

**Sandboxing (medium confidence)**
- LLM operations run on the containerized Dagger runtime.
- Give the LLM an Env containing a `Container` and its command execution is scoped to that container.
- Isolation is container-level and shares the host kernel. Neither Dagger nor Container-use publishes a threat model.
- For untrusted or autonomously generated code, one blog recommends VM-level isolation (Firecracker, Kata). That source is low authority, but the shared-kernel point is standard.
- Open: network egress, secrets handling, whether stronger runtimes (gVisor, Kata) can be used.

**Container-use sandbox model (high confidence)**
- Each agent gets a fresh container on its own git branch (Dagger containers plus git worktrees).
- Parallel agents do not collide at runtime. Failed experiments can be discarded.
- CLI: `list`, `watch`, `log`, `diff`. Interactive terminal access and service tunneling.
- You review with standard git. Requires Docker and Git.
- Caveats: "without conflicts" holds at runtime only, and merge conflicts can still appear later. Discarding is manual (branch delete or checkpoint restore).

**Tools**
- Tooling is the strongest design point. Your code is the tool surface, so there is no schema duplication.
- No evidence on how well it holds up against established harnesses on loop quality, context management or reliability.

**Maturity**
- Container-use is labeled Experimental ("early development and actively evolving", v0.4.2 cited). The docs warn of breaking changes.
- Main sources are 7-19 months old (April to August 2025). Details may have changed.

## 3. Harness or not

| | Dagger | Container-use |
|---|---|---|
| What it is | Workflow engine with an LLM primitive | MCP server and CLI, Apache-2.0 |
| Owns the agent loop | You write it | No. The host agent does |
| Role | Substrate to build agents on | Sandbox for an existing agent |

This is our interpretation (medium confidence). Two source claims that bear on the framing were refuted or split in verification (1-2 and 0-3). The docs frame Dagger as CI and workflow infrastructure that serves agents with guardrails and context.

## 4. How to develop on top of it

Three paths, from least to most work:

1. **Sandbox an existing agent.** Register Container-use as an MCP server:
   ```
   claude mcp add container-use -- container-use stdio
   ```
   `cu` is a short alias. About 18 agents are listed on its agent-integrations page.
2. **Build your own agent.** Write Dagger modules and functions in a supported SDK (Go, Python, TypeScript are the commonly cited; the full list was not verified). Put them in an `Env`, attach it to an `LLM`, then read the outputs.
3. **Follow the build-an-agent example** (Doug) as a template.

## 5. Caveats

- Almost every claim comes from Dagger's own blog, README or docs, or from secondary summaries.
- **The two docs.dagger.io pages you linked were not usable.** The fetches of `docs.dagger.io/ai-agents`, `/quickstart/agent`, `/api/llm` and others returned nothing usable (rated "unreliable"). The current docs were not read directly. Treat the SDK language list and the current LLM API stability as unconfirmed.
- Container-use last-commit and release cadence were not confirmed.
- Run stats: 20 sources fetched, 69 claims extracted, 25 verified, 23 confirmed, 2 killed, 8 claims dropped for budget.

## 6. Open questions

1. How does Dagger's LLM and Env loop compare with Claude Code or the Agents SDK for production agents?
2. What is the real security posture: egress, secrets, escape risk, stronger runtimes?
3. How are merge conflicts between parallel agent branches handled?
4. Which SDK languages and which LLM API surface (stable or experimental) apply as of late 2026?

## Sources

- https://dagger.io/blog/llm/
- https://dagger.io/blog/evals-as-code
- https://dagger.io/blog/agent-container-use
- https://github.com/dagger/container-use
- https://container-use.com/introduction
- https://pkg.go.dev/github.com/dagger/container-use
- https://www.infoq.com/news/2025/08/container-use
- https://aicoolies.com/tools/dagger-container-use
- https://www.plushcap.com/content/dagger/blog/dagger-dagger-019-performance-new-apis-build-an-agent
- https://jimmysong.io/en/ai/dagger
- https://nextkicklabs.substack.com/p/firecracker-vs-docker-security-tradeoffs
