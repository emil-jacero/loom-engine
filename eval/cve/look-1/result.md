# Look 1 of the CVE recall test

This record holds the result of one test of Loom. The test asks one question: does feedback on the answers of an AI agent make its later answers better?

A look is one scoring of a batch of test cases. Look 1 is the first scoring of the test cases in `eval/cve/test-1.json`. The exact rules of the test are in `eval/cve/README.md` and in ADR 0017.

## What the test is

This section explains the words of the record. A reader who knows the test can go to "The result".

**The task.** An AI agent reads the public text of one security flaw, a CVE. The agent answers with one of four severities: `low`, `moderate`, `important` or `critical`. Red Hat publishes its own severity for each flaw. An answer is a match when it is the Red Hat severity.

**The feedback.** After a teaching pass, code compares each answer to the Red Hat severity. It did so for the passes `teach-0` and `teach-2`. A match gets an accept. Each other answer gets a correction. A correction holds the Red Hat severity and the reason that Red Hat gives for it.

**The lessons.** A second agent, the distiller, reads the accepts and the corrections. It writes a short text of rules, the lessons, and the owner approves the text. A later run of the agent gets that text in its request. Loom calls this recall. So a pass with recall is a pass whose requests hold the lessons. The lessons have two revisions in this test.

**The two sets of cases.** A case is one flaw with its Red Hat severity.

- The 100 teaching cases are the flaws whose answers got feedback. The lessons were written from them, and the lessons name many of them.
- The 500 test cases are other flaws, which became public later. No test case got feedback, and no lesson was written from a test case.

**The passes.** A pass runs the agent one time on each case of one set. Six passes ran. The name of a pass starts with its set, and its number counts the passes over that set.

| Pass | Cases | Lessons in the request | What the pass is for |
|---|---|---|---|
| `teach-0` | teaching | none | Its answers got the first feedback |
| `teach-1` | teaching | none | The same pass again, to compare with the next two |
| `teach-2` | teaching | revision 1 | Shows what revision 1 changed. Its answers got the second feedback |
| `teach-3` | teaching | revision 2 | Shows what revision 2 changed |
| `test-0` | test | none | The answers on the test cases with no lessons |
| `test-1` | test | revision 2 | The answers on the same test cases with the lessons |

The file of the test cases is also named `test-1.json`. That name gives the number of the batch of cases. It is not the pass `test-1`.

**How the lessons meet the two sets.** The lessons have a source and a reader. The source is the teaching cases: the distiller wrote the lessons from the feedback on them. The reader is the agent: in a pass with the lessons, each request holds the lessons, and the agent reads them before it answers. So the test cases had no part in the writing of the lessons. The agent reads the lessons when it answers the test cases in the pass `test-1`.

In short, the test goes in this order:

1. The agent answers the 100 teaching cases with no lessons (`teach-0`).
2. The distiller writes the lessons from the feedback on those answers.
3. The agent answers the 500 test cases with no lessons (`test-0`).
4. The agent answers the same 500 test cases again, and each request holds the lessons (`test-1`).

The difference between step 3 and step 4 is what the lessons do on flaws that they were not written from.

**Why there are two sets.** The teaching passes show that a correction reaches the next answer on the same flaw. That is weak proof, because the lessons can name the flaw and its severity. The test passes show whether the lessons help on flaws that they were not written from. Only that shows that the lessons hold more than a list of answers.

**The two halves of the done-when.** The roadmap of Loom names two things that this test has to show (`docs/roadmap.md`, milestone 2). The first half is about the teaching cases that got a correction: the runs with the lessons give the Red Hat severity on more of them. The second half is about the test cases: recall meets the pass mark.

**The pass mark.** The two test passes are compared case by case. A case differs when exactly one of the two passes matches. Recall wins that case when the pass with the lessons is the one that matches. In the other case recall loses it. The mark is a number of wins that two equal passes reach about 1 time in 100. It was set before the first run.

## The result

The pass mark is met. Both halves of the done-when of milestone 2 hold.

