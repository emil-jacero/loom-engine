# A stop of the kernel is no failed launch

Status: decided by the agent, 2026-12-23, in the Towpath thread `step-kinds`, which builds it.

**Context.** A launch that returns no valid envelope is done once more, and a second failed launch ends the step as `invalid` (`docs/principles.md`, rule 2). Until now a launch that a stop of `loom serve` cut counted as a failed one. With one launch at a time, two stops could end one run. Now a stop cuts up to four launches, and one lost item ends a whole list. The helpers that checked this work lost a list with two presses of Ctrl-C.

## Decided

A launch that a stop of the kernel cut does not count against the two. The row of a run holds the number of cut launches beside the number of launches. The next kernel does the launch again, and the journal holds each one with its reason. Rule 2 stands as it is: it is about a launch that fails, and here the kernel stopped and the step did not fail.

## Considered

- **Keep counting it, and name the reason better.** Rejected: a person who stops the program twice would still lose the work of all items.
- **A higher number of launches.** Rejected: a step that really fails would then cost more, and a third or fourth stop would still end the run.

## Consequences

- Good: stopping `loom serve` is safe at any time and as often as needed.
- Bad: each stop during a launch costs that launch again, with its model calls.
- Bad: a step that brings the kernel down each time is launched again at each start. Nothing starts the kernel again by itself today. Something that does would need a limit.
- Confirmation: `internal/kernel/inner_change_test.go`.

## Review when

`loom serve` runs under a program that starts it again by itself.
