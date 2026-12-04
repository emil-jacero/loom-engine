# Withdrawn plans of the recall test

The recall test of milestone 2 had two earlier plans. Both ran on the choice workflow, and the owner withdrew both on 2026-12-01. The rules that hold today are in `recall-test.md`. This file keeps the two plans as they were written, with their reasons, their simulations and their limits. Each one was a record in `docs/adr/` until 2026-12-04: the first was ADR 0014, and the second was ADR 0016.

## The choice test: the recall test runs on a small workflow that code scores

Status: decided by the owner, 2026-11-29, in the explore of the choice workflow. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `add-choice-workflow`. The owner changed point 4 on 2026-11-29, in the explore of `recall-experiment` (the batch rules below), and the count of matches in the Context was corrected then. That change was planned, and its plan is withdrawn (`recall-test.md`). The owner moved the test to CVEs on 2026-12-01, in the explore of `cve-recall-test` (`recall-test.md`): point 1 stays, and points 2 to 5 no longer hold for the recall test. This entry was ADR 0014 until 2026-12-04.

**Context.** Milestone 2 has to show that what people say about a result makes the next run better. The roadmap planned a blind comparison of reports of the deep-research workflow, with recall and without it, on 5 to 10 questions. Three research runs in the default store each recorded 125,000 to 240,000 output tokens, and each read 5 to 12 million tokens from the cache, as a rough sum of their usage fields. Their reports are 3,400 to 6,200 words long, so one review takes long. Most feedback on a report fits that report only (ADR 0012). The store holds no feedback record. The owner finds the deep-research workflow too expensive for this test, and not useful enough yet. The explores of four changes left question ledgers, the explore of the choice workflow among them. An entry there holds a design question, its lettered options and the letter that the owner picked. The ledgers hold 42 such answers, and the recommendation of the agent matched 31 of them.

### Decided

1. **The recall test of milestone 2 runs on a new workflow, and deep research has no part in it.** Recall is developed on that workflow, and it is tested there.
2. **The workflow predicts the choice of the owner.** A run gets one design question with its lettered options. It returns a letter and a reason.
3. **Code scores a run.** It compares the letter of the run with the letter that the owner picked. No person judges a result.
4. **The question set grows with a batch of new questions.** It starts with the 42 answers of the ledgers. The agent drafts new design questions of Loom, and the owner answers them with a letter. The batch rules below say how many there are, what they are for and when the owner answers them.
5. **A script writes the feedback records from the answers of the owner.** A match gives an accept. A miss gives a correction with the letter and the why of the owner. The author kind of such a record is `person`.

### Considered

- **Develop recall on the new workflow, and prove it on deep research.** This was the agent's recommendation. Rejected by the owner: deep research is too expensive for the test, and it needs more work to be useful.
- **The ledgers only, with a looser pass mark.** Rejected by the owner: of 42 answers about 17 are left to test on, and only a very large gain shows there.
- **The owner types each feedback record.** Rejected by the owner: one pass over 100 questions is 100 commands.
- **A workflow that writes a commit title from a diff.** Not taken: the owner asked for a task that goes deeper.
- **A check of one claim against its source page.** Not taken: its answers have to be labelled first, and pages change.
- **Questions about the store or about the docs, with a list of right answers.** Not taken: each list has to be written first.
- **A small code builder that tests score.** Not taken: tests measure whether the code works, and the feedback of a person is about other things, so recall does not move that score.

### Consequences

- The done-when of milestone 2 in `docs/roadmap.md` changes, and the sentence that the milestone needs only the deep-research workflow goes. The change that adds the workflow edits both.
- The test shows whether recall learns the choices of one person on design questions of Loom. It does not show that feedback improves a research report.
- The roles of deep research read lessons through their slot (the spec `workflow-slots`). No experiment tests that.
- A record that the script writes is an earlier answer of the owner, and not a reaction to the run. A right letter with a wrong reason gets an accept. The store does not tell such a record from a typed one.
- The agent frames the new questions. An answer there decides nothing in Loom, so less rides on it than on a real decision.
- How often the model is right with no recall is not known before a first run. That number decides how much room the test has.
- The pass mark stays as strict as the MVP's. The change `recall-experiment` sets it before the first scored run, with the rule for which questions teach and which test (the batch rules below).
- Milestone 2 has seven changes. The new workflow is built before `add-recall`.

