# Build report: artifact-model

Base: main

The build ran on the working branch `artifact-model`, in the worktree `.claude/worktrees/artifact-model` of loom-engine, cut from `main` at `51b6172` on 2026-12-21. The repo rule says that work commits on `main`. The owner chose the worktree for this build (Inbox, 2026-12-21: "Now, in a worktree of its own"), because the build of `journal-replay` ran in the primary checkout at the same time. Nothing is pushed. The branch meets `main` in a merge, and both changes touch `internal/kernel/sqlite.go`, `cmd/loom/main.go`, `docs/roadmap.md` and `docs/reference.md`.

## Set-up

- Fresh base: FRESH. Tree clean. Plan gate: reviewed, approve.
- Claims check: 11 claims listed, their sources changed by the rename of slot to memory and by slice S1 of journal-replay. Each holds with the same mark; later claims written.
- Baseline: test command exit 0, check command exit 0, at `51b6172`.
- The pinned OpenSpec was installed in the worktree with `npm ci --prefix tools/openspec`.

## Slices and commits

### S1: A person adds a file and reads its facts

- Tests commit: `4a289ab` test(cli): cover an added file and the facts of its revision
- New tests: `cmd/loom/artifact_add_test.go` (6), `internal/kernel/facts_store_test.go` (3). Changed for the new signature: `internal/kernel/memory_write_test.go`, `internal/kernel/old_record_test.go`.
- Stubs and wiring in the tests commit: `Revision.Facts` and the stub `Revision.AllFacts` in `internal/kernel/store.go`; the facts argument of `AddPersonRevision` in `internal/kernel/sqlite.go`; its call site in `cmd/loom/artifact.go`.
- Red check: 9 of 9 red for the right reason, each run alone. No guard test.
- Code commit: `4bcfc47` feat(cli): add a local file as an artifact and show its facts
- Test lock: held against `4a289ab`. Test list of the slice: exit 0. Check command: exit 0.
- Breaks (round 2): `TestArtifactAddOfANewNameIsRevision1`, `TestArtifactFactsShowsTheAddressOfAProjectArtifact` and `TestArtifactFactsSortsTheFactsByName` each failed on its assertion under its break. None stayed green.
- Added to the test list: `cmd/loom/edit_test.go`, `cmd/loom/revisions_test.go`, `cmd/loom/old_word_test.go`, `cmd/loom/repo_layout_test.go`, `internal/kernel/memory_write_test.go`, `internal/kernel/old_record_test.go`.

### S2: An old store keeps every revision (tests only)

- Tests commit: `58b9f34` test(kernel): cover a store made before the table facts
- New tests: `internal/kernel/old_store_facts_test.go` (4), `cmd/loom/old_store_test.go` (3), and the fixture `internal/kernel/testdata/schema-before-facts.sql`, which equals the schema of `main`.
- Closing commit: `234f772 chore(openspec): close the tests-only slice S2 of artifact-model` (tasks.md alone; parts (e) and (f) skipped).
- Break check: six breaks (B1 to B6), each guard test failed on an assertion of its scenario under at least one break. The session saw no production change in the tree and ran the seven tests: all pass.
- Test list of the slice: exit 0. Check command: exit 0.

### S3: The rules of a fact and of an add

- Tests commit: `e8b6a8a` test(cli): cover the rules of a fact and of an add
- New tests: `internal/kernel/fact_rules_test.go` (14), `cmd/loom/artifact_rules_test.go` (28). No stub.
- Code commit: `f7bf6b3 feat(cli): check the facts and the file of an artifact add`
- Test lock: held against `e8b6a8a`. Test list of the slice: exit 0. Check command: exit 0.
- Breaks: seven tests of critical behaviours, each failed under its break (the sixth after a first break that crashed and was redone). None stayed green.
- Red check: 26 red for the right reason, 16 pass before the code as guard tests, each with a break that made it fail on its assertion.
- Added to the test list: `cmd/loom/artifact_add_test.go`, `cmd/loom/old_store_test.go`, `cmd/loom/revisions_test.go`, `cmd/loom/edit_test.go`, `internal/kernel/facts_store_test.go`.

### S4: The address

