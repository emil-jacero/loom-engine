# Proposal

## Why

Change 1 of milestone 3 (`add-workflow-manifests`) introduces the `loom.workflow/v1` JSON manifest, embedded CUE schema validation, per-step Dagger `run` dispatch, `loom check`, and `workflows/stub/`, while temporarily keeping legacy `workflow()` loading so existing workflow integration tests stay green. To finish milestone 3 (ADR 0018, ADR 0019), every remaining workflow on `main` (`choice`, `cve`, `recall`, and `deep-research`) must migrate into a publishable `workflows/<name>/` folder with standalone per-step Dagger modules exposing `run`, and the temporary legacy `workflow()` path and old monolithic workflow modules must be removed.

## What Changes

- **Migrate `choice` and `cve` to workflow folders.** Move `modules/choice` to `workflows/choice/` (`workflow.json` + `workflows/choice/modules/decide/` exposing `run` and hiding only `run` from model tools) and `modules/cve` to `workflows/cve/` (`workflow.json` + `workflows/cve/modules/rate/` exposing `run` and hiding only `run`). Update `eval/choice.py`, `eval/cve.py`, and their unit and integration tests to target `workflows/choice` and `workflows/cve`.
- **Migrate `recall` to a workflow folder.** Move `modules/recall` to `workflows/recall/` (`workflow.json` + `workflows/recall/modules/distill/` exposing `run`, hiding only `run`, keeping the six reply tools and `modules/snapshot` client, and pointing its `review` gate `annotate` method at `../../modules/plannotator`).
- **Migrate and split `deep-research` into three step modules.** Move `modules/research` into `workflows/deep-research/` (`workflow.json` + standalone `workflows/deep-research/modules/{scope,research,write}/`, each exposing `run`, isolating `modules/tools` to `research` alone, and sharing small pure-Python helpers cleanly). Update `eval/loom_arm.py` dirty-tree checks to include `workflows/`.
- **Relocate `stub` test helpers into standalone Dagger test modules.** Move `modules/stub`'s extra test functions (`page`, `read_snapshot`, `probe`) into standalone Dagger test helper modules under `test/modules/{stub-page,read-snapshot,probe}/` (with `read-snapshot` and `probe` exposing `run`, and `stub-page` exposing `annotate`).
- **BREAKING: Remove legacy `workflow()` loading, legacy array topologies, and old monolithic workflow modules.** Delete `modules/{research,recall,choice,cve,stub}/`, remove `Runner.Workflow` / `ParseTopology` legacy array parsing, legacy `ContinueOn`/`Jumps`/`Function` branches in `Next()` and `Dagger.Launch`, and legacy fallback in `cmd/loom/main.go`, `open.go`, and `review.go`. `loom start` accepts only workflow folders holding `workflow.json`.
- **Update repo tooling and docs.** Update `dagger.toml`, `scripts/test.sh`, `openspec/config.yaml` (`Test files:` pattern for `workflows/*/modules/*/tests/test_*.py`), `test/restart.sh`, `test/stop.sh`, `README.md`, `AGENTS.md`, and `docs/commits.md`.

Out of scope:

- Building `add-workflow-manifests` itself (this change builds after `add-workflow-manifests` merges to `main`).
- Executing `process` steps or nested `workflow` / child runs (milestone 4).
- Extracting generic config-driven agent modules (ADR 0019 promotes an agent to root `modules/` only once two workflows share identical logic).
- OCI distribution, offline workflow bundling, or typed workflow builders.
- Real model calls or paid eval passes.

## User stories

- As a workflow author, I want `deep-research`, `recall`, `choice`, and `cve` to live in `workflows/<name>/` folders with hand-written `workflow.json` manifests, so that every workflow uses one consistent modular format.
- As a workflow author, I want `deep-research`'s `scope`, `research`, and `write` steps to be separate Dagger modules, so that only `research` pulls in web search and fetch tools.
- As an operator, I want `loom check` in `scripts/check.sh` to validate every real workflow in the repository, so that broken manifests fail before commit.
- As a developer running eval passes, I want `eval/choice.py`, `eval/cve.py`, and `eval/loom_arm.py` to run against `workflows/*`, so that milestone 2 and 3 eval workflows work with the new layout.
- As a maintainer, I want legacy `workflow()` loading and monolithic `modules/{research,recall,choice,cve,stub}` removed, so that the kernel has only one manifest path to maintain.

## Capabilities

### New Capabilities

- `legacy-workflow-removal`: Complete migration of `deep-research` into `workflows/deep-research/` (split into `scope`, `research`, and `write` step modules), relocation of test helper modules under `test/modules/`, update of eval scripts and end-to-end scripts, and breaking removal of legacy `workflow()` module loading, legacy array topologies, and monolithic `modules/{research,recall,choice,cve,stub}`.

### Modified Capabilities

- `choice-workflow`: Moves from `modules/choice` returning a topology via `workflow()` to `workflows/choice/workflow.json` and `workflows/choice/modules/decide` exposing `run` (hiding only `run` from model tools).
- `cve-workflow`: Moves from `modules/cve` returning a topology via `workflow()` to `workflows/cve/workflow.json` and `workflows/cve/modules/rate` exposing `run` (hiding only `run` from model tools).
- `recall-workflow`: Moves from `modules/recall` returning a topology via `workflow()` to `workflows/recall/workflow.json` (using `entry` and `on` transitions) and `workflows/recall/modules/distill` exposing `run` (hiding only `run` alongside its six reply tools).
- `snapshots`: Moves the stub snapshot reader function from `modules/stub` to the standalone test module `test/modules/read-snapshot` exposing `run`.
- `review-pages`: Moves the stand-in page function from `modules/stub` to the standalone test module `test/modules/stub-page` exposing `annotate`.

## Impact

- **Order:** Builds after `add-workflow-manifests` merges to `main`.
- **Breaking:** **BREAKING** removal of legacy `workflow()` loading, legacy array topology JSON, `LOOM_MODULES` fallback in `loom start`/`open`/`review`, and monolithic `modules/{research,recall,choice,cve,stub}`. Pull request title carries `!` and `BREAKING CHANGE:` footer.
- **Workflows:** Adds `workflows/choice/`, `workflows/cve/`, `workflows/recall/`, `workflows/deep-research/` (split into `scope`, `research`, `write`), and `test/modules/{stub-page,read-snapshot,probe}/`. Removes `modules/{choice,cve,recall,research,stub}/`. Keeps root shared modules `modules/{tools,snapshot,plannotator,role}/`.
- **Code:** `internal/kernel/` (deletes legacy array topology/transition/launch code), `cmd/loom/` (deletes legacy fallback in `start`/`open`/`review`), `eval/{choice.py,cve.py,loom_arm.py}`, `dagger.toml`, `scripts/test.sh`, `openspec/config.yaml`, `test/{restart.sh,stop.sh}`.
- **Dependencies:** No new dependency.
- **Tests:** Plain Python unit tests inside each migrated step module (`workflows/*/modules/*/tests`) and `eval/test_*.py`, plus Go integration tests (`-tags integration`) against all migrated workflows and `test/modules/*`, plus Go unit tests verifying legacy refusal.
