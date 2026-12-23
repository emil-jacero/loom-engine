# Milestone 6: The software workflow

The roadmap describes this milestone in its section 6 (`docs/roadmap.md`).

**Status:** the engine half is built on 2026-12-23, as the thread `step-kinds` of Towpath. The software workflow itself, the seals, the classifier deciders and the Go SDK of Dagger are open.

## What there is

- **A `process` step** runs a program with no model.
- **A `workflow` step** starts a run inside the run, or one for every item of a list, with a limit.
- **An optional gate** can be switched off when a run starts.

To see all three with no model and no cost:

```bash
loom start stub-list "$(printf 'CVE 5\nCVE 9\nCVE 7')"
loom up
```

The run has a gate for each item. `--without score/check` switches them off.

## What this folder holds

- **ADRs,** in `docs/adr/`:
  - 0037, "A workflow step starts a run like any other, and a table holds its place".
  - 0038, "A process step has no way to a model".
  - 0039, "A stop of the kernel is no failed launch".
- **Specs:** `step-kinds` is new. `gate-kinds`, `run-abandon`, `run-viewer`, `snapshots`, `step-contract`, `outside-calls` and `workflow-manifests` are changed.
- **Glossary:** Process step, Workflow step, Inner run, Outer run and Optional gate are in `GLOSSARY.md`.

## Open points

- **A list has no upper bound.** `limit` holds back how many runs are open at the same time, and not how many there are. Each item costs what its run costs, so a long list that a model wrote is expensive. A budget over the whole list would help.
- **An inner workflow cannot read a snapshot.** So `recall` cannot run inside another workflow.
- **The outer workflow does not name the secrets of an inner step.** Its grants are held to those of the workflow step, and its secrets are not.
- **An edited module ends the lists that are at work with it.** A plain run still takes the module as it is at each launch.
- **Something that starts `loom serve` again by itself needs a limit,** because a stop during a launch costs that launch again (ADR 0039).
- **The Start screen says "This costs money"** also for a workflow with no model.
- **The page of a run shows the time until its last entry,** so the time stands still while a run is `inside` or waits.
- **Never tried:** a workflow step with a real model, and an inner step with a secret or a connection.
