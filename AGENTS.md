# loom-engine

The Loom kernel, a Go program, its workflow folders under `workflows/`, and its Dagger modules in Python. Start with `README.md` and `docs/README.md`.

## The branch next, until January 2027

The owner wants most of the roadmap built by several agents at once, and decided these rules on 2026-12-23. They hold for work that goes into the branch `next`. Where they differ from a rule below, they win. This section and `towpath.toml` are looked at again before `next` goes into `main`.

- **Work goes through [Towpath](https://github.com/emil-jacero/towpath),** and not through the steps of Idea to Code. The settings are in `towpath.toml`. The steps, the owner gates and the merge rule of `i2c.yaml` do not apply.
- **What stays from below:** the test and check commands, the test levels, the rules for commits, ADRs and docs, the text rules, and everything under "The blind evaluation".
- **No change folder.** When the behaviour that a spec in `openspec/specs/` describes changes, the same pull request changes that spec.
- **The seams come first.** The document `docs/seams.md` in `loom-design` says where two threads meet, and who owns which file.
- **No approval by the owner,** also not for a breaking change. The pull request says what it breaks.
- **Nobody but the owner merges into `main`.** No agent pushes to it.
- **Small test runs that call a model are allowed.** Scored experiments, such as the recall tests of milestone 8, still need the word of the owner. The automatic tests still call no model.

## How work is done here

Loom uses the [Idea to Code](https://github.com/emil-jacero/idea-to-code) flow. Feature work goes through an OpenSpec change, in five steps. The owner starts each of the first four, with its command or in words:

1. `/idea-to-code:explore`: grill the idea until no decision is open. Read-only.
2. `/idea-to-code:propose`: write the change folder, then the plan gate.
3. `/idea-to-code:build`: build the change slice by slice, tests first, with fresh writers. Nothing is pushed.
4. `/idea-to-code:verify`, in a fresh session: verify by [`openspec/verify.md`](openspec/verify.md), one fix round, then the result gate.
5. Archive and push, after a passed verify and an outcome of the result gate:
   - **Archive.** After the commit of the result gate, the agent runs OpenSpec's `openspec-archive-change` skill for the change directly on `main` (owner, 2026-12-13).
   - **Push.** Work commits directly on `main` (owner, 2026-12-13). Push with `git push origin main` when the owner asks, or for a docs change when the ask covers it. Never force-push `main`.

A request in words to build, apply or implement an OpenSpec change, or to work through its tasks, loads `idea-to-code:build` and never `openspec-apply-change`.

A verify run on an OpenSpec change also applies `openspec/verify.md`, because the generated verify skill does not name that file.

A bug fix or a chore may be work outside a change. Then one agent may write both the test and the fix, test first (the `idea-to-code:tdd` skill).

A docs change may be work outside a change too. It holds only docs, by the `docs` type at `repo.rules.release.typing` in `i2c.yaml`. When the owner asks for one, the ask covers its commit and its push to `main` (owner, 2026-12-13). The agent commits it directly on `main` and pushes with `git push origin main`.

The kit skills and the four step commands come from the Claude Code plugin `idea-to-code`, which `.claude/settings.json` names. It follows the plugin's `main` branch, and Claude Code updates it at session start (`autoUpdate`, owner, 2026-11-25). Each person installs it once in each clone: `claude plugin install idea-to-code@idea-to-code --scope project` (owner, 2026-11-25). Load a kit skill by its full name, `idea-to-code:<skill>`. A short name can load another skill: Claude Code has skills of its own named `code-review`, `commit`, `pr` and `verify`. When a session has no `/idea-to-code:build`, the plugin is missing: stop and tell the owner. The `openspec-*` folders in `.claude/skills/` are links to OpenSpec's generated skills in `.agents/skills/`, and their names stay bare.

Start every Claude Code session for Loom work in `loom-engine`, not at the workspace root. The plugin and the OpenSpec PATH hook come from `loom-engine/.claude/settings.json`, which a session started elsewhere does not load.

- Both owner gates are on: the plan gate and the result gate, with the flow's default criteria (owner, 2026-11-23). The review tool is Plannotator.
- The `contract` criterion of the plan gate uses the default definition of a public contract in the `idea-to-code:owner-gate` skill. The list of Loom's contracts at `repo.rules.release.added` in `i2c.yaml` gives its examples. It is not the whole set.
- Loom is one repo. It has no enhancement store and no tracker issues.
- Loom has no check scripts: `i2c.yaml` names no `repo.commands.slice_check` and no `repo.commands.test_check`. The build and verify run the gate, the red check and the test lock by hand, as the `CHECKS.md` of `idea-to-code:slice-build` says (agent default).
- Verify takes the plugin's rule for findings: each CRITICAL and WARNING issue of OpenSpec's comparison is a finding, and a suggestion that cites no written rule is a lead (agent default, 2026-11-25). Loom's old rule, that every issue and every check marked not verified is a finding, is dropped: OpenSpec marks design adherence not verified for every small change with no design.
- Loom has no text hook. The `## Text rules` section below, loaded at session start through `CLAUDE.md`, carries the text rules.
- A prototype check is a Go `main` package, a Python script or a shell script. Loom has one page of its own: the viewer that `loom view` serves from its store (ADR 0020). The viewer's own page answers a gate, and a page that a review gate names is a page program in a Dagger module (ADR 0010, ADR 0030). A Go check in a change's `evidence/` folder carries its own `go.mod`, so that `go build ./...`, `go vet ./...` and `go test ./...` never load it.

## The blind evaluation

MVP step 4 judged Loom's reports blind (`docs/milestones/1-mvp/judging.md`). The owner said on 2026-11-25 that the judging is done. The results are in `docs/milestones/1-mvp/round/result.md` and `docs/milestones/1-mvp/q11/result.md`.

- A later round, or a new comparison on the same ten questions, is not blind. Record it as not blind, as `docs/milestones/1-mvp/judging.md` says.

## Model runs cost money

Never start a real model run, a `loom` run or a run of the research workflow without the owner's word. Never run any evaluation or Lab script that calls a model or downloads external datasets without it either. A feedback loop, a prototype check or a red check uses `workflows/stub`, or the stand-in key of the integration tests.

## Tests and checks

- **Test command:** `sh scripts/test.sh`, named at `repo.commands.test` in `i2c.yaml`. It runs the Go unit tests, the Python unit tests and the Go integration tests. It needs Docker, starts the engine `loom-test-engine` for the integration tests, and leaves it for the next time. The integration tests give the model a stand-in key, so they call no model. The end-to-end scripts in `test/` are not part of it.
- **Check command:** `sh scripts/check.sh`, named at `repo.commands.check` in `i2c.yaml`. It runs the OpenSpec pin check, the OpenSpec config check, the generated-skills check, `go vet ./...` and `loom check` over every workflow folder under `workflows/`, and stops at the first failure. It runs no test. The `idea-to-code:commit` skill runs it before every commit that is not a tests commit, and a failure stops that commit. The code commit runs the test command as well.
- **Test files:** the patterns at `repo.commands.test_files` in `i2c.yaml`. The test lock of the build and of verify uses them. A compile-only stub is not a test file.
- **Generated Dagger code:** after a change of a module's source, run `dagger generate -y`. Run it twice after a change of the function list in `modules/tools`, in `workflows/cve/modules/rate`, in `workflows/tender/modules/sort`, in `modules/code-build`, in `workflows/recall/modules/distill` or in `workflows/advisories/modules/score`, because a module's client for itself is one generation behind (`docs/reference.md`). The generated code goes into the same commit as the source change.
- **One test on its own.** The test command takes no arguments and stops at the first failing tier, so it cannot show each new test's result. For the red check, run each new test on its own: `go test ./<pkg> -run <Name>`, `go test -tags integration ./<pkg> -run <Name>`, or `python3 -m unittest <module>.<Class>.<test>` from the suite's folder (`modules/tools/tests`, `workflows/deep-research/modules/scope/tests`, `workflows/deep-research/modules/research/tests`, `workflows/deep-research/modules/write/tests`, `workflows/cve/modules/rate/tests`, `workflows/tender/modules/sort/tests`, `workflows/recall/modules/distill/tests`, `workflows/advisories/modules/program/tests`, `workflows/advisories/modules/score/tests`, `modules/role/tests`, `modules/code/tests`, `modules/code-build/tests`, `modules/snapshot/tests` or `eval/lessons/tests`). Add `-v` to a Go run to see a test that passes.
- Test levels follow `docs/test-strategy.md`: unit tests for decisions, integration tests for boundaries. No test calls a model or the web.

## Standards and records

- **Behaviour lives in OpenSpec specs** (owner, 2026-11-23). `docs/program-design.md` and `docs/architecture.md` keep structure only, in their rewrite after the MVP. Until then, a change built through the flow writes its behaviour only in its delta spec, never in those two docs. It lists no test in the "Test expectations" of `docs/program-design.md` either: the scenarios of its delta spec stand for its tests.
- A research note that serves no change goes in `docs/research/<name>/`, beside the notes there, or in `ai-platform/research/` when it serves the wider workspace (agent default).
- **A milestone of `docs/roadmap.md` has a folder,** `docs/milestones/<number>-<name>/`, from the day it has a first file. The folder holds the rules of the milestone's test, its `decisions.md`, its recorded results, and a `README.md` that links to the plan, the changes, the research and the results of the milestone. Research that serves several milestones stays in `docs/research/` or `ai-platform/research/`. The evidence of a change stays in its change folder (owner, 2026-12-04).
- **Docs** are plain English with short sentences and no em or en dashes. The product name is plain "Loom". Docs never cite the docs or ADRs of Loom v0: write the lesson out in full.

## OpenSpec

The repo pins OpenSpec 2.1.1 in `tools/openspec/`. Install it once per clone with `npm ci --prefix tools/openspec` (Node 22.20 or newer).

- A SessionStart hook in `.claude/settings.json` puts the pinned `openspec` first on the PATH of every Claude Code session. In a shell, run `direnv allow` once.
- `sh scripts/check-openspec.sh` fails when the `openspec` on the PATH is not the pinned copy.
- OpenSpec's profile and workflow list are set per machine, and they decide which generated skills an update writes. Before the first `openspec init` or `openspec update` on a machine, the owner sets them once, as the flow's README says. They change the global OpenSpec config of that machine, so an agent asks the owner first:

  ```bash
  openspec config set profile custom
  openspec config set workflows '["propose","explore","new","continue","apply","update","verify","archive","sync","ff","bulk-archive","onboard"]'
  ```

- Never run `openspec update` on its own. Run `sh scripts/kit/openspec-update.sh`: it checks the pin and this machine's profile and workflow list, runs the pinned update with the upgrade check off, and checks that all twelve generated skills are still there.
- Never run the upgrade command that `openspec update` may print. It moves OpenSpec off the pin.
- Never edit a generated skill under `.agents/skills/`, or its link under `.claude/skills/`, and never write into one: every update wipes a hand edit. The repo commits the generated skills as OpenSpec writes them. The check command fails when an update would change one. So the check command needs the custom profile and the full workflow list on every machine that commits here. On a new machine, ask the owner to set them before the first build.
- `openspec validate <name> --strict` must pass after every edit of a change folder. An INFO line that says "Archive would refuse this delta" counts as a failure: a capability with no main spec takes only ADDED requirements.
- Every rule under `rules:`, and every line under `operations.<id>.guidance`, in `openspec/config.yaml` is one YAML string. Quote a line that holds `: `, or YAML reads it as a mapping and the config check (`node scripts/kit/check-config.mjs`) refuses it. OpenSpec would drop the whole guidance list of that operation without notice.

## Files that never go into a commit

These rules sit outside the rules of `i2c.yaml`, because they name files that a clone may not have.

- Never commit `HANDOFF.md`, a `.env` file, a key, or anything under `.loom/`.

## Text rules

- Attribution: `Co-Authored-By: Claude <noreply@anthropic.com>`, required at the end of every commit message that an agent wrote.
- Mentions: no `@` before a word, code spans and fenced code included. Glue the `@` to a word or drop it. Search the text for `@` before it is sent.
