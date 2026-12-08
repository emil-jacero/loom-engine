# policy-results Specification

## Purpose

The results of a policy in the policy test: the two passes over the final batch, the probes of each clause, and the numbers that the record of a look holds.

## Requirements

### Requirement: The final batch runs once with no lessons and once with the last lessons

The command `final <policy> base` SHALL start and serve one run for each notice of the final batch with no slot, in the store `.loom/policy/<policy>/base`. The command `final <policy> recall` SHALL do so in the store of the rounds, and bind the lessons only after an approved round. `final <policy> recall` SHALL refuse to start while round 6 is not closed. A pass that stopped SHALL go on with the notices that have no result. Each pass SHALL print its score as a round does.

#### Scenario: The pass with no lessons runs in a store of its own
- **WHEN** a person runs `final small base`
- **THEN** the script starts 500 runs with no `--slot` in the store `.loom/policy/small/base`

#### Scenario: The pass with lessons runs in the store of the rounds
- **WHEN** a person runs `final small recall`, round 6 is closed, and round 4 closed as approved
- **THEN** the script starts 500 runs with `--slot recall=lessons` in the store `.loom/policy/small/rounds`

#### Scenario: The pass with lessons waits for the last round
- **WHEN** a person runs `final small recall`, and round 6 is not closed
- **THEN** the command exits with an error that names round 6, and starts no run

### Requirement: A probe is a pair of notices that differ in one field

For each condition of each clause, the script SHALL build up to five probes. A probe is a notice of the final batch that the clause decides, taken in the order of the file, and its twin. The twin is a copy with a new id in which only the field of the condition has another value, so that the condition does not hold. The right bin of the twin comes from the policy. A pair whose twin has the right bin of its notice SHALL be left out. The default clause has no probe.

#### Scenario: Only one field of the twin differs
- **WHEN** a probe is built for the condition `contract` is `works`
- **THEN** the twin has a new id and another `contract`, and its title, its text and its nine other fields are those of the notice

#### Scenario: A twin with the same right bin makes no probe
- **WHEN** the twin of a notice gets the bin of its notice from a later clause
- **THEN** the pair is left out, and the next notice that the clause decides is tried

#### Scenario: The same policy gives the same probes
- **WHEN** the probes of a policy are built twice
- **THEN** both builds give the same pairs with the same ids

### Requirement: The twin gets a value that breaks the condition

The new value of the field SHALL follow the test of the condition. For `is`, it is the most common value of that field in the file that is not in the list. For `over`, it is half the number of the condition. For `under`, it is twice the number. For `missing`, it is the median of that field in the file.

#### Scenario: The twin of a contract takes the most common other contract
- **WHEN** a condition holds `contract` is `works`, and `services` is the most common contract of the file
- **THEN** the twin has the contract `services`

#### Scenario: The twin of a missing value takes the median
- **WHEN** a condition holds `value-eur` missing, and the median `value-eur` of the file is 400000
- **THEN** the twin has the value 400000

#### Scenario: The twin of a notice over a value is under it
- **WHEN** a clause holds `value-eur` over 5000000 with the bin `birch`, and it decides a notice of the final batch with the value 8000000
- **THEN** the twin of that notice has the value 2500000, every other field, the title and the text are the same, and its right bin is not `birch`

### Requirement: The twins run with no lessons and with the last lessons

The command `probes <policy> base` SHALL start and serve one run for each twin with no slot, in the store of the pass `final <policy> base`. The command `probes <policy> recall` SHALL do so in the store of the rounds, and bind the lessons only after an approved round. Each SHALL refuse to start while the pass over the final batch of the same kind is not complete. A probe counts as right when the notice and its twin both got their right bins.

#### Scenario: The twins with lessons wait for the final pass
- **WHEN** a person runs `probes small recall`, and the pass `final small recall` holds 300 results
- **THEN** the command exits with an error that names the pass, and starts no run

#### Scenario: A probe needs both bins right
- **WHEN** the notice of a probe got its right bin and its twin got the bin of the notice
- **THEN** the probe does not count as right

### Requirement: A pass refuses a store with an unfinished run

The commands `final` and `probes` SHALL refuse to start runs in a store that holds an unfinished run, and the error SHALL name those runs.

#### Scenario: A pass waits for a run that has not ended
- **WHEN** the store `.loom/policy/small/base` holds a run that still runs, and a person runs `final small base`
- **THEN** the command exits with an error that names that run, and starts no run

### Requirement: A pass goes on after a failed start

In `final` and `probes`, a failed `loom start` SHALL print the id of the notice or twin and `FAILED`, and the pass SHALL go on with the next one. The notice or twin keeps no run, so a later call of the pass starts it again.

#### Scenario: A failed start leaves the notice for the next pass call
- **WHEN** `loom start` fails for one notice of `final small base`, and a person runs `final small base` again
- **THEN** the first call prints `FAILED` with the id of that notice and starts the next notice, and the second call starts that notice again

### Requirement: The probes refuse a probes file that the policy no longer gives

The command `probes <policy> <kind>` SHALL refuse a file of probes whose stored probes differ from the probes that the policy and the notices file give now, and SHALL start no run.

#### Scenario: Probes of an older policy are refused
- **WHEN** the file of `probes small base` holds probes, and a clause of the policy `small` changed since
- **THEN** the command exits with an error that names that file, and starts no run

### Requirement: The report prints the numbers of a policy

The command `report <policy>` SHALL print the score of each round and of the final pass with lessons, as the seven points of the curve. It SHALL print the right bins of both final passes, the notices that only the pass with lessons got right (wins) and the notices that only the pass with no lessons got right (losses). With `--json <file>` it SHALL also write every number of the report to that file. A run with no answer is no match. The report states no pass mark and no verdict.

#### Scenario: The curve has seven points
- **WHEN** the six rounds and both final passes of a policy are complete
- **THEN** the report prints the score of the rounds 1 to 6 and of the final pass with lessons, in that order

#### Scenario: Wins and losses are counted on the final batch
- **WHEN** the pass with lessons got 430 notices right, the pass with no lessons got 140, and 15 notices are right only in the pass with no lessons
- **THEN** the report prints 305 wins and 15 losses

#### Scenario: The numbers go to a file on request
- **WHEN** a person runs `report small --json out.json`
- **THEN** `out.json` holds the same numbers as the printed report

### Requirement: The report has a line for each clause and for each round

For each clause, the report SHALL print the notices of the final batch that the clause decides, the right bins of both final passes among them, and the probes that count as right in both kinds. For each round, it SHALL print the count of each draft, the words of the lessons that the round ended with, and whether the round kept the earlier lessons.

#### Scenario: Each round has its own line
- **WHEN** round 2 had two drafts of 520 and 380 words
- **THEN** the line of round 2 names 520, 380 and the 380 words of its lessons

#### Scenario: Each clause has its own line
- **WHEN** clause 3 decides 40 notices of the final batch, of which the pass with no lessons got 6 right and the pass with lessons got 37
- **THEN** the line of clause 3 names 40, 6 and 37

### Requirement: The report refuses passes that are not complete

The command `report` SHALL exit with an error that names what is missing when a round is not closed, or when a final pass or the runs of the twins do not hold a result for each notice.

#### Scenario: A report needs both final passes
- **WHEN** the pass `final small base` holds 480 results
- **THEN** the command exits with an error that names that pass and the 20 missing results
