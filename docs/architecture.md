# Architecture

Status: approved by the owner, 2026-11-21. MVP step 2 in `docs/mvp.md`. This page covers milestone 1, the MVP, and the gateway of milestone 5. `docs/design.md` describes v1, and "Cut from the MVP" in `docs/mvp.md` lists what comes back in which milestone. The reasons for the choices here are in `docs/adr/`.

## Components

```
person ──▶ loom CLI ──▶ store (SQLite) ◀──▶ kernel loop ──▶ dagger api call ──▶ Dagger engine
                                               │                                 │
                                               ▼                                 ├─ step modules ─────▶ model provider
                                       artifact directory                        └─ tools module ─────▶ web search, web pages
```

| Component | What it does |
|---|---|
| `loom` CLI | One Go binary. `start`, `status` and `answer` read and write the store. `serve` runs the kernel loop. `view` serves a page on the store (ADR 0020), where a person also answers a gate and opens its review page (ADR 0030). |
| Kernel loop | Picks a run that is `ready`, launches its step, records the result and picks the next state. It launches several runs at the same time, and starts and follows the runs inside a run (ADR 0037). It writes the journal, and it is the only writer of the artifact directory. |
| Model proxy | Part of the kernel. It runs in `loom serve`, between the Dagger engine and the model provider (ADR 0007). It writes the journal entries of each model call, and their bodies to the store (ADR 0021, ADR 0022). |
| Gateway | Part of the kernel, on the listener of the model proxy. A step calls an outside service through it and holds no key. It checks each call against the grants of the step, adds the credential and writes the call to the journal (ADR 0033, ADR 0034). |
| Engine | A Dagger engine that Loom starts, in a container with no network. Its one way out is the gateway of a running `loom` (ADR 0036). |
| Store | One SQLite file. `runs` holds where each run is, and `journal` holds what happened (ADR 0006). `bodies` holds the raw request and reply of each model call (ADR 0022). |
| Artifact directory | One file per artifact, named by its SHA-256 digest. |
| `dagger api call` | One subprocess per launch. It prints the step's envelope as JSON (ADR 0001). |
| Workflow | `workflows/deep-research/`. Its manifest `workflow.json` holds the topology. Its step modules `scope`, `research` and `write`, in Python, each run one role on Dagger's agent loop through the function `run` and return an envelope. |
| Tools module | Python. `search` and `fetch`, which a role's model calls as tools. |
| Model provider | Anthropic's API. A role's model calls leave from the Dagger engine. |
| Web search | The Brave Search API. `search` calls it, and a small model summarises the results (`docs/milestones/1-mvp/decisions.md`). `fetch` gets a page with a plain HTTP request. |

## One run, end to end

1. **Start.** `loom start deep-research "<question>"` reads the manifest `workflow.json` of the workflow folder and writes a `runs` row: a copy of the topology, the module digest, the question, state `scope` and status `ready`.
2. **Launch.** `loom serve` picks the run. It writes a start record, sets the status to `running`, and launches `scope` with the question.
3. **Record.** `scope` returns an envelope with the outcome `done` and a plan. In one transaction the kernel writes the end record (outcome, output, conversation, token usage) and moves the run to the state `plan`. That state is a gate, so the status becomes `waiting`.
4. **Wait.** Nothing runs. No process holds the run, so the kernel and the engine can stop and start again.
5. **Answer.** `loom answer <run> approve` writes the answer to the journal and sets the status to `ready`. With `revise`, the run goes back to `scope`, and the comment is part of that step's input.
6. **Research.** The kernel launches `research` with the approved plan, read from the journal. The model calls `search` and `fetch`. The envelope holds the findings and every raw source: each search response and each fetched page. The kernel stores each one under its digest, and the end record points to them.
7. **Write.** The kernel launches `write` with the findings. Its envelope holds the report, which is stored the same way. `write` is the last step, so the run becomes `delivered`, and `loom status <run>` shows where the report is.

A launch that returns no valid envelope is launched once more (principle 2). A step that ends as `limit` or `invalid` ends the run as `abandoned`.

## Where the keys live

- **The model key** is in the environment of `loom serve`, which hands it to `dagger api call`. The Dagger engine uses it for every model call, including the small model inside `search`. No module code reads it.
- **The search key** is a Brave Search API key. The topology names it for the step that needs it, it reaches the tools module as a Dagger secret, and only `search` reads it.
- **The key of a connection** stays with the kernel. The gateway reads it from its place at the moment of a call, and adds it after the call has left the step (ADR 0033).
- **No key is in** the store, the journal, an artifact, a module's source or a model's context. A model can only call `search` and `fetch`, and neither returns a key.
