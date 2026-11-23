# Judge's verdict: Hand-write the kernel as a persisted state machine, because Loom's workflow is data and none of the five options solves a problem Loom has

## Summary

The report compares engines on how they run durable code. Loom's kernel is not durable code. The topology is JSON, and `Next(topology, state, outcome)` is a pure function. Every step is a stateless `dagger api call` that returns an envelope. Context is rebuilt from the record each time. A wait is a status value in a table (MVP-work, "Starting material for the program design"; framework report, "One rule decides where durability starts"). In that shape, replay and determinism rules are nothing Loom has to live with, and nothing it can benefit from.

What the kernel needs is a `runs` table, an append-only `journal` table, a single-process loop, and a startup rule for steps found `running`. That is the "hand-written" option as the MVP doc already specifies it. It is not the "hand-written replay journal" the report prices. The report's axis ("how much infrastructure you run versus how much durability logic you own") misses this category. The cost lists it attaches to hand-written work (lease claims, `due_at` timer table, outbox, sweeper) mostly do not apply here (see "The hand-written option, priced for Loom" below).

## The hand-written option, priced for Loom

This is what the roadmap needs, and what it does not:

| Report's hand-written burden | Needed by Loom? |
|---|---|
| Claim with leases | Not in the MVP: one `serve` process. At milestone 3, only if the kernel runs as several replicas. The docs do not say it does. A `SELECT ... FOR UPDATE SKIP LOCKED` claim plus a lease column is the standard fix. |
| `due_at` timer table | No. Gates wait for an answer, and no doc gives a gate a deadline or timeout. Schedules arrive in milestone 5 as Triggers on the platform, which start runs. They are not a run-level timer. |
| LISTEN/NOTIFY wakeups | No. A human answers a gate. Polling every second costs nothing, so the report's NOTIFY caveats do not matter. |
| Idempotency keys | Not in the MVP. Milestone 2 needs them for side-effecting programs such as opening a PR. Every option needs them, because Temporal and DBOS activities are also at-least-once. No option removes this. |
| Outbox | Probably not. Gate cards in milestone 3 are rendered from the store by loom-frontend. |
| Recovery sweeper | A startup rule: `running` goes back to `ready`. This is the crash rule from MVP-work ADR 3. |
| Crash-injection tests | Yes. This is the real cost, and the doc under-specifies it (see weaknesses). |

One property matters more than the checklist. Principle 5, "Record, then act", requires that the journal is written before the run's state changes. With a hand-written kernel, the journal append and the `runs` update are one transaction in one SQLite or Postgres database. With any external engine you have two records of truth: the engine's history and Loom's journal. The journal must exist regardless. Milestone 1 stores it as OTLP-shaped records (Design, "Insight"). Milestones 2 and 4 depend on it for playback and for feedback tracing. Lab reads it after v1. So an engine adds a second journal and a dual-write problem. It replaces nothing.

## Per-option critique

**Temporal (rank last for the MVP, third for v1).**
- The cost: it needs a server cluster and a separate store, plus visibility storage in production. Locally it needs `start-dev` as a second long-lived process. That breaks principle 7 ("Boring tools. The Go standard library, SQLite and subprocesses") and the MVP scope ("runs locally on SQLite").
- The unused value: code-as-workflow with determinism. Loom has deliberately turned the workflow into data. Dropping `branch`, `parallel`, `race` and similar v0 vocabulary is the stated aim of "One rule decides where durability starts".
- Using it anyway: you would write one generic workflow that interprets the JSON, with the Dagger call as the activity. That workflow is the kernel loop, so Temporal would only be hosting a `for` loop that SQLite already hosts.
- The report's own cost points land hard for a product teams self-host. It has no RBAC or audit logging, and releases come about every two weeks. Each customer would run a Temporal cluster next to Postgres and a Dagger engine per project.
- Credit: the most mature option, and it has signals, updates and durable timers if gate semantics grow. It is the best escape hatch if the kernel becomes a burden (see the conditions below).

**Restate (rank fifth for the MVP, fourth for v1).**
- Your code runs as HTTP endpoints that Restate calls. Loom's units are Dagger subprocesses, so you would wrap `dagger api call` in a Go HTTP service.
- Its main design feature, immutable deployments pinned per invocation, solves a version problem that Loom solves with the module digest on the run. Its main operational constraint, keeping old endpoints up until in-flight invocations drain, would fight the Catalog's pinned commits.
- The server is BSL. Internal use is fine. Q3 explains why the license is a live concern for a product teams self-host.
- The Go SDK is v0.x and has no independent track record. That adds a second young dependency next to Dagger v1 beta, which has already broken the build once (MVP-work, "Known weak spots").

