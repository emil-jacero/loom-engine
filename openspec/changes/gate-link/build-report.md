# Build report: gate-link

Base: main

The build commits on `main`, by the repo's rule. It started at `65c5c60`, the plan record; the plan commit is `49989ae`. It ran in one session, at the autonomy `run`, with no stop.

## Slices and commits

- S1 Answer a choice gate in the viewer
  - 574853e test(kernel): cover a choice gate answered through the viewer (Tests-For: S1)
  - a16606d feat(view): answer a choice gate in the viewer
- S2 Declare a review gate
  - f644e62 test(kernel): cover the review gate form and its page (Tests-For: S2)
  - 0d49a05 feat(kernel)!: declare a gate's kind in place of its methods
- S3 Read a review's artifact in the viewer
  - 3411f72 test(view): cover reading a review's artifact in the viewer (Tests-For: S3)
  - e2c2816 feat(view): show the artifacts of a waiting review in the viewer
- S4 Open the review page from the viewer
  - fa32f5e test(view): cover opening the review page from the viewer (Tests-For: S4), with the stub field view.Server.Page
  - c389eea feat(view): open the review page of a waiting gate from the viewer
- S5 Answer a form gate
  - dfe764a test(kernel): cover the form gate and its fields (Tests-For: S5)
  - 8bdd78b feat(kernel): answer a form gate with its fields

## Assumptions

Each line is the answer a writer gave to an open question.

S5 code writer:
- --field keeps a value as text for an undeclared field or at a gate that is no form, and AnswerGate refuses it.
- An optional field sent as null or of the wrong type is refused like a required one.
- The page leaves empty inputs out, always sends a boolean, and sends an unparsable number as text so the server names it.
- The confirm dialog does not list the fields.
- Break check: TestCheckAndStartRefuseAFieldOfAnUnknownType stayed green with only the Go check broken, because the CUE enum on type still refuses date with a message that names the gate, the field and the type; it failed with both broken. The other five failed on a single Go break.

S5 test writer:
- A refusal of fields on a gate that is no form says "only a form takes fields", in the manifest, the kernel and the command.
- A form with no field names the gate and the word field; a pick with no values names the field and values; an unknown type names the field and the type.
- values on a field that is no one_of is refused (from the interface sheet, not a scenario).
- The kernel takes JSON value types strictly: "5" is no number, null for a required field is refused, a number is no pick value.
- --field splits on the first =; an empty value does not read as a number.
- The bundle's last answer is {step, answer, comment, fields}; the journal attrs gain fields only with fields.
- Red check: 25 of the 27 red tests fail at setup on the refusal of gate_kind form, the first missing behaviour of the slice; the session took that as the right reason. Their own assertions are proven only after 5.2; the critical ones go to the break check.

S4 code writer:
- viewPages makes its own context, ended by Close, because viewPage(store, runner) of the sheet takes no ctx.
- serveView takes kernel.Dagger in place of kernel.Runner, because OpenPage is only on Dagger.
- A page stops when the gate id, the artifact digest or the waiting status changes; a watcher polls once a second, so a leave and return between two polls is not seen.
- A refused or failed background save is logged to stderr and the page stops.
- A run that stops waiting between the server's check and Open gives 500.
- The host handed to Page is r.Host without its port.
- 4.4 docs: reference.md "The viewer" and its API table, "Gates, methods and pages"; README "What Loom does today". The session's first brief wrongly left 4.4 out; the same writer did it on a second message.

S4 test writer:
- The server decides 404 and 409 from the store before it calls Page.
- viewPage is reached through a real loom view over HTTP, not called directly.
- An address on the request's host is localhost:<page port> when loom view runs on localhost.
- A page start that fails is made with a page.json that is no JSON.
- Results are saved in the background; the tests poll (30 s to move on, 10 s for the page to stop).
- Too vague to test: whether Page or the server decides 404 and 409; whether host carries the request's port; no time limit on "the page is stopped".

S3 code writer:
- The artifact text shows only at the gate the run waits at (inside the gate controls), not in a replay.
- A journal digest whose file is missing gives 404; a digest that differs from its base name gives 404.
- shows and page are omitempty, like gate_kind.
- The route also sets X-Content-Type-Options: nosniff.

