# Build report: add-gate-ui

Base: main

Working branch: `add-gate-ui`, cut from `main` at `afe4e62`.

## Slices and commits

| Slice | Tests commit | Code commit |
|---|---|---|
| S1 The topology takes a list of methods | `12ad97b` test(kernel): cover the list of methods on a gate and an artifact | `19d57ae` feat(kernel): read and check the list of methods in a topology |
| S2 The command line is a method | `ee976a5` test(cli): cover the command line as a method of a gate and an artifact | `6554ac1` feat(cli): refuse the command line where a gate or artifact lacks it |
| S3 The kernel opens a page and takes its result | `6a90dab` test(cli): cover loom open with a fake page and the stand-in page | `7c667ed` feat(cli): add loom open to answer a gate on its page |
| S4 A quote that is not found is kept and marked | `4748916` test(kernel): cover the mark on a page comment whose quote is not found | `6aba9e7` feat(kernel): keep and mark a page comment whose quote is not found |
| S5 A person reviews an artifact of a run on a page | `4aa1752` test(cli): cover loom review of a delivered artifact on a page | `0f90fc6` feat(cli): add loom review to give feedback on an artifact's page |
| S6 The Plannotator module | `de65003` test(plannotator): cover the parser, quote search and checksum pin | `c6152aa` feat(plannotator): add the Plannotator page module |
| S7 The second review | `c532720` test(cli): cover the second review of marked comments | `33af986` feat(cli): hand the next page the marked comments of a run |
| S8 The workflows declare their methods and deliver the plan | `19f6294` test(research): cover the methods and plan.md of the workflows | `97863c8` docs: describe the methods, loom open and loom review; `644db00` feat(research): declare the page methods and deliver plan.md |

S6 adds the scope `plannotator` to `docs/commits.md` in its code commit.

## Assumptions of the writers

S1
- Should a `command` method that names a module, a function, inputs or results be accepted? No, it is refused.
- Should `results` at a gate take keys other than `approve` and `feedback`? No, an unknown key is refused.
- Is an input that is empty or only spaces one input? No, it is refused.
- Must a gate page's input be a declared artifact when the topology is parsed? No. `loom open` checks it.
- A list on any step that is not a gate is refused, not only on an `agent` step.
- The tests also cover four rules that only A14 states: a page with no function, a gate page with no result for `feedback`, `command` listed twice, and an input on an artifact's method.

S2
- Where is `loom answer` refused? In the kernel, inside the transaction of `SQLite.Answer`.
- What is the key of the method in the journal record? `method`.
- What is the error text? `gate <id> does not allow the command line (methods: <kinds>)`.
- A record on a gate that lists no `command` is refused through `loom feedback import` and `loom answer --feedback` too. No test reaches this. The code writer checked it by hand with the stand-in dagger.

S3
- The fake page is the test binary set as `LOOM_DAGGER`, so no Go seam is needed.
- What request makes the stand-in page send its canned result (A24)? `POST /send` on the page's address. The page adds its token and posts to `/result`.
- Does the result `none` end `loom open` with success? Yes, it prints "no answer was given".
- How does the listener answer each post? 200 to the one accepted result, 409 to a later one, 400 to a body that is not JSON, 403 to a wrong token.
- How does a page answer save its method? Through a new `SQLite.AnswerFromPage`, in the same one transaction as `SQLite.Answer`.
- Does a page record need the A15 method check of the shown artifact? No. Only command-line records get that check.
- Which image does the stand-in page use? `python:3-slim`, not pinned by digest.

S4
- Which quote faults give the mark? Every count fault, including a quote that still matches more than once with its prefix and suffix. This follows the requirement text ("does not find exactly once"), which is wider than A18.
- What happens to a page record that arrives with `failed`? The kernel drops the page's value and sets the mark from its own check.
- Where is the refusal of a file record with the mark? In `CheckRecord`, so it also covers the command line and `loom answer --feedback`.
- What does `loom feedback list` print? `failed="<reason>"` on the record's line.

S5
- Where does the page's text go on an artifact review? It is not stored. No record holds it (A9).
- An approve stores the accept first, then the comments, in one append.
- A `feedback` result with no comments stores nothing.
- `loom review` runs on a run in any status, because it changes neither the run nor its journal.
- A wrong token, an unknown result, a refused record and an interrupt behave as in `loom open`, through the shared code.

S6
- The pin: Plannotator v0.28.32, `plannotator-linux-x64`, SHA-256 `1e7864ace095e7849230f27d3df6ec13fa2af21b6e67fda287f22caeebfa09f9`. It comes from the release's own checksum file (https://github.com/backnotprop/plannotator/releases/download/v0.28.32/plannotator-linux-x64.sha256), because the design and the evidence recorded none.
- When Plannotator gives no readable result, the module posts `none` with the reason. Without this, the kernel would wait forever.
- An item that the parser does not know becomes one record on the whole file, so no comment is lost.
- The container image is `python:3.14-slim`, locked by digest in `dagger.lock`. An engine on a platform other than `linux/amd64` gets a clear error.
- The real sample of `host-result.json` is embedded in `test_review.py`. The task text says it is "copied beside the tests".
- The listener post is retried 5 times when the listener cannot be reached.

