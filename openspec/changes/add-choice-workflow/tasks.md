# Tasks

## 1. The module declares the choice workflow

- [x] 1.1 Add one integration case in `cmd/loom` that starts the real module on a local Dagger engine and never serves it, for every scenario of "The choice workflow declares one step, its answer and its slot". Verify: `go test -tags integration ./cmd/loom -run <Name>` runs the new tests.
- [x] 1.2 Create the module `modules/choice` with the layout of the stub module, and add its scope to `dagger.toml`. Its function `workflow` returns the topology of assumptions A1 and A4 and of E4, E6 and E8: the name `choice`, one agent step `decide`, the items of `answer.json` with the field `choice`, and the slot `recall`. The function `decide` exists, and section 3 completes it. Verify: the tests of 1.1 pass.
- [x] 1.3 Run `dagger generate -y`, and keep the generated code with the source. Verify: `git status` shows the generated files of `modules/choice`, and a second run changes nothing.
- [x] 1.4 Add the scope `choice` for `modules/choice/` to the table of `docs/commits.md`. Verify: the table holds the row.

## 2. The role builds its prompt

- [x] 2.1 Add tests in `modules/choice/tests` for every scenario of "A run takes one question with lettered options", of "The role refuses a question that it cannot read", of "The role reads the texts of the lessons" and of "The role refuses lessons that it cannot read". They call the prompt builder with a bundle, and they use `cmd/loom/testdata/sample-bundle.json` for the slot. Verify: `python3 -m unittest discover -s modules/choice/tests` runs them.
- [x] 2.2 Add the line that runs `modules/choice/tests` to `scripts/test.sh`, beside the lines of the other modules. Verify: `sh scripts/test.sh` runs the suite.
- [x] 2.3 Write the reader of the question object (assumption A2) and the prompt builder of the role, with the lesson reader copied from `modules/research/src/research/prompts.py` (E9). The role does not read `input.prompt` (A3). Verify: the tests of 2.1 pass.
- [x] 2.4 Run `dagger generate -y`. Verify: a second run changes nothing.

## 3. The reply is checked and the answer is stored

- [x] 3.1 Add tests in `modules/choice/tests` for every scenario of "The reply is checked before it counts" and of "A run stores its answer as one item". They use a chat that returns canned replies, as `modules/research/tests/test_role.py` does. Verify: `python3 -m unittest discover -s modules/choice/tests` runs them.
- [x] 3.2 Copy `chat.py` and `role.py` from the research module (E9). Write the check of the reply, and the builder of `answer.json` with its why (A1). Verify: the tests of 3.1 pass.
- [x] 3.3 Complete the function `decide`: it reads the bundle, builds the prompt, asks the model named in one constant (A4), checks the reply and returns the envelope. Verify: `sh scripts/test.sh` passes, with the engine case of section 1.
- [x] 3.4 Run `dagger generate -y`. Verify: a second run changes nothing.
- [ ] 3.5 After verify (V1): change the tests in `modules/choice/tests` to a chat that returns canned tool calls, for every scenario of "The model answers through a tool with a schema" and of "The answer is checked before it counts", and for the scenario "The answer is one item with the letter and the reason". Verify: `python3 -m unittest discover -s modules/choice/tests` runs them.
- [ ] 3.6 After verify (V1): add the function `answer(choice, reason)` to the module, and its client for itself to the scope of the module in `dagger.toml`. Add the function `call` to the chat of the module. The role binds the client without `workflow` and `decide`, asks for one call of `answer`, makes one model call, reads the arguments of the call, and treats a reply with no call as a failed check. Verify: the tests of 3.5 pass.
- [ ] 3.7 After verify (V1): run `dagger generate -y` until a run changes nothing, and keep `clients/choice/` with the source. Verify: a further run changes nothing, and the engine cases of section 1 pass with `-count=1`.
- [ ] 3.8 After verify (V1): say in `README.md` that the role answers through the tool `answer`, and name `modules/choice` beside `modules/tools` where `README.md` and `AGENTS.md` say to run `dagger generate -y` twice. Verify: the README names no workflow with "no tool".

## 4. The question set

