# workflow-memory Specification

## Purpose

How a workflow declares its memory, how a run binds a memory to a project artifact when it starts, which revision it reads, what a step receives, and how a step writes the next revision through a bound memory.

## Requirements

### Requirement: A workflow declares its memory

The topology SHALL take an optional `memory` block. The block names the memory of the workflow, once for the whole workflow. Each memory has a description that says what it is for, and a memory is marked with `write` when a step of the workflow writes revisions through it. The kernel SHALL check the block when a run is started, and SHALL refuse a topology whose block is malformed.

#### Scenario: A workflow with a declared memory starts
- **WHEN** a workflow manifest declares a `memory` block that names the memory `recall` with a description
- **THEN** `loom start` creates the run

#### Scenario: A workflow with no memory block starts
- **WHEN** a workflow manifest declares no `memory` block
- **THEN** `loom start` creates the run, and the workflow declares no memory

#### Scenario: A memory that is marked as written is taken
- **WHEN** the `memory` block names a memory with a description and `write` set to true
- **THEN** `loom start` creates the run

#### Scenario: A memory with no description is refused
- **WHEN** the `memory` block names the memory `recall` with an empty description
- **THEN** `loom start` fails, names the memory, and creates no run

### Requirement: A memory name follows the name rule

A memory name SHALL hold lowercase letters, digits and hyphens, start with a letter or a digit, and have at most 64 characters. The kernel SHALL refuse a topology with a name that breaks the rule.

#### Scenario: A memory name that breaks the rule is refused
- **WHEN** the `memory` block names a memory `Recall Set`
- **THEN** `loom start` fails, names the memory, and creates no run

### Requirement: A run binds a memory when it starts

`loom start` SHALL take the flag `--memory <memory>=<project artifact>` or `--memory <memory>=<project artifact>@<revision>`, once for each memory. The kernel SHALL refuse a flag for a memory that the workflow does not declare, a memory that is named twice, a name that is no project artifact, and a revision that does not exist. It SHALL then create no run. A declared memory with no flag SHALL be empty.

#### Scenario: A flag with a name binds a revision
- **WHEN** a person starts a run with `--memory recall=team-lessons`, and that project artifact has two revisions by a person
- **THEN** the run is created, and `loom status <run>` names the memory `recall`, the project artifact, revision 2 and its digest

#### Scenario: A flag with a revision binds that revision
- **WHEN** a person starts a run with `--memory recall=team-lessons@1`
- **THEN** `loom status <run>` names revision 1

#### Scenario: A flag after the question is taken
- **WHEN** the flag stands after the question on the command line
- **THEN** the run is created with the memory filled

#### Scenario: A memory that the workflow does not declare is refused
- **WHEN** a person starts a run with `--memory notes=team-lessons`, and the workflow declares only `recall`
- **THEN** the command fails, names the memory, and creates no run

#### Scenario: A memory that is named twice is refused
- **WHEN** the command line holds two flags for the memory `recall`
- **THEN** the command fails and creates no run

#### Scenario: An unknown project artifact is refused
- **WHEN** a person names a project artifact that has no revision, for a memory without `write`
- **THEN** the command fails, names the project artifact, and creates no run

#### Scenario: A run's own artifact is refused
- **WHEN** a person starts a run with `--memory recall=<run>/plan.md`
- **THEN** the command fails, says that a memory takes a project artifact, and creates no run

#### Scenario: An unknown revision is refused
- **WHEN** a person names revision 7 of a project artifact with two revisions
- **THEN** the command fails, names the revision, and creates no run

#### Scenario: A run with no flag has empty memory
- **WHEN** a person starts a run of a workflow that declares `recall`, with no flag
- **THEN** the run is created

### Requirement: A run records what each memory held

The run start record SHALL hold the project artifact, the revision and the digest of each bound memory. `loom status <run>` SHALL print one line for each bound memory, and no such line for a run with no bound memory.

#### Scenario: The status names what a memory held
- **WHEN** a run bound the memory `recall` to revision 2 of a project artifact
- **THEN** `loom status <run>` prints the memory, the project artifact, revision 2 and the digest

#### Scenario: A run with no bound memory prints no memory
- **WHEN** a run was started with no flag
- **THEN** `loom status <run>` prints no memory line

### Requirement: A name with no revision means the newest revision that counts

A flag with no revision SHALL bind the newest revision that counts. A revision counts when a person or a program outside of any run made it, or when the run that wrote it is delivered. It SHALL also count when a delivered run took over the visit that wrote it (spec `run-go-on`) and nobody put anything else in its place there. It SHALL NOT count in that way when the last answer of a person about it sent it back, when something that the gate asked about had been changed before the answer, or when the run of the answer was bound to another project artifact. Any other revision of a run that has not ended, or that ended in another way, SHALL NOT be bound by a flag with no revision. A flag with a revision, as `<memory>=<project artifact>@<revision>`, SHALL bind that revision, whoever made it.

