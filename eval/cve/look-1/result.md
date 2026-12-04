# Look 1 of the CVE recall test

Look 1 is the first scoring of the test cases in `eval/cve/test-1.json`. The rules of the experiment are in `eval/cve/README.md` and in ADR 0017.

## The result

The pass mark is met. Both halves of the done-when of milestone 2 hold.

The passes ran on 2026-12-03 and 2026-12-04. The role ran on `claude-sonnet-5-5` at the effort `high`. The distiller ran on Opus 5.5 at the effort `high`. Every model call went through the model endpoint of the owner.

The second half, counted by `python3 eval/cve.py verdict test-0 test-1`:

    213 of 500 matches with no recall (test-0)
    263 of 500 matches with recall (test-1, slot recall=cve-lessons@2)
    106 cases differ: 78 wins and 28 losses of recall
    66 wins are needed of 106 differing cases
    the pass mark is met: recall wins 78 of 106

Two equal passes reach 78 wins of 106 about 6 times in 10 million.

The first half, counted by `python3 eval/cve.py corrected teach-0 teach-1 teach-3`:

    49 corrected cases: the first pass teach-0 gave another severity than Red Hat
    0 of 49 with no recall (teach-1) give the Red Hat severity
    47 of 49 with recall (teach-3, slot recall=cve-lessons@2) give the Red Hat severity
    the first half of the done-when holds: recall gives the Red Hat severity on more corrected cases

The same count with `teach-2`, which ran with revision 1 of the lessons, gives 45 of 49.

## The passes

| Pass | Set | Lessons | Matches | No answer | Lower than Red Hat | Higher than Red Hat |
|---|---|---|---|---|---|---|
| `teach-0` | `teach` | none | 51 of 100 | 0 | 41 | 8 |
| `teach-1` | `teach` | none | 50 of 100 | 0 | 42 | 8 |
| `teach-2` | `teach` | `cve-lessons@1` | 85 of 100 | 0 | 4 | 11 |
| `teach-3` | `teach` | `cve-lessons@2` | 95 of 100 | 2 | 2 | 1 |
| `test-0` | `test-1` | none | 213 of 500 | 0 | 262 | 25 |
| `test-1` | `test-1` | `cve-lessons@2` | 263 of 500 | 0 | 206 | 31 |

The folder `passes/` holds the file of each pass, as the script wrote it. The files `cve-lessons-1.json` and `cve-lessons-2.json` hold the two revisions of the lessons.

To count again, copy the files of `passes/` to `.loom/cve/passes/` and run the two commands above. Both commands call no model.

## What happened, in order

1. **The first store was deleted.** A run with no model key in its environment ended with no answer in the pass `teach-0`. The run made no model call. The store held that run and one run that tried the wiring. The owner had the store deleted, and the passes started in a new store.
2. **The first teaching pass.** `teach-0` gave the Red Hat severity on 51 of 100 cases. One fixed guess, `moderate`, gives it on 50.
3. **The records.** `records teach-0` stored 51 accepts and 49 corrections.
4. **The first distiller run.** The run `r-a970c5` wrote revision 1 of `cve-lessons`, with four lessons. The owner approved it on the review page.
5. **Two more teaching passes.** `teach-1` ran with no recall and `teach-2` with revision 1. Revision 1 fixed 45 of the 49 corrected cases. It also broke 11 of the 51 answers that were right in `teach-0`. Each of the 11 is a case that Red Hat rates `moderate` and the role rated `important`.
6. **A second round on the teaching cases.** `records teach-2` stored the records of that pass, with 15 corrections. The distiller run `r-c7d78c` wrote revision 2: it kept lesson 1 and changed lessons 2, 3 and 4. The owner approved it. `teach-3` ran with revision 2, and the 11 broken answers were right again.
7. **The two test passes and the verdict.** `test-0` and `test-1` ran on 2026-12-04, one after the other.

## What recall changed

The severities of the 500 test cases, with no recall (`test-0`):

| Red Hat \ role | low | moderate | important | critical | Cases |
|---|---|---|---|---|---|
| low | 23 | 17 | 0 | 0 | 40 |
| moderate | 80 | 133 | 7 | 0 | 220 |
| important | 22 | 147 | 57 | 1 | 227 |
| critical | 0 | 8 | 5 | 0 | 13 |

With recall (`test-1`):

| Red Hat \ role | low | moderate | important | critical | Cases |
|---|---|---|---|---|---|
| low | 14 | 26 | 0 | 0 | 40 |
| moderate | 21 | 194 | 4 | 1 | 220 |
| important | 5 | 167 | 55 | 0 | 227 |
| critical | 0 | 8 | 5 | 0 | 13 |

