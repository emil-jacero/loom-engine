# Milestone 6: Second workflow

The roadmap describes this milestone in its section 6 (`docs/roadmap.md`).

**Status:** the engine half is built on 2026-12-23, as the thread `step-kinds` of Towpath. The step that changes the code of a repo is built on 2026-12-24, as the thread `repo-work`, with the small workflow `fix-bug`. The software workflow itself, the seals, the classifier deciders and the Go SDK of Dagger are open.

## What there is

- **A `process` step** runs a program with no model.
- **A `workflow` step** starts a run inside the run, or one for every item of a list, with a limit.
- **An optional gate** can be switched off when a run starts.
- **Three steps for code,** which the workflow `fix-bug` shows: one fetches a repo at one commit, in one a model changes it, and a program proves the change. `docs/reference.md` says how to use them ("The code of a repo").
- **A grant can read what a person wrote** in a memory, so one workflow serves every repo.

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
  - 0046, "A grant reads what a person wrote".
  - 0047, "A step works on files, and hands over a diff".
  - 0048, "A program proves a change, by up to four runs of the tests".
  - 0049, "A model works on code through four tools, in Dagger's own loop".
- **Specs:** `step-kinds` and `repo-code` are new. `gate-kinds`, `run-abandon`, `run-viewer`, `snapshots`, `step-contract`, `outside-calls` and `workflow-manifests` are changed.
- **Glossary:** Process step, Workflow step, Inner run, Outer run and Optional gate are in `GLOSSARY.md`.

## Open points

- **The comparison of the builder with a coding agent** on the same bug is not done (owner, 2026-12-24: much later). `loom-practice` has a small program for it, and five branches with a planted bug each.
- **"Passed" says that the tests of the repo pass,** and not that the bug is gone. A planted bug was `passed` with two models while a hidden test failed, because the text of the bug left open what was right.
- **A feature that changes what an old test asks for** gets the verdict `weakened`, because a program cannot know that it was wanted (ADR 0048).
- **Nothing shows that a new test fails without the change.** One more run of the tests would.
- **A test that is taken out while another takes its place in the count** is not found (ADR 0048).
- **A mistake in the file about a repo** shows only when the run begins, and not at `loom start`.
- **Submodules and files of git LFS** are not there for a step that works on code. Never tried: a large project, and Java, C#, C++ and Swift.
- **A list has no upper bound.** `limit` holds back how many runs are open at the same time, and not how many there are. Each item costs what its run costs, so a long list that a model wrote is expensive. A budget over the whole list would help.
- **An inner workflow cannot read a snapshot.** So `recall` cannot run inside another workflow.
- **The outer workflow does not name the secrets of an inner step.** Its grants are held to those of the workflow step, and its secrets are not.
- **An edited module ends the lists that are at work with it.** A plain run still takes the module as it is at each launch.
- **Something that starts `loom serve` again by itself needs a limit,** because a stop during a launch costs that launch again (ADR 0039).
- **The Start screen says "This costs money"** also for a workflow with no model.
- **The page of a run shows the time until its last entry,** so the time stands still while a run is `inside` or waits.
- **Never tried:** a workflow step with a real model, and an inner step with a secret or a connection.
