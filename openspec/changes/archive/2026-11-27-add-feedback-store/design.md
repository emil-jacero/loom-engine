# Design

## Context

See `proposal.md` for the reason. The wider design of milestone 2 is in `docs/research/loom-v1/feedback-architecture.md`, and the core decisions about the store are in ADR 0008.

What exists today:

- A run holds its own copy of the topology (`runs.topology`), written at `loom start`.
- `loom answer` checks the answer against the gate's `answers`, writes `loom.gate.answer` to the journal and moves the run, in one transaction (`SQLite.Answer`).
- A step's end record points at its artifacts by digest. `loom status <run>` lists them by name and step.
- `ParseTopology` reads the topology and does not check jump targets or answers.
- Each conversation that a step records already names its model (`modules/research/src/research/chat.py`, principle 5).

## Goals / Non-Goals

**Goals:**

- One record format, one check and one table for every kind of feedback.
- The check is a pure function, so every rule has a fast test.
- A gate answer and its records are saved in one transaction.

**Non-Goals:**

- No model writes a record. No learning workflow reads the table yet.
- No snapshot artifact, no slot, no review page and no listener.
- No command that changes or removes a record.

## Decisions

### Decided by the owner in explore

1. **One store and one record shape, called a feedback record** (ADR 0008).
2. **An append-only table in the kernel's SQLite store** (ADR 0008). The snapshot artifact for a learning run comes with `add-recall`.
3. **A target is a part of an artifact, or a gate in a run** (ADR 0008).
4. **Selectors:** the whole artifact, a quote, or an item and a field.
5. **Feedback fields are declared in the topology.** Ratings and corrections are checked strictly. A comment is free on any part.
6. **One JSON format for records** (ADR 0008). This change builds `loom answer --feedback`, `loom feedback import` and the commands for one record. The listener for review pages comes with `add-gate-ui`.
7. **A `repeats` field** names an earlier record that said the same thing. A person sets it.
8. **An author kind**, `person` or `model`. No model writes a record in this change.
9. **The sealed-folder rules go**, with the guard hook and its script. They are the first slice of this change, because `AGENTS.md` allows no commit on `main`.
10. **A locked test that has to change sends the work back to the start.**
11. **A record holds no name of a person in this milestone.** The author of a record is its kind only (plan gate).
12. **Each scope has a required description** (plan gate).
13. **Accepting an artifact is its own kind, `accept`** (owner, in the build of S3). The plan stored it as a rating with the value `agree`, which reads as agreeing with a rating. No rating is involved: the person accepts the artifact as it is. So the record has the kind `accept`, targets the whole artifact and carries no value, and the command is `loom feedback accept`. The name is not `approve`, which is a gate answer of the deep-research workflow.

### The record format (assumption A1)

```json
{
  "target": {"artifact": "report.md", "selector": {"quote": "…", "prefix": "…", "suffix": "…"}},
  "kind": "comment",
  "scope": "sources",
  "value": "this figure is computed, not sourced",
  "reason": "",
  "repeats": "f-12",
  "author": {"kind": "person"}
}
```

- A file is `{"records": [ … ]}`.
- `target.artifact` is a digest (`sha256:…`), or the artifact's name in the run that the command names. The kernel stores the digest.
- A selector is absent (the whole artifact), `{"quote", "prefix"?, "suffix"?}`, or `{"item", "field"}`.
- The other target form is `{"run": "r-01", "step": "plan"}`.
- `value` is the comment's text, the rating (`{"rating": "overall", "value": 2}`), or the correction's new value. A record of kind `accept` has no value.
- The kernel assigns the id (`f-<n>`) and the time. A file never sets them.
- An author is its kind only. A record holds no name of a person. An author of kind `model` also names its role, its model and its run.

### The `feedback` block of the topology (assumption A2)

```json
"feedback": {
  "scopes": {
    "sources": "Which sources the report uses, and how it cites them.",
    "style": "How the report is written and laid out.",
    "coverage": "Which parts of the question the report answers, and which it misses."
  },
  "artifacts": {
    "report.md": {
      "ratings": {"overall": {"scale": [1, 5], "pass": 4}, "useful": "thumbs"},
      "items": {"path": "advisories", "key": "id", "fields": {"severity": ["LOW", "MEDIUM", "HIGH", "CRITICAL"]}}
    }
  }
}
```

`scopes` maps each scope's name to its description. A description is required, so the author writes down what the scope means and a reader finds it in the topology and in `loom feedback fields`.

`items` says where the items of a JSON artifact are (`path`), which field names one (`key`), and which fields a person can correct. No workflow of this repo declares `items` yet. A toy topology in the tests uses it.

### Other assumptions

