# Milestone 8: Recall verification

The roadmap describes this milestone in "8. Recall verification" (`docs/roadmap.md`).

**Status:** closed by the owner on 2026-12-24. The done-when of the roadmap held: the one experiment chosen met all five of its pass marks, which the owner had set the day before (`lesson-look-1/result.md`). "Left open at the close" below holds what is still to find out.

- **The first experiment:** `lesson-test.md`, the question to the owner in `for-the-owner.md`, and the try on the real model in `dry-run.md`. It tests the lessons under five kinds of poor feedback, against simpler ways.
- **Its result:** `lesson-look-1/result.md`, with all numbers in `lesson-look-1/numbers.json`.
- **Decisions:** `decisions.md`, the choices behind the first experiment that a later test should know.
- **Verification methods and experiment proposal:** `verification-methods.md`. Summarises why the two milestone 2 tests left the claim unproven, lists standard ML verification methods for feedback-and-recall systems, and proposes a counter-prior contextual triage experiment.
- **Open points carried from milestone 2:** `docs/milestones/2-feedback/README.md`, under "Left open at the close".
- **Earlier results:** `docs/milestones/2-feedback/cve-look-1/result.md` and `docs/milestones/2-feedback/policy-look-1/result.md`.
- **Related milestone:** `docs/milestones/9-workflow-lab/` extends the learning loop to rewriting workflows and testing changes offline in the Lab.
- **Research:** `docs/research/feedback-loops/report.md` and `docs/loom-v1/feedback-architecture.md`.

## Left open at the close

None of these points has a plan yet.

- **One-sided feedback.** When the person sees only the answers that the agent wants to act on, an agent that says no too often is never corrected. In the test the lessons were then about level with a plain list of all reviews, and in one company they hardly helped. To try: show the person a few of the skipped answers too, and test whether that helps.
- **Feedback from real people.** Code played the person in the test. A test with people needs real runs, such as those of the software workflow of milestone 6.

- **A record that is set aside does not come back.** The distiller sees a correction whole only in the round in which it is new. Three single corrections of the same kind, one in each round, may never become a lesson. With Sparse feedback the lessons still closed 93% of the gap, so it cost little there. One-sided feedback gives fewer corrections still, and there it was not measured apart.
- **The distiller names its own examples in the texts of lessons,** such as "Reviewers corrected three such answers". Every later run then reads that.
