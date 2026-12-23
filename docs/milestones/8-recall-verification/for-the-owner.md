# May the test of lessons run?

**Answered on 2026-12-23: yes, with the marks as they stand here.**

One yes starts it. It costs about $60 at the list price and takes about three hours, with nobody needed. It stops by itself at $100. It also stops when the model endpoint fails for more than eight minutes, and the same command then goes on.

## What is tested

An agent at the bid desk of a company reads real tender notices and answers bid, partner, watch or skip. The company has rules that nobody tells the agent. It only gets reviews of its answers, and the reviews are poor in five ways: they never state a rule, there are few of them, some are wrong, they see one side only, or a rule changes without a word. The question is whether the lessons that Loom writes from such reviews help, and whether they beat simpler ways.

## What each way costs

| Way | What the agent gets | About |
| --- | --- | --- |
| Lessons | What Loom's distiller made of the reviews | $25, of which about $22 is the distiller |
| All reviews | Every past review in the prompt | $30 |
| Search | The 8 most similar past reviews | $4 |
| Nothing, and the true rules | The lower and the upper end | $1 |

The numbers rest on a [dry run](dry-run.md) with ten cases that never count. It ended without a fault, on 2026-12-23, for $0.83. The least sure is the distiller: between $15 and $35. The ways do not cost the same, on purpose: a cut to the price of another way would handicap it. The report prints what each one cost.

## What would count as a pass

The gap is the distance between an agent that knows nothing and one that has the true rules in hand.

| | Question | Proposed mark |
| --- | --- | --- |
| 1 | Do lessons help when the feedback is poor? | They close a third of the gap in each of the five kinds of feedback, and help in all four companies |
| 2 | Are they better than the simple ways? | They win at least 16 of 20 comparisons against each simple way |
| 3 | Do they overcome what the model does by habit? | On those notices, at least half as many right as with the true rules |
| 4 | Do they follow a changed rule? | On the changed notices, at least half as many right as with the true rules, and at most 5 points lost on the others |
| 5 | Do they keep wrong reviews out? | Three quarters of the gain are left when 15 reviews in 100 are wrong |

The test passes when all five are met. Milestone 8 needs that. Each question also gets its own answer. When only question 2 fails, lessons work, but a simple way does as well, and Loom should offer the simple way.

I expect question 2 to be the hardest. All reviews is a strong way when there are only 200 of them, and this test would miss a true lead of 5 points about two times in three.

## What to answer

- **Yes:** the marks count as they stand here. An agent writes your name and the date into `eval/lessons/marks.json`, commits that, and runs `python3 eval/lessons/run.py look 1 --limit 100`. The result goes into this folder.
- **Yes, with another mark:** name the question and the mark.
- **No:** nothing runs. The program refuses a scored run until the marks are set.

The marks cannot move after the first scored run. The design with all reasons is [lesson-test.md](lesson-test.md), and the programs are in [eval/lessons](../../../eval/lessons/README.md).
