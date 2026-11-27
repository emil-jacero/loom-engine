# Tasks

## 1. The topology takes a list of methods

- [x] 1.1 Add tests of `ParseTopology` for every scenario of "A workflow declares the methods of a gate" and of "A workflow declares the methods of an artifact". Verify: each test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 1.2 Add the list of methods to the gate step and to an artifact of the `feedback` block, in the form of assumption A13 in `design.md`, and its check to `ParseTopology` by the rules of assumption A14. Verify: the tests of 1.1 pass, and `go test ./internal/kernel` passes.

## 2. The command line is a method

- [x] 2.1 Add tests through `run(ctx, args, out)` on a real SQLite file for every scenario of "A method that is not listed is refused", of "An answer records its method" and of "A person sees the allowed methods", and for the scenario "A gate that does not list the command line refuses the answer". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 2.2 Make `loom answer`, the `loom feedback` commands for one record and `loom feedback import` refuse a target whose list does not hold `command`, with an error that names the allowed methods (assumption A15). Verify: `go test ./cmd/loom` passes.
- [x] 2.3 Write the method into the attributes of the journal record of an answer (assumption A23). Verify: `go test ./internal/kernel` passes.
- [x] 2.4 Print the methods of the waiting gate in `loom status <run>`, and the methods of each artifact in `loom feedback fields <run>`. Verify: the tests of 2.1 pass, and `sh scripts/test.sh` passes.

## 3. The kernel opens a page and takes its result

- [x] 3.1 Add tests through `run(ctx, args, out)` on a real SQLite file, with a fake page that posts a canned result, for every scenario of "A person opens the page of a waiting gate", of "A page hands in its result with a token" and of "A page ends with its command". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 3.2 Add one integration test on a real Dagger engine for the scenario "A page function of a module returns its result", with a toy topology that names the stand-in page of `modules/stub`. Verify: the test runs on its own with `go test -tags integration ./cmd/loom -run <Name>`.
- [x] 3.3 Add the function `page` to `modules/stub`: a stand-in page that keeps the contract of assumption A16 and sends a canned result when a request asks it to (assumption A24). Verify: `dagger api call -m modules/stub page --help` lists the arguments of A16.
- [x] 3.4 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes and `git status --short` shows no generated file that is left out.
- [x] 3.5 Add the start and the stop of a page to the kernel's Dagger runner, and the listener with its token, by assumptions A16 and A17. Verify: `go test ./internal/kernel` passes.
- [x] 3.6 Add the command `loom open <run>` to `cmd/loom`, and add it to the usage text. It saves the answer and the records through `SQLite.Answer` in its one transaction. Verify: the tests of 3.1 and 3.2 pass, and `sh scripts/test.sh` passes.

## 4. A quote that is not found is kept and marked

- [x] 4.1 Add tests of the record check for the scenarios "A page comment whose quote is not in the artifact is kept and marked" and "A page comment whose quote matches more than once is kept and marked". Verify: each test runs on its own with `go test ./internal/kernel -run <Name>`.
- [x] 4.2 Add tests through `run(ctx, args, out)` on a real SQLite file, with a fake page, for the scenario "A page result with one quote that is not found saves every record" and for every scenario of "A marked record shows its mark". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 4.3 Add the field `failed` to the record type and the rule for a page result to the record check (assumption A18). The check stays a pure function. Verify: the tests of 4.1 pass, and `go test ./internal/kernel` passes.
- [x] 4.4 Add the column `failed` to the `feedback` table, give it to a store that lacks it when the store is opened, and print the mark in `loom feedback list`. Refuse a record from a file that holds the mark. Verify: the tests of 4.2 pass, and `sh scripts/test.sh` passes.

## 5. A person reviews an artifact of a run on a page

- [x] 5.1 Add tests through `run(ctx, args, out)` on a real SQLite file, with a fake page, for every scenario of "A person reviews an artifact of a run on a page". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 5.2 Add the command `loom review <run> <artifact>` to `cmd/loom`, and add it to the usage text. It stores the records with one append, and it changes neither the run nor its journal (assumption A9). Verify: the tests of 5.1 pass, and `sh scripts/test.sh` passes.

