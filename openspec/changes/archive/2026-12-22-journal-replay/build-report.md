# Build report: journal-replay

Base: main

The build committed directly on `main`, as the repo's rule says, after slot-to-memory was archived (`fc762c8`, the head of `origin/main`). Nothing is pushed.

## Slices and commits

- S1 One call recorded and shown
  - 977e457 test(kernel): cover one model call recorded and shown in loom view
  - 51b6172 feat(view): record model calls and show a run in loom view
- S2 The guard of the viewer
  - e1a2969 test(view): cover the Host, Origin and token guard and loom view --addr
  - 53b8df8 feat(view): guard the viewer by Host, Origin and a token
- S3 Streamed, refused, failed and cut calls
  - c22a161 test(kernel): cover streamed replies and calls that fail
  - b6387ab feat(kernel): record streamed replies and every way a model call ends
- S4 Write failures of a call entry
  - e6949f4 test(kernel): cover a call whose start or end entry cannot be written
  - 0ebb5e9 feat(kernel): fail a launch whose model call end entry was not written
- S5 The whole run
  - 02db1ce test(view): cover the whole run, cut and open calls, gates and raw bodies
  - f26efbb feat(view): show the whole run with gates, cut calls and raw bodies
- S6 Live runs and the run list
  - 042ac58 test(view): cover the run list and the live stream of a run
  - 33a8ee1 feat(view): follow a live run and list runs with their times
