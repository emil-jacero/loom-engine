# Tasks

## 1. Move the choice workflow to a folder

Done, then removed by main in bd294e5, which the merge with main took in. The choice workflow and the eval scripts are no longer in the repo.

- [x] 1.1 Write the tests: a Python suite under `workflows/choice/modules/decide/tests` (moved from `modules/choice/tests` and pointed at the new module), `eval/test_choice.py` on the `loom start` argument `workflows/choice`, and `cmd/loom/choice_workflow_integration_test.go` on `workflows/choice`, covering the scenarios of S1.
- [x] 1.2 Create `workflows/choice/workflow.json` and the step module `workflows/choice/modules/decide` (exposing `run` and `answer`, hiding `run`, depending on `loom-role` by `../../../../modules/role`), add its scope with its self-client to `dagger.toml`, and run `dagger generate -y` twice. Check that `loom check choice` passes.
- [x] 1.3 Point `eval/choice.py` at `workflows/choice`, add `workflows/*/modules/*/tests/test_*.py` to `repo.commands.test_files` in `i2c.yaml` and discover the suite in `scripts/test.sh`, delete `modules/choice` and its `dagger.toml` scope, and check that `sh scripts/test.sh` passes.

## 2. Move the cve and tender workflows to folders

- [x] 2.1 Write the tests: Python suites under `workflows/cve/modules/rate/tests` and `workflows/tender/modules/sort/tests`, `eval/test_cve.py` on `workflows/cve`, and `cmd/loom/cve_workflow_integration_test.go` and `cmd/loom/tender_workflow_integration_test.go` on the folders, covering the scenarios of S2.
- [x] 2.2 Create `workflows/cve/workflow.json` with the step module `workflows/cve/modules/rate`, and `workflows/tender/workflow.json` with the step module `workflows/tender/modules/sort` (each exposing `run` and `answer`, hiding `run`), add their scopes with self-clients to `dagger.toml`, and run `dagger generate -y` twice. Check that `loom check cve` and `loom check tender` pass.
- [x] 2.3 Point `eval/cve.py` at `workflows/cve`, discover both suites in `scripts/test.sh`, delete `modules/cve` and `modules/tender` and their scopes, and check that `sh scripts/test.sh` passes.

## 3. Move the recall workflow to a folder and point the policy script at the folders

- [x] 3.1 Write the tests: a Python suite under `workflows/recall/modules/distill/tests`, `eval/test_policy.py` on the `loom start` arguments `workflows/tender` and `workflows/recall`, and `cmd/loom/recall_workflow_integration_test.go` and `internal/kernel/recall_integration_test.go` on `workflows/recall`, covering the scenarios of S3.
- [x] 3.2 Create `workflows/recall/workflow.json` (entry `distill`, `max_visits: 3`, gate `review` with `../../modules/plannotator`) and the step module `workflows/recall/modules/distill` (exposing `run(bundle, folder)` and the six reply tools, hiding `run`, with the clients `modules/snapshot` and itself), add its scope to `dagger.toml`, and run `dagger generate -y` twice. Check that `loom check recall` passes.
- [x] 3.3 Point `eval/policy.py` at `workflows/tender` and `workflows/recall`, discover the suite in `scripts/test.sh`, delete `modules/recall` and its scope, and check that `sh scripts/test.sh` passes.

## 4. Split deep-research into three step modules

- [x] 4.1 Write the tests: Python suites under `workflows/deep-research/modules/{scope,research,write}/tests` (moved from `modules/research/tests`), a test of `eval/loom_arm.py` on its start command, its environment and its clean-tree list, and `internal/kernel/research_integration_test.go`, `cmd/loom/workflow_slots_integration_test.go` and `cmd/loom/workflow_methods_integration_test.go` on `workflows/deep-research`, covering the scenarios of S4.
- [x] 4.2 Create `workflows/deep-research/workflow.json` and the step modules `scope`, `research` (with the client `modules/tools`) and `write`, each exposing `run`, keep the small URL helper in both `research` and `write`, add their scopes to `dagger.toml`, and run `dagger generate -y`. Check that `loom check deep-research` passes.
- [x] 4.3 Point `eval/loom_arm.py` at `workflows/deep-research`, drop `LOOM_MODULES` from its environment and add `workflows` to its clean-tree list, discover the suites in `scripts/test.sh`, delete `modules/research` and its scope, and check that `sh scripts/test.sh` passes.

## 5. Move the stub helpers, remove legacy loading and correct the specs

- [x] 5.1 Write the tests: Go unit tests in `internal/kernel` and `cmd/loom` for each refusal (a folder with no `workflow.json`, a short name that only `LOOM_MODULES` would find, a list topology, a stored legacy run under `loom serve`), and point `cmd/loom/open_integration_test.go`, `cmd/loom/snapshot_integration_test.go`, `internal/kernel/integration_test.go` and the tests of feedback fields, slots and gate methods at `workflows/stub` and `test/modules/`, covering the scenarios of S5.
- [x] 5.2 Create the test modules `test/modules/stub-page` (exposing `annotate`), `test/modules/read-snapshot` (exposing `run`) and `test/modules/probe` (exposing `run`), add their scopes to `dagger.toml`, and run `dagger generate -y`.
- [x] 5.3 Remove legacy loading: the list form of the topology, the legacy branches of `Next()` and of the Dagger runner, `Runner.Workflow`, `LOOM_MODULES`, and the legacy fallback of `start`, `open` and `review` in `cmd/loom`. Make `loom serve` skip a stored legacy run with an error. Delete `modules/stub` and its scope.
- [x] 5.4 Point `test/restart.sh` and `test/stop.sh` at `workflows/stub`, and update `README.md`, `AGENTS.md`, `docs/commits.md`, the usage text of `cmd/loom/main.go`, the list of contracts in `i2c.yaml`, `docs/milestones/3-workflow-manifests/README.md` and ADR 0019, as the Docs section of the design says.
- [x] 5.5 Run `sh scripts/check.sh`, `sh scripts/test.sh`, `sh test/restart.sh` and `sh test/stop.sh`, and check that each passes.
