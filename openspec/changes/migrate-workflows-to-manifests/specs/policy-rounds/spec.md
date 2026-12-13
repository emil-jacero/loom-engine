# policy-rounds Specification

## MODIFIED Requirements

### Requirement: A round sorts one teaching batch with the lessons so far

The command `round <policy> <n>` SHALL start and serve one run of the workflow `tender-sort` for each notice of batch `n`, one after the other, in the store `.loom/policy/<policy>/rounds`. Round 1 SHALL start its runs with no slot. A later round SHALL bind the lessons only after an approved round. The command SHALL keep each result at once in the file of the round. It SHALL refuse a round whose earlier round is not closed, a round number outside 1 to 6, and a store with an unfinished run.

#### Scenario: Round 1 runs with no slot
- **WHEN** a person runs `round small 1`
- **THEN** the script starts 150 runs with `loom start workflows/tender` in the store `.loom/policy/small/rounds`, each with no `--slot`

#### Scenario: A later round binds the lessons
- **WHEN** a person runs `round small 2`, and round 1 is closed as approved
- **THEN** each run starts with `--slot recall=lessons`

#### Scenario: A round waits for the round before it
- **WHEN** a person runs `round small 3`, and round 2 is not closed
- **THEN** the command exits with an error that names round 2, and starts no run

#### Scenario: Each policy has its own store
- **WHEN** a person runs `round large 1`
- **THEN** the runs start in the store `.loom/policy/large/rounds`

### Requirement: The distiller run of a round states the size limit

The command `distill <policy> <n>` SHALL start one run of the recall workflow on the workflow `tender-sort` in the store of the rounds, with `--slot recall=lessons` and with a `--prompt` that states the size limit of the lessons in words. It SHALL refuse a round whose records are not stored. A round with no correction SHALL start no distiller run, and the round SHALL be closed with the note that it had no correction.
#### Scenario: The start names the limit
- **WHEN** a person runs `distill small 1`, the records of round 1 are stored, and the size limit is 400 words
- **THEN** the script runs `loom start workflows/recall tender-sort --slot recall=lessons --prompt "<text>"`, and the text names 400 words

#### Scenario: A round with no correction needs no distiller run
- **WHEN** every run of round 4 gave the right bin
- **THEN** `distill small 4` starts no run, and the file of the round says that the round is closed with no correction
