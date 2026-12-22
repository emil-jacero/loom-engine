# A run waits for its stop as stopping

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `run-actions`. The change `run-actions` builds it.

**Context.** A person can abandon an open run from the viewer or with `loom abandon`. A ready or waiting run holds no process, so it ends at once. A running run has a launch open in `loom serve`, which only serve can cut. So the abandon of a running run is a request that waits until serve acts on it. The row of a run is the one place that says where the run is. The kernel never works out a run's state by replaying the journal (principle 3). This decision binds the store, the loop of `loom serve`, `loom status`, the viewer and its API. The drivers, in order, are: one place that says where a run is, and a stop that serve sees within its poll interval.

## Decided

1. **The abandon of a running run sets its status to `stopping`,** with a journal entry of the request in the same transaction.
2. **`loom serve` watches the row of the run it launches,** cancels the launch when the row says `stopping`, and then ends the run as `abandoned`. The watch stops at its first read of the row that fails, and the launch goes on. A serve that starts ends each `stopping` run as `abandoned` with no launch.

## Considered

- **A journal entry only, with the run left `running`.** Rejected: the kernel and the viewer would replay the journal to know that a stop waits, and `loom status` would show `running`.

## Consequences

- Good: the row of the run says that a stop waits. `loom status` and the run list of the API read `stopping` from the row, as they read any status. The watch of serve reads the status of one row.
- Bad: a sixth status value, which every status check of the kernel, the docs and the API must learn. The viewer has code of its own for it. The fold keeps the calls of a stopping run open and marks its open step as running. The page gives a stopping run its own row text, note and style.
- Bad: after a failed read of the watch, serve sees a stop only when it writes the result of the launch. So a stopping run can go on until its launch ends, up to the launch timeout of `loom serve`. Then serve stops with the error of the read, joined with the error of that write when the write fails too. A person must start serve again.
- Confirmation: tests of the store make a running run `stopping` on its abandon, and write one `loom.stop_request.start` entry with who asked and the reason. Tests of the store and of the loop end a stopping run as abandoned, and refuse a step end or a retry that would move it elsewhere. Tests of the loop return the error of a failed read after the write of the launch's result, and with the error of that write when it fails.

## Review when

Loom runs more than one `loom serve` on one store, or a launch runs outside `loom serve`.
