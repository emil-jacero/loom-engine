# Build report: add-project-artifacts

Base: main

The build ran in the git worktree `loom-engine-project-artifacts`, on the branch `add-project-artifacts`, cut from `main` at 4c44db0. All 30 tasks of the eight slices are done.

## Slices and commits

| Slice | Tests commits | Code commits |
| --- | --- | --- |
| S1: The topology takes a list of slots | f6e2aef test(kernel): cover the slots block of the topology | 22dfa0f feat(kernel): take a checked slots block in the topology |
| S2: The deep-research workflow gives a why for each artifact | 71332d1 test(research): cover the why of each artifact of the steps | 3307350 feat(research): give a why for each artifact of the steps |
| S3: Every artifact that a step returns is a revision with a why | 5bc4520 test(cli): cover the revisions of the artifacts a step returns; c6fc2e7 test(kernel): give the research stand-in report a why (correction) | 8e031c8 feat(kernel)!: keep each artifact a step returns as a revision |
| S4: A person edits a project artifact in an editor | 0e3c85a test(cli): cover editing a project artifact in an editor | 8c82787 feat(cli): edit a project artifact in the editor of the person |
| S5: A run binds a slot and every step receives its content | a926191 test(cli): cover binding a slot at the start of a run | c960ec2 feat(cli): bind a slot to a project artifact when a run starts |
| S6: A step writes the next revision through a bound slot | b8f5a22 test(cli): cover a step that writes through a bound slot | e784b66 feat(kernel): write the next revision through a bound slot |
| S7: The roles of the deep-research workflow read the lesson texts | f0bfed8 test(research): cover the lesson texts in the prompts of the roles | 0bc54ff feat(research): put the lesson texts in the prompts of the roles |
| S8: The workflows declare the slot recall | d06713d test(cli): cover the slot recall of the stub and research workflows | ecd6761 feat(stub): declare the slot recall in the topology; 7648ef7 docs: describe revisions, project artifacts and slots; b507b8f feat(research): declare the slot recall in the topology |

The S3 code commit is breaking: an envelope with an artifact that has no why is no valid envelope. Its body carries the `BREAKING CHANGE:` footer.

## Assumptions of the writers

S1
- How are the slots exposed in Go? As `Topology.Slots`, a map from slot name to `Slot{Description, Write}`, like `Feedback.Scopes`.
- Is a description of only spaces empty? Yes, it is trimmed and refused, as the feedback scope check does.
- In what order are errors reported? By sorted slot name, so the error is the same on every run.
- Is the 64-character limit counted in bytes? Yes. Every allowed character is ASCII.

S2
- What does the plan function take? The plan output and the gate answer of the bundle, not the question.
- Which address does the why of a fetched source name? The requested `url`, not `final_url`.
- What counts as a revised plan? A gate answer `revise`, the same condition the scope prompt uses.
- What does the why say after a revise with no comment? "with no comment."
- What happens when two calls return the same source? One file, and its why names every call that returned it.
- From how many findings is the report written? All the findings passed to the write step.

S3
- What does `loom artifact list <name>` print? A header line, then one line per revision, oldest first: number, time in RFC 3339, maker as `<run>/<step>`, digest and why.
- How is `@` in a name read? As a revision only when the text after the last `@` is digits.
- What does the maker column hold? `run` for a step's revision, so S4 adds `person` rows with no schema change.
- How is the reason of a failed launch tested? At `ParseEnvelope`, because no command prints it.
- How does a stand-in step return two contents of `plan.md`? The stand-in for Dagger answers the Nth call from `FUNCTION.N.json`.

S4
- Where does `-m` go? After the name: `edit <name> -m <why>`; flags may also come first.
- How is the value of `EDITOR` split into a program and its arguments? It runs through `sh -c '<EDITOR> "$@"'`, as git does.
- Does an empty saved file make the command fail? Yes, and it adds no revision. An unchanged file succeeds and prints that nothing changed.
- What media type does a person's revision get? `text/plain; charset=utf-8` (A13). Content that is not valid UTF-8 is refused.
- What does `loom artifact list` with no name print? Name, newest number and time, or `no project artifact`.

