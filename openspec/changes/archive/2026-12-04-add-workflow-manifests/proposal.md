# Proposal

## Why

Before milestone 3, each Loom workflow is one monolithic Python Dagger module whose `workflow()` function returns a topology JSON array and whose other functions implement every step of that workflow. That shape couples workflow structure to Python code, bundles unrelated step dependencies together, and prevents composing standalone step modules or publishing a workflow folder to reuse inside another workflow. Milestone 3 pivots to modular JSON workflow manifests where each step is a standalone Dagger module, defined and validated with CUE schemas (ADR 0018, ADR 0019). This first change of milestone 3 builds the CUE schema, kernel manifest engine, per-step module dispatch, `loom check`, updated roadmap and glossary docs, and the migrated `workflows/stub/` workflow while keeping legacy `workflow()` loading intact so existing integration tests stay green until the second change migrates the remaining workflows.

## What Changes

- **Workflow folders and `loom.workflow/v1` manifests.** A workflow is a folder containing `workflow.json` and optional local step modules, resolved by path or short name under `LOOM_WORKFLOWS` (default `workflows`).
- **Embedded CUE schema validation.** Add `cuelang.org/go` to `go.mod` (ADR 0018) and embed `internal/kernel/schema/workflow.cue` via `//go:embed`. Every manifest is validated in-process against the CUE schema (step kinds `agent` and `gate`, closed `"on"` outcome and answer keys, reserved terminal targets `deliver` and `abandon`, optional `"config"` JSON object, slots, feedback, snapshot, and gate methods) followed by Go graph checks (`entry` exists, all targets exist, all steps are reachable from `entry`, and every cycle has at least one step with `max_visits > 0`).
- **Map-based step transitions (`entry` and `on`).** `Next()` advances manifest topologies through `"entry"` and per-step `"on"` maps (`deliver` and `abandon` terminals, unmapped outcomes defaulting to `abandon`) while continuing to handle legacy array topologies until Change 2 removes them.
- **Step `config` in `bundle.config`.** An `agent` step in `workflow.json` may declare an optional `"config"` JSON object, which the kernel passes unchanged in `bundle.config` for that step without inspecting its keys.
- **Upfront module reference resolution and pinning.** At `loom start` and `loom check`, Loom resolves every `agent` step module and `annotate` method module: local paths resolve relative to the workflow folder to absolute paths (verified to contain `dagger-module.toml`), and remote Git refs must carry an explicit `@ref`. `loom start` hashes `workflow.json`, referenced local module directories, remote Git refs, and shared `modules/role` into `module_digest`, and records per-step resolved refs and digests in the `loom.run.start` journal record.
- **Per-step Dagger `run` dispatch and `--allow-llm`.** For manifest `agent` steps, `Dagger.Launch` invokes the fixed entry function `run` on that step's resolved module (with no `"function"` field on `agent` steps). Remote Git `agent` modules are launched with `--allow-llm <ref>`; `annotate` pages never receive `--allow-llm` and default `function` to `annotate`.
- **New `loom check <workflow>` command.** Validates a workflow folder (CUE schema, graph checks, and module reference checks) with no store write and no Dagger call, and runs over `workflows/*` in `scripts/check.sh`.
- **Migrated `workflows/stub/` workflow.** Adds `workflows/stub/workflow.json` with three standalone per-step Dagger modules (`workflows/stub/modules/scope`, `research`, `write`), each exposing `run`, while leaving `modules/stub` untouched until Change 2.
- **Milestone 3 docs and glossary.** Updates `docs/roadmap.md` (pivoting milestone 3 to modular workflow manifests and shifting software factory work to milestone 4), `docs/design.md` (removing the long-lived looping Agent concept from `loom-engine`), `GLOSSARY.md` (adding `Agent` as an LLM-backed workflow step), `AGENTS.md` (updating the note on CUE and test/workflow layout), `README.md`, and `docs/commits.md`.

Out of scope:

