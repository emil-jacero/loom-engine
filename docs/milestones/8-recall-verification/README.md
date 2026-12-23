# Milestone 8: Recall verification

The roadmap describes this milestone in "6. Recall verification" (`docs/roadmap.md`).

**Status:** the first experiment is designed, 2026-12-23. Its programs work, and the owner set its pass marks on the same day, as they were proposed. The first scored run comes next.

- **The first experiment:** `lesson-test.md`, the question to the owner in `for-the-owner.md`, and the try on the real model in `dry-run.md`. It tests the lessons under five kinds of poor feedback, against simpler ways.
- **Decisions:** `decisions.md`, the choices behind the first experiment that a later test should know.
- **Verification methods and experiment proposal:** `verification-methods.md`. Summarises why the two milestone 2 tests left the claim unproven, lists standard ML verification methods for feedback-and-recall systems, and proposes a counter-prior contextual triage experiment.
- **Open points carried from milestone 2:** `docs/milestones/2-feedback/README.md`, under "Left open at the close".
- **Earlier results:** `docs/milestones/2-feedback/cve-look-1/result.md` and `docs/milestones/2-feedback/policy-look-1/result.md`.
- **Related milestone:** `docs/milestones/9-workflow-lab/` extends the learning loop to rewriting workflows and testing changes offline in the Lab.
- **Research:** `docs/research/feedback-loops/report.md` and `docs/loom-v1/feedback-architecture.md`.

## Seen while the first experiment was built, and left open

- **A record that is set aside does not come back.** The distiller sees a correction whole only in the round in which it is new. Three single corrections of the same kind, one in each round, may never become a lesson. The row Sparse of the first experiment will show how much that costs.
- **The distiller names its own examples in the texts of lessons,** such as "Reviewers corrected three such answers". Every later run then reads that.
