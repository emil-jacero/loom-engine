# artifact-revisions Specification

## Purpose

What an artifact and a revision are, how each artifact that a step returns becomes a revision with a why, and how a person edits, reads and lists revisions.

## Requirements

### Requirement: An artifact has a name that is unique in the project and a list of revisions

Every artifact SHALL have one name that is unique in the project, and a list of revisions. A run's own artifact SHALL have the name `<run>/<name>`, where `<name>` is its name inside the run. A project artifact SHALL have a plain name of lowercase letters, digits and hyphens, with a letter or a digit first and at most 64 characters. The list SHALL only grow: the kernel MUST NOT change or delete a revision.

#### Scenario: A run's own artifact is named by its run
- **WHEN** a step of a run returns the artifact `plan.md`
- **THEN** `loom artifact list <run>/plan.md` shows revision 1

#### Scenario: Two runs that write the same name have two artifacts
- **WHEN** two runs each return an artifact `plan.md`
- **THEN** each run has an artifact of its own with a revision 1

#### Scenario: A revision is never changed
- **WHEN** a second revision of an artifact is added
- **THEN** `loom artifact show <name>@1` prints the content that revision 1 had before

### Requirement: A revision records its content, its maker and its why

A revision SHALL hold its number, the digest of its content, its maker, its time and a why. The content SHALL be stored under its digest, as every artifact is. The maker SHALL be the run and the step that returned the artifact, or `person` for a revision that a person made. The numbers of one artifact SHALL count from 1 with no gap.

#### Scenario: A revision from a step names its run and its step
- **WHEN** the step `scope` of a run returns `plan.md` with a why
- **THEN** `loom artifact list <run>/plan.md` shows revision 1 with that run, the step `scope` and the why

#### Scenario: Equal content is stored once
- **WHEN** two revisions hold the same content
- **THEN** both revisions name the same digest

### Requirement: Every artifact that a step returns is a revision

Each artifact in the envelope of a step SHALL add the next revision of the run's own artifact of that name, unless the artifact names a memory. The kernel SHALL add the revisions in the transaction that writes the end record of the step. An artifact of the same name that a run returns again SHALL add the next revision, also when the content is the same. Inside its run, an artifact SHALL still be found by its short name, and the newest delivery wins.

#### Scenario: A plan that is written again is revision 2
- **WHEN** the step `scope` returns `plan.md`, the gate sends the run back, and the step returns `plan.md` again
- **THEN** `<run>/plan.md` has the revisions 1 and 2, each with its own why

#### Scenario: A step that returns several artifacts adds one revision for each
- **WHEN** a step returns `report.md` and two source files
- **THEN** each of the three artifacts has a revision 1

#### Scenario: Equal content still adds a revision
- **WHEN** a step returns `plan.md` twice with the same content
- **THEN** `<run>/plan.md` has two revisions

#### Scenario: A failed launch adds no revision
- **WHEN** a launch returns no valid envelope
- **THEN** no revision is added

#### Scenario: Feedback by name reaches the newest delivery
- **WHEN** a run has two revisions of `plan.md`, and a person comments on `plan.md` of that run
- **THEN** the stored record holds the digest of revision 2

### Requirement: A step gives a why for each artifact that it returns

Each artifact in the envelope SHALL have a field `why` with a text that is not empty. The text says why this revision was written. An envelope with an artifact that has no why SHALL NOT count as a valid envelope, so the launch fails as for every envelope that is not valid.

#### Scenario: An artifact with a why is stored with it
- **WHEN** a step returns `plan.md` with the why `The first plan for the question.`
- **THEN** the revision holds that why

#### Scenario: An artifact with no why fails the launch
- **WHEN** a step returns an envelope whose artifact `plan.md` has no `why`
- **THEN** the kernel counts a failed launch, the reason names the artifact and the field `why`, and no artifact of that envelope is stored

#### Scenario: An empty why fails the launch
- **WHEN** a step returns an artifact whose `why` holds only spaces
- **THEN** the kernel counts a failed launch

#### Scenario: A second launch with no why ends the step as invalid
- **WHEN** both launches of a step return an artifact with no why
- **THEN** the step ends as `invalid`

### Requirement: A person reads a revision

`loom artifact show <name>` SHALL print the content of the newest revision of the artifact, and `loom artifact show <name>@<revision>` SHALL print the content of that revision. The output SHALL be the content and nothing else. The command SHALL take a project artifact and a run's own artifact.

#### Scenario: The newest revision is printed
- **WHEN** a run returned `plan.md` twice, and a person runs `loom artifact show <run>/plan.md`
- **THEN** the output is the content of revision 2

