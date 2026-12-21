# Build report: slot-to-memory

Base: main

The build committed directly on `main`, as the repo's rule says, from the plan gate record `ca0b9f7`. Nothing is pushed.

## Slices and commits

- S1 Memory through a run
  - d682857 test(kernel): cover the memory key, flag and bundle field
  - a546616 feat(kernel)!: rename slot to memory in the manifest, flag and bundle
- S6 Old topology keeps its memory (fix slice, built after S1)
  - 883488c test(kernel): cover a stored topology that holds the old key slots
  - c6fcb48 fix(kernel): read the declared memory of a run stored with the key slots
- S2 Writes through memory
  - a61fcc8 test(kernel): cover writes through a memory and the end record field
  - 27dad6d feat(kernel)!: write through the artifact field memory
- S3 The old word refused
  - af1761b test(kernel): cover the refusal of slots, --slot and the field slot
  - fc5254c feat(kernel): refuse slots, --slot and the field slot with the new name
- S4 Snapshots and old records
  - 9b21143 test(kernel): cover old run records with slots and the frozen file key memory
  - 5d85301 feat(kernel): read slots of old run records and write the frozen file with memory
- S5 Docs and glossary (text only)
  - 2e416dc docs: rename slot to memory in the living docs

Docs commit: df116ff docs(reference): name the memory record fields and the read of old runs. It names the end record field `memory`, the run start record key `memory`, and that a run stored before the rename (its stored manifest or its start record with `slots`) still goes on. It also rewords one line of `docs/design.md`, where Hearsay was called "the project's memory of decisions", to "the project's knowledge of its decisions", so it does not read as the term Memory.

## Assumptions

S1 test writer:
- `loom status` prints a bound memory as a line whose first word is `memory`; a run with no memory prints no line with "memory".
- An error "names the memory recall" when its text holds the phrase `memory recall`.
- The manifest-block errors hold the word "memory" (interface sheet: "with memory in their text").
- The error for a run's own artifact holds "memory" and "project artifact".
- The Go name of `Run.Slots` is `Run.Memory` (decisions.md: one word in code).
- No reader takes the old bundle field `slots` after S1; the fallback is only for the run start record and the frozen file (S4).
- The Done when on the run start record is proved by `TestMemoryRunStartRecordHoldsTheBoundMemory`, which reads the journal through `kernel.OpenSQLite`.
- The envelope field `slot` stays until S2; the frozen file key `slots` and `internal/kernel/testdata/sample-snapshot` stay until S4.
- Spec too vague: the exact text of the status line and each error (tested by words); the usage text of `loom start` has no scenario (no test).

S1 code writer:
- `Topology.Memory` is a plain `map[string]MemoryDecl`, checked by `checkMemory`.
- The JSON tag of `Topology.Memory` is `memory`, because every record written from now on says memory.
- Before S4 the frozen run's memory is `FrozenRun.Memory` with the file tag `slots`.
- `CheckSlotWrites` keeps "slot" in its messages until S2; the invariant error of `addRevisions` says memory.
- An undeclared memory's error lists "(declared memory: a, b)".
- README, `docs/` and `GLOSSARY.md` are left for S5.
- No module's function list changed; `dagger generate -y` gave no diff in rate, sort and distill.



S6 test writer:
- A run made before the rename is built by rewriting only its `runs.topology` text to the old form; its start record keeps `memory` (the bound-memory fallback is S4).
- No code reads the topology back from the run start record, so the Delivers phrase on that copy is tested on the runs table only.
- The Done when test builds the envelope with the Go type, so S2's rename breaks its build, never its meaning.
- The write-back is seen in the stored `runs.topology` text.
- The Done when test runs recall without its snapshot block, binds a new name, and answers the gate `revise`.
- "Goes on" means the run waits at review again with 2 revisions of its lessons.

S6 code writer:
- The fallback sits on the store read (`readStoredTopology` in `scanRun`), not in an `UnmarshalJSON` on `Topology`, because `runs.topology` is the only place that decodes a stored topology.
- A stored `"memory": null` counts as the key `memory`.
- A `slots` value that cannot be read, with no `memory`, is a read error.