- Tests commit: `5e2fac9` test(kernel): cover the address of an artifact and the commands that take it. Its title has 75 characters, over the 72 of the repo rule. The flow never amends, so it stays.
- New tests: `internal/kernel/address_test.go` (10), `cmd/loom/artifact_address_test.go` (11). Stub: `kernel.ParseArtifactRef` in `internal/kernel/facts.go`.
- Code commit: `7323a5a feat(cli): take the address of an artifact in show, list and facts`
- Test lock: held against `5e2fac9`. Test list of the slice: exit 0. Check command: exit 0.
- Breaks: eleven tests of the critical behaviour An artifact has one address, each failed under its break. A first break of `TestParseArtifactRefReadsBackEveryAddress` stayed green because it was no real break of the round trip; the writer replaced it with a break of the revision sign, and the test failed.
- Red check: 16 red for the right reason, 5 guard tests, each failed under a break.
- Added to the test list: `cmd/loom/revisions_test.go`, `cmd/loom/artifact_add_test.go`, `cmd/loom/artifact_rules_test.go`, `cmd/loom/edit_test.go`, `cmd/loom/old_store_test.go`, `cmd/loom/memorywrite_test.go`, `cmd/loom/snapshot_test.go`, `internal/kernel/fact_rules_test.go`.

### S5: A step sets facts

- Tests commit: `243f9f2` test(kernel): cover the facts that a step sets on an artifact
- New tests: `internal/kernel/step_facts_test.go` (14), `cmd/loom/step_facts_test.go` (2), `cmd/loom/step_facts_integration_test.go` (1, build tag `integration`). Stub: the field `Facts` of the artifact of the envelope in `internal/kernel/envelope.go`, with the tag `json:"-"`.
- Code commit: `5c13f68 feat(kernel): let a step set facts on an artifact that it returns`
- Test lock: held against `243f9f2`. Test list of the slice: exit 0. Check command: exit 0.
- Breaks: ten breaks covered the fifteen listed tests of critical behaviours; each failed on its assertion. None stayed green.
- `dagger generate -y` for `workflows/stub/modules/write`: no changes to apply.
- Red check: 13 red for the right reason, 4 guard tests, each failed under a break.
- Added to the test list: `internal/kernel/envelope_test.go`, `internal/kernel/loop_test.go`, `internal/kernel/memory_write_test.go`, `internal/kernel/integration_test.go`, `cmd/loom/stub_manifest_integration_test.go`, `cmd/loom/revisions_test.go`, `cmd/loom/artifact_address_test.go`, `cmd/loom/check_test.go`.

### S6: The artifacts of a run

- Tests commit: `4ea8cdd` test(cli): cover the list of the artifacts of a run
- New tests: `cmd/loom/run_artifacts_test.go` (10), `internal/kernel/run_revisions_test.go` (6). Stub: `RunRevisions` on the SQLite store, which returns an error `not implemented`.
- Code commit: `ef1e662 feat(cli): list the artifacts of a run`
- Test lock: held against `4ea8cdd`. Test list of the slice: exit 0. Check command: exit 0.
- Breaks: none listed; the slice delivers no scenario of a critical behaviour.
- Red check: 16 of 16 red for the right reason. No guard test.
- Added to the test list: `cmd/loom/artifact_address_test.go`, `cmd/loom/artifact_rules_test.go`, `cmd/loom/edit_test.go`, `cmd/loom/memory_test.go`, `cmd/loom/memorywrite_test.go`, `cmd/loom/old_store_test.go`, `cmd/loom/revisions_test.go`, `cmd/loom/snapshot_test.go`, `internal/kernel/facts_store_test.go`, `internal/kernel/memory_write_test.go`, `internal/kernel/old_record_test.go`, `internal/kernel/old_store_facts_test.go`, `internal/kernel/old_topology_test.go`.

### S7: A run reads only text

- Tests commit: `554173c` test(cli): cover a start and an edit on a file that is not text
- New tests: `cmd/loom/text_only_test.go` (8). No stub.
- Code commit: `f78ea58 feat(cli): refuse a start and an edit on a file that is not text`
- Test lock: held against `554173c`. Test list of the slice: exit 0. Check command: exit 0.
- Breaks: none listed; the slice delivers no scenario of a critical behaviour.
- Red check: 5 red for the right reason, 3 guard tests, each failed under a break.
- Added to the test list: `cmd/loom/memory_test.go`, `cmd/loom/edit_test.go`, `cmd/loom/run_artifacts_test.go`, `cmd/loom/memorywrite_test.go`, `internal/kernel/memory_write_test.go`.

