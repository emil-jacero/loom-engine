# Checks by hand

A repo can add two kit scripts: `scripts/kit/check-slices.sh` for the gate, and `scripts/kit/check-tests.sh` for the red check and the test lock. This file holds the same checks, done by hand, for a repo without them.

## Gate

1. In `design.md`, find the block `### S<n>:` and read its Depends on line: "none", or slice names such as "S1, S2".
2. For each S<m> named there, read `tasks.md` from `## <m>.` to the next `## ` heading. Any line with `- [ ]` there means S<n> is blocked: stop with "S<n> is blocked by S<m>".

In a small change (no `design.md`, or no `## Slices` section in it), read the section before `## <n>.` the same way; for a fix slice (its `tasks.md` section has a Depends on line), read only the section that line names.

## Red check

Run the repo's test command (from its `Taskfile.yml` or `AGENTS.md`) on the new or corrected tests, and read the result of each.

- Right reason: an assertion on the scenario's behaviour, or a stub's "not implemented" error.
- Wrong reason: a build or syntax error, a missing import or symbol, a missing fixture.

A new or corrected test that passes, or fails for a wrong reason, fails the check.

## Test lock

Take the lock commit from your notes: the slice's newest tests commit, or in the fix round after verify, the commit its code writer started from. Take the test paths from the test writers' reports (on a resume, as the resume rule in SKILL.md, Per slice, gives them). Run:

```bash
git diff --name-status <lock-commit> -- <test paths>
git status --porcelain -- <test paths>
git diff --name-status <lock-commit>
git status --porcelain --untracked-files=all
```

Filter the output of the last two by the repo's test-file patterns (for Go, `*_test.go` and `testdata/`): they catch a test file added outside the listed paths. With no test paths (a fix round with no test writer), run only the last two. Any line left fails the check.
