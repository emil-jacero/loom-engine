# Design: artifact-model

## Context

See `proposal.md` for why. The facts this design rests on:

- A revision is one row of the table `revisions` of `loom.db`: the artifact, the number, the digest, the media type, the maker, the run, the step, the why and the time (ADR 0011, `internal/kernel/sqlite.go`). Its content is a file under its SHA-256 digest in `LOOM_HOME/artifacts` (`internal/kernel/artifacts.go`, principle 9).
- A project artifact has a plain name with no slash. An artifact of a run is named `<run>/<name>`. Only a step or the editor writes a revision today: no command takes a file.
- A step returns its artifacts inline in the envelope, each with a name, a media type, its content as text and a why (`internal/kernel/envelope.go`). The kernel adds the revisions in the transaction that writes the end record of the step.
- A run takes in a project artifact through a memory when it starts. The code of today calls a memory a slot. The run start record holds what each memory held, and the bundle of a step carries that content as text. Content that is not text would be garbled there with no error.
- The schema of the store is a list of `CREATE TABLE IF NOT EXISTS` statements that runs at each open. The store has no schema version.
- The milestone is cut into four changes, in this order: this artifact model, the outside storage kinds, the inputs of a run as artifacts, and the declarations of a step. The owner settled the points of the whole milestone in the Idea phase of this change, and `decisions.md` holds them.
- A research run looked at how the kernel can read a web address, a git commit and an OCI artifact (`evidence/01-read-outside-kinds/README.md`). Its finding serves the second change. This change builds none of it.

The design was held against the ten rules of `docs/principles.md`, and it breaks none. The facts of a step are written with its end record, in one transaction (rule 4). A fact that breaks the rules makes the envelope invalid, so the launch fails and counts (rule 2). The kernel names no workflow and no fact of a workflow (rule 7). A file that a person adds is stored once under its digest and never changes (rule 9). The change adds no dependency (rule 10).

## Goals / Non-Goals

**Goals:**

- A fact is as fixed as its revision: nothing changes it after the write.
- A store made before this change opens with no step by a person and loses nothing.
- No output that a person or a script reads today changes.
- The rules of a fact name and of an address sit in pure kernel code, where a unit test reaches them.

**Non-Goals:**

- No interface for storage kinds. The owner put it in the second change, where a second kind exists to shape it.
- No fact in the bundle of a step.
- No list of artifacts by a fact, and no kind.
- No change to the columns of the table `revisions`, and no move of its rows.

## Decisions

The decisions of this change, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- [The facts of a revision sit in two places: the columns of the revision and the new table.] → One read of the store returns a revision with all its facts, so no caller joins them. The columns stay, so an old store needs no move of rows.
- [The address adds little on the command line while Loom has one project.] → It costs one prefix. It earns its place in a fact, in a message and later in the declaration of a step.
- [A file that is not text can be added, and no step can read it yet.] → A start on such a revision is refused with a message that says why. The last change of the milestone lifts the limit.
- [The plan says memory for a word that the code does not hold yet.] → The build waits for the rename of slot to memory. The specs of this change avoid both words, so the rename changes no requirement of this change.
- [The viewer of `journal-replay` adds a table to the same store.] → Both tables are only added, and neither change touches a table of the other.

## Migration Plan

Opening a store adds the table of facts when it is missing. No row is moved or changed. A revision that was written before has the facts of the kernel, which are read from its columns, and no other fact. Going back to an older `loom` leaves the new table in place, and the older `loom` does not read it.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Fact rules | The check function of the kernel, in unit tests | Each refused name, each name of the kernel, each refused value | That the envelope and the add command call the check | None |
| Address | The kernel functions that write and read an address, in unit tests | The form of the address of a project artifact and of an artifact of a run, the percent form, the number of a revision, each refused text | That a command takes an address | None |
| Revision store | The methods of the SQLite store, on a real SQLite file in a temporary folder | That a revision and its facts land in one transaction, that no method changes a fact, the revisions of a run, and that a store with the old schema opens and keeps every revision | The output that a person sees | The real SQLite file. The old store is a database that the test builds with the old schema |
| Artifact commands | The command entry of `loom` in `cmd/loom`, with a real store and real files in a temporary `LOOM_HOME` | The arguments, the printed lines, each refusal, that an added file is a copy under its digest, and the refusal of a start on a file that is not text | Nothing of the model or of Dagger, which these commands do not reach | None. The stand-in for `dagger` of the existing command tests serves the start of a run |
| Facts of a step | The envelope parser in unit tests, the kernel loop with the fake runner, and one integration test on `workflows/stub` | A refused fact as a failed launch, the facts of a step in the store and in the end record, and that a real Dagger module sets a fact | A workflow with a model | The fake runner in the loop tests, and a real Dagger engine with the stub workflow in the integration test |
| Docs and records | Not proven by a test | Nothing | No test reads the docs. Verify reads them against the Docs section of this design | None |

## Interface sheet

Settled at Program design.

### Fact rules

