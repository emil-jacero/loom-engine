# workflow-slots Specification

## MODIFIED Requirements

### Requirement: A workflow declares its slots

The topology SHALL take an optional `slots` block. The block names the slots of the workflow, once for the whole workflow. Each slot has a description that says what it is for, and a slot is marked with `write` when a step of the workflow writes revisions through it. A slot name holds lowercase letters, digits and hyphens, starts with a letter or a digit, and has at most 64 characters. The kernel SHALL check the block when a run is started, and SHALL refuse a topology whose block is malformed.

#### Scenario: A workflow with a declared slot starts
- **WHEN** a workflow manifest declares a `slots` block that names the slot `recall` with a description
- **THEN** `loom start` creates the run

#### Scenario: A workflow with no slots block starts
- **WHEN** a workflow manifest declares no `slots` block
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
