# Tasks

## 1. Migrate `choice` and `cve` workflows and eval scripts

- [ ] 1.1 Add Python unit tests under `workflows/choice/modules/decide/tests` and `workflows/cve/modules/rate/tests` and update `eval/test_choice.py`, `eval/test_cve.py`, `cmd/loom/choice_workflow_integration_test.go`, and `cmd/loom/cve_workflow_integration_test.go` covering all modified scenarios of `choice-workflow` and `cve-workflow` and the `eval/choice.py` and `eval/cve.py` scenarios of `Eval and end-to-end scripts target workflow folders`.
- [ ] 1.2 Create `workflows/choice/workflow.json`, `workflows/choice/modules/decide/` (exposing `run` and `answer`, hiding `run`), `workflows/cve/workflow.json`, and `workflows/cve/modules/rate/` (exposing `run` and `answer`, hiding `run`), update `dagger.toml`, and run `dagger generate -y` twice for both self-client modules; verify `loom check choice` and `loom check cve` pass.
- [ ] 1.3 Update `eval/choice.py`, `eval/cve.py`, `scripts/test.sh`, and `openspec/config.yaml` (`Test files:` adding `workflows/*/modules/*/tests/test_*.py`), delete `modules/choice` and `modules/cve`, and verify `sh scripts/test.sh` passes.

## 2. Migrate `recall` workflow

- [ ] 2.1 Add Python unit tests under `workflows/recall/modules/distill/tests` and update `cmd/loom/recall_workflow_integration_test.go` and `internal/kernel/recall_integration_test.go` covering all modified scenarios of `recall-workflow`.
- [ ] 2.2 Create `workflows/recall/workflow.json` (using `entry`, `on`, `max_visits: 3`, and `../../modules/plannotator`) and `workflows/recall/modules/distill/` (exposing `run(bundle, folder)` and the six reply tools, hiding `run`), update `dagger.toml`, and run `dagger generate -y` twice for the self-client module; verify `loom check recall` passes.
- [ ] 2.3 Update `scripts/test.sh`, delete `modules/recall`, and verify `sh scripts/test.sh` passes.

## 3. Migrate and split `deep-research` into `scope`, `research`, and `write` step modules

- [ ] 3.1 Add Python unit tests under `workflows/deep-research/modules/scope/tests`, `workflows/deep-research/modules/research/tests`, and `workflows/deep-research/modules/write/tests` and update `internal/kernel/research_integration_test.go`, `cmd/loom/workflow_slots_integration_test.go`, and `cmd/loom/workflow_methods_integration_test.go` covering all scenarios of `Deep research runs as a manifest folder split across three step modules`.
- [ ] 3.2 Create `workflows/deep-research/workflow.json` and the three standalone Dagger modules `workflows/deep-research/modules/scope`, `workflows/deep-research/modules/research` (with `modules/tools` client), and `workflows/deep-research/modules/write` (each exposing `run`), update `dagger.toml`, and run `dagger generate -y`; verify `loom check deep-research` passes.
- [ ] 3.3 Update `eval/loom_arm.py` (clean-tree check including `workflows/`), update `scripts/test.sh`, delete `modules/research`, and verify `sh scripts/test.sh` passes.

## 4. Relocate `stub` test helpers, remove legacy `workflow()` loading, and finish Milestone 3 cleanup

- [ ] 4.1 Add Go unit tests in `internal/kernel` and `cmd/loom` covering all scenarios of `Legacy workflow() loading and monolithic workflow modules are removed`, and update `cmd/loom/open_integration_test.go`, `cmd/loom/snapshot_integration_test.go`, and `internal/kernel/integration_test.go` covering the modified scenarios of `snapshots` and `review-pages`.
- [ ] 4.2 Create standalone Dagger test helper modules `test/modules/stub-page` (exposing `annotate`), `test/modules/read-snapshot` (exposing `run`), and `test/modules/probe` (exposing `run`), register their scopes in `dagger.toml`, and run `dagger generate -y`.
- [ ] 4.3 Remove legacy `workflow()` loading (`Runner.Workflow`, legacy `ParseTopology` array parsing, `ContinueOn`/`Jumps`/`Function` legacy branches in `Next()` and `Dagger.Launch`, and legacy fallback in `cmd/loom/main.go`, `open.go`, `review.go`), delete `modules/stub` and its `dagger.toml` scope, and update `test/restart.sh`, `test/stop.sh`, `README.md`, `AGENTS.md`, and `docs/commits.md`.
- [ ] 4.4 Run `sh scripts/check.sh`, `sh scripts/test.sh`, `sh test/restart.sh`, and `sh test/stop.sh` and verify all checks, unit tests, integration tests, and end-to-end tests pass.
