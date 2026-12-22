# A run waits for its stop as stopping

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `run-actions`. The change `run-actions` builds it.

**Context.** A person can abandon an open run from the viewer or with `loom abandon`. A ready or waiting run holds no process, so it ends at once. A running run has a launch open in `loom serve`, which only serve can cut. So the abandon of a running run is a request that waits until serve acts on it. The row of a run is the one place that says where the run is, and the kernel never works out a run's state by replaying the journal (principle 3). This decision binds the store, the loop of `loom serve`, `loom status`, the viewer and its API. The drivers, in order, are: one place that says where a run is, and a stop that serve sees within its poll interval.

## Decided

1. **The abandon of a running run sets its status to `stopping`,** with a journal entry of the request in the same transaction.
2. **`loom serve` watches the row of the run it launches,** cancels the launch when the row says `stopping`, and then ends the run as `abandoned`. A serve that starts ends each `stopping` run as `abandoned` with no launch.

## Considered

- **A journal entry only, with the run left `running`.** Rejected: the kernel and the viewer would replay the journal to know that a stop waits, and `loom status` would show `running`.

## Consequences

- Good: `loom status`, the run list and the viewer show a pending stop with no new logic, and serve reads one column.
- Bad: a sixth status value, which every status check of the kernel, the docs and the API must learn.
- Confirmation: tests of the store and of the loop end a stopping run as abandoned, and refuse a step end or a retry that would move it elsewhere.

## Review when

Loom runs more than one `loom serve` on one store, or a launch runs outside `loom serve`.
