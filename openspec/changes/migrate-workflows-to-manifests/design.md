# Design


### After the merge with main

On 2026-12-13, during verify, main removed the choice workflow, the eval scripts under `eval/`, and the specs `choice-workflow`, `choice-scoring`, `cve-cases`, `cve-scoring`, `policy-*` and `recall-test` (commit bd294e5). The owner chose to merge main into this branch and take every removal. So the change no longer moves `choice`, no longer points eval scripts at the folders, and carries no delta for `choice-workflow` or `policy-rounds`. The requirement on the scripts keeps only the end-to-end scripts. The rest of the change stands as built.

## Context

See `proposal.md` for the reasons and the scope. The change `add-workflow-manifests` is built and archived. It added the `loom.workflow/v1` manifest, its CUE schema, `loom check`, the dispatch of each agent step to the function `run` of its own module, and `workflows/stub/`. It kept legacy `workflow()` loading, so that `modules/{research,recall,choice,cve,tender,stub}` still run, and `LOOM_MODULES` still names their root.

This plan was first written on 2026-12-02. The refine of 2026-12-13 adds three things that came after it: the tender workflow and its policy script, the main spec `workflow-manifests` that now states the legacy behaviour, and the move of the test file patterns into `i2c.yaml`.

## Goals / Non-Goals

**Goals:**

- Move `choice`, `cve`, `tender`, `recall` and `deep-research` into `workflows/<name>/` folders, each step a standalone Dagger module that exposes `run`.
- Move the stub test helpers to `test/modules/`.
- Remove legacy loading: list topologies, `workflow()` launches, `LOOM_MODULES`, and the old modules.
- Point the eval scripts, the end-to-end scripts, the test command and the docs at the folders.

**Non-Goals:**

- Changing a prompt, a check, a model or a pass mark of any workflow.
- The step kinds `process` and `workflow`.
- A new Go or Python dependency.

## Decisions

The decisions of this change are in `decisions.md`.

## Findings of side steps

- **A step module four folders deep loads the shared role package.** The check in `evidence/01-nested-role-path/` built a step module at `workflows/w/modules/s` that depends on `loom-role` by the path `../../../../modules/role`. `dagger generate -y` wrote the mount of that path, and a call of the module on the local engine returned `loom_role`. No step module needs a copy of `loom_role`.

## Principles check (`docs/principles.md`)

1. **Code decides when, models decide what:** kept. Each manifest declares its outcomes and gate answers.
2. **Every step ends in a closed outcome:** kept.
3. **Every end is final:** kept. A stored run in the legacy form is not launched, and its state is left as it is.
4. **Record, then act:** kept.
5. **The journal holds what the model saw:** kept.
6. **A step starts from the record:** kept. The split of `deep-research` makes each step a module of its own.
7. **The kernel knows no workflow:** kept. The kernel loses its second way to load one.
8. **Model output is checked before it counts:** kept. Every check moves with its step.
9. **Artifacts never change:** kept.
10. **Boring tools:** kept. No new dependency.

## Risks / Trade-offs