- `kernel.CheckFacts(facts map[string]string) error` checks the facts that a step or a person sets.
- A name holds lowercase letters, digits, dots, hyphens and underscores, starts with a letter, and has at most 64 characters. A name that starts with `loom.` is refused: those names belong to the kernel.
- A value is text of one line, not empty, with at most 1000 characters.
- The error names the first fact that breaks a rule, in the order of the sorted names, and says which rule.
- It hides the form of the checks.

### Address

- `kernel.Address(name string) string` returns the address of the artifact of that name: `loom:` and the name, with each character other than a letter, a digit, a hyphen, a dot, an underscore, a tilde and a slash in the percent form.
- `kernel.ParseArtifactRef(text string) (name string, revision int, err error)` reads what a person typed: a name or an address, each with or without `@<number>`. The revision is 0 when none is given.
- A text that starts with `loom:` is an address. Any other text is a name, as it is today.
- Errors: an address with no name, and an address with a broken percent form. Each error names the text.
- It hides the percent rule and how the number is cut off.

### Revision store

- The store gains the table `facts`, with the columns `artifact`, `number`, `name` and `value`, and the three first as its key. It holds only the facts that a step or a person set.
- `Revision` and `ArtifactRef` gain the field `Facts map[string]string`. `Revisions` returns each revision with its facts.
- `Revision.AllFacts() map[string]string` returns the facts of the kernel, read from the fields of the revision, together with `Facts`. `loom.run` and `loom.step` are there only for a revision that a step returned.
- `AddPersonRevision(artifact, digest, mediaType, why string, facts map[string]string) (Revision, error)` writes the revision and its facts in one transaction.
- `Finish` writes the facts of each artifact of the step in the transaction of the end record. The artifact in the end record of the journal holds `facts` when it has any, and no such key when it has none.
- `RunRevisions(runID string) ([]Revision, error)` returns each revision that a step of the run wrote, in the order of the writes, with its facts.
- The store holds no method that changes or deletes a fact.
- Opening a store adds the table when it is missing, and changes no other table.
- Errors: an error of the database, passed on.

### Artifact commands

Every command exits 0 when it did what it says, and 1 with one line `loom: <message>` on standard error when it refuses or fails.

- `loom artifact add <name> <file> -m "<why>" [--fact <name>=<value>]... [--media-type <type>]`
  - Adds the next revision of the project artifact `<name>` with the bytes of `<file>`, made by a person.
  - Prints `<address>@<number>` on one line, such as `loom:notes@1`.
  - Without `--media-type`, the media type comes from the ending of the file name by the list in the spec, and is `application/octet-stream` for any other ending.
  - When the content, the media type and the facts equal those of the newest revision, it adds nothing, prints that nothing changed, and exits 0.
  - Refusals, each with exit 1 and no revision: no why or an empty one, a name that is no name of a project artifact, the name of an artifact of a run, a file that is missing, a folder, an empty file, a `--fact` with no `=`, a fact that breaks a rule, and a fact that is given twice.
- `loom artifact facts <name or address>[@<revision>]`
  - Prints `address` and the address on the first line, `revision` and the number on the second, then one line for each fact with its name and its value, sorted by the name of the fact. The facts of the kernel start with `loom.`, so they come first.
  - With no revision it prints the newest revision.
  - Refusals: an artifact with no revision, and a revision that does not exist.
- `loom artifact list --run <run>`
  - Prints a header line and then one line for each revision: the address, the number, `in` or `out`, the step, and the media type. The lines of what the run took in when it started come first, with a hyphen for the step. Then come the revisions that the run wrote, in the order of the writes.
  - For a run with no such revision it prints `no artifact`.
  - Refusals: a run that does not exist, and `--run` together with a name.
- `loom artifact show` and `loom artifact list <name>` take an address where they take a name, and print what they print today.
- The start of a run refuses a project artifact whose chosen revision is not text in UTF-8. The message names the artifact and the revision and says that a step can read only text for now. No run is created.
- `loom artifact edit` refuses a project artifact whose newest revision that counts is not text, and starts no editor.
- The commands hide the store, the folder of the files and the rule for an equal revision.

### Facts of a step

- An artifact in the envelope may hold `facts`, a JSON object that maps the name of a fact to its value as a JSON string.
- An artifact with no `facts`, or with an empty object, is valid.
- A fact that `CheckFacts` refuses, or a value that is no string, makes the envelope invalid. The launch then fails with a reason that names the artifact and the fact, as a missing why does.
- The step `write` of `workflows/stub` sets the fact `workflow` with the value `stub` on `report.md`.
- The package `loom_role` passes an artifact on as the role gives it, so a role sets facts with no change to that package.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- A reader must learn what a fact is, which facts the kernel sets, and how a step and a person set one: `docs/reference.md`.
- A reader must learn the address of an artifact and that the artifact commands take it: `docs/reference.md`.
- A reader must learn the commands `loom artifact add`, `loom artifact facts` and `loom artifact list --run`: `docs/reference.md`.
- A reader must learn that a run takes in only text from a project artifact for now: `docs/reference.md`.
- A reader must find the plan of milestone 4, its four changes in their order, and the decisions of the owner that are no ADRs: `docs/milestones/4-artifacts/README.md` and `docs/milestones/4-artifacts/decisions.md`.

