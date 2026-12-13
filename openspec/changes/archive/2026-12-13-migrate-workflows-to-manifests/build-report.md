# Build report: migrate-workflows-to-manifests

Base: main

The build ran in one session at autonomy `run`, from S1 to S5, with no stop and no resume.

## Slices and commits

| Slice | Tests commits | Code commit |
| --- | --- | --- |
| S1 choice | 7944564 test(choice): cover the choice workflow as a workflow folder; 7a7adea test(choice): point the choice tests at the workflow folder | 087109c feat(choice): run the choice workflow from its workflow folder |
| S2 cve and tender | 4831ea4 test(workflows): cover the cve and tender workflows as workflow folders | 6ff8e80 feat(workflows): run the cve and tender workflows from workflow folders |
| S3 recall and policy script | f1909d5 test(recall): cover the recall workflow folder and the policy paths | d781aa7 feat(recall): run the recall workflow from its workflow folder |
| S4 deep-research split | 25a4bfb test(workflows): cover the deep-research split and the loom arm; 66d2600 test(role): scan the step modules under workflows for copies of the shared code | b03c923 feat(workflows): split deep-research into three step modules |
| S5 legacy removal | b264ee6 test(kernel): cover the removal of legacy loading and the stub helpers | e5440c7 feat(kernel)!: remove legacy workflow loading and LOOM_MODULES |

Docs commit: eb70ef3 docs: describe workflow folders in place of workflow modules.

## Assumptions of the writers

### S1
- Test writer. What is the step function called inside `step.py`? It stays `decide`, and the moved suite calls `step.decide(bundle, new_chat, tools)`.
- Test writer. How does the suite find a package whose name the spec does not give? It takes the one folder under `src/` that holds `step.py`.
- Test writer. How is "hides run" tested? By reading `__init__.py` with `ast`: the Dagger object exposes exactly `run` and `answer`, and `NOT_TOOLS` leaves only `answer`.
- Test writer. Where does the test of one real model call go? In `internal/kernel/`, where the stand-in model server lives.
- Test writer. Where does the `loom check choice` test go? In the integration file, as the stub's check does. It makes no Dagger call.
- Test writer. Must the old recall integration test survive the deletion of `modules/choice`? Yes. Its choice start now names `workflows/choice`.
- Test writer. Must the step pick the letter "a" in the kernel test? No. The stand-in gives a fixed reply with an offered letter.
- Code writer. What are the module and package called? `choice-decide` and `choice_decide`, with the self-client import `dagger_clients.choice_decide`.
- Code writer. Does `run` need hiding? Yes. `NOT_TOOLS` is `("run",)`, and the old `workflow` entry is gone.
- Code writer. Does the suite loop in `scripts/test.sh` need a guard? Yes: `[ -d "$suite" ] &&`, so an unmatched glob is skipped.
- Code writer. How is a module with a client for itself generated? First without the self-client, then with it restored, and `dagger generate -y` twice.

### S2
- Test writer. Where do the shared Go helpers go? In the cve test files. The choice tests stay as they were.
- Test writer. How does the short-name test avoid the old module? `LOOM_MODULES` points at an empty folder.
- Test writer. What does "`loom check` passes" check? No error, and the output names the workflow.
- Test writer. What does the step suite call? `step.rate` and `step.sort`, with `NOT_TOOLS`, as S1 kept `step.decide`.
- Test writer. Does the tender kernel test check the model name? No. The moved Python suite checks `claude-haiku-5-5`.
- Test writer. Is the `LOOM_MODULES` that `eval/cve.py` set tested? No. S5 removed it.
- Test writer. Which tests in `eval/test_policy.py` change? None in S2. S3 moved the tender paths.
- Code writer. Module and package names: `cve-rate`, `tender-sort`, `cve_rate`, `tender_sort`.
- Code writer. Do the manifests need more than the old topologies declared? No. Each copies only what its topology declared.

### S3
- Test writer. Where do the manifest tests go? In Go, in `cmd/loom/recall_workflow_integration_test.go`, which reads the raw `workflow.json`. `test_topology.py` is gone.
- Test writer. Does the annotate method need `"function": "annotate"`? The test does not check that key.
- Test writer. Where does `distill` route on `done`? To the gate `review`.
- Test writer. How is "run hidden from the model" tested? `NOT_TOOLS` leaves only the six reply tools, and the stand-in's request lists nine tools and no `run`.
- Test writer. Must the policy start keep its argument order? Yes: `workflows/recall`, `tender-sort`, `--slot`, `recall=lessons`, `--prompt`.
- Test writer. Which `eval/policy.py` starts does the scenario cover? All of them: round, distill, final and probes.
- Test writer. Must `eval/policy.py` stop setting `LOOM_MODULES` in S3? No. S5 removed it.
- Test writer. Should the stand-in refuse `modules/...` paths? No. The path tests carry the check.
- Code writer. Does `NOT_TOOLS` need other names? No, `("run",)` is the whole list.
- Code writer. Does `step.distill` keep its name? Yes. Only the Dagger entry was renamed.
- Code writer. Does `eval/cve/README.md` take the short name `recall`? Yes, run from the repo root.
- Code writer. Does `docs/commits.md` keep the scope `recall`? Yes, with the path `workflows/recall/`.