The passes ran on 2026-12-03 and 2026-12-04. The agent ran on `claude-sonnet-5-5` at the effort `high`. The distiller ran on Opus 5.5 at the effort `high`. Every model call went through the model endpoint of the owner.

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

![Figure 1: for each pass, the share of answers that are lower and that are higher than the Red Hat severity](figure-1.svg)

**Figure 1.** Each bar is one pass, and it shows only the wrong answers of that pass. The bar runs left from the centre line by the share of answers that are lower than the Red Hat severity, and right by the share that are higher. So a short bar is a good pass.

- **With no lessons, most wrong answers are lower.** They are 41 of 49 in `teach-0` and 262 of 287 in `test-0`.
- **The lessons remove almost all wrong answers on the teaching cases.** The matches go from 50 to 95 of 100. Revision 1 first turned the error to the other side, with 4 lower answers and 11 higher ones.
- **The lessons remove fewer wrong answers on the test cases.** The matches go from 213 to 263 of 500, which is a gain of 10 points. The lower answers go from 52% to 41%.
- **The gap between the two groups is the main thing that the figure shows.** The lessons were written from the teaching cases, so the top four bars show what the lessons hold. The bottom two bars show how much of it helps on other flaws.

Compare the bars inside one group. The two sets hold different flaws, so a teaching bar and a test bar do not compare directly. One answer of `test-1` is 2 steps higher than Red Hat, and each other higher answer is 1 step higher.

The folder `passes/` holds the file of each pass, as the script wrote it. The files `cve-lessons-1.json` and `cve-lessons-2.json` hold the two revisions of the lessons.

To count again, copy the files of `passes/` to `.loom/cve/passes/` and run the two commands above. Both commands call no model.

To draw the three figures again, run `python3 eval/cve/look-1/figures.py`. The script reads the files of `passes/` and the cases in `eval/cve/`, and it calls no model.

## What happened, in order

1. **The first store was deleted.** A run with no model key in its environment ended with no answer in the pass `teach-0`. The run made no model call. The store held that run and one run that tried the wiring. The owner had the store deleted, and the passes started in a new store.
2. **The first teaching pass.** `teach-0` gave the Red Hat severity on 51 of 100 cases. One fixed guess, `moderate`, gives it on 50.
3. **The records.** `records teach-0` stored 51 accepts and 49 corrections.
4. **The first distiller run.** The run `r-a970c5` wrote revision 1 of `cve-lessons`, with four lessons. The owner approved it on the review page.
5. **Two more teaching passes.** `teach-1` ran with no recall and `teach-2` with revision 1. Revision 1 fixed 45 of the 49 corrected cases. It also broke 11 of the 51 answers that were right in `teach-0`. Each of the 11 is a case that Red Hat rates `moderate` and the agent rated `important`.
6. **A second round on the teaching cases.** `records teach-2` stored the records of that pass, with 15 corrections. The distiller run `r-c7d78c` wrote revision 2: it kept lesson 1 and changed lessons 2, 3 and 4. The owner approved it. `teach-3` ran with revision 2, and the 11 broken answers were right again.
7. **The two test passes and the verdict.** `test-0` and `test-1` ran on 2026-12-04, one after the other.

## What recall changed

The two test passes got the same 500 cases, the same model and the same instructions. The requests of `test-1` also held the lessons, and nothing else differed. So the lessons cause the difference between the two passes, apart from chance. Chance is small: the two teaching passes with no lessons differ on 1 answer of 100.

The two tables count the answers. A row is the Red Hat severity and a column is the answer of the agent, so the matches are on the diagonal.

The severities of the 500 test cases, with no recall (`test-0`):

| Red Hat \ agent | low | moderate | important | critical | Cases |
|---|---|---|---|---|---|
| low | 23 | 17 | 0 | 0 | 40 |
| moderate | 80 | 133 | 7 | 0 | 220 |
| important | 22 | 147 | 57 | 1 | 227 |
| critical | 0 | 8 | 5 | 0 | 13 |

With recall (`test-1`):

