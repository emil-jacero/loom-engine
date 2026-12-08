# Tasks

No task starts a model run. Task 5.2 downloads from TED and needs the owner's word.

## 1. The module declares the tender workflow

- [x] 1.1 Add an integration test file in `cmd/loom` that starts the real module on a local Dagger engine and never serves it, as `cmd/loom/cve_workflow_integration_test.go` does, for every scenario of "The tender workflow declares one step, its bin and its slot". Verify: `go test -tags integration ./cmd/loom -run <Name>` runs the new tests.
- [x] 1.2 Create the module `modules/tender` with the layout of `modules/cve`, and add its scope to `dagger.toml` with the client for itself. Its function `workflow` returns the topology of A1: the name `tender-sort`, one agent step `sort`, the items of `bin.json` with the field `bin`, and the slot `recall`. The functions `answer(bin, reason)` and `sort` exist, and section 3 completes `sort`. Verify: the tests of 1.1 pass.
- [x] 1.3 Run `dagger generate -y` twice, and keep the generated code with the source. Verify: a further run changes nothing.
- [x] 1.4 Add the scope `tender` for `modules/tender/` to the table of `docs/commits.md`. Verify: the table holds the row.

## 2. The agent builds its prompt

- [x] 2.1 Add tests in `modules/tender/tests` for every scenario of "A run takes one notice with its id, its title, its text and its fields" and of "The agent reads the texts of the lessons", and for the scenarios "A question that is not JSON is refused", "A notice with no text is refused" and "A field that holds a list is refused". They call the prompt builder with a bundle. Verify: `python3 -m unittest discover -s modules/tender/tests` runs them.
- [x] 2.2 Add the line that runs `modules/tender/tests` to `scripts/test.sh`, beside the lines of the other modules. Verify: `sh scripts/test.sh` runs the suite.
- [x] 2.3 Write the reader of the question object and the prompt builder, with the system prompt of A3 and the lesson section of `modules/role`. Verify: the tests of 2.1 pass.
- [x] 2.4 Run `dagger generate -y`. Verify: a second run changes nothing.

## 3. The answer is checked and the bin is stored

- [x] 3.1 Add tests in `modules/tender/tests` for every scenario of "The model answers through a tool with a schema", of "The answer is checked before it counts" and of "A run stores its bin as one item", and for the scenario "A question that the agent cannot read costs no model call". They use a chat that returns canned tool calls, as `modules/cve/tests/test_step.py` does. Verify: `python3 -m unittest discover -s modules/tender/tests` runs them.
- [x] 3.2 Write the check of an answer, the one retry and the builder of `bin.json` with its why. Complete the function `sort`: it reads the bundle, builds the prompt, binds the module's client for itself without `workflow` and `sort`, asks the model of A2 for one call of `answer`, checks the answer and returns the envelope. Verify: the tests of 3.1 pass, and the tests of section 1 still pass.
- [x] 3.3 Run `dagger generate -y` until a run changes nothing. Verify: a further run changes nothing.
- [x] 3.4 Describe the tender workflow in `README.md`, and name `modules/tender` where `README.md` and `AGENTS.md` say to run `dagger generate -y` twice and where they list the test folders. Verify: both files name `modules/tender`.

## 4. The pick of the notices and the check of the file

- [x] 4.1 Add tests in `eval/test_policy.py` for every scenario of "A notice holds what a run and a policy need", of "The fields of a notice come from the fields of TED", of "Code picks the notices in an order that only the ids fix", of "The freeze writes the file once and only when the pick is full" and of "The script refuses a notices file that it cannot use". They call the commands `freeze` and `check` with files in a temp folder and a stand-in for the request to TED. Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 4.2 Write `eval/policy.py` with the maker of a notice from an answer of TED (A4), the pick, the reader that checks a notices file, and the command `freeze` with the request to TED as one function. It imports only the standard library. Verify: the tests of 4.1 pass, and `python3 eval/policy.py freeze --help` names the command and makes no request.

## 5. The frozen notices

- [x] 5.1 Add tests in `eval/test_policy.py` that read the committed files, for every scenario of "The file holds 1,400 notices that the model has not seen" and of "The repo names the source and the reuse notice of the notices". Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 5.2 With the owner's word, run `python3 eval/policy.py freeze` once. Put the counts that it prints to the owner, with the count of the notices that it skipped for contact data, before `eval/policy/notices.json` is added to a commit (c6). Verify: the file holds 1,400 notices.
- [x] 5.3 Write `eval/policy/README.md`: TED as the source, the sentence of its legal notice on reuse, the link, the date of the download, the window, the rule of the pick and the rate of each currency. Verify: the tests of 5.1 pass.

