# Proposal

## Why

Milestone 2 is done when runs with recall match more of the owner's letters than runs without it, against a pass mark that is set before the first run (`docs/roadmap.md`). The choice workflow and its pass script exist, and the recall workflow is being built. The rules of the test do not exist in code: which questions teach, which questions test, how a test question is run and answered, and how the pass mark is counted. The owner decided those rules in the explore of this change (ADR 0016). This change builds what the pass script needs for them, and it drafts the test questions. It is the seventh and last change of milestone 2.

## What Changes

- **The teaching set grows.** The question set takes the lettered answers of the owner from the two newest question ledgers, by the rule that it has today. It then holds 58 questions.
- **A test batch.** A new file, `eval/choice/batch-1.json`, holds 100 drafted design questions of Loom with no answer. The file never changes after its commit.
- **A pass over a batch.** `eval/choice.py run <label> --batch 1` runs each question of the batch three times. The letter that at least two runs gave is the answer of the pass for that question.
- **No records for a batch.** The script refuses to write feedback records for a pass over a batch, so that no letter of the owner on a test question reaches the lessons.
- **The letters of the owner.** A new command, `answer`, lists the questions where the pass with no recall and the pass with recall gave different answers. It shows one question at a time, with no letter of a run, and saves each letter at once to a file beside the batch.
- **The pass mark.** A new command, `verdict`, counts the wins and the losses of recall over those questions and prints whether the mark is met. The mark is the chance of the MVP's 9 wins of 10: 9 of 10, 12 of 14, 13 of 16, 16 of 20.
- **The count on the teaching questions.** A new command, `corrected`, counts how many corrected questions get the owner's letter in a later pass, with recall and without it. It shows the first half of the done-when.
- **The rule file.** `eval/choice/rules.md` states the steps of the experiment with their commands, the table of the pass mark, and how a second scoring of a batch is recorded.

Out of scope:

- Every real run. The passes, the distiller run and the answering follow the build, by hand, and each needs the owner's word.
- The result of the experiment and its file, `eval/choice/result.md`.
- Any change to the kernel, to a module, to the `loom` commands or to the store.
- A second test batch. The owner calls for one when a second scoring of the first batch is not enough (ADR 0016, point 7).
- A change to the choice workflow or to the recall workflow.
- The move of the answered batch questions into the teaching set. It happens when the owner retires a batch.

## User stories

- As the owner, I want the test questions to stay unanswered until both test passes ran, so that no answer of mine reaches the lessons.
- As the owner, I want to answer only the questions where the two passes differ, so that I spend minutes and not hours.
- As the owner, I want to answer one question at a time and stop at any point, so that a short sitting is enough.
- As the owner, I want code to count the pass mark, so that no person judges the result.
- As the owner, I want to see whether a correction changed the next answer on the same question, so that I know the loop closes before the test batch runs.
- As a person who reads the result later, I want the rules of the experiment in one file that is older than the first pass, so that I trust the mark.

## Capabilities

### New Capabilities

- `recall-test`: how the pass script holds a test batch, runs it three times for each question, takes the letters of the owner for the questions where two passes differ, counts the pass mark, and counts on the teaching questions whether a correction changed the next answer.

### Modified Capabilities

- `choice-scoring`: the question set takes the answers of two more ledgers. Three requirements that speak of every pass now speak of a pass over the question set: one run for each question, the printed score, and the feedback records.

## Impact

- **Code:** `eval/choice.py` and its tests in `eval/test_choice.py`. No other code.
- **Data:** `eval/choice/questions.json` grows from 42 to 58 entries. `eval/choice/batch-1.json` is new. The answers of the owner go to `eval/choice/batch-1.answers.json`, which no task of the build writes.
- **Tests:** Python unit tests only, at the functions of the pass script. No test calls a model, and none starts `loom`.
- **Public contracts:** the commands of the pass script and the form of a batch file. Nothing of the kernel.
- **Breaking:** nothing. Every command and flag of the script that exists today keeps its behaviour for a pass over the question set.
- **Dependencies:** none. The script keeps to the standard library of Python.
- **Order:** the build needs nothing of `add-recall`. The experiment needs the recall workflow, so its first distiller run waits for the merge of `add-recall`.
- **Docs:** `eval/choice/rules.md` (new), `docs/roadmap.md`, `docs/research/loom-v1/feedback-architecture.md`, `README.md`, and the status lines of ADR 0014 and ADR 0016. ADR 0016 and the edit of ADR 0014 were written in explore and travel with this change.
