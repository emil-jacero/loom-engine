# Decisions of milestone 2

This file holds decisions of milestone 2 that are not architectural decisions. Each one was a point of a record in `docs/adr/` until 2026-12-04. An ADR holds one architectural decision, so these points moved here with the forms that were rejected. The text of each point is the text of its old record, and each point keeps its old number. A spec holds the behaviour of each point. This file holds the reasons.

## The Plannotator module: the parser, the quote and the port

From ADR 0010, decided by the owner on 2026-11-27. The spec `plannotator-page` holds the behaviour.

4. **The module turns Plannotator's result into feedback records.** Plannotator returns its comments as one Markdown text. A parser in the module splits that text. A test holds a real result as a fixed sample.
5. **A quote is searched for in the file, and a quote that is not found stays on its record.** Plannotator returns the text as the browser shows it, and the file holds Markdown. The module looks for the passage in the paragraph that Plannotator names, with the Markdown syntax taken out. When the quote is still not found, the comment keeps its quote, and the kernel marks the record as failed with the reason. The person is asked to review again, and the page opens with that comment in it.
6. **The open port is accepted for now.** Dagger forwards the page's port on all network interfaces, and this version has no way to limit it to the loopback address. The page gets a random port, and the docs say to open a page only on a trusted network. Loom adds no other guard.

Considered:

- **The result comes back through a cache volume and a second call.** Rejected: the prototype read a stale result that way once, and the kernel has to ask again and again until the result is there.
- **A key that guards the page,** checked inside the container. Not taken now: the check has to pass Plannotator's live stream through.
- **A confirmation in the terminal before a result is saved.** Not taken: the owner accepts the risk on one person's machine, and it costs a key press for each review.
- **Refuse a review when one quote is not found.** Rejected: a person cannot type a review again after the page has closed.

Consequences:

- A selection across several paragraphs can end as a record that is marked as failed.

## Slots, the revision that counts and the editor

From ADR 0011, decided by the owner on 2026-11-28. Points 7 and 8 were the agent's reading of the owner's comments at the plan gate of `add-project-artifacts`, and the owner approved them in that review. The specs `workflow-slots` and `artifact-revisions` hold the behaviour. The design gives a role extra context through a named slot (`docs/design.md`).

4. **A workflow declares its slots once, for the whole workflow.** The content of a filled slot is part of the bundle that every step gets. The code of a role decides whether it puts the content in its prompt, and which part of it.
5. **A run is attached to a project artifact when it starts.** `loom start` takes a flag that names a slot and a project artifact, with a revision or with none. The kernel resolves it once, and the run records the name, the revision and the digest. Every step of the run reads that revision. A slot with no flag is empty. A flag for a slot that the workflow does not declare is refused.
6. **No command adds a revision from a run or from a file.** A run writes revisions, and a person edits.
7. **A step writes the next revision of a project artifact through a bound slot.** The workflow marks the slot as written. The same flag attaches a run that reads and a run that writes.
8. **A name with no revision means the newest revision that counts.** A revision counts when a person made it, or when the run that wrote it is delivered. The delivery of the writing run, after its gate, is the approval of the project owner.
9. **A person edits a project artifact in an editor.** One command opens the newest revision in the editor named in `EDITOR`, and a saved change becomes the next revision, with the person's why.

Considered:

- **A command that adds an artifact of a delivered run, or a file, as a revision.** Rejected by the owner: a run writes its own revisions, and a command on the side is not needed yet.
- **A default for each workflow,** so that every run gets the content with no flag. Not taken now: the owner wants the binding at the start of the run, where a person sees it. An automation holds the same value in its configuration later.
- **Each step names the slots that it reads,** and the kernel builds a bundle for each step. Not taken now: it is more topology format and more kernel code for no gain today. It fits later with no change to the flag.
- **`VISUAL` before `EDITOR`.** Rejected by the owner: one variable is enough.

Consequences:

- `loom start` gets a flag, and `loom` gets commands for artifacts. Both are public contracts.
- Context from a slot is a choice at each start. A run that is started with no flag gets none. That gives an experiment its run without the context. It also means that a person can forget the flag.
- A revision of a run that still waits at a gate is a draft. Another run reads it only when a person names its number.
- A person can write a project artifact by hand before any workflow that writes one exists.
- The record of a run shows what each slot held, which the roadmap asks for.

Review these points when an automation starts runs, the content of a slot grows too large for the bundle, or a workflow needs different content for different steps.

## The lessons and the distiller

