# choice-scoring Specification

## Purpose

How the question set holds the lettered answers of the owner, how one pass runs the set through the choice workflow and prints the score, and how the feedback records of a pass are written from the answers of the owner.

## Requirements

### Requirement: The question set holds the lettered answers of the owner

The question set SHALL be one JSON file, `eval/choice/questions.json`. It SHALL hold one entry for each entry of a question ledger under `openspec/changes/` that is a question, that the owner answered with one of its own letters, that offers at least two options, and that is settled.

#### Scenario: The set holds the answers of the four ledgers
- **WHEN** the question set is read
- **THEN** it holds 42 entries: 7 from the ledger of `add-gate-ui`, 17 from `add-project-artifacts`, 9 from `add-snapshots` and 9 from `add-choice-workflow`

### Requirement: An entry holds the question and the answer of the owner, and nothing of the agent

An entry of the set SHALL hold an id that is unique in the set, its source (the ledger and the id of the ledger entry), its scope, the question, the lettered options in the order of the ledger, the letter of the owner, and the words of the owner where the ledger has them. An entry SHALL NOT hold the recommendation, the reason or a prediction of the agent.

#### Scenario: An entry names its source
- **WHEN** the entry of the first question of `add-choice-workflow` is read
- **THEN** it names that ledger and the entry `q1`, and it holds three options, the letter `b` and the words of the owner

#### Scenario: An entry with no words of the owner holds none
- **WHEN** the owner answered a ledger question with a plain letter
- **THEN** the entry of the set holds the letter and no words

#### Scenario: No entry holds a field of the agent
- **WHEN** the question set is read
- **THEN** no entry holds a recommendation, a reason or a prediction

### Requirement: The script refuses a question set that it cannot use

The script `eval/choice.py` SHALL check the question set when it reads it, and it SHALL stop with an error that names the entry and what is wrong. It SHALL refuse two entries with the same id, an entry with fewer than two or more than four options, an entry whose letter is not one of its options, and an entry that holds a recommendation, a reason or a prediction.

#### Scenario: Two entries with the same id are refused
- **WHEN** the set holds two entries with the id `add-gate-ui/q3`
- **THEN** reading the set fails, and the error names that id

#### Scenario: A letter that is no option is refused
- **WHEN** an entry offers `a` and `b`, and its letter is `c`
- **THEN** reading the set fails, and the error names the entry and the letter

#### Scenario: An entry with a recommendation is refused
- **WHEN** an entry holds the field `recommended`
- **THEN** reading the set fails, and the error names the entry and the field

### Requirement: A run of the pass gets only the question and its options

For each question, the script SHALL start one run of the choice workflow, in a store of its own. The question of the run SHALL be the JSON object that the workflow takes, built from the entry: the question and its options, and nothing else of the entry. With `--slot recall=<name>`, the script SHALL start every run of the pass with that flag. With no such flag, it SHALL start every run with no slot.

#### Scenario: The question of a run holds no answer
- **WHEN** the script builds the start of a run for an entry
- **THEN** the question of the run is a JSON object with the question and the options of the entry, and it holds no letter of the owner, no words of the owner, no id and no source

#### Scenario: A pass with a slot passes the flag
- **WHEN** the script builds the start of a run for a pass with `--slot recall=choice-lessons`
- **THEN** the arguments of `loom start` hold `--slot recall=choice-lessons`

#### Scenario: A pass with no slot passes no flag
- **WHEN** the script builds the start of a run for a pass with no slot
- **THEN** the arguments of `loom start` hold no `--slot`

### Requirement: A run sees the options in an order that the id of the question fixes

The script SHALL give the options of an entry to its run in an order that depends only on the id of the entry, under the letters from `a` on. The same entry SHALL get the same order in every pass. The script SHALL translate the letter that a run gave back to the letter of the entry before it compares the two.

#### Scenario: The order of an entry is the same in every pass
- **WHEN** the script builds the question of a run for the same entry twice
- **THEN** both questions hold the same option under each letter

#### Scenario: Every option of the entry reaches the run
- **WHEN** the script builds the question of a run for an entry with three options
- **THEN** the question holds the letters `a`, `b` and `c`, and each option of the entry stands under one of them

#### Scenario: The order does not follow the entry everywhere
- **WHEN** the script builds the questions of all entries of the set
- **THEN** in at least one of them the option of the owner stands under another letter than in the entry

