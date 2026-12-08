# Build report: recall-policy-test

Base: main

The build ran on 2026-12-06 in the worktree `.claude/worktrees/recall-policy-test`, on the branch `recall-policy-test`, cut from `main` at `cc4ad1e`. Nothing is pushed.

## Slices and commits

| Slice | Tests commit | Code commit |
|---|---|---|
| S1 The module declares the tender workflow | `ea20eb8` test(cli): cover the start, bin field and slot of the tender workflow | `91d66ad` feat(tender): add the tender workflow with its bin and its slot |
| S2 The agent builds its prompt | `8e451d7` test(tender): cover the prompt of a notice, its lessons and refusals | `3cf2f9e` feat(tender): build the prompt of a notice and its lessons |
| S3 The answer is checked and the bin is stored | `46cd244` test(tender): cover the answer check, the retry and the bin envelope | `8b65f4d` feat(tender): check the answer of the model and store the bin |
| S4 The pick of the notices and the check of the file | `e3dc828` test(eval): cover the notices of the policy test, their pick and check | `7713ca6` feat(eval): add the freeze and the check of the policy test notices |
| S5 The frozen notices | `9fdcd64` test(eval): cover the frozen notices file and its README | `f397623` feat(eval): freeze the 1,400 notices of the policy test |
| S6 The bin of a notice and the check of a policy | `aee37f6` test(eval): cover the policy files, the deciding clause and the check | `f60b470` feat(eval): check a policy against the notices of the policy test |
| S7 The two policies | `a06e8b9` test(eval): cover the small and the large policy of the policy test | `22243de` feat(eval): add the small and the large policy of the policy test |
| S8 A round and its score | `581a9f3` test(eval): cover a round of the policy test and its score | `8973556` feat(eval): run a round of the policy test and print its score |
| S9 The feedback records of a round | `edb7ea0` test(eval): cover the feedback records of a round of the policy test | `093c523` feat(eval): store the feedback records of a round of the policy test |
| S10 The distiller run and the review by the size limit | `0d751de` test(eval): cover the distiller run of a round and its review | `109ce25` feat(eval): run the distiller of a round and review it by the size limit |
| S11 The final passes and the probes | `32e8320` test(eval): cover the final passes and the probes of the policy test | `b389ed5` feat(eval): run the final passes and the probes of the policy test |
| S12 The report | `47f6316` test(eval): cover the report of the policy test | `4d967ef` feat(eval): report the numbers of a look of the policy test |

## Owner answers in the build

Both answers came through the Plannotator Inbox, thread "recall-policy-test build".

- Task 5.2: the owner allowed one run of `python3 eval/policy.py freeze`. It read 8,290 notices of TED in 34 requests, and called no model.
- c6: the owner allowed the commit of `eval/policy/notices.json` as it is. The owner saw these counts first: skipped short 378, long 66, contact 5, currency 20, empty 0. 33 kept texts hold a web address. The one name of a person is the name of a library.

## Assumptions of the writers

Each line gives the question and the answer the writer chose.

S1:
- How does the test name the module? As `tender`, which `loom` finds in `modules/`.
- Which project artifact counts for the slot test? `team-lessons` with one revision by a person, as in the CVE test.
- How does a new module start when `dagger generate` fails on an empty folder? By a copy of the `sdk/` files of `modules/cve`, which `dagger generate -y` then rewrote.
- What does `sort` do before S3? It raised "not implemented".

S2:
- What are the seams? The prompt builder `prompts.sort(bundle)` and the step `step.sort(bundle, new_chat, tools)`.
- What is a named error? A `ValueError` whose message names the field, or `not a JSON object`, or the slot `recall`.
- Are true and false field values? No, they are refused. NaN is refused too.
- Is an empty `fields` object allowed? Yes, and the prompt then holds no fields part.
- Are the id, the title and the text stripped? Yes, as in the CVE step.
- Where do the bins live? In `prompts.py`, which `__init__.py` imports.
- Does the module need `loom-role`? Yes, it is in `modules/tender/pyproject.toml`, as in `modules/cve`.
- Where do the bin words go? The user prompt holds no word `bin` and no bin name. The system prompt names the bins and says a fixed rule decides, which the agent is not told.