#### Scenario: The revision of a delivered run counts
- **WHEN** a delivered run wrote revision 3 of a project artifact, and a person starts a run with the name and no revision
- **THEN** the new run binds revision 3

#### Scenario: The revision of a run that waits at a gate does not count
- **WHEN** a run wrote revision 3 and waits at a gate, and a person starts another run with the name and no revision
- **THEN** the new run binds revision 2

#### Scenario: The revision of a run that ended in another way does not count
- **WHEN** a run wrote revision 3 and then ended as abandoned
- **THEN** a run that is started with the name and no revision binds revision 2

#### Scenario: A person approves the draft in a run that goes on
- **WHEN** a run wrote revision 3 and was abandoned at its gate, and a person goes on from that gate and answers `approve`
- **THEN** a run that is started with the name and no revision binds revision 3

#### Scenario: A draft that was sent back does not count
- **WHEN** a person goes on from the gate, answers `revise`, and the run is then delivered without another draft and another question
- **THEN** the draft of the earlier run does not count

#### Scenario: A step after the approval failed
- **WHEN** a person approved the draft, a later step failed, and a person goes on from that step until the run is delivered
- **THEN** the draft counts, also when something else that its step gave was changed for the later step

#### Scenario: A named revision is bound, whoever made it
- **WHEN** a run wrote revision 3 and waits at a gate, and a person starts a run with revision 3 named in the flag, as `--memory recall=team-lessons@3`
- **THEN** the new run binds revision 3

#### Scenario: A name with no revision that counts is refused
- **WHEN** the only revision of a project artifact is from a run that has not ended, and the memory has no `write`
- **THEN** `loom start` with the name and no revision fails and creates no run

### Requirement: A run keeps the revision of its start

The kernel SHALL resolve each bound memory to one revision when the run is created. Every step of the run that takes the memory SHALL read that revision, also when a newer revision is added while the run goes on, and also when the run itself writes a revision.

#### Scenario: A newer revision does not reach a run that waits
- **WHEN** a run bound revision 2 and waits at a gate, and a person adds revision 3
- **THEN** the next step of that run still receives the content of revision 2

#### Scenario: Every step reads the same revision
- **WHEN** a run with a bound memory runs three steps that take it
- **THEN** the bundle of each step names the same revision and the same digest

### Requirement: A step that takes a bound memory receives its content

The bundle of a step SHALL hold a field `memory` when the run has a bound memory that the step takes. For each such memory the field SHALL hold the project artifact, the revision, the digest and the content, or for a file its place in place of the content (spec `step-files`). A run with no bound memory SHALL get a bundle with no such field. The kernel SHALL NOT read or check the content.

#### Scenario: The bundle holds the content of the memory
- **WHEN** a run that bound the memory `recall` launches a step that takes it
- **THEN** the bundle that the step receives holds, under `memory` and `recall`, the project artifact, the revision, the digest and the content of that revision

#### Scenario: A step that does not take the memory gets none
- **WHEN** a run that bound the memory `recall` launches a step whose `takes` do not name it
- **THEN** the bundle has no field `memory`

#### Scenario: A run with no memory gets the bundle of today
- **WHEN** a run with no bound memory launches a step
- **THEN** the bundle has no field `memory`

#### Scenario: The kernel passes content that it cannot read
- **WHEN** the bound revision holds text that is no JSON
- **THEN** the bundle holds that text unchanged

### Requirement: A step writes the next revision of a project artifact through a bound memory

An artifact in the envelope that names a memory in its field `memory` SHALL add the next revision of the project artifact that the run bound to that memory, and no revision of a run's own artifact. The memory SHALL be declared with `write`, and the run SHALL have bound it. An envelope that names any other memory SHALL NOT count as a valid envelope. `loom start` SHALL bind a memory with `write` to a project artifact that has no revision yet, and SHALL refuse that for a memory without `write`.

#### Scenario: A step writes the next revision
- **WHEN** a run bound a memory with `write` to a project artifact with two revisions, and a step returns an artifact that names the memory
- **THEN** the project artifact has a revision 3 with that run and that step as its maker, and with the why of the artifact

#### Scenario: The first write makes the project artifact
- **WHEN** a run bound a memory with `write` to a name with no revision, and a step returns an artifact that names the memory
- **THEN** the project artifact exists with revision 1

