# Snapshots

Status: reference, 2026-11-29. It describes what the change `add-snapshots` built. ADR 0008 holds the decision that a workflow reads a snapshot and never the feedback table. The other decisions are on this page, in "What was decided, and what was rejected". The exact behaviour is in `openspec/specs/snapshots/spec.md`. The command examples and the full list of fields are in "Snapshots" in `docs/reference.md`.

This page says what a snapshot is, why Loom has it and how it works, from the start of a run to the launch of a step.

## What a snapshot is

A snapshot is a frozen copy of the feedback and the run records of one workflow. Loom makes it when a run that learns from them starts. That run records what was frozen.

Three words go with it:

| Word | Meaning |
|---|---|
| Snapshot | The frozen copy as a whole: what one run may read of the past of one workflow. |
| Frozen file | One JSON file that lists what the snapshot holds. Loom writes it once, when the run is created, and stores it under its digest. |
| Snapshot folder | The form in which a step receives the snapshot: the frozen file, the journals and the artifacts that it points at. |

A snapshot is the reading material of one run. Its frozen file is also an artifact of that run, `<run>/snapshot` ("Artifacts and revisions" in `docs/reference.md`).

## Why it exists

Milestone 2 of `docs/roadmap.md` passes when what people said about one run changes the next run. For that, a workflow has to read what people said. A snapshot is how it reads.

Loom could let a workflow read the feedback store directly. It does not, for five reasons.

1. **A run reads a fixed past.** People add feedback at any time. A run that reads the live store sees different records at each step. With a snapshot, every step and every launch of a run reads the same records. A comment that arrives during the run changes nothing in it.
2. **The record says what the run learned from.** The run start record names the digest of the frozen file. A person who reads a lesson later can open that file and see which records it came from. Nothing has to be rebuilt from the state of the store at some earlier time.
3. **A step starts from the record.** A step knows only what the kernel passes to it (principle 6 of `docs/principles.md`). A snapshot is passed. A read of the store from inside a step would be a second way in, which Loom does not have.
4. **The kernel knows no workflow.** The kernel selects by one name, the name of the workflow to learn from, and passes files (principle 7). It reads no journal body and no artifact content. What a lesson is, and what a role does with a record, lives in the modules.
5. **The records are too large for the bundle.** Every step reads the bundle whole. The journal of one research run is about 1.65 MB, and 18 runs hold 27 MB. A folder lets a role open one file at a time with its tools.

"What was decided, and what was rejected" below lists the forms that were rejected, such as one large file, a copy of every file at each start, and a read interface of the kernel.

## How it works

A snapshot goes through five stages.

### 1. A workflow declares that it reads a snapshot

The topology gets a `snapshot` block with a description. Each step that reads the snapshot names the argument of its function that takes the folder.

```
{
  "schema": "loom.workflow/v1",
  "name": "read-records",
  "entry": "read",
  "snapshot": {"description": "The feedback on the runs of one workflow."},
  "steps": {
    "read": {
      "kind": "agent",
      "module": "./modules/read",
      "takes": [],
      "gives": [
        {"name": "workflow", "media_type": "application/json"},
        {"name": "feedback", "media_type": "application/json"}
      ],
      "snapshot": "records",
      "on": {"done": "deliver"}
    }
  }
}
```

Loom checks the declaration when a run starts. Only an agent or process step names an argument. A workflow with no `snapshot` block works as before.

### 2. The question names the workflow to learn from

For a workflow with a `snapshot` block, the question of a run has a fixed meaning. It is the name of the workflow to learn from.

```
./loom start <workflow> "deep-research" --prompt "Look at the comments on sources first."
```

- At least one run in the store has to have that name. Loom refuses any other question and creates no run.
- A person's own instruction goes in `--prompt`. Loom never reads that text as a name.
- A workflow can learn from its own runs. The new run is not in its own snapshot.

### 3. Loom freezes the snapshot when the run is created

Loom reads the store once, in one transaction, and writes the frozen file. The file has four fields.

| Field | Holds |
|---|---|
| `workflow` | The name of the workflow to learn from. |
| `runs` | Every run of that workflow, in any status, with what it was started with and the number of its last journal record, `journal_end`. |
| `feedback` | The feedback records of those runs, in the order of the store. |
| `revisions` | Every revision, with its maker and its why, of each project artifact that the new run bound to a memory. A pointer also has its storage kind, `git` or `oci`. |

Loom stores the frozen file in the artifact folder under its digest, before it creates the run. The file never changes. It holds no time of its own, so two runs that freeze the same content name the same digest.

Only this one file is copied. A journal only grows, and an artifact never changes. So a journal up to a named record, and a file under its digest, are already frozen. The frozen file points at them. A pointer has no file. The frozen file holds its content id, which cannot change.

### 4. The run records what it froze

The run start record names the workflow and the digest, in the field `snapshot` of its attributes. `loom status <run>` prints them:

