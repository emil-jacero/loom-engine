# Tasks

## 1. The teaching set grows

- [ ] 1.1 Change the test of the set file in `eval/test_choice.py` so that it covers the scenarios "The set holds the answers of the four ledgers" and "The set holds the answers of the two newer ledgers" of the spec `choice-scoring`: the count for each of the six ledgers, and 58 entries in all. Verify: the test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 1.2 Add the 16 entries to `eval/choice/questions.json`: every entry of the ledgers `openspec/changes/add-recall/questions.yaml` and `openspec/changes/recall-experiment/questions.yaml` that is a question, that the owner answered with one of its own letters, that offers at least two options, and that is settled. An entry holds its id, its source, its scope, the question, the options, the letter, and the words of the owner where the ledger has them. It holds no recommendation, no reason and no prediction (design A11, A12). Verify: the tests of the set pass, and `eval/choice.py` reads the set with no error.
- [ ] 1.3 Change the line of `README.md` on the question set so that it names the six ledgers and 58 questions. Verify: the line names both numbers.

## 2. The count on the teaching questions

- [ ] 2.1 Add tests to `eval/test_choice.py` for every scenario of the requirements "The count on the teaching questions shows whether a correction changed the next answer" and "The count on the teaching questions refuses a pass that it cannot use" of the spec `recall-test`. Verify: each new test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 2.2 Add the count to `eval/choice.py`, and the command `corrected <first> <without> <with>` that prints it (design A2, A8). Verify: the tests of 2.1 pass, and `python3 eval/choice.py corrected --help` names the three passes.
- [ ] 2.3 Add the command `corrected` to the part of `README.md` on the pass script. Verify: the part names the command and what it prints.

## 3. A batch file and its check

- [ ] 3.1 Add tests to `eval/test_choice.py` for these scenarios of the requirement "A test batch is a file of questions that holds no answer" of the spec `recall-test`: "An entry with a letter is refused", "An id of the question set is refused", "Two entries with the same id are refused", "An entry with five options is refused" and "An entry with a recommendation is refused". Add one test that a batch with two good entries is read. Verify: each new test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 3.2 Add the read and the check of a batch to `eval/choice.py` (design A5). Verify: the tests of 3.1 pass, and the tests of the question set still pass.

## 4. The first batch of 100 questions

- [ ] 4.1 Add a test to `eval/test_choice.py` for the scenario "The first batch holds 100 questions" of the spec `recall-test`: it reads `eval/choice/batch-1.json` through the check of slice 3. Verify: the test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 4.2 Draft `eval/choice/batch-1.json`: 100 design questions of Loom, with the ids `batch-1/001` to `batch-1/100`. Read `docs/design.md`, `docs/roadmap.md`, `docs/architecture.md`, `docs/program-design.md` and the notes under `docs/research/loom-v1/` first. Follow point 2 of ADR 0016 and design A10: two to four options that a careful designer defends, a point that no decision record, spec or doc of the repo settles, no point that a question of `eval/choice/questions.json` asks, no two questions on the same point, no recommendation, and no option that is marked as the better one by its wording or its place. Each question names one of the scopes `product`, `architecture` and `program-design`, and each scope has at least 20 questions. Verify: the test of 4.1 passes.
- [ ] 4.3 Read the whole batch once more against the rules of 4.2, and replace each question that breaks one. Verify: the build report lists how many questions were replaced, and why.

## 5. A pass over a batch

- [ ] 5.1 Add tests to `eval/test_choice.py` for every scenario of the requirements "A pass over a batch runs each question three times", "A pass over a batch takes the whole batch", "The answer of a batch pass for a question is the letter of at least two runs" and "The script writes no feedback record for a batch" of the spec `recall-test`. Verify: each new test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 5.2 Add the flag `--batch <n>` to the command `run` of `eval/choice.py`: three runs for each question, the file of the pass with the number of the batch and the three runs of each question, and the printed count of answers (design A3). The command refuses `--only` with `--batch`. Verify: the tests of 5.1 for the plan and for the answer of a pass go green.
- [ ] 5.3 Make the command `records` refuse a pass over a batch. Verify: the test of 5.1 for the refusal passes.
- [ ] 5.4 Check that the tests of the three changed requirements of the spec `choice-scoring` still pass for a pass over the question set: one run for each question, the printed score and the records. Verify: every test of `eval/test_choice.py` that existed before this change passes unchanged.
- [ ] 5.5 Add `run <label> --batch <n>` to the part of `README.md` on the pass script, with one sentence that the script writes no records for a batch. Verify: the part names the flag and the refusal.

## 6. The letters of the owner

- [ ] 6.1 Add tests to `eval/test_choice.py` for every scenario of the requirements "The owner answers the questions where two batch passes differ", "The owner gives the letters one question at a time" and "A typed letter is saved at once, beside the batch" of the spec `recall-test`. The tests call the functions with typed lines as arguments and with files in a temporary folder. Verify: each new test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 6.2 Add to `eval/choice.py`: the check of a pair of passes, the questions that differ in answer, the open ones among them, the text of a question for the owner, the reading of a typed line, and the write of the answers file (design A4, A6, A7). Verify: the tests of 6.1 pass.
- [ ] 6.3 Add the command `answer <without> <with>`, which joins the functions of 6.2 with the terminal. Verify: `python3 eval/choice.py answer --help` names the two passes, and the tests of 6.1 still pass.
- [ ] 6.4 Add the command `answer` to the part of `README.md` on the pass script, with the name of the answers file. Verify: the part names the command, the letters, the skip and the file.

## 7. The count of the pass mark

- [ ] 7.1 Add tests to `eval/test_choice.py` for every scenario of the requirements "Code counts the wins and the losses of recall", "The pass mark is the chance of nine wins of ten" and "No verdict comes while a letter is missing" of the spec `recall-test`. Verify: each new test runs on its own with `python3 -m unittest` from `eval`.
- [ ] 7.2 Add to `eval/choice.py`: the count of wins, losses and skipped questions, the number of wins that is needed, and the text of the verdict. Add the command `verdict <without> <with>` (design A2, A9). Verify: the tests of 7.1 pass.
- [ ] 7.3 Write `eval/choice/rules.md`: the rules of ADR 0016 as the seven steps of the design section "How the experiment goes", each with its command; the table of the pass mark from 7 to 30 differing questions; which passes take the slot and at which revision; how a look is numbered and recorded; that a letter of a batch never goes into the store; and that each real run needs the word of the owner. Verify: the file names every command of the pass script, and its table agrees with the function of 7.2 for every row.
- [ ] 7.4 Edit `docs/roadmap.md`: the last sentence of the done-when of milestone 2 names ADR 0016 and `eval/choice/rules.md`. Edit `docs/research/loom-v1/feedback-architecture.md`: the lines on the question set and on the pass mark under "How milestone 2 is measured", and open point 4. Add the command `verdict` and the rule file to `README.md`. Verify: no line of the three files says that the pass mark is open.
- [ ] 7.5 Correct the status lines of ADR 0014 and ADR 0016: each names its change as planned, and ADR 0014 no longer says that `add-choice-workflow` is not planned. Change nothing else in the two records. Verify: `git diff` shows only the two status lines.
