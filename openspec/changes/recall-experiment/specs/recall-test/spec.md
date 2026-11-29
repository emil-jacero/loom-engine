# Spec Delta

## Purpose

How the pass script holds a test batch of questions that the owner has not answered, runs each question three times in a pass, takes the letters of the owner for the questions where a pass with recall and a pass with no recall differ, and counts the pass mark of the recall experiment. It also says how the script counts, on the teaching questions, whether a correction changed the next answer.

## ADDED Requirements

### Requirement: A test batch is a file of questions that holds no answer

A test batch SHALL be one JSON file, `eval/choice/batch-<n>.json`, with a list of entries. An entry SHALL hold an id that is unique in the batch and that the question set does not hold, its source, its scope, the question, and two to four lettered options. It SHALL NOT hold a letter or words of the owner, or a recommendation, a reason or a prediction of the agent. The script SHALL check a batch when it reads it, and SHALL stop with an error that names the entry and what is wrong.

#### Scenario: The first batch holds 100 questions
- **WHEN** the batch `eval/choice/batch-1.json` is read
- **THEN** it holds 100 entries, each with one of the scopes `product`, `architecture` and `program-design`, and each of those scopes has at least 20 entries

#### Scenario: An entry with a letter is refused
- **WHEN** an entry of a batch holds the field `letter`
- **THEN** reading the batch fails, and the error names the entry and the field

#### Scenario: An id of the question set is refused
- **WHEN** an entry of a batch has an id that an entry of the question set has
- **THEN** reading the batch fails, and the error names the id

#### Scenario: Two entries with the same id are refused
- **WHEN** a batch holds two entries with the same id
- **THEN** reading the batch fails, and the error names that id

#### Scenario: An entry with five options is refused
- **WHEN** an entry of a batch offers five options
- **THEN** reading the batch fails, and the error names the entry

#### Scenario: An entry with a recommendation is refused
- **WHEN** an entry of a batch holds the field `recommended`
- **THEN** reading the batch fails, and the error names the entry and the field

### Requirement: A pass over a batch runs each question three times

With `--batch <n>`, the command `run` SHALL make a pass over the batch `<n>`: three runs of the choice workflow for each question, question by question, in the order of the batch. The question of each run SHALL be built as for a pass over the question set. With `--slot recall=<name>`, the script SHALL start every run of the pass with that flag, and with no such flag it SHALL start every run with no slot.

#### Scenario: Each question gets three runs
- **WHEN** the script plans a pass over a batch with two questions
- **THEN** the plan holds six runs: three for the first question, then three for the second

#### Scenario: The three runs of a question get the same question
- **WHEN** the script builds the starts of the three runs of one question
- **THEN** the three questions are the same JSON object, and it holds no id and no source

#### Scenario: A batch pass with a slot passes the flag to every run
- **WHEN** the script builds the starts of a pass over a batch with `--slot recall=choice-lessons@2`
- **THEN** the arguments of every `loom start` hold `--slot recall=choice-lessons@2`

### Requirement: A pass over a batch takes the whole batch

The script SHALL refuse `--only` together with `--batch`, and a batch that has no file. It SHALL then start no run.

#### Scenario: Named questions are refused for a batch
- **WHEN** a person gives `--only` together with `--batch`
- **THEN** the script stops with an error, before it starts a run

#### Scenario: A batch with no file is refused
- **WHEN** a person gives `--batch 7`, and `eval/choice/batch-7.json` does not exist
- **THEN** the script stops with an error that names the file, before it starts a run

### Requirement: The answer of a batch pass for a question is the letter of at least two runs

For each question of a pass over a batch, the answer of the pass SHALL be the letter that at least two of its three runs gave, as a letter of the entry. When no letter comes twice, the pass SHALL have no answer for that question. A run that is not delivered, or whose `answer.json` cannot be read, gives no letter. After a pass over a batch, the script SHALL print for how many questions the pass has an answer, and for how many it has none.

#### Scenario: Two equal letters give the answer
- **WHEN** the three runs of a question gave `a`, `a` and `c`
- **THEN** the answer of the pass for that question is `a`

#### Scenario: Three different letters give no answer
- **WHEN** the three runs of a question gave `a`, `b` and `c`
- **THEN** the pass has no answer for that question

#### Scenario: One run with no letter leaves the answer of the two others
- **WHEN** the three runs of a question gave `b`, no letter and `b`
- **THEN** the answer of the pass for that question is `b`

#### Scenario: Two runs with no letter give no answer
- **WHEN** the three runs of a question gave `b`, no letter and no letter
- **THEN** the pass has no answer for that question

