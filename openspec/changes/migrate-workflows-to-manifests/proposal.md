# Proposal


## After the merge with main

On 2026-12-13, during verify, main removed the choice workflow, the eval scripts under `eval/`, and the specs `choice-workflow`, `choice-scoring`, `cve-cases`, `cve-scoring`, `policy-*` and `recall-test` (commit bd294e5). The owner chose to merge main into this branch and take every removal. So the change no longer moves `choice`, no longer points eval scripts at the folders, and carries no delta for `choice-workflow` or `policy-rounds`. The requirement on the scripts keeps only the end-to-end scripts. The rest of the change stands as built.

## Why

Milestone 3 of `docs/roadmap.md` makes every workflow a folder with a `loom.workflow/v1` manifest whose steps are standalone Dagger modules (ADR 0018, ADR 0019). The first change, `add-workflow-manifests`, built the manifest engine, `loom check` and `workflows/stub/`, and it kept legacy `workflow()` loading so that the old modules still run. Five workflows still live as single Python modules under `modules/`: `choice`, `cve`, `tender`, `recall` and `deep-research` (in `modules/research`). This change moves them into workflow folders and removes the legacy path, which ends milestone 3.

## What Changes

- **Move `choice`, `cve` and `tender` to workflow folders.** Each gets `workflows/<name>/workflow.json` and one step module (`decide`, `rate`, `sort`) that exposes `run` and hides it from the model. The manifests keep the names `choice`, `cve-severity` and `tender-sort`, so stored runs and lessons still match.
- **Move `recall` to `workflows/recall/`,** with the step module `distill`, its six reply tools and its snapshot client.
- **Split `deep-research` into three step modules,** `scope`, `research` and `write`, under `workflows/deep-research/`. Only `research` depends on `modules/tools`.
- **Move the stub test helpers** (`page`, `read_snapshot`, `probe`) to `test/modules/`.
- **Point the eval scripts and the end-to-end scripts at the folders:** `eval/choice.py`, `eval/cve.py`, `eval/policy.py`, `eval/loom_arm.py`, `test/restart.sh` and `test/stop.sh`.
- **BREAKING: remove legacy loading.** `loom start` takes only a workflow folder. `loom` no longer reads `LOOM_MODULES`. The kernel refuses a topology whose steps are a list, and `loom serve` does not launch a stored run of that form. The modules `modules/{research,recall,choice,cve,tender,stub}` are deleted.
- **Correct the specs** whose scenarios start with a module that returns a topology, and the specs that name module paths.
- **Update the repo tooling and docs:** `dagger.toml`, `scripts/test.sh`, the test file patterns in `i2c.yaml`, `README.md`, `AGENTS.md`, `docs/commits.md` and the records of milestone 3.

Out of scope:

- Changing any prompt, check, model or pass mark of a workflow. The move keeps their behaviour.
- The step kinds `process` and `workflow` (milestone 5).
- A generic agent module shared by several workflows (ADR 0019 promotes one only when two workflows share it).
- OCI distribution or offline bundles of workflow folders.
- Real model calls or paid eval passes.

## User stories

- As a workflow author, I want every workflow to be a folder with a `workflow.json`, so that all workflows use one format.
- As a workflow author, I want the steps of `deep-research` to be separate modules, so that only `research` pulls in web search and fetch.
- As the owner, I want `loom check` in `scripts/check.sh` to cover every workflow, so that a broken manifest fails before a commit.
- As the owner, I want the eval scripts to start the workflow folders, so that later eval passes run on the new layout.
- As a maintainer, I want legacy `workflow()` loading gone, so that the kernel has one path to keep.

## Capabilities

### New Capabilities

- `deep-research-workflow`: the deep-research workflow as a folder with three step modules.

### Modified Capabilities

- `workflow-manifests`: legacy topologies and `workflow()` runs stop working; `loom start` takes only folders; every workflow of the repo is a folder; the eval and end-to-end scripts start folders.
- `cve-workflow`, `tender-workflow`, `recall-workflow`: each workflow is declared by its folder and its step module.
- `review-pages`, `snapshots`: the test helpers live in `test/modules/`; a snapshot block is declared by a manifest.
- `feedback-fields`, `workflow-slots`, `gate-methods`: their blocks are declared by a manifest.

## Impact

- Code: `internal/kernel` (topology parsing, `Next`, the Dagger runner), `cmd/loom` (`start`, `serve`, `open`, `review`), every workflow module, `eval/`, `test/`.
- Contracts: the `loom start` argument, the `LOOM_MODULES` variable and the legacy topology format end. This is a breaking change.
- No new dependency.
