# Build report: add-choice-workflow

Base: main

The build ran in the worktree `loom-engine-choice-workflow` on the branch `add-choice-workflow`, cut from `main` at `20d2f59`. The plan gate had the outcome `reviewed` with the result `approve` before the first slice.

Every command ran in a shell whose PATH starts with `tools/openspec/node_modules/.bin`. The session started outside `loom-engine`, so the repo's SessionStart hook did not set that PATH. `scripts/openspec-env.sh` names this prefix for that case. The test command and the check command ran as written.

## Slices and commits

| Slice | Tests commit | Code commit |
|---|---|---|
| S1: The module declares the choice workflow | `9be446a` test(choice): cover the topology that the choice module declares | `dc7c439` feat(choice): declare the choice workflow with its answer and slot |
| S2: The role builds its prompt | `48cd360` test(choice): cover the prompt of a question and its lessons | `718c9d6` feat(choice): build the prompt from the question and its lessons |
| S3: The reply is checked and the answer is stored | `1828245` test(choice): cover the check of the reply and the stored answer | `1826dca` feat(choice): check the reply and store the answer of the decide step |
| S4: The question set | `3b3080a` test(eval): cover the question set of the choice workflow | `ec45149` feat(eval): add the question set of the choice workflow and its reader |
| S5: A pass and its score | `964a968` test(eval): cover the start, the order and the score of a choice pass | `0dc75d2` feat(eval): run a pass of the choice workflow and print its score |
| S6: The feedback records of a pass | `895ba6b` test(eval): cover the feedback records of a choice pass | `18ada9b` docs: move the recall test of milestone 2 to the choice workflow, then `7d7bb25` feat(eval): write and import the feedback records of a choice pass |
| S7: The kernel stores the shared file of records | `8cbf5d3` test(cli): cover the import of the shared choice records | `7824206` chore(openspec): tick the task of slice S7 of add-choice-workflow |

The first tests commit, `9be446a`, carries the change folder with `gates.json`. S1 put the stub module, its generated code and its scope in `dagger.toml` into its tests commit as the wiring of the stub. S6 split its code into a docs commit and a code commit, and the code commit closes the slice. S7 is a tests-only slice: its one task is done by its tests commit, so its closing commit holds `tasks.md` alone.

## Assumptions of the writers

S1:
- How does the test name the module? By the name `choice` with `LOOM_MODULES`, as the other integration tests start `stub` and `research`.
- How strict are the checks of `loom status` and `loom feedback fields`? The run line holds the word `choice`, and the first line after `answer.json` that holds `choice` holds exactly the letters `a` to `d`, compared as a set.
- What does "with that artifact and its revision" need? The slot line names revision 1 and the digest of the artifact.
- What does the description of the slot `recall` say? It names the JSON object with a list `lessons`, adapted from the research module.

S2:
- Where is the prompt builder? `prompts.decide(bundle)` in `modules/choice/src/choice/prompts.py`, beside `question(bundle)`, `lessons` and `lessons_section`.
- Which error? `ValueError` for every refusal, with the spec's words in the message.
- What is "each option under its letter"? The letter as a word, then the option text; the order comes from the letters, not from the key order.
- Which error comes first? The count of options, then keys that are no letter, then a left-out letter, then each option text. An empty option text is refused, extra fields of the question object are ignored, and texts are trimmed.
- Where does `LETTERS` live? In `prompts.py`, imported by `__init__.py`.

S3:
- What is the seam? `step.decide(bundle, new_chat)` in `step.py`; `new_chat` has the signature of `chat.Chat`, so the test checks the model and the effort.
- What does the role do with a question or a slot it cannot read? It returns an envelope with the outcome `invalid` and the reader's error, and makes no model call. The research module lets the error escape instead.
- What are the budget numbers? `max_steps=2` and `max_tokens=16000`, as the scope step of the research module.
- How strict is the letter check? The letter must be one the question offers, after spaces are stripped; an uppercase letter goes back once.

S4:
- What is the shape of an entry? `id` (`<change>/<ledger id>`), `source` (`ledger`, `entry`), `scope`, `question`, `options`, `letter`, `words` (text or null), and no other field.
- How is the change name taken from an archived folder? The date prefix is removed.
- Which fields are fields of the agent? `recommended`, `recommendation`, `reason`, `predicted_answer`, `predicted_outcome` and `prediction`.
- Which words are kept? The text that the YAML parser gives for `answer.text`, as it is. The words of `add-choice-workflow/q2` end in " A", as the ledger holds them.

