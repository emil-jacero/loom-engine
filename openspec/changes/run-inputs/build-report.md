# Build report of run-inputs

Base: main (at `1d88c47` on GitHub)

The build ran on 2026-12-22 in a worktree of its own, on the branch `run-inputs`, with each finished step pushed to pull request 34.

## Slices

- **S1, the question and the prompt are artifacts of the run:** `593fd18` test(cli): cover the question and the prompt as artifacts of a run; `a2846a4` feat(cli)!: make the question and the prompt artifacts of a run.
- **S2, the snapshot is an artifact of the run:** `2b86760` test(cli): cover the snapshot as an artifact of a run; `a202873` feat(cli): make the snapshot an artifact of a run.
- **Docs pass:** `c1f0aab` docs(kernel): say that a start writes artifacts too.

## Checks

- Set-up: the test command and the check command passed before the first slice.
- Red check: 21 tests of S1 and 7 of S2 were red, each because the behaviour was missing. No round was repeated.
- Break check: nine breaks in S1 and two in S2, one or more for each test of the two critical requirements. Each was red.
- Test lock: no test file changed after its tests commit.
- The whole suite passed after each slice without cached results, and again after the docs commit.
- By hand, with the built program: a start with a question and a prompt, its list, the text of the question and the facts of the prompt.

## Guard tests

S1, seven tests: a run with no prompt has no such artifact; a refused start adds nothing (two tests), also when its row or its start record cannot be written; the steps get the same bundle; a name that only looks like one of the three is free; an artifact through a memory may have the name; a run with no artifact, whose text is new. S2, two tests: a run with no snapshot has no such artifact, and a start that cannot write its run adds no snapshot. Each was shown red under a break, apart from the test of a run with no artifact in the first trial; the code writer then broke it on its own.

## Tests of before that changed

Six tests of `loom artifact list --run` expected a list without the question. The new spec says that the list holds each revision that the run took in at its start.

## Assumptions

- **What does the why of each artifact say?** "The question of the run, as the person gave it.", the same for the prompt, and "The snapshot of the run, frozen to learn from the workflow <name>."
- **Does an empty question get an artifact?** Yes. `loom start` takes an empty question today.
- **What does the list show for an old run whose step returned an artifact named `question`?** The read of what a run took in counts only revisions made by a person, so that one stays a line with `out`.
- **What happens to a stored text when the run cannot be created?** The file stays in the artifact folder. No run names it.
- **Where is the unchanged bundle tested?** In `cmd/loom`, through `loom serve` with the stand-in for dagger, and not in `internal/kernel` as the task says.
- **Do the docs name the limit of feedback?** Yes: feedback stays on what a step returned, as `decisions.md` says.

## Bugs, fix slices and leads

No bug was fixed and no fix slice was added. The code that writes a revision stood twice in `internal/kernel/sqlite.go`. It stands once now, which settles a lead of an earlier change.

Leads:

- A question that is no valid UTF-8 is taken, although such a prompt is refused. The artifact keeps the bytes, and the input of the run holds changed ones. The change did not bring this.
- The message of `loom artifact edit` for an artifact of a run says that a run writes its own artifacts. That is loose for the three new ones.
- `docs/architecture.md` calls the kernel loop the only writer of the artifact directory. That was not true before this change either.

## Disputed tests

None.

## Stops

None.

## Departures

None. No writer departed from a choice in `decisions.md`.

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `sh scripts/check.sh`, exit 0 at each code commit and docs commit. The first plan commit, `f19003a`, was made before the check command had run, because the session gave the runner a stage name that it does not know. The check passed on the next commit, `04ac010`.

## Fix round

Round 1, after pass 1 of verify (full, `1d88c47..42c2452`), which had 5 findings, all in docs. No finding was in the code or the tests, and no question went to the owner.

| Finding | What it said | Outcome |
| --- | --- | --- |
| F9 | `docs/program-design.md` said that what a run takes in has no column in the table `runs`, but the question and the prompt have one | Fixed: the sentence is gone |
| F11 | The same doc said when the revisions are written, which is behaviour | Fixed: it holds structure only |
| F12 | Two sentences were too long | Fixed, and three more that the change had made longer |
| F13 | The decisions of the milestone used a word that the glossary avoids for the journal | Fixed |
| F14 | Three decisions stood in the file of the milestone and in the change | Fixed: they stand in the change only |

The session corrected one more thing: its brief for the docs writer named the conversations with the model as no artifact. That is open for the fourth change, so the text does not say it.

- `132b909` docs(kernel): keep behaviour and doubled decisions out of the docs

The whole suite and the check command passed. The leads of pass 1 stand in the debt log as D215 to D223. The change settles the older entry D159, the insert of a revision that was written twice.

## Fix round 2

Round 2, after pass 2 of verify (full, `1d88c47..3d77d24`), which had 1 finding. No finding was in the code or the tests, and no question went to the owner.

| Finding | What it said | Outcome |
| --- | --- | --- |
| F17 | The spec `feedback-records` said that an accept is taken on every artifact of a run. The question, the prompt and the snapshot are artifacts of a run now, and feedback on them is refused | Fixed: the change modifies that requirement, and adds one that states the refusal |

The search of the specs in the Idea phase missed that sentence. The refusal itself stood in `decisions.md` already, and no code changed.

One test was added, a guard: a comment and an accept on each of the three artifacts. It passed before and after, and failed under two breaks in a scratch copy. In the first, feedback found what the run took in. In the second, a refused record was stored.

Two limits of the test: it does not try a rating, a correction or an import, which use the same lookup, and it does not name an artifact by its digest.

- `0740836` test(cli): cover that feedback stays on what a step returned

The whole suite and the check command passed. The leads of pass 2 stand in the debt log as D224 to D226.

## Fix round 3

Round 3, after pass 3 of verify (scoped, `3d77d24..03eada4`), which had 1 finding, in a doc. No question went to the owner.

| Finding | What it said | Outcome |
| --- | --- | --- |
| F20 | The page of the milestone listed two of the three specs that the change touches. Round 2 had added the third | Fixed: the line names `feedback-records` too |

The docs writer also changed a sentence of `docs/loom-v1/feedback.md`. The session took that back, because the page is a design proposal of 2026-11-17 and not a description of what Loom does today.

The notes of pass 3 say that the change adds 42 tests. It adds 33. The session counted them again: each has its scenario and its `Fails when:` line, and no two share one.

- `58a708b` docs(kernel): name the third spec that run-inputs changes

The whole suite and the check command passed. The one item outside the change stands in the debt log as D227.