### S4
- Test writer. Where do the tests find each step's code? In the one folder under `src/` that holds the named file. Scope holds `checks.py`, `prompts.py`, `artifacts.py` and `plan_text.py`; research and write hold `checks.py`, `prompts.py` and `artifacts.py`.
- Test writer. Which functions does each step module expose? Exactly `run`.
- Test writer. What does research's `run` take? `bundle`, the secret `search_key`, and `search_url` and `private_hosts` with defaults.
- Test writer. How do the old topology fields map to the manifest? `continue_on: approve` with the jump `revise → scope` becomes `on: {approve: research, revise: scope}`; the last step goes `done → deliver`; the annotate methods point at `../../modules/plannotator`; the secret is `secrets: {search_key: BRAVE_API_KEY}`.
- Test writer. How strict are the feedback checks? The scope texts and report ratings match the old topology exactly. The slot `recall` needs a description that is not empty.
- Test writer. Where does the check that only research binds tools go? In Go, by reading `dagger.toml` and each `pyproject.toml` line by line, so that no new direct dependency comes in.
- Test writer. How is `eval/loom_arm.py` tested without running it? `main()` runs with `subprocess.run` replaced by a stand-in and `Popen` refused. No process runs and no model is called.
- Test writer. How is "names `workflows/deep-research`" read? The start argument, resolved from the cwd of the loom call, is the repo's `workflows/deep-research`.
- Test writer. Where go tests of a helper that two steps share? `page_key` is tested in both research and write.
- Code writer. Class and package names follow the stub: `DeepResearchScope`, `deep_research_scope`, and so on.
- Code writer. Each step module keeps its own `MODEL` and `EFFORT`.
- Code writer. `--module` of `eval/loom_arm.py` keeps its name and now takes a folder path, default `workflows/deep-research`.
- Test-correction writer. Which folders does the layout test scan? Every folder with a `src/` under `modules/` and `workflows/*/modules/*`, except `modules/role` by its full path. Both of its tests carry the sanity line.

### S5
- Test writer. Which function refuses the legacy form? `ParseManifest`, and `LoadWorkflow` above it. The error names the word "legacy".
- Test writer. How does a test hold a stored legacy run? It stores a topology with no schema through `NewRun` and `CreateRun`, ready at scope.
- Test writer. Where does `loom serve` print the error? Stdout, stderr or the returned error. Serve goes on with the next ready run.
- Test writer. What does `loom start` say for a folder whose `workflow.json` is a list? It names the legacy form and creates no run.
- Test writer. How do fake runs answer once every step calls `run`? By the last part of the module path.
- Test writer. How does a missing module still reach `loom open`? The test deletes the module folder after the start.
- Test writer. The snapshot start scenario uses a small folder whose step names `records`, plus `workflows/recall`.
- Test writer. "After modules/stub is removed" is a check at the top of `test/restart.sh` and `test/stop.sh`.
- Code writer. How does serve skip a legacy run when `NextReady` returns the oldest? `NextReady` takes a skip list, and the kernel keeps the skipped ids for the life of the process, so the error prints once per run.
- Code writer. What counts as a stored legacy run? Any run whose topology schema is not `loom.workflow/v1`.
- Code writer. What does `loom check` do with a folder with no `workflow.json`? The same refusal, naming `workflow.json`.
- Code writer. What about `loom answer` on a stored legacy run at a gate? Left as is: such an answer ends the run as abandoned. Only `serve` was in scope.

### Docs pass
- Is `docs/mvp.md` a record? Yes, the frozen scope of milestone 1, so its `workflow()` lines stay.
- Are `docs/architecture.md` and `docs/program-design.md` live docs? Yes: their topology source and folder tree now name workflow folders.
- Does the roadmap line of milestone 3 describe the past? Yes, in the past tense.

## Bugs, fix slices and leads

No bug was fixed and no fix slice was added. Leads:

- `workflows/stub` and `workflows/deep-research` are both named `deep-research`, so a snapshot or recall run that learns from `deep-research` by name takes runs of both. `modules/stub` had the same name before. No requirement of this change covers it. The README now says it.
- `loom answer` on a stored legacy run waiting at a gate ends that run as abandoned. Only `loom serve` refuses a legacy run.
- The delta spec of `gate-methods` still says the annotate function is "required in legacy module topologies", a form that no longer exists.
- A test of the deep-research step outputs does not compare against the old module directly. The canned-reply assertions and the moved unit suites cover them.

