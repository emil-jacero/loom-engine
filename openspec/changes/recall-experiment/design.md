# Design

## Context

See `proposal.md` for the reason. ADR 0016 holds the rules of the experiment, and ADR 0014 says where the test runs. This design says how the pass script carries those rules.

Four facts of today shape it:

- The pass script, `eval/choice.py`, makes a pass over the question set: one run for each question, in the store `.loom/choice`. It keeps the results of a pass in `.loom/choice/passes/<label>.json`. Its command `records` writes one feedback record for every run of a pass.
- The script refuses an entry of the question set whose letter is not one of its options. So a question with no answer cannot live in the set.
- `loom start` takes `--slot recall=<name>@<revision>`, and the script hands the value of its flag to `loom start` as it is. So every run of a pass can read one fixed revision of the lessons.
- A distiller run reads every run of the choice workflow in the store, and every feedback record of those runs (spec `snapshots`). A letter of the owner reaches the lessons only through a feedback record.

No pass has run. How often the model is right with no recall is not known, and how long one run takes is not measured.

## Goals / Non-Goals

**Goals:**

- The pass script holds a test batch, runs it three times for each question, and writes no feedback record for it.
- The owner gives letters only where two passes differ, one question at a time, and sees no letter of a run.
- Code counts the wins, the losses and the pass mark, and it gives no verdict while a letter is missing.
- Code counts on the teaching questions whether a correction changed the next answer.
- The rules of the experiment stand in one file that is committed before the first pass.

**Non-Goals:**

- A real run of any kind. The build and its tests call no model and start no `loom`.
- A test of how the commands join their functions. The seam is the functions (q7). The teaching passes run every join for real before a test question runs.
- Code that knows the number of a look. The rule file and the result file carry it.
- A flag for the number of runs. A pass over the set has one run for each question, and a pass over a batch has three.
- A way to change a saved letter through the command. The owner edits the answers file.

## Decisions

### Decided by the owner

Each line names its entry in `questions.yaml`.

- **The split (q1).** The questions that the owner has answered teach. A new batch tests, and the owner answers it after both test passes.
- **The size (q2).** A batch holds 100 questions.
- **The runs (q3).** Each test question runs three times in each test pass. The letter of at least two runs is the answer of the pass.
- **Which questions the owner answers (q4).** Only those where the two test passes gave different answers.
- **How the owner answers (q5).** Through a command of the pass script in the terminal, one question at a time.
- **After a miss (q6).** The same batch is scored again after a change to recall. The owner calls for a new batch. The agent recommended a new batch for every attempt.
- **The seam (q7).** The functions of the pass script, called from the Python unit tests in `eval/test_choice.py`.
- **The record (q8).** ADR 0016 is new, and ADR 0014 has its edit. Both were written in explore.

### Choices of the agent in explore

- **E1. The pass mark (c1).** Code counts only the questions where one pass matches the letter of the owner and the other does not. Recall meets the mark when its wins reach a count that two equal passes reach at most 11 times in 1,024, the chance of the MVP's 9 wins of 10. Fewer than 7 such questions cannot meet it. A fixed lead in the whole score was not taken: its chance depends on how often a run flips, and nobody has measured that.
- **E2. The first half of the done-when (c2).** After the lessons are approved, the teaching questions run twice more, with no recall and with recall. For the corrected questions, code counts how many get the letter of the owner in each pass. The half holds when the pass with recall matches more of them. The same counts are the reported number of how often a correction comes back.
- **E3. The teaching set (c3).** It grows by the rule of the spec `choice-scoring`: every lettered answer of the owner in a question ledger.
- **E4. A file for each batch (c4).** `eval/choice/batch-1.json`, with entries in the form of the set and no letter. A7 changes one sentence of this choice: the letters go to a second file.
- **E5. The letters stay out of the store (c5).** The script writes no feedback record for a run on a question of a batch.
- **E6. The draft of the batch (c6).** The build drafts the 100 questions from the design docs, as one slice, before any pass.
- **E7. A skip (c7).** The owner is free to skip a question that has no good answer. A skipped question is no win and no loss.
- **E8. The order of the options (c8).** The owner sees the options under the letters and in the order that the runs saw.
- **E9. The order of the steps (c9).** See "How the experiment goes".
- **E10. A look (c10).** Each scoring of a batch is a look with a number. A look after the first is recorded as less strict than 1 time in 100.
- **E11. Two files outside the spec (c11).** The rules go to `eval/choice/rules.md`, and the result to `eval/choice/result.md`.

### The finding of the simulation

The explore tried the pass mark of E1 on assumed rates, with a throwaway script. The script, its output and a note are in `evidence/01-pass-mark-simulation/`. It calls no model.

- The table of the mark: 7 of 7, 8 of 8, 9 of 9, 9 of 10, 10 of 11, 11 of 12, 12 of 13, 12 of 14, 13 of 15, 13 of 16, 16 of 20, 19 of 25 and 22 of 30.
- With the model right on half of the questions, a recall that fixes half of the wrong answers meets the mark in 89 of 100 cases, on 100 questions with three runs. With one run it is 74, and on 60 questions with one run it is 45.
- With the model right on 65 questions of 100, the same recall meets the mark in 44 of 100 cases.

