# Every artifact has revisions, and a slot binds a run to a project artifact

Status: decided by the owner, 2026-11-28, and changed by the owner the same day at the plan gate of `add-project-artifacts`. Points 3, 7 and 8 were the agent's reading of the owner's comments there, and the owner approved them in that review. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-project-artifacts`.

**Context.** Milestone 2 has to bring what people said about earlier results into later runs. The design gives a role extra context through a named slot (`docs/design.md`). Until now an artifact was a file named by its digest, with a name only in the end record of the step that wrote it. A step that wrote the same artifact again replaced it in practice, and nothing said why. Nothing above a run had a name, so a run had no way to receive a text that another run, or a person, wrote. The owner wants an artifact system that handles revisions for every artifact: a run writes the same artifact several times, such as a plan after each round of comments, and a person moves between the revisions. Loom has no project concept and one user, so a project is the store on one machine for now. Artifacts never change (principle 9), and the kernel knows no workflow (principle 7).

## Decided

1. **Every artifact has a name that is unique in the project, and a list of revisions.** A run's own artifact is named by its run. A project artifact has a plain name and is shared across runs. A project is the store, for now.
2. **Every artifact that a step returns is a revision.** A run that writes the same artifact again adds the next revision. A revision is a file that never changes, stored under its digest. The list only grows.
3. **Every revision carries a why,** also one from an agent or a workflow. Each artifact in the envelope that a step returns needs it. For each revision the list holds its number, its digest, its maker, its time and its why. A maker is a run with its step, or a person.
4. **A workflow declares its slots once, for the whole workflow.** The content of a filled slot is part of the bundle that every step gets. The code of a role decides whether it puts the content in its prompt, and which part of it.
5. **A run is attached to a project artifact when it starts.** `loom start` takes a flag that names a slot and a project artifact, with a revision or with none. The kernel resolves it once, and the run records the name, the revision and the digest. Every step of the run reads that revision. A slot with no flag is empty. A flag for a slot that the workflow does not declare is refused.
6. **No command adds a revision from a run or from a file.** A run writes revisions, and a person edits.
7. **A step writes the next revision of a project artifact through a bound slot.** The workflow marks the slot as written. The same flag attaches a run that reads and a run that writes.
8. **A name with no revision means the newest revision that counts.** A revision counts when a person made it, or when the run that wrote it is delivered. The delivery of the writing run, after its gate, is the approval of the project owner.
9. **A person edits a project artifact in an editor.** One command opens the newest revision in the editor named in `EDITOR`, and a saved change becomes the next revision, with the person's why.

## Considered

- **Revisions only for what a slot receives,** with a run's own artifacts left as they were. This was the first plan. Rejected by the owner: a run edits the same artifact several times, and that is what a revision system is for.
- **A command that adds an artifact of a delivered run, or a file, as a revision.** Rejected by the owner: a run writes its own revisions, and a command on the side is not needed yet.
- **A why only on a revision made by hand.** Rejected by the owner: every revision says why it was written.
- **A binding of a slot to a digest, with no name.** Rejected: nothing names the thing that changes over time, and its history is only a list of digests.
- **A default for each workflow,** so that every run gets the content with no flag. Not taken now: the owner wants the binding at the start of the run, where a person sees it. An automation holds the same value in its configuration later.
- **Each step names the slots that it reads,** and the kernel builds a bundle for each step. Not taken now: it is more topology format and more kernel code for no gain today. It fits later with no change to the flag.
- **A pointer that a person moves to any revision.** Rejected: a list that only grows keeps who changed what and when, and a run names any revision itself.
- **`VISUAL` before `EDITOR`.** Rejected by the owner: one variable is enough.

## Consequences

- The envelope that a step returns breaks: an artifact with no why fails the launch. Every module that returns an artifact is changed.
- The store gets one table. The schema of the store is a public contract.
- `loom start` gets a flag, and `loom` gets commands for artifacts. Both are public contracts.
- Context from a slot is a choice at each start. A run that is started with no flag gets none. That gives an experiment its run without the context. It also means that a person can forget the flag.
- A revision of a run that still waits at a gate is a draft. Another run reads it only when a person names its number.
- The kernel stores a revision as plain text and does not check the content. A broken hand edit shows when a run reads it.
- A person can write a project artifact by hand before any workflow that writes one exists.
- The record of a run shows what each slot held, which the roadmap asks for.

## Review when

Loom gets a project concept or a second user, an automation starts runs, the content of a slot grows too large for the bundle, a workflow needs different content for different steps, or a role writes artifacts through a tool of its own.
