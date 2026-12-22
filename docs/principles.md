# Design principles

Status: approved by the owner, 2026-11-21. MVP step 2 in `docs/mvp.md`. Every later diff is checked against these rules.

1. **Code decides when, models decide what.** Every path a run can take is declared in its topology before the run starts. A model chooses a path only by answering a gate with one of its closed answers, as a person does. A topology that a model wrote is run like any other. The kernel never calls a model.
   *Violation:* kernel code that calls a model, or that reads free model text to choose a transition.

2. **Every step ends in a closed outcome.** Loom's set is `done`, `ask`, `escalate`, `limit` and `invalid`. The MVP produces `done`, `limit` and `invalid`. A launch that returns no valid envelope (a crash, a timeout or bad JSON) is not an outcome. The step is launched once more, and a second failed launch ends it as `invalid`. When a person abandons a run, its open step ends with the run. It takes no outcome and is not launched again. A write that the kernel skips because a person ended the run is no dropped error.
   *Violation:* an outcome outside the set, an error that is logged and dropped, or a relaunch that no start record counts.

3. **Every end is final.** A run that is `delivered` or `abandoned` never runs again. To try again, a person starts a new run. The run's row holds where the run is, and the journal holds what happened.
   *Violation:* a `resume` or `retry` command, or code that works out a run's state by replaying the journal.

4. **Record, then act.** Only the kernel writes the journal. Its loop writes the records of the steps. Its model proxy, which is part of the kernel and runs in `loom serve`, writes the records of each model call (ADR 0021). The loop writes a start record before it launches a step, and it writes the end record and the run's new state in one transaction. The proxy writes the start record of a model call before the call goes out.
   *Violation:* a change of state with no journal record in the same transaction, a writer outside the kernel, or a launch or a model call with no start record.

5. **The journal holds what the model saw.** Each model call is recorded whole: the system prompt, the tool definitions, every message and tool result, and the token usage. Nothing is redacted or shortened. Keys are never part of a call's content, so they never reach the journal.
   *Violation:* a model call that cannot be rebuilt from the journal alone.

6. **A step starts from the record.** Each step is a new process and a new model conversation. What it knows of earlier steps is what the kernel stored and passes in: their outputs and artifacts.
   *Violation:* a step that continues an earlier conversation, or that reads what an earlier step left in memory or in a container.

7. **The kernel knows no workflow.** The kernel reads only the topology JSON.
   *Violation:* kernel code that names a step or a workflow, such as `scope` or `deep-research`.

8. **Model output is checked before it counts.** Structured output gets a JSON Schema, and a stricter check in code runs after it. The schema is never stricter than the check. Long prose, such as the report, is an artifact, and code checks its shape. A failed check goes back to the model once. A second failure ends the step as `invalid`.
   *Violation:* code that reads fields out of free model text, or a repair loop with no limit.

9. **Artifacts never change.** The report and each raw source are stored once, under their SHA-256 digest, and the step's end record points to them. A pointer keeps no content in Loom, only the place and a content id that is made from the content, so it cannot change either. A conversation stays inline in the journal.
   *Violation:* code that overwrites or deletes a file in the artifact directory, or an artifact whose name is not its digest.

10. **Boring tools.** The Go standard library, SQLite and subprocesses. A new dependency needs a reason, written in an ADR. When several libraries do the job, Loom takes the established one: it has stable versions and an active security team.
    *Violation:* a new line in `go.mod` or `pyproject.toml` that no ADR explains.

## Journal event names

A new journal event is named `loom.<glossary term, in snake_case>.<start or end>`, so that no name can be read as another term (owner, 2026-12-21: the journal is a public contract, and a fixed form saves the question in each later change).
