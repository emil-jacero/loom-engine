# snapshots Specification

## MODIFIED Requirements

### Requirement: A workflow declares that it reads a snapshot

The topology SHALL take an optional `snapshot` block with a description. An agent step that reads the snapshot SHALL name, in its field `snapshot`, the argument of its function that takes the folder. An argument name holds lowercase letters, digits and underscores, starts with a letter, and has at most 64 characters. The kernel SHALL check the block and the field when a run is started, and SHALL refuse a topology that breaks a rule.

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

### Requirement: A real Dagger call hands the folder to a module function

`loom` SHALL hand the snapshot folder to `run` on a real step module through Dagger. The standalone test module `test/modules/read-snapshot` SHALL expose `run(bundle, records)` to read `snapshot.json` and return the workflow name and feedback record ids, calling no model.

#### Scenario: A function of the stub module reads the frozen file on a local Dagger engine
- **WHEN** a run with a snapshot that lists one feedback record launches a manifest step pointing to `test/modules/read-snapshot` on a local Dagger engine
- **THEN** the run is delivered, and the output of the step names the workflow and the id of that record
