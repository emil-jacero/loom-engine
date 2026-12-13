# tender-workflow Specification

## MODIFIED Requirements

### Requirement: The tender workflow declares one step, its bin and its slot

The workflow folder `workflows/tender/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `tender-sort`, with `"entry": "sort"`, one `agent` step `sort` on the module `./modules/sort` with `"on": {"done": "deliver"}`, and no gate. The manifest SHALL declare the artifact `bin.json` with one field, `bin`, that a person corrects to one of the values `alder`, `birch`, `cedar` and `maple`. It SHALL declare the slot `recall` with a description.

#### Scenario: A run of the tender workflow starts
- **WHEN** a person runs `loom start workflows/tender "<question>"` (or `loom start tender "<question>"`) on a local Dagger engine
- **THEN** the run is created, and `loom status` shows it with the workflow `tender-sort`

#### Scenario: The field of the bin is listed
- **WHEN** a person runs `loom feedback fields <run>` for a run of the tender workflow
- **THEN** the output names `bin.json` with the field `bin` and the values `alder`, `birch`, `cedar` and `maple`

#### Scenario: A run binds the slot recall
- **WHEN** a person starts a run of the tender workflow with `--slot recall=<name>`, and a project artifact of that name has a revision that counts
- **THEN** the run is created, and `loom status <run>` names the slot `recall` with that artifact and its revision
