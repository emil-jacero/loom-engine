# snapshots Specification

## Purpose

How a workflow declares that it reads a snapshot, how the question of its run names the workflow to learn from, what the kernel freezes when the run is created, what the run records, and what a step receives as a folder.

## Requirements

### Requirement: A workflow declares that it reads a snapshot

The topology SHALL take an optional `snapshot` block with a description. An agent or process step that reads the snapshot SHALL name, in its field `snapshot`, the argument of its function that takes the folder. An argument name holds lowercase letters, digits and underscores, starts with a letter, and has at most 64 characters. The kernel SHALL check the block and the field when a run is started, and SHALL refuse a topology that breaks a rule.

#### Scenario: A workflow with a snapshot block starts
- **WHEN** a workflow manifest declares a `snapshot` block that has a description, and a step that names the argument `records`, and the question names a workflow that has a run
- **THEN** `loom start` creates the run

#### Scenario: A workflow with no snapshot block starts as before
- **WHEN** a workflow manifest declares no `snapshot` block
- **THEN** `loom start` creates the run, with any question

#### Scenario: A block with no description is refused
- **WHEN** the `snapshot` block has an empty description
- **THEN** `loom start` fails, names the block, and creates no run

#### Scenario: A step that names an argument with no block is refused
- **WHEN** a step names the argument `records`, and the topology has no `snapshot` block
- **THEN** `loom start` fails, names the step, and creates no run

#### Scenario: An argument name that breaks the rule is refused
- **WHEN** a step names the argument `Records Folder`
- **THEN** `loom start` fails, names the step, and creates no run

#### Scenario: A gate that names an argument is refused
- **WHEN** a gate names the argument `records`
- **THEN** `loom start` fails, names the gate, and creates no run

#### Scenario: An argument that the step already uses is refused
- **WHEN** a step names the argument `bundle`, or an argument that is also a name in its `secrets`
- **THEN** `loom start` fails, names the step and the argument, and creates no run

### Requirement: The question of a run with a snapshot names the workflow to learn from

For a workflow that declares a snapshot, `loom start` SHALL read the question as the name of a workflow, with the spaces at its ends removed. The kernel SHALL refuse a name that no run in the store has, and SHALL then create no run. For a workflow that declares no snapshot, the question SHALL stay free text.

#### Scenario: A known workflow is taken
- **WHEN** the store holds a run of the workflow `deep-research`, and a person starts a run of a workflow with a snapshot with the question `deep-research`
- **THEN** the run is created

#### Scenario: An unknown workflow is refused
- **WHEN** a person starts a run of a workflow with a snapshot with the question `deep-reserch`, and no run in the store has that workflow
- **THEN** the command fails, names `deep-reserch`, and creates no run

#### Scenario: A sentence is refused
- **WHEN** a person starts a run of a workflow with a snapshot with the question `learn from the deep-research runs`
- **THEN** the command fails and creates no run

#### Scenario: Spaces at the ends are ignored
- **WHEN** the question is ` deep-research `, with a space at each end
- **THEN** the run is created, and it learns from the workflow `deep-research`

#### Scenario: A workflow learns from its own runs
- **WHEN** the store holds a run of a workflow with a snapshot, and a person starts a second run of that workflow with its own name as the question
- **THEN** the run is created, and its frozen file lists the first run and not the second

#### Scenario: A workflow with no snapshot takes any question
- **WHEN** a person starts a run of a workflow with no `snapshot` block with the question `why is the sky blue?`
- **THEN** the run is created

### Requirement: The kernel freezes the snapshot when the run is created

When a run of a workflow with a snapshot is created, the kernel SHALL write one frozen file and store it under its digest. The file SHALL hold the name of the workflow to learn from, the runs of that workflow that exist then, and the feedback records of those runs, each with its id and its time. The file SHALL hold nothing of a run of another workflow. The kernel MUST NOT change the file after the run is created.

#### Scenario: The frozen file holds the feedback of the named workflow
- **WHEN** the store holds two runs of the workflow `deep-research` with three feedback records, and a person starts a run with a snapshot of `deep-research`
- **THEN** the frozen file names `deep-research`, lists both runs, and lists the three records, each with its id

