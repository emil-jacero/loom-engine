# loom-engine

The Loom kernel, a Go program, and its workflow modules, which are Dagger modules in Python. Start with `README.md` and `docs/README.md`.

When `go.mod` or `docs/principles.md` is missing, this checkout lacks the Loom code: the branch `move-eval-research` is not merged yet. Then stop before explore, propose or apply, and tell the owner. Do not plan or build from this checkout.

## How work is done here

Loom uses the Idea to Code flow. Feature work goes through an OpenSpec change, in five steps. The owner starts the first four:

1. `/opsx:explore`: grill the idea until no decision is open. Read-only.
2. `/opsx:propose`: write the change folder, then the plan gate.
3. `/opsx:apply`: build the change slice by slice, tests first, with fresh writers.
4. `/opsx:verify`: verify by [`openspec/verify.md`](openspec/verify.md), one fix round, then the result gate.
5. Pull request and archive, after a passed verify and an outcome of the result gate:
   - **Archive.** Who starts the archive is not decided. Until the owner decides, ask the owner, as one question in the form of the `grilling` skill, whether to run OpenSpec's `openspec-archive-change` skill now, before the push. The recommended answer is yes, so that the archive commit goes into the change's own pull request (agent default).
   - **Push and pull request.** Load the `pr` skill and follow its "Before you open the pull request": the push check of `owner-gate`, a push of the working branch with `git push --force-with-lease` (never `--force`, never to `main`), the title and body checks, then `gh pr create`. Give the owner the link. The agent does this on its own, for a change built through the flow only.
   - **Merge rule.** The owner approves and merges each pull request. The agent never merges (agent default, until the owner sets a merge rule).

A bug fix or a chore may be work outside a change. Then one agent may write both the test and the fix, test first (the `tdd` skill).

The step commands are in `.claude/commands/opsx/` (agent default). The kit skills are real folders in `.claude/skills/<name>/`, copied from the flow's master copy (agent default). The `openspec-*` folders beside them are links to OpenSpec's generated skills in `.agents/skills/`.

- Both owner gates are on: the plan gate and the result gate, with the flow's default criteria (owner, 2026-11-23). The review tool is Plannotator.
- The gates' `contract` criterion uses the default definition of a public contract in the `owner-gate` skill: any interface that another repo or a user consumes, a config key and a file format included. The list under "Breaking changes" in `docs/commits.md` gives Loom's examples of it. It is not the whole set.
- Loom is one repo. It has no enhancement store, no tracker issues and no release tool. A decision that binds Loom and another repo is not written here: name it to the owner as an open next step. Never open an entry in an enhancements repo or an issue in a `.github` repo.
- Loom has no kit check scripts (agent default). `slice-build` runs its gate, red check and test lock by hand, as its `CHECKS.md` says.
- A prototype check is a Go `main` package, a Python script or a shell script. Loom has no CUE and no UI.

## The evaluation is blind

MVP step 4 judges Loom's reports blind (`eval/judging.md`). Until the owner says the judging is done, no agent reads a report on the ten scored questions.

- Never open, print, quote or search the files under `eval/baseline/`, `eval/harness/`, `eval/loom/`, `eval/round/` or `.loom/round/`. A check of a report looks at its length and shape only. Never print `eval/round/key.json`.
- Search with a path that leaves these folders out. A `grep -r` or `rg` from the repo root reaches them.
- Git prints file content too. A `git diff`, `git show` or `git log -p` that may reach a sealed folder leaves them out with this pathspec: `-- . ':(exclude)eval/baseline' ':(exclude)eval/harness' ':(exclude)eval/loom' ':(exclude)eval/round' ':(exclude).loom/round'`. The diff that `code-review` gives its sub-agent carries it too.
- The reports on the tuning questions T1 to T3, under `eval/tuning/`, may be read.
- `.claude/settings.json` denies the Read tool on these folders, for the session and for every sub-agent. It does not stop a script, or a shell command that does not name the file. This rule covers what the settings miss.
- Every brief to a sub-agent names this rule.

## Model runs cost money

Never start a real model run, a `loom` run or a run of the research workflow without the owner's word. Never run the eval scripts (`eval/loom_arm.py`, `eval/baseline.py`, `eval/blind.py`) without it either. A feedback loop, a prototype check or a red check uses `modules/stub`, or the stand-in key of the integration tests.

## Tests and checks

