# Proposal

## Why

Milestone 2 of `docs/roadmap.md` has to show that what a person says about a result changes the next run. Today the kernel keeps only a gate's answer and one free comment, so nothing a person says about a report can be stored, checked or read by a later run. This change builds the store that the three later changes of the milestone read from and write to.

## What Changes

- **A feedback record.** One thing that a person said about one target: a comment, a rating, a correction, an accept of an artifact, or an answer at a gate. A target is a part of an artifact, or a gate in a run (ADR 0008).
- **Every record is checked before it is saved.** The kernel refuses a record that breaks a rule, and says which rule. Three examples: the quoted text is not in the report, a rating is off its scale, or a low rating has no reason. The rules for a run are the ones its workflow declared when the run started.
- **Feedback fields in the topology.** A workflow declares its scopes, each with a description, its ratings with their scale and pass mark, and the fields that a person can correct. The deep-research workflow and the stub declare theirs.
- **The `loom feedback` commands:** `comment`, `rate`, `correct`, `accept`, `list`, `import` and `fields`. They work on a waiting run and on a delivered run.
- **`loom answer` takes a file of records** with `--feedback <file>`. The answer and its records are saved together, or not at all. Every gate answer also becomes a feedback record.
- **Two fields for the later loops:** `repeats`, which names an earlier record that said the same thing, and an author kind, `person` or `model`.
- **The sealed-folder rules go.** The blind evaluation is judged, so the text about sealed folders leaves `AGENTS.md`, and the guard hook and its script are removed (decided by the owner).

## Out of scope

- The review page, the kernel's listener for it and Plannotator (`add-gate-ui`).
- Recall, slots, the snapshot of records that a learning run reads, and the `from` field (`add-recall`).
- The blind comparison and its pass mark (`recall-experiment`).
- A record written by a model. The format allows the author kind, and no step writes one yet.
- A new field for the model name. Each recorded conversation of a step already holds it.

## User stories

- As a person who reads a report, I want to comment on one passage of it, so that my remark stays attached to the exact text.
- As a person who reads a report, I want to accept it in one command, so that agreeing costs me nothing.
- As a person who disagrees, I want the command to ask me for a reason, so that a low rating can be acted on.
- As a person at a gate, I want to answer and hand in my comments in one step, so that half a review is never on record.
- As a workflow author, I want to declare what can be rated and corrected, so that records from many runs can be compared.
- As the author of a later workflow, I want every kind of feedback in one format, so that I read one store.

## Capabilities

### New Capabilities

- `feedback-records`: what a feedback record is, how it is checked, how a person writes and lists records, and that a record never changes.
- `feedback-fields`: how a workflow declares what can be rated and corrected, and how a person sees it for a run.
- `gate-answers`: how a waiting gate takes an answer, alone or with a file of feedback records.

### Modified Capabilities

None. `openspec/specs/` holds no main spec yet.

## Impact

- **Kernel (`internal/kernel`):** the topology gets a `feedback` block, a record check is added, and the SQLite store gets one append-only table. `Answer` also saves records.
- **Command line (`cmd/loom`):** the `feedback` commands and the `--feedback` flag of `answer`.
- **Modules:** `modules/research` and `modules/stub` declare their feedback fields. Their function lists do not change.
- **Public contract:** the JSON format of a record, and the `feedback` block of the topology.
- **Repo rules:** `AGENTS.md`, `.claude/settings.json`, `scripts/kit/sealed-diff-guard.py`, `scripts/test.sh` and `openspec/verify.md` lose the sealed-folder rules.
- **Dependencies:** none added.
