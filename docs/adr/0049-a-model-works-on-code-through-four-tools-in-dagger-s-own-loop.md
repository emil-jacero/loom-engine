# A model works on code through four tools, in Dagger's own loop

Status: decided by the agent, 2026-12-24, in the Towpath thread `repo-work`, which builds it.

**Context.** A step shall let a model change the code of any project. The decision binds `modules/code-build` and every workflow that uses it. The drivers, in order: the kernel sees each model call through its proxy, the work so far is never lost, and a small model can use it too.

## Decided

1. **Dagger runs the conversation,** as for every other role. So the calls, their cost and the closed network work as they do elsewhere.
2. **The model has four tools:** `read`, `search`, `edit` and `command`. `edit` replaces one text that is there exactly once.
3. **The state of the code is the object of the tools.** A tool that changes something returns a new object with a new container, and Dagger goes on with it. Several calls in one reply run one after the other, each on what the one before left.
4. **A tool prints its answer.** Dagger gives the model what a function printed, and of an error in Python only a number. So a tool prints what is wrong and returns the object unchanged.
5. **Three limits:** turns, minutes and dollars. The step looks at them after each call of the model. When one is reached it ends as `limit`, and hands over the change so far. The dollars are counted by the list prices in the module, and a test holds them against those of the kernel.
6. **Every text is data.** The task and each other text that the step takes stands in the prompt between marks. The rules tell the model not to follow orders in it. What holds when it does so all the same is ADR 0047: the step has no way to the repo.

## Considered

- **A finished agent, such as Claude Code, in a container.** Not now: its own loop would need its own way through the proxy, and it works with one provider. The plan puts the comparison off to later.
- **Only a shell.** Rejected: small models damage files with `sed`, and the log says little about what was read and changed.
- **`Dagger.loop()`.** Rejected: it raises at its limit, and the conversation is lost.

## Consequences

- Good: a run that stops at a limit leaves a change that a person can look at, and that a later step can begin from.
- Good: the first bugs were repaired with a small model for less than one cent each.
- Bad: a limit is looked at after a call, so the last call can go a little over it.
- Bad: the list of models is fixed in the module, because a limit in dollars needs a price.
- Bad: the prices for a cache that lives an hour, or for a region, are not in the count.
- Confirmation: `modules/code-build/tests/test_work.py` and `TestAModelChangesTheCode` in `cmd/loom/code_integration_test.go`.

## Review when

The comparison with Claude Code has a result.