## Disputed tests

None.

## Guard tests

- S3: `test_a_later_round_binds_the_lessons`, `test_a_round_waits_for_the_round_before_it`, `test_each_policy_has_its_own_store` and `test_a_round_with_no_correction_needs_no_distiller_run` guard the policy scenarios of the same names.
- S4: `TestWorkflowStubRunTakesTheSlotRecall`, `TestWorkflowStubReportShowsItsMethods`, `TestFeedbackFieldsAreListed` and `TestFeedbackFieldsOfAStubRunAreListed` guard the stub runs, whose shared helpers moved.
- S5: the tests of feedback fields, workflow slots, gate methods and snapshot blocks on manifests (`TestParseManifest*` in `internal/kernel`, `TestStartOfAManifestWith*` in `cmd/loom`), the fixed entry tests (`TestDaggerLaunchLocalManifestStepRunsFixedEntryWithoutAllowLLM`, `TestDaggerLaunchRemoteManifestStepPassesAllowLLM`, `TestDaggerOpenPageNeverPassesAllowLLM`), the stub manifest tests, the `Next` tests on manifests, `TestEveryWorkflowOfTheRepoIsAWorkflowFolderThatPassesLoomCheck`, `TestNoManifestNamesARootModuleAsAnAgentStep` and `TestDaggerReportsAFailedCall`. Each guards its scenario of the modified requirements, whose behaviour the kernel already had for manifests.

## Base and checkout failures

None. The build ran on `migrate-workflows-to-manifests`, cut from `main` at 7c64a11, in the worktree `.claude/worktrees/migrate-workflows-to-manifests`.

## Failed checks

- S1, tests commit, round 1: `git add` stopped on the pathspec of the deleted folder `modules/choice/tests`, so 7944564 holds only the staged renames. A second tests commit, 7a7adea, with the same `Tests-For: S1` trailer, holds the rest. The S1 code staging hit the same pathspec error and was staged again without the deleted folder.
- S4, test command, round 1: `modules/role/tests/test_layout.py`, outside the slice's test list, still expected `modules/research` and scanned only `modules/`. A fresh test writer extended it to `workflows/*/modules/*`. It was red at 25a4bfb for the right reason, and went in as the second tests commit 66d2600. The test command then passed.
- S5, code staging: `git add` stopped on `modules/stub`, which was already staged as removed. Staged again without that path.

The red checks and the test locks of all five slices passed. In S5 the test lock let through only the generated `sdk/` and `clients/` folders of `test/modules/*`, because every file under `test/` is a test file and the helper modules need their generated Dagger code.

The title of 66d2600 has 79 characters, over the limit of 72. It was counted after the commit, and the flow amends no commit.

## Stops

None.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at each code commit and at the docs commit

## Fix round

The first verify (Base: main) found 14 items and no critical issue. Each finding, its route and its outcome:

| Finding | Route | Outcome |
| --- | --- | --- |
| Test lock: e5440c7 adds 156 files under `test/**` with no `Tests-For` trailer, all generated Dagger code of `test/modules/*` | Owner | The owner kept the files. |
| D1 to D3: `docs/program-design.md` shows the removed `Step` fields, `Runner.Workflow`, the old `NextReady` and `workflow()` | Fix | Fixed in 45bc46e. |
| D4: `README.md` names the old role path `../role` | Fix | Fixed in 45bc46e. |
| D5: `README.md` and `docs/snapshots.md` show a snapshot example in the refused list form | Fix | Fixed in 45bc46e, as a `loom.workflow/v1` manifest. |
| D6: `docs/architecture.md` labels the part "workflow module" | Fix | Fixed in 45bc46e. |
| P1: 66d2600, title of 79 characters | Past commit | The owner kept it. |
| P2: 9a503d4, type `docs` where the typing rule gives `chore` | Past commit | The owner kept it. |
| P3: eb70ef3, docs title with no scope | Past commit | The owner kept it. |
| P4: e5440c7, a body line of 73 characters | Past commit | The owner kept it. |
| W1: the gate-methods specs name the legacy module form | Owner, then Test first | The owner chose to drop the clause and add a MODIFIED delta for "A workflow declares the methods of an artifact". Written in 6c1fc9f, with two guard tests. |
| W2: the recall-workflow delta drops two rules of the reply schema | Owner, then Test first | The owner chose to put the two sentences back. Written in 6c1fc9f. Existing tests cover both sentences. |
| W3: no record of a run of `test/restart.sh` and `test/stop.sh` | Owner | The owner chose a new run. Both passed, recorded in 74e3877 (`evidence/02-end-to-end/`). |

