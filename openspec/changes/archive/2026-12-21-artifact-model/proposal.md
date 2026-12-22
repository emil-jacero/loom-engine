# Proposal: artifact-model

## Why

Loom knows little about an artifact: its name, its revisions, and for each revision the maker, the time and the why. A person cannot put a file of their own into Loom, cannot see what a run took in and gave out in one list, and a text has no way to name an artifact so that a reader can tell it from a file path. Milestone 4 of `docs/roadmap.md` makes the artifact system general, and this change is its first part: the model that the three later changes build on.

## User stories

- As the owner, I want to add a local file as an artifact, so that a run can start on a thing that I hold.
- As the owner, I want each revision to carry facts, so that I can see where a thing came from and what a workflow says about it.
- As the owner, I want one address for each artifact, so that a text can name an artifact and not a file.
- As the owner, I want to list what a run took in and what it gave out, so that I see every artifact of a run in one place.
- As a workflow author, I want a step to set facts on what it returns, so that the facts of my workflow travel with the artifact.

## What Changes

- Every revision has facts: named values that are fixed when the revision is written. The kernel sets its own facts, with names that start with `loom.`. A step and a person can set more.
- A new command, `loom artifact add <name> <file> -m "<why>"`, adds any local file as the next revision of a project artifact. Loom keeps a copy under its digest.
- Every artifact has one address, `loom:` and its name, the same for every revision. `loom artifact show`, `list` and `facts` take an address where they take a name.
- A new command, `loom artifact facts <name>`, prints the address and the facts of a revision.
- A new option, `loom artifact list --run <run>`, lists what a run took in when it started and each revision that it wrote.
- An artifact in the envelope of a step may hold `facts`. A fact that breaks the rules makes the envelope invalid.
- A run takes in only text from a project artifact: a start on a revision that is not text is refused, and so is an edit of one.
- The store gains one table for the facts. A store made before this change opens as it is and keeps every revision.

Nothing that exists today breaks: every new thing is a new command, a new option or a new optional field.

Out of scope:

- The other storage kinds: the capture of a web address, and the pointers to a git commit and to an OCI artifact. They are the second change of the milestone, and the interface of the storage kinds comes with them.
- The question, the prompt and the frozen file of a snapshot as artifacts, and a start on a chosen revision of them. That is the third change.
- The declarations of what a step takes in and gives out, and the data of a step as artifacts. That is the fourth change.
- A kind for an artifact, and a list of artifacts by a fact. The owner left them for the milestone of the Pane.
- A folder as an artifact. The add command takes one file.
- The facts of an artifact in the bundle of a step. A step sets facts and reads none.

This change depends on the rename of slot to memory, a change of its own. Its build waits until the rename has landed. The text of this plan says memory for what the code of today calls a slot.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `artifact-revisions`: a revision gains facts, an artifact gains an address, and a person adds a file, reads the facts of a revision and lists the artifacts of a run. All of it is added, and no requirement that exists changes.

## Impact

- Code: `internal/kernel` (the fact rules, the address, the table of facts and its reads in `sqlite.go`, the envelope), `cmd/loom/artifact.go` and the usage text of `cmd/loom/main.go`, the start of a run in `cmd/loom/main.go`, and the step `write` of `workflows/stub`.
- Public contracts: the new commands and options of `loom artifact`, the new optional field `facts` of an artifact in the envelope and in the end record of a step, the new table of the store, and the form of the address.
- Dependencies: none. The address and the media type use Go's standard library.
- Docs: `docs/reference.md`, `docs/roadmap.md`, `docs/program-design.md`, a new folder `docs/milestones/4-artifacts/`, `GLOSSARY.md` and one new ADR.
