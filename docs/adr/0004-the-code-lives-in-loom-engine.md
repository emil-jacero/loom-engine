# The code lives in `loom-engine`

Status: decided by the owner before step 2. Recorded 2026-11-21, approved as written 2026-11-22.

**Context.** v0 is in `ai-platform/loom-framework-v0/`. It is the CUE prototype. v1's workflows are Dagger modules, and v1 shares no code with v0.

## Decided

1. **The kernel, the workflow module, the tools module, the stub module, the evaluation and the docs are in this repo.** It is named after the component in `docs/design.md`.
2. **v0 is not imported and not cited.** No code comes from it. The docs here stand on their own and do not refer to v0's docs or ADRs (the owner, 2026-11-22).

## Considered

- **Continue in the v0 repo.** Rejected: nothing there is reused.

## Consequences

- The file tree is in `docs/program-design.md`.
- The reference reports that the evaluation checks facts against are in this repo. If it is public when the scored runs happen, a run with web search can find them (`eval/questions.md`, rule 4).
