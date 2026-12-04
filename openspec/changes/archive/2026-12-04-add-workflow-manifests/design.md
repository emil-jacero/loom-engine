# Design

## Context

See `proposal.md` for motivation and scope. Today `internal/kernel` parses a topology array returned by a monolithic module's `workflow()` call (`internal/kernel/topology.go`, `dagger.go`), advances runs by array order plus `continue_on` and `jumps` (`next.go`), builds bundles without step config (`sqlite.go`), and launches every step against the single `run.Module` (`loop.go`, `dagger.go`). `go.mod` depends only on `modernc.org/sqlite`.

A prototype spike on Dagger `v1.0.0-beta.28` (`evidence/01-dagger-module-resolution/README.md`) proved that `dagger api call --silent -m <ref>` loads standalone `dagger-module.toml` modules directly from local paths or remote Git refs (`host/org/repo[/subpath]@ref`) without a parent `dagger.toml`, rejects workspace aliases (`-W <dir> -m <alias>`) and OCI refs (`oci://...`, `docker.io/...`), and requires `--allow-llm` when a remote module calls Dagger's LLM API.

## Goals / Non-Goals

**Goals:**
- Define and embed the `loom.workflow/v1` CUE schema (`internal/kernel/schema/workflow.cue`) using `cuelang.org/go` (ADR 0018) so `loom check`, `loom start`, and unit tests validate manifests against one source of truth.
- Support workflow folders (`workflows/<name>/workflow.json`) with per-step Dagger modules (`run` fixed entry function), map-based `entry` and `on` transitions, opaque step `config` in `bundle.config`, and upfront local/Git module resolution and digest pinning (ADR 0019).
- Add `loom check <workflow>` and migrate `workflows/stub/` across three separate step modules (`scope`, `research`, `write`) while keeping legacy `workflow()` loading working so all existing integration tests stay green until Change 2 (`migrate-workflows-to-manifests`).

**Non-Goals:**
- Migrating `deep-research`, `recall`, `choice`, or `cve`, or removing legacy `workflow()` loading and `modules/stub` (Change 2).
- Executing `process` or nested `workflow` step kinds (milestone 4).
- Adding SQLite tables or columns (existing `runs` and `journal` tables store the resolved topology, combined `module_digest`, and per-step pinned module metadata in `loom.run.start`).
- OCI distribution, offline bundling, or a typed workflow builder.

## Decisions

### Explore decisions

1. **Workflow folder on disk (`q1`, ADR 0019):** A workflow is a directory containing `workflow.json` and optional local step modules, resolved by folder path or short name under `LOOM_WORKFLOWS` (default `workflows`). External local modules and pinned remote Git modules may also be referenced.
2. **Step kinds and `Agent` term (`q2`, `q3`, ADR 0019):** Milestone 3 executes `agent` (LLM-backed step) and `gate` steps. `process` and nested `workflow` kinds wait for milestone 4 without breaking `loom.workflow/v1`. `GLOSSARY.md` adds `Agent` as an LLM-backed workflow step, and `docs/design.md` and `docs/roadmap.md` drop the long-lived looping Agent scope from `loom-engine`.
3. **One Dagger module per step, fixed `run` entry function (`q4`, ADR 0019):** Every `agent` step in `workflow.json` names `"module"` and no `"function"`; the kernel always invokes `run` on that module. `workflows/stub/` splits into three standalone Dagger modules (`scope`, `research`, `write`).
4. **Map-based `steps`, `entry`, and `on` transitions (`q5`, ADR 0019):** `workflow.json` uses `"schema": "loom.workflow/v1"`, `"entry"`, and `"steps"` as a JSON map. Each step maps outcomes or gate answers in `"on"` to a step id, `"deliver"`, or `"abandon"` (unmapped values default to `"abandon"`). `agent` steps allow only Loom's closed outcome set (`done`, `ask`, `escalate`, `limit`, `invalid`); `gate` steps allow only declared `answers` plus optional `limit` when `max_visits` is set.
5. **Optional opaque step `config` (`q6`, ADR 0019):** Each `agent` step may declare an optional `"config"` JSON object, validated by CUE as a struct/object and passed verbatim in `bundle.config` (omitted when absent). The kernel never reads keys inside `config`.
6. **Upfront module resolution, pinning, and `--allow-llm` (`q7`, ADR 0019):** At `loom check` and `loom start`, local paths resolve relative to the workflow folder to absolute paths and must contain `dagger-module.toml`. Remote Git refs must carry an explicit `@ref`; OCI refs (`oci://...`) and unpinned URLs are refused. `loom start` writes the combined digest to `runs.module_digest` and per-step resolved refs and digests to `loom.run.start`. `Dagger.Launch` passes `--allow-llm <ref>` only for remote Git `agent` modules, never for local modules or `annotate` pages.
7. **In-process CUE validation (`q8`, `q12`, ADR 0018):** Add `cuelang.org/go` to `go.mod` and embed `internal/kernel/schema/workflow.cue` via `//go:embed`. Every manifest runs through CUE validation first, then Go graph checks (`entry` exists, all targets exist, all steps reachable from `entry`, every cycle holds a step with `max_visits > 0`).
8. **Two-tier module layout (`q9`, ADR 0019):** Shared capabilities stay at repo root (`modules/tools`, `modules/snapshot`, `modules/plannotator`, `modules/role`); workflow-specific step modules live under `workflows/<name>/modules/<step>/`.
9. **`loom check` command (`q10`):** Add `loom check <workflow>` (CUE, graph, and module ref checks with no store write or Dagger call) and run it over `workflows/*` in `scripts/check.sh`.
10. **Two-change split for Milestone 3 (`q11`):** Change 1 (`add-workflow-manifests`) ships the manifest engine, CUE validation, `loom check`, docs/glossary updates, and `workflows/stub/`, temporarily retaining legacy `workflow()` loading; Change 2 (`migrate-workflows-to-manifests`) migrates the remaining workflows and deletes legacy loading.
11. **ADRs and test seams (`q12` to `q15`):** ADR 0018 and ADR 0019 were written in explore and travel with this change. Test seams are `internal/kernel` exported functions for S1 to S2 (`q14`), and `kernel.Dagger` + `cmd/loom` `run()` with `fake-dagger.sh` plus `-tags integration` tests on real `workflows/stub/` for S3 to S4 (`q15`).