### S8: Docs and records (text only)

- Commit: `2327139 docs(artifacts): describe facts, the address and the artifact commands`, with the trailer `Text-Only: S8`. No tests commit: every row of its seam says Not proven by a test.
- Check command: exit 0.
- Done when: the writer checked each item of the Docs section against the docs, ran a built `loom` in a scratch `LOOM_HOME` for the examples, and both files of `docs/milestones/4-artifacts/` exist.

## Assumptions

- S1 test writer: a line of `loom artifact facts` is read as a first word (the name) and the rest of the line (the value); the spec names no separator.
- S1 test writer: the add takes `./notes.md` from the current folder, so the tests change into a temporary folder.
- S1 test writer: a revision that a person added shows no `loom.run` and no `loom.step`.
- S1 test writer: `loom.time` is checked as RFC 3339, with no exact text.
- S1 test writer: `loom.digest` is the SHA-256 hex digest of the content.
- S1 test writer: the command tests of S1 check only that `loom.media_type` is there and not empty; the list of endings is S3.
- S1 test writer: the facts argument of `AddPersonRevision` is wiring that the method ignores until the code of S1.
- S1 test writer, too vague to test: the separator between the name and the value of a fact, and the values of `loom.media_type` and `loom.time` in "The kernel sets its facts".
- S1 code writer: an added file gets the fixed media type `application/octet-stream` until S3 writes the list of endings.
- S1 code writer: a `--fact` with no `=` gets a one-line error in S1, because the simplest code would take a wrong value without it.
- S1 code writer: the add checks the name with `CheckProjectArtifactName`, as `edit` does.
- S1 code writer: in S1 a missing `-m` stores an empty why, and a fact given twice takes the last value. S3 refuses both.
- S1 code writer: `CheckFacts` holds no rule in S1 and returns nil. S3 writes the rules.

- S2 test writer: the earlier revisions of an old store are checked for no fact at the store seam, because `facts <name>@<n>` comes with S3.
- S2 test writer: the old store holds three revisions of two artifacts, two by a person and one by a run, with fixed digests and no bodies.
- S2 test writer: a time keeps its exact RFC 3339 text, fractional seconds included.
- S2 test writer: the old schema is one testdata file that both packages read.
- S2 test writer: the maker column of the list is `person`, or `<run>/<step>` for a run.

- Session, S3: a test of a scenario whose behaviour the code of S1 already shows is handled as a guard test, with the break check, though the rule of the flow names only behaviour from before the change. The tracer slice S1 makes such tests unavoidable in S3.
- S3 test writer: a command test shows exit 1 by the error that `run` returns, as every command test of the repo does.
- S3 test writer: no revision added is shown by the count of `loom artifact list <name>`.
- S3 test writer: a message is checked by the key words of the spec, not by its whole text.
- S3 test writer: the why is not compared when the add decides that nothing changed.
- S3 test writer: characters are counted as runes, `\r\n` is a line break, and names sort in byte order.
- S3 test writer, too vague to test: a value of only spaces, an ending in uppercase, and a why of only spaces.
- S3 code writer: an add is equal to the newest revision when the digest, the media type and the facts are equal; a nil map of facts equals an empty one.
- S3 code writer: an empty `--media-type ""` counts as not given.
- S3 code writer: in `facts <name>@<text>`, a text that is not digits stays a part of the name, as `show` does.
- S3 code writer: a name that starts with `loom.` gets the message of the kernel names, because that check runs first.
- S3 code writer: the list of endings is not case sensitive.

- S4 test writer: the percent form uses uppercase hex, and a character outside ASCII is written by its UTF-8 bytes.
- S4 test writer: the revision sign is written in the percent form (`%40`) inside a name, so `loom:v%401` is the name `v@1` with no revision.
- S4 test writer: `loom:@1` is an address with no name, refused as `loom:` is.
- S4 test writer: a plain name with no `loom:` is not decoded, so `notes%zz` stays a name.
- S4 test writer: the refusal of an address with no name says `names no artifact` and holds the typed text.
- S4 test writer: the refusal of a broken percent form must not be the refusal of an artifact with no revision.
- S4 test writer, too vague to test: lowercase hex on reading, `@0` after an address, and the exact words of the broken-percent refusal.
- S4 code writer: `list loom:notes@1` lists every revision of `notes` and ignores the number.
- S4 code writer: the parser refuses `@0` itself, because 0 means no revision in its result.
- S4 code writer: `loom:` is matched with regard to case.