Commits of the round:

- 6c1fc9f test(kernel): guard the default annotate function without legacy wording (Tests-For: verify). It holds the spec edits of W1 and W2 and the guard tests `TestParseManifestRefusesAPageOfAnArtifactWithNoModule` and `TestStartOfAManifestWithAGateThatListsAnUnknownKindCreatesNoRun`. Both passed at once, because the kernel already refuses those shapes. No red check, as for guards.
- 45bc46e docs(kernel): drop the removed legacy fields from the design docs.
- 74e3877 chore(openspec): record the end-to-end run of the stub workflow.

The title of 6c1fc9f has 72 characters, and the subject rule asks for under 72. It was counted and committed in one call, so the count was not read before the commit. The flow amends no commit.

Assumptions of the round's writers:

- Test writer. Which sentences count? Every sentence of the two edited requirements, also the removed legacy clause, which the legacy-refusal test guards.
- Test writer. Which seam covers "when the run starts"? `loom start` in `cmd/loom`, with one malformed list (an unknown kind) for the sentence.
- Test writer. Does the artifact "names a module" rule need its own test? Yes. Only the gate case had one.
- Code writer. The snapshot example names an illustrative step `read` on `./modules/read`.
- Code writer. The `Topology` struct in the design doc shows the core fields, with a comment for `Feedback`, `Slots` and `Snapshot`.
- Code writer. The Go comment of `Run.Module` in `store.go` still says "workflow module". Only the doc changed.

Questions put to the owner: the eight above (test lock, four past commits, W1, W2, W3). No bug was found, and no bug was left.

Leads, for the owner, with no fix:

- ADR 0018 and ADR 0019 were amended with no date line.
- `read(bundle)`, `MODEL` and `EFFORT` repeat in the three deep-research step modules; `page_key` is in both `research` and `write`, by the design.
- `Dagger.Launch` no longer reads its `module` argument.
- `start` in `cmd/loom/main.go` calls `SettleBuiltinTools` in two type cases.
- `Kernel.Tick` writes the legacy-run error to `os.Stderr` from inside the kernel, and its skip list grows for the life of the process.
- `workflows/stub` and `workflows/deep-research` share the name `deep-research`.
- `loom answer` on a stored legacy run at a gate ends the run as abandoned.
- `check_config.py` warns about seven OpenSpec skills that the flow never loads. The repo keeps all twelve on purpose.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at 45bc46e and 74e3877

### Answers