S3:
- What caps does the step use? Those of the CVE step: at most 2 model calls and 16,000 tokens. The model is `claude-haiku-5-5` at the effort `high`.
- What is the output? `{bin, reason}`, with the reason stripped.
- What is the why of `bin.json`? "The bin that the model gave the notice of the run: <bin>."

S4:
- How do the commands run? Through `main()`. An error is a non-zero exit with a message.
- How does `search(body)` read TED? It posts one page, with page-number paging and `limit` 250.
- What form does `published` take? The date only.
- What is the notices file? One JSON list.
- How does freeze print a skip count? On a line `skipped <n> <rule>`.
- Is there a fifth skip rule? Yes, `empty`, for no title or no text. The spec lists four rules. It skipped 0 notices.
- Which rule counts when several fit? The first of empty, short, long, contact, currency.
- What happens to an amount with no currency? The notice is skipped under `currency`.
- Does `check` refuse more than the spec lists? Yes: a bad `published`, a key outside the five, and a field value that is no text, number or null.
- Which forms of a TED value does the notice maker read? A string, a list (its first value) and a language map (its `eng` value).
- What is a phone number? A `+` and a country code with 6 more digits, or a word like tel or phone with 7 digits. A known false positive is "telephone 2026 2027".

S4 and S5:
- Which rates? The build chose them: NOK 0.0855, SEK 0.0909, DKK 0.1340 euro, EUR 1. The research named the currencies but no rates. The README says these are the fixed rates of the test, not official rates.

S5:
- What form do the rates take in the README? A table `| Currency | Euros for one unit |`, which a test compares with `policy.RATES`.
- Which link is the link? The legal notice of TED, `https://ted.europa.eu/en/legal-notice`, read 2026-12-04.
- How do the tests read the committed files? Through `policy.read_notices`.

S6:
- What does `check` print? `clause <n>: <count> notices, <pct>%: <text>`, `bin <name>: <count> notices, <pct>%`, and one line with the size limit.
- Does `check` print the counts when it then fails on the bounds? Yes.
- When does `check` read `large.json`? After the notices, so that a faulty notices file is named first.
- Must the `name` of a policy match its file name? Yes.
- Are extra keys refused? Yes, in a policy, a clause or a condition.
- What can `is` hold? A list that is not empty, of texts and numbers only.
- Does a text equal a number? No: `"79"` never matches `79`.
- What does a clause text look like? "A notice whose contract is works and whose value-eur is over 5000000 goes to birch."

S7:
- Do the policies differ? Yes. They share the conditions framework `fa-wo-rc` and country `IRL`, but send them to different bins.
- Do any clauses rest on quirks of the data? No. No clause uses `under`, `days-to-deadline`, a value of 0 or a value over 100 million.
- What is the size limit? 250 words. Explore estimated about 400 words. The rule of the owner (q10) gives 250 from the large policy: twice its words, rounded up to 50.
- How many notices fit two clauses of the large policy with different bins? 492. The least allowed is 56.

S8:
- Where does a round store its runs? In `.loom/policy/<policy>/rounds`. The file of a round is `passes/round-<n>.json`.
- How does the script read the store? Only through `loom`, as `eval/cve.py` does.
- When does the script build `loom`? Only when a notice needs a run.
- What happens to a notice whose start failed? It has `run: null`, and the next call starts it again.
- What does a stop look like? The script does not catch `KeyboardInterrupt`.

S9:
- How does the script store the records of a run? With `loom feedback import <run> <file>`, one import per run with an answer. The form of the records is the form of the CVE records.
- How is a stored run marked? With the key `feedback` in its result, which holds the ids of its records.
- When is a round complete? When each notice of the batch has a result with a run.
- Does `correct` refuse more than the spec lists? Yes, a result for a notice outside the batch.