The rates are assumed. The numbers show how the mark behaves, and not what the experiment will give.

### Assumptions from propose

No answer of the owner states these. The plan gate shows each one.

- **A1. The capability (p1).** The new behaviour goes to one new capability, `recall-test`. Four requirements of `choice-scoring` change, because they spoke of every pass and now speak of a pass over the question set.
- **A2. The commands (p2).** `run <label> --batch <n>` makes a pass over a batch. `answer <without> <with>` takes the letters of the owner. `verdict <without> <with>` prints the count and the verdict. `corrected <first> <without> <with>` prints the count on the teaching questions. Each argument but `<n>` is the label of a pass.
- **A3. A pass over a batch (p3).** It runs the three runs of a question one after the other, then goes to the next question, in the store `.loom/choice`. Its file keeps the number of the batch and the three runs of each question. It prints for how many questions it has an answer. It refuses `--only`.
- **A4. Which pairs of passes count (p4).** `answer` and `verdict` take two passes over the same batch, the first made with no slot and the second with a slot. The script refuses every other pair. It does not check that both passes with recall name the same revision: the owner types the flag, and the rule file says which.
- **A5. A batch entry (p5).** Its id is `batch-1/001` to `batch-1/100`. Its source names the batch and its place. Its scope is `product`, `architecture` or `program-design`, and each scope has at least 20 questions. The scope `flow` of the ledgers is left out: such a question is about the work on a change, and the design docs give none.
- **A6. What the owner types (p6).** One offered letter, with words after it or with none, or `s` for a skip. The command asks again on any other text. The end of the input ends the command, and every saved answer stays.
- **A7. The answers file (p7).** The letters go to `eval/choice/batch-<n>.answers.json`, beside the batch, under the id of each question. The batch file never changes after its commit, so the test of the batch pins for good that no entry holds a letter. This changes one sentence of E4. No task of the build writes this file. It is committed with the result, on the word of the owner.
- **A8. A corrected question (p8).** Its run in the first pass gave another letter than the owner, and its entry holds words. That is the rule by which the script writes a correction today.
- **A9. The look is not in code (p9).** `verdict` prints no number of a look. The person who writes the result gives each look its number, as the rule file says.
- **A10. The draft (p10).** The writer of slice S4 drafts the batch from `docs/design.md`, `docs/roadmap.md`, `docs/architecture.md`, `docs/program-design.md` and the notes under `docs/research/loom-v1/`. A question follows point 2 of ADR 0016. No two questions of the batch ask the same point. The review of verify reads the batch against these rules, because no test checks them.
- **A11. The count of the teaching set.** Today the rule gives 58 entries: the 42 of the set, 8 from the ledger of `add-recall` and 8 from the ledger of this change. An answer of the owner that adds a lettered question to this ledger before the build changes the count, and the spec is then updated.
- **A12. The conversion of the two ledgers.** The builder converts the ledger entries with a YAML parser of its own machine, outside the code of the repo, as the build of the choice workflow did. The test of the set pins the count for each ledger and reads no ledger. An entry holds the letter of the owner and, where the ledger has them, the words of the owner. It holds no recommendation.
- **A13. The docs.** Each slice that adds a command, or changes what `README.md` says, edits `README.md`. Slice S7 writes `eval/choice/rules.md` and edits `docs/roadmap.md` and `docs/research/loom-v1/feedback-architecture.md`. It also corrects the status lines of ADR 0014 and ADR 0016, which say that a change is not planned yet.
- **A14. The order of the two builds.** This build needs nothing of `add-recall`: it touches `eval/` and docs. Both changes edit `README.md` and `docs/research/loom-v1/feedback-architecture.md`, so the pull request that merges second resolves those lines.
- **A15. What only a real run shows.** How often the model is right with no recall, how often a run flips, how long one run takes, and whether the owner's model endpoint serves the model of the choice role. No slice depends on any of them.

## How the experiment goes

The build ends before step 1. Each step that runs a model needs the word of the owner. The rule file states these steps with their commands.

1. A teaching pass with no recall: `run teach-0`.
2. The records: `records teach-0`. The script lists each miss on a question with no words. The owner adds a line of why to those entries, and a second `records teach-0` stores them.
3. One distiller run on the choice workflow, with a slot for the lessons. The owner reviews and approves the lessons.
4. Two more teaching passes: `run teach-1` with no slot, and `run teach-2` with the slot at the approved revision. Then `corrected teach-0 teach-1 teach-2`.
5. Two passes over the batch: `run test-0 --batch 1`, and `run test-1 --batch 1` with the slot at the same revision.
6. The letters: `answer test-0 test-1`.
7. The verdict: `verdict test-0 test-1`. The result is written down with the number of the look.

Steps 1 to 4 touch no test question. They run every command path but the batch path before the batch runs.

## Where the code lives