#### Scenario: The feedback of another workflow is left out
- **WHEN** the store also holds a run of another workflow with a feedback record
- **THEN** the frozen file lists neither that run nor that record

#### Scenario: A record on a gate is in the file
- **WHEN** a feedback record of a run of the named workflow points at a gate and at no artifact
- **THEN** the frozen file lists the record with its run and its step

#### Scenario: A record that arrives later is not in the file
- **WHEN** a person adds a feedback record to a run of the named workflow after the new run was created
- **THEN** the new run still names the same digest, and the frozen file does not hold that record

### Requirement: The frozen file lists each run with its state

For each listed run, the frozen file SHALL hold its status, its module digest, its input, its memory and the number of its last journal record at the time of the freeze. A run that has not ended SHALL be listed like every other run.

#### Scenario: A listed run names what it was started with
- **WHEN** a run of the named workflow was started with a memory bound to revision 2 of a project artifact, and is delivered
- **THEN** the frozen file lists that run with the status delivered, its module digest, its input, and that memory with the project artifact, revision 2 and the digest

#### Scenario: A run that has not ended is listed
- **WHEN** a run of the named workflow waits at a gate when the new run is created
- **THEN** the frozen file lists that run with the status waiting and with the number of its last journal record

### Requirement: The frozen file lists the revisions of each bound project artifact

The frozen file SHALL hold each revision of each project artifact that the new run bound to a memory, whoever made the revision. For each revision it SHALL hold the number, the digest, the maker, the time and the why. For a pointer it SHALL also hold the storage kind, and for any other revision no such field.

#### Scenario: The revisions of a bound project artifact are listed
- **WHEN** the new run bound a memory to a project artifact with two revisions
- **THEN** the frozen file lists both revisions of that project artifact, each with its number, its digest, its maker and its why

#### Scenario: A draft of a run that has not ended is listed
- **WHEN** another run wrote revision 3 of that project artifact through a memory and still waits at a gate
- **THEN** the frozen file lists revision 3 with that run as its maker

#### Scenario: A project artifact with no revision is listed with none
- **WHEN** the new run bound a memory with `write` to a name that has no revision yet
- **THEN** the frozen file names that project artifact with an empty list of revisions

#### Scenario: A pointer is listed with its storage kind
- **WHEN** the new run bound a memory to revision 1 of a project artifact, and revision 2 is a git commit
- **THEN** the frozen file lists both revisions, revision 2 with the storage kind `git`, and revision 1 with no storage kind

### Requirement: A run records what it froze

The run start record SHALL name the workflow to learn from and the digest of the frozen file. `loom status <run>` SHALL print one line that names the workflow, the digest and the file that holds the frozen file. It SHALL print no such line for a run with no snapshot.

#### Scenario: The status names the snapshot
- **WHEN** a run was created with a snapshot of the workflow `deep-research`
- **THEN** `loom status <run>` prints one line with `deep-research`, the digest of the frozen file and the path of that file

#### Scenario: A run with no snapshot prints no snapshot line
- **WHEN** a run of a workflow with no `snapshot` block was created
- **THEN** `loom status <run>` prints no snapshot line

### Requirement: A step that names a snapshot argument receives the snapshot as a folder

For each launch of a step that names a snapshot argument, the kernel SHALL hand the function of the step a folder under that argument, beside the bundle. The folder SHALL hold the frozen file as `snapshot.json`. A step that names no snapshot argument SHALL get the bundle only. Every launch of a run SHALL get a folder with the same content.

#### Scenario: The step receives the frozen file
- **WHEN** a run with a snapshot launches a step that names the argument `records`
- **THEN** the function of the step is handed a folder under `records`, and its file `snapshot.json` equals the file that `loom status <run>` names

#### Scenario: A step with no snapshot argument gets the bundle only
- **WHEN** a run with a snapshot launches a step that names no snapshot argument
- **THEN** the function of the step is handed the bundle and no folder

#### Scenario: A later launch gets the same content
- **WHEN** a person adds a feedback record to a listed run between two launches of the run with the snapshot
- **THEN** the folder of the second launch holds the same files with the same content as the folder of the first

### Requirement: The folder holds the journal of each listed run