### Review when

The first score leaves no room for a gain, the question set does not reach the size that a strict pass mark needs, a second person gives answers, or deep research becomes cheap enough to test recall on reports.

## The batch rules: the test runs on a batch of questions that the owner answers after the runs

Status: decided by the owner, 2026-11-29, in the explore of `recall-experiment`. Points 1, 3, 6 and 7, the size in point 2 and the rule of point 5 are answers of the owner. Points 4, 8 and 9, the rules for a drafted question in point 2, the skip in point 5 and the numbered looks in point 7 are choices of the agent in that explore, and the plan gate of `recall-experiment` shows them. Milestone 2 in `docs/roadmap.md`. The first change that builds on it is `recall-experiment`. That change was planned. The owner moved the test to CVEs on 2026-12-01, in the explore of `cve-recall-test` (`recall-test.md`): points 4, 7 and 9 stay, as points 10, 11 and 12 of `recall-test.md`. The other points no longer hold, and the plan of `recall-experiment` is withdrawn. This entry was ADR 0016 until 2026-12-04.

**Context.** Milestone 2 has to show that what people say about a result makes the next run better. The choice test above moved the test to the choice workflow: a run answers a design question with one letter, and code compares that letter with the letter of the owner. It left the rules of the test open: which questions teach, which questions test, and the pass mark. The roadmap asks for a pass mark that is set before the first run and is as strict as the MVP's. Runs with recall that are no better than runs without it meet such a mark about 1 time in 100. The question set holds 42 lettered answers of the owner, and two newer question ledgers add about 16. The owner approves the lessons at the review of a distiller run (ADR 0012). No pass has run. So nobody knows how often the model is right with no recall, or how often it gives another letter on the same question for no reason. A simulation in the explore tried the pass mark of point 4 on assumed numbers: the model is right on half of the questions with no recall, a tenth of the questions flip like a coin, and recall fixes half of the wrong answers. The mark was then met in 26 of 100 cases with 40 test questions, in 45 with 60 and in 74 with 100. Three runs for each question raised the 74 to 89. With the model right on 65 questions of 100, the last two numbers were 28 and 44.

### Decided

1. **The questions that the owner has answered teach, and a new batch tests.** The teaching set is the question set of the choice workflow: every lettered answer of the owner in a question ledger. The owner has answered no question of the test batch when the lessons are written and approved.
2. **A test batch holds 100 drafted questions.** The agent drafts them from the design docs of Loom, and the repo fixes the batch before the first pass. A question has two to four options, and each option is one that a careful designer defends. It asks about a point that no decision record, spec or doc of the repo settles, and that no teaching question asks. It holds no recommendation.
3. **Each test question runs three times in each test pass.** One test pass has no recall. The other has the approved lessons, at one fixed revision. The letter that at least two of the three runs gave is the answer of the pass. Three different letters give no answer, and no answer is no match.
4. **Code counts the pass mark over the questions where the two test passes differ.** A question differs when one pass gives the letter of the owner and the other does not. Recall wins it when the pass with recall is the one that matches. Recall meets the mark when it wins so many of the differing questions that two equal passes would reach that count at most 11 times in 1,024. That is the chance of the MVP's 9 wins of 10. It gives 7 of 7, 9 of 10, 12 of 14, 13 of 16, 16 of 20, 19 of 25 and 22 of 30. With fewer than 7 differing questions the mark is not met.
5. **The owner answers a test question after both test passes, and only where the passes differ.** Code lists the questions on which the two passes gave different answers. The owner gives each one a letter and sees no letter of a run. A question on which both passes gave the same answer needs no letter: both match or both miss, so the letter changes neither the mark nor the lead of one pass. The owner is free to skip a question that has no good answer, and a skipped question does not count.
6. **The owner gives the letters through a command of the pass script, in the terminal.** It shows one question at a time and saves each letter at once. No model takes part.
7. **The same batch is scored again after a change to recall, and the owner calls for a new batch.** Each scoring of a batch is a look with a number, and the record of a result names its look. The pass mark is the same for each look.
8. **The letters of the owner on a batch stay out of the store while the batch is in use.** The pass script writes no feedback record for a run on a question of a batch. When the owner retires a batch, its answered questions join the teaching set.
9. **The first half of the done-when is counted on the teaching questions.** After the lessons are approved, the teaching questions run twice more: with no recall, and with recall. For the questions that got a correction, code counts how many give the letter of the owner in each pass. The half holds when the pass with recall gives it on more of them. The two counts are also the reported number of how often a correction comes back.