- **Recall fixed 78 of the 287 wrong answers (27%) and broke 28 of the 213 right ones (13%).**
- **One change gives most of the gain.** 60 of the 78 wins are cases that Red Hat rates `moderate` and the role rated `low` with no recall. Lesson 2 says that `low` is rare.
- **The largest error is not smaller.** With no recall the role rated 147 cases `moderate` that Red Hat rates `important`. With recall it rated 167 so. The right `important` answers went from 57 to 55: 14 wins and 16 losses.
- **The role answers `moderate` more often.** It gave `moderate` on 305 cases with no recall and on 395 with recall.
- **A fixed guess is close.** The guess `important` matches 227 cases and the guess `moderate` 220. The role with no recall matches fewer cases than either guess, and the role with recall matches 36 more than the better one.
- **No lesson teaches `critical`.** The teaching cases hold no critical case. The role gave the Red Hat severity on none of the 13 critical test cases, in both passes.

The lessons of revision 2 name many teaching cases. No component of a teaching case is among the test cases, so a named case fits no test case. The first half of the done-when shows that a correction reaches the next run. It does not show that the role learned a rule.

## The 28 right answers that recall broke

Two passes with no lessons, `teach-0` and `teach-1`, differ on 1 severity of 100. So chance explains about 2 of the 28. The role names the precedent that it matched in its reason, as lesson 3 asks. The reasons of the 28 runs give the causes.

| Broken answers | Red Hat | Role with recall | Cause |
|---|---|---|---|
| 16 | important | moderate | Lessons 3 and 4 of revision 2 |
| 9 | low | moderate | Lesson 2 |
| 2 | moderate | important | A named important precedent |
| 1 | moderate | low | No clear cause |

- **The 16.** The role reads the lessons as one rule: `important` needs a flaw with no authentication in a core daemon or in a parser that is in wide use. Nine reasons call the component an application-level library, and they cite the moderate precedents image-size, jsPDF and Vert.x. Five reasons say that the attacker is authenticated or needs a foothold, and they cite Keystone and KubeVirt. Two give other reasons. The rule comes from the last paragraph of lesson 3 and from the list of lesson 4. The second round wrote both, to undo the 11 answers that revision 1 broke. `teach-3` did not show the error, because the lessons name the important library cases of the teaching set.
- **The 9.** Lesson 2 says that `low` is rare. The role gave `low` on 125 test cases with no recall and on 40 with recall. 60 of the moved answers became right and 9 became wrong. One of the 9 is the ImageMagick memory leak that lesson 2 names as moderate, in another product, which Red Hat rates `low`. The severity of Red Hat depends on the product, and the role does not see the product.
- **The 2.** Both reasons match the precedent of one request with no authentication that ends a server process.

The lessons changed 128 of the 500 answers: 78 became right, 28 became wrong and 22 stayed wrong.

Each distiller run corrected for the newest corrections. Revision 1 moved moderate answers to `important`. Revision 2 moves important answers to `moderate`, on cases that it does not name. The distiller does not see how often Red Hat gives each severity.

This section rests on single test cases. A person who writes or approves lessons for a later look on `test-1.json` keeps these cases out of the lessons.

## What differs from the steps of the README

- **The second round is not a step of the README.** Step 4 names one distiller run. The second round touched no test case, and it ended before the first test pass.
- **The test passes ran with revision 2, and `teach-2` ran with revision 1.** The first half of the done-when is counted with `teach-3`, at the revision of the test passes.
- **Two runs of `teach-3` gave no answer.** They were the first two runs of the pass. The model endpoint answered `401 authentication_error` to both, and to no later run. Both count as no match. Both are corrected cases. Each of the 47 other corrected cases got the Red Hat severity.
- **A warm-up run came before each test pass.** One run on the teaching case `CVE-2026-2791` came first, under the labels `warm-a-1` and `warm-b-1`. A test pass started only after its warm-up run was delivered. No warm-up run has a feedback record.
- **Step 4 needed more commands than the README names.** After `loom start`, `loom serve --drain` ran the distiller with the model key. The owner answered the gate `review` of each distiller run. `loom open <run>` opens the page of the gate. The name of the project artifact is `cve-lessons`.

## The kernel changed between the two test passes

`main` moved from `2e9decb` to `b87bf3b` by a pull, one second after the first run of `test-0` started. The script builds the kernel at the start of each pass. So `test-1` ran on a kernel built from `b87bf3b`.

Three checks on the journal show that the model saw the same request in both passes, except for the lessons:

- The warm-up runs `warm-a-1` and `warm-b-1` are the same case with no lessons, before and after the pull. Their model, system prompt, tool list and user message are equal.
- In each of the 500 pairs of test runs, the model, the system prompt and the tool list are equal. The user message with recall is the user message with no recall plus one block of 7,563 characters. The block is the same in all 500 runs, and it holds the text of the four lessons of revision 2.
- All 1,400 runs of the six passes have one module digest, `73e006ca5243cbecb2365456308e0ed8ac2508a4d0b260ecc14651b18c98ba5e`.

## After this look

A change to recall makes the next scoring of `test-1.json` look 2, and the owner then calls for a new batch. The store of the passes is `.loom/cve`. It is not in the repo.
