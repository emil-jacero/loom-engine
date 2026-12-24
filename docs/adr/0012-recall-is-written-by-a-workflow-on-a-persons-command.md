# Recall is written by a workflow, on a person's command

Status: decided by the owner, 2026-11-28. Milestone 2 in `docs/roadmap.md`. The change `add-recall` built it. Trimmed on 2026-12-04 to its one architectural decision. Points 4 to 11 of the first text moved to `docs/milestones/2-feedback/decisions.md`: the form of a lesson, what the distiller reads, its decision for each lesson and the count of outcomes. The specs `lesson-distilling`, `recall-workflow`, `lesson-reading` and `snapshot-tools` hold their behaviour.

**Context.** Feedback records are stored as people gave them (ADR 0008). Recall brings them into later runs: a person says a thing once, and later runs know it. The roadmap named a small model that condenses the feedback at most daily. Two sources were read again for this decision. The research report (`docs/research/feedback-loops/report.md`) finds that lessons drift when a model rewrites them. It also finds that adding every record is harmful: results fall as flawed records build up, and a short focused input beats a long one. A first sketch passed raw records to the roles, chosen by rules of the kernel. The owner rejected it as noisy and large. The kernel never calls a model (principle 1). The decision binds the kernel, which calls no model for recall, the recall workflow in a module of its own, and every workflow whose roles read recall. The drivers, in order, are: later runs change only when a person asks for it, a person reads what recall holds before it counts, and the kernel calls no model.

## Decided

1. **Recall is written by a distillation workflow.** It is a workflow like any other, in a module of its own. A model analyses the feedback: what was observed, why, and what to tell later runs.
2. **It runs on a person's command, and only then.** No schedule rebuilds recall. The run writes the next revision of the recall artifact through a slot. That revision counts for later runs once the run is delivered (the spec `workflow-slots`).
   **Changed on 2026-12-24 by ADR 0050:** an automation that a person wrote may start it too. A person still approves the lessons at the gate before they count.
3. **One recall artifact serves all runs of one workflow in the project.**

## Considered

- **The kernel selects raw records by declared rules, and no model writes.** Rejected by the owner: at the assumed volume that is about 100 records a week, and most of them fit one report only.
- **A small model condenses the feedback into free text, at most daily,** as the roadmap had it. Rejected: nothing in free text can be checked, and a rebuild that nobody asked for changes later runs in silence.

## Consequences

- Good: later runs change only after a person starts a distiller run and that run is delivered.
- Good: the kernel calls no model for recall, so principle 1 holds.
- Bad: each distiller run is a paid model run. A research run records about 1.65 MB, which is about half a million tokens. The distiller reads cuts of a run and never a whole run.
- Bad: no feedback reaches later runs until a person runs the distiller and the run is delivered.
- Bad: a model that rewrites its own earlier text stays the main risk. The guards are the link from a lesson to its records, the command that a person gives, the decision for each lesson, which lets a text change only with a stated reason, and the message on a hand edit, which tells the distiller why a person removed a lesson.
- A distiller run waits at a gate before it is delivered, so that its delivery is the approval of the lessons. This is the agent's reading, and the plan of `add-recall` shows it.
- Confirmation: the scenarios of "A person starts a run of the recall workflow" and "A person reviews the draft at a gate" in the spec `recall-workflow` are tests. A review checks that no kernel code calls a model, and that only `loom start` creates a run of the recall workflow.

## Review when

The experiment of milestone 2 shows no gain from recall, an automation needs recall with no command, or Hearsay takes over the distilling.
