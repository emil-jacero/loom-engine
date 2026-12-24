# Milestone 7: Playback

The roadmap describes this milestone in "7. Playback" (`docs/roadmap.md`).

**Status:** started on 2026-12-24, as the thread `playback` of Towpath. A person can go on from any step of a run that has ended, with something changed. The steps before are not run again, and nothing goes out a second time before a person allows it.

## What this folder holds

- **The first real run that went on:** `a-research-run-goes-on.md`, with what it cost.
- **ADRs,** in `docs/adr/`:
  - 0041, "The digest of a visit names what it was made from".
  - 0042, "The day is an input of the run".
  - 0043, "A run that goes on points at the visits before".
  - 0044, "A run that goes on waits before it changes something outside".
- **Specs:** `visit-digest` and `run-go-on` are new. `step-contract` and `run-viewer` are changed.
- **Research:** the note [A workflow as a graph without loops](https://github.com/emil-jacero/loom-design/blob/main/research/workflow-as-a-graph.md) in `loom-design`.
- **Glossary:** the terms Go on, Taken over and Digest of a visit are in `GLOSSARY.md`.

## Open points

- **The measurement of a small open model** is not done. The owner put it off on 2026-12-24.
- **Going back to a moment inside a step** is not built. The kernel sees a step as one thing.
- **No page compares two runs.** A person reads them side by side in two windows.
- **Loom keeps no copy of the code of a step.** A run whose workflow changed goes on only with the code of now.
- **A person is asked before a step that holds a key itself,** also when it only reads, such as `research` of `deep-research`. A connection that grants only reads in place of the key would end that (ADR 0044).
- **The list of runs does not mark a run that goes on.** The page of the run and `loom status` name the run from which it goes on.
- **A run that goes on cannot leave a memory out.** It can bind another one.
- **An optional field of a form that was left empty has no field on the Start screen.** `loom go-on --field` sets it.
