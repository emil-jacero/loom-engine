# News is told by entries of the journal that belong to no run

Status: decided by the agent, 2026-12-23, in the Towpath thread `way-in`, which builds it.

**Context.** A program outside of Loom has to hear that a run moved, a gate opened, a revision was written or feedback was given. A program that was away must miss nothing and get nothing twice. The journal already has a number for each entry, which grows over all runs. The drivers, in order, are: nothing is missed and nothing comes twice, the journal of a run stays as it was, and there is no second store.

## Decided

1. **Each piece of news is an entry of the journal of its own,** `loom.news.run`, `.gate`, `.revision` or `.feedback`. It is written in the transaction of the change that it tells of. So there is no news of a change that did not happen, and no change without its news.
2. **The number of the entry is the number of the event.** A program goes on after the last number that it saw.
3. **Such an entry belongs to no run.** Its `run_id` is empty. So the journal of a run holds what it held before, and feedback on a delivered run adds nothing to it (ADR 0008).

## Considered

- **Make the events from the entries that exist.** Rejected: the end of one step writes one entry and makes several events, so a listener that is cut off between two of them would miss one or get one twice. That entry also does not say where the run moved to.
- **A table of its own for news.** Rejected: a second row of numbers beside that of the journal, and the seam between the threads names the number of the journal entry.

## Consequences

- Good: a listener that is cut off after any event goes on with the next one.
- Bad: a store from before has no news of its past. A program reads the lists first, and then listens.
- Bad: the journal grows by about one entry for each change. Nothing removes old news.
- Neutral: the numbers of the entries of one run have gaps, as they always had when two runs went on at once.
- Confirmation: `internal/view/api_news_test.go`, which cuts a listener off after every event of a run.

## Review when

The news of a store gets so long that it slows Loom down, or a program needs news of a kind that is no change in the store.