- S5 test writer: a scenario that names `loom artifact facts` gets a loop test on the store and one command test on the printed fact.
- S5 test writer: a failed launch is seen by the first retry reason in the journal and by no revision of the artifact.
- S5 test writer: a null value is no text and is refused; an empty object of facts is valid.
- S5 test writer: an artifact with no facts has no key `facts` in the end record, from the interface sheet.
- S5 test writer: the parser calls `CheckFacts` for every rule; `TestParseEnvelopeRefusesAFactThatBreaksARule` covers the requirement sentence, which has no scenario of its own.
- S5 test writer, too vague to test: the wording of the reason, and a `facts` field that is no object at all.
- S5 code writer: `"facts": null` counts as no facts, as an absent key and `{}` do.
- S5 code writer: a `facts` value that is no object makes the envelope invalid, with a reason that names the artifact.
- S5 code writer: the reason for a refused value reads `envelope: artifact "report.md": fact "year": the value must be text`.
- S5 code writer: the parser reads `facts` from the raw JSON, so that the reason names the artifact; the field of the struct keeps the tag `json:"-"`.
- S5 code writer: the package `loom_role` was not changed and not checked; no test of the slice needed it.

- S6 test writer: a line of the run list splits on white space into address, number, `in` or `out`, step and media type; the media type is the rest of the line.
- S6 test writer: an `in` line shows the media type of the revision that was taken in.
- S6 test writer: the refusal of a run and a name holds `--run` and `takes no name`, in either order of the arguments.
- S6 test writer: a memory bound to a name with no revision took in nothing, so such a run prints `no artifact`.
- S6 test writer: `RunRevisions` leaves out the revisions of another run and those that a person wrote.
- S6 test writer: the stub of `RunRevisions` returns an error and does not panic, because a panic would end the run of the whole package.
- S6 test writer, too vague to test: the text of the header line, the message for a run that does not exist, and what `RunRevisions` gives for such a run.
- S6 code writer: two memories bound to the same artifact and revision give one `in` line.
- S6 code writer: the header line of the run list is `ARTIFACT REVISION WAY STEP MEDIA TYPE`.
- S6 code writer: a memory whose recorded revision is missing from the store is an error.
- S6 code writer: a run that does not exist is refused with `run <id>: not found`.

- S7 test writer: the error of a refused start holds the name of the artifact, the number of the revision anywhere in the text, and the word `text`.
- S7 test writer: the error of a refused edit holds `not text`.
- S7 test writer: text is decided by the content, valid UTF-8, and not by the media type; text in UTF-8 from a file that ends in `.png` is taken in and edited.
- S7 test writer: the first value out of the rule is text whose last letter is cut in the middle of its bytes.
- S7 test writer: a refused edit keeps the count of revisions.
- S7 test writer, too vague to test: a zero byte in valid UTF-8, a newest revision that counts that differs from the newest overall, and the wording of "only text for now".
- S7 code writer: the check of a start sits in `bindMemory` of `cmd/loom`, because `kernel.BindMemory` does not reach the folder of the files.
- S7 code writer: a revision named with a number gets the same check, whoever made it.

- S8 writer: the status of milestone 4 in the roadmap and in the README is "started 2026-12-21".
- S8 writer: the done-when line of the roadmap says "all four kinds", for three storage kinds and the capture of a web address.
- S8 writer: the table `facts` went into the section Store of `docs/program-design.md`, because that file held no text on `revisions`.
- S8 writer: `docs/milestones/4-artifacts/decisions.md` gives each decision a By tag, which the file of milestone 3 does not have.

## Bugs fixed, fix slices and leads

No bug was fixed and no fix slice was added.

- Lead, docs pass: the usage text of `loom help` in `cmd/loom/main.go` leaves out `--media-type` on `loom artifact add`, and does not say that `loom artifact facts` takes `@<revision>`. The usage text of `loom artifact` in `cmd/loom/artifact.go` holds both, and `docs/reference.md` documents both. The docs writer changes no code, so it stays for verify.
- Lead, S5: the design says that the package `loom_role` passes an artifact on as the role gives it, so a role sets facts with no change. No test of this change proves that sentence, and the code writer did not check the package.
- Lead, S4: `loom artifact show notes@0` now fails with `artifact notes: no revision 0`. Before S4 the message ended with `(the newest is N)`. No test held the old text. The design goal says that no output that a person reads today changes.

