# Recall is distilled by a workflow, on command, into lessons

Status: decided by the owner, 2026-11-28. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-recall`. The owner added points 9 to 11 on 2026-11-28, in the first explore of `add-recall`. The owner changed points 7 and 10 on 2026-11-29, in its second explore. That change is not planned yet.

**Context.** Feedback records are stored as people gave them (ADR 0008). Recall brings them into later runs: a person says a thing once, and later runs know it. The roadmap named a small model that condenses the feedback at most daily. Two sources were read again for this decision. The research report (`docs/research/feedback-loops/report.md`) finds that lessons drift when a model rewrites them. It also finds that adding every record is harmful: results fall as flawed records build up, and a short focused input beats a long one. The paper "Self-Improvement Memory Enables Continual Recursive Self-Improvement" (arXiv 2611.18856v1) keeps a memory for the model that improves a system. Its entries are grouped by problem, and each holds its reason, its prediction and its outcome. A first sketch passed raw records to the roles, chosen by rules of the kernel. The owner rejected it as noisy and large. The kernel never calls a model (principle 1), and a project artifact holds what a slot receives (ADR 0011).

## Decided

1. **Recall is written by a distillation workflow.** It is a workflow like any other, in a module of its own. A model analyses the feedback: what was observed, why, and what to tell later runs.
2. **It runs on a person's command, and only then.** No schedule rebuilds recall. The run writes the next revision of the recall artifact through a slot. That revision counts for later runs once the run is delivered (ADR 0011).
3. **One recall artifact serves all runs of one workflow in the project.**
4. **A recall artifact is a list of lessons.** A lesson says what was observed, why, in which scope, which feedback records show it, a text for the roles, and what the text is expected to change. A lesson is not always a problem. Praise, a fact about the project and a preference are lessons too.
5. **The roles read only the texts.** The rest of a lesson is for the next distiller run and for people.
6. **Code checks each lesson before it counts.** Every record that a lesson names has to exist (principle 8).
7. **The distiller reads what the kernel passes to it, as files.** These are the feedback records of the target as a frozen copy, the text of each artifact that a record points at, the journal of each ended run with its conversations, and the earlier revisions of the recall artifact with their messages. Its tools list, filter and search inside those files. ADR 0013 says how the kernel passes them: as a snapshot, in a folder. The tools are a module of their own, `modules/snapshot`, so that a later workflow that learns from feedback uses them too.
8. **The distiller is allowed to read deep, and decides in each run how deep.** No check requires that it reads a conversation.
9. **The distiller returns one decision for each lesson of the earlier revision, and code builds the next revision.** A decision keeps a lesson, changes it with a reason, or drops it with a reason. A new lesson is added whole. A lesson that is kept stays the same, byte for byte, and keeps its id.
10. **Code counts the outcome of each lesson.** For each new comment and each new correction, the distiller does one of three things: it links the record to a lesson, it makes a new lesson, or it sets the record aside with a reason. A record that fits one result only is set aside. An accept and a rating need none of the three: they mark a run as reviewed. Code refuses a reply that leaves a comment or a correction out, and the review lists what was set aside. Code then counts, for each lesson, in how many reviewed runs that had the lesson a linked record still came. An outcome is a count, and never the word "fixed". The model writes no outcome.
11. **No code limits the size of the lesson texts.** The person keeps the list short at the review.

## Considered

- **The kernel selects raw records by declared rules, and no model writes.** Rejected by the owner: at the assumed volume that is about 100 records a week, and most of them fit one report only.
- **A small model condenses the feedback into free text, at most daily,** as the roadmap had it. Rejected: nothing in free text can be checked, and a rebuild that nobody asked for changes later runs in silence.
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

## Consequences

- The sentence of the roadmap on recall changes. There is no daily rebuild, and a workflow takes the place of the small condensing model.
- Each distiller run is a paid model run. A research run records about 1.65 MB, which is about half a million tokens. The distiller reads cuts of a run and never a whole run.
- The reason in a lesson is a guess of a model. Naming the cause of a failure is the weakest step in the research. A lesson therefore carries a prediction, and later feedback confirms or refutes it.
- The paper tested its memory with automatic scores and no person. Its use with feedback from people is an inference.
- A model that rewrites its own earlier text stays the main risk. The guards are the link from a lesson to its records, the command that a person gives, the decision for each lesson, which lets a text change only with a stated reason, and the message on a hand edit, which tells the distiller why a person removed a lesson.
- The count rests on the model linking a record to the right lesson, and on people reviewing runs. With little feedback the numbers stay small.
- The distiller is able to set aside a record that mattered. The person sees that only at the review, in the list of what was set aside.
- A distiller run waits at a gate before it is delivered, so that its delivery is the approval that ADR 0011 names. This is the agent's reading, and the plan of `add-recall` shows it.
- An older design note said that recall has a token budget (`docs/research/loom-v1/feedback.md`). Point 11 replaces that sentence.
- The format of a lesson is a contract between the recall workflow and each workflow that reads it. The kernel does not know it.

## Review when

The experiment of milestone 2 shows no gain from recall, a recall artifact grows past what a prompt holds well, a second workflow reads lessons, an automation needs recall with no command, or Hearsay takes over the distilling.
