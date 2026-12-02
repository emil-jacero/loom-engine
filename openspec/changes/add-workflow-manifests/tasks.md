# Tasks

## 1. CUE manifest schema, graph validation, and map-based transitions

- [x] 1.1 Write unit tests in `internal/kernel/manifest_test.go` covering all scenarios of `A workflow manifest declares a schema, an entry step, and a map of steps`, `Manifest graph checks refuse broken flows`, `The kernel advances manifest runs through entry and on transitions`, the non-object config refusal scenario of `An agent step carries optional opaque configuration`, and both manifest `annotate` default-function scenarios of `gate-methods`.
- [x] 1.2 Add `cuelang.org/go` to `go.mod` and `go.sum` (ADR 0018), create `internal/kernel/schema/workflow.cue` defining `loom.workflow/v1` (`agent` and `gate` step kinds, closed `"on"` outcome and answer keys, `deliver` and `abandon` terminals, optional `"config"` object, `slots`, `feedback`, `snapshot`, and `annotate` methods defaulting `function` to `annotate`), and verify `cue vet` accepts the schema.
- [x] 1.3 Implement `ParseManifest` (embedded CUE schema validation via `//go:embed` plus Go graph checks for `entry`, dangling targets, reachability from `entry`, and `max_visits > 0` on cycles) and extend `Topology`, `Step`, and `Next()` in `internal/kernel/` to advance map-based manifests via `entry` and `on` while preserving legacy array topology behaviour; verify `go test ./internal/kernel` passes all new and existing unit tests.

## 2. Module reference resolution, pinning, and `bundle.config`

- [x] 2.1 Write unit tests in `internal/kernel/load_workflow_test.go` and `internal/kernel/bundle_config_test.go` covering all scenarios of `Module references are resolved, checked, and pinned before a run starts` and the `bundle.config` presence and omission scenarios of `An agent step carries optional opaque configuration`.
- [x] 2.2 Implement `LoadWorkflow` and module reference helpers (`IsRemoteModuleRef`, local relative resolution requiring `dagger-module.toml`, pinned Git `@ref` validation, OCI and unpinned URL refusal, combined `module_digest` over `workflow.json`, local modules, remote refs, and referenced `modules/role`, and per-step pinned module metadata), and verify `go test ./internal/kernel -run TestLoadWorkflow` passes.
- [x] 2.3 Record per-step resolved references and digests in `loom.run.start` via `SQLite.CreateRun` and include step `Config` verbatim as `bundle.config` (omitted when absent) in `SQLite.Bundle`; verify `go test ./internal/kernel` passes all unit tests.

## 3. Per-step Dagger launch (`run` and `--allow-llm`), `loom check`, and manifest CLI loading

- [x] 3.1 Write unit tests in `internal/kernel/dagger_manifest_test.go` and `cmd/loom/check_test.go` using `internal/kernel/testdata/fake-dagger.sh` covering all scenarios of `Each agent step runs the fixed entry function on its own Dagger module` and `loom check validates a workflow folder without starting a run`, plus manifest folder loading in `loom start`, `loom open`, and `loom review` alongside legacy `workflow()` fallback.
- [x] 3.2 Update `Dagger.Launch` in `internal/kernel/dagger.go` to invoke `run` on `step.Module` for manifest steps and pass `--allow-llm <ref>` only for remote Git `agent` modules (never local modules or `annotate` pages), while keeping legacy `step.Function` on `run.Module` intact; verify `go test ./internal/kernel` passes.
- [x] 3.3 Implement `loom check <workflow>`, `LOOM_WORKFLOWS` (default `workflows`) folder lookup, manifest loading in `cmd/loom/main.go` (`start`) with legacy `workflow()` fallback, and resolved module path handling in `cmd/loom/open.go` and `cmd/loom/review.go`; verify `go test ./...` passes all unit tests.

## 4. Migrated `workflows/stub/`, `scripts/check.sh`, and Milestone 3 docs

- [ ] 4.1 Write Go integration tests (`-tags integration`) in `cmd/loom/stub_manifest_integration_test.go` covering all scenarios of `The stub workflow runs as a manifest folder across three step modules`.
- [ ] 4.2 Create `workflows/stub/workflow.json` and the three standalone Dagger step modules `workflows/stub/modules/scope`, `workflows/stub/modules/research`, and `workflows/stub/modules/write` (each exposing `run` and returning canned envelopes matching `modules/stub`, with `scope` echoing any `bundle.config` in test output), add their scopes to `dagger.toml`, and run `dagger generate -y` to generate their SDK and client files.
- [ ] 4.3 Wire `loom check` over every workflow folder under `workflows/` into `scripts/check.sh`, and update `docs/roadmap.md`, `docs/design.md`, `GLOSSARY.md` (adding `Agent`), `AGENTS.md`, `README.md`, and `docs/commits.md` for Milestone 3 and the new workflow manifest contract.
- [ ] 4.4 Run `sh scripts/check.sh` and `sh scripts/test.sh` and verify every check, unit test, and integration test (both `workflows/stub/` and existing legacy workflows) passes.