S10:
- What does the start prompt say? "Keep the texts of all lessons together at or under <limit> words."
- How does the script answer a draft? With `loom answer <run> approve`, or `revise --comment` with the count and the limit.
- How does the script find the drafts? With `loom artifact list`: each draft is a revision whose maker is `<run>/distill`.
- How can a round close? As `approved`, `kept the earlier lessons` or `no correction`.
- Does a stop lose the distiller run? No. The round file keeps the run id under `distiller`, so the next call goes on with a run that still waits. The spec does not name this key.

S11:
- Which stores do the final passes use? `final base` runs in `.loom/policy/<policy>/base` and waits for no round. `final recall` runs in `rounds` and waits for round 6.
- Where do the values of a twin come from? From the whole notices file, as the spec and the tests say. The brief to the code writer said the final batch.
- What is the id of a twin? `<notice id>-<8 hex digits>`, from a SHA-256. It names no clause.
- What does `missing` take? The median of the numbers, or the lower middle value of a text field.
- How is a tie of the most common value broken? The value that comes first in the file wins.
- When does a condition get no probe? When the new value still meets it, for example `over` 0.
- What does `probes` refuse? A probes file whose probes differ from a fresh build.

S12:
- What lessons does a round have? A round closed as approved has the words of its last draft. Any other round has the lessons of the round before it.
- Does the report rebuild the probes? No, it reads them from the probes file.
- What does the report print beyond the tests? The count of runs with no answer, the clause text and bin, and the closed mark of each round.
- Does `correct` need the owner's word? The steps in the README say yes, because it is part of a look, though it calls no model.

## Bugs, fix slices and leads

- No bug was fixed and no fix slice was added.
- Lead, fixed in S6: the comment above `RATES` said the rates were near the reference rates of the ECB. It now says they are the fixed rates of the test.
- Lead for the policies: in the notices, `value-eur` is 0 on 26 and over 100 million on 26, and `days-to-deadline` is below zero on 13. Norway (496) and Ireland (437) hold two thirds of the notices.
- Lead for the first look: the real answer of TED was read in one form, so the freeze ran with no fault. The commands `round`, `correct`, `distill`, `final` and `probes` were tested only with a stand-in for `loom`. The wiring try of round 1 shows them on the real kernel.

## Disputed tests

None.

## Guard tests

- S3: `test_step.AQuestionThatTheAgentCannotReadCostsNoModelCall.test_a_plain_sentence_leaves_the_conversation_of_the_step_with_no_model_call` guards "A question that the agent cannot read costs no model call". Its break check failed as it should: `AssertionError: 1 != 0 : the step asked the model`.

## Red checks

- S1 and S9: the new tests failed on an assertion that the module or the command is missing (`no module "tender"`, `invalid choice: 'correct'`), not on a stub. The session judged this a failure on the behaviour of the seam.
- Every other slice failed on a stub's not-implemented error or on an assertion.

## Base failures, checkout failures and changed forms

- No base failure and no checkout failure.
- Changed form: the session started at the workspace root, so the SessionStart hook of `.claude/settings.json` did not put the pinned OpenSpec on the PATH. The session ran `npm ci --prefix tools/openspec` in the worktree and ran the check command as `PATH=$PWD/tools/openspec/node_modules/.bin:$PATH sh scripts/check.sh` at every code commit. That is the PATH that the hook and `.envrc` set. The owner did not answer Run it changed for it. The test command ran with the same PATH. It does not read OpenSpec.

## Failed checks

None: no red check, test lock, test command or check command failed.

## Stops

- S5: the build waited for the owner's word on the commit of `eval/policy/notices.json` (c6). The owner answered Yes, and the build went on in the same session.
- After the tests commit of S6, the session stopped because of its context size, and wrote notes in the run folder. The owner said to go on, and the same session went on at S6, step (e). The notes and this report cover every slice.

## Lines of the commit skill

Project rules: `## Commit rules`, `## Release rules` and `## Text rules` of `AGENTS.md`.

Check command: `sh scripts/check.sh`, run with the pinned OpenSpec first on the PATH, passed at every code commit.

## Fix round

Base: main

The verify run of 2026-12-06 found 10 findings and no CRITICAL issue. The owner answered every question through the Plannotator Inbox, thread "recall-policy-test build": four at 12:21Z after an earlier verify run, and six at 13:33Z.

