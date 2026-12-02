# choice-workflow Specification

## MODIFIED Requirements

### Requirement: The choice workflow declares one step, its answer and its slot

The workflow folder `workflows/choice/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `choice` with `"entry": "decide"`, one `agent` step `decide` pointing to `./modules/decide` with `"on": {"done": "deliver"}`, and no gate. The manifest SHALL declare `answer.json` with correctable field `choice` (`a`, `b`, `c`, `d`) and the slot `recall` with a description.

#### Scenario: A run of the choice workflow starts
- **WHEN** a person runs `loom start choice "<question>"` (or `loom start workflows/choice "<question>"`)
- **THEN** the run is created, and `loom status` shows it with the workflow `choice`

#### Scenario: The field of the letter is listed
- **WHEN** a person runs `loom feedback fields <run>` for a run of the choice workflow
- **THEN** the output names `answer.json` with the field `choice` and the values `a`, `b`, `c` and `d`

#### Scenario: A run binds the slot recall
- **WHEN** a person starts a run of the choice workflow with `--slot recall=<name>`, and a project artifact of that name has a revision that counts
- **THEN** the run is created, and `loom status <run>` names the slot `recall` with that artifact and its revision

### Requirement: The model answers through a tool with a schema

The role in `workflows/choice/modules/decide` SHALL expose `run(bundle)` and offer the model one tool, `answer(choice, reason)`, both required texts. The role SHALL hide `run` so the model sees no other function of the module. A run whose first answer passes the check SHALL cost one model call.

#### Scenario: The role offers the tool answer
- **WHEN** the role makes its conversation with the model
- **THEN** the conversation offers the functions of the module as tools, without `run`, and its record names the tool `answer`

#### Scenario: One model call is enough
- **WHEN** the first reply of the model calls `answer` with an offered letter and a reason
- **THEN** the model is asked once, and the step ends with the outcome `done`
