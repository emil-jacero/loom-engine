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

## Fix round

Base: main

The second verify pass of 2026-11-27 left two findings open. The owner asked for a fix for both, so this second round ran in the same verify run.

### Findings

- The record check refused a comment on a gate. No requirement asked for this. Route: Owner. The owner chose to allow a comment on a gate. The requirement "A feedback record has one target" now says that a record on a gate is of kind `answer` or `comment`. It has the new scenarios "A comment on a gate is accepted", "A rating on a gate is refused" and "A comment on a gate is imported". Route after the answer: Test first. The stored row of such a comment names the gate's step.
- On an artifact that declares no items, the refusal of an unknown item did not name the item. The spec asks for the name. Route: Owner, then Test first. The owner chose to name the item in the reason. The two reasons about a missing array now name the item too.

### Commits

- 320777e test(kernel): cover a comment on a gate and the unknown item reason
- 303ead0 feat(kernel): take a comment on a gate of a run

### Questions to the owner

- Should a comment or another record kind be allowed to target a gate? Answer: allow a comment. A rating, a correction and an accept stay refused there.
- How should the unknown item finding be closed? Answer: name the item in those reasons.

### Tests

- Red, then green:
  - `TestCheckRecordAcceptsACommentOnAGate`
  - `TestCheckRecordRefusesARatingOnAGate`
  - `TestCheckRecordRefusesAnUnknownItemOnAnArtifactWithNoItems`
  - `TestFeedbackImportOfACommentOnAGateIsStored`

### Checks

- The red check, the test lock against 320777e, the test command and the check command passed.

### Leads

- The panel of the second pass refuted four issues: the wording of an empty list of allowed values, the field name for a correction on an artifact with no items, the order of the checks in `loom answer`, and the order of the checks in a file with an answer record.
- Two integration tests are the same. The refusal tests of `ParseTopology` do not go through `loom start`.
- The `feedback` block is the same in `modules/research` and `modules/stub`.
- `AGENTS.md` no longer warns against test patterns with no slash, while rule 1 of `openspec/verify.md` still does.

Project rules: Commit rules, Release rules, Text rules
Check command: PATH="$PWD/tools/openspec/node_modules/.bin:$PATH" sh scripts/check.sh, passed at 303ead0

## Fix round

Base: main

The third verify pass of 2026-11-27 left one finding open. The owner asked for a fix, so this third round ran in the same verify run.

### Findings

- The record check could not find an item whose key is a JSON number of 7 digits or more. It printed the key as a float, such as `1.2345678e+07`. Route: Owner, then Test first. The owner chose to fix it now. `checkItem` now decodes the artifact with `UseNumber`, so a numeric key compares by the digits that the artifact writes.

### Commits

- 4709306 test(kernel): cover an item whose key is a number
- f4ba618 fix(kernel): find an item whose key is a large number

### Questions to the owner

- How should the numeric item key bug be handled? Answer: fix it now, in one more short round.

### Tests

- Red, then green: `TestCheckRecordFindsAnItemWhoseKeyIsALargeNumber`.
- Guard, with a break check that failed: `TestCheckRecordFindsAnItemWhoseKeyIsASmallNumber`. It guards the item keys that worked before the fix.

### Checks

- The red check, the test lock against 4709306, the test command and the check command passed.

### Leads

- The panel of the third pass refuted three issues: the wording of an empty list of allowed values, the order of the checks for a correction with no reason, and the order of the checks in `loom answer`.
- The test for "A gate answer in the file is refused" checks only for the words "loom answer", which the usage error also holds.

Project rules: Commit rules, Release rules, Text rules
Check command: PATH="$PWD/tools/openspec/node_modules/.bin:$PATH" sh scripts/check.sh, passed at f4ba618

## Fix round

Base: main

The fourth verify pass of 2026-11-27 left one finding open: a correction of an undeclared field on an artifact with no items got the reason about the missing items, not the field. Each pass since the second had found a pair of broken rules of this kind.

### Findings

- The spec did not say which reason a record gets when it breaks several rules. Route: Owner. The owner chose to write the order into the spec and to change no code. The new requirement "A record that breaks several rules names the first one" gives the order: kind, author, scope, the form of target, the part that the selector names, then the other rules of the kind. Its scenario "A missing part comes before an undeclared field" is the case of the finding.

### Commits

- 1df3bae test(kernel): cover the reason of a record that breaks two rules

### Questions to the owner

- What should a refusal say when a record breaks more than one rule? Answer: write the order into the spec, and fix no more code.

### Tests

- Guard, with a break check that failed: `TestCheckRecordNamesTheMissingItemBeforeAnUndeclaredField`. It guards "A missing part comes before an undeclared field".

### Checks

- The test command and the check command passed. The round has no code commit, so it has no test lock run.

Project rules: Commit rules, Release rules, Text rules
Check command: PATH="$PWD/tools/openspec/node_modules/.bin:$PATH" sh scripts/check.sh, passed at the report commit

## Fix round

Base: main

The fifth verify pass of 2026-11-27 left one finding open. The rule order of "A record that breaks several rules names the first one" began with the kind. But a command finds the run and the artifact of a target before it can check a record. So `loom feedback import` named a missing artifact before an unknown kind.

### Findings

- The spec text of the rule order did not match the commands. The code was right: a record cannot be checked against an artifact that is not found. Route: Owner. The owner chose to put the lookup first in the spec, with no code change. The order now starts with a refused `answer` in a file, then the run and the artifact that the target names. The new scenario "An artifact that the run does not have comes before an unknown kind" covers it.

### Commits

- 3ee5b46 test(cli): cover a missing artifact before an unknown kind in a file

### Questions to the owner

- How should the rule order requirement be worded? Answer: put the lookup of the run and the artifact first, and change no code.

### Tests

- Guard, with a break check that failed: `TestFeedbackImportOfAnUnknownKindOnAMissingArtifactNamesTheArtifact`. An independent checker ran the test and its break check again.

### Checks

- The test command and the check command passed. The round has no code commit.

Project rules: Commit rules, Release rules, Text rules
