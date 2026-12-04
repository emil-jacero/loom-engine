# Every artifact has a name and a list of revisions

Status: decided by the owner, 2026-11-28, and changed by the owner the same day at the plan gate of `add-project-artifacts`. Point 3 was the agent's reading of the owner's comments there, and the owner approved it in that review. Milestone 2 in `docs/roadmap.md`. The change `add-project-artifacts` built it. Trimmed on 2026-12-04 to its one architectural decision. The slots, the binding of a run at its start, the rule for the newest revision that counts and the editor moved to `docs/milestones/2-feedback/decisions.md`. The specs `workflow-slots` and `artifact-revisions` hold their behaviour.

**Context.** Until now an artifact was a file named by its digest, with a name only in the end record of the step that wrote it. A step that wrote the same artifact again replaced it in practice, and nothing said why. Nothing above a run had a name, so a run had no way to receive a text that another run, or a person, wrote. The owner wants an artifact system that handles revisions for every artifact: a run writes the same artifact several times, such as a plan after each round of comments, and a person moves between the revisions. Loom has no project concept and one user, so a project is the store on one machine for now. Artifacts never change (principle 9). The decision binds the store, the envelope that every step returns, and every module that returns an artifact. The drivers, in order, are: the store shows who changed an artifact, when and why, a thing that changes over time has a name that a run or a person can point at, and a stored file never changes.

## Decided

1. **Every artifact has a name that is unique in the project, and a list of revisions.** A run's own artifact is named by its run. A project artifact has a plain name and is shared across runs. A project is the store, for now.
2. **Every artifact that a step returns is a revision.** A run that writes the same artifact again adds the next revision. A revision is a file that never changes, stored under its digest. The list only grows.
3. **Every revision carries a why,** also one from an agent or a workflow. Each artifact in the envelope that a step returns needs it. For each revision the list holds its number, its digest, its maker, its time and its why. A maker is a run with its step, or a person.

## Considered

- **Revisions only for what a slot receives,** with a run's own artifacts left as they were. This was the first plan. Rejected by the owner: a run edits the same artifact several times, and that is what a revision system is for.
- **A why only on a revision made by hand.** Rejected by the owner: every revision says why it was written.
- **A binding of a slot to a digest, with no name.** Rejected: nothing names the thing that changes over time, and its history is only a list of digests.
- **A pointer that a person moves to any revision.** Rejected: a list that only grows keeps who changed what and when, and a run names any revision itself.

## Consequences

- Good: the list of an artifact shows each revision with its number, its digest, its maker, its time and its why.
- Good: a run or a person names a project artifact, and any revision of it.
- Bad: the envelope that a step returns breaks. An artifact with no why fails the launch. Every module that returns an artifact is changed.
- Bad: the store gets one table. The schema of the store is a public contract.
- Bad: the kernel stores a revision as plain text and does not check the content. A broken hand edit shows when a run reads it.
- Confirmation: the scenarios of "An artifact has a name that is unique in the project and a list of revisions", "Every artifact that a step returns is a revision" and "A step gives a why for each artifact that it returns" in the spec `artifact-revisions` are tests.

## Review when

Loom gets a project concept or a second user, or a role writes artifacts through a tool of its own.
