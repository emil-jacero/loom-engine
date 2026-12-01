# Build report: add-recall

Base: main

The build ran in the git worktree `loom-wt/add-recall`, on the branch `add-recall`. The build started from `main` at `2da0e61`. During the build, `main` moved to `a995e57`. Those commits touch only ADR 0014, ADR 0016 and the change folder `recall-experiment`. No file of this branch is among them.

## Slices and commits

| Slice | Tests commit | Code commit |
|---|---|---|
| S1 The shared package of the roles | `f6e7a37` test(role): cover the shared package of the roles | `f24fe7c` refactor(role): move the code that every role shares into one package |
| S2 The three tools over a snapshot folder | `77a4958` test(snapshot): cover the three tools over a snapshot folder | `5cacd62` feat(snapshot): add the tools files, read and search over a folder |
| S3 A person starts a run of the recall workflow | `521765d` test(cli): cover the start of a run of the recall workflow | `83345f4` feat(recall): add the recall workflow with a stub step distill |
| S4 The earlier lessons, the new records and the count | `f540687` test(recall): cover the earlier lessons, the new records and the count | `9694949` feat(recall): read the earlier lessons, find new records and count |
| S5 The check of the reply | `c855dfb` test(recall): cover the check of the reply of the distiller | `45e0b24` feat(recall): check the reply of the distiller |
| S6 The next revision | `2539340` test(recall): cover the next revision of the lessons and new ids | `5541e4e` feat(recall): build the next revision of the lessons |
| S7 The prompt of the distiller | `a28bd5f` test(recall): cover the prompt of the distiller | `44cc476` feat(recall): add the prompt of the distiller |
| S8 The review text and the gate that shows it | `d8959aa` test(recall): cover the review text and the gate review | `c992908` feat(recall): add the review text and the gate review |
| S9 The step distill | `6e69e22` test(recall): cover the step distill | `1e71717` feat(recall): add the step distill |
| S10 The step distill on a local Dagger engine | `3d177b4` test(kernel): cover the step distill on a local Dagger engine | `edb8aa1` feat(recall): run the step distill with the snapshot tools |

Every tests commit carries the trailer `Tests-For: S<n>`, and each trailer check passed.

## Checks

- Before the first slice, `sh scripts/test.sh` and `sh scripts/check.sh` passed on `main`.
- Every red check, test lock, full test command and check command passed on its first run. No check failed.
- The Go test cache does not see changes of Python modules. So the integration tier also ran once with `-count=1` at S1 and S10, and the writers did the same at S2, S3 and S8. Each run passed.
- Each shell call put the pinned OpenSpec first on the PATH, as `scripts/openspec-env.sh` says to do when `CLAUDE_ENV_FILE` is not set. This is the repo's own setup, not a changed form of a command. The worktree got its own install with `npm ci --prefix tools/openspec`.

## Stops

- The owner asked during S1, after the red check and before its tests commit, to move the work into a worktree. The S1 tests were stashed under a named entry, `loom-engine` went back to `main`, the worktree was added, and the entry was popped there. The red check ran again in the worktree with the same result.
- The owner asked "are we done?" after the S8 tests commit, and said "go on". The build went on at the S8 code writer.

## Bugs fixed

- S1: the reader of the lesson texts called `json.loads("")` on an unfilled slot. The kernel writes such a slot as `{"content": ""}`. Repro: `test_lessons.ReadingTheLessons.test_a_slot_with_no_revision_and_no_content_gives_no_text`. Seam: `loom_role.lessons.lessons`. Confirmed: the old guard was only `content is None`. Empty content now counts as no text.

No fix slice, no disputed test and no bug left.

## Guard tests

- S1, "A module that imports the package asks its model what it asked before":
  - `modules/research/tests/test_prompts.PromptsAreTheSameAsBefore` (five cases);
  - `modules/research/tests/test_lessons.RolesReadTheLessonTexts`, and the case that building a prompt fails on content that is not JSON;
  - `modules/choice/tests/test_prompts`: the question text, the options under their letters and both lesson texts;
  - `modules/choice/tests/test_step.TheAnswerIsCheckedBeforeItCounts.test_a_letter_that_was_not_offered_goes_back_once`.
  
  These test files changed only by one import-path line. The engine part of that scenario stays with the unedited `internal/kernel/research_integration_test.go`.

## Leads

