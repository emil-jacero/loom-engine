# A step is launched at most twice

Status: decided by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`.

**Context.** A step can be running when the kernel stops, and a launch can fail before it returns. Running a step again is hard to get right when the step leaves state behind, such as a worktree or half a journal, because the rules for picking that state up are hard to predict. Loom's steps leave nothing behind. A step has no worktree, and its output counts only when the kernel commits the end record.

## Decided

1. **A launch that returns no valid envelope is a failed launch.** That covers a crash, a timeout and bad JSON. It is not an outcome.
2. **A step gets at most two launches.** The kernel counts the start records since the run entered the step. After one failed launch it launches the step again from the same recorded inputs. After a second it ends the step as `invalid`.
3. **An envelope that says `limit` or `invalid` is final.** It is the step's own answer, so the step is not launched again.
4. **A restart is not a special case.** A kernel that starts and finds a run `running` treats the open launch as failed and applies rule 2. There is no resume mode.
5. **Only an unfinished step is launched again.** A step with an end record is never relaunched, and a run that has ended stays ended (principle 3).

## Considered

- **End the run when a launch fails.** It meets the MVP's "done when", which only needs a restart during a wait. Rejected: a `research` step costs dollars and minutes, and one network error would throw away the run and the person's answer at the gate.
- **Launch again without a limit.** Rejected: a step that always crashes would spend without end.

## Consequences

- **A failed launch leaves no conversation and no token count.** Its cost is spent and not recorded. When the kernel sees the failure, it records the error text.
- **A step can run twice, so the model provider can be paid twice.** `search` and `fetch` only read, so nothing outside Loom changes twice.
- **A crash between storing an artifact and the commit leaves a file that no record points to.** It is harmless, because its name is its digest.
- **The crash-injection tests check this rule** at each boundary inside a step (`docs/mvp.md`, test strategy).

## Review when

Steps get a workspace and stepped turns (milestone 3 in `docs/mvp.md`). Dagger runs each step in a container, so a failed launch still leaves nothing behind. If the kernel then records the conversation and a workspace digest after each turn, a second launch could continue from the last recorded turn instead of starting again. Not checked: whether the engine keeps a workspace that long, or the kernel has to export it.
