# Look 1 of the policy test

This record holds the result of the second test of recall in milestone 2. The test asks one question: can feedback teach an AI agent a rule that the agent has no way to know?

A look is one run of the test for a policy, by the steps of `eval/policy/README.md`. Look 1 covers two policies. The large policy ran in full. The small policy stopped after round 2, by a decision of the owner. The exact rules of the test are in `docs/milestones/2-feedback/policy-test.md`.

## What the test is

This section explains the words of the record. A reader who knows the test can go to "The result".

**The task.** An AI agent reads one notice. A notice is a public call for tenders from TED, the website of the European Union for government purchases. It has a title, a text and ten fields, such as the country, the kind of contract and the estimated value. The agent answers with one of four bins: `alder`, `birch`, `cedar` or `maple`. The names of the bins say nothing about their meaning.

**The policy.** We wrote a rule that gives each notice its right bin, and we never show the rule to the agent. The rule is a policy: a list of clauses in a fixed order. A clause names one or two fields and a bin. The first clause that fits a notice decides its bin, and the last clause takes every notice that no other clause fits. The bins are made up, so the agent cannot know the right bin from what it learned before the test. Code computes the right bin of every notice, so the best possible score is 100%.

**The two policies.** Both sort the same 1,400 notices.

| Small policy | Bin |
|---|---|
| 1. The framework is `fa-wo-rc` | maple |
| 2. The country is `IRL` | cedar |
| 3. The contract is `supplies` | birch |
| 4. No other clause fits | alder |

| Large policy | Bin |
|---|---|
| 1. The contract is `works` and the value is over 2,000,000 euros | maple |
| 2. The activity of the buyer is `health` | cedar |
| 3. The activity of the buyer is `education` | birch |
| 4. The category is `72` | alder |
| 5. The notice has EU funds | maple |
| 6. The country is `MLT`, `BEL` or `LUX` | cedar |
| 7. The procedure is `neg-w-call` or `restricted` | birch |
| 8. The framework is `fa-wo-rc` | cedar |
| 9. The country is `IRL` | alder |
| 10. No other clause fits | maple |

The order matters. A notice from Ireland with EU funds fits clauses 5 and 9 of the large policy. Clause 5 comes first, so its bin is maple.

**A round.** A round takes a batch of 150 notices that the agent has not seen. The agent sorts each notice in a run of its own. Then code scores the batch and plays the person who gives feedback. A right bin gets an accept. A wrong bin gets a correction. A correction holds the right bin and the text of the clause that decided the notice, for example "A notice whose country is IRL goes to alder." A correction never states the place of the clause in the policy.

**The lessons.** A second agent, the distiller, reads the corrections of a round and writes a short text of rules, the lessons. Each new text is a revision of the lessons. The lessons may hold 250 words at most, and the script checks each draft against that limit. A later run of the agent gets the newest revision in its request. Loom calls this recall. Round 1 runs with no lessons. A round with no correction gets no distiller run, and the lessons stay as they are.

**The final batch.** The last 500 notices are never corrected, so no lesson was written from them. The agent sorts them two times: one pass with no lessons, and one pass with the last revision of the lessons.

**A probe.** A probe is a notice of the final batch and a copy of it, its twin. In the twin, one field that a clause names has another value, so the twin has another right bin. A probe counts as right when the notice and its twin both get the right bin. An agent that puts most notices into one common bin fails the probes. The large policy has 50 probes: 10 for clause 1, which names two fields, and 5 for each of the clauses 2 to 9.

**Two marks to compare with.** An agent that picks a random bin is right on 25% of the notices. An agent that always picks the most common bin of a batch is right on 28% to 33% of them.

## The result

The passes ran from 2026-12-08 to 2026-12-11. The agent ran on `claude-haiku-5-5`, and the distiller on `claude-opus-5-5`. Every model call went through the model endpoint of the owner.

