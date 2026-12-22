# Build report: run-actions

Base: main

The build commits directly on `main`, by the repo's rule (owner, 2026-12-13). It started at `d4c9375`, the plan gate record.

Set-up: test command passed, check command passed (both with the pinned openspec first on the PATH).

## Slices and commits

- S1 Abandon a waiting run
  - 8dc183f test(kernel): cover the abandon of a ready or waiting run (Tests-For: S1)
  - 018d2c0 feat(kernel): abandon a ready or waiting run from the CLI and the viewer
- S2 Request a stop of a running run
  - e5f2a33 test(kernel): cover the stop request of a running run (Tests-For: S2)
  - b9ea405 feat(kernel): mark a running run as stopping when it is abandoned
- S3 loom serve honours a stop
  - c1c4fa1 test(kernel): cover loom serve ending a stopping run (Tests-For: S3)
  - 8dec360 feat(kernel): let loom serve cut the launch of a stopping run
- S4 Start again
  - 9c29830 test(view): cover the inputs and the end of a run in its document (Tests-For: S4)
  - 8c52601 feat(view): start a run again from its inputs and show who ended it

- Docs: 34b0af8 docs: describe the stop request and Start again in the readme and glossary

## Assumptions

S1 test writer:
- A test store embeds the real SQLite store and overrides Bundle (the one call between NextReady and Begin) to abandon the run there, to reach the case of a run abandoned between its pick and its launch.
- The viewer's fake abandon function records each call and calls the real store.Abandon unless an error is injected.
- The command tests compare the whole run() error against the interface sheet messages.
- An empty body, a JSON list and a JSON string are refused with 400.
- A second Abandon, Begin, Retry and Finish of an abandoned run wrap ErrRunEnded; an Answer keeps its "not waiting for an answer" message.
- The line that Tick prints for a skipped run is not tested (no scenario).
- Vague: the JSON literal null as a body; the visits and launches kept by Abandon; loom help listing loom abandon. No test for these.

S1 code writer:
- S1 Abandon of a running run returns a plain error, nothing written (S2 replaces it); through the viewer a 500.
- The route answers 409 for ErrRunEnded already in S1.
- Begin wraps both ErrNotReady and ErrRunEnded with two %w.
- The guard of move (Finish) gets the typed wrap; answer keeps its own message.
- loom abandon with an unknown flag or a trailing --reason gives the usage line.
- The skip in Tick does not add the run to the skipped list (an ended run is never ready again).
- The reference does not name the 501 answer (loom view always gives Abandon).
- The page was not clicked in a browser (no Chrome DevTools server); the verify checklist covers it.
- Break check: 19 of 19 listed tests failed under their break.

S2 test writer:
- The replay (?at=) shows stopping after the stop request entry, so transit in fold.go handles loom.stop_request.start (one line more than the design names).
- ErrRunStopping is "is already stopping", wrapped as run <run>: %w.
- Begin on a stopping run is left out (only Retry and Finish are named).
- A running run is put in place with Begin; who asked viewer is proven at cmd/loom.
- Vague: "a message that says why" taken as the store's error text; "a launch that has not ended" taken as the fold's rule.

S2 code writer:
- Begin also wraps ErrRunStopping, beside ErrNotReady (the interface sheet names Begin, Retry and Finish).
- README.md not changed in S2; its line "ends a ready or waiting run" is now incomplete: for the docs pass.
- The S2 docs do not describe the cut of a launch (S3).
- The stream needed no change (it ends only on Final()).
- Break check: 7 of 7 listed tests failed under their break.
- Bug left (expected until S3): Retry or Finish of a stopping run returns ErrRunStopping, which Tick does not skip, so loom serve stops.

S3 test writer:
- The --poll wiring gets a test through run() in cmd/loom (cmd/loom/serve_stop_test.go), a seam outside the S3 Seam line, because no kernel loop test can show it.
- "Within about one poll interval" is taken as 5 x Poll in the kernel test, and 2 s at --poll 200ms in the cmd test.
- The step-end and failed-launch tests use Poll 0 (no watch) to reach the Finish and Retry paths.
- "Not launched again" is shown by a later Serve drain and a count of launches.
- An error of EndStopped on an open run names its status word; on an ended run it wraps ErrRunEnded.
- Vague: EndStopped of an unknown run; "newest" stop request (cannot be made through the API); a stderr line when Tick ends a stopping run. No test for these.