- [x] 4.1 Add tests in `eval/test_choice.py` for every scenario of "The question set holds the lettered answers of the owner", of "An entry holds the question and the answer of the owner, and nothing of the agent" and of "The script refuses a question set that it cannot use". Verify: `python3 -m unittest test_choice` in `eval/` runs them.
- [x] 4.2 Convert the ledger entries that assumption A5 names into `eval/choice/questions.json`, by assumption A12: the three archived ledgers and the ledger of this change. Leave out the recommendation, the reason and the predictions. Verify: the file holds 42 entries, 7, 17, 9 and 9 by ledger.
- [x] 4.3 Write `eval/choice.py` with the function that reads and checks the set. It imports only the standard library. Verify: the tests of 4.1 pass.

## 5. A pass and its score

- [x] 5.1 Add tests in `eval/test_choice.py` for every scenario of "A run of the pass gets only the question and its options", of "A run sees the options in an order that the id of the question fixes", of "A pass runs only the named questions on request" and of "A pass prints how many letters match". Verify: `python3 -m unittest test_choice` in `eval/` runs them.
- [x] 5.2 Write the functions that build the question object with the order of its options by the id of the entry (A13) and the arguments of `loom start` for an entry, that translate a letter of a run back, that select the questions of `--only`, and that count and print the score with the most common letter (A8). Verify: the tests of 5.1 pass.
- [x] 5.3 Write the command `run` by assumption A7 and by "How a pass runs" of the design: build `loom` into `.loom/choice`, start and serve each run as `eval/loom_arm.py` does, read each status and each `answer.json`, keep the results of the pass, and print the score. Verify: `python3 eval/choice.py --help` names the command and its flags, and no run is started.
- [ ] 5.4 After verify (V3): correct the test of the scenario "A pass with a slot passes the flag" in `eval/test_choice.py`: the pass has the flag value `recall=choice-lessons`. Verify: `python3 -m unittest test_choice` in `eval/` runs it.
- [ ] 5.5 After verify (V3): the command `run` takes `--slot recall=<name>` and passes the value to `loom start` as it is. Correct the usage text of the script and the README. Verify: the test of 5.4 passes, and `python3 eval/choice.py run --help` names the form.

## 6. The feedback records of a pass

- [x] 6.1 Add the shared file `cmd/loom/testdata/choice-records.json`, and tests in `eval/test_choice.py` for every scenario of "The feedback records of a pass come from the answers of the owner" and of "A run with no reason to give gets no record". Verify: `python3 -m unittest test_choice` in `eval/` runs them.
- [x] 6.2 Write the function that builds the records of a run, and the command `records` that stores them with one `loom feedback import` for each run (A9) and lists each miss with no words. Verify: the tests of 6.1 pass.
- [x] 6.3 Edit milestone 2 of `docs/roadmap.md` by ADR 0014: the sentence that the milestone needs only the deep-research workflow goes, and the done-when names the choice workflow, the score that code counts, and a pass mark as strict as the MVP's. Verify: the milestone names no blind comparison of reports.
- [x] 6.4 Edit `docs/research/loom-v1/feedback-architecture.md`: seven changes, with `add-choice-workflow` before `add-recall`, and the lines on the experiment by ADR 0014. Verify: the table holds seven rows.
- [x] 6.5 Describe the choice workflow and `eval/choice.py` in `README.md`, with the test folder of the module. Verify: the README names both commands of the script.
- [x] 6.6 Add `eval/choice.py` to the eval scripts that need the owner's word in `AGENTS.md`, and `modules/choice/tests` to its list of test folders (A11). Verify: both lines name them.
- [ ] 6.7 After verify (V2): add tests in `eval/test_choice.py` for every scenario of "A second call stores only the records that are new". Verify: `python3 -m unittest test_choice` in `eval/` runs them.
- [ ] 6.8 After verify (V2): move the choice of the runs to store into a function that takes the results, the entries and the ids of the stored runs, and let the command `records` use it. Verify: the tests of 6.7 pass.

## 7. The kernel stores the shared file of records

- [x] 7.1 Add one test in `cmd/loom`, through `run(ctx, args, out)` with the stand-in script for Dagger, for the scenario of "The kernel stores the records that the script writes". Its topology declares the field as assumption A1 says. Verify: `go test ./cmd/loom -run <Name>` passes, and `sh scripts/test.sh` passes.
