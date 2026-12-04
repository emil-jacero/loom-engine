# Decisions of milestone 3

This file holds decisions of milestone 3 that are not architectural decisions. Each one was a point of ADR 0019 until 2026-12-04. An ADR holds one architectural decision, so these points moved here with the forms that were rejected. The text of each point is the text of the old record, and each point keeps its old number. The spec `workflow-manifests` holds the behaviour. This file holds the reasons.

## Transitions, step kinds, module references and the layout of the modules

From ADR 0019, decided by the owner on 2026-12-02, in the explore of `workflow-manifests`.

3. **Steps are a JSON map with explicit `entry` and per-step `"on"` transitions.** The manifest declares `"schema": "loom.workflow/v1"`, `"entry"`, and `"steps"` as a map keyed by step id. Each step maps handled outcomes or gate answers in `"on"` to another step id, `"deliver"` or `"abandon"` (unmapped outcomes default to `"abandon"`). For `agent` steps, allowed `"on"` keys are Loom's closed outcome set (`done`, `ask`, `escalate`, `limit`, `invalid`). For `gate` steps, allowed keys are the gate's declared `answers` (plus `limit` when `max_visits` is set). Every cycle in the graph must hold a step with `max_visits > 0`.
4. **Milestone 3 executes `agent` and `gate` steps.** `agent` denotes an LLM-backed workflow step (the old long-lived looping Agent concept leaves `loom-engine` for a separate system). The manifest schema is shaped so `process` and nested `workflow` step kinds slot into milestone 4 without breaking `v1`.
5. **Module references are resolved, checked and pinned at `loom start` (and checked by `loom check`).** Local paths resolve relative to the workflow folder to absolute paths and must contain `dagger-module.toml`. Remote Git refs must carry an explicit `@ref`. `loom start` stores the combined digest in `module_digest` and every step's resolved ref and digest in the `loom.run.start` journal record. `loom serve` passes `--allow-llm <ref>` only for remote `agent` modules, never for `annotate` pages.
6. **Two-tier module layout in the repository.** Shared cross-workflow capabilities (`modules/tools`, `modules/snapshot`, `modules/plannotator`, and the plain Python library `modules/role`) stay in root `modules/`. Domain-specific step modules live inside their workflow folder (`workflows/<name>/modules/<step>/`). A generic agent module is promoted to root `modules/` only once two workflows genuinely share it.

Considered:

- **Keeping `next`, `continue_on` and `jumps` instead of one `"on"` map.** Rejected by the owner: a JSON map has no implicit order, and one `"on"` map puts every transition of a step in one place.
- **Lazy relative-path resolution at `loom serve` time, hashing only the workflow folder.** Rejected by the owner: external local modules (such as `plannotator` or shared step modules) would be missed by the run digest, and broken paths would fail after a gate wait instead of at `loom start`.
- **Flat global `modules/` catalog or extracting generic config-driven agent modules immediately in milestone 3.** Rejected by the owner: keeping domain steps inside each workflow folder preserves publishability and avoids premature generalization on already-tuned workflows.

Consequences:

- Good: `loom check` validates manifests, graphs and module references before a run starts or a commit lands.
- Bad: waiting runs store resolved absolute paths for local step modules, so moving a local checkout while a run waits breaks that run.
- OCI distribution and offline bundling stay out of milestone 3; Dagger v1.0.0-beta.28 does not load modules from OCI registries.