From ADR 0012, decided by the owner on 2026-11-28. The owner added points 9 to 11 on 2026-11-28, in the first explore of `add-recall`. The owner changed points 7 and 10 on 2026-11-29, in its second explore. The specs `lesson-distilling`, `recall-workflow`, `lesson-reading` and `snapshot-tools` hold the behaviour. `docs/snapshots.md` says how the kernel passes the files of point 7.

One source of the form of a lesson: The paper "Self-Improvement Memory Enables Continual Recursive Self-Improvement" (arXiv 2611.18856v1) keeps a memory for the model that improves a system. Its entries are grouped by problem, and each holds its reason, its prediction and its outcome.

4. **A recall artifact is a list of lessons.** A lesson says what was observed, why, in which scope, which feedback records show it, a text for the roles, and what the text is expected to change. A lesson is not always a problem. Praise, a fact about the project and a preference are lessons too.
5. **The roles read only the texts.** The rest of a lesson is for the next distiller run and for people.
6. **Code checks each lesson before it counts.** Every record that a lesson names has to exist (principle 8).
7. **The distiller reads what the kernel passes to it, as files.** These are the feedback records of the target as a frozen copy, the text of each artifact that a record points at, the journal of each ended run with its conversations, and the earlier revisions of the recall artifact with their messages. Its tools list, filter and search inside those files. `docs/snapshots.md` says how the kernel passes them: as a snapshot, in a folder. The tools are a module of their own, `modules/snapshot`, so that a later workflow that learns from feedback uses them too.
8. **The distiller is allowed to read deep, and decides in each run how deep.** No check requires that it reads a conversation.
9. **The distiller returns one decision for each lesson of the earlier revision, and code builds the next revision.** A decision keeps a lesson, changes it with a reason, or drops it with a reason. A new lesson is added whole. A lesson that is kept stays the same, byte for byte, and keeps its id.
10. **Code counts the outcome of each lesson.** For each new comment and each new correction, the distiller does one of three things: it links the record to a lesson, it makes a new lesson, or it sets the record aside with a reason. A record that fits one result only is set aside. An accept and a rating need none of the three: they mark a run as reviewed. Code refuses a reply that leaves a comment or a correction out, and the review lists what was set aside. Code then counts, for each lesson, in how many reviewed runs that had the lesson a linked record still came. An outcome is a count, and never the word "fixed". The model writes no outcome.
11. **No code limits the size of the lesson texts.** The person keeps the list short at the review.

Considered:

- **A list of items with a text, a scope and their records,** with no reason and no prediction. Rejected: the next distiller run sees what was said and not why.
- **A read interface of the kernel for the distiller's tools.** Rejected: a step reads only what the kernel passes to it, and a workflow reads a snapshot (ADR 0008).
- **Only the feedback records and the list of runs.** Rejected by the owner: the distiller has to be allowed to find why a role wrote what it wrote.
- **The word "problem" for one unit.** Rejected: not every lesson is a problem, and a distiller that reads only complaints can break what people liked.
- **The model writes the whole list again in each run.** Rejected by the owner: every run then rewrites every text, a hand edit can vanish with no reason, and the research found that lessons get worse when a model rewrites them.
- **A list that only grows,** where only a person changes or removes a lesson. Rejected: a wrong lesson stays, and adding every record gave flat or falling results in the research.
- **The model judges whether a lesson worked.** Rejected: the number is then the opinion of a model about its own lesson.
- **A word limit on the lesson texts, checked by code.** This was the agent's recommendation. Rejected by the owner: there is no number to guess, and the review keeps the list short.
- **Every comment and every correction ends in a lesson.** This was point 10 at first. Rejected by the owner: most feedback fits one result only, and a rule with no way out makes a lesson of each remark.
- **Code checks no coverage of the records.** Rejected by the owner: a record vanishes with no trace, and the count loses its base.
- **The tools inside the recall module, or in the module of the web tools.** Rejected by the owner: the tools read a folder that the kernel writes for every workflow that learns from feedback, and only the form with a module of their own ran in the prototype.

Consequences:

- The reason in a lesson is a guess of a model. Naming the cause of a failure is the weakest step in the research. A lesson therefore carries a prediction, and later feedback confirms or refutes it.
- The paper tested its memory with automatic scores and no person. Its use with feedback from people is an inference.
- The count rests on the model linking a record to the right lesson, and on people reviewing runs. With little feedback the numbers stay small.
- The distiller is able to set aside a record that mattered. The person sees that only at the review, in the list of what was set aside.
- An older design note said that recall has a token budget (`docs/research/loom-v1/feedback.md`). Point 11 replaces that sentence.
- The format of a lesson is a contract between the recall workflow and each workflow that reads it. The kernel does not know it.

Review these points when a recall artifact grows past what a prompt holds well, or a second workflow reads lessons.
