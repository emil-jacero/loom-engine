# Spec Delta

## MODIFIED Requirements

### Requirement: The question set holds the lettered answers of the owner

The question set SHALL be one JSON file, `eval/choice/questions.json`. It SHALL hold one entry for each entry of a question ledger under `openspec/changes/` that is a question, that the owner answered with one of its own letters, that offers at least two options, and that is settled.

#### Scenario: The set holds the answers of the four ledgers
- **WHEN** the question set is read
- **THEN** it holds 7 entries from the ledger of `add-gate-ui`, 17 from `add-project-artifacts`, 9 from `add-snapshots` and 9 from `add-choice-workflow`

#### Scenario: The set holds the answers of the two newer ledgers
- **WHEN** the question set is read
- **THEN** it holds 8 entries from the ledger of `add-recall` and 8 from `recall-experiment`, and 58 entries in all

### Requirement: A run of the pass gets only the question and its options

For each question of a pass over the question set, the script SHALL start one run of the choice workflow, in a store of its own. The question of a run SHALL be the JSON object that the workflow takes, built from the entry: the question and its options, and nothing else of the entry. With `--slot recall=<name>`, the script SHALL start every run of the pass with that flag. With no such flag, it SHALL start every run with no slot.

#### Scenario: The question of a run holds no answer
- **WHEN** the script builds the start of a run for an entry
- **THEN** the question of the run is a JSON object with the question and the options of the entry, and it holds no letter of the owner, no words of the owner, no id and no source

#### Scenario: A pass with a slot passes the flag
- **WHEN** the script builds the start of a run for a pass with `--slot recall=choice-lessons`
- **THEN** the arguments of `loom start` hold `--slot recall=choice-lessons`

#### Scenario: A pass with no slot passes no flag
- **WHEN** the script builds the start of a run for a pass with no slot
- **THEN** the arguments of `loom start` hold no `--slot`

### Requirement: A pass prints how many letters match

After a pass over the question set, the script SHALL print how many runs gave the letter of the owner, of how many questions, and how many runs gave no answer. A run gives no answer when it is not delivered, or when its `answer.json` cannot be read. The script SHALL also print under which letter the runs of the pass most often saw the option of the owner, and in how many of them. After a pass over a test batch, the script SHALL print no count of matching letters (spec `recall-test`).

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

The script SHALL write one feedback record for a run of a pass over the question set, from the entry of its question, with the author kind `person`. A match gets an `accept` on `answer.json`. A miss gets a correction of the field `choice` of the item `choice` of `answer.json`, with the letter of the owner's option, as the run saw it, as its value and the words of the owner as its reason. The script SHALL store the records of a run with `loom feedback import`.

#### Scenario: A match gives an accept
- **WHEN** a run gave the letter `a`, and the run saw the option of the owner under `a`
- **THEN** the record of the run is an accept on `answer.json` with the author kind `person`, with no value and no reason

#### Scenario: A miss gives a correction with the words of the owner
- **WHEN** a run gave the letter `a`, the run saw the option of the owner under `b`, and the entry holds words of the owner
- **THEN** the records of the run equal the shared file `cmd/loom/testdata/choice-records.json`: one correction of the field `choice` of the item `choice` to `b`, with those words as its reason and the author kind `person`
