# Design

## Context

See `proposal.md` for motivation and scope. This change builds directly on `add-workflow-manifests` (Change 1 of milestone 3, ADR 0018, ADR 0019), which introduced `loom.workflow/v1` manifests, embedded CUE validation, `LoadWorkflow`, `loom check`, per-step Dagger `run` dispatch, and `workflows/stub/` while keeping legacy `workflow()` loading intact. On `main` (`2e9decb`), all four remaining workflows (`choice`, `cve`, `recall`, `deep-research`) still live under `modules/` as monolithic modules returning topologies via `workflow()`, and `modules/stub` still hosts the test helpers `page`, `read_snapshot`, and `probe`.

## Goals / Non-Goals

**Goals:**
- Migrate `choice`, `cve`, `recall`, and `deep-research` into `workflows/<name>/workflow.json` folders with standalone per-step Dagger modules exposing `run` (splitting `deep-research` into `scope`, `research`, and `write` so only `research` depends on `modules/tools`).
- Relocate `modules/stub`'s test-only helpers (`page`, `read_snapshot`, `probe`) into standalone Dagger test modules under `test/modules/`.
- Remove all temporary legacy `workflow()` loading, legacy array topology parsing, `ContinueOn`/`Jumps`/`Function` branches, and old `modules/{choice,cve,recall,research,stub}` directories.
- Update `eval/` scripts, `scripts/test.sh`, `openspec/config.yaml`, `dagger.toml`, `test/{restart.sh,stop.sh}`, and docs (`README.md`, `AGENTS.md`, `docs/commits.md`).

**Non-Goals:**
- Changing model prompts, output checks, or eval pass marks of `deep-research`, `recall`, `choice`, or `cve` (pure structural migration preserving existing behavior).
- Adding `process` or nested `workflow` step kinds (milestone 4).
- Adding new Go or Python dependencies.

## Decisions

### Explore and propose decisions

1. **Include all four remaining workflows on `main` (`q1`):** Because PR #19 (`cve-recall-test`) merged to `main` (`2e9decb`), this change migrates `choice`, `cve`, `recall`, and `deep-research` together and removes legacy `workflow()` completely.
2. **Two-tier module layout and fixed `run` entry function (ADR 0019):** Shared capabilities stay at root `modules/` (`tools`, `snapshot`, `plannotator`, and plain Python `role`). Domain step modules live under `workflows/<name>/modules/<step>/` and expose `run(bundle, ...)`. Self-tool modules (`choice/modules/decide`, `cve/modules/rate`, `recall/modules/distill`) hide only `run` (`NOT_TOOLS = ("run",)`), and `dagger generate -y` runs twice whenever their function list changes (per `AGENTS.md`).
3. **Agreed test seams (`q2`, `q3`):** Plain Python `unittest` suites inside each migrated step module (`workflows/*/modules/*/tests`) plus `eval/test_*.py` for unit coverage; Go integration tests (`-tags integration`) in `cmd/loom` and `internal/kernel` on the local Dagger engine for migrated workflows and relocated test helpers, plus Go unit tests verifying legacy `workflow()` and legacy array topology refusal.

### Assumptions (program-design choices from ledger)

- **C1 (No cross-step import inside `workflows/deep-research`):** The small URL normalization helper (`page_key`, ~10 lines shared today between `research` and `write` in `modules/research/src/research/checks.py`) is kept locally in both `workflows/deep-research/modules/research` and `workflows/deep-research/modules/write` so each step module stays standalone with no sibling dependency.
- **C2 (Test helper module paths under `test/modules/`):** Relocate `modules/stub`'s three test-only helpers to `test/modules/stub-page` (exposing `annotate`), `test/modules/read-snapshot` (exposing `run`), and `test/modules/probe` (exposing `run`), keeping root `modules/` strictly to shared runtime capabilities (`tools`, `snapshot`, `plannotator`, `role`).
- **C3 (`openspec/config.yaml` `Test files:` pattern):** Add `workflows/*/modules/*/tests/test_*.py` to `Test files:` in `openspec/config.yaml` (and update `scripts/test.sh` to discover those suites) so the slice-build test lock covers migrated workflow unit tests.
- **C4 (Relative path to `modules/role` and `clients` in `dagger.toml`):** Each migrated Python step module references `loom-role = { path = "../../../../modules/role" }` in `[tool.uv.sources]` (verified to mount automatically via `dagger generate -y` into `sdk/entrypoint/main.dang`), and `dagger.toml` declares `clients = ["./modules/tools"]` only on `workflows/deep-research/modules/research`, `clients = ["./modules/snapshot", "./workflows/recall/modules/distill"]` on `workflows/recall/modules/distill`, and self-clients on `choice/modules/decide` and `cve/modules/rate`.

### Principles check (`docs/principles.md`)