- S6, spec text: the scenario "A revision that code builds holds the three lists" asks for one entry in each list. That cannot hold as written. A link needs an earlier lesson that stays, so `lessons` holds two entries. The test reads it as one entry from the reply in each list.
- S4: `cmd/loom/testdata/sample-bundle.json` holds lessons with no `id`, which A7 refuses, and it does not fit the sample snapshot folder. The recall tests build a bundle that fits in memory. The file stays as it is, because eight other test files read it.
- S6 and S4: `revision.new_ids` raises on a revision file it cannot read, and `earlier.count` skips such a file. The step of S9 checks the files before the model call, so a run ends as `invalid` and not after a paid call.
- S10, task 10.2: its sentence on `modules/snapshot` asks for a correction only when the case shows a function to be wrong. The case passed with `modules/snapshot` unchanged, so nothing was corrected.
- S3: the integration case ties to the status wording "no revision yet".

## Assumptions of the writers

Each line gives the question, then the answer.

S1
- How do the tests reach the package? `modules/role/src` goes on `sys.path`, then `from loom_role import ...`.
- What is an unfilled slot? The kernel's `{"content": ""}`. Empty, `None` or a missing content means no text. Content of only spaces is refused.
- How is "no Dagger SDK" tested? In a subprocess with an import blocker for `dagger`.
- What does the shared `chat.py` hold? Research's file plus the `call` method of choice's copy.

S2
- How do the plain functions take the folder? As mappings: path to size, and path to text.
- What form does a result have? The test file fixes the text forms of each result.
- Are starts 0-based? Yes.
- Which paths are refused? A path with `..` or an absolute path.
- How big can one result be? The lines are capped at 44,000 bytes. `read` cuts 20,000 characters within 40,000 bytes.
- How does `search` match? It finds no overlapping places, and it ignores case.
- Which clients does the module have? The core client only.
- How was the sample folder made? With the kernel's own code. It learns from `deep-research` and holds revisions 1 and 2 of `team-lessons`.

S3
- How do the tests name the module and the workflow? The module is `recall` under `LOOM_MODULES`, and the workflow to learn from is `choice`.
- How is the stub step set up? `distill` has `cache="never"`, and its stub error was "the step distill is not built yet".
- Did `dagger generate` need two stages? No, one was enough.

S4
- In what order are the two numbers of a count? The count is `Count(linked, reviewed)`, because the spec and A9 give the two numbers in opposite orders.
- How are refusals raised? As a `ValueError` that names the slot `recall` and the lesson or the field.
- What must a lesson hold? `records` must be a list of texts, and an empty id is refused.
- Which slots of a run count? Any slot of the run that names the artifact.
- What does the reader return? Only the three lists.

S5
- What does the check return? A list of errors, each naming its id as a whole word.
- How is a new lesson with no id named? By its place, as `new lesson <n>`.
- How are empty values read? An empty reason counts as a missing one, and a change may not set an empty text.
- What does a change ignore? `records` and unknown fields.

S6
- What do the functions return? `new_ids` returns the ids, and `next_revision` returns the text in the form of A6.
- Which fields can a change set? Only the five text fields.
- Where do the records of a dropped lesson go? They stand after the entries of the reply, with no duplicate entry.
- Are top-level fields of the artifact kept? Unknown top-level fields are not kept.

S7
- What does the prompt builder take? `distill(bundle, read_file)`.
- How does the prompt mark its parts? With the tags `<new_records>`, `<revisions>`, `<words_of_the_person>`, `<earlier_draft>` and `<reviewer_comment>`.
- How is a count written? As "L of R".
- What does the earlier output hold? `outputs.distill = {workflow, artifact, reply, highest}`.
- What sets a revise? An answer `revise` together with an earlier reply.
- How is a long artifact named? By its file and its size in characters.
- What if an artifact cannot be read? The prompt names the file, and the build of the prompt does not stop.

S8
- What does the review builder take? `review_text(workflow, artifact, revision, earlier, reply, next_revision, counts, frozen)`.
- How is the review text laid out? The Markdown form fixed in `test_review.py`.
- Which records does "set aside" list? The entries that are new in the draft, the records moved by a drop included.
- What if a lesson has no count? The text says the count is "not known".
- Does the gate need a client? No. The gate runs `plannotator`/`annotate`, and the kernel launches it, so no client is added.