S5:
- How is the order fixed by the id? The letters of an entry are sorted by `sha256(id + "\n" + letter)` and placed under `a` to `d`.
- What counts as no answer? A run that is not delivered, an `answer.json` that cannot be read, a run that did not start, or a letter that was not offered.
- Which runs count for the most common letter, and how are ties settled? Every run of the pass; a tie goes to the earliest letter.
- What does a pass keep? `.loom/choice/passes/<label>.json` with the label, the slot and, for each question, the run, its status, the letter as the run gave it and the order it saw. A label that has a pass file is refused.
- Which working folder does `loom start` use? The repo root, so that `modules/choice` resolves; the store is `.loom/choice` through `LOOM_HOME`.

S6:
- What does a record look like? An accept targets `{"artifact": "answer.json"}`; a correction targets the item `choice` and the field `choice`, with the letter as the run saw it as its value. The shared file is in the import form `{"records": [...]}`.
- What if `records` runs twice on the same pass? Each imported run gets a `<run>.ids` file, and a later call skips that run. This goes past the literal task text: it lets the owner add words to the set and run `records` again.
- What happens when an import fails? The command stops, and that run gets no `.ids` file.
- How does the roadmap say the pass mark? In the MVP's terms: runs with recall that are no better than runs without it would meet it about 1 time in 100. It names no number, and leaves the rules to `recall-experiment`.
- How does the first clause of the done-when of milestone 2 read? "A correction of one run's answer changes the next answer", so that the milestone names no report of deep research.

S7:
- How does the test get the choice topology? It calls `feedbackEnv` and then writes the choice topology and a `decide.json` into its stub module folder.
- Does the topology need the slot `recall`? No.

## Bugs, fix slices and leads

No writer fixed or left a bug, and the build added no fix slice.

Leads:
- The roadmap, the feedback architecture note and the README cite ADR 0014. That record is not on this branch: the owner chose to leave it out of the build's first commit. It stays uncommitted on `main` in the main checkout.
- After the order of A13, the option of the owner stands under `a` in 20 of the 42 entries, against 32 before. A run that always answers `a` would match 20 of 42. The score prints this number.
- The copies of `chat.py`, `role.py` and the lesson reader in `modules/choice` can drift from the research module (E9). Each copy names its source.
- The role of the choice workflow ends as `invalid` on a question or a slot it cannot read, while the research roles raise the error.

## Disputed tests

None.

## Guard tests

- `TestFeedbackImportOfTheSharedChoiceRecordsIsStored` (S7) guards "The shared file of records is imported". Break check: `store.AddFeedback(rows)` became `store.AddFeedback(rows[:0])` in `cmd/loom/feedback.go`, and the test failed with "the command did not print one record id". A second break, in the reason of `feedbackList`, failed on the reason line. The file was restored, and the test passed again.

## Base failures and checkout failures

None. Before the first slice, the test command and the check command both passed on the worktree.

## Failed checks

- Red check, S4, round 1: `test_the_set_is_the_file_choice_questions_json_beside_the_script` passed on the stub, because the stub held the path constant that the test asserted. The test writer marked it as a guard, but no code from before the change holds that behaviour. A fresh test writer (round 2) deleted the test and removed the constant from the stub; the four tests of the set file read the path from a constant of their own. All 10 tests were then red on "not implemented". No other check failed.

Go caches the results of the integration tests and does not see a change of the Python module. After each change of `modules/choice`, the engine cases of S1 also ran with `-count=1`, and they passed.

## Stops

- Before the first slice, one question to the owner: does the first commit carry ADR 0014? The owner answered B, leave it out. The copy in the worktree was removed.

No other stop. This run started at S1 and is no resume.

## Commit rules

Project rules: Commit rules, Release rules, Text rules (`AGENTS.md`)

Check command: `sh scripts/check.sh`, passed before every code commit

## Fix round

The first verify of the change ran on 2026-11-29, with `Base: main`, and reported four findings. This round fixed them. The working branch did not end in a tests commit with the value `verify` before the round.

### Findings, routes and outcomes

| Finding | What it cites | Route | Outcome |
|---|---|---|---|
| The reply of `decide` has no JSON Schema | `docs/principles.md`, rule 8 (code review) | Owner, then Test first | The owner chose a schema in this change. The model answers with one call of the tool `answer`. Fixed in `c5b1605`. |
| `records` skips a run whose records are stored | `openspec/verify.md`, check 2 (unasked work) | Owner, then Test first | The owner keeps it. The spec has the requirement "A second call stores only the records that are new", and the choice of the runs is a function with tests. |
| No requirement covers the fifth user story | `openspec/verify.md`, check 3 | Owner | The owner removed the story from the proposal. The roadmap edit stays. |
| The script takes `--slot <name>`, and the spec says `--slot recall=<name>` | OpenSpec's comparison, WARNING | Test first | The script takes the form of the spec and passes the value on as it is. Fixed in `c5b1605`. |