- S12 A call of an ended launch is cut off (fix slice, from the owner's answer, built after S6)
  - 44204ac test(view): cover a call of an ended launch shown as cut
  - 5def9ac fix(view): show a call as cut once its launch has ended
- S7 Replay and panels
  - fb797fd test(view): cover the replay of a run after each entry
  - 1dbccbc feat(view): replay a run entry by entry and arrange the panels
- S8 Workflows and their drawing
  - 30e019e test(view): cover the workflow list and the drawing of each workflow
  - 7e82b41 feat(view): list the workflows and draw each one
- S9 Start from the viewer
  - 733f8f3 test(view): cover a run queued from the viewer and a refused start
  - 7b00a53 feat(view): queue a run from the viewer as loom start does
- S10 Snapshots hold the call entries (tests only)
  - fac7abd test(kernel): cover the call entries of a snapshot without their bodies
  - 87fed94 chore(openspec): close the snapshot slice of journal-replay
- S11 Docs and records (text only)
  - 8cff4b4 docs: describe loom view and the recorded model calls

Docs commit: feffacc docs: describe the viewer API, the call entries and the view package

The two docs commits carry no scope, which `docs/commits.md` asks for (`docs(view)`). The session tried to reword them before any push; a hook refuses a rebase on `main`, so they stand as they are.

## Assumptions

- S1 test writer: view document keys run {id, status}, steps {id, kind, launches}, launch {calls}, call {id, status, model, thinking [{text, redacted}], text}, events [{seq}]; digest is lowercase SHA-256 hex; size is raw bytes; a nil CallJournal records nothing; loom view tests use 127.0.0.1:7420 (busy port fails them; S2 adds --addr); the Done when test sends one JSON call with curl from fake-dagger.sh through loom serve's proxy.

- S2 test writer: view.Server gains Addr and Token fields (no constructor); the guard is on for a loopback Addr; the page's own Origin is http://+Addr; token URL is exactly http://<addr>/?token=<token>; S1 server test builds an unstarted httptest server to know its Host; the 'changes nothing' test asserts 403 on a POST before any write route exists (S9).

## Leads of the writers

- Calls that do not end as a 2xx JSON reply get only a start entry until S3 (streams, errors, refused); Dagger streams in real runs.
- A failed write of an end entry only prints to stderr until S4.
- A failed start entry already answers 500 api_error and sends nothing, so S4's test "A call whose start entry fails is not sent" may be green at its red check.
- S1 code writer assumptions: call ids c- plus 6 hex, redrawn up to 8 times on ErrCallTaken; run times from first and last journal entry; loom view takes no argument in S1.
- S2 code writer assumptions: localhost counts as loopback; no Host/Origin check on a non-loopback address (token and SameSite=Strict cookie protect it, as the design says "on a loopback address"); the cookie holds the token; the Host check uses --addr as typed; either the token or the cookie is enough.
- S3 test writer: stream usage is message_start usage with message_delta's keys laid over; cut = no message_stop (broken off or clean end); redacted item is redacted: true with no text and none of its data; refused wins over cut when the proxy breaks off a stream; a 529 to a stream request is error; error text only on error and cut, refused_tool only on refused; awaitEnd polls 2 s. Open: an event: error inside a 200 stream; content of cut or refused entries; http_status of an unreachable call.
- S3 code writer: an error event inside a stream gives error (refused still wins); an unreachable model API gives http_status 0; a cut tool input that is not JSON yet is kept as a JSON string; a refused stream stores the bytes up to the forbidden event; error text at most 200 bytes; a stream that ends cleanly with no message_stop still passes through to the engine and is recorded cut.
- S4 test writer: a refused write is a plain error, not ErrCallTaken; 'names the call' means the call id; one refused end entry is retried and the next launch may end the step as done; two refused end entries end the step invalid, as loop_test.go's retry order.
- S4 code writer: new (*ProxyLaunch).Unrecorded() waits for the launch's calls in flight, then returns the first failed end write; Launch checks it after a refused tool and after a module error; the stderr line for a failed end write is removed (the error reaches loom.retry).
- S5 test writer: open and cut share the call's status key; a waiting gate is a step with kind gate, status waiting and answers (declared, manifest order), taken from the runs table (no gate-wait event); an answered gate carries answer and method; a launch stays failed when its step ends invalid (only the step gets outcome invalid and error); calls carry request and reply {digest, size}. Found an S1 fold defect: stepEnd overwrites a failed last launch with the step outcome. Note for S7: a waiting gate is not visible from a journal prefix.
- S5 code writer: a waiting gate is added only when no step visit is open; a gate visit starts at the entry before it; an answered gate carries its declared answers too; /api/bodies answers text/plain with nosniff and no-store; the gate comment is not in the document; the run list at #, a run at #run=<id>. The page was checked in headless Chromium against a throwaway store: no body loads until asked, markup shows as text, the console is clean.
- S6 test writer: the run list gains started and updated (RFC 3339) from the runs row; newest first by start; SSE doc events after a 300 ms settle; end on delivered or abandoned, none on waiting; the stream closes within 1 s after end; a stream opened on an ended run sends end within 1 s. Open: the stream of an unknown run; what 'last changed' means for a call entry.
- S6 code writer: kernel.Run gains Created and Updated from the runs row; new (*SQLite).JournalAfter(run, seq); the stream sends doc at once on open, then on new entries or a changed row; a store error mid-tail closes without end (EventSource reopens); loom view's BaseContext ends open streams on shutdown; the list shows id, workflow, status, current step, started, last change and duration (no question or tokens columns). Page checked in headless Chromium.
- S7 test writer: the document after an entry shows the run's status and step as the kernel left them in that entry's transaction (a replay of kernel.Next over the entries); after a step.end that ends the run, delivered at the same step; open or cut of a call and a waiting gate follow from that prefix state; ?at=<n> that is no seq of the run gives 404, a value that is not a whole number gives 400, no at gives the whole run; 'the store' is the row, the journal and the run list.
- S7 code writer: the fold derives status and step from the journal for every prefix, the whole run included (every row change shares a transaction with an entry); a legacy list topology keeps the row's status; call entries leave the status alone; play every 700 ms from entry 1, the last entry returns to the whole run; lanes by time (with a journal lane) or by tokens; panel limits tree 180-560, detail 300-820, lanes 60-420, hidden 40 px, in memory only. Browser check of checklist items 5 to 11 passed.
- S8 test writer: Layout takes kernel.LoadedWorkflow; drawing nodes {id, kind agent|gate|deliver|abandon, memory [{name, write}], secrets {arg: env}, tools} and edges {from, to, label, back, max_visits}; order and coordinates are free; ends appear only when an edge leads there; every agent step has an edge for each of the five outcomes (unmapped to abandon), a gate one per answer; a back edge goes to a step earlier on the path from the entry and carries the target's max_visits; every declared memory shows on every agent step; tools are builtin_tools; the list is [{name (folder name), error}], a workflow folder holds workflow.json, does not load means kernel.LoadWorkflow fails; unknown name 404, broken 422. Open: no entry mark in the drawing; a missing LOOM_WORKFLOWS folder.
- S8 code writer: Layout places every shape (x/y/w/h, edge points, entry, start, width, height); back edges found by a depth-first walk from the entry; ways to abandon drawn as a red cluster per step to one abandon pill; the card shows no module, gate methods or feedback chip; an unreadable workflows folder gives 500; names '.', '..' or with a slash give 404. Browser check of checklist item 15 passed on all five workflows (screenshots in the scratchpad, jr/s8-recall.png and jr/s8-deep-research.png).
- S9 test writer: the internal/view tests use a Start built over the store; 'as loom start does' is proven in cmd/loom through the real loom view (row and journal equal to loom start's); an empty prompt means no --prompt; a missing question is the empty question; the request is JSON only. Lead: the page may name a workflow by path as workflowDir allows; the guard limits the route to the person who started the viewer.
- S9 code writer: each flag passed as one --name=value argument and -- before the workflow and question; the route takes only application/json, one object, up to 1 MiB; no Start set gives 501; the Start screen offers free memory rows plus the names the drawing declares (no artifact list API); the cost note is general. Browser check of checklist item 16 passed (screenshots in the scratchpad, s9/).
- S10 test writer: the call is written through CallJournal on a real store, frozen with Freeze and exported with WriteSnapshotFolder; 'holds the body' covers raw bytes, a marked part and a file named after the digest; a compressed copy under another name would not be found (lead).

## Bugs fixed, fix slices and leads

- Bug fixed in S5, found by the S5 test writer: the fold of S1 wrote the outcome of a step over a launch that `loom.retry` had already marked failed. Repro: `TestAStepThatEndsInvalidKeepsBothLaunchesFailed`. Seam: Fold. Fixed in f26efbb.
- Fix slice S12: the S5 code writer found that, by the letter of the spec, a call with no end entry in an earlier launch shows open while a later launch of the same run runs. The owner answered "Cut once its launch ended" (2026-12-21). S12 changed the run-viewer requirement sentence, added the scenario "A call of an ended launch is cut off while the run runs again", the S12 design block, task 12.1 and the Fold line of the interface sheet (44204ac), and the fold rule (5def9ac).
- Interface sheet corrected in a tests commit: `view.Layout` takes `kernel.LoadedWorkflow`; the sheet named `kernel.Workflow`, which does not exist (30e019e).
- Lead: the viewer may start a workflow by its folder path, as `loom start` can. Only a request past the guard reaches the route. The owner was told in the Inbox.
- Lead: the snapshot tests of S10 find a body by its bytes, a marked part or a file named after its digest; a compressed copy under another name would not be found.
- Lead: the docs pass notes that the glossary entry Replay says to avoid "Playback (milestone 7)", while milestone 7 in `docs/roadmap.md` and the Playback part of `docs/design.md` still use "replay" for that sense. Left as it is.
- Lead: the `loom view` tests use the fixed port 7420; a busy port fails them.

## Disputed tests

none

## Guard tests

- S1: TestTheEndRecordOfAStepStillHoldsItsConversationsInline guards "The end record of a step is unchanged".
- S2: TestTheViewerServesTheHostItListensOn, TestTheViewerServesItsOwnOrigin and TestTheViewerServesARequestWithNoOrigin guard the served side of the Host and Origin checks; TestViewOnTheDefaultAddressInUseIsAnError and TestAnInterruptEndsTheViewerOnTheDefaultAddressCleanly held since S1.
- S3: TestTheSameBodyIsKeptOnce and TestDifferentBodiesAreKeptApart, held since S1.
- S4: the two start-entry tests, held since S1, and TestALaunchWhoseEndEntryIsWrittenDoesNotFail.
- S5: a retried step, a crashed launch, the end of an abandoned run, no raw request in the document, a crashed launch through the proxy, an unknown run, an unknown body.
- S6: the run list rows, a ready and an abandoned run, an empty list, a new run in the next read.
- S12: TestACallStaysOpenWhileItsLaunchMakesLaterCalls.
- S7: the events up to an entry, `?at` of an unknown run, a replay writes nothing.
- S8: TestTheDrawingOfANameThatIsNoWorkflowIsNotFound.
- S9: TestAStartFromAPageWithTheOriginNullQueuesNothing, TestAStartForAnotherHostNameQueuesNothing, TestAStartWithoutTheTokenQueuesNothing, TestAGetOfTheRunListQueuesNothing, TestViewCreatesNoRunForARefusedSnapshotQuestion.
- S10 (tests only): the three snapshot tests, each with a break.

## Breaks

- S1: 13 breaks, all red.
- S2: 17 breaks, all red (break 7 redone: dropping only the return after `http.Error` gave no wrong behaviour).
- S3: 8 breaks, all red.
- S9: 21 breaks, one for each test of the slice, all red, none green.
- S10: 4 breaks, all red.
- S4 to S8 and S12 deliver no requirement with a critical mark: no break list.

## Page checks in a browser

The page is not proven by a test. The code writers checked it in headless Chromium against a throwaway store: S5 (bodies load only on demand, markup shows as text), S6 (the live run and the run list), S7 (items 5 to 11 of `verify-checklist.md`), S8 (item 15 on all five workflows) and S9 (item 16). Verify runs the whole checklist.

## Base failures and checkout failures

none

## Failed checks

none. Each red check, test lock, test list and check command passed at the first run.

## Stops

none. The build started once, on the owner's "Let's resume" after the plan was parked while slot-to-memory shipped, and ran to the end with no stop.

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Check command

Check command: sh scripts/check.sh, passed at each code commit, the text commit of S11 and the docs commit.

## Numbers

The runner counts scenarios and tests from the diff against `main`. The build commits on `main`, so that diff is empty and the counts read 0; the seconds are right.

| Slice | Seconds of its test list |
| --- | --- |
| S1 | 3.5 |
| S2 | 7.8 |
| S3 | 8.1 |
| S4 | 3.5 |
| S5 | 3.8 |
| S6 | 75.1 |
| S12 | 7.8 |
| S7 | 42.9 |
| S8 | 43.7 |
| S9 | 3.4 |
| S10 | 3.7 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 3.4 |
| Whole suite and docs | 7.1 |
| Whole suite and docs | 4.8 |

## Fix round

Verify run 1, round 1, after pass 1 (Base: fc762c8, the head of `origin/main` before the build; the build commits on main).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F1 | decisions | test-first | fixed: the end entry of a model call holds the model of its request (485cc57, 347186d), and the requirement names it (d6c5ada) |
| F2 | scenario_line | test-first | fixed: TestAStubRunWithOneModelCallIsShownByView has its Scenario: line (485cc57; a note line only, the test a guard) |
| F5 | docs | docs | fixed: principle 4 says the model proxy is part of the kernel and writes the records of each model call (af14026) |
| F7 | smell | owner, then test-first | fixed: the owner chose "Only a name from the list"; the run-viewer spec gained the rule and the scenario "A workflow path is refused" (485cc57), and the viewer's Start resolves a workflow only under LOOM_WORKFLOWS and answers 400 to a path (347186d) |
| F8 | smell | test-first | fixed: a streamed reply is kept up to maxModelBody, as a JSON reply is, and no line or event buffer grows past it (485cc57, 347186d) |
| F10 | code_review | past-commit | answered: the owner kept 8cff4b4 |
| F11 | code_review | past-commit | answered: the owner kept feffacc |
| F12 | code_review | past-commit | answered: the owner kept 74ece36 |
| F21 | code_review | test-first | fixed: the whole run takes its status and step from its row (FoldWhole); only a replay folds them from the entries (485cc57, 347186d) |
| F22 | code_review | docs | fixed: docs/reference.md says replay, not play back (af14026) |
| F23 | code_review | fix | fixed: task 12.1 names the scenario it covers (347186d) |
| F29 | openspec | test-first | fixed: the owner asked to fix lead F6; Launch waits for the calls of a launch in flight on every return path (485cc57, 347186d) |

Commits of the round:
- 485cc57 test(view): cover the findings of verify pass 1 of journal-replay (Tests-For: verify; it also carries the F7 spec rule and scenario, three lines of the interface sheet, and maxModelBody turned into a variable so a test can lower it)
- 347186d fix(view): close the findings of verify pass 1 of journal-replay (it also carries the S9 Delivers line, the Fold block, and decisions.md with the replaced Start decision)
- af14026 docs(view): correct the docs of verify pass 1 of journal-replay
- d6c5ada docs(openspec): name the model in the end entry of a model call

Questions put to the owner: five, in one Inbox message: F7 (Only a name from the list), lead F6 (Fix it in this round, recorded as F29), F10, F11 and F12 (Keep it as it is).

Decision replaced in verify: "How does POST /api/runs start a run?" now reads: startWith with the list lookup (the workflow is only a name under LOOM_WORKFLOWS), replacing start() with loom start's path-first lookup, on the owner's answer to F7.

Assumptions of the writers:
- Test writer: the end entry's model is the model of the request, under the key model; a stream past the cap keeps its first maxModelBody bytes and still gets an end entry; F21 is tested at the server seam, since Fold cannot tell a prefix from the whole journal; a name of the list is a folder right under LOOM_WORKFLOWS, never one in the working folder; an unknown plain name still gets the message of loom start.
- Code writer: a separate FoldWhole for the whole run and the live stream; an event longer than the cap breaks the reply off with status error; content past the cap is dropped from the parsed reply with no new attr; Launch stops waiting for calls when its context is done (the kernel stops or the launch times out); an empty workflow still reaches Start.
- Docs writer: principle 4 keeps its form and names the proxy as part of the kernel; reference.md names the size cap and the wait of a launch.

Leads (in the debt log, D33 to D49): F3, F4, F6 (fixed as F29), F9, F13 to F20, F24 to F28.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed at 347186d, af14026 and d6c5ada

Verify run 1, round 2, after pass 2 (full, fc762c8..08e5ad1).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F30 | decisions | test-first | fixed: Layout places a mark for each declared memory and its line to the start mark, inside the size of the drawing; the page only draws them (c0cedca, 2e5c743) |
| F32 | unasked | owner | answered: the owner chose "Keep them and write them in"; the run-viewer spec gained the scenario "A start that is no single JSON object is refused", the interface sheet names the 1 MiB cap and the 501, and seven guard tests cover them (8990d02) |
| F48 | code_review | test-first | fixed: a stream past maxModelBody reaches the step only up to the cap and breaks off with status error; the stored body and the end entry hold exactly what the step got (c0cedca, 2e5c743, 177c27b) |
| F49 | code_review | test-first | fixed: the end entry of such a stream holds no content past the cap; the parsed reply is capped on input, not trimmed after (c0cedca, 2e5c743) |

Commits of the round:
- c0cedca test(view): cover the findings of verify pass 2 of journal-replay (Tests-For: verify; it also carries the interface sheet lines on the memory marks and the size cap)
- 8990d02 test(view): cover the refusals of a start that is no single JSON object (Tests-For: verify; guard tests, each broken once; it also carries the F32 scenario and its sheet line)
- 2e5c743 fix(view): close the findings of verify pass 2 of journal-replay
- 177c27b docs(view): describe the size cap of a model reply as a break

Questions put to the owner: one, F32 (Keep them and write them in).

Bugs fixed beyond the findings: a JSON reply past the cap was passed on shortened and recorded as ok; it now breaks off with status error, as a stream does (2e5c743).

Assumptions of the writers:
- Test writers: the memory marks are a top-level memory list of {name, write, x, y, w, h, points}; the error text of the cap gives the cap in bytes; 1 MiB is 1<<20 bytes and a body of exactly that size is queued; the 501 test serves "A refused start creates no run".
- Code writer: the bytes up to the cap that reach the engine may end inside an event, which the SDK never acts on; the JSON path falls under the same rule; Layout sizes the start label by the folder name of the workflow.

Leads (in the debt log, D50 to D62): F31, F33, F37 to F47.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed at 2e5c743 and 177c27b

Verify run 1, round 3, after pass 3 (full, fc762c8..b50f2f9).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F63 | code_review | past-commit | answered: the owner kept 177c27b |

Commits of the round: this record only, with decisions.md printed again so that it holds the owner's F32 and F63 answers.

Questions put to the owner: one, F63 (Keep it as it is).

Leads (in the debt log, D63 to D69): F53 to F59.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh

Merge round at Ship, after the result gate (outside the count of three): origin/main moved to 0a96921 (PR 32, artifact-model).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F71 | merge | merge | fixed: README.md and docs/program-design.md resolved to keep both changes; the merged tree first failed to build, because both branches add a test helper keysOf to package kernel, so the helper of this change was renamed namesOf in a tests commit before the merge (a04b301, 9acea74) |

Commits of the round:
- a04b301 test(kernel): rename the name helper of the snapshot tests (Tests-For: verify; a rename only, no assertion changed)
- 9acea74 chore(merge): merge origin/main into main for journal-replay

Assumptions of the merge writer: in a bullet that only one side changed, that side's wording wins; the loom view bullet stays after the journal bullet; the store section keeps the revisions and facts paragraph first, then runs, journal and bodies.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
Check command: sh scripts/check.sh, passed before 9acea74; the whole suite passed on the merged tree

After pass 5 (scoped, c912f05..ec03218), on the merge round: F72 (code_review, past-commit) answered, the owner kept 9acea74 with its scope merge. Commits: this record only, with decisions.md printed again.

### Answers

- Answer: past | 8cff4b40b6f1eccb43580001f812470c31034878 | keep | F10 docs commit with no scope | 2026-12-21T23:27:43Z
- Answer: past | feffacc4a0fc02f25df8cddccd46a579f54a96d5 | keep | F11 docs commit with no scope | 2026-12-21T23:27:43Z
- Answer: past | 74ece3642c26a905c6d53e03c120047b6c37d783 | keep | F12 build report commit titled record the build, not record the build report | 2026-12-21T23:27:43Z
- Answer: past | 177c27bd2958b1579683c61d6794f4f24c8314f4 | keep | F63 docs commit with scope view for a kernel doc | 2026-12-22T08:40:27Z
- Answer: past | 9acea741eb8d8b23a92b27e80a627edd2831db9f | keep | F72 merge commit with scope merge, which docs/commits.md does not list | 2026-12-22T09:58:41Z