## 6. The Plannotator module

- [x] 6.1 Add Python tests in `modules/plannotator/tests/` for every scenario of "The Plannotator module turns a review into the result of a page", of "Each comment type becomes a comment record", of "A quote is found in the file's source" and of "The module pins Plannotator". One sample is the real result of `evidence/01-plannotator-service/run2/host-result.json`, copied beside the tests. Verify: each test runs on its own with `python3 -m unittest <module>.<Class>.<test>` from `modules/plannotator/tests`.
- [x] 6.2 Add the module `modules/plannotator` and its entry in the workspace `dagger.toml` (assumption A22). Verify: `dagger api call -m modules/plannotator --help` lists the function `annotate`.
- [x] 6.3 Add the parser, the two searches for a quote and the check of the binary's SHA-256 as pure Python functions (assumptions A4, A10 and A22). Verify: the tests of 6.1 pass.
- [x] 6.4 Add the function `annotate`, which returns the page as a service by the contract of assumption A16: the container, the pinned binary, the run of Plannotator on port 8080, the parser after it exits, and the `POST` of the result to the listener. Verify: `dagger api call -m modules/plannotator annotate --help` lists the arguments of A16.
- [x] 6.5 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes and `git status --short` shows no generated file that is left out.
- [x] 6.6 Add the module's tests to `scripts/test.sh`, beside the other Python suites. Verify: `sh scripts/test.sh` prints the run of the new suite and passes.

## 7. The second review

- [x] 7.1 Add tests through `run(ctx, args, out)` on a real SQLite file, with a fake page, for every scenario of "A person is asked to review again". Verify: each test runs on its own with `go test ./cmd/loom -run <Name>`.
- [x] 7.2 Add Python tests in `modules/plannotator/tests/` for every scenario of "A comment that is shown again names its first record". The test of the post uses a fake server. Verify: each test runs on its own with `python3 -m unittest <module>.<Class>.<test>` from `modules/plannotator/tests`.
- [x] 7.3 Make `loom open` and `loom review` hand the page every marked comment of the run that targets the same artifact name and that no later record names in `repeats`, as the file of assumption A16. Print each marked comment and the command to review again (assumptions A20 and A21). Verify: the tests of 7.1 pass.
- [x] 7.4 Make the Plannotator module post each handed comment to Plannotator's endpoint for comments from outside, and read the id in a comment's text back into `repeats` (assumption A21). Verify: the tests of 7.2 pass.
- [x] 7.5 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes, and `sh scripts/test.sh` passes.

## 8. The workflows declare their methods and deliver the plan

- [x] 8.1 Add integration tests through `run(ctx, args, out)` on a real SQLite file, with the real modules, for every scenario of "The deep-research workflow declares its methods" and for the scenario "A run of the stub workflow lists its plan". Verify: each test runs on its own with `go test -tags integration ./cmd/loom -run <Name>`.
- [x] 8.2 Add a Python test in `modules/research/tests/` for the scenario "The plan of the deep-research workflow names each angle". Verify: the test runs on its own with `python3 -m unittest <module>.<Class>.<test>` from `modules/research/tests`.
- [x] 8.3 Make the plan step of `modules/stub` and of `modules/research` deliver `plan.md`, rendered in code from the plan's angles (assumption A1). Verify: the test of 8.2 passes.
- [x] 8.4 Declare the methods of the gate `plan` and of `report.md` in the topology of `modules/stub` and of `modules/research`, in the form of assumption A13. Verify: the tests of 8.1 pass.
- [x] 8.5 Run `dagger generate -y`. Verify: `sh scripts/check.sh` passes and `git status --short` shows no generated file that is left out.
- [x] 8.6 Describe the methods, `loom open`, `loom review` and the open port of a page in `README.md`. Verify: `grep -n "loom open" README.md` prints the new lines.
- [x] 8.7 Correct `docs/research/loom-v1/feedback-architecture.md`: a gate has a list of methods in place of one `ui` block, the token is not recorded at the gate, and "agree" is the record kind `accept`. Verify: `grep -n -w "agree" docs/research/loom-v1/feedback-architecture.md` prints nothing, and `sh scripts/test.sh` passes.
