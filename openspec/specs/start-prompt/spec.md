# start-prompt Specification

## Purpose

How a person adds a text of their own to a run when it starts, beside the question, and where a step finds that text.

## Requirements

### Requirement: The kernel passes the prompt and does not read it

The kernel SHALL pass the text of a prompt unchanged to every step that takes the input `prompt`. It SHALL NOT read the text, and the text SHALL NOT change which workflow a run learns from.

#### Scenario: The text reaches a step unchanged
- **WHEN** the text of a prompt holds a line break and a quotation mark
- **THEN** the bundle of the step holds the same text, character for character

#### Scenario: A prompt does not name the workflow to learn from
- **WHEN** a person starts a run of a workflow with a snapshot with a question that names no workflow, and with a prompt that holds the name of a workflow that has a run
- **THEN** the command fails and creates no run

### Requirement: A person adds a prompt to a run when it starts

`loom start` SHALL take the flag `--prompt "<text>"`, at most once, before or after the question, for every workflow. The input of the run SHALL then hold the text as `prompt`, beside the question. The kernel SHALL refuse a flag with an empty text, a flag whose text is not valid UTF-8, and a flag that is given twice, and SHALL then create no run. A run that is started with no flag SHALL have an input with the question and no prompt.

#### Scenario: A prompt is part of the input of the run
- **WHEN** a person runs `loom start <workflow> "<question>" --prompt "Ignore feedback from before 20 November"`
- **THEN** the run is created, and the input of the run holds the question as `question` and the text as `prompt`

#### Scenario: A flag before the question is taken
- **WHEN** the flag stands before the question on the command line
- **THEN** the run is created with the prompt in its input

#### Scenario: A prompt and a memory are both taken
- **WHEN** the command line holds one `--memory` flag and one `--prompt` flag
- **THEN** the run is created with the memory filled and with the prompt in its input

#### Scenario: Every step that takes the prompt receives it
- **WHEN** a run that was started with a prompt runs two steps that take the input `prompt`, and a third that does not
- **THEN** the bundle of the first two holds the same text under `input.prompt`, and the bundle of the third holds no prompt

#### Scenario: A run with no flag has no prompt
- **WHEN** a person starts a run with no `--prompt` flag
- **THEN** the input in the bundle holds the question and no field `prompt`

#### Scenario: An empty prompt is refused
- **WHEN** a person gives `--prompt ""`, or a text that holds only spaces
- **THEN** the command fails, names the flag, and creates no run

#### Scenario: A second prompt is refused
- **WHEN** the command line holds two `--prompt` flags
- **THEN** the command fails and creates no run

#### Scenario: A prompt that is not valid UTF-8 is refused
- **WHEN** a person gives a `--prompt` whose text holds a byte that is not valid UTF-8
- **THEN** the command fails, names the flag, and creates no run
