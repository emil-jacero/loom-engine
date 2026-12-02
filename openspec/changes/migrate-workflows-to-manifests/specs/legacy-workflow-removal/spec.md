# legacy-workflow-removal Specification

## ADDED Requirements

### Requirement: Deep research runs as a manifest folder split across three step modules

The repository SHALL hold `workflows/deep-research/workflow.json` (`loom.workflow/v1`) named `deep-research`, declaring `entry: "scope"`, `agent` steps `scope` (`./modules/scope`, `max_visits: 3`), `research` (`./modules/research`, secret `search_key: BRAVE_API_KEY`), and `write` (`./modules/write`), gate `plan` (`command` and `annotate` via `../../modules/plannotator`), slot `recall`, and feedback fields for `report.md`. Only `research` SHALL depend on `modules/tools`.

#### Scenario: deep-research passes loom check and starts as a manifest workflow
- **WHEN** a person runs `loom check deep-research` and `loom start deep-research "Why is the sky blue?"`
- **THEN** `loom check` exits 0, `loom start` creates the run with workflow `deep-research` at state `scope`, and no Dagger call occurs during start

#### Scenario: Each deep-research step runs as a standalone module exposing run
- **WHEN** integration tests launch `workflows/deep-research/modules/scope`, `research`, and `write` on a local Dagger engine with a stand-in model server
- **THEN** each module executes via `run`, only `research` binds `modules/tools`, and outputs and artifacts match the existing `deep-research` contract

### Requirement: Eval and end-to-end scripts target workflow folders

`eval/choice.py` SHALL start `workflows/choice`, `eval/cve.py` SHALL start `workflows/cve`, and `eval/loom_arm.py` SHALL check clean git status under `workflows/`, `modules/`, `cmd/`, and `internal/`. `test/restart.sh` and `test/stop.sh` SHALL pass against `workflows/stub`.

#### Scenario: Eval scripts build loom start commands for workflow folders
- **WHEN** `eval/test_choice.py` and `eval/test_cve.py` inspect the planned `loom start` arguments
- **THEN** `eval/choice.py` targets `workflows/choice` and `eval/cve.py` targets `workflows/cve`

#### Scenario: Restart and stop scripts pass on workflows/stub
- **WHEN** `sh test/restart.sh` and `sh test/stop.sh` run after `modules/stub` is removed
- **THEN** both scripts pass using `workflows/stub`

### Requirement: Legacy workflow() loading and monolithic workflow modules are removed

The kernel and CLI SHALL accept only `loom.workflow/v1` workflow folders holding `workflow.json`. Legacy `Runner.Workflow`, legacy array topology parsing, legacy `continue_on`/`jumps`/`function` dispatch, and `modules/{research,recall,choice,cve,stub}` SHALL be removed. Root `modules/` SHALL retain only shared capability modules (`tools`, `snapshot`, `plannotator`, and plain Python `role`).

#### Scenario: A folder without workflow.json is refused by loom start
- **WHEN** a person runs `loom start` on a Dagger module directory that has no `workflow.json`
- **THEN** `loom start` fails, says `workflow.json` is missing, and creates no run

#### Scenario: Legacy array topology JSON is refused
- **WHEN** manifest parsing receives a legacy JSON object whose `steps` is an array with no `"schema": "loom.workflow/v1"`
- **THEN** parsing fails and refuses the legacy format

#### Scenario: Every workflow folder in workflows/ passes loom check
- **WHEN** `sh scripts/check.sh` runs `loom check` on every folder under `workflows/`
- **THEN** `stub`, `choice`, `cve`, `recall`, and `deep-research` all pass