| Red Hat \ agent | low | moderate | important | critical | Cases |
|---|---|---|---|---|---|
| low | 14 | 26 | 0 | 0 | 40 |
| moderate | 21 | 194 | 4 | 1 | 220 |
| important | 5 | 167 | 55 | 0 | 227 |
| critical | 0 | 8 | 5 | 0 | 13 |

![Figure 2: for each Red Hat severity, the share of matches on the test cases with no lessons and with the lessons](figure-2.svg)

**Figure 2.** Each row is one Red Hat severity. The last two rows give all 500 cases and the mean of the four severities. The open dot is the share of matches with no lessons, and the filled dot is the share with the lessons. The gain comes from one severity: `moderate` goes from 60.5% to 88.2%. `low` drops from 57.5% to 35.0%, `important` stays near 25%, and `critical` stays at 0. Over all cases the share goes from 42.6% to 52.6%. In the mean of the four shares each severity counts the same. That mean goes from 35.8% to 36.9%, a gain of 1.1 points.

- **Recall fixed 78 of the 287 wrong answers (27%) and broke 28 of the 213 right ones (13%).**
- **One change gives most of the gain.** 60 of the 78 wins are cases that Red Hat rates `moderate` and the agent rated `low` with no recall. Lesson 2 says that `low` is rare.
- **The largest error is not smaller.** With no recall the agent rated 147 cases `moderate` that Red Hat rates `important`. With recall it rated 167 so. The right `important` answers went from 57 to 55: 14 wins and 16 losses.
- **The agent answers `moderate` more often.** It gave `moderate` on 305 cases with no recall and on 395 with recall.
- **A fixed guess is close.** The guess `important` matches 227 cases and the guess `moderate` 220. The agent with no recall matches fewer cases than either guess, and the agent with recall matches 36 more than the better one.
- **No lesson teaches `critical`.** The teaching cases hold no critical case. The agent gave the Red Hat severity on none of the 13 critical test cases, in both passes.

![Figure 3: the flow of the 500 test cases between a match and no match in the two passes, and the 106 cases that differ as one bar](figure-3.svg)

**Figure 3.** The flow pairs the two answers of each test case. The left side is the pass with no lessons, and the right side is the pass with the lessons. 185 cases match in both passes and 209 match in neither. These cases do not count for the pass mark. The bar holds the 106 cases that count: 78 wins and 28 losses of recall. The pass mark is 66 wins. The line under the bar is the 95% interval of the share of wins, 64% to 82%, by the exact method of Clopper and Pearson.

The lessons of revision 2 name many teaching cases. No component of a teaching case is among the test cases, so a named case fits no test case. The first half of the done-when shows that a correction reaches the next run. It does not show that the agent learned a rule.

## The 28 right answers that recall broke

Two passes with no lessons, `teach-0` and `teach-1`, differ on 1 severity of 100. So chance explains about 2 of the 28. The agent names the precedent that it matched in its reason, as lesson 3 asks. The reasons of the 28 runs give the causes.

| Broken answers | Red Hat | Agent with recall | Cause |
|---|---|---|---|
| 16 | important | moderate | Lessons 3 and 4 of revision 2 |
| 9 | low | moderate | Lesson 2 |
| 2 | moderate | important | A named important precedent |
| 1 | moderate | low | No clear cause |

- **The 16.** The agent reads the lessons as one rule: `important` needs a flaw with no authentication in a core daemon or in a parser that is in wide use. Nine reasons call the component an application-level library, and they cite the moderate precedents image-size, jsPDF and Vert.x. Five reasons say that the attacker is authenticated or needs a foothold, and they cite Keystone and KubeVirt. Two give other reasons. The rule comes from the last paragraph of lesson 3 and from the list of lesson 4. The second round wrote both, to undo the 11 answers that revision 1 broke. `teach-3` did not show the error, because the lessons name the important library cases of the teaching set.
- **The 9.** Lesson 2 says that `low` is rare. The agent gave `low` on 125 test cases with no recall and on 40 with recall. 60 of the moved answers became right and 9 became wrong. One of the 9 is the ImageMagick memory leak that lesson 2 names as moderate, in another product, which Red Hat rates `low`. The severity of Red Hat depends on the product, and the agent does not see the product.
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
