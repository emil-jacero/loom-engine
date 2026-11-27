# Build report: add-feedback-store

Base: main

The build ran in the worktree `loom-engine-feedback-build`, on the branch `add-feedback-store`, cut from `main` at addfcf4. The base was fresh.

## Slices and commits

- S1, remove the sealed-folder rules (no tests, owner decision):
  - 6f217fd chore(kit): remove the sealed-folder rules and their guard
- S2, the feedback block of the topology:
  - 3c20b56 test(kernel): cover the feedback block of the topology
  - a3e334b feat(kernel): read and check the feedback block of a topology
- Plan change, decided by the owner during S3:
  - 5bef172 docs(openspec): make accepting an artifact its own record kind
- S3, the record check:
  - f44f3fc test(kernel): cover the check of a feedback record
  - 4089bf1 feat(kernel): check a feedback record against its run's topology
- S4, the feedback commands and their store:
  - 7ab36ba test(cli): cover the feedback commands on a real store
  - 16dc367 feat(cli): add the loom feedback commands and their store
- S5, a gate answer with feedback:
  - d6d1a89 test(cli): cover a gate answer with a file of feedback records
  - 9dbf8a0 test(cli): list an unanswered run for the no-feedback case (test correction)
  - 0e1e6bc feat(cli): save a gate answer with its feedback records together
- S6, the workflows declare their fields:
  - 490b2f3 test(cli): cover loom feedback fields on the stub and research runs
  - 04b2ef7 feat(cli): list the feedback fields that a workflow declares

## Assumptions

- S1: How is the guard text in the research note handled? The writer reworded `docs/research/loom-v1/feedback-architecture.md:223`.
- S1: Which rules of `openspec/verify.md` go? Rules 1 and 2, as `proposal.md` says. Task 1.4 was widened to say so.
- S2: What is the JSON form of a rating? Either `{"scale": [lo, hi], "pass": n}` or `"thumbs"`.
- S2: How many numbers does a scale hold? Exactly two, with lo below hi.
- S2: What does `items` need? Both a path and a key.
- S2: How is an empty block written? The `Topology.Feedback` tag is `feedback,omitzero`.
- S3: What does the record check take? `CheckRecord(topo, bytes, rec)`.
- S3: What can a rating target? Only the whole artifact.
- S3: Does a correction need a reason? Yes.
- S3: What can target a gate? Only the kind `answer`, and its value is one of the gate's answers.
- S3: Can an item selector name any field? No. It must name a field that the item has.
- S3: Is a null value allowed? No. It is refused for a rating and for a correction.
- S4: What does an artifact name point to? The latest delivery of that name.
- S4: What does `import` refuse? The kind `answer`, unknown keys, id and time fields, and an empty list.
- S4: What can `repeats` name? Any stored record.
- S4: How is a value stored? Compacted, with no HTML escape.
- S4: How is an argument that starts with a dash read? As a positional argument, unless it is a defined flag. `--` is supported.
- S5: In what order are the rows written? The answer row first. The file rows are indexed from 1.
- S5: Where is the test-only failure point? After the journal record, and after each row.
- S5: What step does the answer row name? The gate id.
- S6: How does `loom feedback fields` print? As plain sorted text: scopes with descriptions, then each artifact with its ratings and item fields. The spec does not pin a layout.
- S6: What does an unknown run give? The existing error, `run <id>: not found`.
- S6: What does a wrong number of arguments give? `feedback fields: wrong number of arguments` and the usage text.
- S6: The kernel's `Items.declared()` is unexported. So `cmd/loom` uses the same condition inline.
- S6: `dagger generate -y` reported no change. So no generated file is in the commit.

## Bugs and leads

- Bugs fixed: only review findings before a commit. They were map order in errors, scale length, null values, trailing JSON, dash arguments, HTML escape, and the record index in an error.
- Fix slices: none.
- Bugs left: none.
- Leads: none.

## Disputed tests

- S5: `TestFeedbackListOfARunWithNoRecordsSaysSo`, a test from S4. It answered the run, and every answer is now a record. It was ruled by the spec: "A gate answer is a feedback record" in the spec of gate answers, and assumption A10. The spec backs the code writer. Corrected in 9dbf8a0: the run stays unanswered.

## Guard tests

