# The test of lessons under poor feedback

Status: a design by an agent, 2026-12-23. The owner set the pass marks on the same day, as they were proposed, before the first scored run. The result is in [`lesson-look-1/result.md`](lesson-look-1/result.md).

Loom turns the corrections of a person into lessons, short texts that every later run reads. Two earlier tests did not show whether that works when the feedback is poor. In the last one, the policy test, each correction stated the rule, so the lessons only had to copy it. In this test nobody states a rule, and the feedback is poor in the ways that real feedback is.

## The task

An agent works at the bid desk of a company. It reads one public tender notice and gives one of four answers: **bid**, **partner** (bid with another firm), **watch** or **skip**. The company has six hidden rules, in a fixed order. The first one that fits a notice decides its right answer, and code knows it.

Example: the agent is told that Harrow does building work, IT, equipment, upkeep and advice. The first hidden rule is to skip all IT, because Harrow has just sold that arm. An agent with common sense says bid.

- **Why this task.** The answers mean something, so the model has habits of its own, and many rules go against them. The owner asked for such a test on 2026-12-08.
- **Why these notices.** They are the real notices of the policy test, already in the history of this repo. The security flaws that `verification-methods.md` proposes need a download before code can know an answer.
- **What the agent sees.** The title, the text, and six fields such as country and value. Three facts that the rules use are hidden: goods, work or service, the category, and the sector of the buyer. The agent has to read them from the text.

## The feedback

Code plays the person. A correction gives the right answer and at most one fact of that notice, for example: "The right answer is bid. The buyer is in Norway." The rule is about all Nordic countries, and nobody says so. For 7 of the 20 rules with a condition, one fact is the whole condition, such as "the buyer works in health". There a reason can name all of it. The report lists each rule. About half of the corrections say only "No reason given."

| Kind of feedback | What the person does |
| --- | --- |
| Full | Reviews every answer. It is poor too, because no rule is stated |
| Sparse | Reviews one answer in four, so about 50 in all, as many as Full gives in one round |
| Noisy | Reviews every answer, and 15 reviews in 100 are wrong, about 30 for each learner. Half of these say "just this once" |
| One-sided | Sees only what the agent wants to bid on, alone or with a partner. Corrects what is wrong there, and never says that something was right |
| Changing | As full. After half of the time one rule gets another answer, and nobody announces it |

## The five ways

| Way | What the agent gets beside the notice |
| --- | --- |
| Nothing | Only the notice. The lower end |
| All reviews | Every past review, as it was given. A simple way |
| Search | The 8 past reviews most similar to the notice. A simple way |
| **Lessons** | The lessons that the distiller, the part of Loom that writes them, made from the reviews |
| Rules | The true rules. The upper end: what is lost here is lost in reading, not in learning |

Each way learns from reviews of its own answers, as it would in use. Only the first round is the same for all ways, because no way has learned anything yet. The simple ways may keep every review: one distiller run costs as much as several hundred answers, so this is fair at the same cost.

## The size

There are 4 companies. A company with one kind of feedback is a **learner**, so there are 20. Each learner goes through 4 rounds of 50 notices. After each round its reviews arrive and the distiller runs. After round 4 it answers 250 other notices that nobody reviews, and only these count. No teaching notice has the title of a test notice.

- **Why four rounds of 50.** The change needs rounds before it and after it, so two of each. The 1,400 notices then give each company 200 of its own to learn from.
- **Why 250.** 544 notices are left that may test, enough for this run and a second one.
- **What 20 learners can show.** In a simulation with assumed spreads, mark 2 below is met in 83 of 100 tests when the lessons truly lead both simple ways by 8 percentage points, in 34 when they lead by 5, and in none when they do not lead. So a small lead can stay unseen.

The answers come from `claude-haiku-5-5`, as in the policy test, and the lessons from Loom's distiller as it is, on `claude-opus-5-5`. That is 28,600 answers and 72 distiller runs: 20 learners with 4 rounds, less the 8 that Changing shares with Full before the change.

**The cost** is about $60 at the list price and three hours: $39 for the answers and $22 for the distiller, worked out from a [dry run](dry-run.md). So many answers need a cheap model. The distiller stays on the model that Loom gives it.

## The questions and the proposed marks

How the marks are counted:

- **Right** is the share of test notices with the right answer. A run with no answer is wrong. Companies are put together, notice by notice, so each counts the same.
- **The gain** of a way is its right share less that of Nothing. **The gap** is the gain of Rules.
- **A way beats another** when it has more notices right. A tie is no win.
- **Nothing runs twice.** The first pass only finds the habits: a rule goes against the habit when that pass gets fewer than a third of its notices right. The second pass is used everywhere else.

| Question | Proposed mark | Why there |
| --- | --- | --- |
| 1. Do lessons help when the feedback is poor? | In each of the five kinds, the gain of the lessons is at least a third of the gap, and they beat Nothing in all four companies | About what a person gets who types two of the six rules by hand: on average they decide a third of the notices |
| 2. Are lessons better than the simple ways? | The lessons beat All reviews in at least 16 of 20 learners, and Search in at least 16 of 20 | A coin does that 6 times in 1,000. The mark of the first test was as strict: 1 in 100 |
| 3. Do lessons overcome a habit? | On the notices of rules that go against the habit, in the four kinds with no change, the lessons get at least half as many right as Rules | Below half, the habit still wins |
| 4. Do lessons follow a change? | After round 4 of Changing. On notices whose right answer changed: at least half as many right as Rules. On all others: at most 5 points less than the lessons of round 2, just before the change | Two rounds are little time. Loom must not forget the rest |
| 5. Do lessons keep errors out? | The gain with Noisy is at least three quarters of the gain with Full | 15 wrong reviews in 100 should not cost more than a quarter |

Each question gets its own answer. The test passes when all five marks are met. When only question 2 fails, lessons work, but a simple way works as well, and Loom should offer that way. The report also prints the cost of each way.

## What the test does not show

- **Real people.** Their feedback is a later test. In use a person also reads each draft of the lessons. Here every draft counts as it is.
- **The engine around it.** The programs run the real code of the distiller, and start no `loom` run.
- **Other companies.** Four sets of rules written by one agent are no sample of all rules.
