# MVP judging method

Status: draft, 2026-11-19. MVP step 1 in `docs/mvp.md`. Fix this method before any Loom report exists. The questions, the pass mark and the rules for every scored run are in `questions.md`.

## The judge

There is one judge, the owner. Three biases are known, and the result is read with them in mind.

- **The owner knows the answers to questions 1 to 6.** They have read every reference report, so they are not a blind reader of those topics. On questions 7 to 10 they have read no report. Question 10 is close to "Forward pressure and back pressure" in `docs/design.md`, which cites sources on the same topic.
- **The owner writes Loom's prompts** and may recognise Loom's style. The shared output template reduces this. It does not remove it.
- **One judge and ten questions** give a signal, not a measurement.

## When the round happens

Decided by the owner, 2026-11-19.

- **Tuning uses other questions.** In step 4 of `docs/mvp.md` the owner reads Loom's reports to improve the prompts. Those reports answer two or three tuning questions outside the ten, in `tuning.md`. Before the round, the owner reads no report on the ten questions, from any arm.
- **There is one scored round.** It happens at the end of step 4, when the prompts are frozen, and its runs go through the scaffold kernel. A round is 24 reports to read. It is blind only once, because afterwards the owner has read the baselines' reports.
- **A failed round stops the kernel work.** That is the stop rule in step 4.
- **A repeated round is recorded as not blind.** This includes the second comparison with the harness under "If Loom loses" in `questions.md`.
- **Step 7 does not judge.** It runs the ten questions through the finished kernel and checks that each one is delivered.

## A scored round

1. **Freeze.** The prompts and the workflow are fixed, and the module digest is recorded. Every arm uses the same model version. A baseline report made with an older model is run again.
2. **Run.** Every arm answers its questions under the rules in `questions.md`. Every report is saved unread. A check that a run produced a report looks at its length, not at its content. `loom_arm.py` runs Loom's arm through the kernel and saves its reports in `loom/`.
3. **Blind.** `blind.py` copies each question's reports to `round/` under the names A and B, and C on questions 7 to 10, in random order. It removes file names and metadata, drops any text before the report's title in every arm, and writes which report is which to a key file. It puts the key's SHA-256 into `round/verdicts.md`, so the key that is opened later is the key of this blinding. The owner does not open the key.
4. **Judge.** One question at a time, as described below.
5. **Commit, then open the key.** The verdicts are committed to git before the key is opened. No verdict changes after that.
6. **Count.** Apply the cost rule from `questions.md`, then compare the result with both marks.

## Judging one question

1. Read every report for the question in full.
2. Check the facts while still blind, as described in the next section.
3. Pick the better report, or a tie. On questions 7 to 10, rank the three reports. Two may share a place.
4. Write one line that says why, in `round/verdicts.md`.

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
- **The record.** Each wrong fact goes into `round/verdicts.md` with the claim and the source that contradicts it.

"Loom loses none on wrong facts" means Loom never loses a question this way.

## The fact-check agent

Decided by the owner, 2026-11-25, before any report on the ten questions was read.

- **What it does.** `factcheck.py` gives each question's blinded copies to one Claude Code run with web search, under the brief in `factcheck.md`. For each report it lists the claims that the conclusion rests on, at most 15, and says whether each claim's cited source supports it. It also lists the facts on which two reports contradict each other. Its output is in `round/checks/`, sealed like the reports.
- **What it does not do.** The check gives no verdict and no ranking. It is not told which arm wrote which report.
- **A proposed verdict on facts.** Decided by the owner, 2026-11-25, after reading the reports on question 1 and before writing any verdict. A second run, `factcheck.py --propose`, takes each question's copies and check under the brief in `factcheck-verdict.md`. It decides for each flagged claim whether it is wrong and whether it matters, by the rules below. The script derives the verdict on facts from that by the rule in "What it costs", and adds two lines marked "Agent" to each question in `round/verdicts.md`. They are a proposal. The owner's own verdict is the record, and the owner may keep or strike each wrong fact the agent lists.
- **How the owner uses it.** The owner reads a question's reports first, then its check and the agent's lines. The owner checks the wrong facts that the agent lists against the primary source, and decides.
- **Its limit.** The agent runs on the same model as every arm, so it tends to accept what the arms claim. A claim it marks supported is not cleared by that alone.
- **It changes the work, not the rules.** "Better" and the rules above stay as they are.

## Look and feel

Decided by the owner, 2026-11-25, before any report on the ten questions was read. These lines carry no weight in the verdict or the count.

- **When.** The owner writes them for a question after its verdict, so that they do not steer it.
- **Look and feel, for each copy.** A mark from 1 to 3 and one line on what made it so. 1 is hard to read. 3 is "every report should read like this".
- **Arm guess.** The letter that the owner thinks is Loom's, or "can't tell". It shows how often a report gives away its arm, the bias named under "The judge".
- **What they are for.** After the key is opened, they are compared by arm and used for the `write` prompt in the later MVP steps. The template is the same for every arm, so a difference points to the `write` prompt, and partly to the angles that `scope` picks.

## The result

The result of a round states, for each baseline: wins, ties and losses, the losses on wrong facts, and the cost and time of each arm. A question where a report gives away its arm keeps its verdict and is listed with the result.

The MVP passes when both marks in `questions.md` are met: the pass mark against the first baseline, and parity with the second.