S9
- How does the step get its tools? It takes a fourth argument, `tools`, and passes it to the chat with the tool names `files`, `read` and `search`.
- Which model does it ask? It asks `claude-opus-5-5` at the effort `high`, with at most 40 steps, 32,000 tokens, and a wrap-up prompt that keeps 4 steps in reserve.
- When does it end before a model call? A slot with no artifact counts as no slot. A revision file that cannot be read ends the step as `invalid` before the model call.
- Where does the helper `highest` live? It is pulled out of `new_ids` into `revision.py`, and the S6 tests still pass.

S10
- How does the step read the folder? The folder is exported once into the module container through the Dagger API, and `read_file` reads that copy.
- Can `read_file` leave the folder? No. It refuses a path that leaves the folder.

## Commit lines

Project rules: Commit rules, Release rules, Text rules (`AGENTS.md`)

Check command: `sh scripts/check.sh`, passed at every code commit

## Fix round

The fix round of the first verify run, on 2026-12-01. Base: main.

### Findings

| Finding | Source | Route | Outcome |
|---|---|---|---|
| The reply of the distiller has no JSON Schema | Code review, `docs/principles.md` rule 8 | Owner, then Test first | Fixed. The owner chose a schema through six flat reply tools (design V1). |
| A top-level field of the recall artifact that code does not know is dropped | OpenSpec comparison, design A6 | Owner, then Test first | Fixed. The owner kept A6 (design V2). The spec has a scenario for it. |
| The scenario "A revision that code builds holds the three lists" cannot hold as written | OpenSpec comparison | Owner | Closed. The owner chose the corrected THEN line (design V3). No code and no test changed. |
| `f24fe7c` has the type `refactor` and changes the reader of the lesson texts | Code review, `AGENTS.md` Release rules | Past commit | Answered: keep. |
| `f6e7a37` uses the scope `role` before its row is in `docs/commits.md` | Code review, `docs/commits.md` | Past commit | Answered: keep. |
| `77a4958` uses the scope `snapshot` before its row is in `docs/commits.md` | Code review, `docs/commits.md` | Past commit | Answered: keep. |

### Questions to the owner

1. Does the reply of the distiller get a JSON Schema? Answer: a schema through a tool. The agent recommended to keep the reply and record the exception.
2. Does a field that code does not know survive at the top of the lessons file? Answer: it stays, as the plan says.
3. How is the scenario on the three lists corrected? Answer: the THEN line is corrected.
4. Does `f24fe7c` keep its type `refactor`? Answer: keep it as it is.
5. Does `f6e7a37` stay as it is? Answer: keep it as it is.
6. Does `77a4958` stay as it is? Answer: keep it as it is.
7. In which form does the reply get its schema? Answer: six flat tools, one for each kind of entry. The first form that the agent offered, one tool with four nested lists, cannot be built on Dagger v1.0.0-beta.28. The prototype in `evidence/02-reply-tool-schema/` showed it.

The ledger has one new entry, `v1`, which replaces `p10`.

### Commits

- `eccb9aa` test(recall): cover the reply tools and an unknown top-level field. Trailer `Tests-For: verify`. It carries the spec edits, the design edits, the ledger entry and the prototype.
- `8abd3f5` fix(recall): read the reply from six tools and keep unknown fields.

### Checks

- Red check: 46 new or changed tests were red on an assertion or on the stub `reply.read_calls`. Every other suite passed. The guard tests are the cases that end the step before a model call, the case of two failed replies, the case of a budget that runs out, and the case of the model and the effort.
- Test lock against `eccb9aa`: no test file differs.
- `sh scripts/test.sh` passed. The integration tier also passed with `-count=1`.
- A last `dagger generate -y` changed nothing.

### Assumptions of the writers

- Where are the calls collected? In `reply.read_calls`, which takes pairs of a tool name and its arguments, and returns the four lists and the errors.
- How does the step find one reply? It is the calls of reply tools, not errored, in the messages that were added since the request.
- How does the chat bind a second tool object? Through one new argument of the shared chat, `more_tools`.
- What type has an optional argument? A text with the default `""`. An optional argument that a call gives as an empty text is part of the entry, and the check refuses it.
- What ends a step whose budget runs out after the calls and before the closing text? The outcome `limit`.
- How do unknown top-level fields travel? In the value of the earlier lessons, after the three lists.
- Which words name a reply with no call? "the reply holds no call of a reply tool".

### Leads