- **Self-clients one generation behind.** The step modules of `choice`, `cve`, `tender` and `recall` call themselves. `dagger generate -y` runs twice after each change of their function list, as `AGENTS.md` says.
- **Breaking removal.** Legacy loading goes only in the last slice, after every workflow runs from its folder. The pull request carries `!` and a `BREAKING CHANGE:` footer.
- **Old stores.** A store under `.loom/` may hold runs of a legacy module. `loom serve` does not launch them, and the change does not check what other commands show for them.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Migrated workflow folders | A Python `unittest` suite in each step module, and a Go integration test that runs the folder with `loom` on the local Dagger engine | The manifest loads, each step module builds and runs, the envelope and the artifacts | The answers of a real model | Dagger: the real local engine. The model API: the stand-in server of the integration tests |
| Eval scripts | The unit tests in `eval/test_*.py` on the `loom start` command, the environment and the clean-tree list that each script builds | The workflow folder and the arguments that each script passes | A real run, which costs money and needs the owner's word | None: no run starts |
| Legacy removal | Go unit tests in `cmd/loom` and `internal/kernel` | Each refusal and its message, and that a stored legacy run is not launched | Nothing that a real engine adds, since a refusal calls no Dagger | None |
| Stub test helpers | The Go integration tests of review pages and snapshots, pointed at `test/modules/` | Each helper module builds and serves or answers as before | Nothing new, since the helpers keep their code | Dagger: the real local engine |
| Specs in manifest wording | The existing Go tests of feedback fields, slots, gate methods and snapshots, run on manifest workflows | Each block still works when a manifest declares it | Nothing that the code changes, since the kernel reads these blocks from manifests already | Dagger: the real local engine where a test launches a step |

## Interface sheet

Settled at Program design.

### Migrated workflow folders

- Folders: `workflows/choice`, `workflows/cve`, `workflows/tender`, `workflows/recall`, `workflows/deep-research`.
- Manifest names: `choice`, `cve-severity`, `tender-sort`, `recall`, `deep-research`. Stored runs and the question of a recall run use these names.
- Step modules: `workflows/choice/modules/decide`, `workflows/cve/modules/rate`, `workflows/tender/modules/sort`, `workflows/recall/modules/distill`, `workflows/deep-research/modules/{scope,research,write}`.
- Each step module exposes `run(bundle)` and returns the step envelope. `distill` takes `run(bundle, folder)`, where `folder` is the snapshot. `research` takes the secret `search_key`.
- The modules with a model tool (`decide`, `rate`, `sort`, `distill`) hide `run` from the model. The tool names stay: `answer`, and the six reply tools of `distill`.
- Commands: `loom check <folder or short name>`, `loom start <folder or short name> "<question>" [--slot ...] [--prompt ...]`.
- Hidden: the prompts, the checks, the lesson reading and the reply parsing inside each module.

### Eval scripts

- Commands: unchanged. `eval/choice.py`, `eval/cve.py`, `eval/policy.py` and `eval/loom_arm.py` keep their subcommands, options and exit codes.
- The `loom start` argument that each builds: `workflows/choice`, `workflows/cve`, `workflows/tender`, `workflows/recall`, `workflows/deep-research`.
- `eval/loom_arm.py` sets no `LOOM_MODULES`, and its clean-tree list holds `workflows`.
- Hidden: how each script builds the command.

### Legacy removal

- `loom start <arg>`: `<arg>` is a folder that holds `workflow.json`, or a short name of such a folder under `LOOM_WORKFLOWS` (default `workflows`).
- Errors: any other argument exits 1, prints an error that names `workflow.json`, and creates no run.
- `loom` reads no `LOOM_MODULES`.
- `loom serve`: a stored run whose topology is a list of steps is not launched. `loom serve` prints an error that names the run and goes on with the next run. The run keeps its state.
- The kernel's topology parse refuses a list of steps with an error that names the legacy form.

### Stub test helpers

- `test/modules/stub-page`: exposes `annotate`, the canned page of the kind `annotate`.
- `test/modules/read-snapshot`: exposes `run(bundle, records)`; it reads `snapshot.json` and returns the workflow name and the ids of the feedback records, with no model call.
- `test/modules/probe`: exposes `run(bundle)`; the one helper that calls the model, through the stand-in server in tests.
- Hidden: the canned content of each helper.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

none

### Changed

