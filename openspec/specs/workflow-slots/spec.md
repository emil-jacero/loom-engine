# workflow-slots Specification

## Purpose

How a workflow declares its slots, how a run binds a slot to a project artifact when it starts, which revision it reads, what a step receives, and how a step writes the next revision through a bound slot.

## Requirements

### Requirement: A workflow declares its slots

The topology SHALL take an optional `slots` block. The block names the slots of the workflow, once for the whole workflow. Each slot has a description that says what it is for, and a slot is marked with `write` when a step of the workflow writes revisions through it. A slot name holds lowercase letters, digits and hyphens, starts with a letter or a digit, and has at most 64 characters. The kernel SHALL check the block when a run is started, and SHALL refuse a topology whose block is malformed.

#### Scenario: A workflow with a declared slot starts
- **WHEN** a module returns a topology whose `slots` block names the slot `recall` with a description
- **THEN** `loom start` creates the run

#### Scenario: A workflow with no slots block starts
- **WHEN** a module returns a topology with no `slots` block
- **THEN** `loom start` creates the run, and the workflow declares no slot

#### Scenario: A slot that is marked as written is taken
- **WHEN** the `slots` block names a slot with a description and `write` set to true
- **THEN** `loom start` creates the run

#### Scenario: A slot with no description is refused
- **WHEN** the `slots` block names the slot `recall` with an empty description
- **THEN** `loom start` fails, names the slot, and creates no run

#### Scenario: A slot name that breaks the rule is refused
- **WHEN** the `slots` block names a slot `Recall Set`
- **THEN** `loom start` fails, names the slot, and creates no run

### Requirement: A run binds a slot when it starts

`loom start` SHALL take the flag `--slot <slot>=<project artifact>`, with `@<revision>` after the name or with none, once for each slot. The kernel SHALL refuse a flag for a slot that the workflow does not declare, a slot that is named twice, a name that is no project artifact, and a revision that does not exist. It SHALL then create no run. A declared slot with no flag SHALL be empty.

#### Scenario: A flag with a name binds a revision
- **WHEN** a person starts a run with `--slot recall=team-lessons`, and that project artifact has two revisions by a person
- **THEN** the run is created, and `loom status <run>` names the slot `recall`, the project artifact, revision 2 and its digest

#### Scenario: A flag with a revision binds that revision
- **WHEN** a person starts a run with `--slot recall=team-lessons@1`
- **THEN** `loom status <run>` names revision 1

#### Scenario: A flag after the question is taken
- **WHEN** the flag stands after the question on the command line
- **THEN** the run is created with the slot filled

#### Scenario: A slot that the workflow does not declare is refused
- **WHEN** a person starts a run with `--slot notes=team-lessons`, and the workflow declares only `recall`
- **THEN** the command fails, names the slot, and creates no run

#### Scenario: A slot that is named twice is refused
- **WHEN** the command line holds two flags for the slot `recall`
- **THEN** the command fails and creates no run

#### Scenario: An unknown project artifact is refused
- **WHEN** a person names a project artifact that has no revision, for a slot without `write`
- **THEN** the command fails, names the project artifact, and creates no run

#### Scenario: A run's own artifact is refused
- **WHEN** a person starts a run with `--slot recall=<run>/plan.md`
- **THEN** the command fails, says that a slot takes a project artifact, and creates no run

#### Scenario: An unknown revision is refused
- **WHEN** a person names revision 7 of a project artifact with two revisions
- **THEN** the command fails, names the revision, and creates no run

#### Scenario: A run with no flag has empty slots
- **WHEN** a person starts a run of a workflow that declares `recall`, with no flag
- **THEN** the run is created

### Requirement: A run records what each slot held

The run start record SHALL hold the project artifact, the revision and the digest of each filled slot. `loom status <run>` SHALL print one line for each filled slot, and no such line for a run with no filled slot.

#### Scenario: The status names what a slot held
- **WHEN** a run bound the slot `recall` to revision 2 of a project artifact
- **THEN** `loom status <run>` prints the slot, the project artifact, revision 2 and the digest

#### Scenario: A run with no filled slot prints no slot
- **WHEN** a run was started with no flag
- **THEN** `loom status <run>` prints no slot line

### Requirement: A name with no revision means the newest revision that counts

A flag with no revision SHALL bind the newest revision that counts. A revision counts when a person made it, or when the run that wrote it is delivered. A revision of a run that has not ended, or that ended in another way, SHALL NOT be bound by a flag with no revision. A flag with `@<revision>` SHALL bind that revision, whoever made it.

#### Scenario: The revision of a delivered run counts
- **WHEN** a delivered run wrote revision 3 of a project artifact, and a person starts a run with the name and no revision
- **THEN** the new run binds revision 3

