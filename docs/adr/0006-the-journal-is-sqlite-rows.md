# The journal is SQLite rows

Status: decided by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`.

**Context.** A run's state is in SQLite, and principle 4 needs the end record and the run's new state in one transaction. A journal file next to the database cannot give that.

## Decided

1. **The journal is the `journal` table.** One row is one record.
2. **A record maps onto an OTLP log record.** It has a sequence number that gives a total order, a run, a time, an event name, small fields as attributes, and a JSON body for payloads.
3. **An event name starts with `loom.`,** such as `loom.step.start`. The list is in `docs/program-design.md`.
4. **What a record holds:**
   - the kernel is the only writer
   - the conversation is in the journal, inline
   - nothing is redacted
   - a record holds complete messages, not streaming deltas
5. **Trace and span ids are not stored.** An exporter can compute them from the run id and the sequence number.
6. **The SQLite driver is `modernc.org/sqlite`.** It is pure Go, so the kernel builds without a C compiler. Go's standard library has no SQLite driver, and this ADR is the reason that principle 10 asks for. The other choice, `mattn/go-sqlite3`, needs cgo.

## Considered

- **A JSON Lines file of OTLP log records, next to the database.** Rejected: two stores with no shared transaction, and a library (`pdata/plog`) that principle 10 would have to justify.
- **Typed tables, one per kind of event.** Rejected: each kind needs its table before it has a writer, and a new event needs a change of schema.

## Consequences

- **An OTLP export stays possible** as a query over the table, because a record maps onto an OTLP log record.
- **A record can be large.** The end record of `research` holds the whole conversation. Step 4 measures the largest one.
