# step-contract Specification

## Purpose

How a step of a workflow says what it takes in and what it gives out, and how the kernel holds it to that: `loom check` finds a name that nothing gives, the bundle holds only what is taken, and an envelope hands over only what is declared.

## Requirements

### Requirement: A step declares what it takes in

An agent step of a manifest SHALL name what it gets in the list `takes`. Each entry SHALL name exactly one source: `{"input": "question"}` or `{"input": "prompt"}`, an input of the run; `{"memory": "<name>"}`, a declared memory; `{"answer": "<gate>"}`, the answer of a gate; or `{"step": "<step>", "name": "<name>"}`, a thing in the `gives` of an agent step. The kernel SHALL refuse a manifest with an entry that names a source that does not exist, or a step or a gate that can never run before the step that takes from it. The error SHALL name the step and the wrong name. A gate SHALL have no `takes`.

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

An agent step of a manifest SHALL name what it hands over in the list `gives`. Each entry SHALL have a `name` and a `media_type`, and MAY have a `kind`. A thing is a member of the `output` of the envelope, whose media type is `application/json`, or an entry of its `artifacts`. A name MAY end in `/*`, and then stands for every name below that folder. A media type MAY be `<type>/*` or `*/*`. The kernel SHALL refuse a manifest with an entry that breaks one of these rules, or with a name that stands twice in one list, and the error SHALL name the step and the entry. A gate SHALL have no `gives`.

#### Scenario: An entry with no media type is refused
- **WHEN** an entry of `gives` has a name and no `media_type`
- **THEN** `loom check` exits non-zero and names the step and the entry

#### Scenario: A folder of names is taken
- **WHEN** the step `research` gives `sources/*` with the media type `*/*`
- **THEN** `loom check` exits with 0