#### Scenario: The letters of the runs are translated back before they are compared
- **WHEN** two runs of a question gave the letter under which they saw the option `a` of the entry
- **THEN** the answer of the pass for that question is `a`

#### Scenario: A batch pass prints how many questions have an answer
- **WHEN** a pass over a batch has an answer for two of its three questions
- **THEN** the script prints that 2 of 3 questions have an answer and that 1 has none

### Requirement: The script writes no feedback record for a batch

The command `records` SHALL refuse a pass over a batch, with an error that names the pass, and it SHALL store nothing.

#### Scenario: The records of a batch pass are refused
- **WHEN** a person runs `records` for a pass that was made with `--batch 1`
- **THEN** the script stops with an error that names the pass, and it imports no record

### Requirement: The owner answers the questions where two batch passes differ

The commands `answer` and `verdict` SHALL take two passes: first a pass with no recall, then a pass with recall. Both SHALL be passes over the same batch, the first made with no slot and the second with a slot. The script SHALL refuse any other pair, with an error that says what is wrong. A question differs in answer when the answers of the two passes are not the same: two different letters, or a letter and no answer.

#### Scenario: Two different letters differ
- **WHEN** the answers of the two passes for a question are `a` and `b`
- **THEN** the question differs in answer

#### Scenario: A letter and no answer differ
- **WHEN** one pass has the answer `a` for a question and the other has none
- **THEN** the question differs in answer

#### Scenario: The same letter does not differ
- **WHEN** the answers of the two passes for a question are both `c`
- **THEN** the question does not differ in answer

#### Scenario: Two passes with no answer do not differ
- **WHEN** neither pass has an answer for a question
- **THEN** the question does not differ in answer

#### Scenario: Passes over two batches are refused
- **WHEN** the first pass is over batch 1 and the second is over batch 2
- **THEN** the script stops with an error that names both batches

#### Scenario: A first pass with a slot is refused
- **WHEN** the first pass of the pair was made with a slot
- **THEN** the script stops with an error that names the pass

#### Scenario: A pass over the question set is refused
- **WHEN** one pass of the pair is a pass over the question set
- **THEN** the script stops with an error that names the pass

### Requirement: The owner gives the letters one question at a time

The command `answer` SHALL ask for each question of the batch that differs in answer and that has neither a letter of the owner nor a skip, in the order of the batch. For a question it SHALL print its place among the questions that differ, the question, and its options under the letters and in the order that the runs saw. It SHALL print no letter that a run gave.

#### Scenario: Only the open questions that differ are asked
- **WHEN** three questions of a batch differ in answer, and the answers file holds a letter for the first of them
- **THEN** the command asks the second and the third, in the order of the batch, and no other question

#### Scenario: The place of a question is shown
- **WHEN** the command asks the second of three questions that differ in answer
- **THEN** its text says that this is question 2 of 3

#### Scenario: The options stand under the letters that the runs saw
- **WHEN** the runs of a question saw the option `a` of the entry under the letter `c`
- **THEN** the text of the question shows that option under `c`

#### Scenario: The text of a question holds no letter of a run
- **WHEN** the command builds the text of a question whose two passes gave `a` and `b`
- **THEN** the text names neither answer, and it does not say which pass gave which

### Requirement: A typed letter is saved at once, beside the batch

The owner types one of the offered letters, with words after it or with none, or `s` for a skip. The script SHALL refuse any other text and ask the same question again. It SHALL save each answer at once to the answers file of the batch, `eval/choice/batch-<n>.answers.json`, under the id of the question, with the letter as a letter of the entry. It SHALL NOT change the batch file.

#### Scenario: A typed letter is saved as a letter of the entry
- **WHEN** the owner types `c` for a question whose runs saw the option `a` of the entry under `c`
- **THEN** the answers file holds the letter `a` under the id of the question

#### Scenario: Words after the letter are kept
- **WHEN** the owner types a letter that is offered, followed by words
- **THEN** the answers file holds the letter and those words

#### Scenario: A skip is saved
- **WHEN** the owner types `s`
- **THEN** the answers file holds a skip under the id of the question, and no letter

#### Scenario: A letter that is not offered is refused
- **WHEN** a question offers two options, and the owner types `c`
- **THEN** nothing is saved, and the same question is asked again

#### Scenario: An answer is saved at once
- **WHEN** the owner has answered one question, and the command ends before the next answer
- **THEN** the answers file holds that answer, and a second call asks the next open question

#### Scenario: The batch file stays as it is
- **WHEN** the owner has answered a question
- **THEN** the content of the batch file is the same as before

### Requirement: Code counts the wins and the losses of recall