S3 code writer:
- The watch passes over a failed Store.Get and keeps polling; the guarded write after the launch still finds the stopping run.
- EndStopped of a stopping run with no loom.stop_request.start ends it with status only (an error would stop every serve start through Requeue).
- EndStopped leaves state, visits and launches as they are.
- Begin's ErrRunStopping does not lead to EndStopped (a ready run cannot become stopping).
- When the watch cancels just as a valid envelope returns, the stop wins.
- Break check: 2 of 2 listed tests failed under their break. Also -race -count=3 passed on the S3 tests.

S4 test writer:
- run.workflow_dir is present as "" when there is no match.
- With no reason, reason may be left out or "".
- input and workflow_dir hold for ?at= and the stream too; only end waits for its entry.
- A run with bound memory is made by setting Run.Memory before CreateRun.
- A run ended by EndStopped is an abandoned run whose run.end shows who asked.
- A relative LOOM_WORKFLOWS is its own edge.
- Vague: the prompt of a run with none; the revision of a memory with no revision yet; run.end of a stopping run; extra keys in memory items. No test for these.

S4 code writer:
- run.input is a typed object {question, prompt, memory}, prompt always present ("" when none).
- Memories sorted by name.
- With an empty workflow_dir the Start again button is disabled, labelled "Cannot start again from the viewer".
- Start again replaces the question, prompt and memory rows of the Start screen.
- Who ended a run follows the document on screen; Start again follows the run as it is now.
- The folder is matched with filepath.Abs on both sides, no symlink resolution.
- A row input or start entry that does not parse shows what could be read and an empty memory list.

## Departures

S1: none.
S2: none.
S3: none.
S4: none.

## Bugs, fix slices and leads

No bug was fixed and no fix slice was added. The S2 code writer left one expected gap, closed by S3: a retry or step end of a stopping run stopped `loom serve` until S3 handled it.

## Disputed tests

None.

## Guard tests

- S4 TestARunEndedByItsWorkflowShowsNoOneWhoAsked: "A run ended by its workflow shows no one".

- S3 TestTheWatcherLeavesTheLaunchOfARunWithNoStopRequestAlone, TestALaunchCutByItsTimeoutIsStillRetried, TestRequeueStillMakesARunningRunReadyBesideAStoppingRun: existing behaviour beside the stop.

- S2 TestAbandonOfADeliveredRunIsRefusedAndWritesNothing, TestAbandonOfADeliveredRunIsRefused, TestAnAbandonOfADeliveredRunAnswers409AndChangesNothing: "An ended run is refused" / "An ended or stopping run is refused", built in S1.

- S1 TestARunEndedByItsWorkflowNamesNoOne: "A run ended by its workflow names no one".
- S1 TestServeStillStopsAtAnotherErrorOfBegin: the skip covers only ErrRunEnded (part of "A run abandoned before its launch is left alone").
- S1 TestAnAbandonFromAnotherSiteIsRefusedAndChangesNothing: "A request from another site abandons nothing".
- S1 TestAnAbandonWithoutTheTokenIsRefusedAndChangesNothing: "Another address needs the token to abandon".

## Failed checks

S1 red check: passed, 33 red for the right reason, 4 guards.
S2 red check: passed, 20 red (most fail where they make a stopping run, on the missing stop request), 3 guards.
S3 red check: passed, 12 red, 3 guards.
S4 red check: passed, 15 red, 1 guard.

## Base and checkout failures

None.

## Stops

None. The build ran from S1 to S4 in one session.

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Check command

Check command: sh scripts/check.sh, passed before each code commit and the docs commit (run with the pinned openspec first on the PATH).

## Page checks