- **A3. `loom feedback accept` writes a record of kind `accept` on the whole artifact.** It carries no value, and it needs no declaration and no reason (decision 13).
- **A4. A scope is optional.** A scope that is given is a declared one.
- **A5. A quote that matches more than once needs a prefix or a suffix.** The kernel refuses it otherwise.
- **A6. The wording of the three scope descriptions** of the deep-research workflow, as the example above gives them.
- **A7. `loom feedback fields <run>` is new and was not discussed.** Strict declarations need a way for a person to see them. It is also where a test sees what a real module declares.
- **A8. The deep-research workflow and the stub declare** the scopes `sources`, `style` and `coverage`, each with its description, and for `report.md` the ratings `overall` (1 to 5, pass mark 4) and `useful` (thumbs). The values come from the example in explore.
- **A9. No new field for the model name.** The owner agreed in explore that each step reports its model. The journal already holds it: each recorded conversation names its model. So this change adds nothing for it.
- **A10. Every gate answer becomes a feedback record,** also an answer with no file. ADR 0008 says that an answer at a gate is a record.
- **A11. The table:** `feedback(seq, id, time, run, step, artifact_digest, selector, kind, scope, value, reason, repeats, author)`, with JSON in `selector`, `value` and `author`. No statement of the kernel updates or deletes a row.

### How a command stores a record

1. It reads the run and its topology.
2. For a target on an artifact, it finds the digest and the step in the step's end record, and reads the artifact's bytes.
3. It calls the record check with the topology, the bytes and the record.
4. It checks that `repeats` names a stored record.
5. It writes the row. `loom answer` writes the journal record, the answer's row, the file's rows and the run's new state in the transaction that `SQLite.Answer` has today.

### Check against the ten principles

- **1 and 2:** the change adds no path and no outcome.
- **3:** feedback on a delivered run changes neither the run nor its journal.
- **4:** only the kernel writes the table, and an answer is saved with its records in one transaction.
- **5 and 6:** no model call and no step input changes.
- **7:** the kernel reads the `feedback` block of the topology and names no workflow.
- **8:** every record is checked in code before it is stored.
- **9:** a record names an artifact by its digest and never changes it.
- **10:** no new dependency.

## Risks / Trade-offs

- **The guard script is removed while the hook still names it** → a missing script makes `python3` exit with 2, and that blocks every shell call of a session that loads the hook. Only the owner edits `.claude/settings.json`. So the owner removes the hook entry before the build starts, and S1 checks it first.
- **The record format is a public contract** → it gets one check and one spec, and every entrance uses both.
- **`items` has no real user yet** → it is the smallest form of decision 4, and CVE triage needs it in v1.
- **A record cannot be removed** → ADR 0008 names a legal reason as a point to review the decision.
- **The crash test needs a way to stop a save halfway** → the store takes a failure point that only a test sets, as its clock is set today.

## Slices

### S1: The sealed-folder rules go
Delivers: no scenario. It removes the sealed-folder text from `AGENTS.md`, `scripts/test.sh` and `openspec/verify.md`, and the guard script.
Seam: the repo's check command, `sh scripts/check.sh`, and a search with `git grep`. No test file (decided by the owner).
Depends on: none
Done when: `sh scripts/check.sh` passes and `git grep -n sealed-diff-guard` prints nothing.

### S2: The topology takes a feedback block
Delivers: every scenario of "A workflow declares its feedback fields in the topology".
Seam: `ParseTopology`, a pure function in `internal/kernel` (decided by the owner).
Depends on: none
Done when: `ParseTopology` reads a well-formed `feedback` block and refuses each malformed one with an error that names the part.

### S3: The record check
Delivers: every scenario of "A feedback record has one target", "A record states its kind, its author and an optional scope", "A rating follows its declaration", "Accepting an artifact needs no declaration", "Disagreeing takes a reason" and "A correction names what it corrects".
Seam: the record check, a pure function in `internal/kernel` that takes a topology, an artifact's bytes and one record (decided by the owner).
Depends on: S2
Done when: the check accepts each valid record of the scenarios and refuses each other one with its named reason.

### S4: The store and the feedback commands
Delivers: every scenario of "A person gives feedback on a run's artifact from the command line", "A record keeps where it came from", "Feedback on a delivered run leaves the run delivered", "A record names an earlier record that said the same thing", "A stored record never changes", "A person lists the records of a run", "A file of records is imported as a whole" and "A run is checked by the fields that it started with".
Seam: the `loom` commands through `run(ctx, args, out)` in `cmd/loom`, on a real SQLite file (decided by the owner).
Depends on: S3
Done when: a record stored by each command shows in `loom feedback list <run>`, and a refused record leaves the list unchanged.

### S5: A gate answer with feedback
Delivers: every scenario of "A waiting gate takes one of its declared answers", "A gate answer is a feedback record" and "A gate answer takes a file of feedback records".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file. The crash test goes through `SQLite.Answer` on a real SQLite file (decided by the owner).
Depends on: S4
Done when: an answer with a file saves the answer and every record, and a refused record or a stop halfway saves none of them.

### S6: The workflows declare their fields
Delivers: every scenario of "A person sees the feedback fields of a run" and "The deep-research workflow declares its feedback fields".
Seam: the `loom` commands through `run(ctx, args, out)` on a real SQLite file, with the real modules and a local Dagger engine (decided by the owner).
Depends on: S4
Done when: `loom feedback fields` on a new run of the stub workflow, and on one of the deep-research workflow, lists the declared scopes and ratings.