1. **Code decides when, models decide what:** Preserved; all migrated workflows declare closed outcomes and gate answers in `workflow.json`.
2. **Every step ends in a closed outcome:** Preserved.
3. **Every end is final:** Preserved.
4. **Record, then act:** Preserved.
5. **The journal holds what the model saw:** Preserved.
6. **A step starts from the record:** Preserved; splitting `deep-research` reinforces step isolation.
7. **The kernel knows no workflow:** Preserved; removing legacy `workflow()` simplifies the kernel further.
8. **Model output is checked before it counts:** Preserved; all existing Python checks migrate unchanged.
9. **Artifacts never change:** Preserved.
10. **Boring tools:** Preserved; no new dependencies.

## Risks / Trade-offs

- **Four-level relative `loom-role` path (`../../../../modules/role`) in Dagger `main.dang`** -> Mitigation: verified in real local Dagger integration tests in S1, S2, and S3 right after `dagger generate -y`.
- **Self-client staleness on `choice`, `cve`, and `recall` modules** -> Mitigation: explicit tasks in S1 and S2 run `dagger generate -y` twice per `AGENTS.md` and `openspec/config.yaml`.
- **Breaking removal of legacy `workflow()` and `modules/{research,recall,choice,cve,stub}`** -> Mitigation: happens only in S4 after S1–S3 have migrated and verified every workflow and integration test; PR carries `!` and `BREAKING CHANGE:` footer per `AGENTS.md`.

## Migration Plan

1. Merge `add-workflow-manifests` (Change 1) to `main` first.
2. Build `migrate-workflows-to-manifests` slice by slice: S1 migrates `choice` and `cve`; S2 migrates `recall`; S3 migrates and splits `deep-research`; S4 relocates `stub` test helpers, deletes `modules/stub` and all legacy `workflow()` code, and verifies `sh scripts/check.sh`, `sh scripts/test.sh`, `sh test/restart.sh`, and `sh test/stop.sh`.

## Slices

### S1: Migrate `choice` and `cve` workflows and eval scripts
Delivers: All modified scenarios of `choice-workflow` and `cve-workflow`, plus the `eval/choice.py` and `eval/cve.py` scenarios of `Eval and end-to-end scripts target workflow folders`.
Seam: Python `unittest` suites under `workflows/choice/modules/decide/tests`, `workflows/cve/modules/rate/tests`, `eval/test_choice.py`, and `eval/test_cve.py`, plus Go integration tests (`-tags integration`) in `cmd/loom/choice_workflow_integration_test.go` and `cmd/loom/cve_workflow_integration_test.go`.
Depends on: none
Done when: `loom check choice`, `loom check cve`, the migrated Python unit suites, `eval/test_choice.py`, `eval/test_cve.py`, and both Go integration test files pass on `workflows/choice/` and `workflows/cve/` with `modules/choice` and `modules/cve` deleted.

### S2: Migrate `recall` workflow
Delivers: All modified scenarios of `recall-workflow`.
Seam: Python `unittest` suite under `workflows/recall/modules/distill/tests`, plus Go integration tests (`-tags integration`) in `cmd/loom/recall_workflow_integration_test.go` and `internal/kernel/recall_integration_test.go`.
Depends on: S1
Done when: `loom check recall`, the migrated `distill` Python unit suite, and both Go recall integration test files pass on `workflows/recall/` with `modules/recall` deleted.

### S3: Migrate and split `deep-research` into `scope`, `research`, and `write` step modules
Delivers: All scenarios of `Deep research runs as a manifest folder split across three step modules` and the `eval/loom_arm.py` part of `Eval and end-to-end scripts target workflow folders`.
Seam: Python `unittest` suites under `workflows/deep-research/modules/{scope,research,write}/tests`, plus Go integration tests (`-tags integration`) in `internal/kernel/research_integration_test.go`, `cmd/loom/workflow_slots_integration_test.go`, and `cmd/loom/workflow_methods_integration_test.go`.
Depends on: S2
Done when: `loom check deep-research`, all three split Python unit suites, and the Go deep-research integration tests pass on `workflows/deep-research/` (with only `research` depending on `modules/tools`) and `modules/research` is deleted.

### S4: Relocate `stub` test helpers, remove legacy `workflow()` loading, and finish Milestone 3 cleanup
Delivers: All modified scenarios of `snapshots` and `review-pages`, all scenarios of `Legacy workflow() loading and monolithic workflow modules are removed`, and the `test/restart.sh` / `test/stop.sh` scenario of `Eval and end-to-end scripts target workflow folders`.
Seam: Go unit tests in `internal/kernel` and `cmd/loom` verifying legacy refusal, plus Go integration tests (`-tags integration`) against `workflows/stub` and `test/modules/{stub-page,read-snapshot,probe}` on the local Dagger engine.
Depends on: S3
Done when: `modules/stub` and all legacy `workflow()` / legacy array topology paths are deleted, `sh scripts/check.sh` validates all five workflows under `workflows/`, and `sh scripts/test.sh` passes cleanly.