### Assumptions (program-design choices from ledger)

- **C1 (`internal/kernel/schema/workflow.cue`):** The `.cue` schema lives under `internal/kernel/schema/` so `internal/kernel` embeds it directly with `//go:embed` without a wrapper package.
- **C2 (`LOOM_WORKFLOWS` and `annotate` methods):** `LOOM_WORKFLOWS` defaults to `workflows`. `loom start` and `loom check` resolve `<arg>` as a workflow folder if `<arg>/workflow.json` or `<LOOM_WORKFLOWS>/<arg>/workflow.json` exists; otherwise `loom start` falls back to legacy `modulePath` + `runner.Workflow()`. In `loom.workflow/v1` manifests, `annotate` methods resolve `method.module` via the same local/Git rule and default `function` to `"annotate"`, preserving `modules/plannotator` and legacy `ParseTopology` tests.
- **C3 (Combined workflow digest):** `LoadWorkflow` computes `module_digest` by hashing `workflow.json`, sorted step and annotate module entries (`DirDigest` for each local module, literal ref string for each remote Git ref), and `modules/role` when a local Python step module's `pyproject.toml` references it by relative path.
- **C4 (Unified internal `Topology` representation):** `Topology` keeps `Steps []Step` (sorted by step id when decoded from a `loom.workflow/v1` map, with `Schema: "loom.workflow/v1"`, `Entry`, and per-step `Module`, `Config`, and `On`). `Next()` branches on `t.Schema == SchemaV1` (using `Entry` and `Step.On`) versus legacy array order (`ContinueOn` and `Jumps`). Existing `runs` and `journal` SQLite schemas need no DDL change; `loom.run.start` adds `"modules"` in its body for manifest runs.

### Principles check (`docs/principles.md`)

1. **Code decides when, models decide what:** Preserved; CUE and Go validate every path and closed outcome set before launch.
2. **Every step ends in a closed outcome:** Preserved; `agent` `"on"` keys are restricted to `done`, `ask`, `escalate`, `limit`, `invalid`.
3. **Every end is final:** Preserved; `"deliver"` and `"abandon"` end the run permanently.
4. **Record, then act:** Preserved; `CreateRun` records the resolved manifest and pinned module digests in `loom.run.start` before any step launches.
5. **The journal holds what the model saw:** Preserved; `Begin` records the full bundle including `bundle.config`.
6. **A step starts from the record:** Preserved; each step launches a fresh Dagger call from the stored bundle and resolved module ref.
7. **The kernel knows no workflow:** Preserved; `workflow.cue` and `internal/kernel` name no workflow or step, and `config` is opaque JSON.
8. **Model output is checked before it counts:** Preserved; envelope validation is unchanged.
9. **Artifacts never change:** Preserved.
10. **Boring tools:** `cuelang.org/go` is a new Go dependency justified in `docs/adr/0018-workflow-manifests-are-validated-with-cue-in-process.md`.

### Evidence from explore

The Dagger `v1.0.0-beta.28` module resolution check lives in `evidence/01-dagger-module-resolution/` (`README.md`, `run.sh`, `run2.sh`, `run3.sh`). It confirmed that `dagger api call --silent -m <ref>` loads standalone `dagger-module.toml` directories and remote Git refs directly, rejects workspace aliases and OCI refs, and requires `--allow-llm` for remote LLM modules. Because the evidence folder holds only shell scripts and a Markdown note (no `.go` files or Python unit test files matching `test_*.py`), `go build ./...`, `go vet ./...`, and `sh scripts/test.sh` ignore it.