- Answer: lock | e5440c782ae1f41f96cee21095d77c3cfa9ead09 | keep | test/modules/probe/clients/core/pyproject.toml,test/modules/probe/clients/core/ruff.toml,test/modules/probe/clients/core/src/dagger_clients/core/__init__.py,test/modules/probe/clients/core/src/dagger_clients/core/py.typed,test/modules/probe/sdk/LICENSE,test/modules/probe/sdk/README.md,test/modules/probe/sdk/entrypoint/build.dang,test/modules/probe/sdk/entrypoint/dang.toml,test/modules/probe/sdk/entrypoint/main.dang,test/modules/probe/sdk/entrypoint/types.dang,test/modules/probe/sdk/entrypoint/workspace_reader.py,test/modules/probe/sdk/pyproject.toml,test/modules/probe/sdk/ruff.toml,test/modules/probe/sdk/src/dagger/__init__.py,test/modules/probe/sdk/src/dagger/_engine/_version.py,test/modules/probe/sdk/src/dagger/_exceptions.py,test/modules/probe/sdk/src/dagger/_managers.py,test/modules/probe/sdk/src/dagger/client/__init__.py,test/modules/probe/sdk/src/dagger/client/_clients.py,test/modules/probe/sdk/src/dagger/client/_config.py,test/modules/probe/sdk/src/dagger/client/_connection.py,test/modules/probe/sdk/src/dagger/client/_core.py,test/modules/probe/sdk/src/dagger/client/_descriptor.py,test/modules/probe/sdk/src/dagger/client/_guards.py,test/modules/probe/sdk/src/dagger/client/_load.py,test/modules/probe/sdk/src/dagger/client/_session.py,test/modules/probe/sdk/src/dagger/client/base.py,test/modules/probe/sdk/src/dagger/log.py,test/modules/probe/sdk/src/dagger/mod/__init__.py,test/modules/probe/sdk/src/dagger/mod/__main__.py,test/modules/probe/sdk/src/dagger/mod/_api.py,test/modules/probe/sdk/src/dagger/mod/_arguments.py,test/modules/probe/sdk/src/dagger/mod/_converter.py,test/modules/probe/sdk/src/dagger/mod/_describe.py,test/modules/probe/sdk/src/dagger/mod/_entrypoint.py,test/modules/probe/sdk/src/dagger/mod/_exceptions.py,test/modules/probe/sdk/src/dagger/mod/_module.py,test/modules/probe/sdk/src/dagger/mod/_naming.py,test/modules/probe/sdk/src/dagger/mod/_resolver.py,test/modules/probe/sdk/src/dagger/mod/_types.py,test/modules/probe/sdk/src/dagger/mod/_utils.py,test/modules/probe/sdk/src/dagger/mod/cli.py,test/modules/probe/sdk/src/dagger/provisioning/__init__.py,test/modules/probe/sdk/src/dagger/provisioning/_config.py,test/modules/probe/sdk/src/dagger/provisioning/_connection.py,test/modules/probe/sdk/src/dagger/provisioning/_download.py,test/modules/probe/sdk/src/dagger/provisioning/_engine.py,test/modules/probe/sdk/src/dagger/provisioning/_exceptions.py,test/modules/probe/sdk/src/dagger/provisioning/_progress.py,test/modules/probe/sdk/src/dagger/provisioning/_session.py,test/modules/probe/sdk/src/dagger/py.typed,test/modules/probe/sdk/src/dagger/telemetry.py,test/modules/read-snapshot/clients/core/pyproject.toml,test/modules/read-snapshot/clients/core/ruff.toml,test/modules/read-snapshot/clients/core/src/dagger_clients/core/__init__.py,test/modules/read-snapshot/clients/core/src/dagger_clients/core/py.typed,test/modules/read-snapshot/sdk/LICENSE,test/modules/read-snapshot/sdk/README.md,test/modules/read-snapshot/sdk/entrypoint/build.dang,test/modules/read-snapshot/sdk/entrypoint/dang.toml,test/modules/read-snapshot/sdk/entrypoint/main.dang,test/modules/read-snapshot/sdk/entrypoint/types.dang,test/modules/read-snapshot/sdk/entrypoint/workspace_reader.py,test/modules/read-snapshot/sdk/pyproject.toml,test/modules/read-snapshot/sdk/ruff.toml,test/modules/read-snapshot/sdk/src/dagger/__init__.py,test/modules/read-snapshot/sdk/src/dagger/_engine/_version.py,test/modules/read-snapshot/sdk/src/dagger/_exceptions.py,test/modules/read-snapshot/sdk/src/dagger/_managers.py,test/modules/read-snapshot/sdk/src/dagger/client/__init__.py,test/modules/read-snapshot/sdk/src/dagger/client/_clients.py,test/modules/read-snapshot/sdk/src/dagger/client/_config.py,test/modules/read-snapshot/sdk/src/dagger/client/_connection.py,test/modules/read-snapshot/sdk/src/dagger/client/_core.py,test/modules/read-snapshot/sdk/src/dagger/client/_descriptor.py,test/modules/read-snapshot/sdk/src/dagger/client/_guards.py,test/modules/read-snapshot/sdk/src/dagger/client/_load.py,test/modules/read-snapshot/sdk/src/dagger/client/_session.py,test/modules/read-snapshot/sdk/src/dagger/client/base.py,test/modules/read-snapshot/sdk/src/dagger/log.py,test/modules/read-snapshot/sdk/src/dagger/mod/__init__.py,test/modules/read-snapshot/sdk/src/dagger/mod/__main__.py,test/modules/read-snapshot/sdk/src/dagger/mod/_api.py,test/modules/read-snapshot/sdk/src/dagger/mod/_arguments.py,test/modules/read-snapshot/sdk/src/dagger/mod/_converter.py,test/modules/read-snapshot/sdk/src/dagger/mod/_describe.py,test/modules/read-snapshot/sdk/src/dagger/mod/_entrypoint.py,test/modules/read-snapshot/sdk/src/dagger/mod/_exceptions.py,test/modules/read-snapshot/sdk/src/dagger/mod/_module.py,test/modules/read-snapshot/sdk/src/dagger/mod/_naming.py,test/modules/read-snapshot/sdk/src/dagger/mod/_resolver.py,test/modules/read-snapshot/sdk/src/dagger/mod/_types.py,test/modules/read-snapshot/sdk/src/dagger/mod/_utils.py,test/modules/read-snapshot/sdk/src/dagger/mod/cli.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/__init__.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_config.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_connection.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_download.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_engine.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_exceptions.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_progress.py,test/modules/read-snapshot/sdk/src/dagger/provisioning/_session.py,test/modules/read-snapshot/sdk/src/dagger/py.typed,test/modules/read-snapshot/sdk/src/dagger/telemetry.py,test/modules/stub-page/clients/core/pyproject.toml,test/modules/stub-page/clients/core/ruff.toml,test/modules/stub-page/clients/core/src/dagger_clients/core/__init__.py,test/modules/stub-page/clients/core/src/dagger_clients/core/py.typed,test/modules/stub-page/sdk/LICENSE,test/modules/stub-page/sdk/README.md,test/modules/stub-page/sdk/entrypoint/build.dang,test/modules/stub-page/sdk/entrypoint/dang.toml,test/modules/stub-page/sdk/entrypoint/main.dang,test/modules/stub-page/sdk/entrypoint/types.dang,test/modules/stub-page/sdk/entrypoint/workspace_reader.py,test/modules/stub-page/sdk/pyproject.toml,test/modules/stub-page/sdk/ruff.toml,test/modules/stub-page/sdk/src/dagger/__init__.py,test/modules/stub-page/sdk/src/dagger/_engine/_version.py,test/modules/stub-page/sdk/src/dagger/_exceptions.py,test/modules/stub-page/sdk/src/dagger/_managers.py,test/modules/stub-page/sdk/src/dagger/client/__init__.py,test/modules/stub-page/sdk/src/dagger/client/_clients.py,test/modules/stub-page/sdk/src/dagger/client/_config.py,test/modules/stub-page/sdk/src/dagger/client/_connection.py,test/modules/stub-page/sdk/src/dagger/client/_core.py,test/modules/stub-page/sdk/src/dagger/client/_descriptor.py,test/modules/stub-page/sdk/src/dagger/client/_guards.py,test/modules/stub-page/sdk/src/dagger/client/_load.py,test/modules/stub-page/sdk/src/dagger/client/_session.py,test/modules/stub-page/sdk/src/dagger/client/base.py,test/modules/stub-page/sdk/src/dagger/log.py,test/modules/stub-page/sdk/src/dagger/mod/__init__.py,test/modules/stub-page/sdk/src/dagger/mod/__main__.py,test/modules/stub-page/sdk/src/dagger/mod/_api.py,test/modules/stub-page/sdk/src/dagger/mod/_arguments.py,test/modules/stub-page/sdk/src/dagger/mod/_converter.py,test/modules/stub-page/sdk/src/dagger/mod/_describe.py,test/modules/stub-page/sdk/src/dagger/mod/_entrypoint.py,test/modules/stub-page/sdk/src/dagger/mod/_exceptions.py,test/modules/stub-page/sdk/src/dagger/mod/_module.py,test/modules/stub-page/sdk/src/dagger/mod/_naming.py,test/modules/stub-page/sdk/src/dagger/mod/_resolver.py,test/modules/stub-page/sdk/src/dagger/mod/_types.py,test/modules/stub-page/sdk/src/dagger/mod/_utils.py,test/modules/stub-page/sdk/src/dagger/mod/cli.py,test/modules/stub-page/sdk/src/dagger/provisioning/__init__.py,test/modules/stub-page/sdk/src/dagger/provisioning/_config.py,test/modules/stub-page/sdk/src/dagger/provisioning/_connection.py,test/modules/stub-page/sdk/src/dagger/provisioning/_download.py,test/modules/stub-page/sdk/src/dagger/provisioning/_engine.py,test/modules/stub-page/sdk/src/dagger/provisioning/_exceptions.py,test/modules/stub-page/sdk/src/dagger/provisioning/_progress.py,test/modules/stub-page/sdk/src/dagger/provisioning/_session.py,test/modules/stub-page/sdk/src/dagger/py.typed,test/modules/stub-page/sdk/src/dagger/telemetry.py | 2026-12-13T11:56Z
- Answer: past | 66d2600c18daebcfd164f4e1ebf16e798fc963fe | keep | title of 79 characters, over the limit of 72 | 2026-12-13T11:56Z
- Answer: past | 9a503d446c929b38aab26cd72c692fb5e2bd8da4 | keep | type docs where the typing rule gives chore for the build report | 2026-12-13T11:56Z
- Answer: past | eb70ef3abe3fc6f4c051f18985a1eeb003ac254b | keep | docs title with no scope | 2026-12-13T11:56Z
- Answer: past | e5440c782ae1f41f96cee21095d77c3cfa9ead09 | keep | a body line of 73 characters, over the wrap of 72 | 2026-12-13T11:56Z