**DBOS (rank second in both).**
- This is the closest fit on shape: in-process, Postgres, MIT, SQLite accepted. If you wanted someone else's checkpointing, this is the pick.
- It still loses for three reasons.
  - Its recovery rule, resume only workflows whose application version hash matches, models the kernel as code. Loom's kernel is a loop over data.
  - Its SQLite mode is dev-grade, and the MVP is SQLite.
  - Its checkpoints are a second journal, in a DBOS-internal schema with no stability guarantee.
- In the MVP it adds a dependency to avoid about two hundred lines. In milestone 3 it is more plausible, because Postgres is already there. That is a reason to keep it ranked second and not a reason to adopt it.

**go-workflows (rank third for the MVP, fifth for v1).**
- It has the same replay-determinism cost as Temporal, in a smaller library of unclear maturity (v1.2.0 versus v0.15.0, per the report).
- It embeds, supports SQLite and Postgres, and is MIT. If you must borrow a replay engine in-process, it is the one. But Loom has no replay problem to borrow it for.

**River (rank last in both).**
- It is a queue, not a workflow engine. Transactional enqueue is nice, but Loom already has a status column.
- SQLite support is "preliminary", and the churn is high (breaking changes across 0.48 to 0.51 in about six weeks).
- The report says as much and I agree.

**Hand-written FSM journal (rank first in both).** The conditions and the weaknesses follow below.

## Questions for the judge

1. **How often does in-flight logic change while instances wait days?**
   - The docs do not say.
   - In the MVP, prompt iteration (step 4) happens inside Dagger functions. Those are never replayed, so no option's versioning problem is touched.
   - Topology edits are the only orchestration change. MVP-work cuts versioning from the MVP ("The module directory's digest is recorded with each run, nothing more") and brings the Catalog, which pins commits, in milestones 3 to 5.
   - **Assumption:** a run should continue on the topology it started with.
   - This exposes a design gap. The topology comes from the module's `workflow()` function. Nothing says the kernel stores it in the run. If it re-reads it from the module on each tick, an edited module changes a waiting run under its feet. The MVP weak spot "Nothing checks the hand-written topology" already hints at this, because the typo only fails after the overnight wait. Store the topology JSON on the `runs` row at `loom start`. It costs one column and removes the version problem the report spends most of its length on. This beats the version-marker, pinned-deployment and hash-blue-green approaches the report compares, because there is no replay to mismatch.
   - Resuming an old run still needs the old module source loadable by digest or commit. The docs do not guarantee that.

2. **Who operates it, and is there Postgres expertise?**
   - The docs do not say.
   - Postgres is already required at milestone 3 for the platform ("loom-platform on Kubernetes, with Postgres and one Dagger engine per project", Roadmap 3), so DBOS and the hand-written journal add no new infrastructure.
   - **Assumption:** a small team, and the MVP owner is one person (7.5 days of work).
   - Under that assumption, Temporal's multi-service operating bill is not affordable.

3. **Is the kernel offered to third parties or embedded in a distributed product?**
   - The design says Loom is self-hostable so "the data stays with the team that owns it" (Problem 5, Summary). Milestone 3 ships it on Kubernetes, and loom-frontend exists so "future products can build on loom-platform" (Components).
   - So Loom is not hosted by a vendor, but it is distributed and operated by others. That is a live concern, not a hypothetical one. Any server dependency becomes every installer's problem. Restate's BSL, which forbids offering a "Public Restate Platform Service", needs a legal reading. DBOS Conductor is out of scope. An in-binary kernel has no such exposure.
   - The docs do not say whether Loom is also offered as a hosted service.

4. **Single binary and single node?**
   - The MVP says yes (Roadmap 1: "runs locally on SQLite, for one project, against a local Dagger engine"), and the design's own choice of SQLite locally and Postgres in a cluster means the store sits behind an interface (MVP-work, `Store` interface).
   - The docs do not say the kernel itself is multi-replica.
   - **Assumption:** one kernel process is enough through milestone 5. That is defensible because restarts are non-events by design: waits hold nothing, so a pod restart is a short gap.
   - HA is not on the roadmap, and I would not add it speculatively.

