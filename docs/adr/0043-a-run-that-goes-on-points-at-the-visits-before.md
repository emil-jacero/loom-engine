# A run that goes on points at the visits before

Status: that going on makes a new run, that a table says where each step was taken from, and that the steps are not copied was decided with the plan of the Towpath thread `playback`, approved by the owner on 2026-12-24. The rest was decided by the agent, 2026-12-24, in that thread, which builds it.

**Context.** A person sees in the report that the plan was wrong. Until now they start again and pay for every step. They want to change the plan and go on from there. What a run did stands in its journal, and that never changes (principle 6).

## Decided

1. **The table `taken_visits` points at the journal of the earlier run:** at the entry that ended each visit, with the run that did it. When that run went on from another one, the rows of its own table are taken over, so each row names the run that did the work.
2. **The kernel reads a history.** It is the entries that the table points at, and then the own journal. The bundle, the gate that shows a file and the digest of a visit read it. For any other run it is the journal.
3. **A change is an entry of the new run,** `loom.change`. The history puts it in place of what the earlier visit gave. A changed answer has the time of the change.
4. **The workflow is the one in its folder now.** Loom keeps no copy of a module. When something has changed since, Loom refuses until the person says that they want it.
5. **Only a run that has ended goes on.** An open run would go on in two places.
6. **What the steps gave stays with the run that made it.** Only a changed thing becomes an artifact of the new run.
7. **A yes counts for the draft that the gate asked about** (added on 2026-12-25). A revision of a project artifact counts when a delivered run took it over as it was, unless the last answer of a person about it sent it back. One walk through the journal says which drafts a person let stand, for the revisions that count and for the refusals. Where a yes would do nothing, or would be about something else, Loom refuses to go on: when a newer revision counts already, when something that the gate asks about was changed, when the run would be bound to another artifact, and when the draft, or the step that writes the next one, starts from an older revision than the newest that counts. What is changed after the yes, for a later step, does no harm to it.

## Considered

- **Copy the entries into the new run.** Rejected: the cost of a model call would count twice, and nobody could tell a copy from a step that ran.
- **Keep the module code with each run.** Rejected for now: it would remove point 4, but the code of a step can hold large files, and no run has needed it yet.
- **Write the draft once more when the new run is delivered.** Rejected: whoever goes on from the last step of an old run, for another report, would put its old lessons over newer ones without a word.
- **Let a person change the answer at a gate itself.** Rejected: another answer can lead another way. They go on from the gate.

- **Let the question name the approved lessons that would go.** Rejected: the step does not know the newer revision, so the kernel would have to read the lessons, and a refusal says at once what helps.

## Consequences

- Good: going on costs a few rows, however large the steps were.
- Good: the earlier run is proof of what it did.
- Bad: an old run whose module was edited goes on only with the new code.
- Bad: whoever reads the journal of the new run alone does not see the steps before. The history and `loom status` show them.
- Bad: a Loom from before this one does not know the table, and it asks nothing before a push. When such a Loom starts on a store with an open run that goes on, it launches the step without what was taken over. So end the open runs that go on before you go back to an older Loom: `loom abandon`. Runs that have ended disturb nothing.
- Bad: Loom cannot always tell that a module has changed. A step that the earlier run never came to has the digest of its own module from the start, and nothing of a module which it calls.
- Confirmation: `internal/kernel/go_on_test.go`, `go_on_counts_test.go` and `go_on_drafts_test.go` beside it, and `cmd/loom/go_on_integration_test.go`.

## Review when

Loom deletes old runs: a run that another one points at must stay. Or Loom keeps the code of a step.