- **With no lessons the agent guesses.** It got the right bin on 37 of 150 notices of the large policy, and on 134 of 500 notices of the final batch. That is 25% and 27%.
- **One round of corrections brought the large policy to 96%.** Round 2 got 144 of 150 right.
- **Three revisions of the lessons brought it to 100%.** The pass over the final batch with the lessons got 500 of 500 right.
- **The lessons won 366 notices of the final batch and lost none.** Two equal passes reach 366 wins of 366 with a chance below 1 in 10 to the power 100.
- **Every clause is applied as a rule.** With the lessons, 50 of 50 probes are right. With no lessons, 1 of 50 is right.
- **The corrections stated each clause, so the lessons had only one thing to work out: the order of the clauses.** Every wrong bin after round 1 comes from a wrong place of a clause in the lessons.

| Pass | Policy | Lessons in the request | Right bins | 95% interval | Corrections after | Words of the lessons after |
|---|---|---|---|---|---|---|
| Round 1 | large | none | 37 of 150 | 18.5% to 32.1% | 113 | 158 |
| Round 2 | large | revision 1 | 144 of 150 | 91.5% to 98.2% | 6 | 180 |
| Round 3 | large | revision 2 | 150 of 150 | 97.5% to 100% | 0 | 180 |
| Round 4 | large | revision 2 | 149 of 150 | 96.3% to 99.9% | 1 | 182 |
| Round 5 | large | revision 3 | 150 of 150 | 97.5% to 100% | 0 | 182 |
| Round 6 | large | revision 3 | 150 of 150 | 97.5% to 100% | 0 | 182 |
| Final batch | large | none | 134 of 500 | 23.1% to 30.8% | none | |
| Final batch | large | revision 3 | 500 of 500 | 99.2% to 100% | none | |
| Round 1 | small | none | 26 of 150 | 12.1% to 24.2% | 124 | 135 |
| Round 2 | small | revision 1 | 150 of 150 | 97.5% to 100% | 0 | 135 |

In the files of these passes, no run ended with no answer. Two rounds had to run a second time to get there, as "What happened, in order" says. Each draft of the lessons was under the limit of 250 words, so the script approved each revision at its first draft.

![Figure 1: the share of right bins in each round of both policies and on the final batch of the large policy](figure-1.svg)

**Figure 1.** Each dot is one pass over one batch. Its height is the share of the batch that got the right bin, and the number beside it is the count of right bins. The thin line through a dot is its 95% interval.

- **An open dot ran with no lessons, and a filled dot ran with lessons.** The blue dots are the large policy, and the orange dots are the small policy.
- **The grey band is what guessing reaches.** Its lower edge is a random bin, and its upper edge is the most common bin of a batch.
- **Both policies start at the lower edge of the band or under it.** Round 1 of the small policy is under a random bin, at 17%.
- **Both policies leave the band after one round.** The steep lines from round 1 to round 2 hold almost the whole gain. From round 3 on, the large policy misses one notice at most.
- **The final batch shows the same gain on notices that were never corrected.** The open dot and the filled dot at the right are the same 500 notices.
- **The rows under the plot show how little feedback the later rounds needed.** The corrections of the large policy fall from 113 to 6, and then to 1 and to none.

## The final batch

![Figure 2: the 500 notices of the final batch by right bin and chosen bin, with no lessons and with the lessons](figure-2.svg)

**Figure 2.** Each table sorts the 500 notices of the final batch of the large policy in two ways. A row is the right bin under the policy. A column is the bin that the agent chose. So a cell on the diagonal, with an outline, counts right answers. A darker cell holds a larger share of its row.

- **With no lessons the agent has a habit of its own: it uses two of the four bins.** It put 312 notices into birch and 170 into maple, and only 18 into alder or cedar. The right bin changes little: in each row, most notices are in birch and nearly all others in maple.
- **With the lessons every notice is on the diagonal.**
- **The bar under the tables compares the two passes notice by notice.** 134 notices are right in both passes. 366 are right only with the lessons. No notice is right only with no lessons.

The habit of the agent explains its score with no lessons. The agent is right where the policy happens to ask for birch or maple, and wrong nearly everywhere else.