S2 test writer:
- The artifact-revisions scenarios keep their existing tests as guards; the new "unless the artifact names a memory" side is a new mixed-envelope kernel test.
- Kernel tests write the envelope as raw JSON, so the wire field `memory` is tested whatever the Go tag is.
- A write-check error must hold the memory's name and the word memory, and no "slot".
- The recall step's lessons.json must hold no field `slot`.
- Test names that say slot for S1 or S4 concepts (the bundle fallback test `under_slots`, frozen-file comments) stay.
- Spec too vague: the exact wording of a failed launch's reason (tested by the name and the word memory).

S2 code writer:
- The store-side error in `addRevisions` keeps its wording (it already said memory).
- An old end record that holds `slot` needs no reader: nothing reads `ArtifactRef` back from the journal.
- `dagger generate -y` in distill gave no diff.

S3 test writer:
- A manifest with both `slots` and `memory` is refused (the spec refuses a manifest that holds the key).
- An artifact with the field `slot` at all (empty, beside `memory`) is refused; a `slot` of null is left to the code writer.
- A memory named `slots`, and an artifact whose name or content holds the word slot, are taken.
- `--slot` is refused before and after the question, as `--slot=<v>`, and beside `--memory`; `-slot` is not tested.
- The `--slot` refusal names both words on its first line.
- The kernel launch test reads the first retry record.
- The envelope launch test sits at the kernel harness only.
- Spec too vague: the error wording (tested by words); a top-level `slot` outside an artifact (not tested).