- S2: `TestParseTopologyAcceptsNoFeedbackBlock` guards "A topology with no block still starts".
- S5: these four tests guard "A waiting gate takes one of its declared answers":
  - `TestAnswerDeclaredAnswerMovesTheRunOn`
  - `TestAnswerUndeclaredAnswerIsRefused`
  - `TestAnswerToARunThatIsNotWaitingIsRefused`
  - `TestAnswerToAnUnknownRunIsRefused`
- S5: `TestFeedbackListOfARunWithNoRecordsSaysSo`, after its correction, guards "A run with no records says so".

## Base failures

None.

## Failed checks

- The red check, the test lock, the test command and the check command did not fail at any commit.
- Reviews before a commit sent writers back for fix rounds:
  - test reviews: S2 once, S3 twice, S4 once, S5 twice, S6 once;
  - code reviews: S2 once, S3 twice, S4 twice, S5 once.
- S6: the integration tier of the test command came from the Go test cache. The Go cache does not track the Python module files. It was run again with `-count=1` and passed.

## Stops

- S1: the sealed-folder guard hook. Answer: the owner removed the hook entry from `.claude/settings.json`.
- Before the build: the time of the pull request. Answer: follow the flow, so nothing is pushed in the build.
- S3: the form of an "agree" record. The owner first asked why a rating has an agree. Answer: accepting an artifact is its own kind, `accept`. The plan change is in 5bef172.
- S6: the scenario "A run with no declared fields says so" cannot run on the real modules, because after S6 both real workflows declare a block. Answer: this one test runs through `run()` on a real SQLite file with the fake runner and a toy topology. The other four S6 tests run on the real modules and a local Dagger engine.

Project rules: Commit rules, Release rules, Text rules
Check command: PATH="$PWD/tools/openspec/node_modules/.bin:$PATH" sh scripts/check.sh, passed at every code commit

## Fix round

Base: main

The verify run of 2026-11-27 reported three findings. This round ran in the same worktree.

### Findings

- An import file or an answer file could not hold a record of kind `answer`. No requirement asked for this. Route: Owner. The owner chose to keep the refusal. The delta specs now say so in two new scenarios: "A gate answer in a file is refused" and "A gate answer in the file is refused".
- A rating on a part of an artifact was refused. No requirement asked for this. Route: Owner. The owner chose to keep the refusal. The requirement "A rating follows its declaration" now says that a rating targets the whole artifact. It has the new scenario "A rating on a part of an artifact is refused".
- An accept with a quote that is not in the artifact gave the error of the quote. The spec asks for the error of the kind. Route: Test first. A rating had the same fault. Fixed in `CheckRecord`, which now checks the kind before the selector.

### Commits

- 82ff274 test(kernel): cover the whole-artifact kinds and answers in a file
- a225762 fix(kernel): refuse a part of an artifact for a rating or an accept

### Questions to the owner

- Should a file of records be allowed to hold a gate answer? Answer: no, keep the refusal and write it into the spec.
- Should a rating be allowed to target a part of an artifact? Answer: no, keep the refusal and write it into the spec.

### Tests

- Red, then green:
  - `TestCheckRecordRefusesAnAcceptOnAQuoteThatIsNotInTheArtifact`
  - `TestCheckRecordRefusesAnAcceptOnAnItemOfAnArtifactWithNoItems`
  - `TestCheckRecordRefusesARatingOnAQuoteThatIsNotInTheArtifact`
- Guard tests, each with a break check that failed:
  - `TestCheckRecordRefusesARatingOnAQuoteOfAnArtifact` guards "A rating on a part of an artifact is refused".
  - `TestFeedbackImportOfAGateAnswerIsRefused` guards "A gate answer in a file is refused".
  - `TestAnswerWithAGateAnswerInTheFileSavesNothing` guards "A gate answer in the file is refused".

### Checks

- The red check, the test lock against 82ff274, the test command and the check command passed.

### Leads

- The smells of the standards review: duplicated code, repeated switches on the command name and on the kind, kinds as plain strings, and the same fields in `FeedbackRecord` and `FeedbackRow`.
- Names: `SQLite.Stop`, `own` and `fr.row`.
- The scopes of commits 16dc367, 0e1e6bc and 04b2ef7.
- The single-record commands also take an artifact by its digest.

Project rules: Commit rules, Release rules, Text rules
Check command: PATH="$PWD/tools/openspec/node_modules/.bin:$PATH" sh scripts/check.sh, passed at a225762