## Fix round

The second verify (Base: main) found three items and no critical issue or OpenSpec warning. The owner started this round with the answers below.

| Finding | Route | Outcome |
| --- | --- | --- |
| D7: `docs/test-strategy.md:25` says a typo in a jump target fails only when that path runs | Fix | Fixed in a843505, with `docs/program-design.md:208`, which still named jumps. |
| Lead: `eval/loom_arm.py` passes a relative `--module` to `loom start` unresolved, from the store folder | Owner, then Test first | The owner chose to fix it with a test. Test d83e3a7, red before the fix; fixed in 5f93ae6. |
| P5: 6c1fc9f, title of 72 characters, where the rule asks for under 72 | Past commit | The owner kept it. |
| P6: 2c5317f, titled "record the fix round", where the typing rule gives "record the build report of <change name>" | Past commit | The owner kept it. |

Commits of the round:

- d83e3a7 test(eval): cover a relative workflow folder in the loom arm (Tests-For: verify). Red: the start argument resolved under the store folder, not under the repo.
- 5f93ae6 fix(eval): resolve the workflow folder of the loom arm.
- a843505 docs(kernel): say that loom start checks every transition.

The typing rule's title for the commit of this report, `chore(openspec): record the build report of migrate-workflows-to-manifests`, has 74 characters, over the subject limit of 72. The two rules conflict for this change name. The commit of this section takes the typing rule's title, as the owner was told with question P6.

