# Test strategy

Status: approved by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`. What is tested at which level, when it runs, and what the MVP leaves out.

| Level | What it covers | When it runs | What it needs |
|---|---|---|---|
| Unit | Kernel logic with no side effects: reading the topology, `Next()` on every edge, the revise loop, `max_visits` turning into `limit`, checking an envelope, the launch count of principle 2, and the digest store. One test runs a toy topology that no kernel code names. In Python: the check of each step's output, and `invalid` after a second failed check. | Every change, in seconds | Nothing outside the process. A fake runner returns canned envelopes. |
| Integration | Each boundary once: the kernel calling a real `dagger api call` on the stub workflow (canned output, no model); the kernel on a real SQLite file; a non-zero exit, bad JSON and a timeout each counted as a failed launch, and two of them ending the step as `invalid`. | Every commit, about a minute | A local Dagger engine |
| End to end | Only the restart criterion: start a run, wait at the gate, stop the kernel and the engine, start both again, answer, deliver. It uses the stub workflow, so it is fast, free and repeatable. It also asserts that killing the kernel ends its `dagger api call` subprocess. | Before a step of the plan is called done, and at the end | A local Dagger engine and a script |
| Crash injection | Kill the kernel at each boundary inside a step: before the launch, during the subprocess, after it returns, and before and after the commit. After a restart, each case ends with one unbroken journal, at most two start records for the step, and no end record without its change of state. | Every commit, in seconds | The fake runner |
| Not a test | Report quality. Model output varies, so it is judged in the scored round (step 4), not asserted. | Step 4 | The question set |

## Rules

- **Unit tests for decisions, integration tests for boundaries, end-to-end tests for the "done when" criteria.**
- **No canned model text in prompt tests.** A test that passes on a fake model answer says nothing about the prompt.
- **Every principle that a test can check has a test.** That is every principle in `docs/principles.md` except 1 and 10, which are checked in review. `docs/program-design.md` lists the tests, one line each.
- **A test never calls a model or the web.** The stub workflow and the fake runner stand in for both.

## Left out of the MVP

- **Prompt regression tests.** They come with the Lab, after v1.
- **Tests that call real models in CI.** They cost money and their results are unstable.
- **Load tests.**
- **A check of the hand-written topology at `loom start`.** Deferred by the owner on 2026-11-17 (`docs/mvp.md`, known weak spots). Milestone 3 closed it: every workflow is a `loom.workflow/v1` manifest, and `loom start` and `loom check` refuse a transition to an unknown step.