### Changed

- Milestone 4 in `docs/roadmap.md`: every input and every output of a step is an artifact, and not only a thing outside a workflow. Search for `outside a workflow`.
- Milestone 4 in `docs/roadmap.md`: a web address is no storage kind, only the source of a capture, and a git commit and an OCI artifact are pointers. Search for `Four places to keep things`, `storage kinds of this milestone` and `all four places`.
- Milestone 4 in `docs/roadmap.md`: the two points to settle in the first change are settled. Search for `To settle in the first change`.
- The envelope of a step in `docs/reference.md` and in `docs/program-design.md`: an artifact may hold `facts`. Search for `"artifacts"` and for `why`.
- The layout of the store in `docs/program-design.md`: the store holds the table `facts`. Search for `revisions`.

### Retired

none

### Removed

none

## Slices

### S1: A person adds a file and reads its facts

Delivers: artifact-revisions "The kernel sets its facts", "A file becomes revision 1", "An add sets facts", "The address of a project artifact", "The facts are sorted by name".
Seam: Artifact commands; Revision store
Depends on: none
Done when: `loom artifact add notes ./notes.md -m "The first notes." --fact source=feed` prints `loom:notes@1`, and `loom artifact facts notes` prints the address, the revision, the facts of the kernel and `source`.
Evidence: none

### S2: An old store keeps every revision

Delivers: Tests only: artifact-revisions "An old store opens and keeps its revisions", "A revision of an old store shows the facts of the kernel", "A new revision in an old store takes facts".
Seam: Revision store; Artifact commands
Depends on: S1
Done when: a test builds a database with the schema of before this change, opens it, and finds every revision with its number, digest, maker, time and why.
Evidence: none

### S3: The rules of a fact and of an add

Delivers: artifact-revisions "A fact of an earlier revision stays", "A fact name that breaks the rule is refused", "A fact name of the kernel is refused", "A fact with an empty value is refused", "A fact value of two lines is refused", "A fact value that is too long is refused", "A second add is revision 2", "The revision is a copy", "A file that is not text is added", "The media type comes from the ending", "Each known ending has its media type", "The media type comes from the option", "An unknown ending gives the general media type", "An add with no why is refused", "The name of an artifact of a run is refused", "A missing file is refused", "A folder is refused", "An empty file is refused", "A fact with no equals sign is refused", "A fact that is given twice is refused", "An add that changes nothing adds no revision", "The same content with another fact is a new revision", "The facts of the newest revision", "An artifact with no revision is refused", "A revision that does not exist is refused", "The list of revisions prints what it printed before".
Seam: Fact rules; Artifact commands
Depends on: S1
Done when: each refusal of the add command exits 1 and adds no revision, and an add of a file that is not text gives back the same bytes with `loom artifact show`.
Evidence: none

### S4: The address

Delivers: artifact-revisions "The address of an artifact of a run", "The address is the same for every revision", "A name with a space has a percent form", "Show takes an address", "An address with a revision", "List takes an address", "An address with no name is refused", "An address with a broken percent form is refused".
Seam: Address; Artifact commands
Depends on: S1
Done when: `loom artifact show loom:notes@1` prints the content of revision 1, and `loom artifact show loom:` exits 1.
Evidence: none

### S5: A step sets facts

Delivers: artifact-revisions "A fact of a step is a fact of the revision", "An artifact with no facts is valid", "The end record holds the facts", "A fact name of the kernel fails the launch", "A fact value that is no text fails the launch", "Each revision of a step has its own facts", "The facts of a revision that a step returned", "The report of a stub run has the fact".
Seam: Facts of a step; Revision store
Depends on: S1
Done when: a run of `workflows/stub` ends, and `loom artifact facts <run>/report.md` shows `workflow` with the value `stub`.
Evidence: none

### S6: The artifacts of a run

Delivers: artifact-revisions "The revisions that a run wrote", "A plan that is written twice has two lines", "What a run took in", "A revision that a run wrote to a project artifact", "A run that does not exist is refused", "A run and a name together are refused", "A run with no artifact".
Seam: Artifact commands; Revision store
Depends on: S1
Done when: `loom artifact list --run <run>` prints one `in` line for the project artifact that the run started on and one `out` line for each revision that the run wrote.
Evidence: none

### S7: A run reads only text

Delivers: artifact-revisions "A start on a file that is not text is refused", "A start on an earlier text revision works", "The editor refuses a file that is not text".
Seam: Artifact commands
Depends on: S3
Done when: a start that names a project artifact whose newest revision is not text exits 1, names the artifact and the revision, and creates no run.
Evidence: none

### S8: Docs and records

Delivers: the Docs section of this design.
Seam: Docs and records
Depends on: S1, S2, S3, S4, S5, S6, S7
Done when: each item of the Docs section is true in the docs, and `docs/milestones/4-artifacts/` holds a `README.md` and a `decisions.md`.
Evidence: none