5. **Durable multi-day waits with deadlines as a core primitive?**
   - Waits yes. Deadlines no.
   - Waits are core ("A wait ... holds no Dagger session, so it can last for days", Components, Kernel; Roadmap 1 "waits overnight").
   - No doc gives a gate a timeout, reminder or escalation on time. Budgets cap loops and model calls only.
   - This is a feature the engines would have given for free (Temporal and DBOS timers). Loom does not need it today, so it earns them no credit. If milestone 3 profiles add "remind me after a day", that is one `due_at` column on the gate state.

6. **Ecosystem maturity versus operational simplicity?**
   - The docs do not weigh these.
   - Principle 7 and the roadmap's size imply simplicity.
   - The report's evidence is mostly vendor-authored and there is no independent Go track record for Restate or DBOS. That uncertainty only hurts the options that depend on those engines. The hand-written option's risk is testable in the project's own test suite.

7. **Is a replay-determinism model acceptable for workflow authors?**
   - The docs answer this directly: authors never write orchestration code. They return a topology ("States, transitions and budgets, declared as data", Core concepts, Workflow), and principle 3 requires that no step depends on an earlier conversation. The question does not arise, and a replay engine adds a constraint for no gain.
   - The cost is a deliberate limit, "Every path is known before a run starts; only the number of child runs varies" (Core concepts). If that limit breaks, the answer changes (see the conditions).

8. **Is a self-built console, alerting and RBAC acceptable?**
   - Yes, by design.
   - loom-frontend renders runs, state, journal and playback. loom-platform owns members and roles. Insight exports OTLP (Components).
   - Temporal's UI and Conductor would be a second console beside these. Neither is a loss.

9. **How much dependency churn can the project absorb?**
   - Very little. Principle 7 requires a written reason for each new dependency.
   - Dagger v1 is already a beta whose engine image stopped starting on 2026-11-17 (MVP-work, "Known weak spots"). Adding Restate's pre-1.0 Go SDK, DBOS Go or River's breaking releases on top multiplies a risk the project is already carrying.

10. **Does the design imply a substrate that makes an option's activity model natural?**
    - Yes, and it points the wrong way for the engines. A step is a subprocess returning an envelope, which looks like an activity, and that fit is real.
    - But the workflow side of every engine has nothing to run, because the workflow is data. The engine would host a generic interpreter loop.
    - The same fit that makes adopting an engine seem natural is what makes it cheap to adopt later (see the section on switching cost).

## Weaknesses in the design that this comparison exposed

1. **The topology is not stored on the run.** See Q1. It is the cheapest and highest-value fix in the docs. It also makes the planned `loom check` (MVP-work, "Nothing checks the hand-written topology") run once at `loom start`, which is the right point.
2. **The stated test does not exercise the path where hand-rolled engines actually fail.** The "done when" is a restart during a wait, which is the easy case. The hard case is a crash during a step, between the step returning and the journal commit, and during the subprocess. The crash rule (ADR 3, rerun from recorded inputs) is recommended but has no test requirement in the test strategy. The fake `Runner` makes a crash-injection suite cheap: kill at each boundary and assert one unbroken journal. Add it to the end-to-end level. The report says a hand-rolled kernel's test burden is "killing the process at every step boundary", and the plan does not budget it.
3. **Orphaned steps.** When the kernel dies mid-step, the `dagger api call` subprocess may outlive it and keep spending on model calls. The restart test stops both processes, so it hides this. At milestone 3 the kernel restarts while the engine keeps running. Add one assertion that killing the kernel ends the subprocess (process group), and say what happens to the engine's work.
4. **The "one Dagger call per step" idea does not survive milestone 2 as written.** The spike "Stepped turn" has the kernel drive `llm.step()` and journal every response and workspace digest after each tool call. That is many calls per turn, not one per step. At a few seconds of subprocess startup each (MVP-work, ADR 1), that is slow, and it moves the Go SDK alternative from "nothing requires it" to a real candidate. It also makes the kernel's inner loop, rebuilding a conversation from journaled messages after a crash, the part with the most durable logic in the design. The framework report marks this as untested ("Keeping a conversation across a long wait is untested"). This is the one place an engine's per-call checkpointing could earn its keep, and the answer is still a loop over journaled messages, not determinism. Decide at that spike, with evidence.
5. **Envelope size.** Each envelope carries the model history ("outcome, output, artifacts, token usage and model history", Program design). The report does not cover payload size limits for any engine. For the hand-written kernel it is just rows, but you should know the largest envelope in the evaluation before deciding what is journaled inline and what goes by digest.
6. **No deadline or reminder semantics for gates** (Q5). Fine for now, but "a person never answers" has no outcome in the closed set, and the design should say so deliberately.