S3 test writer:
- The viewer reads artifact bytes from Server.Store.Artifacts, with no new Server field and no function from cmd/loom.
- Only artifact refs in the loom.step.end bodies of the run count as delivered, newest last; a loom edit revision does not.
- shows is a list of names, empty or missing for a non-review; page is a bool, missing counts as false.
- X-Content-Type-Options nosniff on the route is not tested; the spec names only the content type.
- The Done when test loads workflows/stub/workflow.json and stands in for the scope step through the store; the cmd/loom test uses the fake review world of open_test.go.
- Too vague to test: the path encoding of a name with a space or a slash; shows and page on an answered gate or in a replay; the text of a 404 body.

S2 code writer:
- gate_kind form is refused as unknown until S5 adds fields.
- The CUE schema checks structure, and the Go checks give each named refusal, also when the schema refuses.
- A page module is pinned under the key gate:<id>:page.
- The command line also takes a feedback record at a stored gate whose list has no command.
- With several old annotate methods, the first gives the page and the shows.
- Break check: the grant row stayed green when the Go refusal was off, because the CUE schema still refuses grant; it failed when the message dropped the kind.

S2 test writer:
- Refusals are asserted by their key words and the gate id, through loom check and loom start both.
- The loom open refusal at a gate with no page is the exact sheet string.
- A review with no page has the methods command, viewer.
- An explicit gate_kind choice is accepted; the Done when stub is the fake workflow folder named stub.
- Not tested: "shows": [] (the schema already names shows), AnswerGate with annotate at a review with no page, a page with no feedback result.
- Deleted retired tests: kernel methods_test.go gate tests, TestParseManifestDefaultsGateAnnotateFunction, three cmd/loom/methods_test.go tests, three manifest_blocks_test.go tests.

S1 test writer:
- The loom status part of "A gate with no kind is a choice" is tested at the loom commands seam; the tests ask only for a line with the word choice.
- A run stored before the change is built by rewriting its stored topology to hold methods [command].
- Kernel refusals are checked by errors.Is and the words the scenario names; viewer 409 and 400 pass the error message through.
- A body that names its own method may get 200 or 400, but Answer never gets a method other than viewer; {"answer": 1} is 400.
- Too vague to test: the exact loom status line; gate_kind on an answered gate or in a replay; the text of the 409 message.
- (Step).Kind() of the sheet cannot compile beside the field Kind; the code writer names it.

S1 code writer:
- loom answer still refuses a stored gate whose list holds no command line: two committed tests in cmd/loom/methods_test.go ask for it, and S2 retires them with the rule.
- loom status prints two lines, `gate <kind>` and `methods <list>`; S2 settles the final form.
- (Step).GateMethods() holds the serving methods in one place.
- In S1 AnswerGate refuses any fields with ErrAnswerRefused; S5 adds the checks.
- The comment is typed in the gate's box or in the confirm dialog.
- The refusal of an undeclared answer joins the answers with commas.
- The text of ErrNotWaiting is "not waiting for an answer".

## Departures

- S2 test writer: the page type of the sheet (`Page *Page`) is named ReviewPage, because kernel.Page exists; GatePage() returns (ReviewPage, bool).

- S1 code writer: (Step).Kind() of the interface sheet is named GateKindOf(), because Step has a field Kind.

## Bugs, fix slices and leads

- Left (S2 code writer): a refusal that only the Go check gives has no `manifest:` prefix, as before the change.

No fix slice was added. No lead.

## Disputed tests

None.

## Guard tests

- S5: TestTheBundleOfAnAnswerWithNoFieldsHoldsNoFields ("A form answer with its fields moves the run on": no fields key without fields), TestTheRunDocumentOfAWaitingChoiceGivesNoFields ("The run document gives a waiting form its fields": a choice gets none).

- S4: TestAPageRequestFromAnotherSiteIsRefusedAndStartsNoPage, TestAPageRequestWithoutTheTokenIsRefusedAndStartsNoPage, TestViewPageRequestFromAnotherSiteStartsNoPage (the guard of every route already refuses them); they go to the break check of the code writer.

- S3: TestTheRunDocumentOfAWaitingChoiceGivesNothingShownAndNoPage (a choice already gives no shows and no page).

- S2: the old-gate tests TestAnOldGateWithAPageTakesAnAnswerFromTheCommandLine, TestStatusOfAnOldGateWithAPageNamesTheKindReviewAndItsMethods, TestOpenOfAnOldGateWithAPageStartsThatPageOnItsInput, TestAnswerAtAnOldGateWithAPageMovesTheRunOn (gate-kinds "An old gate with a page is a review", S1 already reads it); the existing tests of re-delivered scenarios: gate-answers four, gate-methods artifact four and stub/deep-research reports, workflow-manifests seven, recall three plus distill six.

