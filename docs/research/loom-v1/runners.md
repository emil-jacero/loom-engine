# Runners: Pi behind the step envelope

Status: proposed, 2026-11-18. **Priority: extremely low (owner, 2026-11-18).** Not on the roadmap. v1 only keeps the step envelope runner-neutral, so that a second runner can be added later without changing the kernel. Summarised in `report.html` (Risks).

## Why this exists

The report lists the risk "Dagger's agent loop is unproven". The research found no evidence on how Dagger's loop compares with established harnesses. v0 has evidence for one: it ran Pi with real models and passed its probe. This document records how Loom would run Pi as a second runner, so that the option stays cheap to take up.

## What v1 does now

- **Every role runs on Dagger's own agent loop.** There is no Pi runner in v1.
- **The envelope stays runner-neutral.** It is the only contract between the kernel and a module, so keeping it neutral costs nothing:
  - outcomes are Loom's closed set (done, ask, escalate, limit, invalid), never a harness's own end codes;
  - usage is input, output, cache-read and cache-write tokens;
  - messages are in Loom's journal format, not Dagger's;
  - artifacts, including the changed workspace, are referenced by digest.
- **No kernel code branches on the runner,** the same rule as "the kernel knows no workflow".

**When to revisit.** Milestone 3 gives the software factory's builder a real agent loop. If, on a seeded bug harder than v0's, the Dagger-native builder clearly does worse than v0's Pi numbers (below), take this up. Milestone 3 also runs a coding-agent harness (Claude Code or Codex) on the same bug, because people will compare the software factory with those. If the harness clearly does better, take this up as well.

## What v0 proved

- **A working Go Pi runner:** `ai-platform/loom-wt/integration/internal/pirunner`, about 2,500 lines with tests. The interface is `Run(ctx, launch, inputs, unitFolder, validate) -> (outputs, usage, end)`.
- **How it drives Pi:**
  - it starts `pi --mode rpc` with exactly the role's tool list;
  - a small extension (`harness.ts`) adds `submit` and `escalate`;
  - `models.json` points Pi at the owner's router, so Pi never holds a provider key;
  - Pi runs inside a `bwrap` jail, and any Pi version other than the pinned 1.5.0 is refused.
- **The probe passed (GO, 2026-11-07):**
  - 6 of 6 runs went green with Sonnet and Haiku, with zero submit retries and zero nudges;
  - each run took 0.5 to 1.3 minutes and about 1,100 output tokens;
  - killing Pi mid-edit and restarting the step from zero cost less than one full round.
- **What it did not prove:**
  - the task was a one-line fix, so recovery from a wrong first attempt was never tested;
  - v0 never kept a Pi conversation across a wait.

## The seam

```
kernel ──dagger api call──▶ role.run(bundle) ──▶ envelope
                                  │
                       runner: dagger-native | pi
```

The kernel sees one `dagger api call` per step, whichever runner the role uses.

- **In (the bundle):** prompt parts with their sources, the workspace directory, the granted tools, budgets (turns, minutes, tokens), the output schema, and optionally a session to continue.
- **Out (the envelope):** outcome, outputs, artifacts (the changed workspace, plus the session file for Pi), usage and messages.

## How a Pi step runs inside Dagger

1. **The image** holds the pinned Pi, the Loom extension and a driver binary. The driver is v0's `pirunner` logic, compiled to run inside the container.
2. **The driver** starts `pi --mode rpc`, sends the prompt parts, and checks each `submit` against the output schema. A refusal goes back to the model as the tool result. It nudges once when Pi stops without submitting, enforces the limits, and stops Pi with an RPC abort, then SIGTERM.
3. **The driver writes `envelope.json` and the session file.** The Dagger function returns the envelope as a JSON string, plus the changed directory.
4. **The function is `cache="never"`.** Otherwise Dagger returns the earlier result for the same inputs.

The driver has to run inside the container because `withExec` gives the caller no live stdin, so the kernel cannot hold Pi's RPC conversation through Dagger.

## The hard parts

| Concern | Dagger-native | Pi | Design |
|---|---|---|---|
| Model keys | The engine holds the key | Pi needs an endpoint | A gateway bound into the container as a service, with a token per step. The gateway also measures tokens, cache reads and latency the same way for both runners. |
| Tools | Dagger functions | Pi's built-in tools plus extension tools | Roles name tools from a registry, and each tool says which runners support it. `loom check` refuses a Pi role that uses a Dagger-only tool. `submit`, `ask`, `escalate` and the context tool exist once per runner. |
| Outcomes | Loom's closed set | v0's five ends | ok → done, contract-failure → invalid, escalation → escalate, limit → limit. `killed` is not an outcome: the kernel reruns the step, as for any crash. `ask` is new, so the extension needs an `ask` tool. |
| Waits | Rebuild the conversation from journaled `messages` (untested) | Pi's session file | On `ask`, store the session file by digest. After the answer, start Pi on that session with the answer as the next message. Untested. |
| Playback and insight | A workspace digest after every tool call, and spans for every step | The session file, and one span for the whole exec | The driver converts the session file to the journal format. Gap: Pi gives one workspace snapshot per step unless the extension snapshots after every write. |

## Choosing a runner per role

- **The role declares its runner,** and the run manifest records the runner and the harness version.
- **Compare on the same recorded inputs:** done rate, invalid rate, tokens, cache reads, minutes and judged quality. By hand at first; it is a Lab experiment after v1.
- **Likely split, if it is ever built:** Pi for tool-heavy coding roles (builder, fixer), Dagger-native for tool-light roles (scope, write, critic), where keeping the key in the engine and a digest after every tool call matter more.

## Checks, only when this is taken up

| Check | What it settles | Estimate |
|---|---|---|
| Pi in a Dagger container | The driver in the container, the gateway as a bound service, `submit` checking, the envelope out, `cache="never"` | 1 day |
| Pi session across a wait | Whether Pi 1.5.0 can continue a session from a stored file, with the answer as the next message | 2 hours |
| Pi and MCP | Whether Pi 1.5.0 can use MCP tools, or tools must be extension tools and command-line programs | 1 hour |

## Risks

1. **Network.** Dagger has no per-exec network control, so a Pi container can reach more than the gateway. This is the same open risk as for any tool container.
2. **Engine access.** v1 lets every container call the Dagger engine by default. A Pi container must run with `disableDaggerInDagger`, or Pi's bash can call the engine.
3. **Two implementations drift.** The standard tools exist once per runner. One scripted fake-model run against both runners (v0 has Pi's faux provider; Dagger-native needs a stub) keeps them in step.
4. **Pi moves.** Pin the version and refuse any other, as v0 did.

## Sources

- `ai-platform/loom-wt/integration/internal/pirunner/`: v0's Pi runner and its tests.
- `ai-platform/loom-wt/integration/.scratch/harness-mvp/issues/02-probe/go-no-go.md`: the probe result.
- `ai-platform/loom-wt/integration/.scratch/harness-mvp/issues/06-pi-runner-happy-path.md`, `07-jail.md`, `14-pi-runner-bad-ends-and-jail.md`: what the runner does.
- `report.html` (In Dagger, Risks): the Dagger v1.0.0-beta.27 facts used here (`dagger api call`, `cache="never"`, `disableDaggerInDagger`, no per-exec network control), re-checked 2026-11-17.
