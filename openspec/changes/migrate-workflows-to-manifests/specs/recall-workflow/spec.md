# recall-workflow Specification

## MODIFIED Requirements

### Requirement: A person starts a run of the recall workflow

The workflow folder `workflows/recall/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `recall`, declaring a snapshot, the slot `recall` with `write`, `"entry": "distill"`, and `agent` step `distill` pointing to `./modules/distill` with snapshot argument `folder`. The question names the workflow to learn from; the manifest SHALL name no workflow to learn from.

#### Scenario: A run starts with a new name for its lessons
- **WHEN** a person runs `loom start recall <workflow> --slot recall=<name>` (or `loom start workflows/recall ...`), a run of that workflow exists, and no project artifact has that name
- **THEN** the run is created, and `loom status <run>` shows the workflow `recall`, the state `distill`, the slot `recall` with that name and no revision, and the snapshot line with that workflow

### Requirement: A person reviews the draft at a gate

`workflows/recall/workflow.json` SHALL route `distill` `"done"` to gate `review` with answers `approve` and `revise`, mapping `"approve"` to `"deliver"` and `"revise"` to `"distill"`. Gate `review` SHALL list `command` and an `annotate` method pointing to `../../modules/plannotator` with input `review.md` mapping `approve` to `approve` and `feedback` to `revise`.

#### Scenario: The gate has the answers approve and revise
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` declares the answers `approve` and `revise` and no other answer

#### Scenario: Approve delivers the run
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` maps `"approve"` to `"deliver"`

#### Scenario: Revise goes back to the step distill
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` maps `"revise"` to `"distill"`

#### Scenario: The gate lists the command line and a page that shows the review text
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` lists `command` and an `annotate` method pointing to `../../modules/plannotator` with input `review.md` mapping `approve` to `approve` and `feedback` to `revise`

### Requirement: A run writes at most three drafts

`workflows/recall/workflow.json` SHALL set `"max_visits": 3` on step `distill` so a run enters `distill` at most three times.

#### Scenario: The step distill has a limit of three visits
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** step `distill` holds `"max_visits": 3`

### Requirement: The reply of the distiller has a schema through the reply tools

The module `workflows/recall/modules/distill` SHALL expose `run(bundle, folder)` (hidden from the model) and six reply tools: `keep(lesson)`, `change(lesson, reason, observed, why, scope, text, expects)`, `drop(lesson, reason)`, `newLesson(observed, why, scope, records, text, expects, id)`, `link(record, lesson)` and `setAside(record, reason)`. `records` SHALL be a list of texts, and every other argument a text. Only `id` and the five texts of `change` after its reason SHALL be optional.

#### Scenario: The request holds the schema of each reply tool
- **WHEN** step `distill` of `workflows/recall` is launched on a local Dagger engine, with the stand-in for the model API
- **THEN** the request lists `change` with a schema that requires `lesson` and `reason` and no other argument, and `newLesson` with a schema in which `records` is a list of texts and `id` is not required