## Disputed tests

None.

## Guard tests

Each guard test passed before the code of its slice and failed on an assertion of its scenario when the code that it covers was broken for one run.

- S2: `TestOldStoreOpensAndKeepsEveryRevision` and `TestArtifactListOfAnOldStoreShowsEveryRevision` guard "An old store opens and keeps its revisions".
- S2: `TestOldStoreRevisionsHaveNoFactOfAPerson`, `TestOldStoreRevisionsShowOnlyTheFactsOfTheKernel` and `TestArtifactFactsOfAnOldStoreShowsOnlyTheFactsOfTheKernel` guard "A revision of an old store shows the facts of the kernel".
- S2: `TestOldStoreTakesFactsOnANewRevision` and `TestArtifactAddToAnOldStoreTakesAFact` guard "A new revision in an old store takes facts".

- S3, in-rule edges of `CheckFacts`: `TestCheckFactsTakesANameThatKeepsTheRule`, `TestCheckFactsTakesANameOf64Characters`, `TestCheckFactsTakesANameThatOnlyLooksLikeTheKernel`, `TestCheckFactsTakesAValueOfOneCharacter`, `TestCheckFactsTakesAValueOfOneLineWithSpaces`, `TestCheckFactsTakesAValueOf1000Characters`.
- S3, behaviour that S1 already shows: `TestArtifactSecondAddIsRevision2` ("A second add is revision 2"), `TestArtifactAddedRevisionIsACopy` ("The revision is a copy"), `TestArtifactAddOfAFileThatIsNotText` ("A file that is not text is added"), `TestArtifactAddGivesAnUnknownEndingTheGeneralMediaType` ("An unknown ending gives the general media type"), `TestArtifactAddRefusesAMissingFile` ("A missing file is refused"), `TestArtifactAddRefusesAFactWithNoEqualsSign` ("A fact with no equals sign is refused"), `TestArtifactFactsShowsTheNewestRevision` ("The facts of the newest revision"), `TestArtifactFactsRefusesAnArtifactWithNoRevision` ("An artifact with no revision is refused"), `TestArtifactListOfRevisionsShowsNoFact` ("The list of revisions prints what it printed before").

- S4: `TestAddressOfAProjectArtifact` ("The address of a project artifact"), `TestAddressOfAnArtifactOfARun` and `TestArtifactFactsShowsTheAddressOfAnArtifactOfARun` ("The address of an artifact of a run"), `TestAddressKeepsEachCharacterOfTheUnreservedSetAndTheSlash` ("A name with a space has a percent form", the kept side), `TestArtifactFactsShowsTheSameAddressForEveryRevision` ("The address is the same for every revision").

- S5: `TestParseEnvelopeTakesAnArtifactWithNoFacts` and `TestAnArtifactWithNoFactsAddsARevisionWithTheFactsOfTheKernelOnly` ("An artifact with no facts is valid"), `TestTheEndRecordHoldsNoFactsForAnArtifactWithNone` ("The end record holds the facts", the side with no facts), `TestArtifactFactsShowsTheFactsOfTheKernelOfARevisionThatAStepReturned` ("The facts of a revision that a step returned").

- S7: `TestTextOnlyStartOnAnEarlierTextRevisionWorks` and `TestTextOnlyStartOnTextOutsideASCIIWorks` ("A start on an earlier text revision works"), `TestTextOnlyEditOfTextOutsideASCIIStartsTheEditor` ("The editor refuses a file that is not text", the side inside the rule).

## Base failures and checkout failures

None.

## Failed checks

- S1, part (e), round 1: the report of the code writer said that it wrote the add command in full, with the refusals, the list of endings, `--media-type`, the add that changes nothing, the revision argument of `facts`, every rule of `CheckFacts` and the percent form of `Address`. Tasks 3.2 and 4.2 add those, tests first. The session made no code commit and started one fresh code writer to remove the code of the later slices. Nothing was restored: no test file changed.
- S4, part (d): the title of the tests commit `5e2fac9` has 75 characters, three over the limit of the repo rule. Nothing was retried: the flow never amends a commit.

## Stops

None. The build ran from S1 (a) to the report in one session, with no resume.

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Check command

Check command: `sh scripts/check.sh`, exit 0 at each code commit, at the commit of S8, at the docs commit and after it. It ran with the pinned OpenSpec of the worktree first on the PATH, because the session started outside `loom-engine` and its hook did not set the PATH.

