# A workflow step starts a run like any other, and a table holds its place

Status: decided by the agent, 2026-12-23, in the Towpath thread `step-kinds`, which builds it.

**Context.** One workflow takes a part of another, and a list needs the same work for each of its items. The inner work can take days, because it can wait for a person at a gate. The drivers, in order, are: the kernel stays the only thing that moves a run, nothing is started twice after a crash, and a person finds and answers an inner gate as any other.

## Decided

1. **An inner run is a run like any other,** with its own row, journal and artifacts. Its start names the outer run, the step and the visit as its parent. The commands and the viewer work on it with no change.
2. **The outer run has a status of its own meanwhile, `inside`.** `running` stands for an open launch, which a restart repeats. `waiting` tells a person to answer something. Neither is true here.
3. **A table, `inner_runs`, has one row for every item that a visit wants.** The start of an inner run and its place in that row are one transaction. The kernel asks the table what is left to do, so a restart repairs nothing.
4. **The inner workflow is stored with the outer run at its start,** and its digest is part of the outer digest. All items of a list get the same workflow. Of a local module the run keeps the digest and no copy. The kernel compares it before each launch in an inner run, and a module that changed ends the step as `invalid` with that reason.
5. **A failed item does not stop the others.** The step ends as `invalid` when all have ended, with a list. The set of outcomes stays closed.
6. **`loom serve` launches up to four runs at the same time.** With one launch at a time, the limit of a list would change nothing.

## Considered

- **Run the inner steps as part of the outer run.** Rejected: one run would stand at several steps at once, which the row of a run, `Next` and the replay cannot say.
- **Derive the state of the list from the journal.** Rejected: the journal says what happened, and never where a run is (`docs/principles.md`, rule 3).
- **Keep a copy of each local module.** Rejected for now: a module can use folders outside its own, so a copy has to find them all. The check needs no copy, and a list with two versions of a program is what must not happen.
- **A program that calls `loom start`.** Rejected: a second thing would then move runs, and its crash could start a run twice.

## Consequences

- Good: a gate inside, an abandon and a restart needed no new rule for the inner run.
- Good: a list goes as fast as its limit and `--parallel` let it.
- Bad: two runs of one person now spend at the same time. `--parallel 1` brings the old order back.
- Bad: an edit of a module ends the lists that are at work with it. A person starts them again.
- Bad: a list has no upper bound on its items, and each item costs what its run costs.
- Bad: an inner run at a gate holds its place in the limit, so a list with gates goes on only as fast as a person answers.
- Confirmation: `internal/kernel/inner_crash_test.go` kills the kernel before and after each of its writes, and `inner_change_test.go` changes a module under a list.

## Review when

An inner workflow has to read a snapshot, a list needs a budget over all its items, or a step has to go on with the items that did not fail.