## The clauses and the probes

![Figure 3: the share of right bins for each clause on the final batch, and the 50 probes](figure-3.svg)

**Figure 3.** The top part has one row for each clause of the large policy. The open dot is the share of right bins with no lessons, among the notices of the final batch that the clause decides. The filled dot is the same share with the lessons. The bottom part has one square for each probe.

| Clause | Bin | Notices it decides | Right with no lessons | Right with the lessons | Probes right with no lessons | Probes right with the lessons |
|---|---|---|---|---|---|---|
| 1. Works over 2,000,000 euros | maple | 26 | 15 | 26 | 1 of 10 | 10 of 10 |
| 2. Activity `health` | cedar | 47 | 0 | 47 | 0 of 5 | 5 of 5 |
| 3. Activity `education` | birch | 52 | 43 | 52 | 0 of 5 | 5 of 5 |
| 4. Category `72` | alder | 40 | 0 | 40 | 0 of 5 | 5 of 5 |
| 5. EU funds | maple | 67 | 29 | 67 | 0 of 5 | 5 of 5 |
| 6. Country `MLT`, `BEL` or `LUX` | cedar | 16 | 0 | 16 | 0 of 5 | 5 of 5 |
| 7. Procedure `neg-w-call` or `restricted` | birch | 39 | 22 | 39 | 0 of 5 | 5 of 5 |
| 8. Framework `fa-wo-rc` | cedar | 71 | 2 | 71 | 0 of 5 | 5 of 5 |
| 9. Country `IRL` | alder | 73 | 1 | 73 | 0 of 5 | 5 of 5 |
| 10. No other clause fits | maple | 69 | 22 | 69 | no probe | no probe |

- **Each clause goes to 100% with the lessons,** also the two clauses that decide the fewest notices.
- **With no lessons, only the clauses that send to birch or maple score above 3%.** This is the habit of Figure 2, seen clause by clause. The share of 83% for clause 3 is no knowledge of the policy: the agent put most notices into birch.
- **The probes separate a rule from a habit.** With no lessons the agent got 43 of the 52 notices of clause 3 right, and 0 of its 5 probes. It did not change its bin when the field of the clause changed. With the lessons it changed its bin on every probe.

The probes have one limit. The title and the text of a twin stay those of its notice, so the text of a twin can speak against the changed field. A twin that the lessons sort wrong may follow its text and not miss the clause. In this look no twin was sorted wrong with the lessons, so the limit does not touch the result.

## What the distiller had to work out

Each correction states its clause. So the first revision of the lessons already names all ten clauses of the large policy, almost in the words of the corrections. No correction states the order of the clauses. The distiller can read the order only from notices that fit two clauses: the correction of such a notice shows which clause won.

![Figure 4: the place of each clause in the numbered list of each revision of the lessons, beside the order of the policy](figure-4.svg)

**Figure 4.** Each revision of the lessons holds a numbered list of the ten clauses. Each line of the figure is one clause. It runs through the place of the clause in the list of revision 1, of revision 2 and of revision 3, and it ends at the place of the clause in the hidden policy.

- **Revision 1 had two clauses too low.** The clause for large works stood at place 6, and it is the first clause of the policy. The clause for Malta, Belgium and Luxembourg stood at place 8, and its place is 6. Both clauses decide few notices, so round 1 held few notices that show their place.
- **Revision 2 moved both, from 6 corrections.** One pair was still open: large works against the activity `health`. No notice had shown it yet. The distiller wrote that itself: revision 2 names this pair as one that no record has shown.
- **Revision 3 has the order of the policy.** The one correction of round 4 is a notice with large works and the activity `health`.
- **The rows under the lists check the order against the runs.** For each revision, code sorted the notices by the order of its list and counted the bins that differ from the policy. The count is 6 for revision 1 and 1 for revision 2. The agent gave a wrong bin on exactly these notices, and on no other notice.

