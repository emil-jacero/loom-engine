# visit-digest Specification

## Purpose

How Loom says what a visit of a step was made from, so that a person or a program can tell whether two visits, also of two runs, had the same step, the same code and the same things to work with.

## Requirements

### Requirement: The start record of a step holds the digest of the visit

Each record `loom.step.start` SHALL hold under `made_from` a digest of what the workflow declares about the step, one of its code, the number of the visit, and one for each thing that the step took in, by its source. Its `digest` SHALL be the SHA-256 of that record as JSON. Neither SHALL name the run. A grant that reads a value of a memory SHALL count with that value. Where the run goes next, how often it may come back and the place of a folder on this computer SHALL NOT count.

#### Scenario: The same run twice
- **WHEN** two runs of one workflow start with the same question, and each step gives the same things
- **THEN** each step of the second run has the digest that it has in the first one

#### Scenario: Two equal passes of a loop
- **WHEN** a loop comes back to a step, and the step takes in the same things as before
- **THEN** the two visits have two digests, and only the number of the visit differs

#### Scenario: A reader sees what differs
- **WHEN** a step of a second run takes in another plan than in the first
- **THEN** the digests differ, and under `made_from` only the entry of the plan does

#### Scenario: The same step for another repo
- **WHEN** a grant of a step reads the repo from a memory, and the memory of a second run names another repo
- **THEN** the digest of the step differs under `made_from`

### Requirement: The code of a step counts as it is at the launch

The digest of the code SHALL cover the module of the step, the local packages that it names and every module that it calls through a generated client. For a module that is not on this computer it SHALL be the one of its reference, and for a workflow step the one of its inner workflow with the code of every step inside. When the code cannot be read, the visit SHALL have no digest, and the record SHALL still hold the other parts.

#### Scenario: A module that the step calls has changed
- **WHEN** a person changes `modules/tools` between two runs, and the module of the step calls it
- **THEN** the step has another digest in the second run

### Requirement: The answer of a person counts with its time

An answer that a step takes in SHALL count with the time at which it was given. The answer that Loom writes at a gate that is switched off SHALL count without a time.

#### Scenario: The same words an hour later
- **WHEN** a person gives the same answer in two runs, an hour apart
- **THEN** a step that takes the answer has two digests, and a step that does not take it has one

#### Scenario: A gate that is switched off
- **WHEN** two runs pass a gate that is switched off
- **THEN** a step that takes its answer has the same digest in both