#### Scenario: The letter of a run is translated back
- **WHEN** the letter of the owner is `a` in the entry, the run saw that option under `c`, and the run gave `c`
- **THEN** the run counts as a match

### Requirement: A pass runs only the named questions on request

With `--only <id>...`, the script SHALL run only the named questions. It SHALL refuse an id that the set does not hold, before it starts a run.

#### Scenario: An unknown id is refused
- **WHEN** a person names an id with `--only` that the set does not hold
- **THEN** the script stops with an error that names the id, before it starts a run

### Requirement: A pass prints how many letters match

After a pass, the script SHALL print how many runs gave the letter of the owner, of how many questions, and how many runs gave no answer. A run gives no answer when it is not delivered, or when its `answer.json` cannot be read. The script SHALL also print under which letter the runs of the pass most often saw the option of the owner, and in how many of them.

#### Scenario: The score counts the matching letters
- **WHEN** a pass has three questions with the owner's letters `b`, `c` and `a`, and its runs gave `b`, `a` and no answer
- **THEN** the script prints that 1 of 3 letters match, and that 1 run gave no answer

#### Scenario: A run that is not delivered gives no answer
- **WHEN** a run of the pass ended with a status other than delivered
- **THEN** the run counts as no answer, and it is no match

#### Scenario: The most common letter is printed
- **WHEN** the runs of a pass saw the option of the owner under `a`, `a` and `b`
- **THEN** the script prints that `a` held the owner's option in 2 of 3 questions

### Requirement: The feedback records of a pass come from the answers of the owner

The script SHALL write one feedback record for a run of a pass, from the entry of its question, with the author kind `person`. A run that gave the letter of the owner gets an `accept` on `answer.json`. A run that gave another letter gets a correction of the field `choice` of the item `choice` of `answer.json`, with the letter of the owner's option, as the run saw it, as its value and the words of the owner as its reason. The script SHALL store the records of a run with `loom feedback import`.

#### Scenario: A match gives an accept
- **WHEN** a run gave the letter `a`, and the run saw the option of the owner under `a`
- **THEN** the record of the run is an accept on `answer.json` with the author kind `person`, with no value and no reason

#### Scenario: A miss gives a correction with the words of the owner
- **WHEN** a run gave the letter `a`, the run saw the option of the owner under `b`, and the entry holds words of the owner
- **THEN** the records of the run equal the shared file `cmd/loom/testdata/choice-records.json`: one correction of the field `choice` of the item `choice` to `b`, with those words as its reason and the author kind `person`

### Requirement: A run with no reason to give gets no record

A run that gave another letter than the owner, on a question with no words of the owner, SHALL get no record, and the script SHALL list each such question. A run that gave no answer SHALL get no record.

#### Scenario: A miss with no words gives no record
- **WHEN** a run gave the letter `a`, the letter of the owner is `c`, and the entry holds no words of the owner
- **THEN** the run gets no record, and the script lists the id of the question

#### Scenario: A run with no answer gives no record
- **WHEN** a run of the pass gave no answer
- **THEN** the run gets no record

### Requirement: A second call stores only the records that are new

The script SHALL store the records of a run of a pass once. A later `records` call on the same pass SHALL store nothing for a run whose records it stored before, and it SHALL store the records of each other run that has records now.

#### Scenario: A run that is stored is left out
- **WHEN** the script picks the runs to store for a pass, and the records of one of its runs were stored by an earlier call
- **THEN** that run is not picked, and the other runs with records are

#### Scenario: A miss that got words since is stored
- **WHEN** a run was a miss on an entry with no words of the owner, the owner added words to the entry, and the script picks the runs to store again
- **THEN** that run is picked, with a correction that holds those words as its reason

### Requirement: The kernel stores the records that the script writes

`loom feedback import` SHALL store the shared file of records, `cmd/loom/testdata/choice-records.json`, on a run whose topology declares the field `choice` as the choice workflow does, and whose step returned `answer.json`.

#### Scenario: The shared file of records is imported
- **WHEN** a person runs `loom feedback import <run> cmd/loom/testdata/choice-records.json` for such a run
- **THEN** the command prints one id, and `loom feedback list <run>` shows a correction of the field `choice` to `b` with its reason
