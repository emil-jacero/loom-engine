# Spec Delta

## MODIFIED Requirements

### Requirement: A person starts a run of the recall workflow

The workflow folder `workflows/recall/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `recall`, declaring a snapshot, the memory `recall` with `write`, `"entry": "distill"`, and `agent` step `distill` pointing to `./modules/distill` with snapshot argument `folder`. The question names the workflow to learn from; the manifest SHALL name no workflow to learn from.

#### Scenario: A run starts with a new name for its lessons
- **WHEN** a person runs `loom start recall <workflow> --memory recall=<name>` (or `loom start workflows/recall ...`), a run of that workflow exists, and no project artifact has that name
- **THEN** the run is created, and `loom status <run>` shows the workflow `recall`, the state `distill`, the memory `recall` with that name and no revision, and the snapshot line with that workflow

### Requirement: The step ends before a model call when it cannot read the earlier lessons

When the step cannot read the revision that the run bound to the memory `recall`, it SHALL end with the outcome `invalid`, and with the error of the reader. It SHALL then call no model and return no artifact.

#### Scenario: Earlier lessons that are not JSON end the step as invalid
- **WHEN** the content of the memory `recall` is a text that is not JSON
- **THEN** the step ends with the outcome `invalid`, the error names the memory `recall`, and no model is asked

### Requirement: The step distill runs on a local Dagger engine

`loom` SHALL launch the step `distill` of the real module through Dagger, with the bundle and with the snapshot folder that the kernel wrote. The model SHALL be offered the three snapshot tools, the six reply tools and no other tool, and each snapshot tool SHALL read that folder.

#### Scenario: The model is offered the snapshot tools, the reply tools and no other
- **WHEN** the step `distill` of the real module is launched on a local Dagger engine, with the stand-in for the model API and a snapshot folder that the kernel wrote
- **THEN** each request to the model API names the model `claude-opus-5-5`, and lists the tools `files`, `read`, `search`, `keep`, `change`, `drop`, `newLesson`, `link` and `setAside` and no other tool, each reply tool with a schema that names its arguments

#### Scenario: Each tool reads the folder that the kernel wrote
- **WHEN** the stand-in calls `files`, then `read` with the path `snapshot.json`, then `search` with the id of a feedback record of the frozen file
- **THEN** the next requests hold a tool result that lists `snapshot.json`, a tool result with text of the frozen file, and a tool result that names a place in `snapshot.json`

#### Scenario: The step returns the draft
- **WHEN** the stand-in then replies with calls of the reply tools that deal with each new record of the frozen file
- **THEN** the step ends with the outcome `done`, and its envelope holds `lessons.json` with the memory `recall`, `review.md`, a why for each, and the conversation

## REMOVED Requirements

### Requirement: The step ends before a model call when the run bound no slot
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "The step ends before a model call when the run bound no memory" of this capability.

### Requirement: The step returns the lessons through the slot, and a review text
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "The step returns the lessons through the memory, and a review text" of this capability.

## ADDED Requirements

### Requirement: The step ends before a model call when the run bound no memory

When the run bound no project artifact to the memory `recall`, the step `distill` SHALL end with the outcome `invalid`, and with an error that names the flag `--memory recall=<project artifact>`. It SHALL then call no model and return no artifact.

#### Scenario: A run with no memory flag ends as invalid
- **WHEN** the bundle of the step holds no memory `recall`
- **THEN** the step ends with the outcome `invalid`, the error names the flag `--memory recall=<project artifact>`, no model is asked, and the envelope holds no artifact

### Requirement: The step returns the lessons through the memory, and a review text

A step that ends with the outcome `done` SHALL return two artifacts. `lessons.json` SHALL name the memory `recall` and hold the next revision of the recall artifact. `review.md` SHALL hold the review text of that draft, and SHALL name no memory. The envelope SHALL hold the conversation with the model.

#### Scenario: The envelope holds the two artifacts
- **WHEN** a reply passes the check
- **THEN** the envelope holds the artifact `lessons.json`, which names the memory `recall`, and the artifact `review.md`, which names no memory, and no other artifact

#### Scenario: The lessons are the next revision
- **WHEN** a reply keeps one earlier lesson and adds one new lesson
- **THEN** the content of `lessons.json` is a JSON object whose list `lessons` holds the kept lesson and the new lesson with its id

#### Scenario: The page of the gate finds the review text
- **WHEN** a step ends with the outcome `done`
- **THEN** the envelope holds an artifact with the name that the method `annotate` of the gate `review` names as its input

#### Scenario: The envelope holds the conversation
- **WHEN** a step ends after one reply of the model
- **THEN** the envelope holds one conversation, with the name of the model and its messages