### Findings and routes

- Check command, as written: a base failure. The OpenSpec pin check fails when the `openspec` on the PATH is not the pinned copy. `scripts/check.sh` and `scripts/check-openspec.sh` are the same on `main`, and the failure comes from the PATH only. The check on a detached worktree of `main` did not run: the session refused a `git worktree add` outside its worktree. The owner answered Run it changed. This session started in the worktree, and the PATH hook still did not apply (`CLAUDE_ENV_FILE` was empty).
- ADR 0019 and decision 6 of milestone 3: `modules/tender` keeps the old form. Owner: keep it, with the exception in `design.md`. Closed by the edit of `design.md`.
- Past commit `109ce25`: its title is 72 characters, and the rule says under 72. Owner: keep it.
- The skip rule `empty`: owner kept it, with one test. The spec asks for it now. Test first: a guard test.
- `distill` goes on with its stored run: owner kept it. A new requirement and a guard test.
- `final`, `probes` and a new distiller run refuse a store with an unfinished run: owner kept it. A new requirement and guard tests.
- `probes` refuses a stale probes file: owner kept it. A new requirement and a guard test.
- `freeze` retries a request to TED and refuses answers it cannot trust: owner kept both. Two new requirements and guard tests.
- The added refusals of a policy file and of a notices file, and of results outside a batch: owner kept them. Two new requirements, longer requirement texts, and guard tests.
- The slot of the lessons (design A7): a round closed with the earlier lessons or with no correction leaves no revision that counts, and the kernel then refuses every later start. Owner: change it now. A new requirement "The lessons are bound only after an approved round". Test first, then fixed.

### Commits

- `e9f6aaf` test(eval): cover the verify findings of the policy test. It carries the spec and design edits.
- `8449304` fix(eval): bind the lessons only after an approved round.

### Checks

- Red check: five tests failed on the slot assertion before the code. Every other new test is a guard test, and each failed its break check on an assertion of its scenario.
- Test lock against `e9f6aaf`: no test file changed.
- Test command: passed.
- Check command: passed, run as `PATH=$PWD/tools/openspec/node_modules/.bin:$PATH sh scripts/check.sh`.

### Guard tests

- `test_a_notice_with_no_text_is_skipped` guards "A notice with no text is skipped".
- `TheFreezeTriesAFailedRequestToTedAgain` guards "A busy answer is tried again".
- `TheFreezeRefusesAnswersOfTedThatItCannotTrust` guards "Pages with fewer ids than the count are refused".
- `TheScriptRefusesAPolicyFileOfAnotherForm` guards "A policy whose name is not the name of its file is refused".
- `EveryCommandRefusesAPolicyNameThatIsNoPlainName` guards "A policy name with a slash is refused".
- `ADistillerRunThatStoppedGoesOn` guards "A stop during the review loses no run".
- `APassRefusesAStoreWithAnUnfinishedRun` guards "A pass waits for a run that has not ended".
- `TheProbesRefuseAProbesFileThatThePolicyNoLongerGives` guards "Probes of an older policy are refused".

### Assumptions of the writers

- The retry test replaces `urllib.request.urlopen` and `time.sleep` below `search(body)`, so nothing waits and nothing goes to the network.
- The `loom` stand-in now refuses a tender start whose slot names an artifact with no revision that counts, as the kernel does.
- "Closed as approved" is the mark `approved` in the file of a round. A missing round file counts as not approved.
- An earlier round is any round before: rounds 1 to n-1 for round n, and rounds 1 to 6 for `final recall` and `probes recall`.

### Leads

- Code copied from `eval/cve.py` (`hash_key`, `plural`, `loom`), and `readable` in both the script and the module.
- `eval/policy.py` holds 1,905 lines, with repeated checks of a round in `run_round`, `run_final` and `run_probes`.
- The spec of policy-rounds says a third draft over the limit gives "no new revision". The abandoned run does add revisions, which do not count.
- `UNFINISHED` leaves out `waiting`.
- The milestone README links to the change folder, which the archive moves.

