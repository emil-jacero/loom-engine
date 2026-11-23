# Verify rules for loom-engine

The session that runs verify reads this file after it has selected the change. Verify starts from `/opsx:verify`, or from the `openspec-verify-change` skill. Run the parts below in order and collect every finding in one list. Then run OpenSpec's own comparison of the code against the specs, the design and the tasks, as the verify skill says.

The fixed point of the change is the merge-base of the working branch with the branch it was cut from: `main`, or another branch when the build started there, such as `move-eval-research` while that branch is not merged. Find it with `git merge-base <that branch> HEAD`, and name the branch and the commit in the report. When it is unclear which branch the work was cut from, ask the owner one question in the form of the `grilling` skill. A merge-base with `main` on a branch cut from `move-eval-research` would put all of Loom, and the sealed eval folders, in the diff.

Keep the blind evaluation rule of `AGENTS.md` in every part: no search, diff or read reaches `eval/baseline/`, `eval/harness/`, `eval/loom/`, `eval/round/` or `.loom/round/`.

## 1. Test lock, by hand, for every slice

Agent default: the repo has no check scripts, so verify runs the test-lock check again by hand for every slice. The owner may change this.

For each slice, take its newest tests commit and its code commit from the build's final report. The report is in `openspec/changes/<name>/build-report.md` (agent default, `/opsx:apply`), or in this conversation. When neither has it, take the pairs from git:

```bash
git log --reverse --format='%h %s' <fixed-point>..HEAD
```

Each slice's code commit is the commit that is not a `test(...)` commit and ticks that slice's `tasks.md` section. Its newest tests commit is the last `test(...)` commit before it. Say in the report that the pairs came from git.

Then, for each pair, run:

```bash
git diff --name-status <tests-commit> <code-commit>
```

Keep only the test files: `*_test.go`, `testdata/`, `test_*.py`, `modules/*/tests/` and `test/`. Any line left is a finding: the code writer of that slice changed a test file.

Then run `git status --porcelain --untracked-files=all` and filter it the same way. Any line left is a finding.

## 2. Test command

Run `sh scripts/test.sh`. It needs a running Dagger engine. It must pass. A failure is a finding, with its output.

## 3. Code review

Load the `code-review` skill once, with the fixed point above. Give it this diff command, in place of the plain one the skill captures, so that the diff never reaches a sealed folder:

```bash
git diff <fixed-point>...HEAD -- . ':(exclude)eval/baseline' ':(exclude)eval/harness' ':(exclude)eval/loom' ':(exclude)eval/round' ':(exclude).loom/round'
```

It reviews the diff against two things only:

- the written standards: the ten rules of `docs/principles.md` and, for tests, `docs/test-strategy.md`, with the rules in `AGENTS.md` and the records in `docs/adr/` that cover what the diff touches;
- the skill's smell baseline.

Rules 1 and 10 of `docs/principles.md` have no test, so this review is their only check. A breach names the rule it breaks. A smell that cites no written rule is a lead, not a breach.

## 4. Unasked work

Each behaviour that the diff adds must be asked for by a requirement, a scenario, a task or a `Done when:` line of the change. Each behaviour that nothing asks for is a finding.

## 5. User stories

For each line of the `## User stories` list in `proposal.md`, a requirement of the delta spec must cover the story. A story that no requirement covers is a finding. A change with user-visible behaviour and no list is a finding too.

## When verify has passed

Verify has passed when no finding is left. Agent default: a lead that the report lists does not count as an open finding, so a verify that finds only leads has passed. The owner may change this.

After a passed verify, load the `owner-gate` skill and apply the result gate. List every lead in the report it shows. Push nothing before the gate ends.

Before the gate opens a Plannotator `review`, count the sealed paths in the diff. The count prints no name and no content:

```bash
git diff --name-only <fixed-point>...HEAD -- eval/baseline eval/harness eval/loom eval/round .loom/round | wc -l
```

When it prints 0, open the `review` with `options.base` set to the fixed-point commit, not a branch name. When it prints more, do not open the `review`: Plannotator has no way to leave a folder out. Write the diff with the pathspec of part 3 to a patch file in the scratch folder, open Plannotator `annotate` on that file with `gate: true`, and tell the owner why.

## When there are findings

Run one fix round: load the `slice-build` skill and follow its "After verify" section. It sorts each finding into Fix, Test first, Owner or Lead, and runs the round with fresh writers.

In this repo:

- An owner's answer that keeps unasked behaviour, or that changes the spec, goes into the change's delta spec. Never write it into `docs/program-design.md` or `docs/architecture.md`.
- The round's test-lock check uses the test-file patterns of part 1, and its test command is `sh scripts/test.sh`.
- After the round, run verify once more. There is one round only. A finding still open after the second verify goes to the owner, and verify has not passed.