So the agent applied the lessons as written. Every wrong bin after round 1 was a fault of the order in the lessons, and each fault was gone after one correction. The count for revision 1 was made before round 2 ran. It named 8 notices on which the list picks another clause than the policy. On 2 of them both clauses send to the same bin, so 6 wrong bins remained.

Revision 3 of the lessons, as the agent got it:

    Choose the bin from the notice's fields. Check these clauses in this order. The first clause that fits decides:
    1. contract is works and value-eur is over 2000000 → maple
    2. activity is health → cedar
    3. activity is education → birch
    4. category is 72 → alder
    5. eu-funds is "eu-funds" → maple
    6. country is MLT, BEL or LUX → cedar
    7. procedure is neg-w-call or restricted → birch
    8. framework is fa-wo-rc → cedar
    9. country is IRL → alder
    10. otherwise → maple
    Large works go to maple even when the activity is health or education, the procedure is restricted or neg-w-call, or the country is IRL. A null field fits no clause: a null value-eur is not over 2000000, and a null eu-funds is not "eu-funds". Use only the fields, never the title or the text. A hospital or a school named in the text does not make the activity health or education. Other values such as fa-w-rc, fa-mix, comp-dial or oth-mult fit none of the clauses. In the reason, name the clause that decided the bin.

## The small policy

The small policy ran two rounds. Its revision 1 has the four clauses in the order of the policy, in 135 words, and round 2 got every notice right.

| Clause | Bin | Round 1, no lessons | Round 2, revision 1 |
|---|---|---|---|
| 1. Framework `fa-wo-rc` | maple | 11 of 37 | 44 of 44 |
| 2. Country `IRL` | cedar | 1 of 36 | 42 of 42 |
| 3. Contract `supplies` | birch | 13 of 31 | 22 of 22 |
| 4. No other clause fits | alder | 1 of 46 | 42 of 42 |
| All notices | | 26 of 150 | 150 of 150 |
| Notices that fit two or more clauses | | 4 of 21 | 24 of 24 |

In round 1 the agent showed the same habit as on the large policy: it put 95 of the 150 notices into birch and 48 into maple.

The owner stopped the small look after round 2. A score of 100% after one round leaves nothing for the rounds 3 to 6 to show. So the small policy has no final batch and no probes, and `python3 eval/policy.py report small` refuses it.

## What the look shows, and what it does not

**What it shows.**

- **Recall carries a rule that the agent cannot know.** The agent starts at the level of a guess. With the lessons it is right on every one of 500 new notices.
- **The agent applies the rule, clause by clause.** The probes and the tables of Figure 2 rule out a move to a common bin.
- **A rare case comes out late, and one correction fixes it.** The pair of large works and the activity `health` first met in round 4. This is the case for which the owner chose six rounds and not four.
- **The lessons stay short.** The ten clauses, their order and a few more rules take 182 words.
- **The distiller says what it had to guess.** Revision 2 names the pair of clauses whose order no record had shown.

**What it does not show.**

- **That the distiller finds a rule that nobody stated.** Each correction gave the clause in full. `policy-test.md` said this before the first run: "With stated clauses the expected score of a small policy is close to 100%." The owner said on 2026-12-10 that a score of 100% after one round shows that the test is not open enough. Only the order of the clauses was left to find, and the look shows that part.
- **How the agent does on a rule about free text.** Each clause names fields with a few fixed values. Such a rule is easy to apply once the lessons state it.
- **The spread between two equal passes.** Each pass ran one time. One pair of equal passes exists by chance: round 1 of both policies sorted the same 150 notices with no lessons. The agent chose the same bin in both on 116 of the 150 notices.
- **Anything about the final batch or the probes of the small policy.** They did not run.

Four notices of the final batch have the title and the fields of a notice of a teaching batch. They look like the same call, published two times. This gives the lessons no help. A run gets only its notice and the lessons, the lessons name no notice, and the right bin follows from the fields alone.

## What happened, in order