## Verdict for the MVP

1. **Hand-written state machine on SQLite, as MVP-work specifies it.** Keep `Next()` pure, `Runner` and `Store` interfaces, the envelope free of Dagger fields, and the topology on the run row. Add the crash-injection tests. About 2.5 days of the 7.5 are kernel work (scaffold plus step 5), and the plan already budgets it.
2. DBOS Go. Plausible but not worth it: it adds a dependency and a second journal, for work the plan already covers.
3. go-workflows.
4. River.
5. Restate.
6. Temporal.

The ordering of 2 to 6 matters little. The gap between 1 and 2 is the verdict. The MVP's risk is in the report-quality criterion, which no kernel choice touches (MVP-work, "What the MVP has to prove"). Time spent evaluating engines is time taken from the high-risk criterion, and the report's own conclusion that "a small hands-on spike" is more informative than more desk research confirms the point: do not run that spike for an engine. The scaffold and the crash-injection tests are the spike.

## Verdict for v1 (milestones 2 to 5)

1. **Hand-written, with a Postgres `Store` behind the same interface.** Add leases and `SKIP LOCKED` only when a second kernel replica exists. Journal in OTLP shape (already planned).
2. DBOS Go, only if multi-replica leases and recovery become a measurable maintenance load and Postgres is already the platform's store. By then its Go docs and versioning story may have changed, so re-check.
3. Temporal, as the escape hatch if the conditions below fire.
4. Restate.
5. go-workflows.
6. River.

## Conditions that would change the verdict

- **The topology stops being data.** If the software factory in milestone 2 needs control flow that cannot be a state, a guard or a jump, such as loops over data-dependent results or conditionals on content, the "known before a run starts" limit has failed. At that point orchestration is code, and Temporal (or Restate) becomes the right tool. Watch for it: v0's glossary reached about 70 terms by growing a control vocabulary, and the framework report warns "Don't build the generic layer from one example". If milestone 2 adds a fifth kind of step, or a guard language, stop and reread this verdict.
- **The stepped turn (milestone 2) proves hard to resume.** If rebuilding a conversation from journaled messages (`withResponse`, `withToolResult`) does not behave like the original after a crash, the kernel's inner loop has durable-execution problems of its own. Then evaluate DBOS or Temporal for that loop only, not for the run FSM.
- **Gates acquire deadlines, reminders and escalations in several flavours.** Timers and signals are the strongest part of Temporal and DBOS. Build the first `due_at` yourself. If a second and third appear, reconsider.
- **A real multi-replica HA requirement for the kernel**, from a customer or from an operations failure. This is not on the roadmap.
- **Crash-injection tests find repeated double-execution bugs** that cost real money, and fixing them costs more than a week. That is the report's hand-written risk made real, and an engine's checkpoint model would then pay for itself.
- **The kernel ships to customers who already run Temporal** and would prefer to point at it. This is a market fact and cannot be judged from the docs.

## Keeping a later switch cheap

The report claims switching costs are "roughly constant" because orchestration code has to be rewritten. That is true only for the engines' own users. In Loom the orchestration is data, so switching means replacing one loop with an engine hosting that same loop, with `Next()`, the `Runner`, the envelope and the topology unchanged. Three habits preserve that:

- Keep `Next(topology, state, outcome)` free of I/O.
- Put all effects behind `Runner` and `Store`.
- Do not let engine concepts, such as a DBOS version hash or a Temporal workflow ID, leak into the journal schema.

The journal stays Loom's regardless of engine, because the Lab, playback and feedback tracing depend on it.

## What this critique does not settle

- I could not verify any of the report's vendor claims, and I did not try. The verdict does not depend on them.
- I relied on the framework report's "Risks and open decisions" and "One rule decides where durability starts" for the Durability idea. I did not read the v0 ADRs (0003, 0005, 0012, 0014) that MVP-work cites.
- Whether Loom is sold as a hosted service (Q3), whether the kernel has replicas (Q4), and who operates it (Q2) are not in the docs. My answers rest on the stated assumptions.

Files read:
- `docs/research/eval-questions/durable-kernel-options/report.md`
- `docs/design.md`
- `docs/mvp.md`
- `docs/research/loom-v1/report.html`
