# step-contract Specification

## Purpose

How a step of a workflow says what it takes in and what it gives out, and how the kernel holds it to that: `loom check` finds a name that nothing gives, the bundle holds only what is taken, and an envelope hands over only what is declared.

## Requirements

### Requirement: A step declares what it takes in

An agent step SHALL name what it gets in the list `takes`. Each entry SHALL name exactly one source: an `input` of the run, a `memory`, the `answer` of a gate, or a `step` with the `name` of a thing that it gives. The kernel SHALL refuse an entry whose source does not exist or can never run before the step, and the error SHALL name the step and the wrong name. A gate SHALL have no `takes`.

#### Scenario: A workflow that takes what is given passes
- **WHEN** the step `write` takes the answer of the gate `plan` and the `findings` of the step `research`, and `research` gives `findings`
- **THEN** `loom check` exits with 0

#### Scenario: A misspelled name is refused
- **WHEN** the step `write` takes `findngs` of the step `research`, which gives `findings`
- **THEN** `loom check` exits non-zero, and the error names the step `write`, the name `findngs` and what `research` gives

#### Scenario: A source that does not exist is refused
- **WHEN** a step takes an input other than `question` and `prompt`, a memory that is not declared, the answer of a step that is no gate, or a thing of an unknown step
- **THEN** `loom check` exits non-zero, and the error names the step and the source

#### Scenario: A step that never runs before is refused
- **WHEN** the step `research` takes `report.md` of the step `write`, and no path leads from `write` to `research`
- **THEN** `loom check` exits non-zero and names both steps

#### Scenario: A step takes from its own earlier visit
- **WHEN** the step `scope` takes its own `angles`, and the gate `plan` can send the run back to `scope`
- **THEN** `loom check` exits with 0

### Requirement: A step declares what it gives out

An agent step SHALL name what it hands over in the list `gives`. Each entry SHALL have a `name` and a `media_type`, and MAY have a `kind`. A name MAY end in `/*` for every name below that folder, and a media type MAY be `<type>/*` or `*/*`. The kernel SHALL refuse an entry that breaks a rule and a name that stands twice, and name the step and the entry. A gate SHALL have no `gives`.

#### Scenario: An entry with no media type is refused
- **WHEN** an entry of `gives` has a name and no `media_type`
- **THEN** `loom check` exits non-zero and names the step and the entry

#### Scenario: A folder of names is taken
- **WHEN** the step `research` gives `sources/*` with the media type `*/*`
- **THEN** `loom check` exits with 0

### Requirement: The bundle holds only what the step takes

The bundle of a step that declares `takes` SHALL hold what the entries name, and nothing else of the run. A taken input SHALL stand under `input`, a memory under `memory`, a member of the output of a step under `outputs.<step>.<name>`, and a file of a step under `files.<step>.<name>` with its media type and its text. The answer of each taken gate SHALL stand under `answers.<gate>`, and the newest of them also under `answer`.

#### Scenario: A thing that the step does not name is not in its bundle
- **WHEN** the step `write` takes the answer of `plan` and the `findings` of `research`, and the step `scope` gave `angles`
- **THEN** the bundle of `write` holds the answer and the findings, and neither the angles nor the question

#### Scenario: A step takes a file of an earlier step
- **WHEN** a step takes `plan.md` of the step `scope`
- **THEN** its bundle holds the media type and the text of the file under `files.scope` and `plan.md`

#### Scenario: A step takes the answers of two gates
- **WHEN** a step takes the answers of the gates `a` and `b`, and `b` was answered last
- **THEN** `answers` holds both, and `answer` holds the one of `b`

### Requirement: A take reads the last visit that ended as done

A thing of a step SHALL come from the last visit of that step that ended as `done`. A thing that is not there when the step starts SHALL be left out of the bundle, and the launch SHALL go on.

#### Scenario: Nothing is there yet
- **WHEN** the step `scope` takes the answer of `plan` and its own `angles`, and it runs for the first time
- **THEN** its bundle holds no answer and no angles, and the step is launched

#### Scenario: A later visit left a thing out
- **WHEN** a step gave `note` in its first visit and not in its second one
- **THEN** a step that takes `note` gets none

### Requirement: A run from before the declarations goes on

A stored run whose steps have no `takes` SHALL be answered, launched and ended as before. Its steps SHALL get the whole input, the last output of each step that ended as `done`, the last answer at a gate and each bound memory, and MAY hand over anything.

#### Scenario: A run that waited at a gate is answered
- **WHEN** a store holds a run that waits at a gate and that was started before steps declared anything, and a person answers it
- **THEN** the next steps get the bundle of before, and the run is delivered