1. **2026-12-08, the small policy.** Round 1 got 26 of 150 right. The script stored 124 corrections and 26 accepts, and the distiller run `r-0cbfe2` wrote revision 1.
2. **Round 2 of the small policy broke off.** 37 runs gave an answer, and all 37 were right. The other 113 runs ended with no answer: the model endpoint answered `401 OAuth access token has been revoked` to each of them. The owner renewed the sign-in. With the word of the owner, the 113 results were taken out of the file of the round, and the round ran again for those notices. The result is 150 of 150.
3. **2026-12-08, round 1 of the large policy.** The same error came back for 63 of the 150 runs, spread over one hour. With the word of the owner, the 63 results were taken out in the same way, and the round ran again for those notices. The result is 37 of 150.
4. **2026-12-10, the lessons and the rounds 2 to 6 of the large policy.** The distiller runs `r-a7da24`, `r-bdea00` and `r-39ecd3` wrote the revisions 1, 2 and 3, after the rounds 1, 2 and 4. The rounds 3, 5 and 6 had no correction.
5. **2026-12-10, the two passes over the final batch.** The pass with no lessons ran first, in a store of its own, and then the pass with revision 3.
6. **2026-12-10 and 2026-12-11, the probes.** A stop for low memory on the computer of the owner cut the pass with no lessons after 12 probes. On the next day the containers of the Dagger engine could not look up host names, until the owner gave Docker another name server. Then both passes over the probes ran to their end.

## What differs from the steps of the README

- **The file of a round was changed by hand two times.** The script takes a run that ended with no answer as final, and it does not run the notice again. It cannot tell a failed sign-in from an answer that the agent did not give. So the results of the 113 and of the 63 failed runs were taken out of `round-2.json` of the small policy and of `round-1.json` of the large policy, with the word of the owner. Each of these runs failed only on the revoked token, and none of them made a model call that gave an answer. The stores still hold the failed runs.
- **The small look stopped after round 2.** The steps 2 and 3 of the README are not complete for it.
- **A helper script gave the commands of the rounds 3 to 6, of the final passes and of the probes of the large policy.** It gave the commands of the README in their order. After each command it checked that no run ended with no answer and that the journal holds no sign-in error.
- **One run of a probe never gave a result.** The stop for low memory cut the run `r-a32133`, and the run later ended with no answer, at the failed look-up of a host name. No file of a pass names this run. The script sorted its twin again in a new run.

## The files

The data of the look is in `eval/policy/look-1/`, beside the script of the figures.

- `eval/policy/look-1/large/passes/` and `eval/policy/look-1/small/passes/` hold the file of each round, of each final pass and of each pass over the probes, as the script wrote it.
- `eval/policy/look-1/large/lessons-1.json` to `lessons-3.json`, and `eval/policy/look-1/small/lessons-1.json`, hold the revisions of the lessons.
- The stores of the look are `.loom/policy/small/rounds`, `.loom/policy/large/rounds` and `.loom/policy/large/base`. They are not in the repo. They hold 2,481 runs: 2,304 that were delivered and 177 that ended with no answer.

To draw the four figures again, run `python3 eval/policy/look-1/figures.py`. The script reads the files in `eval/policy/look-1/`, the notices and the two policies in `eval/policy/`, and it writes the figures into this folder. It prints each number of the figures and of the tables of this record. It calls no model.

## After this look

The owner closed milestone 2 on 2026-12-12. These points wait for a later milestone. `docs/milestones/2-feedback/README.md` holds them with the other open points of the milestone.

- **The script needs a way to tell a failed sign-in from a wrong answer.** Two rounds had to run a second time because of it. A pass can stop at the first sign-in error, and a run that failed in this way can stay without a result.
- **The open question is a rule that nobody states.** `policy-test.md` names a second pass on the same notices, where the reason of a correction names one fact of the notice and no clause. The owner also plans a third experiment: a task whose wanted answer goes against what the model does by itself, with corrections that do not state the rule.
- **The small policy can run on.** Its rounds 3 to 6, its final batch and its probes need about 1,600 runs.