No test proves the page parts (the Abandon button and its confirm, the stopping display, who ended a run, Start again). No writer clicked them in a browser. Verify runs `verify-checklist.md` for them.

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 0 | 0 | 3.6 |
| S2 | 0 | 0 | 3.6 |
| S3 | 0 | 0 | 3.7 |
| S4 | 0 | 0 | 4 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 125.7 |
| Whole suite and docs | 3.7 |
| Whole suite and docs | 63.3 |

The runner counts scenarios and tests from `main..HEAD`, which is empty when the build commits on `main`, so its scenario and test columns read 0. The slices added 37, 23, 15 and 16 tests.

## Fix round

Round 1, after verify pass 1 (full, 26fbe9c..0129d1c). Eleven findings, all closed in this round.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F1 ADR 0028 claimed a pending stop shows "with no new logic" | adr | docs | fixed in 211b748 |
| F6 loom abandon refuses an unknown flag with its usage line | unasked | owner | answered: kept, scenario "An unknown flag is refused" added |
| F7 the open step of a stopping run is drawn as running | unasked | owner | answered: kept, scenario "The open step of a stopping run is drawn as running" added |
| F8 the abandon dialog closes when the person leaves the run | unasked | owner | answered: kept, scenario "Leaving the run closes the dialog" added, checklist step 13 |
| F10 a write skipped because a person ended the run is logged and dropped | code_review | owner | answered: principle 2 amended |
| F11 a step cut by a stop has no closed outcome | code_review | owner | answered: principle 2 amended |
| F12 abandonable decided in the page | code_review | test-first | fixed: run.abandonable in the run document (f08fac1, e81ca20) |
| F13 the --memory text of Start again built in the page | code_review | test-first | fixed: value on each memory item (f08fac1, e81ca20) |
| F14 the running step decided in the page | code_review | test-first | fixed: running on each step visit (f08fac1, e81ca20) |
| F15 long sentences in docs/reference.md | code_review | docs | fixed in 211b748 |
| F16 commit 34b0af8 has no scope | code_review | past-commit | answered: kept |

Questions put to the owner, all answered with the recommendation: keep the refusal of an unknown flag; keep the step graph drawing a stopping run's open step as running; keep the closing of the dialog; amend principle 2 for a person's abandon; keep commit 34b0af8 as it is.