- Migrating `deep-research`, `recall`, `choice`, and `cve` into `workflows/<name>/` and removing legacy `workflow()` loading and old `modules/{research,recall,choice,stub}` (Change 2: `migrate-workflows-to-manifests`).
- Executing `process` steps or nested `workflow` / child runs (milestone 4).
- Typed workflow builders (manifests remain hand-written in milestone 3).
- OCI distribution and offline workflow bundling (future milestone).
- Real model calls or paid eval runs.

## User stories

- As a workflow author, I want to define a workflow as a hand-written JSON manifest in a folder validated by CUE, so that workflow structure is declarative, readable, and checked before a run starts.
- As a workflow author, I want each agent step to point to its own standalone Dagger module exposing `run`, so that step dependencies stay isolated and modules can be reused across workflows.
- As a workflow author, I want to pass an optional `config` JSON object per step in `workflow.json`, so that one reusable Dagger module can be parameterized differently per step without duplicating code.
- As a workflow author, I want `loom check <workflow>` to verify the CUE schema, graph rules, and module paths without starting a run, so that broken manifests fail fast before commit.
- As an operator, I want `loom start` to resolve and pin every local and remote step module upfront and record their digests in the run start record, so that waiting runs and snapshots stay reproducible.
- As a reviewer, I want `workflows/stub/` to execute end to end across three separate Dagger modules while existing legacy workflow tests remain green, so that the manifest engine is proven before migrating the remaining workflows.

## Capabilities

### New Capabilities

- `workflow-manifests`: The `loom.workflow/v1` workflow folder and JSON manifest format, embedded CUE schema and Go graph validation, map-based `entry` and `on` transitions, step `config` passed in `bundle.config`, upfront local and pinned Git module resolution and digest pinning, per-step Dagger `run` dispatch with `--allow-llm` for remote `agent` steps, `loom check`, and the `workflows/stub/` workflow.

### Modified Capabilities

- `gate-methods`: In a `loom.workflow/v1` manifest, a method of kind `annotate` on a gate or artifact names a module reference (local path relative to the workflow folder or pinned remote Git ref) and an optional `function` defaulting to `annotate`. Legacy topologies continue to require `function` until Change 2 removes them.

## Impact

- **Code:** `internal/kernel/` (new `schema/workflow.cue`, manifest parser/CUE validator, graph checks, module resolver/pinning, `Next()` map transitions, `bundle.config`, per-step `Dagger.Launch` with `run` and `--allow-llm`, `loom.run.start` module records), `cmd/loom/` (`loom check`, `LOOM_WORKFLOWS`, manifest loading in `start`, resolved page modules in `open` and `review`), `scripts/check.sh`.
- **Workflows:** New `workflows/stub/workflow.json` and `workflows/stub/modules/{scope,research,write}/` with scopes in `dagger.toml` and generated Dagger SDK code.
- **Dependencies:** Adds `cuelang.org/go` to `go.mod` and `go.sum` (ADR 0018, principle 10).
- **Public contracts:** Adds `loom.workflow/v1` manifest format, `loom check`, `LOOM_WORKFLOWS`, `bundle.config`, and `workflows/<name>/` folder loading in `loom start`. Non-breaking in Change 1 because legacy `workflow()` loading stays intact until Change 2 removes it.
- **Docs and records:** `docs/adr/0018-workflow-manifests-are-validated-with-cue-in-process.md` and `docs/adr/0019-a-workflow-is-a-folder-with-a-manifest-whose-steps-are-dagger-modules.md` (written in explore, uncommitted on `main`), plus updates to `docs/roadmap.md`, `docs/design.md`, `GLOSSARY.md`, `AGENTS.md`, `README.md`, and `docs/commits.md`.
- **Tests:** Go unit tests at `internal/kernel` and `cmd/loom` (with `fake-dagger.sh`) and Go integration tests (`-tags integration`) running `workflows/stub/` on the local Dagger engine. No test calls a model or the web.
