# Build report: add-workflow-manifests

Base: main

Project rules: ## Commit rules, ## Release rules, ## Text rules
Check command: sh scripts/check.sh, passed

Worktree: `/tmp/loom-engine-add-workflow-manifests` on branch `add-workflow-manifests` (cut from `main` at `2e9decb` with the plan commit cherry-picked as `fbb88b9`).

## Slices and commits

- **Plan (cherry-picked from `docs/add-workflow-manifests-plan`):**
  - `fbb88b9` `docs(openspec): add the plan of add-workflow-manifests with ADRs`
- **S1: CUE manifest schema, graph validation, and map-based transitions**
  - `6712bb8` `test(kernel): cover manifest schema, graph checks and transitions`
  - `6aa0ef0` `feat(kernel): add CUE manifest schema, graph checks and transitions`
- **S2: Module reference resolution, pinning, and `bundle.config`**
  - `47aa6de` `test(kernel): cover workflow module pinning and bundle config`
  - `0d5d874` `test(kernel): fix relative role path in workflow digest fixture`
  - `618608f` `feat(kernel): resolve workflow modules, pin digests and pass config`
- **S3: Per-step Dagger launch (`run` and `--allow-llm`), `loom check`, and manifest CLI loading**
  - `7e5b729` `test(cli): cover manifest launch, loom check and CLI loading`
  - `20a4d64` `feat(cli): launch manifest steps, add loom check and CLI loading`
- **S4: Migrated `workflows/stub/`, `scripts/check.sh`, and Milestone 3 docs**
  - `bfb8454` `test(cli): cover stub workflow manifest across three step modules`
  - `1a9772b` `feat(workflows): add stub workflow manifest, check wiring and docs`

## Assumptions