The folder SHALL hold one file `journals/<run>.jsonl` for each listed run. The file SHALL hold the journal records of that run up to the record that the frozen file names, one record on each line, in the order of the journal. The kernel SHALL NOT read or check the body of a journal record.

#### Scenario: The folder holds one journal file for each listed run
- **WHEN** the frozen file lists two runs
- **THEN** the folder holds one file under `journals` for each of them, and each line of a file is one journal record of that run with its number, its time, its event, its step, its attributes and its body

#### Scenario: A journal record that is written later is not in the folder
- **WHEN** a listed run waited at a gate when the snapshot was frozen, and a person answered that gate before the step is launched
- **THEN** the journal file of that run ends with the record that the frozen file names

#### Scenario: The kernel passes a journal body unchanged
- **WHEN** the body of a journal record of a listed run holds a conversation
- **THEN** the journal file holds that body unchanged

### Requirement: The folder holds the artifacts that the frozen file points at

The folder SHALL hold one file `artifacts/<digest>` with the content of each artifact that a listed feedback record or a listed revision points at. It SHALL hold no file for a revision that is a pointer. It SHALL hold no file for any other artifact. The kernel SHALL NOT read or check the content of an artifact.

#### Scenario: The folder holds the artifact that a record points at
- **WHEN** a listed feedback record points at a report of a listed run
- **THEN** the folder holds a file under `artifacts`, named by the digest of the report, with the content of the report

#### Scenario: The folder holds the content of each listed revision
- **WHEN** the frozen file lists two revisions of a bound project artifact
- **THEN** the folder holds one file under `artifacts` for each of the two digests

#### Scenario: An artifact that nothing points at is left out
- **WHEN** a listed run stored a source file, and no listed feedback record and no listed revision points at it
- **THEN** the folder holds no file for that digest

#### Scenario: A pointer has no file in the folder
- **WHEN** the frozen file lists a revision that is a git commit
- **THEN** the folder is written, it holds no file for that revision, and no call goes to the repository

### Requirement: A real Dagger call hands the folder to a module function

`loom` SHALL hand the snapshot folder to `run` on a real step module through Dagger. The standalone test module `test/modules/read-snapshot` SHALL expose `run(bundle, records)` to read `snapshot.json` and return the workflow name and feedback record ids, calling no model.

#### Scenario: A function of the stub module reads the frozen file on a local Dagger engine
- **WHEN** a run with a snapshot that lists one feedback record launches a manifest step pointing to `test/modules/read-snapshot` on a local Dagger engine
- **THEN** the run is delivered, and the output of the step names the workflow and the id of that record

### Requirement: A snapshot holds the model call entries with no body

The journal file of a listed run SHALL hold its `loom.model_call.start` and `loom.model_call.end` entries like any other journal record, with the digests and the sizes of their bodies. The folder SHALL hold no request body and no reply body of a model call.

#### Scenario: The call entries are in the snapshot without their bodies
- **WHEN** a listed run made one model call before the freeze
- **THEN** its journal file holds the start entry and the end entry of that call with their digests, and no file of the folder holds the request body or the reply body

### Requirement: The frozen file of a run is an artifact of the run

The frozen file of a run with a snapshot SHALL be revision 1 of the artifact `<run>/snapshot`, with the media type `application/json`, the maker `person` and a why that names the workflow to learn from. Loom SHALL add the revision together with the run. A run with no snapshot SHALL have no such artifact.

#### Scenario: The frozen file is shown by its address
- **WHEN** a run was created with a snapshot of the workflow `deep-research`
- **THEN** `loom artifact show loom:<run>/snapshot` prints the frozen file, and its fact `loom.digest` is the digest that `loom status <run>` prints

#### Scenario: The list of the run holds the snapshot
- **WHEN** a run was created with a question, a snapshot and a memory
- **THEN** `loom artifact list --run <run>` prints the line of `loom:<run>/snapshot` after the line of the question and before the line of the memory, with the word `in`

#### Scenario: A run with no snapshot has no such artifact
- **WHEN** a run of a workflow with no `snapshot` block was created
- **THEN** `loom artifact show <run>/snapshot` fails and names the artifact
