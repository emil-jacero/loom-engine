# loom-engine

The Loom kernel, a Go program, and its workflow modules, which are Dagger modules in Python. Start with `README.md` and `docs/README.md`.

## How work is done here

Loom uses the [Idea to Code](https://github.com/emil-jacero/idea-to-code) flow. Feature work goes through an OpenSpec change, in five steps. The owner starts each of the first four, with its command or in words:

1. `/idea-to-code:explore`: grill the idea until no decision is open. Read-only.
2. `/idea-to-code:propose`: write the change folder, then the plan gate.
3. `/idea-to-code:build`: build the change slice by slice, tests first, with fresh writers. Nothing is pushed.
4. `/idea-to-code:verify`, in a fresh session: verify by [`openspec/verify.md`](openspec/verify.md), one fix round, then the result gate.
5. Pull request and archive, after a passed verify and an outcome of the result gate:
   - **Archive.** After the commit of the result gate, the agent runs OpenSpec's `openspec-archive-change` skill for the change, before the push, so that the archive commit goes into the change's own pull request (owner, 2026-11-25).
   - **Push and pull request.** Load the `idea-to-code:pr` skill. It runs the push check of `idea-to-code:owner-gate` before the first push, pushes the working branch with `git push --force-with-lease origin <branch>` (never to `main`), writes the title and the body, and opens the pull request. Give the owner the link. The agent does this on its own, for a change built through the flow only. Any other push needs the owner's ask.
   - **Merge.** The owner merges each pull request. The agent merges none. This is the flow's default merge rule: Loom has no `## Merge rule` section.

A request in words to build, apply or implement an OpenSpec change, or to work through its tasks, loads `idea-to-code:build` and never `openspec-apply-change`.

A verify run on an OpenSpec change also applies `openspec/verify.md`, because the generated verify skill does not name that file.

A bug fix or a chore may be work outside a change. Then one agent may write both the test and the fix, test first (the `idea-to-code:tdd` skill).

The kit skills and the four step commands come from the Claude Code plugin `idea-to-code`, which `.claude/settings.json` names. It follows the plugin's `main` branch, and Claude Code updates it at session start (`autoUpdate`, owner, 2026-11-25). Each person installs it once in each clone: `claude plugin install idea-to-code@idea-to-code --scope project` (owner, 2026-11-25). Load a kit skill by its full name, `idea-to-code:<skill>`. A short name can load another skill: Claude Code has skills of its own named `code-review`, `commit`, `pr` and `verify`. When a session has no `/idea-to-code:build`, the plugin is missing: stop and tell the owner. The `openspec-*` folders in `.claude/skills/` are links to OpenSpec's generated skills in `.agents/skills/`, and their names stay bare.

Start every Claude Code session for Loom work in `loom-engine`, not at the workspace root. The plugin, the OpenSpec PATH hook, the sealed-folder guard and the Read deny rules come from `loom-engine/.claude/settings.json`, which a session started elsewhere does not load.

- Both owner gates are on: the plan gate and the result gate, with the flow's default criteria (owner, 2026-11-23). The review tool is Plannotator.
- The `contract` criterion of the plan gate uses the default definition of a public contract in the `idea-to-code:owner-gate` skill. The list of Loom's contracts under `## Release rules` gives its examples. It is not the whole set.
- Loom is one repo. It has no enhancement store and no tracker issues.
- Loom has no check scripts: `openspec/config.yaml` names no `Slice check:` and no `Test check:`. The build and verify run the gate, the red check and the test lock by hand, as the `CHECKS.md` of `idea-to-code:slice-build` says (agent default).
- Verify takes the plugin's rule for findings: each CRITICAL and WARNING issue of OpenSpec's comparison is a finding, and a suggestion that cites no written rule is a lead (agent default, 2026-11-25). Loom's old rule, that every issue and every check marked not verified is a finding, is dropped: OpenSpec marks design adherence not verified for every small change with no design.
- Loom has no text hook. The `## Text rules` section below, loaded at session start through `CLAUDE.md`, carries the text rules.
- A prototype check is a Go `main` package, a Python script or a shell script. Loom has no CUE and no UI. A Go check in a change's `evidence/` folder carries its own `go.mod`, so that `go build ./...`, `go vet ./...` and `go test ./...` never load it.

## The evaluation is blind

MVP step 4 judges Loom's reports blind (`eval/judging.md`). Until the owner says the judging is done, no agent reads a report on the ten scored questions.

- The paths in this section are named only to keep every agent out of them. They are never among the files that a step reads because the repo guide names them.
- Never open, print, quote or search the files under `eval/baseline/`, `eval/harness/`, `eval/loom/`, `eval/round/` or `.loom/round/`. A check of a report looks at its length and shape only. Never print `eval/round/key.json`.
- Search with a path that leaves these folders out. A `grep -r` or `rg` from the repo root reaches them.
- Git prints file content too. A `git diff`, `git show` or `git log -p` that may reach a sealed folder leaves them out with this pathspec: `-- . ':(exclude)eval/baseline' ':(exclude)eval/harness' ':(exclude)eval/loom' ':(exclude)eval/round' ':(exclude).loom/round'`, run from the repo root. This holds where a plugin skill shows a plain command: the diff that `idea-to-code:code-review` captures and gives its sub-agent, its check that the diff is not empty, and the `git diff --cached` of `idea-to-code:commit`.
- A PreToolUse hook in `.claude/settings.json` (`scripts/kit/sealed-diff-guard.py`) blocks a git command that would print a sealed file: a `git diff`, `git show` or `git log` with a patch, a `git stash show -p`, and every `git format-patch`. When it blocks, ask the owner one question in the form of `idea-to-code:grilling`, with "run it again with the pathspec above" as the recommended option. Never work around the hook.
- The reports on the tuning questions T1 to T3, under `eval/tuning/`, may be read.
- One exception, decided by the owner on 2026-11-25: `eval/factcheck.py` gives the blinded copies in `eval/round/` to a headless Claude Code run that checks their facts, as `eval/judging.md` says. Its output in `eval/round/checks/` is sealed like the reports. With `--propose` it also writes the agent's proposed verdict on facts into `eval/round/verdicts.md`. No other agent reads any of these.
- `.claude/settings.json` denies the Read tool on these folders, for the session and for every sub-agent. It does not stop a script, or a shell command that does not name the file. This rule covers what the settings and the hook miss.
- At the result gate, before Plannotator opens a `review`, set `M=$(git merge-base <Base> HEAD)` and count the sealed paths: `git diff --name-only $M HEAD -- eval/baseline eval/harness eval/loom eval/round | wc -l`. It prints no name. At 0, open the `review` with `options.base` set to the commit `$M`, never to a branch name. Above 0, open no `review`: write `git diff $M HEAD` with the pathspec above to a patch file in the scratch folder, open Plannotator `annotate` on that file with `gate: true`, and tell the owner why.
- A change built through the flow starts from `main`. Run `/idea-to-code:explore`, `/idea-to-code:propose` and `/idea-to-code:build` only on `main`, or on a branch cut from `main` that holds no commit outside `main` and the change. Never on `move-eval-research`, or on any branch with eval work that `main` lacks: Base is always `main`, so such a branch puts the sealed folders in every diff of the build and of verify.
- Every brief to a sub-agent names this rule: the writer briefs of `idea-to-code:slice-build`, the sub-agent of `idea-to-code:code-review` and a research agent included.

## Model runs cost money

Never start a real model run, a `loom` run or a run of the research workflow without the owner's word. Never run the eval scripts (`eval/loom_arm.py`, `eval/baseline.py`, `eval/blind.py`) without it either. A feedback loop, a prototype check or a red check uses `modules/stub`, or the stand-in key of the integration tests.

## Tests and checks

- **Test command:** `sh scripts/test.sh`, named after `Tests:` in `openspec/config.yaml`. It runs the Go unit tests, the Python unit tests and the Go integration tests. It needs a running Dagger engine and takes about 25 seconds. The integration tests give the model a stand-in key, so they call no model. The end-to-end scripts in `test/` are not part of it.
- **Check command:** `sh scripts/check.sh`, named after `Checks before a commit:` in `openspec/config.yaml`. It runs the OpenSpec pin check, the OpenSpec config check, the generated-skills check and `go vet ./...`, and stops at the first failure. It runs no test. The `idea-to-code:commit` skill runs it before every commit that is not a tests commit, and a failure stops that commit. The code commit runs the test command as well.
- **Test files:** the patterns after `Test files:` in `openspec/config.yaml`. The test lock of the build and of verify uses them. Each pattern is rooted at a folder outside the sealed ones: never add a pattern with no slash, or one that starts with `**`, because it reaches the sealed folders. A compile-only stub is not a test file.
- **Generated Dagger code:** after a change of a module's source, run `dagger generate -y`. Run it twice after a change of the function list in `modules/tools`, because that module's client for itself is one generation behind (`README.md`). The generated code goes into the same commit as the source change.
- **One test on its own.** The test command takes no arguments and stops at the first failing tier, so it cannot show each new test's result. For the red check, run each new test on its own: `go test ./<pkg> -run <Name>`, `go test -tags integration ./<pkg> -run <Name>`, or `python3 -m unittest <module>.<Class>.<test>` from the suite's folder (`modules/research/tests`, `modules/tools/tests` or `eval`). Add `-v` to a Go run to see a test that passes.
- Test levels follow `docs/test-strategy.md`: unit tests for decisions, integration tests for boundaries. No test calls a model or the web.

## Standards and records

- **Behaviour lives in OpenSpec specs** (owner, 2026-11-23). `docs/program-design.md` and `docs/architecture.md` keep structure only, in their rewrite after the MVP. Until then, a change built through the flow writes its behaviour only in its delta spec, never in those two docs. It lists no test in the "Test expectations" of `docs/program-design.md` either: the scenarios of its delta spec stand for its tests. This overrides that line of `docs/test-strategy.md`.
- A research note that serves no change goes in `docs/research/<name>/`, beside the notes there (agent default).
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

These rules sit outside the rules sections, because they name files that a clone may not have.

- Never stage a file under `eval/baseline/`, `eval/harness/`, `eval/loom/` or `eval/round/` unless the owner asks.
- Never commit `HANDOFF.md`, a `.env` file, a key, or anything under `.loom/`.

## Commit rules

<!-- Conventional Commits 1.0.0 (owner, 2026-11-23). The types, the typing and the scopes are an agent draft that waits for the owner's approval. Form, Scope and Tests commit keep their defaults. -->

- Types: `feat`, `fix`, `perf`, `refactor`, `test`, `docs`, `build`, `ci`, `chore`, `revert`.
- Subject: the description is imperative and in plain English, as the docs are written. Its first word is lowercase, and it ends with no period. The whole title is under 72 characters.
- Body: write a body when the diff does not say why: the reason, the rule that the change follows, what was tried and rejected, or what the owner decided ("Decided by the owner."). Wrap lines at 72 characters. Use plain sentences or a short list, and do not restate the diff. A small, obvious change needs no body.
- Read `docs/commits.md` before you pick a scope.
- Read staged and unstaged changes only with the sealed folders left out: `git diff --cached` and `git diff` take the pathspec of `## The evaluation is blind`.
- Code that `dagger generate -y` writes goes into the same commit as the source change that made it.
- Commit only on a branch other than `main`.
- Add files by path. Never use `git add -A` or `git add .`.
- Outside a change built through the flow, commit only when the owner asks.

## Release rules

- Releases: no type cuts a release today. When a release tool comes, `feat`, `fix` and `perf` will cut releases. So pick the type by what the commit changes for a person who runs Loom, not by the kind of edit.
- Typing:
  - `feat`: new behaviour that a user of Loom or of a workflow can see: a command, a step, a gate answer, a module function, an eval tool.
  - `fix`: behaviour that was wrong and is now right.
  - `perf`: the same behaviour, faster or cheaper. Fewer model tokens count.
  - `refactor`: the code changes, and the behaviour does not.
  - `test`: only tests, test fixtures and compile-only stubs. Every tests commit, of a slice or of a fix round.
  - `docs`: only docs: `docs/`, `README.md`, `AGENTS.md`, the ADRs, and the records of eval runs.
  - `build`: the build and its pins: `go.mod`, `go.sum`, `dagger.toml`, `dagger.lock`, `tools/openspec/package.json` and `tools/openspec/package-lock.json`.
  - `ci`: CI configuration.
  - `chore`: anything else, such as `.gitignore`.
  - `revert`: undoes an earlier commit. Its body names the hash of that commit.
  - Code that `dagger generate -y` writes takes the type of the source change that made it.
  - A commit that holds only `openspec/changes/<change name>/build-report.md` is `chore(openspec): record the build report of <change name>`, also after a fix round (agent default).
  - The commit of the result gate is `chore(openspec): record the result gate of <change name>` (agent default).
  - The archive commit is `docs(openspec): archive <change name>`.
- Breaking footer: the commit that makes a breaking change ends its body with the `BREAKING CHANGE:` footer, which says what broke and how a user moves to the new form. The pull request body ends with the same footer, in its footer block.
- Body traps: no body line starts with a word followed by `(`, such as `feat(`. A release tool reads such a line as the title of another commit.
- A change is breaking when it breaks a public contract of Loom: an interface that another repo or a user consumes, a config key and a file format included. These are Loom's contracts today. The list gives examples and is not the whole set:
  - the `loom` commands, their arguments and their output;
  - the envelope that a step returns;
  - the topology format;
  - the schema of the store;
  - a module function that another module or the kernel calls;
  - the environment variables that `loom` reads: `LOOM_HOME`, `LOOM_PROXY_ADDR`, `ANTHROPIC_API_KEY`, `ANTHROPIC_BASE_URL` and `BRAVE_API_KEY`;
  - the layout of the kernel's local state folder, the store and the artifacts in it.

## Text rules

- Attribution: `Co-Authored-By: Claude <noreply@anthropic.com>`, required at the end of every commit message that an agent wrote.

## Pull request rules

- Style: plain English, as the docs of this repo are written: short sentences (at most 20 words in a step the reviewer must do, 25 elsewhere), one idea per sentence, active voice, simple tenses, one meaning per word, no idioms, no hedging (should, may, might, could, probably), no contractions, no em dashes or en dashes. Describe the change, not the author. Use Loom's own words, as `docs/` uses them.

## Decision records

- ADR folder: `docs/adr/`.
- Cross-repo decisions: a decision that binds Loom and another repo is not written into this repo. Name it to the owner as an open next step. Never open an entry in an enhancements repo or an issue in a `.github` repo.
- An ADR is named `NNNN-<slug>.md`, with the next free four-digit number. It follows the form of the newest ADR in `docs/adr/` (agent default).
- For a change, an ADR is written in explore, never in propose.

## Written standards

<!-- The ten rules of docs/principles.md (owner, 2026-11-21); docs/test-strategy.md for tests (agent default). -->

- `docs/principles.md`
- `docs/test-strategy.md`
