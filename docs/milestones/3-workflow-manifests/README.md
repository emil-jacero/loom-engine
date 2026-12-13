# Milestone 3: Modular workflow manifests

The roadmap describes this milestone in "3. Modular workflow manifests" (`docs/roadmap.md`).

**Status:** closed by the owner on 2026-12-13. The done-when of the roadmap held: `sh scripts/check.sh` passed with all five workflow folders valid. One gap stays open: a run's digest leaves out the modules that a step reaches through a Dagger client (`docs/program-design.md`). The owner put off its fix.

- **Decisions that are no ADRs:** `decisions.md`. It holds the points on transitions, step kinds, module references and the layout of `modules/` that moved out of ADR 0019.
- **ADRs:** 0018 and 0019 in `docs/adr/`.
- **Spec:** `openspec/specs/workflow-manifests/spec.md`.
- **Changes:** `add-workflow-manifests`, under `openspec/changes/archive/`. The change `migrate-workflows-to-manifests` migrated every workflow to a folder and removed legacy loading, `LOOM_MODULES` and `modules/stub`.