### Answers

- Answer: past | 109ce25b58ca931a97751a4a7af0a10a050b119c | keep | title of 72 characters, over the limit of the commit rules | 2026-12-06T13:51Z
- Answer: base | a17f691b4c3a426fe35b386906e5c7d4e8b92c6b | changed | scripts/check.sh, the OpenSpec pin check fails when the openspec on the PATH is not the pinned copy, run as PATH=$PWD/tools/openspec/node_modules/.bin:$PATH sh scripts/check.sh | 2026-12-06T13:51Z

## Fix round

Base: main

The verify run of 2026-12-08 found 8 findings, one of them CRITICAL. Before it, commit `baffdc6` wrote three owner answers of 2026-12-06 into the specs: keep the exit of `distill` on a draft that it cannot count, keep the behaviour on a failed call of `loom`, and rename the lessons artifact. The owner answered the two questions of this round through the Plannotator Inbox, thread "recall-policy-test build", on 2026-12-08.

### Findings and routes

- The lessons artifact was still named `lessons-<policy>`, against the requirement "The name of the lessons names no policy" and design A7. Test first, then fixed: the artifact is `lessons`.
- The scenario "The distiller run of the large policy gets no policy name" had no test. Test first, with the rename.
- The scenarios of a draft that cannot be counted, a failed start, a failed import and a failed answer had no test. Test first: guard tests.
- A `published` such as `20260701` passed the check, because `fromisoformat` takes other ISO 8601 forms. Test first, then fixed: only YYYY-MM-DD passes.
- `final` and `probes` go on after a failed start, and no spec asked for it. Owner: keep it. A new requirement "A pass goes on after a failed start" and a guard test.
- Two leads put to the owner: a run that did not end was kept as a run with no answer, and a failed `loom status` could start a second distiller run. Owner: fix both now. Two new requirements, "A run that did not end stops the command" and "A distiller run whose status cannot be read is kept". Test first, then fixed.

### Commits

- `ab4ba0e` test(eval): cover the second verify findings of the policy test. It carries the spec and design edits of this round.
- `e9ff337` fix(eval): name the lessons with no policy and stop on unended runs.

### Checks

- Red check: 18 tests failed on an assertion before the code, none on an error. 11 new tests are guard tests, and each failed its break check on an assertion of its scenario.
- Test lock against `ab4ba0e`: no test file changed.
- Test command: passed, 367 tests in the eval tier.
- Check command: passed, run as `PATH=$PWD/tools/openspec/node_modules/.bin:$PATH sh scripts/check.sh`.

### Guard tests

- `ADraftThatTheScriptCannotCountLeavesTheRoundOpen` guards "A draft with a lesson with no text is refused", and a draft that is not JSON or holds no list.
- `ARoundGoesOnAfterAFailedStartAndTheRecordsStopAtAFailedCall` guards "A failed start leaves the notice for the next call", "A failed import stops the records" and "A failed answer leaves the round open".
- `APassGoesOnAfterAFailedStart` guards "A failed start leaves the notice for the next pass call".
- `test_a_value_that_is_no_date_is_refused` guards the refusal of a `published` that is no date.

### Assumptions of the writers

- For a round or a pass, the policy name is checked in every argument of `loom start` but the question, because the question holds notice text.
- Only `delivered` and `abandoned` count as ended, the two end statuses of the kernel. A tender run left `waiting` did not end.
- `run_status` now raises for every caller when `loom status` fails. Its only callers are `run_notice` and `distill`.
- A failed start does not change the exit code of a round or a pass.

### Leads

- A lesson whose text is `""` counts as 0 words, not as no text.
- A draft that cannot be counted has no way out but an answer of the gate by hand.
- After a stop for a run that did not end, the next call refuses the store until a person ends that run.
- The requirements of a run that did not end and of a failed start in a pass also cover `probes`, which has no test of its own.
- Repeated code: the parse of a round number, and the shape of `run_round`, `run_final` and `run_probes`.
- `search` waits 2, 4 and 8 seconds between tries beside the 0.2 seconds of the spec, and does not catch an `http.client` error.
