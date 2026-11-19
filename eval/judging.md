# MVP judging method

Status: draft, 2026-11-19. MVP step 1 in `docs/mvp.md`. Fix this method before any Loom report exists. The questions, the pass mark and the rules for every scored run are in `questions.md`.

## The judge

There is one judge, the owner. Three biases are known, and the result is read with them in mind.

- **The owner knows the answers to questions 1 to 6.** They have read every reference report, so they are not a blind reader of those topics. On questions 7 to 10 they have read no report.
- **The owner writes Loom's prompts** and may recognise Loom's style. The shared output template reduces this. It does not remove it.
- **One judge and ten questions** give a signal, not a measurement.

## A scored round

1. **Freeze.** The prompts and the workflow are fixed, and the module digest is recorded. Every arm uses the same model version. A baseline report made with an older model is run again.
2. **Run.** Every arm answers its questions under the rules in `questions.md`. Every report is saved unread. A check that a run produced a report looks at its length, not at its content.
3. **Blind.** A script copies each question's reports under the names A and B, and C on questions 7 to 10, in random order. It removes file names and metadata, and writes which report is which to a key file. The owner does not open the key.
4. **Judge.** One question at a time, as described below.
5. **Commit, then open the key.** The verdicts are committed to git before the key is opened. No verdict changes after that.
6. **Count.** Apply the cost rule from `questions.md`, then compare the result with both marks.

## Judging one question

1. Read every report for the question in full.
2. Check the facts while still blind, as described in the next section.
3. Pick the better report, or a tie. On questions 7 to 10, rank the three reports. Two may share a place.
4. Write one line that says why, in `verdicts.md`.

"Better" means, in this order:

1. It has no wrong fact that matters.
2. It answers every part of the question.
3. Its claims can be traced to the sources it cites.
4. The owner could act on it without reading anything else.

Length and polish are not on the list.

## Checking facts

- **Which claims are checked.** A claim that contradicts the reference report, a claim that contradicts another report on the same question, and each claim that the report's conclusion rests on.
- **What decides.** The primary source. A reference report points to the facts, but it can be out of date, so it does not settle a disagreement alone. A claim that its own cited source does not support counts as wrong.
- **A wrong fact that matters.** The claim is wrong, and either the report's answer rests on it or the question asks for it directly. A wrong detail that changes nothing does not count.
- **What it costs.** A report with a wrong fact that matters loses the question to every report without one. If every report has one, the question is a tie.
- **The record.** Each wrong fact goes into `verdicts.md` with the claim and the source that contradicts it.

"Loom loses none on wrong facts" means Loom never loses a question this way.

## The result

The result of a round states, for each baseline: wins, ties and losses, the losses on wrong facts, and the cost and time of each arm. A question where a report gives away its arm keeps its verdict and is listed with the result.

The MVP passes when both marks in `questions.md` are met: the pass mark against the first baseline, and parity with the second.

## Open before the method is fixed

1. **Which questions the prompts are tuned on.** In step 4 of `docs/mvp.md` the owner reads Loom's reports to improve the prompts. If those reports answer the ten questions, the owner has read Loom's answers before judging them, and the judging is not blind. Proposed: tune on two or three questions outside the ten.
2. **A round is blind only once.** After a round, the owner has read the baselines' reports. A round is also 24 reports to read. `docs/mvp.md` judges twice, at the end of step 4 and again in step 7. Proposed: the scored round happens at the end of step 4, when the prompts are frozen, so a failed round stops the kernel work early. Step 7 then runs the ten questions through the finished kernel and checks that each one is delivered. A round repeated on the same questions is recorded as not blind.