- S1: TestAnAnswerFromAnotherSiteIsRefusedAndChangesNothing and TestAnAnswerWithoutTheTokenIsRefusedAndChangesNothing (run-viewer, the guard of every route already refuses them); TestADeliveredRunShowsTheAnswerOfItsGateWithTheMethodViewer (run-viewer "A delivered run is shown whole", the fold shows any method).

## Break checks

- S5: six tests of "A form declares its fields" each failed on their assertion under a break; the unknown type test needed the Go and the CUE check broken together.
- S4: the four tests of the critical requirement each failed on their assertion under a break (Origin skipped for /page, Page called twice, token skipped for /page, route outside the guard); restored with cmp.
- S2: the tests of the critical requirement each failed under a break; the grant row needed the message broken too, because the CUE schema also refuses grant.

## Base failures and checkout failures

None. No command ran in a changed form.

## Failed checks

- S2, Code, round 1: the first run of the test list after the code writer exited 1 (output not kept); two later runs of the same tree passed. Likely a port taken by a parallel test run, as the S1 code writer saw once on 127.0.0.1:7420.

No red check and no test lock failed. The check command passed at every code commit.

## Stops

None. The session was compacted once during S3; the build went on from its record with no stop.

## Added to the test list

The repo has no `repo.commands.test_scope`, so every run of a test list ran the whole suite, and each added file below ran at every slice.

- S1: internal/kernel loop_test.go, fake_test.go, answerfeedback_test.go, abandon_test.go, integration_test.go, old_topology_test.go, methods_test.go; internal/view fold_run_test.go, fold_replay_test.go, server_replay_test.go, server_page_rules_test.go, server_abandon_test.go, server_test.go, guard_test.go, page_script_test.go; cmd/loom answer_test.go, methods_test.go, open_test.go, view_test.go, view_guard_test.go, view_abandon_test.go, view_start_test.go, abandon_test.go (the whole suite runs at each slice).
- S3: internal/view fold_gate_kind_test.go, fold_run_test.go, fold_replay_test.go, server_page_rules_test.go, server_start_again_test.go, guard_test.go, server_test.go; cmd/loom view_test.go, view_answer_test.go.
- S5: internal/kernel answer_gate_test.go, loop_test.go, review_gate_test.go, load_workflow_test.go, manifest_test.go; cmd/loom answer_test.go, gate_review_test.go, check_test.go, methods_test.go, view_answer_test.go; internal/view server_answer_test.go, fold_gate_kind_test.go, fold_gate_review_test.go.

## Project rules and checks

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: sh scripts/check.sh (repo.commands.check), passed at each code commit and at the docs commit

## Docs commit

- 53e20ba docs(gate-link): describe the gate answer path and the waiting gate document

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 0 | 0 | 3.9 |
| S2 | 0 | 0 | 22.2, 3.6 |
| S3 | 0 | 0 | 3.3 |
| S4 | 0 | 0 | 3.3 |
| S5 | 0 | 0 | 3.4 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 124.3 |
| Whole suite and docs | 114.6 |
| Whole suite and docs | 3.4 |

## Fix round

Round 1 of verify, after pass 1 (full, `71f5a7e..dfbe28a`, Base `main`).

### Findings

| Findings | Route | Outcome |
| --- | --- | --- |
| F219, F220, F221: tests with no `Scenario:` line | test-first | fixed in `fd57ba5` |
| F233 (CWE-200), F234 (CWE-352): the viewer token cookie reached the review page on another port | owner, then test-first | the owner answered "Token in a header"; spec edit and tests in `fd57ba5`, fix in `859530c` |
| F256, F257: an error of a page that the viewer opened was logged and dropped | owner, then test-first | the owner answered "Show it on the run page"; spec edit and tests in `fd57ba5`, fix in `859530c` |
| F258: the artifact route skipped a step end that does not decode | test-first | fixed in `fd57ba5` and `859530c` (500) |
| F207, F209, F211, F213, F215: unasked behaviour | owner | the owner kept each; written into the delta specs in `fd57ba5`, guard tests there |
| F236, F237: past commits `dfbe28a` and `53e20ba` | past-commit | the owner kept both (Answers below) |
| F222, F225, F227, F228, F229, F232, F238, F239 to F244, F250, F251: docs, ADRs and the change folder | docs | fixed in `de2cbe3` |
| 213 retired_name hits | docs | fixed in `de2cbe3`: the Retired item of `design.md` named the bare word `methods`, which stays in use for an artifact; it is rewritten, and the real hits in `docs/loom-v1/` are corrected |
| F252 to F255: the word "surface" in `decisions.md`, which is printed from the log | docs | open: put to the owner, `decisions.md` cannot be edited by hand |