Assumptions of the round's writers:

- Test writer. How does the test act as a caller in the repo root? `run_scored` enters the repo folder with `contextlib.chdir` and takes extra arguments, so the existing callers are unchanged.
- Test writer. The test checks the folder that the start argument names from the cwd of the loom call, not how the fix builds the path.
- Code writer. The path is resolved once, right after the arguments are parsed, so every use of `--module` agrees, the key check included.
- Code writer. The sentence of `docs/test-strategy.md` keeps its deferral date as history and says that milestone 3 closed it.

Questions put to the owner: D7, the lead, P5 and P6. No bug was left.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at 5f93ae6 and a843505

### Answers

- Answer: past | 6c1fc9fac5cd86c9b933ca198d72c81a54bfd916 | keep | title of 72 characters, where the rule asks for under 72 | 2026-12-13T12:10Z
- Answer: past | 2c5317f120a8dc19535a583f68e011348440adba | keep | build report commit titled record the fix round, not record the build report | 2026-12-13T12:10Z

## Fix round

The third verify (Base: main) found one item, a commit title, and no critical issue or OpenSpec warning. Its lead 1 showed that main had moved during the run: bd294e5 removed the choice workflow, the eval scripts and their specs, and faa818b set that work commits directly on main.

| Finding | Route | Outcome |
| --- | --- | --- |
| P7: c58c712, title of 74 characters, the exact title of the typing rule for this change name | Past commit | The owner kept it. |
| Lead 1: main removed parts of this change, and a trial merge gave 92 conflicts | Owner | The owner chose to merge main into the branch, take every removal, and trim the change. Done in dccda8d. |

The merge commit dccda8d:

- takes every removal of main: `workflows/choice`, `eval/` and its tests, `cmd/loom/choice_workflow_integration_test.go`, `internal/kernel/choice_integration_test.go`, and the choice-decide scope of `dagger.toml`;
- keeps this branch's side where git paired main's removal of the `modules/choice` generated code with this branch's new files under `test/modules/` and `workflows/cve/`;
- ports main's edits: the recall test learns from the CVE workflow, the deep-research step modules cite `docs/milestones/1-mvp/questions.md`, and `docs/test-strategy.md` takes main's revision;
- drops `eval/test_*.py` from `repo.commands.test_files` and the eval tier from `scripts/test.sh`;
- trims the change folder: no delta for `choice-workflow` or `policy-rounds`; the requirement on the scripts keeps only the end-to-end scripts; the list of workflow folders has five; a note in the proposal, the design and the tasks; ledger entry q23 replaces q1.

The merge edits test files (`cmd/loom/cve_workflow_integration_test.go`, `cmd/loom/recall_workflow_integration_test.go`, `cmd/loom/feedback_test.go`, `cmd/loom/repo_layout_test.go`) and deletes the choice tests. The test lock reads no merge commit, so this report names them. Each edit takes main's side or removes what main removed.

The full test command and the check command passed on the merged tree.

Questions put to the owner: how the branch takes in main, and P7.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at dccda8d

### Answers

- Answer: past | c58c7126e4b46debb3c78bc408dd1dfe86eedb66 | keep | title of 74 characters, the typing rule title for this change name | 2026-12-13T12:30Z

## Fix round

The fourth verify (Base: main), on the merged branch, found five items and no critical issue.