- How a workflow is started: search `loom start modules/`, `modules/choice`, `modules/cve`, `modules/tender`, `modules/recall`, `modules/research` and `modules/stub` in `README.md`, `AGENTS.md`, `docs/` (outside the records of past milestones) and the usage text of `cmd/loom/main.go`.
- Which modules regenerate twice: search `Run it twice` in `AGENTS.md` and `README.md`.
- Where the Python suites live: search `modules/research/tests` and `One test on its own` in `AGENTS.md`.
- The scopes of commits: the rows `research`, `choice`, `stub`, `recall`, `cve` and `tender` of `docs/commits.md`.
- The state of milestone 3: search `not planned yet` in `docs/milestones/3-workflow-manifests/README.md` and ADR 0019.
- The stub for prototype checks: search `legacy \`modules/stub\`` in `AGENTS.md`.

### Retired

- `LOOM_MODULES`, in `README.md`, `AGENTS.md`, the usage text of `cmd/loom/main.go`, and the list of contracts at `repo.rules.release.added` in `i2c.yaml`.
- `legacy topology format`, in the list of contracts at `repo.rules.release.added` in `i2c.yaml`.

### Removed

none

## Slices

### S1: Move the choice workflow to a folder
Delivers: All scenarios of "The choice workflow declares one step, its answer and its slot" and of "The model answers through a tool with a schema" (`choice-workflow`).
Seam: Migrated workflow folders; Eval scripts
Depends on: none
Done when: `loom check choice` passes, the Python suite of `workflows/choice/modules/decide`, `eval/test_choice.py` and the Go integration test of the choice workflow pass on `workflows/choice/`, and `modules/choice` is gone.
Evidence: `evidence/01-nested-role-path/README.md`, outside tool: a step module four folders deep loads `loom_role`.

### S2: Move the cve and tender workflows to folders
Delivers: All scenarios of the modified requirements of `cve-workflow` and of `tender-workflow`.
Seam: Migrated workflow folders; Eval scripts
Depends on: S1
Done when: `loom check cve` and `loom check tender` pass, the Python suites of `rate` and `sort`, `eval/test_cve.py` and the Go integration tests of both workflows pass on their folders, and `modules/cve` and `modules/tender` are gone.
Evidence: `evidence/01-nested-role-path/README.md`, outside tool: a step module four folders deep loads `loom_role`.

### S3: Move the recall workflow to a folder and point the policy script at the folders
Delivers: All scenarios of the modified requirements of `recall-workflow` and of `policy-rounds`, and "The eval scripts build loom start commands for workflow folders" (`workflow-manifests`).
Seam: Migrated workflow folders; Eval scripts
Depends on: S2
Done when: `loom check recall` passes, the Python suite of `distill`, `eval/test_policy.py` and the Go recall integration tests pass on `workflows/recall/`, and `modules/recall` is gone.
Evidence: `evidence/01-nested-role-path/README.md`, outside tool: a step module four folders deep loads `loom_role`.

### S4: Split deep-research into three step modules
Delivers: All scenarios of `deep-research-workflow`, and "The loom arm starts the deep-research folder and freezes it" (`workflow-manifests`).
Seam: Migrated workflow folders; Eval scripts
Depends on: S3
Done when: `loom check deep-research` passes, the Python suites of `scope`, `research` and `write`, the test of `eval/loom_arm.py` and the Go deep-research integration tests pass on `workflows/deep-research/`, only `research` binds `modules/tools`, and `modules/research` is gone.
Evidence: `evidence/01-nested-role-path/README.md`, outside tool: a step module four folders deep loads `loom_role`.

### S5: Move the stub helpers, remove legacy loading and correct the specs
Delivers: All scenarios of the modified requirements of `review-pages`, `snapshots`, `feedback-fields`, `workflow-slots` and `gate-methods`; all scenarios of the modified and added requirements of `workflow-manifests` that no earlier slice delivers.
Seam: Legacy removal; Stub test helpers; Specs in manifest wording
Depends on: S4
Done when: `modules/stub`, `LOOM_MODULES` and every legacy path are gone, `sh scripts/check.sh` runs `loom check` on the six workflow folders, and `sh scripts/test.sh`, `sh test/restart.sh` and `sh test/stop.sh` pass.
Evidence: none