#### Scenario: A memory that is bound to a new name is empty for the step
- **WHEN** a run bound a memory with `write` to a name with no revision
- **THEN** the bundle names the project artifact for that memory, with no revision and no content

#### Scenario: Another run reads the revision only after the delivery
- **WHEN** a run wrote revision 3 through a memory and is then delivered
- **THEN** a run that is started with the name and no revision binds revision 3

#### Scenario: A memory without write fails the launch
- **WHEN** a step returns an artifact that names a memory that the workflow declares without `write`
- **THEN** the kernel counts a failed launch, the reason names the memory, and no revision is added

#### Scenario: A memory that the run did not bind fails the launch
- **WHEN** a step returns an artifact that names a memory with `write` for which the run has no flag
- **THEN** the kernel counts a failed launch, and no revision is added

#### Scenario: A new name for a memory without write is refused
- **WHEN** a person starts a run with a name that has no revision, for a memory without `write`
- **THEN** the command fails and creates no run

### Requirement: The deep-research workflow and the stub workflow declare the memory recall

The deep-research workflow and the stub workflow SHALL each declare the memory `recall` with a description, and without `write`.

#### Scenario: A run of the stub workflow takes the memory
- **WHEN** a person starts a run of the stub workflow on a local Dagger engine with `--memory recall=<project artifact>`
- **THEN** the run is created, and `loom status <run>` names the memory `recall`

#### Scenario: A run of the deep-research workflow takes the memory
- **WHEN** a person starts a run of the deep-research workflow on a local Dagger engine with `--memory recall=<project artifact>`
- **THEN** the run is created, and `loom status <run>` names the memory `recall`

### Requirement: The old word slot is refused with the new one

The kernel SHALL refuse a workflow manifest that holds the key `slots`, a start with the flag `--slot`, and an artifact in an envelope that holds the field `slot`. Each error SHALL name the old word and the new one.

#### Scenario: A manifest with slots is refused
- **WHEN** a workflow manifest declares a `slots` block
- **THEN** `loom check` and `loom start` fail with an error that says `slots` is now `memory`, and no run is created

#### Scenario: The flag --slot is refused
- **WHEN** a person starts a run with `--slot recall=team-lessons`
- **THEN** the command fails with an error that says `--slot` is now `--memory`, and creates no run

#### Scenario: An envelope with the field slot fails the launch
- **WHEN** a step returns an artifact that holds the field `slot`
- **THEN** the kernel counts a failed launch, the reason says that `slot` is now `memory`, and no revision is added

### Requirement: A run made before the rename keeps its bound memory

The kernel SHALL write only the key `memory`. Where it reads what a run bound, from its run start record or from a frozen file, and where it reads what a run declared, from the topology that it stores for the run, it SHALL read the key `slots` when the record has no key `memory`. The recall step SHALL do the same when it reads a frozen file.

#### Scenario: A waiting run made before the rename goes on
- **WHEN** a run's start record holds the key `slots` with the memory `recall`, and the run waits at a gate that a person then answers
- **THEN** the next step's bundle holds the content of that memory under `memory`

#### Scenario: A snapshot lists the bound memory of an old run
- **WHEN** a run whose start record holds the key `slots` is listed in a new snapshot
- **THEN** the frozen file lists that run with its bound memory under `memory`

#### Scenario: The recall step reads an old frozen file
- **WHEN** the frozen file of a snapshot lists a run with the key `slots`
- **THEN** the recall step counts that run's bound revision as it counts one under `memory`

#### Scenario: A new run is written with the new key
- **WHEN** a run that binds the memory `recall` is created
- **THEN** its start record holds the key `memory` and no key `slots`

#### Scenario: A stored topology with the key slots declares its memory
- **WHEN** the topology that the kernel stored for a run holds the key `slots` with the memory `recall`, marked as written, and no key `memory`
- **THEN** the run declares the memory `recall`, with its description and its write

#### Scenario: A stored topology with the key memory reads as before
- **WHEN** the topology that the kernel stored for a run holds the key `memory` and no key `slots`
- **THEN** the run declares the memory of the key `memory`

#### Scenario: A stored topology with both keys reads the key memory
- **WHEN** the topology that the kernel stored for a run holds the key `memory` with the memory `recall` and the key `slots` with the memory `notes`
- **THEN** the run declares only the memory `recall`

#### Scenario: A stored topology with neither key declares no memory
- **WHEN** the topology that the kernel stored for a run holds neither the key `memory` nor the key `slots`
- **THEN** the run declares no memory

#### Scenario: A topology read from slots is written with the key memory
- **WHEN** a run is created from the topology of a run whose stored topology holds the key `slots`
- **THEN** the stored topology of the new run holds its memory under the key `memory` and no key `slots`