## Docs commit

`bebc6d4` docs(readme): say that the artifact model of milestone 4 is built. The docs writer checked each sentence of the docs of S8 against the code and the spec and found them true. It corrected two sentences of `README.md`.

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 6 | 9 | 15.2, 9 |
| S2 | 3 | 7 | 4.6 |
| S3 | 26 | 42 | 14.8, 10.4 |
| S4 | 10 | 21 | 16.3, 4.3 |
| S5 | 12 | 17 | 198.2, 4.2 |
| S6 | 11 | 16 | 18.2, 3.8 |
| S7 | 3 | 8 | 23.5, 3.8 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 76.7 |
| Whole suite and docs | 49.6 |
| Whole suite and docs | 61 |

The 198.2 seconds of S5 is one run of the suite while the red tests of the slice were in the tree and the other session of the owner ran its own tests on the same machine. The next run of the same list took 4.2 seconds.

## Fix round

Round 1, after pass 1 of verify. The pass was full, over `51b6172..2a127b1`, and left six findings open.

### Findings

| Finding | Check | Route | Outcome | What was done |
| --- | --- | --- | --- | --- |
| F1 | decisions | fix | fixed | The decision on the list of the artifacts of a run said "the step or the slot" for a line of what a run took in. The spec, the design, the docs and the code say a hyphen. A decision of the phase verify replaces it and says a hyphen, and `decisions.md` is printed again. No code changed. |
| F2 | openspec | test-first | fixed | `loom artifact show <name>@0` says `no revision 0 (the newest is N)` again, and `no revision` for a name with no revision. `loom artifact facts <name>@0` says the same. |
| F15 | unasked | test-first | fixed | `loom artifact list <name>@<number>` takes the whole text as the name again and fails with `no revision`. An address with a revision is refused: `list` takes no revision. |
| F18 | scenario_line | test-first | fixed | The test of the Done when line of S6 has its `Scenario:` line. |
| F9 | code_review | past-commit | answered | The owner keeps commit `2327139` as it is. The record line is under Answers. |
| F16 | unasked | owner | answered | The owner keeps the reading of a file ending in any letter case. The delta spec now asks for it: one sentence in the requirement "An add sets a media type" and the scenario "An ending in capital letters has the same media type", with a guard test. |

### Commits

- `61a9da8` test(cli): cover the old show and list messages and capital endings. Tests-For: verify. It carries the spec edit of F16.
- `c840c6f` fix(cli): keep the old messages of show and list for a revision. It carries `decisions.md`.

### Checks

- Red check, each test alone: four tests of F2 and F15 were red against the code before the fix, each for the reason of its finding.
- Guard tests: `TestArtifactShowOfARevisionPastTheNewestNamesTheNewestAsBefore` and `TestArtifactAddReadsTheEndingWithNoRegardToCase` passed before the fix. Each failed under its break, and the broken file was put back and compared with its copy. The test of F18 got a comment line only.
- Test lock against `61a9da8`: held.
- Break check of the code writer: each of the four tests of F2 and F15 failed on its assertion under its break.
- Whole suite after the fix: exit 0.

### Questions put to the owner

- Does commit 2327139 stay as it is, with its unwrapped body line? Answer: Keep it as it is.
- Does the add command read the ending of a file name in any letter case? Answer: Keep it, and write it into the spec.

### Assumptions and departures

- The code writer added the type `kernel.RevisionZeroError`. `kernel.ParseArtifactRef` returns it for the text `@0`, so that a command can tell `@0` from a text with no revision and name the newest revision. The interface sheet of the design says nothing about `@0`.
- The error of `loom artifact list loom:notes@1` is new wording of the code writer: `artifact list loom:notes@1: list takes no revision, it prints them all`. No scenario covers this input.
- The session did the break check of the guard test for a revision past the newest itself.

### Leads

Twelve leads of pass 1, each with a debt entry: F3 (D18), F4 to F8 (D19 to D23), F10 to F14 (D24 to D28) and F17 (D29). None was fixed in this round.

### Rules and check command

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 before the fix commit. Not run before the tests commit.

### Answers

- Answer: past | 2327139981bb61e4d9e262041a89a637fc794c06 | keep | the body is one unwrapped line of 209 characters | 2026-12-21T22:32Z
