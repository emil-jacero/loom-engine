# A run that learns from feedback names its target in its question, and reads a snapshot as a folder

Status: decided by the owner, 2026-11-28, in the explore of `add-recall`. Points 1, 4, 5 and 6 are choices of the agent in that explore, and the owner approved them at the plan gate of `add-snapshots` on the same day. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-snapshots`.

**Context.** A workflow never reads the feedback table. When a run that learns from feedback starts, the kernel writes the records that it selects as one artifact, and the run names that digest (ADR 0008). The distiller reads files that the kernel passes to it, with tools that search inside those files, and one recall artifact serves the runs of one workflow (ADR 0012). Nothing said how the kernel learns which workflow a run learns from, or in which form a step gets the files. `loom start` takes a module, a question and the `--slot` flag (ADR 0011). A step gets one file, the bundle. The journal of one research run is about 1.65 MB, and 18 runs hold 27 MB. A prototype on Dagger v1.0.0-beta.28 showed three things. A Dagger call hands a folder of the host to a module function. A folder of 32 MB takes 3.5 s on the first call. A tools object of a second module reads a file of that folder. The kernel knows no workflow (principle 7), and a step starts from the record (principle 6).

## Decided

1. **A workflow declares that it reads a snapshot.** The declaration is part of the topology. A step that reads the snapshot names the argument of its function that takes it.
2. **The question of such a run names the workflow to learn from.** `loom start modules/recall "deep-research"` learns from the runs of deep-research. A name that no run in the store has is refused, and no run is created.
3. **`loom start` takes the flag `--prompt` for a person's text beside the question.** The flag works for every workflow. The input of the run holds the text, and every step finds it there. It is added context for the roles. It does not replace the prompt that the code of a role builds.
4. **The kernel freezes the snapshot when the run is created.** It writes one file. The file holds the feedback records of the runs of that workflow, the list of those runs with the last journal record of each, and the revisions with their whys of each project artifact that the run bound. The file is an artifact, and the run start record names its digest.
5. **A step gets the snapshot as a folder, beside the bundle.** The folder holds that file, the journal of each listed run up to its named record, and the content of each artifact that a record or a listed revision points at.
6. **Only the one file is copied.** A journal only grows, and an artifact never changes. So a journal up to a named record, and a file under its digest, are frozen with no copy. The kernel writes them into the folder again at each launch.
7. **The kernel reads no content.** It selects by the name of the workflow, and it passes files. What a lesson is, and what a role does with a record, lives in the modules.

## Considered

- **A flag `--snapshot <workflow>`, with the question free for an instruction.** This was the agent's recommendation. Rejected by the owner: the workflow to learn from is the subject of the run, so it is the argument of the command, and the instruction is an optional text.
- **The whole store, with no target for the kernel,** and a distiller that filters with its tools. Not taken: the folder grows with every run of every workflow, and the target is then a model's reading of a sentence.
- **Everything in the bundle.** Rejected: every step reads the bundle whole, and the journals are tens of megabytes.
- **One file that holds everything.** Not taken: a folder needs no archive format, and a tool reads one file at a time.
- **A copy of every file into the artifact store at each start.** Rejected: that is 27 MB for 18 runs, again at each start, for data that never changes.
- **A read interface of the kernel for the tools.** Rejected in ADR 0012.
- **`--comment` as the name of the flag,** the word that `loom answer` uses. Rejected by the owner, who chose `--prompt`.

## Consequences

- `loom start` and the topology format change, and the layout of the folder is new. All three are public contracts. The layout binds the kernel and every workflow that learns from feedback.
- For a workflow that declares a snapshot, the question has a fixed meaning. A later change of that meaning breaks the command.
- A person steers such a run before it starts with `--prompt`, and after its first draft at its gate.
- A run that learns from two workflows has no form yet.
- The folder is written at each launch. Its size grows with the runs of the target workflow.
- The frozen file is the record of what the run read. A feedback record that is added after the start is not in it.
- A later workflow that learns from feedback, such as an ADR writer, uses the same declaration and the same folder.

## Review when

A run has to learn from more than one workflow, an automation starts a run that learns from feedback, the folder of one workflow grows past what a launch passes in a few seconds, or a second machine holds a part of the store.
