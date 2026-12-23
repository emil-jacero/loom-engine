# A step declares what it takes and gives, and the kernel holds it to that

Status: that a step gets only what it declares was decided by the owner, 2026-12-21, as decision 7 of `docs/milestones/4-artifacts/decisions.md`. The form was decided by the agent, 2026-12-23, in the Towpath thread `step-contract`, which builds it.

**Context.** Until now every agent step got the whole input, the output of every earlier step, the last answer and every memory. Nobody could see from a workflow what a step uses. A replay, a list of artifacts by kind and new kinds of steps all need to know it. The decision binds `workflow.json`, the bundle, the envelope and every step module. The drivers, in order, are: a declaration can be trusted, a wrong name is found before a run starts, and no step module has to change.

## Decided

1. **An agent step names in `takes` what it gets, and in `gives` what it hands over.** Both lists are required. An empty list means nothing.
2. **The kernel builds the bundle from `takes`,** and a thing that is not there yet is left out.
3. **A thing that `gives` does not declare fails the launch,** and so does another media type.
4. **Each member of the output of a step is a thing of its own,** beside each file, and becomes an artifact of the run. The envelope stays as it is.
5. **A gate has neither list.** It says what it shows and which answers and fields it gives.
6. **A stored run whose steps declare nothing goes on as before.**

## Considered

- **A missing list means everything.** Rejected: a step that forgot its list would get what it did not declare, and nothing would show it. This fails the first driver.
- **A declaration as a record only,** with a warning. Rejected by the owner: the record could be wrong.
- **The whole output of a step as one thing.** Rejected: a step that needs one member would take all of them.

## Consequences

- Good: `loom check` finds a misspelled name, and the workflow says what each step uses.
- Good: the data of a step has an address and revisions, as its files have.
- Bad: a breaking change of `workflow.json`. Every workflow outside this repo must declare its steps.
- Bad: what a person writes at a gate reaches no step when no step takes the answer, and `loom check` does not warn.
- Bad: two steps that give the same name write revisions of one artifact.
- Confirmation: the scenarios of the spec `step-contract` are tests in `internal/kernel/contract_test.go`, `contract_bundle_test.go` and `contract_gives_test.go`.

## Review when

A step has to take something whose name is known only while the run goes on.
