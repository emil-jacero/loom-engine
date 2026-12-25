# deep-research-workflow Specification

## Purpose

How the deep-research workflow is declared: a workflow folder whose manifest runs the steps `scope`, `research` and `write` on their own step modules, with the gate `plan`.

## Requirements

### Requirement: Deep research runs as a manifest folder split across three step modules

The repository SHALL hold `workflows/deep-research/workflow.json` named `deep-research`, with the agent steps `scope`, `research` and `write` on their own step modules, the gate `plan`, the memory `recall` and the feedback block of `report.md`, as the topology of `modules/research` declared them. Each step module SHALL expose `run`, and only `research` SHALL depend on `modules/tools`. The prompts, checks and artifacts of each step SHALL stay as `modules/research` made them. The gate `plan` SHALL ask with the thing `asks` of `scope`, whose text holds the question of the run, the number of angles and what each answer does.

#### Scenario: deep-research passes loom check and starts as a manifest workflow
- **WHEN** a person runs `loom check deep-research` and `loom start deep-research "Why is the sky blue?"`
- **THEN** `loom check` exits 0, and `loom start` creates the run with the workflow `deep-research` at the state `scope`, with no Dagger call during the start

#### Scenario: The gate plan says what it asks
- **WHEN** a run waits at `plan`
- **THEN** `GET /api/gates` gives the title `Is this research plan right?`, and a text that names the question of the run and says that `approve` starts the research, which costs money

#### Scenario: Each deep-research step runs as a standalone module exposing run
- **WHEN** the integration tests launch `workflows/deep-research/modules/scope`, `research` and `write` on a local Dagger engine with the stand-in for the model API
- **THEN** each module runs through `run`, only `research` binds `modules/tools`, and the outputs and artifacts are the ones that `modules/research` gave