#### Scenario: A named revision is printed
- **WHEN** a person runs `loom artifact show <run>/plan.md@1`
- **THEN** the output is the content of revision 1

#### Scenario: An unknown name fails
- **WHEN** a person names an artifact that has no revision
- **THEN** the command fails and names the artifact

#### Scenario: An unknown revision fails
- **WHEN** a person names revision 7 of an artifact with two revisions
- **THEN** the command fails and names the revision

### Requirement: A person lists the revisions of an artifact

`loom artifact list <name>` SHALL print each revision of that artifact, oldest first, with its number, its maker, its time, its why and its digest. The command SHALL take a project artifact and a run's own artifact.

#### Scenario: The revisions of a run's own artifact are listed
- **WHEN** a run returned `plan.md` twice
- **THEN** `loom artifact list <run>/plan.md` prints two revisions, oldest first, each with its maker and its why

#### Scenario: An unknown name fails
- **WHEN** a person lists an artifact that has no revision
- **THEN** the command fails and names the artifact

### Requirement: A person edits a project artifact in an editor

`loom artifact edit <name> -m <why>` SHALL open the newest revision that counts in the editor that `EDITOR` names, and wait. It SHALL read no other variable. Saved content that is not empty and that differs SHALL become the next revision, with the maker `person` and the given why. A name with no revision starts with an empty file. The command SHALL refuse a missing why, an unset `EDITOR` and a run's own artifact, before an editor starts.

#### Scenario: A changed file becomes the next revision
- **WHEN** a project artifact has one revision, and the editor changes the file and ends
- **THEN** the artifact has a revision 2 with the changed content, the maker `person` and the given why

#### Scenario: An unchanged file adds no revision
- **WHEN** the editor ends and the file holds what it held
- **THEN** no revision is added, and the output says that nothing changed

#### Scenario: A new name gets its first revision
- **WHEN** a person runs the command with a name that has no revision, and the editor saves a text
- **THEN** the project artifact exists with that text as revision 1

#### Scenario: An empty file adds no revision
- **WHEN** the editor saves an empty file
- **THEN** no revision is added

#### Scenario: A missing why is refused
- **WHEN** a person runs `loom artifact edit <name>` with no `-m`
- **THEN** the command fails, names the flag, and starts no editor

#### Scenario: A name that breaks the rule is refused
- **WHEN** a person runs `loom artifact edit` with the name `My Notes`
- **THEN** the command fails, names the rule, and starts no editor

#### Scenario: An unset EDITOR is refused
- **WHEN** `EDITOR` is not set and `VISUAL` is set
- **THEN** the command fails, names `EDITOR`, and starts no editor

#### Scenario: An editor with arguments is started
- **WHEN** `EDITOR` holds a program and an argument, such as `code --wait`
- **THEN** the program is started with that argument and with the file as the last argument

#### Scenario: An editor that fails adds no revision
- **WHEN** the editor ends with an error
- **THEN** the command fails, and no revision is added

#### Scenario: A run's own artifact is refused
- **WHEN** a person runs the command with the name `<run>/plan.md`
- **THEN** the command fails, says that a run writes its own artifacts, and starts no editor

### Requirement: A person lists the project artifacts

`loom artifact list` with no name SHALL print each project artifact with the number of its newest revision. It SHALL print no artifact of a run.

#### Scenario: The project artifacts are listed
- **WHEN** the store holds two project artifacts and the artifacts of a run
- **THEN** `loom artifact list` prints the two project artifacts, and no artifact of the run

#### Scenario: A store with no project artifact prints none
- **WHEN** no project artifact exists
- **THEN** `loom artifact list` says that there is none

### Requirement: The deep-research workflow gives a why for each artifact that it returns

The steps of the deep-research workflow SHALL give a why for `plan.md`, for each source file and for `report.md`. The code of the step SHALL write the why. The change SHALL NOT alter what a model is asked.

#### Scenario: The first plan says that it is the first
- **WHEN** the step `scope` writes `plan.md` in a run with no gate answer
- **THEN** the why says that this is the first plan for the question

#### Scenario: A revised plan names the comment
- **WHEN** the step `scope` writes `plan.md` after the answer `revise` with the comment `Add the pricing angle`
- **THEN** the why says that the plan was revised after that answer, and holds the comment

#### Scenario: A source names what returned it
- **WHEN** the step `research` returns a source file
- **THEN** its why names the search query or the address that returned the source

#### Scenario: The report says what it was written from
- **WHEN** the step `write` returns `report.md`
- **THEN** its why says from how many findings the report was written