### Commits

- `fd57ba5` test(view): cover the token in a header and the error of a review page (`Tests-For: verify`, with the spec edits of the owner's answers)
- `859530c` fix(view): keep the viewer token in a header and show the error of a review page
- `de2cbe3` docs(kernel): correct the docs of gate kinds, the viewer token and page errors

### Checks

- Red check: 24 new tests red on the missing behaviour, 12 guard tests passing (the kept behaviours and the token refusals that already held).
- Test lock against `fd57ba5`: no test file changed.
- Whole suite: passed after the fix commit and after the docs commit.
- Check command: sh scripts/check.sh (repo.commands.check), passed at the fix commit and at the docs commit.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

### Answers

- Answer: past | dfbe28a399f661931b2cfa152e04bc547801b828 | keep | title type docs where the typing rule asks chore | 2026-12-23T07:03Z
- Answer: past | 53e20ba6b8954eede5b2e38c784330e568465e3c | keep | scope gate-link not in the table of docs/commits.md | 2026-12-23T07:03Z

## Fix round

Round 2 of verify, after pass 2 (full, `71f5a7e..4e71cfd`, Base `71f5a7e`).

### Findings

| Findings | Route | Outcome |
| --- | --- | --- |
| F252 to F255: the word "surface" in `decisions.md`, which is printed from the log | docs, then owner | the owner kept it as it is (2026-12-23) |
| F265: the route `GET /index.html` added in round 1, whose only user was a test | owner, then test-first | the owner answered "Remove it"; test in `2e5b670`, removed in `7de2fa0` |
| F266, F267: the run page takes `?token=` off the address bar, and shows a message on a 401 | owner | the owner kept both; written into the delta spec in `2e5b670` (page only, checklist steps 10 and 14) |
| F269: the viewer stops an open page once its gate no longer waits | owner | the owner kept it; written into the delta spec, guard tests in `2e5b670` |
| F279 (from lead F271): a page error was kept by run, so a later gate showed it | test-first | the owner answered "Clear it when the run leaves the gate"; spec edit and tests in `2e5b670`, fix in `7de2fa0` |
| F270: ADR 0023 was edited in place | owner, then docs | the owner answered "A new ADR that supersedes point 2"; ADR 0031 written and 0023 restored in `70dfa74` |
| F264, F268, F274, F275: the stream row of `docs/reference.md`, the options of ADR 0029, the page sentence of `AGENTS.md` and ADR 0020, an em dash | docs | fixed in `70dfa74` |

Leads of pass 2 to debt: F271 (D241, then fixed as F279), F272 (D242), F273 (D243, gone with F265), F278 (D244).

The sentence of `AGENTS.md` that `70dfa74` changed, for F274: "A page that takes a person's answer is a page program in a Dagger module (ADR 0010)." now reads "The viewer's own page answers a gate, and a page that a review gate names is a page program in a Dagger module (ADR 0010, ADR 0030)."

### Commits

- `2e5b670` test(view): cover a page error that ends with its gate and the page stop of a gate (`Tests-For: verify`, with the spec edits of the owner's answers)
- `7de2fa0` fix(cli): end a page error with the wait of its gate and drop the index.html route
- `70dfa74` docs(adr): record the viewer token in ADR 0031 and correct the gate docs

### Checks

- Red check: 3 tests red on the missing behaviour, 3 guard tests passing.
- Test lock against `2e5b670`: no test file changed.
- Whole suite: passed after the fix commit and after the docs commit.
- Check command: sh scripts/check.sh (repo.commands.check), passed at the fix commit and at the docs commit.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Fix round

Round 3 of verify, after pass 3 (full, `71f5a7e..495834a`, Base `71f5a7e`).

### Findings

| Findings | Route | Outcome |
| --- | --- | --- |
| F287: the check refuses `values` on a form field that is no `one_of` | owner, then test-first | the owner kept it; spec edit and a guard test (the existing test, rewritten to the right scenario) in `29bc80a` |
| F288: the run page sends an unticked box as `false` | owner | the owner answered "False, as the viewer does now"; written into the delta spec in `29bc80a` (page only, checklist step 16) |
| F289: the run page shows why an artifact cannot be read | owner | the owner kept it; written into the delta spec in `29bc80a` (page only, checklist step 17) |
| F294, F295: past commits `859530c` and `7de2fa0` with no body | past-commit | the owner kept both (Answers below) |
| F296, F297: the page watcher dropped the error of a store read | fix | fixed in `d397605`: the error reaches the run page as the run's `page_error` |
| F282, F283, F284: ADR 0030 point 2, and the drivers of ADR 0029 and 0031 | docs | fixed in `6d80f87`: the drivers now name the reasons on which each rejection rests |

Leads of pass 3 to debt: F285 (D245), F286 (D246), F290 (D247), F291 (D248), F292 (D249), F293 (D250).

### Commits

- `29bc80a` test(cli): cover the refusal of values on a form field that is no pick (`Tests-For: verify`, with the spec edits of the owner's answers)
- `d397605` fix(cli): show a store error of the page watcher on the run page
- `6d80f87` docs(adr): ground the options of ADR 0029 and 0031 in their drivers

### Checks

- Red check: 1 guard test passing (F287).
- Test lock against `29bc80a`: no test file changed.
- Whole suite: passed after the fix commit and after the docs commit.
- Check command: sh scripts/check.sh (repo.commands.check), passed at the fix commit and at the docs commit.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

### Answers

- Answer: past | 859530c00c789395f43849aa8b8ee23cf1decf42 | keep | fix commit with no body on why | 2026-12-23T08:23Z
- Answer: past | 7de2fa02d2971683b68b349580df7e04c3e430fa | keep | fix commit with no body on why | 2026-12-23T08:23Z

## Fix round

Round 4 of verify, after pass 4 (full, `71f5a7e..f7074d7`, Base `71f5a7e`). It was asked by the owner after the third round, and it changes only text.

After round 3 the owner chose that, for the rest of this verify, rare findings go to the debt log and the final review lists them; only a finding that loses data, shows a token or a login, breaks a normal read or breaks an answer of the owner comes as a question.

### Findings

| Findings | Route | Outcome |
| --- | --- | --- |
| F314 (CWE-200): the spec and ADR 0031 said that taking `?token=` off the address bar keeps the token out of the browser's history | owner, then docs | the owner answered "Fix the text"; the spec, ADR 0031 and `docs/reference.md` now say that later history entries do not hold the token and that the first visit stays, an accepted risk while that `loom view` runs (`a2e7b20`) |
| F305, F315, F316, F318: the store-error `page_error` of round 3 was missing from the spec and the design, and two doc lines gave its end wrong | owner, then docs | the owner answered "Fix the text"; the new run-viewer requirement "The viewer shows an error of reading the run", `design.md` and `docs/reference.md` name it and its end (`a2e7b20`); its test stays in debt (D252) |
| F307: past commit `d397605` with a body line of 244 characters | past-commit | the owner kept it (Answers below) |

Leads of pass 4 to debt: F306 (D251), F313 (D252), F317 (D253).

### Commits

- `a2e7b20` docs(view): say what holds for the token history and the error of reading a run (with the spec edits of the owner's answers)

### Checks

- Whole suite: passed after the docs commit.
- Check command: sh scripts/check.sh (repo.commands.check), passed at the docs commit.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

### Answers

- Answer: past | d397605fba6bab1180ccf5d344c93c965389d73f | keep | body line not wrapped at 72 | 2026-12-23T08:47Z

## Fix round (merge)

The merge round of Ship. origin/main (0534611) brought outside-kinds and run-inputs, and the merge conflicted in one file.

| Finding | Route | Outcome |
| --- | --- | --- |
| F344: merging origin/main conflicts in docs/reference.md | merge | fixed |

- Resolution: the `loom status` line keeps the gate kind and the methods of gate-link and takes "the file of each artifact that a step returned" of run-inputs. The `loom answer` line keeps the text of gate-link.
- Commit: a2b35cd, chore: merge origin/main into gate-link.
- The whole suite passed on the merged tree (`sh scripts/test.sh`), and so did the check command.
- No question went to the owner in this round. No lead.

## Fix round

Round 5, text only, after verify pass 6 on the merged change. The owner answered both open findings on 2026-12-23.

| Finding | Route | Outcome |
| --- | --- | --- |
| F351: docs/reference.md:43 said a review shows artifacts of the run, but it shows only what a step delivered | docs | fixed in fcaec48 |
| F355: merge commit a2b35cd has no scope | past-commit | answered: keep |

- Commit: fcaec48, docs(kernel): say that a review shows only what a step delivered.
- Leads of pass 6: F364, F365, F366 (debt D267, D268, D269).

### Answers

- Answer: past | a2b35cd3106806e4db6262bed4f630032150861f | keep | merge title has no scope | 2026-12-23T10:41Z