- No real model has run with the nine tools. How it spreads its calls over its turns is not known.
- `reply.check` still holds the guard for a reply that is no JSON object. The step no longer reaches it.
- The code writer added `modules/recall` to the rule on a second `dagger generate -y` in `AGENTS.md` and in `README.md`.
- `set_aside` can hold one record twice, or a record that a kept lesson still names. The check lets such a reply pass.
- `earlier.py` repeats the first checks of `loom_role/lessons.py`, with the same messages.
- The code commits of S4 to S9 have the type `feat`, and the step was not reachable before S10.
- Duplicated code and names, from the code review of the first pass: the read of the frozen file in `step.py` and `prompts.py`, the field tuples in `reply.py` and `revision.py`, the path guard in `recall/__init__.py` and `snapshot/folder.py`, the split by keep, change and drop in three files.
- The clash between the scope rule of `docs/commits.md` and a tests commit of the flow is open. It needs one line in that rule, outside this change.

### Commit lines

Project rules: Commit rules, Release rules, Text rules (`AGENTS.md`)

Check command: `sh scripts/check.sh`, passed at the fix commit

### Answers

- Answer: past | f24fe7c17148542ddd4392fb62fdf6498c42cb5f | keep | the type refactor on a commit that changes the reader of the lesson texts | 2026-12-01T19:04Z
- Answer: past | f6e7a375ac70750b5d27d7afaf119cc67355d80c | keep | the scope role is used before its row is in the scope table | 2026-12-01T19:13Z
- Answer: past | 77a4958abb7b2fe2ed62bee7fd503800d2909716 | keep | the scope snapshot is used before its row is in the scope table | 2026-12-01T19:17Z

## Fix round

The fix round of the second verify run, on 2026-12-01. Base: main.

### Findings

| Finding | Source | Route | Outcome |
|---|---|---|---|
| The review text of a first draft for a new name says "revision 0" | OpenSpec comparison, the scenario "A draft for a new name says that there is no earlier revision" | Test first | Fixed. A revision below 1 counts as no revision. |
| `eccb9aa` has the type `test` and also holds spec, design and prototype files | Code review, `AGENTS.md` Release rules | Past commit | Answered: keep. |

### Questions to the owner

1. Does `eccb9aa` stay as it is? Answer: keep it as it is. The agent recommended this. The flow puts the spec edits of a fix round into its first commit, and the release rules give every tests commit the type `test`.

### Commits

- `93ea87b` test(recall): cover the review text of a first draft for a new name. Trailer `Tests-For: verify`.
- `c8f6aaa` fix(recall): say that a new name has no earlier revision.

### Checks

- Red check: the one new test was red on its assertion. The review text held "The draft starts from revision 0". No guard test.
- Test lock against `93ea87b`: no test file differs.
- `sh scripts/test.sh` passed.
- A `dagger generate -y` of the code writer changed nothing.

### Assumptions of the writers

- Where does the test go? In `modules/recall/tests/test_step.py`, at the seam of S9. The test of the review builder with `None` stays as it is.
- Which words say that there is no earlier revision? The words "no earlier revision", as the test of the review builder reads them.
- Where does the revision 0 become no revision? In the step, which reads the bundle of the kernel. The review builder still takes `None`.
- What counts as a revision that a slot holds? A whole number of 1 or more.
- Is the count part of the finding? Yes. `earlier.count` read `artifacts/` for a run slot with an empty digest, and gave the right result only because that read fails. It now skips such a slot. It has no test of its own.

### Leads

- The helpers `new_name_bundle()` in `modules/recall/tests/test_earlier.py` and `modules/recall/tests/test_prompts.py` say "as the kernel writes it", and hold no `revision` and no `digest`. Only `modules/role/tests/test_lessons.py` has the form of the kernel.
- The two release rules on a tests commit of a fix round contradict each other when the round edits a spec. It needs one line in the release rules, outside this change.
- The code commits of S4 to S9 have the type `feat`, and the step was not reachable before S10. The code review calls it a judgement call.
- The path guard `reader()` in `modules/recall/src/recall/__init__.py` has no test.
- `step.py` reads every revision before the model call and again after it. The second read can fail after a paid call.
- Duplicated code and names, from the code review: the read of the frozen file, the field tuples, the path guard, the split by keep, change and drop, and the names `TOOLS` and `LISTS` with two meanings each.

### Commit lines

Project rules: Commit rules, Release rules, Text rules (`AGENTS.md`)

Check command: `sh scripts/check.sh`, passed at the fix commit

### Answers

- Answer: past | eccb9aa3ec64cf1c1b63e535d3a451886bd64616 | keep | the type test on a tests commit that also holds spec, design and prototype files | 2026-12-01T19:59Z