```
snapshot  <workflow>, digest <digest>: <artifact folder>/<digest>
```

The journal gets no new event, and the store gets no new table.

### 5. A step receives the snapshot as a folder

At each launch of a step that names a snapshot argument, Loom writes the folder and passes it beside the bundle.

```
snapshot.json             the frozen file
journals/<run id>.jsonl   the journal of one listed run, up to journal_end
artifacts/<digest>        the content of one artifact
```

- Loom builds the folder from the run start record, never from the newest state of the store. So a second launch gets the same content as the first.
- A journal file holds the model call entries of its run with the digests of their bodies. The folder holds no body of a model call (ADR 0022).
- `artifacts` holds each artifact that a listed feedback record or a listed revision points at, except for a pointer, which has no file. Any other artifact is left out.
- Loom removes the folder after the launch.
- The function takes the folder as an argument of the Dagger type `Directory`. A step that names no argument gets the bundle only.

## What a snapshot guarantees

- The frozen file of a run never changes, and its digest is in the record of the run.
- Every launch of every step of one run reads the same content.
- A feedback record, a journal record or a revision that is written after the start of the run is not in its snapshot.
- Loom changes no row of the store when it freezes a snapshot.
- Loom passes journal bodies and artifact content unchanged, and reads neither.

## Limits

- A run learns from one workflow. A run that learns from two has no form yet.
- Two modules that return the same workflow name count as one workflow.
- The frozen file holds the status of the runs of the named workflow only. A revision that a run of another workflow made names a maker whose status is not in the file.
- The input of the run keeps the question as typed. The frozen file holds the name with the spaces at its ends removed. A step reads the name from `workflow` in the frozen file.
- The folder is written again at each launch. Its size grows with the runs of the workflow to learn from.
- A folder that Loom cannot build is a kernel error. It stops `loom serve`, as a bundle that cannot be built does.
- The workflow `recall` of `workflows/recall` declares a snapshot. It is the first workflow in this repo that learns from one (ADR 0012). The function `run` of `test/modules/read-snapshot` reads a snapshot in an integration test and calls no model.

## What was decided, and what was rejected

The owner decided the form of a snapshot on 2026-11-28, in the explore of `add-recall`. The stages above describe that form. The declaration in the topology, the frozen file, the folder and the copy of only one file were choices of the agent in that explore, and the owner approved them at the plan gate of `add-snapshots` on the same day. A prototype on Dagger v1.0.0-beta.28 showed three things first. A Dagger call hands a folder of the host to a module function. A folder of 32 MB takes 3.5 s on the first call. A tools object of a second module reads a file of that folder.

These points were ADR 0013 until 2026-12-04. That record held several decisions, and an ADR holds one architectural decision, so they moved to this page.

These forms were rejected:

- **A flag `--snapshot <workflow>`, with the question free for an instruction.** This was the agent's recommendation. Rejected by the owner: the workflow to learn from is the subject of the run, so it is the argument of the command, and the instruction is an optional text.
- **The whole store, with no target for the kernel,** and a distiller that filters with its tools. Not taken: the folder grows with every run of every workflow, and the target is then a model's reading of a sentence.
- **Everything in the bundle.** Rejected: every step reads the bundle whole, and the journals are tens of megabytes.
- **One file that holds everything.** Not taken: a folder needs no archive format, and a tool reads one file at a time.
- **A copy of every file into the artifact store at each start.** Rejected: that is 27 MB for 18 runs, again at each start, for data that never changes.
- **A read interface of the kernel for the tools.** Rejected: a step reads only what the kernel passes to it, and a workflow reads a snapshot (ADR 0008).
- **`--comment` as the name of the flag,** the word that `loom answer` uses. Rejected by the owner, who chose `--prompt`.

What follows from the decisions, beside the limits above:

- `loom start` and the topology format changed, and the layout of the folder is new. All three are public contracts. The layout binds the kernel and every workflow that learns from feedback.
- For a workflow that declares a snapshot, the question has a fixed meaning. A later change of that meaning breaks the command.
- A person steers such a run before it starts with `--prompt`, and after its first draft at its gate.
- A later workflow that learns from feedback, such as an ADR writer, uses the same declaration and the same folder.

Review these decisions when a run has to learn from more than one workflow, an automation starts a run that learns from feedback, the folder of one workflow grows past what a launch passes in a few seconds, or a second machine holds a part of the store.

## Where to read more

- `docs/reference.md`, "Snapshots" and "The prompt of a run": the commands, every field of the frozen file and every rule of the folder.
- `openspec/specs/snapshots/spec.md` and `openspec/specs/start-prompt/spec.md`: the requirements and their scenarios.
- `docs/adr/0008-feedback-is-one-append-only-store-of-records.md`: why a workflow never reads the feedback table.
- `GLOSSARY.md`: the words Snapshot, Revision, Project artifact, Memory and Lesson.
- `internal/kernel/snapshot.go`: the code that freezes the file and writes the folder.