| Finding | Route | Outcome |
| --- | --- | --- |
| 1: 34837a5, title of 74 characters, the typing rule's title | Past commit | The owner kept it. The owner then amended the typing rule: a build report title that reaches 72 characters drops the change name (c9f5581). |
| 2: the proposal keeps the eval user story, which no requirement covers | Fix | Dropped in 18499d5. |
| 3: the bodies of `proposal.md` and `design.md` still describe choice and the eval scripts | Fix | Rewritten in 18499d5. The slice blocks S1 and S3 keep what was built, with a line that main removed choice and the policy script. The seam row "Eval scripts" stays, because S3 and S4 name it, and says no test goes through it now. |
| 4, 5: `README.md` names `modules/cve/tests` and `modules/tender/tests` | Fix | Fixed in ff867c3. |
| Lead: `docs/milestones/2-feedback/cve-look-1/data.md` lost the command that ran in look 1 | Owner | The owner chose to put it back: 6820dfb restores `loom start modules/recall`. |

Commits of the round: c9f5581, 18499d5, ff867c3 and 6820dfb. The full test command passed, and the check command passed at each commit.

Assumptions of the round's writer:

- The notes of S1 and S3 go right under their headings.
- The Delivers and Done when lines of S1 to S4 keep their wording, because they describe what was built.

Questions put to the owner: 34837a5, the conflict of the two title rules, and the record of look 1.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at c9f5581, 18499d5, ff867c3 and 6820dfb

### Answers

- Answer: past | 34837a59909fedd5b688c48114b0f11c25330655 | keep | title of 74 characters, the typing rule title for this change name | 2026-12-13T12:53Z

## Fix round

The fifth verify (Base: main) found two items and no critical issue, no commit finding and no test-lock offence. The owner answered both, and one lead.

| Finding | Route | Outcome |
| --- | --- | --- |
| D1: the main spec `start-prompt` says `loom start <module>` | Owner, then Test first | The owner chose a MODIFIED delta that says `loom start <workflow>`. Written in 83a374a. The existing test `TestPromptIsPartOfTheInputOfTheRun` starts a workflow folder and guards it. |
| D2: the main spec `role-package` names the research module | Owner, then Test first | The owner chose to remove the requirement and add it again for the three step modules of `workflows/deep-research`. Written in 83a374a. Existing tests guard each scenario: `PromptsAreTheSameAsBefore` and `TheRoleReadsTheLessonTexts` in the three suites, and `TestScopeReturnsThePlanItsModelWrote`. |
| Lead: `docs/program-design.md:206` says `done` goes to the next step | Owner | The owner chose to fix it. Fixed in 9ce963b. |

Commits of the round: 83a374a and 9ce963b. The round added no test, because every scenario of the two deltas already had a passing test. The full test command passed, and the check command passed at each commit.

Questions put to the owner: the two deltas, and the line of `docs/program-design.md`.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at 83a374a and 9ce963b

## Fix round

The sixth verify (Base: main) found one item, a spec warning, and nothing else. The session then searched every main spec for wording of the removed module loading. Two requirements stayed false after the archive: the one of the finding, and the one of a suggestion. The owner answered both, and one lead.

| Finding | Route | Outcome |
| --- | --- | --- |
| W: `review-pages`, "A person opens the page of a waiting gate", names "the modules folder" | Owner, then Test first | The owner chose a MODIFIED delta: the module "is no longer at its pinned path". Written in afe6e7a. The existing tests of each scenario guard it, `TestOpenModuleThatIsNotThereIsRefused` among them. |
| Suggestion: `feedback-fields`, "A run is checked by the fields that it started with", names "the module as it is now" | Owner, then Test first | The owner chose a MODIFIED delta that names the workflow manifest. Written in afe6e7a. `TestFeedbackIsCheckedByTheTopologyTheRunStartedWith` changes the manifest after the start and guards it. |
| Lead: four comments describe legacy loading | Owner | The owner chose to fix them. Fixed in 595085e (kernel) and 0f9f244 (cve docstring). |

Commits of the round: afe6e7a, 595085e and 0f9f244. The round added no test. The full test command passed, and the check command passed at each commit.

Questions put to the owner: the two deltas, and the four comments.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at afe6e7a, 595085e and 0f9f244

## Fix round

The seventh verify (Base: main) found one item, a docs finding, and no critical issue, no spec warning and no commit finding.

| Finding | Route | Outcome |
| --- | --- | --- |
| `docs/program-design.md:160` says a run's digest covers every module a step uses, `modules/tools` included | Fix | Fixed in eb76424: the digest covers the manifest, the pinned module folders and their path dependencies; a module that a step reaches only through a Dagger client, such as `modules/tools`, is not in it. The scored round of milestone 1 stays a fact of the old layout. |
| Lead, the root of the finding: the deep-research digest no longer covers `modules/tools` | Owner | The owner accepted it for now: the docs say what the digest covers, and a later change adds Dagger clients to the digest. |

Commit of the round: eb76424. The full test command and the check command passed.

Questions put to the owner: the digest gap.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh, passed at eb76424
