# Commits

The commit rules of loom-engine are the keys `repo.rules.commit`, `repo.rules.release` and `repo.rules.pull_request` of [`i2c.yaml`](../i2c.yaml), and the section `## Text rules` of [`AGENTS.md`](../AGENTS.md). The `idea-to-code:commit` skill applies them. Work commits directly on `main` (owner, 2026-12-13). This file holds the scopes and some examples.

## Scopes

| Scope | Path |
|---|---|
| `kernel` | `internal/kernel/` |
| `engine` | `internal/engine/`: the Dagger engine that Loom starts for itself |
| `view` | `internal/view/`: the run viewer that `loom view` serves |
| `cli` | `cmd/loom/` |
| `research` | `workflows/deep-research/` |
| `tools` | `modules/tools/` |
| `stub` | `workflows/stub/` |
| `workflows` | `workflows/` |
| `plannotator` | `modules/plannotator/` |
| `role` | `modules/role/` |
| `code` | `modules/code/` and `modules/code-*/`: the steps that work on the code of a repo |
| `snapshot` | `modules/snapshot/` |
| `recall` | `workflows/recall/` |
| `cve` | `workflows/cve/` |
| `tender` | `workflows/tender/` |
| `advisories` | `workflows/advisories/` |
| `e2e` | `test/` |
| `dagger` | `dagger.toml`, `dagger.lock` |
| `openspec` | `openspec/` |
| `scripts` | `scripts/`, except `scripts/kit/`: the test command, the check command and the OpenSpec PATH scripts |
| `eval` | `eval/lessons/`: the programs of the lesson test |
| `kit` | The files of the Idea to Code flow: `.claude/`, `.agents/`, `scripts/kit/`, `tools/openspec/`, `.envrc`, `i2c.yaml` |

A `docs` commit takes the scope of the doc, such as `docs(adr)`, `docs(design)` or `docs(mvp)`, or the scope of the code that it documents.

A commit that spans two scopes is usually two commits. When it is one change, it takes the scope that the change is about. A new top-level part of the repo gets a new scope: add it to this table in the same commit.

## Examples

| Title | Why |
|---|---|
| `feat(research): add the write step` | Good. |
| `test(kernel): cover a restart at the plan gate` | Good. |
| `Add the write step` | Bad: no type and no scope. |
| `feat: updates` | Bad: no scope, and the description says nothing. |

A breaking change, with its footer:

```
feat(kernel)!: name the closed answers of a gate in the envelope

BREAKING CHANGE: a step's envelope carries `answers` in place of
`choices`. A module that writes `choices` must rename the field.
```

## Earlier titles in the new form

The first commits of this repo have plain titles. In the new form they would read:

| Earlier title | New title |
|---|---|
| Add the write step | `feat(research): add the write step` |
| Add the model proxy | `feat(kernel): add the model proxy` |
| Record the proxy as built | `docs(adr): record the model proxy as built` |
| Set the re-run rule and compare T2 with the baseline | Two commits: `docs(eval): set the rule for running a Loom run again` and `feat(eval): answer a tuning question with the first baseline` |