S5
- What type is `revision` in the bundle? A JSON number.
- Where does a run keep its slots? In the body of the run start record only, with no new table or column.
- Where does `Bundle` read slot content? From the new field `SQLite.Artifacts`, which `OpenSQLite` sets to the `artifacts` folder beside the store.
- What form does the status line take? `slot      <slot>: <artifact>@<revision>, digest <digest>`.
- What does a slot named twice say? The error names the slot.

S6
- What does a slot with `write` bind when the name has only revisions that do not count? The name with no revision, like a new name.
- What does `loom artifact edit` open when no revision counts? An empty file.
- How does the kernel learn which slots a run bound? `NextReady` reads them from the run start record.
- What does an empty slot look like? Revision 0 and an empty digest in the record, empty content in the bundle. The status line reads `<slot>: <name>, no revision yet`.
- What happens to an artifact that names a slot the workflow does not declare? The launch fails with its own reason.
- What do two artifacts in one envelope for the same slot do? They add two revisions, in envelope order.
- Does the edit side of the "counts" rule need a test? One test covers it, from the requirement text; no scenario names it.

S7
- What error does a refusal raise? `ValueError`, whose message starts with `slot recall:` and names the field.
- What if the bundle has no slot `recall`, or the slot has no content? No lessons, and the prompt is the prompt of today.
- Is an empty or blank `text` a lesson? No, it is left out.
- Where does the lessons section go? Right after the `<request>` block of each of the three prompts.

S8
- What do the slot descriptions say? Research: the lessons of earlier runs, a JSON object with a list `lessons`. Stub: the same lessons, which the stub does not use.
- How does the integration test stay off a model? It runs only `loom start` and `loom status`, which ask the module for its topology and launch no step.
- How far do the doc edits go? Only the lines that tasks 8.5 and 8.6 name. Two later lines of `docs/roadmap.md` (line 30 and line 67) still use older words on recall. They are a lead.

## Bugs, fix slices and leads

- No writer fixed a bug or left one. No fix slice was added.
- Lead: `docs/roadmap.md` lines 30 and 67 still name a "recall set" in the older words. No task names them.
- Lead: no `loom` command prints the reason of a failed launch, so the reason that names a slot or a missing why is only tested through `ParseEnvelope` and the journal.

## Disputed tests

- S3, `internal/kernel/loop_test.go`, `researchReplies()`: its `write` reply returned an artifact with no why, so three kernel tests failed once `ParseEnvelope` refused it. Ruling by the spec ("An envelope with an artifact that has no why SHALL NOT count as a valid envelope", and task 3.2): the spec backs the code writer. Correction commit c6fc2e7 gives that artifact a why. The code writer's work was set aside in a stash during the ruling and restored after it.

## Guard tests

- S1 `TestParseTopologyAcceptsNoSlotsBlock`: "A workflow with no slots block starts".
- S2 the five tests of `test_prompts.PromptsAreTheSameAsBefore`: "The change SHALL NOT alter what a model is asked".
- S3 the three kernel tests corrected in c6fc2e7 (`TestARunIsDeliveredThroughItsGate`, `TestTheBundleCarriesOutputsAndTheAnswer`, `TestTheEndRecordHoldsTheConversationAndTheArtifact`): they pass before the code, and they guard that a valid run is still delivered.
- S5 `TestSlotRunWithNoFlagIsCreated`, `TestSlotRunWithNoFilledSlotPrintsNoSlotLine`, `TestSlotRunWithNoSlotGetsNoSlotsField`: "A run with no flag has empty slots" and the scenarios of a run with no filled slot.
- S6 `TestSlotNewNameForASlotWithoutWriteIsRefused`: "A new name for a slot without write is refused".
- S7 `test_an_empty_list_of_lessons_leaves_the_prompt_as_with_no_slot` and `test_lessons_with_no_text_leave_the_prompt_as_with_no_slot`: "A list with no lesson leaves the prompt as it is" and "With no lesson text, the prompt SHALL be the same as with no slot". The S2 prompt guards also guard "An empty slot leaves the prompt as it is".

## Base failures, checkout failures and changed forms