S7
- A page with no marked comment gets no `--comments` at all.
- After `loom open`, the command to review again is `loom review <run> <artifact>`, because the gate no longer waits.
- What does "named by no later record in `repeats`" mean? Any row of the run that names it.
- Marked comments on an earlier version of an artifact with the same name are handed too.
- The id `[f-N]` is matched anywhere in a comment's text, because the spec says "holds".
- When the post of handed comments fails, the review goes on without them, and the reason goes to stderr.

S8
- `plan.md` gives each angle a `## N. <question>` heading and a `Why:` paragraph.
- A `scope` that fails delivers no `plan.md`.
- The stub module has its own small renderer, because it cannot import the research package.
- No prompt changes: the bundle sent to a model holds outputs and answers, never artifacts.

## Bugs fixed, fix slices and leads

- Bug fixed (S3): the stand-in page did not start, because the `\n` escapes in its server source became real newlines. `PAGE_SERVER` is now a raw string. That code was not committed yet.
- Fix slices: none.
- Lead (S7): a person who types an id with no stored record, such as `[f-999]`, into a comment on a selection makes the kernel refuse the whole result ("repeats names no stored record"). The module does not know the handed ids, so it cannot drop such an id. The seam is `shown_id` in `modules/plannotator/src/plannotator/review.py`.
- Lead (S8): `docs/research/loom-v1/feedback-architecture.md` still says that Plannotator needs an ADR ("open"). ADR 0010 decides it.
- Lead (S3): the stand-in page in `modules/stub` uses `python:3-slim` with no digest pin, so a first run on a new engine needs the network.
- Lead (S7): it is not proven that Plannotator 0.28.32 exports comments from outside as general-feedback items. Assumption 5 of the S7 test writer rests on reading the source. Check this by hand at the result gate.

## Disputed tests

None.

## Guard tests

- S1 `TestParseTopologyAcceptsAGateWithNoMethods` guards "A gate with no list still starts".
- S2 `TestMethodsGateWithNoListTakesAnAnswerFromTheCommandLine` guards "A gate with no list takes an answer from the command line".
- S2 `TestMethodsArtifactWithNoListTakesACommentFromTheCommandLine` guards "An artifact with no list takes a comment from the command line".
- S4 `TestFeedbackListShowsACommentWithNoMarkAsBefore` guards "A record with no mark is listed as before".
- S7 `TestReviewRepairedCommentNamesTheFirstOne` guards "A repaired comment names the first one". The S5 kernel already stored a page record's `repeats`.
- S7 `TestReviewPageWithNoMarkedCommentIsHandedNone` guards "A page with no marked comment is handed none".

## Base failures

None.

## Failed checks

None. Every red check, test lock, test command and check command passed on its first round.

## Stops

- One slip in the session, with no stop: the S1 tests commit `12ad97b` was first made on local `main`. The session had started on `docs/add-gate-ui-plan`, but the checkout was on `main` when the commit ran. Nothing was pushed. The session created the branch `add-gate-ui` at that commit and set local `main` back to `origin/main` (`afe4e62`). Every later commit is on `add-gate-ui`.
- No other stop.

## Commit skill lines

Project rules: `## Commit rules`, `## Release rules`, `## Text rules` of `AGENTS.md`, with the scopes of `docs/commits.md`.

Check command: `sh scripts/check.sh`, passed at every code commit and at the docs commit.

## Not run by this build

- No model run, no `loom` run of the research workflow, and no eval script.
- The S6 code writer started the real Plannotator page once on the local engine, with a callback that led nowhere. That run downloaded the pinned binary from GitHub. It called no model.

## Fix round

Base: main

The first verify run found six findings. The owner answered each one.

| Finding | Route | Outcome |
|---|---|---|
| The commit `97863c8` `docs: describe the methods, loom open and loom review` has no scope (`docs/commits.md`) | Past commit | The owner kept it as it is. Record below. |
| The Plannotator module hands in `none` when it cannot read Plannotator's result (unasked work) | Owner, then Test first | Kept. A scenario is in the spec, and the tests are guards. |
| The parser turns an item of an unknown type into a comment on the whole file (unasked work) | Owner, then Test first | Kept. A scenario is in the spec, and the test is a guard. |
| The review goes on when the marked comments cannot be posted (unasked work) | Owner, then Test first | Kept. A scenario is in the spec, and the test is a guard. |
| The listener answers 405, 400 and 409 (unasked work) | Owner, then Test first | Kept. Three scenarios are in the spec. The 405 and 400 tests are guards. The 409 test was red: the listener took a second result with 200. The fix is `319f3ad`. |
| `ParseTopology` refuses three more malformed lists (unasked work) | Owner, then Test first | Kept. Three scenarios are in the spec, and the tests are guards. |

