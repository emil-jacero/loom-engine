# Spec Delta

## REMOVED Requirements

### Requirement: The tender workflow declares one step, its bin and its slot
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "The tender workflow declares one step, its bin and its memory" of this capability.

### Requirement: The agent reads the texts of the lessons
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "The agent reads the texts of the lessons in its memory" of this capability.

## ADDED Requirements

### Requirement: The tender workflow declares one step, its bin and its memory

The workflow folder `workflows/tender/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `tender-sort`, with `"entry": "sort"`, one `agent` step `sort` on the module `./modules/sort` with `"on": {"done": "deliver"}`, and no gate. The manifest SHALL declare the artifact `bin.json` with one field, `bin`, that a person corrects to one of the values `alder`, `birch`, `cedar` and `maple`. It SHALL declare the memory `recall` with a description.

#### Scenario: A run of the tender workflow starts
- **WHEN** a person runs `loom start workflows/tender "<question>"` (or `loom start tender "<question>"`) on a local Dagger engine
- **THEN** the run is created, and `loom status` shows it with the workflow `tender-sort`

#### Scenario: The field of the bin is listed
- **WHEN** a person runs `loom feedback fields <run>` for a run of the tender workflow
- **THEN** the output names `bin.json` with the field `bin` and the values `alder`, `birch`, `cedar` and `maple`

#### Scenario: A run binds the memory recall
- **WHEN** a person starts a run of the tender workflow with `--memory recall=<name>`, and a project artifact of that name has a revision that counts
- **THEN** the run is created, and `loom status <run>` names the memory `recall` with that artifact and its revision

### Requirement: The agent reads the texts of the lessons in its memory

When the run bound the memory `recall`, the prompt SHALL hold the text of each lesson of the bound revision, after the notice. With no bound memory, the prompt SHALL hold no part for lessons. Memory content that the agent cannot read SHALL end the step as `invalid` with no model call.

#### Scenario: The lessons stand in the prompt
- **WHEN** the bundle of the step holds the memory `recall` with two lessons
- **THEN** the prompt holds the text of both lessons, after the notice

#### Scenario: A run with no memory has no part for lessons
- **WHEN** the bundle of the step holds no memory
- **THEN** the prompt ends with the notice

#### Scenario: Lessons that are not JSON end the step as invalid
- **WHEN** the content of the memory `recall` is not JSON
- **THEN** the step ends as `invalid`, and the conversation holds no model call

