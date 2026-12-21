# Raw model call bodies live in a compressed table of loom.db

Status: decided by the owner, 2026-12-21, in the Idea phase of the change `journal-replay`. The change `journal-replay` builds it.

**Context.** The owner wants the raw request and reply of every model call kept, for a true replay later. Headers are never kept: they carry the key. Each request repeats the whole conversation, so a step of 40 calls writes several megabytes of request text. The journal is SQLite rows (ADR 0006), and principle 4 writes a record and the state it names in one transaction. This decision binds the schema of the store and the snapshot export. The drivers, in order, are: a body and its entry are never apart, the journal stays light to read, and no new dependency.

## Decided

1. **The bodies are rows of their own table in `loom.db`,** keyed by their SHA-256 digest and compressed with gzip from Go's standard library. A body seen twice is kept once.
2. **A call entry names its bodies by digest and size,** and is written in the same transaction as them.
3. **A snapshot export holds the entries with their digests, not the bodies.**

## Considered

- **The bodies inline in the journal row.** Rejected: the journal grows by megabytes per step, and every read of it reads the bodies.
- **Compressed files beside `loom.db`.** Rejected: a file and its entry cannot be written in one transaction, so a crash can leave one without the other.

## Consequences

- Good: one file holds a run, and a body never exists without its entry.
- Bad: `loom.db` grows with every run, and nothing deletes old bodies yet.
- Bad: requests that grow by one message each are each stored whole; a split by message would store less, at the cost of an exact copy.
- Confirmation: the proxy tests read each body back by its digest, and a snapshot test checks that an export holds digests and no bodies.

## Review when

`loom.db` grows past what one person keeps on disk, a replay needs the bodies inside a snapshot, or Loom needs to delete old runs.
