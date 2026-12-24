# Look 1 of the test of lessons

**The test passes: all five marks are met.** The owner set the marks on 2026-12-23, and the run was made on 2026-12-24. The design is in [`lesson-test.md`](../lesson-test.md), and every number is in [`numbers.json`](numbers.json).

Loom's lessons help when the feedback is poor, and they beat the two simpler ways by far. There is one weak spot: when the person sees only the offers that the agent wants to make, the lessons were no better than a plain list of all reviews, and in one company they hardly helped.

## The result

Each cell is the share of 1,000 test answers that are right, 250 for each of four companies.

| Feedback | Nothing | Search | All reviews | **Lessons** | Rules |
| --- | --- | --- | --- | --- | --- |
| Full | 31.6% | 56.7% | 71.9% | **85.9%** | 82.5% |
| Sparse | 31.6% | 50.1% | 63.0% | **78.7%** | 82.5% |
| Noisy | 31.6% | 51.3% | 65.5% | **85.9%** | 82.5% |
| One-sided | 31.6% | 49.3% | 59.2% | **60.5%** | 82.5% |
| Changing | 33.1% | 53.8% | 64.0% | **88.2%** | 84.5% |

| Question | Mark | Result | Met |
| --- | --- | --- | --- |
| 1. Do lessons help when the feedback is poor? | A third of the gap in each kind, and ahead of Nothing in all four companies | Full 107%, Sparse 93%, Noisy 107%, One-sided 57%, Changing 107%. Ahead in all four companies in each kind | yes |
| 2. Are lessons better than the simple ways? | At least 16 of 20 learners against each | 18 of 20 against All reviews, 20 of 20 against Search, no ties | yes |
| 3. Do lessons overcome a habit? | At least half as many right as Rules | 1,689 of 2,452 right, Rules 1,936, Nothing 204. That is 87% of Rules | yes |
| 4. Do lessons follow a change? | At least half as many right as Rules on changed notices. At most 5 points lost on the others | 168 of 191 changed notices, Rules 158. On the 809 others 701 before the change and 714 after | yes |
| 5. Do lessons keep errors out? | Three quarters of the gain with Full | The whole gain: 543 more right than Nothing with Noisy, and 543 with Full | yes |

## What stands out

- **One-sided feedback is the weak spot.** The two learners that lost to All reviews are both of this kind: Tarn with 92 right against 109, and Oriel with 133 against 142. In Tarn the lessons got only 14 of 250 more right than Nothing. The reason can be seen in the run. The person sees only what the agent wants to bid on. An agent that skips too much is never corrected, so it goes on skipping. Tarn got 6 corrections in four rounds, and Harrow got 38. At the end Tarn said skip to 199 notices, and 67 was right.
- **Rules is not the upper end that the design says it is.** The lessons beat it in three kinds. The rules are short and leave their borders open. For example, a model with only the rules has to guess whether painting lines on a road is "building work". It is, and Rules got it wrong. The lessons describe such borders, because they came from about 200 reviewed examples. So "107% of the gap" does not mean better than perfect. All right would be 100%.
- **Wrong reviews did no harm.** Each Noisy learner got 22 to 32 wrong reviews. Of the 54 wrong reviews that said "just this once", none is named by a lesson as its source. That Full and Noisy have the same total is chance: 85 of the 1,000 answers differ.
- **All reviews followed the change badly.** It got 65 of the 191 changed notices right, and the lessons got 168. The old reviews stay in its prompt.
- **One round does most of the work.** With Full feedback the lessons had 59 of 200 teaching notices right in round 1, then 166, 173 and 175. With Sparse it was 59, 108, 147 and 155.

## The cost

The run cost $83.50 at the list price. The estimate was about $60.

| Way | Cost | Of it the distiller | One test answer |
| --- | --- | --- | --- |
| Lessons | $49.54 | $44.83 | $0.0006 |
| All reviews | $27.91 | | $0.0043 |
| Search | $4.71 | | $0.0006 |
| Nothing twice, Rules twice, and round 1 | $1.35 | | |

- **The distiller cost twice the estimate:** $44.83 and not $22. A run cost $0.66 and not $0.30, with about 11 calls of the model. The dry run had rounds of 3 notices, and that says little about rounds of 50.
- **Lessons cost more to make and less to use.** With Full feedback the four distiller runs of a learner cost about $2.60. After that each answer is about half a cent cheaper than with All reviews, so the lessons have paid for themselves after about 500 answers.

## How far to trust it

- **The numbers were counted twice.** A second program, which shares no code with the test, counted the raw answers and got every number of the two tables above.
- **No test notice reached the lessons.** Teaching notices and test notices share no id and no title, and no lesson names a test notice. With Full feedback, on the 881 of 1,000 answers whose notices are least like the teaching notices, the lessons still have 85% right, and All reviews 70%.
- **The marks were set before the run.** They are in the commit before it, and the run worked with its own copy.
- **The run stopped once,** at 85% of the answers, because the sign-in of the model endpoint was revoked. It went on an hour later with the missing answers only. All 28,600 answers are there, none is empty, none is doubled, and none was counted as wrong because of the stop.
- **No distiller run failed.** Of 72, four had nothing new to read and made no call. All four are One-sided: Mellin in rounds 3 and 4, Tarn in rounds 2 and 4.

## What it does not show

- **20 learners are not 20 separate proofs.** Five learners share each company, with its rules and its test notices. There are four companies. Counted by company, the lessons lead All reviews in four of four.
- **Real people, other tasks and other models.** Code played the person, one agent wrote the rules of all four companies, and one cheap model gave all answers.
- **A person who reads the drafts.** Here every draft of the lessons counted as it was.
- **A second run.** Each number comes from one run. Two equal passes with nothing gave another answer on 84 of 1,000 notices, so a difference of a few notices means nothing. The gain of Tarn with One-sided feedback is close to that.

The raw answers and the lessons are about 100 MB and are not in this repo.