## Risks / Trade-offs

- **Dual-mode loading between Change 1 and Change 2** -> Mitigation: keep the branch point confined to `cmd/loom/main.go` (`start`), `internal/kernel/next.go` (`Next`), `internal/kernel/dagger.go` (`Launch`), and `cmd/loom/open.go`/`review.go`; remove all legacy branches in Change 2.
- **Relative `modules/role` path from nested `workflows/stub/modules/*`** -> Mitigation: `workflows/stub` modules have no `loom-role` dependency (they return canned envelopes like `modules/stub`), and Change 2 will verify `../../../modules/role` with `dagger generate -y` when migrating `deep-research`, `recall`, and `choice`.
- **Two validation layers (CUE + Go graph checks)** -> Mitigation: run CUE first inside `ParseManifest` so structural errors come from CUE and graph errors (`entry`, reachability, uncapped cycles) come from deterministic Go checks tested together at the `ParseManifest` seam.
- **`cuelang.org/go` binary size and dependency footprint** -> Mitigation: recorded in ADR 0018 with a review trigger; keeps `loom` a single self-contained binary with no runtime `cue` CLI dependency.

## Migration Plan

1. Build and merge Change 1 (`add-workflow-manifests`) from `main`. Existing legacy workflows (`modules/stub`, `modules/research`, `modules/choice`, `modules/recall`) keep running and passing all tests alongside the new `workflows/stub/` manifest workflow.
2. Merge `cve-recall-test` to `main`.
3. Run Change 2 (`migrate-workflows-to-manifests`) to migrate `deep-research`, `recall`, `choice`, and `cve` into `workflows/<name>/`, update `eval/` scripts, and delete legacy `workflow()` loading and old `modules/{research,recall,choice,stub}`.

## Slices

### S1: CUE manifest schema, graph validation, and map-based transitions
Delivers: All scenarios of `A workflow manifest declares a schema, an entry step, and a map of steps`, `Manifest graph checks refuse broken flows`, `The kernel advances manifest runs through entry and on transitions`, the non-object config refusal scenario of `An agent step carries optional opaque configuration`, and both new manifest `annotate` default-function scenarios of `gate-methods`.
Seam: `internal/kernel` exported functions `ParseManifest` and `Next` (unit tests on in-memory JSON, no Dagger engine).
Depends on: none
Done when: `go test ./internal/kernel` passes all CUE schema, graph check, `Next()` map transition, and existing legacy topology tests with `internal/kernel/schema/workflow.cue` embedded via `cuelang.org/go`.

### S2: Module reference resolution, pinning, and `bundle.config`
Delivers: All scenarios of `Module references are resolved, checked, and pinned before a run starts` and the `bundle.config` delivery and omission scenarios of `An agent step carries optional opaque configuration`.
Seam: `internal/kernel` exported functions `LoadWorkflow`, `SQLite.CreateRun`, and `SQLite.Bundle` (unit tests on `t.TempDir()` fixtures and SQLite, no Dagger engine).
Depends on: S1
Done when: `go test ./internal/kernel` passes tests verifying local relative path resolution, `dagger-module.toml` presence checks, pinned remote Git ref validation, OCI and unpinned ref refusals, combined and per-step digests in `loom.run.start`, and verbatim `bundle.config` delivery.

### S3: Per-step Dagger launch (`run` and `--allow-llm`), `loom check`, and manifest CLI loading
Delivers: All scenarios of `Each agent step runs the fixed entry function on its own Dagger module` and `loom check validates a workflow folder without starting a run`, plus manifest loading in `loom start`, `loom open`, and `loom review` while preserving legacy `workflow()` loading.
Seam: `kernel.Dagger.Launch` and `cmd/loom` `run(ctx, args, out)` unit tests using `internal/kernel/testdata/fake-dagger.sh` (no network or Dagger engine).
Depends on: S2
Done when: `go test ./...` passes unit tests asserting `-m <step-module> run`, `--allow-llm` on remote `agent` modules only (never local or `annotate`), `loom check` with no store write, `LOOM_WORKFLOWS` resolution, and legacy module fallback.

### S4: Migrated `workflows/stub/` across three step modules, `scripts/check.sh`, and Milestone 3 docs
Delivers: All scenarios of `The stub workflow runs as a manifest folder across three step modules`, plus `loom check` wired into `scripts/check.sh` and Milestone 3 documentation and glossary updates (`docs/roadmap.md`, `docs/design.md`, `GLOSSARY.md`, `AGENTS.md`, `README.md`, `docs/commits.md`).
Seam: Go integration tests (`-tags integration`) running `cmd/loom` end to end against real `workflows/stub/` on the local Dagger engine alongside existing legacy integration tests.
Depends on: S3
Done when: `sh scripts/check.sh` and `sh scripts/test.sh` pass with `loom check stub` and a full end-to-end `workflows/stub/` run executing separate `scope`, `research`, and `write` Dagger modules.
