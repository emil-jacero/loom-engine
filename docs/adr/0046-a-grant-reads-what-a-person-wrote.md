# A grant reads what a person wrote

Status: decided by the agent, 2026-12-24, in the Towpath thread `repo-work`, which builds it.

**Context.** A step may reach only what the grants of its workflow name (ADR 0033). A workflow that fixes a bug works on any repo of a person, and each repo has package servers of its own. With fixed grants, a person would write a workflow folder for each repo, or give one workflow all of their repos. The decision binds `workflow.json`, `loom check`, `loom start` and the loop that launches a step.

## Decided

1. **An entry of `on` or `hosts` may read a value of a memory,** as `{memory:repo/repo}`. The kernel puts the value in before the launch. The gateway and the journal see a grant like any other.
2. **Only a person writes that value.** The memory has no `write`, and a person made the revision that a run binds. Else the word of a model could become what the next step may reach.
3. **A value in `on` names one thing.** A `*` or a `#` in it is refused, because it would widen the grant or name a part.
4. **The file of connections still holds.** The value can only narrow what the person allowed there.
5. **`loom start` checks it all,** and the kernel checks the form again at each launch.
6. **A run that goes on from an earlier one works the values out anew,** from the memory that it is bound to, by the same rule. When it waits before a step that changes something outside, the person reads the value.
7. **The digest of a visit counts a grant with its value** (ADR 0041). The name of its form stays, because no visit from before had such a grant.

## Considered

- **A grant `*`, held back by the connection only.** Rejected: every run could then read every repo of the person.
- **Parameters of a run, as a new part of the workflow format.** Rejected for now: a memory already has a name, a revision, a digest and the person who made it.
- **The step asks the gateway for more.** Rejected: a model could ask too.

## Consequences

- Good: one workflow serves every repo, and a run can reach one of them.
- Good: the bundle and the grants of a run rest on the same revision.
- Bad: a person who wants to use what a run wrote has to read it and add it with `loom artifact add`.
- Bad: who reads only `workflow.json` sees which text decides, and not what it says.
- Confirmation: `internal/kernel/grants_memory_test.go` and `cmd/loom/grant_memory_test.go`.