### Questions put to the owner

1. What happens to the missing JSON Schema on the reply of the choice workflow? Options: keep the gap and record it (recommended), change the principle, or add a schema in this change. The owner asked what the problem is and what the third option costs, and then answered: add a schema in this change.
2. Does `records` keep its skip of runs that it already stored? Options: keep it with a requirement and a test (recommended), remove it, or remove it and refuse a second call. The owner answered: keep it.
3. What happens to the user story that no requirement covers? Options: remove the story (recommended), relax the verify rule, or add a requirement on the roadmap. The owner answered: remove it.

No answer changed what an entry of the question ledger settled, so the ledger has no new entry: no entry settled the form of the model's reply, the second `records` call or the user stories.

### A check before the spec change

The schema through a tool rested on facts that only running code settles. A check on Dagger v1.0.0-beta.28 against a stand-in for the model settled them, with no model call. Its files are in `evidence/01-tool-schema/`, and V1 of the design holds what the design takes from it.

### Commits of the round

- `e7f9485` test(choice): cover the tool answer and the fixes of the pass script. Trailer `Tests-For: verify`. It carries the tests, two stubs, the edits of the proposal, the specs, the design and the tasks, and the evidence folder.
- `c5b1605` fix(choice): give the answer a schema through a tool, fix the slot flag.

### Checks of the round

- Red check: 25 new or changed tests were red for the right reason. One moved test passed, `test_the_chat_is_made_for_the_model_at_the_effort_high`. It guards assumption A4, the model and the effort, and names no scenario. Break check: `EFFORT = "low"` in `modules/choice/src/choice/step.py` made it fail on the effort, and the file was restored.
- Test lock against `e7f9485`: no test file differs.
- Test command: passed, with the Go integration tests run fresh.
- No disputed test, no bug fixed and no bug left.

### Assumptions of the writers

Test writer:
- How do the tool object and the names to leave out reach the chat? The tool object is a third argument of `step.decide`, which passes it to the chat with the names to hide.
- Is a call of another tool an answer? No. It goes back once.
- What is the function of the second `records` call? `runs_to_store(results, entries, stored)`, where `stored` holds the ids of the stored runs. It returns pairs of a result and its records.

Code writer:
- What counts when a reply holds more than one call of `answer`? It fails the check and goes back once.
- What does the tool `answer` return? A fixed text. The model sees it only when a failed check goes back.
- Does a letter in upper case pass? No, as before.
- Does a reply that was cut off get a second try in `call`? Yes, once, with twice the room, as in `send`.
- Does the script check the form of the flag value? No. `loom start` refuses a wrong value, so a pass with the old form `--slot choice-lessons` fails at every start.
- What does the pass file hold under `slot`? The whole flag value.
- The code writer also ran the real `decide` on the engine against a stand-in for the model, outside the suite: one request for a passing answer, two for a failed check that goes back, and the request carried `answer` with `choice` and `reason` as required texts.

### Leads

- ADR 0014 is in no commit. The branch cites it, and the file is untracked in the main checkout.
- `role.checked`, `json_reader`, `parse_json` and `role.retry_prompt` are unused in `modules/choice` now. `role.py` stays a copy by V1 of the design.
- The step ends as `invalid` on a question that it cannot read, and no test at the seam of the step covers that.
- `run` refuses a label that is no name and a label that has a pass file. No scenario names either.
- The commit `18ada9b` has the type `docs` and no scope. The tests commit `9be446a` carries the wiring of the module, and the scope row of `docs/commits.md` arrives one commit later. A squash merge removes both.
- Tasks 6.3 to 6.6 are docs tasks in section 6, and the Delivers line of S6 names only the records.
- `loom`, `store` and `unfinished` in `eval/choice.py` repeat `eval/loom_arm.py`.
- Not proven before a real pass: that the kernel's proxy keeps the tool `answer` in the request, and that the model calls the tool every time.

### Commit rules of the round

Project rules: Commit rules, Release rules, Text rules (`AGENTS.md`)

Check command: `sh scripts/check.sh`, passed before `c5b1605`. Not run before `e7f9485`, a tests commit.
