# A workflow is a folder with a JSON manifest whose steps are Dagger modules

Status: decided by the owner, 2026-12-02, in the explore of `workflow-manifests`. Milestone 3 in `docs/roadmap.md`. The change `add-workflow-manifests` built the first part. The change `migrate-workflows-to-manifests` migrated every workflow and removed legacy loading. Trimmed on 2026-12-04 to its one architectural decision. The form of the transitions, the step kinds of milestone 3, the pinning of module references and the layout of `modules/` moved to `docs/milestones/3-workflow-manifests/decisions.md`. The spec `workflow-manifests` holds their behaviour.

**Context.** Before milestone 3, each Loom workflow was one Python Dagger module whose `workflow()` function returned a topology JSON array and whose other functions implemented every step of that workflow. That shape tied every step of a workflow into one module, coupled the topology to Python code and made it hard to publish a workflow folder or compose reusable step modules across workflows. A prototype check on Dagger v1.0.0-beta.28 confirmed that `dagger api call --silent -m <ref>` loads standalone `dagger-module.toml` modules directly from local paths or remote Git refs (`host/org/repo[/subpath]@ref`), rejects workspace aliases and OCI references, and requires `--allow-llm` for remote modules that call Dagger's LLM API. This decision binds `internal/kernel` (`Topology`, `Next`, `Runner`, `Store`), `cmd/loom` (`start`, `check`, `serve`, `open`, `review`) and every workflow and step module in the repository. The drivers, in order, are: plug-and-play step modularity, publishable self-contained workflow folders ready for future nested workflows, and keeping Dagger module resolution simple and direct.

## Decided

1. **A workflow is a folder holding `workflow.json` and optional local step modules.** A person starts or checks a workflow by folder path or by short name under `LOOM_WORKFLOWS` (default `workflows`). A manifest may reference both its own local step modules and external local or remote Git modules.
2. **Each `agent` step is one standalone Dagger module exposing one fixed entry function, `run`.** The manifest names `"module"` on an `agent` step and no `"function"` field. A step takes the bundle (plus any declared `secrets` and `snapshot`) and returns the step envelope. An optional `"config"` JSON object on a step is passed unchanged in `bundle.config`, so one reusable module can be configured differently per step or workflow without kernel involvement (principle 7).

## Considered

- **Standalone manifest file (`workflows/<name>.json`) pointing into a shared `modules/` tree.** Rejected by the owner: a workflow folder (`workflows/<name>/`) is a publishable unit that can travel with its own step modules and later be consumed by another workflow as a nested workflow.
- **Optional `"function"` field on `agent` steps, or keeping multi-step workflows in one monolithic module.** Rejected by the owner: a fixed `run` entry function enforces a uniform plug-and-play contract across every step module and exercises per-step module dispatch across `deep-research` and `stub`.
- **Dagger workspace aliases in `dagger.toml` (`-W <dir> -m <alias>`).** Refuted by the Dagger v1.0.0-beta.28 spike: `dagger api call -W` does not resolve workspace module aliases and `dagger install` rejects `dagger-module.toml` directories. Direct module refs match how Dagger actually works.

## Consequences

- Good: workflows become declarative, CUE-validated data artifacts (ADR 0018) that compose local and remote Dagger step modules with one uniform `run` contract.
- Good: dependencies narrow per step (for example, only `deep-research`'s `research` step depends on `modules/tools`, not `scope` or `write`).
- Bad: multi-step workflows such as `deep-research` and `stub` split into multiple Dagger module folders, each with its own `dagger-module.toml`, `pyproject.toml`, generated `sdk/` and `dagger.toml` scope.
- Bad: this is a breaking change to the topology format, `loom start`, and step module entry points. Milestone 3 ships it in two changes: `add-workflow-manifests` kept legacy `workflow()` loading temporarily alongside manifests so existing integration tests stayed green, and `migrate-workflows-to-manifests` migrated every workflow and removed legacy `workflow()` loading.
- Confirmation: unit tests in `internal/kernel` verify CUE validation, graph checks, transitions, module resolution and `bundle.config`; `loom check` validates every workflow under `workflows/`; integration tests run `workflows/stub/` end to end across separate `scope`, `research` and `write` Dagger modules on a local engine.

## Review when

Dagger adds native OCI module loading or changes `dagger api call -m` / `--allow-llm` semantics, milestone 6 adds `process` or nested `workflow` step kinds, or per-step Dagger module generation becomes a bottleneck across many workflows.
