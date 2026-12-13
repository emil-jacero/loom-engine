# Milestone 3: Modular workflow manifests

The roadmap describes this milestone in "3. Modular workflow manifests" (`docs/roadmap.md`).

- **Decisions that are no ADRs:** `decisions.md`. It holds the points on transitions, step kinds, module references and the layout of `modules/` that moved out of ADR 0019.
- **ADRs:** 0018 and 0019 in `docs/adr/`.
- **Spec:** `openspec/specs/workflow-manifests/spec.md`.
- **Changes:** `add-workflow-manifests`, under `openspec/changes/archive/`. The change `migrate-workflows-to-manifests` follows. It migrates every workflow to a folder and removes legacy loading, `LOOM_MODULES` and `modules/stub`.