### S1
- **Cycle cap on the valid-manifest test** (Does the valid-manifest scenario need `max_visits` and `write.module` to pass graph and schema rules?): Set `"max_visits": 3` on `scope` and `"module": "./modules/write"` on `write`.
- **Terminal state in `Next()`** (Which step id stays in `state` on `delivered` or `abandoned`?): Kept the terminating step id, matching existing legacy `Next()` behaviour.
- **Manifest construction in `Next()` tests** (Build `Topology` via `ParseManifest` or struct literals?): Built through `ParseManifest` to keep tests decoupled from internal struct fields.
- **Negative-test error matching** (How strictly to assert error wording?): Matched case-insensitive substrings naming the specific fault required by each scenario.
- **CUE package version** (Which version of `cuelang.org/go` to pin?): Pinned `v0.17.1`, matching the installed `cue` CLI and local module cache.
- **Strict JSON before CUE** (Reject CUE-only syntax in `workflow.json`?): Extracted JSON with `cuelang.org/go/encoding/json.Extract` before CUE unification.
- **Optional `on` and positive `max_visits` in CUE** (Is `on` optional and `max_visits > 0` enforced in CUE?): Made `on` optional (omitted behaves as empty map) and `max_visits: int & >0`.
- **Gate `on.limit` gated on `max_visits`** (Allow `limit` in a gate's `on` map only when `max_visits` is set?): Enforced in `workflow.cue` via `if max_visits != _|_ { limit?: #Target }`.
- **Per-call `cue.Context`** (Share a mutex-guarded context or allocate per call?): Allocated a fresh `cuecontext.New()` per `ParseManifest` call.
- **Exact cycle detection with `max_visits`** (How to detect uncapped cycles across overlapping loops?): Ran 3-color DFS on the induced subgraph of steps with `max_visits == 0`.

### S2
- **`LoadWorkflow` return shape** (What struct does `LoadWorkflow(dir)` return?): Returned `LoadedWorkflow{Dir, Topology, Digest, Modules map[string]PinnedModule}` with `PinnedModule{Ref, Digest}`.
- **Passing pinned modules into `SQLite.CreateRun`** (How to pass per-step module metadata without breaking `CreateRun(Run)`?): Added `Modules map[string]PinnedModule` on `Run`, serialized to `loom.run.start` `body["modules"]` when non-empty.
- **Map keys for `annotate` modules in `Modules`** (How to key non-step annotate modules without colliding with agent step ids?): Used `<stepID>` for agent steps, `gate:<stepID>:<index>` for gate annotate methods, and `feedback:<artifact>:<index>` for artifact annotate methods.
- **Remote module classification in `IsRemoteModuleRef`** (How to distinguish bare relative paths from host-prefixed remote refs?): Treated `/`, `./`, `../`, `.`, `..`, and absolute paths as local; `://` and host-like first segments containing `.` or `:` as remote; bare relative paths like `modules/scope` as local.
- **Allowed Git URL schemes and OCI digest refusal** (Which remote schemes and ref suffixes are accepted?): Accepted schemeless `host/org/repo` plus `https://`, `http://`, `ssh://`, and `git://` with non-empty `@ref`; refused `oci://`, leading `/` in repo paths, and `:` in `@ref` (blocking OCI digest refs).
- **Parsing `[tool.uv.sources]` without a new dependency** (How to read local path deps in `pyproject.toml` under principle 10?): Implemented a stdlib line parser handling inline tables, subtables, and dotted `pkg.path` entries relative to `pyproject.toml`.
- **Path-independent combined digest** (Should `workflowDigest` depend on the checkout root?): Hashed `workflow.json`, sorted module keys with local `DirDigest` or remote ref string, and sorted `filepath.Rel(wfDir, depDir)` labels with `DirDigest` for local `pyproject.toml` path dependencies.

### S3
- **Flag order for `--allow-llm`** (Exact argv order for remote `agent` launches?): Placed `--allow-llm <ref>` before `-m <ref> run --bundle <file>`, matching the spec scenario verbatim.
- **Observing remote `annotate` launches in unit tests** (How to verify `loom open` and `loom review` with remote Git refs without network?): Added `LOOM_TEST_REMOTE_PAGE_REF`, `LOOM_TEST_REMOTE_PAGE_DIR`, and `pageCall.DaggerArgs` in `cmd/loom/fakepage_test.go`.
- **`loom check` stdout wording** (What confirmation line to print on valid workflows?): Printed `<name>: valid\n`; tests assert exit 0, non-empty stdout, and no `loom.db`.
- **Legacy fixture detection in `loom start`** (How to distinguish a broken manifest from a legacy fake-module folder whose fixture file is named `workflow.json`?): For direct paths, fell back to legacy loading only when `workflow.json` is a JSON object with no `"schema"` key and `"steps"` starting with `[`; all other direct paths and all `LOOM_WORKFLOWS` matches go strictly through `LoadWorkflow`, and `loom check` never falls back.
- **Missing resolved local page path** (Should `open` and `review` fall back to `LOOM_MODULES` if an absolute manifest path does not exist?): No; `pageModuleRef` checks `os.Stat` directly and fails with `no module "<path>"`.
- **Preserving `Dagger.call` and `Dagger.command` signatures** (Keep existing internal helpers intact for integration tests?): Kept existing signatures delegating to `callModule` and `commandModule` with `allowLLM = false`.

### S4
- **Config echo key in `workflows/stub/modules/scope`** (Which output key surfaces `bundle.config`?): Echoed `bundle.config` under `output["config"]` when present.
- **Dagger module names in `dagger.toml`** (How to avoid colliding with `modules/research`?): Named the three step modules `stub-scope`, `stub-research`, and `stub-write` (`StubScope`, `StubResearch`, `StubWrite`).
- **Manifest `name` and omitted `annotate` `function`** (What workflow name and annotate shape should `workflows/stub/workflow.json` declare?): Kept `"name": "deep-research"` matching `modules/stub`, and omitted `"function"` on both `annotate` methods to exercise the `loom.workflow/v1` default.
- **`scripts/check.sh` workflow loop** (Should a folder under `workflows/` without `workflow.json` fail the check?): Iterated every directory under `workflows/*` and ran `go run ./cmd/loom check "$dir"`, failing if any directory is invalid or if no workflow folder exists.

## Bugs fixed, fix slices, and leads

- **Bugs fixed (in uncommitted S2 code during round 2):**
  - Reset `[tool.uv.sources]` section state on `[[...]]` array-of-tables headers in `pyprojectLocalPathDeps` (`internal/kernel/load_workflow.go`).
  - Rejected OCI digest suffixes (`:` in `@ref`) and leading `/` in `repoPath` in `checkRemoteModuleRef` (`internal/kernel/load_workflow.go`).
  - Guarded `SQLite.Bundle` (`internal/kernel/sqlite.go`) against emitting whitespace-only or JSON `null` `step.Config`.
- **Fix slices:** none.
- **Leads:**
  - `openspec/changes/add-workflow-manifests/design.md` line 65 mentions `../../../modules/role` for Change 2 (`workflows/stub/modules/*`), which is four directory levels below repo root and needs `../../../../modules/role` in Change 2.
  - `TestOpenSecondResultIsRefused` in `cmd/loom/open_test.go` has a pre-existing timing race on `main` (see Base failures).

## Disputed tests

- **`TestLoadWorkflowEditingReferencedRoleModuleChangesDigest`** (`internal/kernel/load_workflow_test.go`, S2): Ruled **by the spec** (`the spec backs the code writer`). The fixture placed `scopeDir` four levels below root (`<root>/workflows/sample/modules/scope`) and wrote `loom-role = { path = "../../../modules/role" }` in `pyproject.toml`, which resolved to `<root>/workflows/modules/role` instead of `<root>/modules/role`. Corrected to `"../../../../modules/role"` in tests commit `0d5d874`.

## Guard tests

- **S1:** `TestNextLegacyTopologyAdvancesAsBefore` guards `A legacy array topology still advances as before`.
- **S2:** `TestBundleOmitsConfigWhenStepHasNone` guards `A step with no config omits config from its bundle`.
- **S2:** `TestCreateRunOmitsModulesWhenEmpty` guards legacy runs omitting `"modules"` from `loom.run.start`.
- **S3:** `TestDaggerLaunchLegacyStepInvokesStepFunctionOnRunModule` guards legacy `Dagger.Launch` invoking `step.Function` on `run.Module`.
- **S3:** `TestStartFallsBackToLegacyModuleWhenNoWorkflowFolderExists` guards legacy `workflow()` fallback in `loom start`.

## Base failures and checkout failures

- **Base failure:** `TestOpenSecondResultIsRefused` (`cmd/loom/open_test.go:405: the fake page sent 1 results, want 2: [{Status:200 Error:}]`). Reproduced on a clean detached worktree of `main` (`2e9decb`). Owner answered **Keep it out**. No changed command form was used; `sh scripts/test.sh` ran as written.
- **Checkout failures:** none.

## Failed checks

- **Before S1, baseline test command:** `sh scripts/test.sh` failed on `TestOpenSecondResultIsRefused` (base failure reproduced on `main`; owner answered Keep it out; verified all remaining tiers passed).
- **S1, code commit check command (round 1):** `sh scripts/check.sh` failed at `OpenSpec config` (`Cannot find module 'yaml'`) because only `.bin` had been linked into the worktree's `tools/openspec/node_modules/`. Linked all packages from the main clone's `tools/openspec/node_modules/` and retried `sh scripts/check.sh`, which passed.
- **S2, code writer (round 1):** Disputed `TestLoadWorkflowEditingReferencedRoleModuleChangesDigest`. Stashed S2 code (`set aside: S2`), ran a fresh dispute test writer that corrected the fixture (`0d5d874`), restored the stash, and ran a fresh S2 code writer (round 2), which passed.
- **S3, code commit test command (rounds 1 and 2):** `sh scripts/test.sh` hit the answered base failure `TestOpenSecondResultIsRefused` while every other Go unit test, all 9 Python unit test suites, and every other Go integration test passed.

## Stops

- **Before S1 (prompt conflict):** The prompt invoked `/idea-to-code:build` and asked to create a PR when done, conflicting with `AGENTS.md` and `idea-to-code:build` (no push or PR before fresh-session verify and result gate). Owner answered **A (Stop after the build with no push or PR; no verify)**.
- **Before S1 (base failure):** Baseline `sh scripts/test.sh` failed on pre-existing flaky test `TestOpenSecondResultIsRefused` on `main`. Owner answered **A (Keep it out)**.

### Answers

- Answer: base | 2e9decbb4cc55b2a0243aff7b2c7402e336e4ce8 | keep | TestOpenSecondResultIsRefused, the fake page sent 1 results, want 2 | 2026-12-02T21:51Z

## Fix round

Base: main

Project rules: ## Commit rules, ## Release rules, ## Text rules
Check command: sh scripts/check.sh, passed

### Commits

- `6cd7d9f` `test(kernel): cover manifest builtin_tools checks and defaults` (`Tests-For: verify`; `Check command: not run, tests commit`)
- `befe8e9` `fix(kernel): settle and validate manifest builtin_tools`

### Findings, routes, and outcomes

1. **Missing runner default `BuiltinTools` on manifest start** (ADR 0007 Decided 3, `cmd/loom/main.go:236-245`): routed **Test first** -> fixed. Added `TestStartManifestSettlesBuiltinTools` in `cmd/loom/check_test.go` (`6cd7d9f`), extracted `(d Dagger) SettleBuiltinTools(t *Topology) error` in `internal/kernel/dagger.go`, and called it in `cmd/loom/main.go` `start()` (`befe8e9`).
2. **Unvalidated `builtin_tools` entries in manifests** (ADR 0007 Decided 4, `internal/kernel/schema/workflow.cue:39`, `internal/kernel/manifest.go:110-134`): routed **Test first** -> fixed. Added `TestParseManifestValidatesBuiltinTools` in `internal/kernel/manifest_test.go` (`6cd7d9f`), constrained `builtin_tools` to `[...(string & =~"^\\p{Lu}")]` in `workflow.cue`, and called `s.checkBuiltinTools()` in `checkManifestTopology` (`befe8e9`).
3. **En dashes in `design.md`** (`AGENTS.md` `## Standards and records`, `openspec/changes/add-workflow-manifests/design.md:36`): routed **Fix** -> fixed. Replaced the three en dashes with `to` (`befe8e9`).
4. **Unasked behaviour change on `loom help` / `-h` / `--help`** (`openspec/verify.md` Check 2, `cmd/loom/main.go:104-110`): routed **Fix** -> fixed. Restored `case "help", "-h", "--help"` to the second `switch cmd` before `default:` (`befe8e9`).

### Offending commits, past commits, and owner questions

- Offending commits (test lock): none.
- Past commits: none.
- Questions put to the owner: none.

### Checks and transient failures

- Manual red check on `TestParseManifestValidatesBuiltinTools` and `TestStartManifestSettlesBuiltinTools`: failed on missing ADR 0007 assertions before `6cd7d9f`.
- Manual test-lock check against `6cd7d9f`: passed with zero diffs.
- `sh scripts/test.sh` (first run outside sandbox): Go unit tests (including `TestATimeoutEndsTheProcessGroup`), all 9 Python suites (588 tests), and `internal/kernel` integration tests passed; `cmd/loom` integration tests hit transient fake-page shutdown races in `TestOpenSecondResultIsRefused` (reproduced 6/10 on `main`, answered base failure) and `TestOpenBodyThatIsNotJSONIsRefused` (passed 50/50 on `main` and 50/50 on the branch).
- `sh scripts/test.sh` (second run outside sandbox): exited 0, all tests passed (`cmd/loom` integration ran in 22.683s).
- `sh scripts/check.sh` before `befe8e9`: exited 0, all 5 parts passed.

### Leads

- Pre-existing timing races in `cmd/loom/fakepage_test.go` / `cmd/loom/open_test.go` (`TestOpenSecondResultIsRefused`, `TestOpenBodyThatIsNotJSONIsRefused`) and transient ephemeral port bind in `TestReviewDeliveredRunStaysDelivered`.
- Possible duplicated `envelope()` helper across `workflows/stub/modules/{scope,research,write}/src/stub_*/__init__.py`.
- Possible duplicated checks between `checkManifestTopology` (`internal/kernel/manifest.go`) and `ParseTopology` (`internal/kernel/topology.go`).
- Possible duplicated quote/escape scan in `stripTOMLComment` and `splitTOMLInline` (`internal/kernel/load_workflow.go`).
- Unused `#Terminal` definition in `internal/kernel/schema/workflow.cue:17`.
- Stale `../../../modules/role` note in `design.md:65` (needs `../../../../modules/role` in Change 2).
- Stale "not planned yet" status text, `Good:`/`Bad:`/`Confirmation:` consequence prefixes, and long sentences in ADR 0018, ADR 0019, and `README.md:27`.
- Three em dashes in Go test comments (`cmd/loom/check_test.go:766`, `internal/kernel/bundle_config_test.go:155`, `internal/kernel/dagger_manifest_test.go:272`).

### Answers

None.
