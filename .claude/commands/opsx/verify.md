---
description: "Step 4 of the flow: verify a built Loom change, run the one fix round, then apply the result gate. Pushes nothing."
argument-hint: "[change name]"
---

Step 4 of the Idea to Code flow: verify. The built change goes in, with every slice closed and nothing pushed; a verified change comes out.

The change: $ARGUMENTS

## Run

Load the `openspec-verify-change` skill with the Skill tool and follow it. It compares the code with the specs, the design and the tasks.

After the change is selected, follow the verify rules file, `openspec/verify.md`: the code review and the checks it lists. Where the skill carries a verify block that says the same, do each check once. When `openspec/verify.md` is missing, do what the `slice-build` skill's After the last slice says for a repo without it, and tell the owner the file is missing.

The blind evaluation rule of `AGENTS.md` binds every search here and every brief to a sub-agent, the code review's included.

## Findings

Every issue in the verify report, at any priority, and every finding of the verify rules file is a finding (agent default), except a lead: a smell that cites no written rule. A lead stays in the report for the result gate and does not block a pass, as `openspec/verify.md` says. A check that the report marks as not verified is a finding too, and it goes to the owner (agent default).

With no finding, verify has passed. With findings, the session loads the `slice-build` skill and runs its After verify: the one fix round, then verify once more. The test command is `sh scripts/test.sh` (it needs a running Dagger engine). The check command, `sh scripts/check.sh`, passes before every commit. Every commit follows `docs/commits.md`, through the `commit` skill.

A finding still open after the second verify goes to the owner as one question, in the form of the `grilling` skill.

## The result gate

After a passed verify, load the `owner-gate` skill and apply the result gate. The gate is on in Loom, with the flow's default criteria. The review tool is Plannotator. Before it opens, run the sealed-path count of `openspec/verify.md` ("When verify has passed"). With a count of 0, the `review` gets `options.base` set to the fixed-point commit of `openspec/verify.md`, the merge-base with the branch the work was cut from. With a higher count, the owner gets the patch file with the sealed folders left out, through `annotate`, and is told why. The skill records the outcome in `gates.json` and commits it, in the form that `docs/commits.md` gives for the result gate.

## The end

This command pushes nothing and opens no pull request, and nothing is pushed before the result gate has an outcome. Report the verify result, the fix round's report when one ran, and the result gate's outcome.

The next step is step 5, pull request and archive, as `AGENTS.md` describes it ("How work is done here"): the archive question to the owner, then the `pr` skill's push and pull request, then the link to the owner.
