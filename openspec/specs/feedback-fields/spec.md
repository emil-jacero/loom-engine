# feedback-fields Specification

## Purpose

How a workflow declares what a person can rate and correct on its artifacts, and how a person sees those fields for one run.

## Requirements

### Requirement: A workflow declares its feedback fields in the topology

The topology SHALL take an optional `feedback` block. The block names the scopes of the workflow, each with a description that says what the scope means. For each artifact name it names the ratings, each with a scale and a pass mark or as thumbs, and the items and fields that a person can correct, each field with its allowed values. The kernel MUST refuse a topology whose `feedback` block is not well formed, when the run starts.

#### Scenario: A well-formed block starts a run
- **WHEN** a workflow manifest declares a `feedback` block that names scopes with their descriptions, a rating with a scale of 1 to 5 and a pass mark of 4, and a thumbs rating
- **THEN** `loom start` creates the run

#### Scenario: A scope with no description is refused
- **WHEN** the `feedback` block names the scope `sources` with an empty description
- **THEN** `loom start` fails, names the scope, and creates no run

#### Scenario: A pass mark outside its scale is refused
- **WHEN** a rating declares a scale of 1 to 5 and a pass mark of 7
- **THEN** `loom start` fails, names the rating, and creates no run

#### Scenario: A rating that is neither a scale nor thumbs is refused
- **WHEN** a rating declares the value `stars`
- **THEN** `loom start` fails, names the rating, and creates no run

#### Scenario: A correctable field with no allowed value is refused
- **WHEN** an artifact declares a field that a person can correct, with an empty list of allowed values
- **THEN** `loom start` fails, names the field, and creates no run

#### Scenario: A topology with no block still starts
- **WHEN** a workflow manifest declares no `feedback` block
- **THEN** `loom start` creates the run

### Requirement: A run is checked by the fields that it started with

The kernel SHALL check a feedback record against the topology that the run holds, not against the workflow manifest as it is now.

#### Scenario: A later change to the module does not reach an old run
- **WHEN** a run started while its workflow declared the rating `overall`, and the workflow manifest no longer declares it
- **THEN** a rating of `overall` on that run's artifact is accepted

### Requirement: A person sees the feedback fields of a run

`loom feedback fields <run>` SHALL print the scopes of the run, each with its description, and for each artifact name its ratings with their scale and pass mark, and its correctable fields with their allowed values.

#### Scenario: The fields of a run are listed
- **WHEN** a person runs `loom feedback fields` on a run whose topology declares the scopes `sources`, `style` and `coverage`, and the rating `overall` from 1 to 5 with pass mark 4 for `report.md`
- **THEN** the output names the three scopes, each with its description, and names `overall` with its scale and its pass mark under `report.md`

#### Scenario: A run with no declared fields says so
- **WHEN** a person runs `loom feedback fields` on a run whose topology has no `feedback` block
- **THEN** the output says that the workflow declares no feedback fields

#### Scenario: An unknown run is refused
- **WHEN** a person runs `loom feedback fields` with a run id that does not exist
- **THEN** the command fails and names the run

### Requirement: The deep-research workflow declares its feedback fields

The deep-research workflow and the stub workflow SHALL declare the scopes `sources`, `style` and `coverage`, each with a description. For `report.md` they SHALL declare the rating `overall`, from 1 to 5 with pass mark 4, and the thumbs rating `useful`.

#### Scenario: A run of the stub workflow lists its fields
- **WHEN** a person starts a run of the stub workflow and runs `loom feedback fields` on it
- **THEN** the output names the scopes `sources`, `style` and `coverage`, and the ratings `overall` and `useful` under `report.md`

#### Scenario: A run of the deep-research workflow lists its fields
- **WHEN** a person starts a run of the deep-research workflow and runs `loom feedback fields` on it
- **THEN** the output names the scopes `sources`, `style` and `coverage`, and the ratings `overall` and `useful` under `report.md`
