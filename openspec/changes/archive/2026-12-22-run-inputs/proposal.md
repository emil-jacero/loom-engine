# Proposal

## Why

A run takes in a question, often a prompt, and sometimes a snapshot. Loom keeps all three with the run, but none of them has a name. So a person cannot show one, and the list of the artifacts of a run leaves out what the run was asked. The aim of milestone 4 is that every thing that a run takes in is an artifact.

## What Changes

- The question of a start is the artifact `<run>/question` of the new run, and the prompt is `<run>/prompt`.
- The frozen file of a run with a snapshot is the artifact `<run>/snapshot`.
- `loom artifact list --run <run>` lists the three first, as what the run took in. `loom artifact show` and `loom artifact facts` read them as they read every artifact.
- **BREAKING** for a step module: Loom keeps the names `question`, `prompt` and `snapshot` for itself. A step that returns an artifact with one of them, and names no memory for it, has a failed launch. No step in this repo does it.

Nothing changes for a step: it gets the same bundle and the same snapshot folder. A run from before the change stays as it is.

Out of scope:

- **Named inputs of a workflow, and the files of a git commit or an OCI artifact for a step.** The owner answered the first questions on them on 2026-12-22 and then put them off, because no workflow in the repo needs them. `decisions.md` holds the answers for the change that takes them up.
- **The data that a step hands to the next step.** It stays in the journal until the fourth change of the milestone, which decides what a step declares.
- **A file that is no text from a step.** The fourth change designs what a step gives out.

## User stories

- As a person who reads a finished run, I want to show the question and the prompt by their address, so that I know what the run was asked.
- As a person who checks what a run learned from, I want to show its snapshot by its address, so that I can read what it saw.
- As a person who lists the artifacts of a run, I want to see everything that it took in, so that nothing is left out.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `artifact-revisions`: the question and the prompt of a start are artifacts of the run, three names belong to Loom, and the list of a run holds what the start gave it.
- `snapshots`: the frozen file of a run is an artifact of the run.
- `feedback-records`: feedback stays on what a step returned, now that a run has artifacts that no step returned.

## Impact

- **Code:** `cmd/loom/main.go` and `cmd/loom/artifact.go`, and `internal/kernel` with the creation of a run, the read of its artifacts and the check of an envelope.
- **Store:** no table and no column changes. Each new run adds one to three revisions.
- **Commands:** the output of `loom artifact list --run` gets lines at its top.
- **Docs:** `docs/reference.md`, `docs/program-design.md`, and the page and the decisions of milestone 4.
- **Libraries:** none.