- No base failure.
- Checkout failure before the first slice: `sh scripts/check.sh` failed at "OpenSpec pin" in the new worktree. Cause: the worktree had no `tools/openspec/node_modules`, and the session started at the workspace root, so the SessionStart hook did not put the pinned `openspec` on the PATH. Done: `npm ci --prefix tools/openspec` in the worktree, and each run of the check command put `tools/openspec/node_modules/.bin` first on the PATH, as `.envrc` and the hook do. No tracked file changed for it. With that PATH, the check command passed on the base and at every commit.

## Failed checks

- S3, round 1: the code writer's run of `go test ./internal/kernel` failed on the disputed test above. The code writer stopped. Its work was stashed, the test was corrected in c6fc2e7, the work was restored, and a fresh code writer finished the slice.
- No red check, test-lock check, full test command or check command failed at a commit.

## Stops

- None. The build ran from S1 to S8 in one run.

Project rules: `## Commit rules`, `## Release rules`, `## Text rules` of `AGENTS.md`, with the scopes of `docs/commits.md`.

Check command: `sh scripts/check.sh`, passed before every code commit, with the pinned OpenSpec first on the PATH.

### Answers

None.

## Fix round

The fix round of the verify run of 2026-11-28. Base: main. The verify run found one finding and no failed check. The test command, the check command and the test lock passed. OpenSpec's comparison found no CRITICAL and no WARNING issue.

### Findings

| Finding | Route | Outcome |
| --- | --- | --- |
| The commit 7648ef7 has the title `docs: describe revisions, project artifacts and slots`, with no scope. `docs/commits.md` says that a `docs` commit takes the scope of the doc, or the scope of the code that it documents. | Past commit | The owner answered Keep it as it is. The finding is closed, and the record is under Answers. |

No finding went to Fix or to Test first, so no writer started, and the round changed no code, no test and no spec.

### Questions to the owner

- Does the docs commit of this build stay with a title that has no scope? Options: Keep it as it is (recommended), or Stop. Answer: Keep it as it is. The basis of the recommendation: pull requests are squash-merged, so the title does not reach `main` (`docs/commits.md`).

### Commits of the round

- The commit of this report, `chore(openspec): record the build report of add-project-artifacts`. The round made no other commit.

### Leads

- The empty write slot has two forms. The kernel writes `"revision": 0`, `"digest": ""` and `"content": ""` into the bundle for a slot with `write` that is bound to a name with no revision (`internal/kernel/sqlite.go`, `Bundle`). The lesson reader of `modules/research` takes only a missing `content` as empty, and raises on an empty text (`prompts.py`, `lessons`). Its docstring says that such a slot gives no lesson. No run reaches this today, because the slot `recall` has no `write`. The bundle is a public contract, so the form is cheaper to settle before `add-recall`.
- The tests commits 5bc4520 and 0e3c85a add dispatch lines in `cmd/loom/main.go` and `cmd/loom/artifact.go` beside their compile-only stubs. Whether such a line is part of a compile-only stub is a judgement call.
- The code commits c960ec2, e784b66 and 8c82787 have no body. e784b66 changes `Finish` and `NextReady`.
- Duplicated code: the scan of a revision row (three places), the query for the next number (two places), the parsing of `<name>@<revision>` (two places), and two sources for the artifact folder (`internal/kernel/sqlite.go`, `OpenSQLite`, and `cmd/loom/main.go`).
- `NextReady` reads the whole journal of the run on every tick, to fill the slots of the run.
- `FilledSlot.Empty()` names a filled slot that holds no revision. ADR 0011 calls a slot with no flag empty.
- `docs/roadmap.md` line 30 still says "recall set", as the build report says above.
- `docs/research/loom-v1/feedback-architecture.md` says "the binding in the run record". `GLOSSARY.md` lists "binding" under Avoid for a project artifact. Here the word means the act of binding.

Project rules: `## Written standards` and `## Decision records` of `AGENTS.md` (the code review); `## Commit rules`, `## Release rules` and `## Text rules` of `AGENTS.md` (the commit of this report).

Check command: step 5 of the round made no commit, so no check command ran there. `sh scripts/check.sh` ran before the commit of this report.

### Answers

- Answer: past | 7648ef76bcd978d9501fb7ab592dac99c141544b | keep | docs commit title has no scope | 2026-11-28T20:34Z
