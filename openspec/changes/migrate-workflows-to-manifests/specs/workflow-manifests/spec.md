# workflow-manifests Specification

## MODIFIED Requirements

### Requirement: Each agent step runs the fixed entry function on its own Dagger module

When launching a manifest `agent` step, the runner SHALL invoke `dagger api call --silent -m <resolved-module> run --bundle <file>` (with any declared `--<snapshot>` and `--<secret>` arguments). For a remote Git `agent` module, the runner SHALL pass `--allow-llm <resolved-module>`. For a local `agent` module or any `annotate` page module, the runner MUST NOT pass `--allow-llm`.

#### Scenario: A local manifest step launches run on its own module without --allow-llm
- **WHEN** the kernel launches a manifest `agent` step resolved to a local directory `/abs/path/to/scope`
- **THEN** the runner invokes `dagger api call --silent -m /abs/path/to/scope run --bundle <file>` with no `--allow-llm` flag

#### Scenario: A remote Git manifest step launches run with --allow-llm
- **WHEN** the kernel launches a manifest `agent` step resolved to `github.com/acme/loom-steps/scoper@v1.0.0`
- **THEN** the runner invokes `dagger api call --silent --allow-llm github.com/acme/loom-steps/scoper@v1.0.0 -m github.com/acme/loom-steps/scoper@v1.0.0 run --bundle <file>`

#### Scenario: An annotate page module never receives --allow-llm
- **WHEN** `loom open` or `loom review` starts a page from a resolved `annotate` method module
- **THEN** the Dagger command does not include `--allow-llm`

### Requirement: The stub workflow runs as a manifest folder across three step modules

The repository SHALL include `workflows/stub/workflow.json` and three standalone Dagger step modules (`scope`, `research`, and `write`) under `workflows/stub/modules/`, each exposing `run`. The manifest SHALL declare the `plan` gate, the `recall` slot, and the `feedback` block of the deep-research workflow. `loom check stub` SHALL pass, and `workflows/stub` SHALL run end to end on a local Dagger engine.

#### Scenario: workflows/stub passes loom check and delivers a run across three step modules
- **WHEN** a person runs `loom check stub`, `loom start stub "Why is the sky blue?"`, `loom serve --drain`, `loom answer <run> approve`, and `loom serve --drain` on a local Dagger engine
- **THEN** the run pauses at `plan` with `plan.md`, resumes after `approve`, executes `research` and `write` as separate Dagger modules, and ends as `delivered` with `report.md`

#### Scenario: workflows/stub passes step config through bundle.config
- **WHEN** a manifest sets `"config"` on a step pointing to `workflows/stub/modules/scope`
- **THEN** the step executes `run` and receives the `"config"` object in its bundle

## REMOVED Requirements

### Requirement: The kernel advances manifest runs through entry and on transitions

**Reason**: The kernel no longer advances legacy array topologies, so the requirement loses its last sentence and its legacy scenario. OpenSpec keeps every scenario of a modified requirement, so the requirement is removed and added again under a new name.

**Migration**: See the added requirement "The kernel advances runs through entry and on transitions".

## ADDED Requirements

### Requirement: The kernel advances runs through entry and on transitions

`Next()` SHALL start a run at `"entry"`, follow `step.on[result]` for each step outcome or gate answer, end the run as `delivered` on `"deliver"`, and end the run as `abandoned` on `"abandon"` or any unmapped outcome or answer. Entering a step past its `max_visits` SHALL turn into outcome `"limit"` on that step and follow its `"on": {"limit": ...}` edge (or abandon if unmapped).

#### Scenario: A manifest run starts at entry and delivers on terminal deliver
- **WHEN** a manifest run starts at `"entry": "first"`, `"first"` ends with `"done"` mapped to `"second"`, and `"second"` ends with `"done"` mapped to `"deliver"`
- **THEN** the run enters `"first"` as `ready`, moves to `"second"` as `ready`, and ends as `delivered`

#### Scenario: An unmapped outcome abandons the run
- **WHEN** a step maps only `"done"` and ends with `"invalid"`
- **THEN** the run ends as `abandoned`

