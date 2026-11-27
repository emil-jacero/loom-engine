# Feedback is one append-only store of records

Status: decided by the owner, 2026-11-26 and 2026-11-27. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-feedback-store`.

**Context.** Milestone 2 has to show that what a person says about a result changes the next run. People say things in several places: at a gate, on a delivered report, and later in the answers of a software factory exploration. The workflows that learn from this, such as a recall builder, an ADR writer and a CVE calibrator, need to read all of it in one way. Three principles limit where it can live. An artifact never changes (principle 9). A delivered run never runs again (principle 3). A gate answer goes into the store in the same transaction as the run's new state (principle 4). The research is in `docs/research/feedback-loops/report.md`. The wider design is in `docs/research/loom-v1/feedback-architecture.md`.

## Decided

1. **There is one store for everything a person says about a result.** One thing said about one target is a feedback record. A comment, a rating, a correction and an answer at a gate are the same kind of record.
2. **A record points at a part of an artifact, or at a gate in a run.** The first form is `{artifact: sha256:ab…, selector: {quote: "…"}}`. The second is `{run: r-01, step: plan}`. A selector is the whole artifact, a quote, or an item and a field. An artifact never changes, so a selector keeps its place.
3. **The records are rows of one append-only table in the kernel's SQLite store.** Only the kernel writes it. A row is never changed. A person who changes their mind writes a new record.
4. **A gate answer and its records are saved in one transaction.** Both are on record, or neither is.
5. **Feedback on a delivered run leaves the run delivered.** The record points at the run's artifact. The run's journal gets no new record.
6. **A workflow never reads the table. It reads a snapshot.** When a run that learns from feedback starts, the kernel writes the records that it selects as one artifact. The run names that digest as its input.
7. **Feedback enters in one JSON format, through several entrances.** A gate takes it with `loom answer --feedback <file>`. A delivered run takes it with `loom feedback import <file>` and with the commands for one record. A review page sends it to the kernel. Every entrance uses the same format and the same check.

## Considered

- **Two stores: feedback on artifacts, and decisions.** Rejected: a workflow that writes ADRs from decisions has to read both, and the same answer can end up in both.
- **Feedback on artifacts now, and decisions later.** Rejected: the answers of an exploration have no place until then, and adding them later risks a change to the record shape.
- **Each record is an artifact, with a table that only indexes them.** Rejected: every rating becomes a small file, two writes have to stay consistent, and a set of records still needs a snapshot.
- **Records are journal events of the run that they are about.** Rejected: feedback on a delivered run adds to the history of a run that has ended (principle 3). Feedback outside a run has no run to belong to. A query across runs scans the whole journal.
- **Artifact parts only, with gate answers left in the journal.** Rejected: a workflow that learns from answers then has to read the journal as well.
- **Free records that hold only a scope,** about no artifact and no gate. Not taken now: such a record is a project document by another name, and a slot already holds a document. It can be added later, because it only allows an empty target.
- **One command for each comment, and no file format.** Rejected: each comment is its own transaction, so a crash leaves half a review on record.
- **A `loom review` command that opens one review tool.** Rejected: the kernel then depends on one product (principle 10), and every later review page needs a command of its own.

## Consequences

- **The same data has two forms:** the live table, and frozen snapshots. A snapshot is the record of what one run read.
- **The JSON format is a public contract.** Every review page and every script produces it, so a change to it breaks each of them.
- **A person cannot state a rule that is about no artifact and no question.** A project document in a slot covers that case.
- **The design does not depend on Hearsay.** The owner has not decided to use it.
- **The first change builds the table, the check and the commands.** The snapshot comes with the first workflow that learns from feedback (`add-recall`). The entrance for review pages comes with `add-gate-ui`.
- **The fields of a record, the selectors and the declarations in the topology** are in `docs/research/loom-v1/feedback-architecture.md`, and in the spec of `add-feedback-store`.

## Review when

A second writer or a second machine needs the store, a record has to be removed for a legal reason, or a workflow needs feedback that is about no artifact and no gate.
