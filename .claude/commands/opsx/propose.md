---
description: "Step 2 of the flow: write the change folder for a Loom change, slice by slice, then apply the plan gate. Plans only."
argument-hint: "<change name in kebab-case, or what to build>"
---

Step 2 of the Idea to Code flow: propose. The decisions from explore go in; a change folder comes out.

The owner's input: $ARGUMENTS

## The fast path

When this conversation holds no explore of this change, propose is on the fast path. Before anything is written, check four things, read-only:

- the outcome and the done-test each fit in one sentence;
- no owner decision is open (scope, a public contract, a breaking change, a security trade-off, a new dependency);
- the change has at most two task sections;
- no assumption is open.

When one check fails, write nothing. Say which check failed, and point the owner to `/opsx:explore`. An open assumption is settled there, in the side step.

## Run

Load the `openspec-propose` skill with the Skill tool and follow it, with the additions below. It plans only: it writes no code and starts no build.

- Every question to the owner takes the form of the `grilling` skill, one per message.
- The rules that `openspec instructions <artifact>` returns come from `openspec/config.yaml`. They ask for the `## Slices` section in `design.md`, one task section per slice in `tasks.md`, and the `## User stories` list in `proposal.md`. Follow them.
- User stories are on for every Loom proposal (owner, 2026-11-23). A change with no user-visible behaviour writes none, and says so.
- Behaviour goes in the change's delta specs only (owner, 2026-11-23). Do not write behaviour into `docs/program-design.md` or `docs/architecture.md`.
- Each decision of explore, and each assumption, reaches the change folder. An open assumption is never written as settled.
- When explore ran a side step, move each of its scratch folders into `openspec/changes/<name>/evidence/<nn>-<name>/` with a short `README.md` note, and point at the folder from `design.md`.
- A term or decision record written in explore stays where it is, uncommitted.

When every artifact is written, run `openspec validate <name> --strict`, and fix the change folder until it passes. An INFO line that says "Archive would refuse this delta" counts as a failure: a capability with no main spec takes only ADDED requirements.

## The plan gate

Load the `owner-gate` skill and apply the plan gate to the change. The gate is on in Loom, with the flow's default criteria. The review tool is Plannotator. The skill records the outcome in `gates.json` in the change folder.

## The end

Commit nothing and push nothing. Report the change name and folder, the artifacts written, the plan gate's outcome and every assumption. The build starts only when the owner types `/opsx:apply`.