#### Scenario: The revision of a run that waits at a gate does not count
- **WHEN** a run wrote revision 3 and waits at a gate, and a person starts another run with the name and no revision
- **THEN** the new run binds revision 2

#### Scenario: The revision of a run that ended in another way does not count
- **WHEN** a run wrote revision 3 and then ended as abandoned
- **THEN** a run that is started with the name and no revision binds revision 2

#### Scenario: A named revision is bound, whoever made it
- **WHEN** a run wrote revision 3 and waits at a gate, and a person starts a run with `@3`
- **THEN** the new run binds revision 3

#### Scenario: A name with no revision that counts is refused
- **WHEN** the only revision of a project artifact is from a run that has not ended, and the slot has no `write`
- **THEN** `loom start` with the name and no revision fails and creates no run

### Requirement: A run keeps the revision of its start

The kernel SHALL resolve each filled slot to one revision when the run is created. Every step of the run SHALL read that revision, also when a newer revision is added while the run goes on, and also when the run itself writes a revision.

#### Scenario: A newer revision does not reach a run that waits
- **WHEN** a run bound revision 2 and waits at a gate, and a person adds revision 3
- **THEN** the next step of that run still receives the content of revision 2

#### Scenario: Every step reads the same revision
- **WHEN** a run with a filled slot runs three steps
- **THEN** the bundle of each step names the same revision and the same digest

### Requirement: Every step receives the content of a filled slot

The bundle of every step SHALL hold a field `slots` when the run has a filled slot. For each filled slot the field SHALL hold the project artifact, the revision, the digest and the content. A run with no filled slot SHALL get a bundle with no such field. The kernel SHALL NOT read or check the content.

#### Scenario: The bundle holds the content of the slot
- **WHEN** a run that bound the slot `recall` launches a step
- **THEN** the bundle that the step receives holds, under `slots` and `recall`, the project artifact, the revision, the digest and the content of that revision

#### Scenario: A run with no slot gets the bundle of today
- **WHEN** a run with no filled slot launches a step
- **THEN** the bundle has no field `slots`

#### Scenario: The kernel passes content that it cannot read
- **WHEN** the bound revision holds text that is no JSON
- **THEN** the bundle holds that text unchanged

### Requirement: A step writes the next revision of a project artifact through a bound slot

An artifact in the envelope that names a slot in its field `slot` SHALL add the next revision of the project artifact that the run bound to that slot, and no revision of a run's own artifact. The slot SHALL be declared with `write`, and the run SHALL have bound it. An envelope that names any other slot SHALL NOT count as a valid envelope. `loom start` SHALL bind a slot with `write` to a project artifact that has no revision yet, and SHALL refuse that for a slot without `write`.

#### Scenario: A step writes the next revision
- **WHEN** a run bound a slot with `write` to a project artifact with two revisions, and a step returns an artifact that names the slot
- **THEN** the project artifact has a revision 3 with that run and that step as its maker, and with the why of the artifact

#### Scenario: The first write makes the project artifact
- **WHEN** a run bound a slot with `write` to a name with no revision, and a step returns an artifact that names the slot
- **THEN** the project artifact exists with revision 1

#### Scenario: A slot that is bound to a new name is empty for the step
- **WHEN** a run bound a slot with `write` to a name with no revision
- **THEN** the bundle names the project artifact for that slot, with no revision and no content

#### Scenario: Another run reads the revision only after the delivery
- **WHEN** a run wrote revision 3 through a slot and is then delivered
- **THEN** a run that is started with the name and no revision binds revision 3

#### Scenario: A slot without write fails the launch
- **WHEN** a step returns an artifact that names a slot that the workflow declares without `write`
- **THEN** the kernel counts a failed launch, the reason names the slot, and no revision is added

#### Scenario: A slot that the run did not bind fails the launch
- **WHEN** a step returns an artifact that names a slot with `write` for which the run has no flag
- **THEN** the kernel counts a failed launch, and no revision is added

#### Scenario: A new name for a slot without write is refused
- **WHEN** a person starts a run with a name that has no revision, for a slot without `write`
- **THEN** the command fails and creates no run

### Requirement: The deep-research workflow and the stub workflow declare the slot recall

The deep-research workflow and the stub workflow SHALL each declare the slot `recall` with a description, and without `write`.

#### Scenario: A run of the stub workflow takes the slot
- **WHEN** a person starts a run of the stub workflow on a local Dagger engine with `--slot recall=<project artifact>`
- **THEN** the run is created, and `loom status <run>` names the slot `recall`

#### Scenario: A run of the deep-research workflow takes the slot
- **WHEN** a person starts a run of the deep-research workflow on a local Dagger engine with `--slot recall=<project artifact>`
- **THEN** the run is created, and `loom status <run>` names the slot `recall`
