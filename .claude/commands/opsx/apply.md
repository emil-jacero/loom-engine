---
description: "Step 3 of the flow: build a Loom change slice by slice, tests first, with fresh writers. Pushes nothing."
argument-hint: "[change name]"
disable-model-invocation: true
---

Step 3 of the Idea to Code flow: build. The change folder goes in; every slice comes out closed on the working branch, with its commits, and nothing is pushed.

The change: $ARGUMENTS

## Select the change

Run steps 1 to 4 of the `openspec-apply-change` skill: select the change, read its status, run `openspec instructions apply --change "<name>" --json`, and read every context file. Stop where that skill says the change is blocked. Do not run its implementing step: the session writes no test and no code.

## Build

Load the `slice-build` skill. One run builds every slice of the change, in order, one at a time. Follow it from Before the first slice to After the last slice.

- **Before the first slice.** Run the skill's set-up. Its questions go to the owner one per message, in the form of the `grilling` skill: a change in the tree that is not part of this build; whether the first commit carries the change folder and any term or decision record from explore; a clash between the apply guidance in `openspec/config.yaml` and the skill.
- **The plan gate first.** The set-up reads `gates.json` in the change folder, through the `owner-gate` skill's build check. No slice starts while the plan gate has no outcome.
- **Checks by hand.** Loom has no check scripts (agent default). Run the gate, the red check and the test-lock check by hand, as the skill says.

## Loom's commands

- The test command is `sh scripts/test.sh`. It needs a running Dagger engine and takes about 25 seconds. Every writer brief names it.
- The check command is `sh scripts/check.sh`. Run it before every commit; it must pass.
- Every commit follows `docs/commits.md`, through the `commit` skill.
- Every writer brief also names the blind evaluation rule of `AGENTS.md`.

## The end

Write the skill's final report to `openspec/changes/<name>/build-report.md`, with each slice's newest tests commit and code commit. Commit it through the `commit` skill, in the form that `docs/commits.md` gives for the build report (agent default). Verify and the result gate read that file, so a new session can run them.

Push nothing and open no pull request. Give the owner the skill's final report. The next step is `/opsx:verify`.