### Considered

- **A split by a rule over the whole set, after the owner has answered every new question.** Rejected by the owner: about 40 test questions are left, and the owner knows every test answer at the review of the lessons.
- **Two halves that teach each other.** Rejected by the owner: two paid distiller runs, two reviews and two stores, and the owner knows the test answers at both reviews.
- **A batch of 60 questions,** as the choice test had it. Rejected by the owner: in the simulation a real gain misses the mark about every second time.
- **One run for each test question.** Rejected by the owner: every flip counts in full, for the mark and for the answering.
- **The owner answers all 100 questions.** Rejected by the owner: most of those letters change nothing in the verdict.
- **The letters through a file, or through a chat session.** Rejected by the owner: a file shows every question at once and breaks on a typing slip, and the agent of a chat session is able to read the letters of the runs.
- **A new batch for every attempt.** This was the agent's recommendation. The owner chose to score the same batch again first, and to call for a new batch when the owner finds it necessary.
- **No rule for a second attempt.** Not taken: the decision then falls when a result is on the table.
- **A fixed lead in the whole score as the pass mark,** such as 10 more matching letters of 100. Rejected: its chance depends on how often a run flips, and nobody has measured that.

### Consequences

- The pass script gets what these rules need: a file for a batch, three runs for a question, the list of the differing questions, the command for the letters, the count of the mark, and the refusal of records for a batch. No kernel code changes.
- Point 4 of the choice test changes. The new questions are the test batch, and the owner gives a letter where the passes differ. A line of why is not needed for the score.
- The full score of a test pass stays unknown unless the owner answers the rest. Code says by how many letters recall leads, and not how many of the 100 each pass matched. How often the model is right with no recall shows on the teaching questions only.
- The teaching questions are real decisions that the agent framed with a recommendation, and the test questions are drafted. Lessons can carry over worse between the two kinds. A missed mark does not tell that apart from a recall that does not work.
- The quality of the drafted questions decides what the experiment is worth, and no test checks it. Questions that are near copies of each other make the test look stronger than it is.
- A look after the first is less strict than 1 time in 100, and nobody can say by how much. From the second look on, the owner knows letters of the batch at the review of the lessons. The distiller of a second look is able to read the runs on the batch questions, with the letters of the model and with no letter of the owner.
- Whether a pass on a later look closes milestone 2 is the decision of the owner at that time.
- The mark is hard to meet. In the simulation, with the model right on 65 questions of 100, a recall that fixes half of the wrong answers passes in 44 of 100 cases.
- Both test passes are 600 runs of the choice workflow, and each run is one model call. How long one run takes is not measured.
- The numbers of the simulation rest on assumed rates. The first teaching pass gives the first measured rate.

### Review when

The first teaching pass shows a model that is right so often that fewer than 7 differing questions are likely, a batch misses the mark twice, the design docs do not give a batch of good questions, a second person gives answers, or 600 runs take longer than is practical.