The command `verdict` SHALL count each question of the batch once. A question is a win when only the pass with recall has the letter of the owner as its answer, and a loss when only the pass with no recall has it. Every other question is neither: both passes match, no pass matches, or the owner skipped it. No answer of a pass is no match. The script SHALL print the wins, the losses and the skipped questions.

#### Scenario: A question that only the pass with recall matches is a win
- **WHEN** the letter of the owner is `b`, the pass with recall has the answer `b` and the pass with no recall has `a`
- **THEN** the question is a win

#### Scenario: A question that only the pass with no recall matches is a loss
- **WHEN** the letter of the owner is `a`, the pass with no recall has the answer `a` and the pass with recall has `b`
- **THEN** the question is a loss

#### Scenario: A question that no pass matches is neither
- **WHEN** the letter of the owner is `c`, and the passes have the answers `a` and `b`
- **THEN** the question is no win and no loss

#### Scenario: No answer of a pass is no match
- **WHEN** the letter of the owner is `a`, the pass with recall has the answer `a` and the pass with no recall has none
- **THEN** the question is a win

#### Scenario: A skipped question is neither
- **WHEN** the owner skipped a question that differs in answer
- **THEN** the question is no win and no loss, and the script counts it as skipped

#### Scenario: The counts are printed
- **WHEN** a pair of passes has 9 wins, 1 loss and 2 skipped questions
- **THEN** the script prints those three numbers

### Requirement: The pass mark is the chance of nine wins of ten

Recall SHALL meet the pass mark when its wins are at least the number that the sum of wins and losses needs. That number is the smallest count of wins that two equal passes reach at most 11 times in 1,024, where a question that differs is a win or a loss with the same chance. With fewer than 7 wins and losses in all, the mark SHALL NOT be met. The command `verdict` SHALL print the number of wins that is needed, and whether the mark is met.

#### Scenario: The wins that are needed follow the table
- **WHEN** the wins and losses are 7, 10, 14, 16 and 20 in all
- **THEN** the wins that are needed are 7, 9, 12, 13 and 16

#### Scenario: Fewer than seven cannot meet the mark
- **WHEN** a pair of passes has 6 wins and no loss
- **THEN** the script prints that the mark is not met

#### Scenario: Nine wins and one loss meet the mark
- **WHEN** a pair of passes has 9 wins and 1 loss
- **THEN** the script prints that 9 wins are needed and that the mark is met

#### Scenario: Eight wins and two losses do not meet the mark
- **WHEN** a pair of passes has 8 wins and 2 losses
- **THEN** the script prints that 9 wins are needed and that the mark is not met

### Requirement: No verdict comes while a letter is missing

While a question that differs in answer has neither a letter of the owner nor a skip, the command `verdict` SHALL print how many questions wait for a letter, and it SHALL print no count of wins and no verdict.

#### Scenario: An open question holds the verdict back
- **WHEN** three questions differ in answer, and the answers file holds a letter for two of them
- **THEN** the script prints that 1 question waits for a letter, and it prints no verdict

### Requirement: The count on the teaching questions shows whether a correction changed the next answer

The command `corrected` SHALL take three passes over the question set: a first pass, then a later pass with no recall and a later pass with recall. A question is corrected when its run in the first pass gave another letter than the owner, and its entry holds words of the owner. The script SHALL print how many questions are corrected, how many of them get the letter of the owner in each later pass, and whether the pass with recall matches more of them.

#### Scenario: The corrected questions are counted in both later passes
- **WHEN** the first pass missed two questions with words of the owner and matched a third, the later pass with no recall matches one of the two, and the later pass with recall matches both
- **THEN** the script prints 2 corrected questions, 1 match with no recall and 2 with recall, and that the pass with recall matches more

#### Scenario: A miss with no words is no corrected question
- **WHEN** the first pass missed a question whose entry holds no words of the owner
- **THEN** the question is not counted as corrected

#### Scenario: An equal count is not more
- **WHEN** both later passes match one of two corrected questions
- **THEN** the script prints that the pass with recall does not match more

### Requirement: The count on the teaching questions refuses a pass that it cannot use

The command `corrected` SHALL refuse a pass over a batch, a later pass with no recall that was made with a slot, a later pass with recall that was made with no slot, and a later pass that did not run a corrected question.

#### Scenario: A pass over a batch is refused
- **WHEN** one of the three passes is a pass over a batch
- **THEN** the script stops with an error that names the pass

#### Scenario: A later pass that left a corrected question out is refused
- **WHEN** a later pass did not run a question that is corrected
- **THEN** the script stops with an error that names the pass and the question
