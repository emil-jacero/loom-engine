# The day is an input of the run

Status: that the day is an input was decided with the plan of the Towpath thread `playback`, approved by the owner on 2026-12-24. Which day it is was decided by the agent, 2026-12-24, in that thread, which builds it.

**Context.** The steps of deep research tell their model which day it is, and each read it from the clock of its container. So one run could name two days, and a run that goes on from a step of last week would tell the model another day than the first run did. Nobody would see that this changed too.

## Decided

1. **Each run has the input `today`,** such as `2027-01-31`. It is the day on which the run started, by the clock and the time zone of this computer.
2. **A step takes it as it takes the question.** A step that does not take it does not get it.
3. **An inner run gets the day of its outer run,** also when only a step inside takes it. A workflow step cannot bind another one.
4. **A run from before has no such input.** Its steps read the clock, as they did.

## Considered

- **The day of each launch, written into the bundle.** Rejected: two steps of a run could still name two days, and it would be in the bundle of steps that do not ask for it.
- **The time as well.** Rejected: no step needs it, and each run would have another one.

## Consequences

- Good: a run that goes on keeps the day, or a person changes it and the run says so.
- Bad: a run that waited at a gate for a week still names the day on which it started.
- Confirmation: `internal/kernel/visit_digest_test.go` and `modules/role/tests/test_role.py`.

## Review when

A workflow needs the day of a step, such as one that waits for weeks.
