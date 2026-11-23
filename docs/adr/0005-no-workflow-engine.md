# No workflow engine

Status: decided by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`.

**Context.** The kernel must survive a restart while a run waits for a person, and it must record every transition. [Temporal](https://temporal.io), [Restate](https://restate.dev), [DBOS](https://dbos.dev) and two Go libraries ([River](https://github.com/riverqueue/river), [go-workflows](https://github.com/cschleiden/go-workflows)) offer durable execution. The evidence is in `docs/research/eval-questions/durable-kernel-options/`: the comparison in `report.md` and the verdict in `judge.md`.

## Decided

1. **The kernel is a hand-written state machine that keeps its state in SQLite.**
2. **`Next(topology, state, outcome)` has no I/O.** It only computes the next state.
3. **Every effect is behind the `Runner` and `Store` interfaces.**
4. **No engine concept enters the journal.**

Rules 2 to 4 keep a later switch cheap: an engine could host the same loop with `Next()`, the envelope and the topology unchanged.

## Considered

- **Temporal, Restate, DBOS, go-workflows and River.** Temporal and Restate are servers that the kernel would run next to itself and call through a Go SDK. DBOS, River and go-workflows are Go libraries that run inside the kernel. DBOS and River need Postgres, and only go-workflows fully supports SQLite. River is a job queue, not a workflow engine. Each of the others makes code durable. Loom's workflow is data, and the kernel already records every transition, so none solves a problem Loom has. Each would add a second journal next to Loom's own.

## Consequences

- The kernel owns every crash boundary. The crash-injection tests are the price (`docs/mvp.md`, test strategy).
- The MVP runs one kernel process. Leases and a second replica are not built.

## Review when

Any of these happens. The verdict lists one more.

- **The topology stops being data.** A fifth kind of step or a guard language is the sign.
- **The stepped turn is hard to resume** from journaled messages.
- **Gates need a second and third kind of deadline or reminder.**
- **The kernel needs more than one replica.**
- **Crash-injection tests keep finding steps that run twice,** and fixing them costs more than a week.
