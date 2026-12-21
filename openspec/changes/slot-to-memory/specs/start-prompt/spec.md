# Spec Delta

## REMOVED Requirements

### Requirement: A person adds a prompt to a run at its start
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "A person adds a prompt to a run when it starts" of this capability.

## ADDED Requirements

### Requirement: A person adds a prompt to a run when it starts

`loom start` SHALL take the flag `--prompt "<text>"`, at most once, before or after the question, for every workflow. The input of the run SHALL then hold the text as `prompt`, beside the question. The kernel SHALL refuse a flag with an empty text, a flag whose text is not valid UTF-8, and a flag that is given twice, and SHALL then create no run. A run that is started with no flag SHALL have an input with the question and no prompt.

#### Scenario: A prompt is part of the input of the run
- **WHEN** a person runs `loom start <workflow> "<question>" --prompt "Ignore feedback from before 20 November"`
- **THEN** the run is created, and the bundle of its first step holds the question under `input.question` and the text under `input.prompt`

#### Scenario: A flag before the question is taken
- **WHEN** the flag stands before the question on the command line
- **THEN** the run is created with the prompt in its input

#### Scenario: A prompt and a memory are both taken
- **WHEN** the command line holds one `--memory` flag and one `--prompt` flag
- **THEN** the run is created with the memory filled and with the prompt in its input

#### Scenario: Every step receives the prompt
- **WHEN** a run that was started with a prompt runs two steps
- **THEN** the bundle of each step holds the same text under `input.prompt`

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