## 6. The bin of a notice and the check of a policy

- [x] 6.1 Add tests in `eval/test_policy.py` for every scenario of "A policy is a list of clauses in a fixed order", of "The first clause that fits decides the bin", of "Code writes the text of a clause", of "The script refuses a policy that it cannot use", of "The check shows what a policy does with the notices" and of "The size limit of the lessons comes from the large policy". They call the command `check` with canned policies and canned notices in a temp folder. Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 6.2 Write the reader that checks a policy, the function that finds the deciding clause of a notice, the writer of the text of a clause (A5), the size limit, and the command `check` with the limits of A10. Verify: the tests of 6.1 pass.

## 7. The two policies

- [x] 7.1 Add tests in `eval/test_policy.py` that run `check` on the committed files, for every scenario of "The repo holds a small and a large policy". Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 7.2 Write `eval/policy/small.json` with 4 clauses and `eval/policy/large.json` with 10 clauses, against the committed notices, until `check` passes for both and the large policy has a clause with two conditions and the overlap of A10. Verify: the tests of 7.1 pass.

## 8. A round and its score

- [x] 8.1 Add tests in `eval/test_policy.py` for every scenario of "A batch is a fixed part of the file", of "A round sorts one teaching batch with the lessons so far", of "A run of a round gets only the notice", of "A round that stopped goes on" and of "A round prints how many bins are right". They call the command `round` with a stand-in for the function that calls `loom`. Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 8.2 Write the function that calls `loom` on a store, the reader of the bin of a run from the store, the file of a round with its results and its closed mark, and the command `round` by A6 and A7: it builds `loom` into the store folder, starts and serves each planned run, keeps each result at once, and prints the score. Verify: the tests of 8.1 pass, and `python3 eval/policy.py round --help` starts no run.

## 9. The feedback records of a round

- [x] 9.1 Add tests in `eval/test_policy.py` for every scenario of "Code writes the feedback records of a round and states the clause", of "The records wait for a complete round" and of "No run outside a round gets a feedback record". They call the command `correct` with a stand-in for the function that calls `loom`. Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 9.2 Write the builder of the records of a run and the command `correct`, which stores the records of each run with one `loom feedback import` and marks each stored run. Verify: the tests of 9.1 pass.

## 10. The distiller run and the review by the size limit

- [x] 10.1 Add tests in `eval/test_policy.py` for every scenario of "The distiller run of a round states the size limit", of "The script answers the review gate by the size limit", of "A round keeps the earlier lessons when the third draft is over the limit" and of "A distiller run that gives no draft leaves the round open". The stand-in for `loom` gives canned drafts and a canned status. Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 10.2 Write the reader of the draft `lessons.json` of a waiting run, the count of the words of its lesson texts, and the command `distill` by A8 and A11: it starts the recall run with the slot and the prompt, serves it, answers the gate for each draft, and writes the drafts, the revision and the closed mark to the file of the round. Verify: the tests of 10.1 pass.

## 11. The final passes and the probes

- [x] 11.1 Add tests in `eval/test_policy.py` for every scenario of "The final batch runs once with no lessons and once with the last lessons", of "A probe is a pair of notices that differ in one field", of "The twin gets a value that breaks the condition" and of "The twins run with no lessons and with the last lessons". Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 11.2 Write the command `final` for the kinds `base` and `recall`, with the stores of A6 and the plan of a pass that goes on.
- [x] 11.3 Write the builder of the probes by A9 and the command `probes` for both kinds. Verify: the tests of 11.1 pass.

## 12. The report

- [x] 12.1 Add tests in `eval/test_policy.py` for every scenario of "The report prints the numbers of a policy", of "The report has a line for each clause and for each round" and of "The report refuses passes that are not complete". Verify: `python3 -m unittest test_policy` in `eval/` runs them.
- [x] 12.2 Write the counts of the report and the command `report` with `--json`. Verify: the tests of 12.1 pass.
- [x] 12.3 Add the steps of a look to `eval/policy/README.md`, with their commands in the order of "How a look goes", and the limit of the probes (A9). Describe `eval/policy.py` and its files in `README.md`. Verify: both files name each command of the script.
- [x] 12.4 Add `eval/policy.py` to the eval scripts that need the owner's word in `AGENTS.md`, with the sentence that its commands `freeze` and `check` call no model and that `freeze` downloads from TED. Add `eval` test runs of `test_policy` where `AGENTS.md` lists the suites, if the list names the files. Verify: `AGENTS.md` names the script.
- [x] 12.5 Add the script, the data folder and this change to `docs/milestones/2-feedback/README.md`. Verify: the file names `eval/policy.py` and `policy-test.md`.
