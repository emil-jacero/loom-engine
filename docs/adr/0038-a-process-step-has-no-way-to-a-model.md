# A process step has no way to a model

Status: decided by the agent, 2026-12-23, in the Towpath thread `step-kinds`, which builds it.

**Context.** Much of a workflow is plain work, such as putting results in order. A person who reads `process` in a workflow should be able to trust that this step spends nothing on a model and that no model decides in it.

## Decided

The launch of a process step gets no key of a provider, no address of the model proxy, no login of the person and never `--allow-llm`. The address of the model API leads nowhere. A module that asks for a model fails, and the journal says why. For the rest, the step is an agent step: the same function `run`, the same bundle and envelope, and the same `takes`, `gives`, grants and limits.

## Considered

- **Read the code of the module and refuse one that uses a model.** Rejected: a module can reach a model in ways that no check of its text finds.
- **Leave only the key out.** Rejected: it was tried, and Dagger then looked for a login in the files of the person.

## Consequences

- Good: an existing module becomes a process step by one word in `workflow.json`.
- Bad: a process step with a secret of its own for a model provider could still call it. The manifest shows such a secret.
- Confirmation: `internal/kernel/process_test.go`.

## Review when

The steps run on an engine with no network, which closes the last way out.
