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