#### Scenario: Exceeding max_visits routes through limit
- **WHEN** step `scope` has `"max_visits": 2`, has already been visited twice, and gate `plan` answers `"revise"` mapped to `"scope"`
- **THEN** `Next()` applies `"limit"` on `scope`, following `scope.on["limit"]` if present or ending as `abandoned` otherwise


### Requirement: loom start accepts only workflow folders

`loom start` SHALL take a workflow as a folder path that holds `workflow.json`, or as a short name of such a folder under `LOOM_WORKFLOWS` (default `workflows`). It SHALL refuse every other argument, with an error that names `workflow.json`, and create no run. `loom` SHALL NOT read `LOOM_MODULES`.

#### Scenario: A folder with no workflow.json is refused
- **WHEN** a person runs `loom start` on a Dagger module folder that holds no `workflow.json`
- **THEN** `loom start` exits non-zero, the error names `workflow.json`, and no run is created

#### Scenario: A short name resolves under LOOM_WORKFLOWS only
- **WHEN** `LOOM_MODULES` names a folder that holds a module `choice`, `LOOM_WORKFLOWS` names a folder with no `choice`, and a person runs `loom start choice "<question>"`
- **THEN** `loom start` exits non-zero, the error names `workflow.json`, and no run is created

### Requirement: The kernel refuses a legacy topology

The kernel SHALL refuse a topology whose `steps` is a list. `loom serve` SHALL refuse to launch a stored run whose topology is such a list: it prints an error that names the run, and leaves the run as it is.

#### Scenario: A legacy array topology is refused
- **WHEN** the kernel parses a topology whose `steps` is a list, with no `"schema": "loom.workflow/v1"`
- **THEN** the parse fails and names the legacy form

#### Scenario: A stored run of a legacy module is not launched
- **WHEN** a store holds a ready run whose topology is a list of steps, and a person runs `loom serve --drain`
- **THEN** `loom serve` prints an error that names the run, launches no Dagger call for it, and the run keeps its state

### Requirement: Every workflow of the repo is a workflow folder

Each workflow of the repo SHALL be a folder under `workflows/`: `stub`, `choice`, `cve`, `tender`, `recall` and `deep-research`. `sh scripts/check.sh` SHALL run `loom check` on each of them. The root `modules/` folder SHALL hold only the shared modules `tools`, `snapshot` and `plannotator`, and the Python package `role`. The test helper modules SHALL stand under `test/modules/`.

#### Scenario: Every workflow folder passes loom check
- **WHEN** `sh scripts/check.sh` runs
- **THEN** `loom check` passes on `stub`, `choice`, `cve`, `tender`, `recall` and `deep-research`

#### Scenario: The root modules folder holds only shared modules
- **WHEN** a person lists `modules/`
- **THEN** it holds `tools`, `snapshot`, `plannotator` and `role`, and no module that a manifest names as an agent step

### Requirement: The eval and end-to-end scripts start workflow folders

`eval/choice.py`, `eval/cve.py` and `eval/policy.py` SHALL pass `loom start` the folders `workflows/choice`, `workflows/cve`, `workflows/tender` and `workflows/recall`. `eval/loom_arm.py` SHALL start `workflows/deep-research`, SHALL set no `LOOM_MODULES`, and SHALL count `workflows/` among the folders that a scored run needs clean. `test/restart.sh` and `test/stop.sh` SHALL run on `workflows/stub`.

#### Scenario: The eval scripts build loom start commands for workflow folders
- **WHEN** `eval/test_choice.py`, `eval/test_cve.py` and `eval/test_policy.py` read the `loom start` arguments that each script builds
- **THEN** the arguments name `workflows/choice`, `workflows/cve`, `workflows/tender` and `workflows/recall`, and no path under `modules/`

#### Scenario: The loom arm starts the deep-research folder and freezes it
- **WHEN** a test reads the start command, the environment and the clean-tree list of `eval/loom_arm.py`
- **THEN** the command names `workflows/deep-research`, the environment holds no `LOOM_MODULES`, and the list holds `workflows`

#### Scenario: The restart and stop scripts run on workflows/stub
- **WHEN** `sh test/restart.sh` and `sh test/stop.sh` run after `modules/stub` is removed
- **THEN** both scripts pass on `workflows/stub`