### Commits

- `e291bbf` test(plannotator): cover no result, unknown items and failed posts. This commit holds the spec edits.
- `53c0e0a` test(kernel): cover the listener refusals and three topology checks
- `319f3ad` fix(kernel): refuse a second result of a page

### Checks

- Red check: nine guard tests passed and failed their break check on an assertion. `TestOpenSecondResultIsRefused` was red on its assertion: 200, want 409.
- Test lock against `53c0e0a`: no test file differs.
- Test command: passed. Check command: passed.

### Bugs

- Fixed: the listener refused a second result only while the first one waited in its channel (`internal/kernel/page.go`). The repro is `TestOpenSecondResultIsRefused`.
- Left: none.

### Leads

- Duplicated code:
  - the page sequence of `cmd/loom/open.go` and `cmd/loom/review.go`;
  - the error "does not allow %s (methods: %s)", built in five places;
  - `render_plan`, in both `modules/stub` and `modules/research`;
  - the callback wiring of `Stub.page` and `Plannotator.annotate`.
- The bool flag of `checkedRow`, and the arithmetic for the record number in `cmd/loom/review.go`.
- A method kind is a bare string. `handedComments` rebuilds a record from a row.
- The commits `33af986`, `644db00` and `c532720` span more than one scope.

### Commit skill lines

Project rules: `## Commit rules`, `## Release rules`, `## Text rules` of `AGENTS.md`, with the scopes of `docs/commits.md`.

Check command: `sh scripts/check.sh`, passed at `319f3ad`. Not run before the two tests commits.

### Answers

- Answer: past | 97863c82f7353f0a7ee247832aeb9e0d36ea3437 | keep | docs commit title has no scope | 2026-11-28T09:50Z

## Fix round

Base: main

The second verify run found two findings. The owner answered each one.

| Finding | Route | Outcome |
|---|---|---|
| The Plannotator page sends the post of its result again, up to five tries, when the listener is not reached (unasked work, `modules/plannotator/src/plannotator/serve.py`) | Owner, then Test first | Kept. A requirement with two scenarios is in the spec, and the tests are guards. No code changed. |
| The commit `e291bbf` is typed `test` and also edits three delta specs (AGENTS.md, Release rules, `test`) | Past commit | The owner kept it as it is. Record below. |

The fix round of the flow puts each spec edit in the round's first commit. In the first fix round that was the tests commit, which caused the second finding. This round commits its spec edit on its own, before the tests commit.

### Commits

- `789463f` docs(openspec): state the retry of the plannotator result post. This commit holds the spec edit.
- `f32ac81` test(plannotator): cover the retry of the result post

### Checks

- Red check: three guard tests passed and failed their break check on an assertion. Breaks: one try in place of five, a retry after a 409, six tries, and a wait that does not grow.
- Test lock: the round has no code writer, and no test file differs from `f32ac81`.
- Test command: passed. Check command: passed at `789463f`. Not run before the tests commit.

### Guard tests

- `test_a_result_that_does_not_reach_the_listener_at_once_is_sent_again` guards "A result that does not reach the listener at once is sent again".
- `test_a_result_that_the_listener_refuses_is_not_sent_again` guards "A result that the listener refuses is not sent again".
- `test_a_listener_that_is_never_reached_gets_five_tries_with_longer_waits` guards the requirement text "up to five tries in all, with a longer wait before each new try".

### Bugs

- Fixed: none.
- Left: none.

### Leads

- Duplicated code: `pageResults` in `internal/kernel/topology.go` repeats `PageApprove` and `PageFeedback`. The refusal "does not allow ... (methods: ...)" is built in four or five places. `open` and `review` share one page sequence. `render_plan` is in both `modules/stub` and `modules/research`.
- The bool flag of `checkedRow`. A method kind and a page result are bare strings.
- The commits `7c667ed`, `33af986` and `644db00` span more than one scope.
- About 23 code comments cite assumption ids of `design.md`, such as A16. After the archive, these ids point into the archive folder.
- The stand-in page of `modules/stub` uses the image `python:3-slim`, with no pinned version.

### Commit skill lines

Project rules: `## Commit rules`, `## Release rules`, `## Text rules` of `AGENTS.md`, with the scopes of `docs/commits.md`.

Check command: `sh scripts/check.sh`, passed at `789463f`. Not run before the tests commit.

### Answers

- Answer: past | e291bbfb54a960ce26bc49445198bb4770fa8364 | keep | test commit also edits three delta specs | 2026-11-28T10:26Z