S3 code writer:
- A bare `--slot`, or `--slot` beside another faulty flag, also gets the new-name error (boolean flag type; the slot check runs first). `--prompt --slot` keeps `--slot` as the prompt text.
- An envelope field `Slot` or `SLOT` is refused too (Go's decoder matched the old tag without case); the manifest key `slots` is matched exactly (CUE is case-sensitive).
- The slot check of an envelope runs first, so its reason names slot first.
- A manifest that is no JSON object gets no slots check; CUE reports it.

S4 test writer:
- The old-run frozen-file cases call `store.Freeze` inside the kernel package; the five listed snapshot scenarios stay in `cmd/loom/snapshot_test.go`.
- The journal files of the sample snapshot folder keep `slots`, as records written before the rename; only `snapshot.json` moves to `memory`.
- A record with `"memory": {}` and `slots` does not fall back: the key being present decides (spec: "no key memory").
- The old waiting run's write must go through (a second test), because recall runs bind with write.
- The Python test of a frozen run under `slots` is a guard (the step reads `slots` today).

S4 code writer:
- A record whose `memory` is JSON null holds the key: `slots` is ignored and the run has no memory.
- The kernel's own reader of a frozen file (`writeSnapshotFolder`) needs no fallback: it never reads a run's bound memory.
- `loom status` and `NextReady` get the fallback through `ReadBoundMemory`.
- `dagger generate -y` in distill gave no diff.

S5 writer:
- `docs/mvp.md` is a dated record (milestone 1 plan), so it keeps "Project slots".
- `docs/roadmap.md` cites the spec `workflow-memory`, which exists in `openspec/specs/` only after the archive.
- In prose the plural is "memory" or "each memory", never "memories".
- The page-layout slot in `docs/design.md` became "a region of it".
- The docs name the refusal of the old names and the read of old records in short sentences.
- Lead: `docs/design.md` "Hearsay: the project's memory of decisions" uses memory in its everyday sense; it could be confused with the term.
- Slot left in living docs: GLOSSARY Avoid line; `docs/reference.md:90` and `:161` (the refused old names and the read of old records); `docs/mvp.md:226` (record).

Docs writer:
- The end record field and the start record key are written down in `docs/reference.md`, because the proposal lists both as public contracts.
- The S6 read of an old stored topology is a behaviour a person with a waiting old run needs to know, so the reference names it.
- `docs/principles.md` principle 6 ("left in memory or in a container") means process memory and stays true; principles are owner rules and stay.
- "agent memory" and "memory kept from corrections" in `docs/design.md` describe other agents, not Loom's term, and stay.

## Bugs fixed, fix slices and leads

- Fix slice S6. The S1 code writer left a bug: the JSON tag of `Topology.Memory` became `memory`, so a run stored before the rename read its `runs.topology` as declaring no memory, and a waiting recall run would have its `lessons.json` refused when it went on. Repro: `TestAWaitingRunMadeBeforeTheRenameGoesOn`. Seam: Store and bundle (`scanRun`, now `readStoredTopology` in `internal/kernel/sqlite.go`). Fixed in c6fcb48.
- Lead for verify: `TestMemoryWithARunsOwnArtifactIsRefused` cannot see a kernel that binds a run's own artifact. Its first run waits at a gate, so the bind is refused anyway, for having no revision that counts. Its `Fails when:` break (the error text) is red; the wider break (both the slash check and the name check removed) stays green.
- Lead for verify: under its break, `TestMemoryThatTheRunDidNotBindFailsTheLaunch` fails at its own `loom serve --drain` step and not at its last assertion, because the store's second check in `addRevisions` refuses the artifact at `Finish`.
- Lead for verify: the guard `test_a_run_with_neither_key_had_no_lesson` turns red under its break only as an error (`KeyError`), which its `Fails when:` line names.

## Disputed tests

none

## Guard tests


S1 (each passes before the change by design):
- `TestParseManifestAcceptsNoMemoryBlock`: A workflow with no memory block starts.
- start-prompt tests other than "A prompt and a memory are both taken": the 7 other start-prompt scenarios.
- `TestCVEWorkflowPassesLoomCheck`, `TestCVEWorkflowRunStarts`, `TestCVEWorkflowFieldOfTheSeverityIsListed`: cve "A run of the CVE workflow starts", "The field of the severity is listed".
- cve `test_a_run_with_no_memory_names_no_lessons`, `..._has_the_prompt_of_an_empty_list_of_lessons`: A run with no memory has no lessons.
- tender `TestTenderWorkflowPassesLoomCheck`, `TestTenderWorkflowRunStarts`, `TestTenderWorkflowFieldOfTheBinIsListed`; `test_a_run_with_no_memory_ends_with_the_notice`, `..._names_no_lessons`.
- role-package: `test_a_memory_with_no_revision...`, `test_a_bundle_with_no_bound_memory...`, `test_with_no_bound_memory...`, `test_with_an_empty_list...`, the three `test_*_prompt_is_the_same_as_before`, `TestScopeReturnsThePlanItsModelWrote`.
- lesson-reading: the pinned prompt tests and 3x `test_an_empty_list_of_lessons_leaves_the_prompt_as_with_no_memory`.
- lesson-distilling: `test_a_new_name_gives_no_earlier_lesson`, `..._with_no_content_field_...`.
- deep-research-workflow: `TestDeepResearchWorkflowPassesLoomCheck`, `...RunStartsAtScopeWithNoDaggerCall`, `...OnlyResearchBindsModulesTools`.
- workflow-manifests: `TestStubManifestPassesStepConfigThroughBundleConfig`.

S6:
- `TestANewTopologyDeclaresTheMemoryOfItsKeyMemory`, `TestATopologyWithBothKeysDeclaresTheMemoryOfItsKeyMemory`, `TestATopologyWithNeitherKeyDeclaresNoMemory`: the corrected read keeps a topology with `memory`, both keys, or neither as before.
S2:
- `TestMemoryBoundToANewNameIsEmptyForTheStep` (the bundle is S1's), `TestMemoryNewNameForAMemoryWithoutWriteIsRefused` (an S1 refusal).
- artifact-revisions: `TestArtifactPlanWrittenAgainIsRevision2`, `TestArtifactStepWithSeveralArtifactsAddsOneRevisionForEach`, `TestArtifactEqualContentStillAddsARevision`, `TestArtifactFailedLaunchAddsNoRevision`, `TestArtifactFeedbackByNameReachesTheNewestDelivery`.
- `TestTheEndRecordNamesNoMemoryForAnArtifactOfTheRunsOwn`.
- recall step: `test_review_md_names_no_memory`, `test_the_envelope_holds_lessons_json_and_review_md_and_no_other`, `test_lessons_json_holds_the_kept_lesson_and_the_new_lesson_with_its_id`, `test_the_envelope_holds_the_input_of_the_page_of_the_gate`, `test_the_envelope_holds_one_conversation_with_the_model_and_its_messages`.
S3:
- `TestAManifestWithTheKeyMemoryIsTaken`, `TestCheckTakesAManifestWithTheKeyMemory`, `TestStartTakesTheFlagMemory`, `TestParseEnvelopeTakesAnArtifactWithTheFieldMemory`: the refusals leave the new names and the word slot in names and content alone.
S4:
- `TestTheBundleReadsTheBoundMemoryFromMemoryOrElseSlots` rows only memory / both / empty memory with slots / neither; `TestANewRunIsWrittenWithTheKeyMemory`.
- snapshots: "A run that has not ended is listed", "The revisions of a bound project artifact are listed", "A draft of a run that has not ended is listed", "A project artifact with no revision is listed with none".
- lesson-distilling: "A run that bound no memory did not have the lesson", "A run that bound another project artifact did not have the lesson"; recall step old frozen file: run under `slots`, neither key.

## Base failures and checkout failures

- Checkout failure before the first slice: the test command failed in six Go tests (`TestRootModulesFolderHoldsOnlySharedModules` and the four `...LegacyModuleIsGone` tests) on five folders `modules/{choice,cve,recall,research,tender}` that git ignores and that held only `__pycache__` files. A clean worktree of HEAD passed. Owner answer: Remove the five folders. They were removed and the test command passed. No base failure; no command ran in a changed form.

## Failed checks

none. Every red check, test lock, test list, test command and check command passed on its first round.

## Breaks

17 breaks, each red on its assertion. Green under its break: none that the session counts as a failed check; the code writer noted that `TestMemoryWithARunsOwnArtifactIsRefused` stayed green under B12 (both the slash check and the name check removed), because the first run waits at the gate and `NewestThatCounts` refuses it with a message that also names memory and project artifact. B12m (message only) made it red.

## Breaks (S6)

One break (the `slots` read switched off): `TestAWaitingRunMadeBeforeTheRenameGoesOn` red on its assertion.

## Breaks (S2)

Seven breaks (b1 to b7), each red. `TestMemoryThatTheRunDidNotBindFailsTheLaunch` under b4 fails at its own `loom serve --drain` step, because the store's second check in `addRevisions` refuses the artifact at `Finish`; a test failure, not a build error, but not its last assertion.

## Breaks (S3)

Seven breaks (A to G), guards included; every listed test red on its assertion.

## Breaks (S4)

Ten breaks (A to J), every listed test red. The guard `test_a_run_with_neither_key_had_no_lesson` turns red under break I only as an ERROR (`KeyError: 'slots'`), which its `Fails when:` line ("or the count fails") names; no small break gives a run with neither key a lesson.

## Stops

none

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Check command

Check command: sh scripts/check.sh, passed at each code commit, the text commit of S5 and the docs commit.

## Numbers

The runner counts scenarios and tests from the diff against `main`. The build commits on `main`, so that diff is empty and the counts read 0; the seconds are right.

| Slice | Seconds of its test list |
| --- | --- |
| S1 | 55.9 |
| S2 | 53.9 |
| S3 | 56.4 |
| S4 | 54.4 |
| S6 | 51.5 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 15.6 |
| Set-up | 3.1 |
| Whole suite and docs | 58.4 |
| Whole suite and docs | 3.2 |

## Fix round

Verify run 1, round 1, after pass 1 (Base: 577fad7, the commit before the plan of this change; the build commits on main).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F2 | decisions | fix | fixed: a decision of the phase verify replaces the choice of two readers of slots with three, and decisions.md shows it under Changed in the build (5db9f49) |
| F3 | openspec | docs | fixed: the Purpose of the main spec lesson-reading says memory (4c16472) |
| F15 | code_review | past-commit | answered: the owner kept a546616 |
| F16 | code_review | past-commit | answered: the owner kept 27dad6d |
| F17 | code_review | past-commit | answered: the owner kept 5d85301 |
| F18 | code_review | past-commit | answered: the owner kept 2e416dc |
| F19 | code_review | past-commit | answered: the owner kept c530416 |
| F20 | code_review | fix | fixed: task 2.3 runs dagger generate -y in workflows/recall/modules/distill (5db9f49) |
| F21 | code_review | fix | fixed: task 4.3 the same (5db9f49) |
| F22 | code_review | fix | fixed: no at sign glued to nothing in the delta spec workflow-memory (three places) and design.md (5db9f49) |
| F23, F24 | scenario_line, fails_when_line | test-first | fixed: the cve rate test has its Scenario and Fails when lines (0613a11) |
| F25, F26, F27 | fails_when_line | test-first | fixed: each copy of the lesson tests names its own module in its Fails when line (0613a11) |

Commits of the round:
- 0613a11 test(role): give each lesson test its own Scenario and Fails when lines (Tests-For: verify; note lines only, every changed test a guard)
- 5db9f49 docs(openspec): add the generate tasks, record the third slots reader
- 4c16472 docs(openspec): say memory in the purpose of the lesson-reading spec

Questions put to the owner: five, one per past commit (F15 to F19), in one Inbox message; each answer was Keep it as it is.

Assumptions of the writers:
- Test writer: the F23 test covers the scenario "A run with no memory has no lessons"; the cve-workflow clause that a run whose lessons have no text gets the prompt of a run with no memory has no scenario of its own (a small gap of the spec).
- Code writer: every at sign not glued to a word on its left breaks the Mentions rule; the usage line of design.md was reworded, and the same form stays in the usage text of cmd/loom/main.go, which is code; `dagger generate -y` in distill gave no diff.
- Docs writer: only the Purpose of lesson-reading said slot, apart from workflow-slots, which the archive retires.

Leads (in the debt log, D1 to D12): F1, F4 to F13, and F14 outside the change.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed at 5db9f49 and 4c16472

### Answers

- Answer: past | a54661652890838d24b96dbf91b9d1f683d367a5 | keep | F15 breaking commit with no BREAKING CHANGE footer | 2026-12-21T19:38:06Z
- Answer: past | 27dad6de74d5d27a30199005d3f5457c192d5875 | keep | F16 breaking commit with no BREAKING CHANGE footer | 2026-12-21T19:38:06Z
- Answer: past | 5d85301b5b39b91884b83d1db89afcf96dd9ef69 | keep | F17 frozen file key change not marked breaking | 2026-12-21T19:38:06Z
- Answer: past | 2e416dc02280d8522dcbaaa9f03fca8a9a49c004 | keep | F18 docs commit with no scope | 2026-12-21T19:38:06Z
- Answer: past | c530416fac608db5334542c77ebab431fda7e117 | keep | F19 build report commit typed docs, not chore | 2026-12-21T19:38:06Z

## Fix round

Verify run 1, round 2, after pass 2 (Base: 577fad7).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F31 | code_review | past-commit | answered: the owner kept 0613a11 |
| F32 | code_review | fix | fixed: task 1.4 runs dagger generate -y in rate, sort and distill (aa08777); it was run in S1 with no diff, so it is ticked |
| F33 | code_review | fix | fixed: no at sign glued to nothing in findings.yaml and build-report.md (this commit) |
| F42 | openspec | owner, then test-first | fixed: the owner chose to add the stored topology to the requirement "A run made before the rename keeps its bound memory", with the five scenarios that the tests of S6 (883488c) already check under the same names; no test changed, so the round has no tests commit (aa08777) |
| F43 | openspec | fix | fixed: the Risks of design.md name three readers (aa08777) |

Commits of the round:
- aa08777 docs(openspec): name the stored topology as a reader of slots

Questions put to the owner: two, in one Inbox message: F42 (Add it to the spec) and F31 (Keep it as it is).

Assumptions of the writer:
- modules/role is a Python package and no Dagger module, so task 1.4 names only rate, sort and distill.
- The quotes of the Mentions rule in findings.yaml write "[at sign]" in place of the sign.

Leads (in the debt log): F28 (D13), F29 (D14), F30 (D15).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed at aa08777

### Answers

- Answer: past | 0613a11d32b3e62c8d91a8b7d325b69ac9d73044 | keep | F31 tests commit with the scope role for tests under workflows | 2026-12-21T19:54:26Z

## Fix round

Verify run 1, round 3, after pass 3 (Base: 577fad7).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F54 | code_review | past-commit | answered: the owner kept 5db9f49 |

Commits of the round: none but this record.

Questions put to the owner: one, F54 (Keep it as it is).

Leads (in the debt log): F46 (D16), F47 (D17).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh

### Answers

- Answer: past | 5db9f49f87c9824da87a8f0fbb7c7dcfea95ea55 | keep | F54 commit body with an at sign glued to no word | 2026-12-21T20:03:46Z

## Fix round

Verify run 1, round 4, after pass 4 (Base: 577fad7), started by the owner's answer after the third round.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F61 | code_review | owner, then fix | fixed: the note of pass 3 in findings.yaml says "revision forms written as flags", with no at sign glued to nothing (this commit) |

Questions put to the owner: one, F61 (Fix it).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh
