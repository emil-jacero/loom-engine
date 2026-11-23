---
description: "Step 1 of the flow: explore an idea for Loom and grill the owner until no open decision is left. Read-only."
argument-hint: "<the idea, in the owner's own words>"
---

Step 1 of the Idea to Code flow: explore. An idea goes in; decisions come out.

The owner's idea: $ARGUMENTS

When the idea is empty, ask the owner for it in one plain sentence, and wait.

## Run

Load the `openspec-explore` skill with the Skill tool and follow it, with the changes below. Where it and this command differ, this command wins.

## Read-only

Explore reads, searches and runs read-only commands. It never writes code, never runs `openspec new change` and never writes a change folder, even when the owner says yes to a capture. The generated skill allows that write; the flow does not use it. Propose writes the change.

The only files that may appear during explore are a term or a decision record (below) and the side step's files, which live outside the repo.

The blind evaluation rule of `AGENTS.md` binds every search here and every brief to a sub-agent.

## Facts first

Before the first question, look the facts up yourself. When `go.mod` or `docs/principles.md` is missing, this checkout lacks the Loom code (the branch `move-eval-research` is not merged). Stop here and tell the owner: explore does not run from such a checkout.

- `AGENTS.md` and `openspec/config.yaml`;
- the main specs (`openspec list --specs`, then `openspec show <spec> --type spec` for each one that matters) and the active changes (`openspec list --json`);
- the written standards, `docs/principles.md`, and the decision records in `docs/adr/` that touch the idea;
- the code, the tests and `docs/` where the idea lands.

Never ask the owner for a fact you can look up.

## The grill

Load the `grilling` skill. It runs the questions: their order, the question form, one question per message, the running record and the stop rule. Its question form replaces the free style of the generated skill.

Keep the running record in the chat. When explore ends, show it: each decision, marked as the owner's answer, delegated, or the agent's assumption, and every assumption that is still open.

## The side step

When an assumption is open and only running code or a wider search can settle it, name it and pause explore. Settle it apart from explore with the `prototype` skill (running code) or the `research` skill (a wide search, which may run in the background while the grill goes on). Report the scratch folder's full path. Resume with the finding. Propose later moves the folder into the change's evidence folder.

## The capture question

When the grill settles a new term, or a decision that may need a record, load the `domain-modeling` skill. It asks the capture question and, on the owner's yes, writes the file at once, in a pause of explore. For Loom:

- A decision record goes in `docs/adr/` as `NNNN-<slug>.md`, the next free four-digit number, in the form of the newest record there, as `AGENTS.md` says. This form replaces the skill's `ADR-FORMAT.md`. Never create `docs/adr/`: when the folder is missing in this checkout, tell the owner.
- Loom has no glossary file yet. The skill's rule for the first term applies.
- Loom is one repo with no enhancement store and no tracker. A decision that binds other repos is not written here: name it to the owner as an open next step.

The file stays uncommitted. The build's first commit carries it, on the owner's yes. When explore ends with no change, report the file, and commit it only when the owner asks.

## A design question

When the idea has the form "how do we make X possible", present the researched design with its recommendation, the open questions and one proposed next step, and stop. No change folder, branch or pull request comes before the owner approves the design.

## The end

Loom has one repo and one track, so there is no repo to pick and no track question. When the grill stops, show the running record and name the next step: `/opsx:propose`, with the decisions from this conversation.