- **Test command:** `sh scripts/test.sh`. It runs the Go unit tests, the Python unit tests and the Go integration tests. It needs a running Dagger engine and takes about 25 seconds. The integration tests give the model a stand-in key, so they call no model. The end-to-end scripts in `test/` are not part of it.
- **Check command:** `sh scripts/check.sh`. Run it before every commit; it must pass. It runs the OpenSpec pin check, the OpenSpec config check, the verify block check and `go vet ./...` (skipped in a checkout with no `go.mod`), and stops at the first failure. It does not run the tests (agent default), because a slice's tests commit holds tests that fail on purpose. The code commit runs the test command as well.
- **Test files** are Go `*_test.go` files and `testdata/` folders, Python `test_*.py` files (under `modules/*/tests/` and `eval/`), and the scripts in `test/`. A compile-only stub is not a test file. The test lock of `slice-build` and of `openspec/verify.md` uses these patterns.
- **Generated Dagger code:** after a change of a module's source, run `dagger generate -y`. Run it twice after a change of the function list in `modules/tools`, because that module's client for itself is one generation behind (`README.md`). The generated code goes into the same commit as the source change.
- **One test on its own.** The test command takes no arguments and stops at the first failing tier, so it cannot show each new test's result. For the red check, run each new test on its own: `go test ./<pkg> -run <Name>`, `go test -tags integration ./<pkg> -run <Name>`, or `python3 -m unittest <module>.<Class>.<test>` from the suite's folder (`modules/research/tests`, `modules/tools/tests` or `eval`). Add `-v` to a Go run to see a test that passes.
- Test levels follow `docs/test-strategy.md`: unit tests for decisions, integration tests for boundaries. No test calls a model or the web.

## Standards and records

- The written standards are the ten rules of [`docs/principles.md`](docs/principles.md) and, for tests, `docs/test-strategy.md` (agent default). The owner approved the principles themselves on 2026-11-21. Verify's code review and the fix round cite them.
- **Behaviour lives in OpenSpec specs** (owner, 2026-11-23). `docs/program-design.md` and `docs/architecture.md` keep structure only, in their rewrite after the MVP. Until then, a change built through the flow writes its behaviour only in its delta spec, never in those two docs. It lists no test in the "Test expectations" of `docs/program-design.md` either: the scenarios of its delta spec stand for its tests. This overrides that line of `docs/test-strategy.md`.
- **Decision records** are ADRs in `docs/adr/`, named `NNNN-<slug>.md` with the next free four-digit number (agent default). A new one follows the form of the newest record there. Only `domain-modeling` writes one, on the owner's yes. For a change, that happens in explore, never in propose. Where a kit skill says `adr/`, three-digit numbers or `TEMPLATE.md`, use `docs/adr/` and this form. Never create `docs/adr/`: when it is missing in a checkout, tell the owner.
- Loom has no glossary file yet (agent default). A skill that reads the glossary skips it. `domain-modeling` creates `GLOSSARY.md` at the repo root only on the owner's yes.
- A research note that serves no change goes in `docs/research/<name>/`, beside the notes there (agent default).
- **Docs** are plain English with short sentences and no em or en dashes. The product name is plain "Loom". Docs never cite the docs or ADRs of Loom v0: write the lesson out in full.

## OpenSpec

The repo pins OpenSpec 2.1.1 in `tools/openspec/`. Install it once per clone with `npm ci --prefix tools/openspec` (Node 22.20 or newer).

- A SessionStart hook in `.claude/settings.json` puts the pinned `openspec` first on the PATH of every Claude Code session. In a shell, run `direnv allow` once.
- `sh scripts/check-openspec.sh` fails when the `openspec` on the PATH is not the pinned copy.
- Never run `openspec update` on its own. Run `sh scripts/kit/openspec-update.sh`: it runs the pinned update, then writes the verify block again and checks it. A plain update wipes the block.
- Never run the upgrade command that `openspec update` may print. It moves OpenSpec off the pin.
- Never edit a generated skill under `.agents/skills/`, or its link under `.claude/skills/`, by hand. The one change to one is the verify block in `openspec-verify-change`, written by `sh scripts/kit/verify-block.sh write`. The block tells verify to follow `openspec/verify.md`, so that file must exist.
- An update keeps the four step commands because their text differs from OpenSpec's generated text. It prints "Kept 4 command files ... delete by hand": do not delete them, and never make one equal the generated text.
- Every rule under `rules:`, and every line under `operations.<id>.guidance`, in `openspec/config.yaml` is one YAML string. Quote a line that holds `: `, or YAML reads it as a mapping and the config check (`node scripts/kit/check-config.mjs`) refuses it. OpenSpec would drop the whole guidance list of that operation without notice.

## Commits

Every commit and pull request title follows Conventional Commits (owner, 2026-11-23). Read [`docs/commits.md`](docs/commits.md) before every commit: it holds the types, the scopes, the body, breaking changes, the text rules and the commits of a flow build. The `commit` and `pr` skills apply it.

- Commit only on a branch other than `main`.
- Outside a change built through the flow, commit and push only when the owner asks (agent default for the push). A change built through the flow pushes as step 5 says.
- Never commit `HANDOFF.md`, a `.env` file, a key, or anything under `.loom/`.