- `eval/choice.py`: all code of this change. New functions for the read and the check of a batch, the plan of a batch pass, the answer of a pass from three runs, the questions that differ, the text of a question for the owner, the reading of a typed line, the write of the answers file, the count of wins and losses, the number of wins that is needed, the verdict text, and the count on the teaching questions.
- `eval/test_choice.py`: the tests of those functions.
- `eval/choice/questions.json`: 16 more entries.
- `eval/choice/batch-1.json`: the 100 drafted questions.
- `eval/choice/rules.md`: the rules of the experiment.

## Check against the ten principles

The change touches no kernel code and no module. Principles 1 to 9 speak of the kernel, the journal and the steps of a run, and nothing here changes them. Three points are worth a line:

- **7, the kernel knows no workflow.** The rules of the experiment live in an eval script. The kernel learns nothing of a batch, a pass or a mark.
- **8, model output is checked before it counts.** A run that is not delivered, or whose answer cannot be read, gives no letter. The script counts that as no match.
- **10, boring tools.** The script keeps to the standard library of Python. The change adds no dependency.

## Risks / Trade-offs

- **The mark is hard to meet.** With the model right on 65 questions of 100, a recall that fixes half of the wrong answers passes in 44 of 100 cases in the simulation. → The owner chose the size and the three runs with this in view. The first teaching pass gives the first measured rate, before the batch runs.
- **No test checks the quality of the 100 questions.** Questions that are near copies make the test look stronger than it is. → The rules of a question are in ADR 0016 and in the task of S4, the review of verify reads the batch, and the result gate shows it to the owner. The owner is free to skip a bad question.
- **The teaching questions and the test questions differ in kind.** The first are real decisions, and the second are drafted. → A missed mark does not tell this apart from a recall that does not work. ADR 0016 records it.
- **A second look is less strict.** From the second look on, the owner knows letters of the batch at the review of the lessons. → Each look is recorded with its number, and the owner calls for a new batch.
- **The joins of the commands have no test.** The reading of the arguments, the loop that starts the runs and the prompt in the terminal run first in a real pass. → Steps 1 to 4 run them on the teaching questions. A fault in the batch path shows in step 5, where no letter of the owner exists yet, so the pass runs again under a new label.
- **The script does not check the revision of the lessons.** A pass with recall that names another revision than the one before it gives a verdict that mixes two lesson lists. → The rule file names the flag with its revision, and the file of each pass keeps the flag.
- **600 runs take an unknown time.** → The runs are unattended, and a pass keeps its results after every run.

## Slices

### S1: The teaching set grows

Delivers: the scenarios "The set holds the answers of the four ledgers" and "The set holds the answers of the two newer ledgers" of the spec `choice-scoring`.
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: none
Done when: reading `eval/choice/questions.json` gives 58 entries, 8 of them from each of the two newer ledgers, and none holds a field of the agent.

### S2: The count on the teaching questions

Delivers: the requirements "The count on the teaching questions shows whether a correction changed the next answer" and "The count on the teaching questions refuses a pass that it cannot use" of the spec `recall-test`.
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: none
Done when: for three passes over the question set, the count gives the corrected questions and the matches of both later passes, and it refuses a pass over a batch.

### S3: A batch file and its check

Delivers: the scenarios of the requirement "A test batch is a file of questions that holds no answer" of the spec `recall-test`, but "The first batch holds 100 questions".
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: none
Done when: reading a batch gives its entries, and it fails with an error that names the entry for a letter, a field of the agent, an id of the question set, a second entry with the same id, and five options.

### S4: The first batch of 100 questions

Delivers: the scenario "The first batch holds 100 questions" of the spec `recall-test`.
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: S3
Done when: reading `eval/choice/batch-1.json` gives 100 entries with no letter, and each of the three scopes has at least 20 of them.

### S5: A pass over a batch

Delivers: the requirements "A pass over a batch runs each question three times", "A pass over a batch takes the whole batch", "The answer of a batch pass for a question is the letter of at least two runs" and "The script writes no feedback record for a batch" of the spec `recall-test`, and the three requirements of the spec `choice-scoring` that now speak of a pass over the question set.
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: S3
Done when: the plan of a pass over a batch holds three runs for each question, the answer of a pass follows the letter of at least two runs, and the records of a batch pass are refused.

### S6: The letters of the owner

Delivers: the requirements "The owner answers the questions where two batch passes differ", "The owner gives the letters one question at a time" and "A typed letter is saved at once, beside the batch" of the spec `recall-test`.
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: S5
Done when: for two passes over one batch, the script names the open questions that differ in answer, builds the text of a question with no letter of a run, and saves a typed letter as a letter of the entry in the answers file.

### S7: The count of the pass mark

Delivers: the requirements "Code counts the wins and the losses of recall", "The pass mark is the chance of nine wins of ten" and "No verdict comes while a letter is missing" of the spec `recall-test`.
Seam: the functions of `eval/choice.py`, called from the Python unit tests in `eval/test_choice.py`.
Depends on: S6
Done when: 9 wins and 1 loss give a verdict that the mark is met, 8 wins and 2 losses give one that it is not, and an open question that differs gives no verdict.
