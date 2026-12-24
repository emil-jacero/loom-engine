# An automation that a person wrote may start recall

Status: decided by the owner, 2026-12-24. It replaces the first two sentences of point 2 of ADR 0012. The rest of ADR 0012 stands.

**Context.** ADR 0012 let recall run on a person's command only: "No schedule rebuilds recall." It named two drivers for that: later runs change only when a person asks for it, and a person reads what recall holds before it counts. Since then `loom-platform` can start runs by itself. The owner approved an automation that turns the corrections of the day before into lessons every morning. ADR 0012 names this case under "Review when". The decision binds the recall workflow and every program that starts it.

## Decided

1. **A person starts recall, with the command or through an automation that this person wrote.** Writing the automation is how the person asks for it. No other program, and no model, starts recall by itself.
2. **No lesson counts before a person approved it.** The run waits at the gate `review`, whoever started it. Later runs read the new lessons only after the answer `approve`.
3. **A run that finds nothing new is no failure.** It ends as delivered, asks no model and nobody, and leaves the lessons as they are (the spec `recall-workflow`). So an automation can start recall also on a day with no correction.

## Considered

- **Only on a person's command,** as ADR 0012 had it. Rejected by the owner: corrections change nothing until the person thinks of the command. The approval of each lesson is what protects the person, and it stays.
- **A schedule inside the kernel.** Not looked at again: the kernel starts nothing by itself, and an automation belongs to `loom-platform`.

## Consequences

- Good: new lessons wait for the person after a day with corrections, and nobody has to think of a command.
- Bad: a run that finds something new calls a model and costs money without a command for it. The budget of the automation limits that.
- Bad: lessons that wait for an answer do not count yet. A second run in that time reads the same corrections as new, calls the model again, and leaves a second draft at the gate. So the owner decided on 2026-12-24 that an automation with a set time starts no run while its last one waits for an answer. `loom-platform` holds that rule, and not the engine: a run that a person starts by hand still makes a second draft.
- The engine does not know who may start recall. `loom-platform` follows an automation only in a revision that a person wrote. The run says which automation started it, in `started_by`.
- Confirmation: `TestARecallRunWithNothingNewIsDeliveredAndLeavesTheLessons` in `internal/kernel`, and the scenarios of "A person reviews the draft at a gate" in the spec `recall-workflow`.

## Review when

Drafts pile up at the gate all the same, or an automation is to approve lessons itself.