Commits of the round:
- f08fac1 test(view): cover the page rules of run-actions in the run document (Tests-For: verify; carries the owner's spec edits and the principle 2 amendment)
- e81ca20 fix(view): give the page rules of run-actions in the run document
- 211b748 docs(reference): correct ADR 0028 and shorten the run-actions docs

The red check of f08fac1 passed: 9 red, 1 guard (TestAbandonWithAnUnknownFlagOrAReasonWithNoTextPrintsItsUsageLine guards the kept refusal). The test lock against f08fac1 printed nothing. The whole suite and the check command passed after the fix and after the docs commit.

Leads of pass 1: F2, F3, F4, F5, F9, F17 to F30 (debt D70 to D88), and F31 outside the change (D89).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed

### Answers

- Answer: past | 34b0af8612daf3c18590b94f24133027f754e9d9 | keep | docs commit title with no scope | 2026-12-22T14:22Z

## Fix round

Round 2, after verify pass 2 (full, 26fbe9c..c1d790c). Fourteen findings, all closed in this round.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F53 the page script declared drawEnd twice, so the browser refused it and the viewer showed nothing | openspec (browser checklist) | test-first | fixed: cc452d4, 5f97645 |
| F54 the abandon route took the body null and abandoned the run | openspec | test-first | fixed: cc452d4, 5f97645 |
| F49 the watch passed over a failed read of the store | code_review | test-first | fixed: cc452d4, 5f97645, by a decision of verify |
| F38 loom abandon took -reason with one dash | unasked | test-first | fixed: cc452d4, 5f97645 |
| F42 the model-calls section said only the kernel's stop or a timeout ends the wait for calls | docs | docs | fixed in dda48fd |
| F43 to F48 the change wrote behaviour into docs/program-design.md | code_review | docs | fixed in dda48fd |
| F50 commit f08fac1 is typed test but carries the principle 2 amendment | code_review | past-commit | answered: kept |
| F51 commit f08fac1 has no body line naming the owner's amendment | code_review | past-commit | answered: kept |

Decision of verify (agent): on a failed read of the run's status during a launch, the watch stops, the launch's result is written, and Tick returns the read error, so loom serve stops as on any other store error. Its scenario was added to run-abandon in 9c91950.

Question put to the owner: keep commit f08fac1 as it is; answered keep.

Commits of the round:
- cc452d4 test(view): cover the page script, a null abandon, the watch's failed read and -reason (Tests-For: verify; carries decisions.md with the decision of verify)
- 5f97645 fix(view): load the page again and close three gaps of run-actions
- dda48fd docs(design): keep run-actions behaviour out of program design
- 9c91950 docs(openspec): state the watch's failed read in run-actions

The red check of cc452d4 passed: 4 red, 1 guard (TestTickUnderAWatchWhoseReadsAllSucceedReturnsNoError). The test lock against cc452d4 printed nothing. The whole suite and the check command passed after the fix and after the docs commits.

Bugs left by the code writer: the start route (POST /api/runs) takes a body of null as an empty start request. It predates this change and goes to the owner as one question.

Leads of pass 2: F33 to F37, F39 to F41 and F55 (debt D111 to D119).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed

### Answers

- Answer: past | f08fac1f00590b802627f263916a9d7c636cc924 | keep | test commit that carries the principle 2 amendment, with no body line naming the owner's decision | 2026-12-22T14:40Z

## Fix round

Round 3, after verify pass 3 (full, 26fbe9c..1a35067). Four findings, all closed in this round.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F63 Tick dropped the watch's read error when the write of the launch result failed too | code_review | test-first | fixed: c6ba486, 47b83b2 |
| F58 ADR 0028 did not state the watch's failed read | adr | docs | fixed in a4515f7 |
| F62 a stopping run with no stop request is ended as abandoned naming no one | unasked | owner | answered: kept, scenario "A stopping run with no stop request is still ended" added, with a guard test |
| F64 in a replay the buttons follow the run as it is now | code_review | owner | answered: kept, scenario "In a replay the buttons follow the run as it is now" added, checklist step 14 |

Questions put to the owner, both answered with the recommendation: keep ending a stopping run with no stop request; keep the buttons following the run as it is now in a replay.

Commits of the round:
- c6ba486 test(kernel): cover both errors of a failed read and write, and an end with no stop request (Tests-For: verify; carries the owner's spec edits)
- 47b83b2 fix(kernel): return both errors when a watched launch cannot be recorded
- a4515f7 docs(adr): state the watch's failed read in ADR 0028

The red check of c6ba486 passed: 1 red, 1 guard (TestEndStoppedEndsAStoppingRunWithNoStopRequestWithNoOneWhoAsked, which failed under two breaks of EndStopped). The test lock against c6ba486 printed nothing. The whole suite and the check command passed after the fix and after the docs commit.

The owner chose to leave the null body of the start route for later: debt D136.

Leads of pass 3: F59 to F61, F67 and F68 (debt D131 to D135).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed

## Fix round

Round 4, after verify pass 4 (full, 26fbe9c..d565cc3). Three rounds had run, so both open findings went to the owner, who asked for a fix of F74 and kept F77. Both are closed.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F74 the Confirmation of ADR 0028 named no test for its first point | adr | docs (owner: fix it) | fixed in 64d3e25 |
| F77 commit c6ba486 has no body line naming the owner's two keeps of round 3 | code_review | past-commit | answered: kept |

Questions put to the owner after the third round, both answered with the recommendation: fix F74; keep commit c6ba486 as it is.

Commits of the round:
- 64d3e25 docs(adr): name the store tests of the stop request in ADR 0028

The whole suite and the check command passed after the docs commit.

Leads of pass 4: debt D137 and D138 and D139 and D140 and D141 and D142.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed

### Answers

- Answer: past | c6ba48641f30c70f728bcc56ec1ebb74a5f93d6c | keep | tests commit that carries the owner's two keeps of round 3, with no body line naming them | 2026-12-22T15:16Z
