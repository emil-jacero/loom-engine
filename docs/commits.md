# Commits

Status: proposed, 2026-11-23. The owner chose Conventional Commits on 2026-11-23. The types, scopes and examples below are an agent draft for the owner to approve.

Every commit and every pull request title in this repo follows [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/). Pull requests are squash-merged, so the title of a pull request becomes its one commit on `main`, and it follows the same rules.

## The title

```
<type>(<scope>): <description>
<type>(<scope>)!: <description>      a breaking change
```

- **Type:** one of the types below.
- **Scope:** the part of the repo that the commit is about. Always give one. Leave it out only when the commit spans the whole repo.
- **`!`:** only for a breaking change (see "Breaking changes").
- **Description:** what the commit does, in the imperative, in plain English, as the docs are written. The first word is lowercase, and there is no period at the end.
- The whole title is under 72 characters.

| Title | Why |
|---|---|
| `feat(research): add the write step` | Good. |
| `test(kernel): cover a restart at the plan gate` | Good. |
| `Add the write step` | Bad: no type and no scope. |
| `feat: updates` | Bad: no scope, and the description says nothing. |

## Types

The type says what the commit changes for a person who runs Loom, not what kind of edit it was. Loom has no release tool yet, so no type cuts a release today. When a release tool comes, `feat`, `fix` and `perf` will cut releases. Pick the type by that rule now, so that the history is already right.

| Type | Use it for |
|---|---|
| `feat` | New behaviour that a user of Loom or of a workflow can see: a command, a step, a gate answer, a module function, an eval tool. |
| `fix` | Behaviour that was wrong and is now right. |
| `perf` | The same behaviour, faster or cheaper. Fewer model tokens count. |
| `refactor` | The code changes, and the behaviour does not. |
| `test` | Only tests, test fixtures and compile-only stubs. Every tests commit of a slice. |
| `docs` | Only docs: `docs/`, `README.md`, `AGENTS.md`, the ADRs, and the records of eval runs. |
| `build` | The build and its pins: `go.mod`, `go.sum`, `dagger.toml`, `dagger.lock`, and the OpenSpec pin in `tools/openspec/package.json` and `tools/openspec/package-lock.json`. |
| `ci` | CI configuration. |
| `chore` | Anything else that changes none of the above, such as `.gitignore`. |
| `revert` | Undoes an earlier commit. The body names the hash of that commit. |

Code that `dagger generate -y` writes goes into the same commit as the source change that made it, with that change's type.

## Scopes

| Scope | Path |
|---|---|
| `kernel` | `internal/kernel/` |
| `cli` | `cmd/loom/` |
| `research` | `modules/research/` |
| `tools` | `modules/tools/` |
| `stub` | `modules/stub/` |
| `eval` | `eval/` |
| `e2e` | `test/` |
| `dagger` | `dagger.toml`, `dagger.lock` |
| `openspec` | `openspec/` |
| `scripts` | `scripts/`, except `scripts/kit/`: the test command, the check command and the OpenSpec PATH scripts |
| `kit` | The files of the Idea to Code flow: `.claude/`, `scripts/kit/`, `tools/openspec/`, `.envrc` |

A `docs` commit takes the scope of the doc, such as `docs(adr)`, `docs(design)` or `docs(mvp)`, or the scope of the code that it documents.

A commit that spans two scopes is usually two commits. When it is one change, it takes the scope that the change is about. A new top-level part of the repo gets a new scope: add it to this table in the same commit.

## The body

Leave one blank line after the title. Write a body when the diff does not say why: the reason, the rule that the change follows, what was tried and rejected, or what the owner decided ("Decided by the owner."). Wrap lines at 72 characters. Use plain sentences, or a short list. Do not restate the diff. A small, obvious change needs no body.

No body line starts with a word followed by `(`, such as `feat(`. A release tool reads such a line as the title of another commit.

## Breaking changes

A change is breaking when it breaks a public contract of Loom: an interface that another repo or a user consumes, a config key and a file format included. These are Loom's contracts today. The list gives examples and is not the whole set:

- the `loom` commands, their arguments and their output;
- the envelope that a step returns;
- the topology format;
- the schema of the store;
- a module function that another module or the kernel calls;
- the environment variables that `loom` reads: `LOOM_HOME`, `LOOM_PROXY_ADDR`, `ANTHROPIC_API_KEY`, `ANTHROPIC_BASE_URL` and `BRAVE_API_KEY`;
- the layout of `.loom/`, the store and the artifacts in it.

A breaking change is an owner decision. Mark it with `!` in the title, and end the body with a `BREAKING CHANGE:` footer that says what broke and how a user moves to the new form:

```
feat(kernel)!: name the closed answers of a gate in the envelope

BREAKING CHANGE: a step's envelope carries `answers` in place of
`choices`. A module that writes `choices` must rename the field.
```

The pull request of a breaking change has the same `!` title, and its body ends with the same footer, in a fenced block. Whoever merges it gives the footer's text, without the fence lines, as the squash commit message.

## Footers and text rules

Commit messages, pull request text and issue text are permanent.

- A commit that an agent wrote ends with exactly this line, and nothing after it:

  ```
  Co-Authored-By: Claude <noreply@anthropic.com>
  ```

- No other attribution: no session ID, no session link, no "Generated with" line, and no model name.
- No `@` directly before a name. A mention of a real account notifies that person, and it cannot be undone.

## Commits in a change built through the flow

A change built through the Idea to Code flow makes these commits on its working branch, in this order:

| Commit | Title | What it carries |
|---|---|---|
| Tests commit | `test(<scope>): <what the tests cover>` | Only the test files and the stubs of one slice. The first one also carries the change folder, when the owner said yes. |
| Code commit | `feat`, `fix`, `perf` or `refactor`, by what the slice does | The code of one slice, and `tasks.md` with the slice's boxes ticked. |
| Build report | `chore(openspec): record the build report of <change name>` | Only `openspec/changes/<change name>/build-report.md`, after the last slice (agent default). |
| Fix round | The type of what the fix does | The fixes of the findings, and any spec edit that the owner asked for. |
| Result gate | `chore(openspec): record the result gate of <change name>` | Only `openspec/changes/<change name>/gates.json` (agent default). |
| Archive | `docs(openspec): archive <change name>` | The change folder moved to the archive, and its specs folded into the main specs. |

A slice has one or more tests commits, then one code commit.

## Rules for every commit

- Add files by path. Never use `git add -A` or `git add .`.
- One logical change per commit.
- Never commit on `main`. Never amend a commit: make a new one.
- Outside a build of the flow, commit only when the owner asks.
- Never commit `HANDOFF.md`, a `.env` file, a key, or anything under `.loom/`.

## Earlier titles in the new form

The first commits of this repo have plain titles. In the new form they would read:

| Earlier title | New title |
|---|---|
| Add the write step | `feat(research): add the write step` |
| Add the model proxy | `feat(kernel): add the model proxy` |
| Record the proxy as built | `docs(adr): record the model proxy as built` |
| Set the re-run rule and compare T2 with the baseline | Two commits: `docs(eval): set the rule for running a Loom run again` and `feat(eval): answer a tuning question with the first baseline` |
