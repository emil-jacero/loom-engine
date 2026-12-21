# Spec Delta

## MODIFIED Requirements

### Requirement: The stub workflow runs as a manifest folder across three step modules

The repository SHALL include `workflows/stub/workflow.json` and three standalone Dagger step modules (`scope`, `research`, and `write`) under `workflows/stub/modules/`, each exposing `run`. The manifest SHALL declare the `plan` gate, the `recall` memory, and the `feedback` block of the deep-research workflow. `loom check stub` SHALL pass, and `workflows/stub` SHALL run end to end on a local Dagger engine.

#### Scenario: workflows/stub passes loom check and delivers a run across three step modules
- **WHEN** a person runs `loom check stub`, `loom start stub "Why is the sky blue?"`, `loom serve --drain`, `loom answer <run> approve`, and `loom serve --drain` on a local Dagger engine
- **THEN** the run pauses at `plan` with `plan.md`, resumes after `approve`, executes `research` and `write` as separate Dagger modules, and ends as `delivered` with `report.md`

#### Scenario: workflows/stub passes step config through bundle.config
- **WHEN** a manifest sets `"config"` on a step pointing to `workflows/stub/modules/scope`
- **THEN** the step executes `run` and receives the `"config"` object in its bundle

