# recall-test Specification

## Purpose

How code counts the two halves of the done-when of milestone 2 on the CVE cases: whether a correction changes the next answer on the teaching cases, and whether runs with recall meet the pass mark on the test cases.

## Requirements

### Requirement: The count on the teaching cases shows whether a correction changed the next answer

The command `corrected <first> <without> <with>` of `eval/cve.py` SHALL take three passes over the set `teach`. A corrected case is a case whose run in the first pass gave another severity than Red Hat. The command SHALL print the number of corrected cases, and how many of them give the Red Hat severity in the pass with no recall and in the pass with recall.

#### Scenario: The count names the corrected cases and both matches
- **WHEN** the first pass missed on 40 cases, the pass with no recall gives the Red Hat severity on 6 of those, and the pass with recall on 19
- **THEN** the command prints 40 corrected cases, 6 of 40 with no recall and 19 of 40 with recall

#### Scenario: A run with no answer is no corrected case
- **WHEN** the run of a case in the first pass gave no answer
- **THEN** the case is not among the corrected cases

### Requirement: The first half of the done-when holds when recall matches more corrected cases

The command `corrected` SHALL print that the first half of the done-when holds when the pass with recall gives the Red Hat severity on more of the corrected cases than the pass with no recall. It SHALL print that the half does not hold otherwise.

#### Scenario: More matches with recall hold
- **WHEN** the pass with no recall gives the Red Hat severity on 6 of 40 corrected cases, and the pass with recall on 19
- **THEN** the command prints that the first half holds

#### Scenario: Equal counts do not hold
- **WHEN** both later passes give the Red Hat severity on 8 of the corrected cases
- **THEN** the command prints that the first half does not hold

### Requirement: The count on the teaching cases refuses a pass that it cannot use

The command `corrected` SHALL stop with an error that says what is wrong, and print no count, when one of the three passes is not over the set `teach`, when the first or the second pass was made with a slot, when the third pass was made with no slot, or when one of the passes holds no result for a case of the set.

#### Scenario: A test pass is refused
- **WHEN** one of the three labels names a pass over the set `test-1`
- **THEN** the command stops with an error that names that pass and its set

#### Scenario: A pass with recall in the place of the pass with none is refused
- **WHEN** the second pass was made with `--slot recall=cve-lessons`
- **THEN** the command stops with an error that names that pass and its slot

#### Scenario: A pass that is not complete is refused
- **WHEN** the third pass holds results for 60 of the 100 teaching cases
- **THEN** the command stops with an error that says how many cases have no result

### Requirement: Code counts the wins and the losses of recall

The command `verdict <without> <with>` SHALL take two passes over the same test set: the first made with no slot, and the second made with a slot. A case differs when exactly one of the two passes gives the Red Hat severity. Recall wins a differing case when the pass with recall is the one that matches, and loses it otherwise. A run with no answer is no match. The command SHALL print the wins, the losses, and how many of the cases each pass matched.

#### Scenario: Wins and losses are counted over the differing cases
- **WHEN** of five cases both passes match the first, neither matches the second, only the pass with recall matches the third and the fourth, and only the pass with no recall matches the fifth
- **THEN** the command prints 2 wins and 1 loss, 2 of 5 matches with no recall and 3 of 5 with recall

#### Scenario: A run with no answer is no match
- **WHEN** the run of a case gave no answer in the pass with recall, and the pass with no recall gives the Red Hat severity
- **THEN** the case is a loss

### Requirement: The pass mark is the chance of nine wins of ten

Recall SHALL meet the pass mark when it wins so many of the differing cases that two equal passes would reach that number of wins at most 11 times in 1,024. Code SHALL compute the number of wins that is needed for any number of differing cases. With fewer than 7 differing cases the mark SHALL NOT be met. The command `verdict` SHALL print the number of wins that is needed, and whether the mark is met.

#### Scenario: Nine wins of ten meet the mark
- **WHEN** two test passes give 9 wins and 1 loss
- **THEN** the command prints that 9 wins are needed, and that the mark is met

#### Scenario: Eight wins of ten miss the mark
- **WHEN** two test passes give 8 wins and 2 losses
- **THEN** the command prints that 9 wins are needed, and that the mark is not met

#### Scenario: Seven wins of seven meet the mark
- **WHEN** two test passes give 7 wins and no loss
- **THEN** the command prints that the mark is met

#### Scenario: Fewer than seven differing cases miss the mark
- **WHEN** two test passes give 6 wins and no loss
- **THEN** the command prints that the mark is not met, because fewer than 7 cases differ

#### Scenario: The count holds for many differing cases
- **WHEN** 100 cases differ
- **THEN** 62 wins are needed: 62 wins meet the mark, and 61 do not

### Requirement: No verdict comes from passes that the test does not allow

The command `verdict` SHALL stop with an error that says what is wrong, and print no verdict, when the two passes are not over the same test set, when a pass is over the set `teach`, when the first pass was made with a slot, when the second pass was made with no slot, or when one of the passes holds no result for a case of the set.

#### Scenario: A teaching pass is refused
- **WHEN** one of the two labels names a pass over the set `teach`
- **THEN** the command stops with an error that names that pass and its set

#### Scenario: Two passes with no recall are refused
- **WHEN** both passes were made with no slot
- **THEN** the command stops with an error that says that the second pass has no slot

#### Scenario: A pass that is not complete is refused
- **WHEN** the pass with recall holds results for 480 of the 500 test cases
- **THEN** the command stops with an error that says that 20 cases have no result
