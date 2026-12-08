# policy-rounds Specification

## Purpose

A round of the policy test: the runs over one teaching batch and their score, the feedback records that code writes in the place of a person, and the distiller run whose review gate the script answers by the size limit of the lessons.

## Requirements

### Requirement: A round sorts one teaching batch with the lessons so far

The command `round <policy> <n>` SHALL start and serve one run of the workflow `tender-sort` for each notice of batch `n`, one after the other, in the store `.loom/policy/<policy>/rounds`. Round 1 SHALL start its runs with no slot. A later round SHALL bind the lessons only after an approved round. The command SHALL keep each result at once in the file of the round. It SHALL refuse a round whose earlier round is not closed, a round number outside 1 to 6, and a store with an unfinished run.

#### Scenario: Round 1 runs with no slot
- **WHEN** a person runs `round small 1`
- **THEN** the script starts 150 runs with `loom start modules/tender` in the store `.loom/policy/small/rounds`, each with no `--slot`

#### Scenario: A later round binds the lessons
- **WHEN** a person runs `round small 2`, and round 1 is closed as approved
- **THEN** each run starts with `--slot recall=lessons`

#### Scenario: A round waits for the round before it
- **WHEN** a person runs `round small 3`, and round 2 is not closed
- **THEN** the command exits with an error that names round 2, and starts no run

#### Scenario: Each policy has its own store
- **WHEN** a person runs `round large 1`
- **THEN** the runs start in the store `.loom/policy/large/rounds`

### Requirement: The lessons are bound only after an approved round

A run of rounds 2 to 6, of `final <policy> recall` and of `probes <policy> recall` SHALL start with `--slot recall=lessons` when an earlier round closed as approved, and with no slot when no round closed as approved. The kernel binds a name with no revision only to a revision that counts (spec `workflow-slots`), and a round closed with the earlier lessons or with no correction leaves none.

#### Scenario: A later round with no approved lessons runs with no slot
- **WHEN** a person runs `round small 2`, and round 1 is closed with the earlier lessons or with no correction
- **THEN** each run starts with no `--slot`

#### Scenario: The pass with lessons runs with no slot when no round was approved
- **WHEN** a person runs `final small recall`, round 6 is closed, and no round closed as approved
- **THEN** the script starts 500 runs with no `--slot` in the store `.loom/policy/small/rounds`

### Requirement: A run of a round gets only the notice

The question of a run SHALL be a JSON object with the `id`, the `title`, the `text` and the `fields` of the notice, and nothing else. It SHALL hold neither the right bin, nor the name of the policy, nor a clause.

#### Scenario: The question holds the four keys of the notice
- **WHEN** the script starts the run of a notice
- **THEN** the question of `loom start` is an object with the keys `id`, `title`, `text` and `fields` and no other key

### Requirement: A round that stopped goes on

A second call of `round <policy> <n>` SHALL start runs only for the notices of the batch that have no result with a run in the file of the round. A round with a result for each notice SHALL start no run.

#### Scenario: A round goes on after a stop
- **WHEN** the file of round 1 holds results for 60 notices, and a person runs `round small 1` again
- **THEN** the script starts 90 runs, and the file holds 150 results

### Requirement: A round prints how many bins are right

The command `round` SHALL print the number of runs whose bin is the right bin of the notice under the policy, the number of runs with no answer, and the number of notices. A run that is not delivered, or whose `bin.json` cannot be read, has no answer and is no match.

#### Scenario: The score counts the right bins
- **WHEN** 150 results hold 61 right bins, 86 wrong bins and 3 runs with no answer
- **THEN** the command prints 61 of 150 right and 3 runs with no answer

### Requirement: Code writes the feedback records of a round and states the clause

The command `correct <policy> <n>` SHALL store the feedback records of each run of round `n`, with one `loom feedback import` for each run and the author kind `person`. A right bin SHALL give one `accept` on `bin.json`. A wrong bin SHALL give one `correction` of the field `bin` of the item `bin`, with the right bin as its value and the text of the clause that decided the notice as its reason. A run with no answer SHALL get no record.

#### Scenario: A wrong bin gets a correction with the clause
- **WHEN** a run gave `alder`, and clause 2 of the policy decides the notice with the bin `birch`
- **THEN** the record is a correction of the field `bin` with the value `birch`, and its reason is the text of clause 2

#### Scenario: A right bin gets an accept
- **WHEN** a run gave the right bin of its notice
- **THEN** the record is an accept on `bin.json` with no value and no reason

#### Scenario: A run with no answer gets no record
- **WHEN** a run of the round is not delivered
- **THEN** the script imports no record for that run

#### Scenario: A second call stores only the records that are new
- **WHEN** a person runs `correct small 1` a second time, and the records of all runs are stored
- **THEN** the script calls no `loom feedback import`

### Requirement: The records wait for a complete round

The command `correct` SHALL refuse a round that has not a result for each notice of its batch, and SHALL then store no record. The commands `correct` and `distill` SHALL refuse a file of a round that holds a result for a notice outside the batch of the round, and the error SHALL name those notices.

#### Scenario: A round that is not complete is refused
- **WHEN** the file of round 1 holds results for 60 notices, and a person runs `correct small 1`
- **THEN** the command exits with an error that names the number of the missing notices, 90, and stores no record

### Requirement: No run outside a round gets a feedback record

The script SHALL write a feedback record only for a run of a teaching round. It SHALL have no command that writes a record for a run on the final batch or on a probe.

#### Scenario: The final batch is no round
- **WHEN** a person runs `correct small final`
- **THEN** the command exits with an error, and stores no record

### Requirement: The distiller run of a round states the size limit

The command `distill <policy> <n>` SHALL start one run of the recall workflow on the workflow `tender-sort` in the store of the rounds, with `--slot recall=lessons` and with a `--prompt` that states the size limit of the lessons in words. It SHALL refuse a round whose records are not stored. A round with no correction SHALL start no distiller run, and the round SHALL be closed with the note that it had no correction.
#### Scenario: The start names the limit
- **WHEN** a person runs `distill small 1`, the records of round 1 are stored, and the size limit is 400 words
- **THEN** the script runs `loom start modules/recall tender-sort --slot recall=lessons --prompt "<text>"`, and the text names 400 words

#### Scenario: A round with no correction needs no distiller run
- **WHEN** every run of round 4 gave the right bin
- **THEN** `distill small 4` starts no run, and the file of the round says that the round is closed with no correction

### Requirement: The name of the lessons names no policy

The project artifact of the lessons SHALL be named `lessons` in the store of each policy. No argument of a `loom start` of a round, of a pass or of a distiller run SHALL hold the name of the policy, so that neither the agent nor the distiller gets it.

#### Scenario: The distiller run of the large policy gets no policy name
- **WHEN** a person runs `distill large 1`, and the records of round 1 are stored
- **THEN** the script starts the distiller run with `--slot recall=lessons`, and no argument of that `loom start` holds `large`

### Requirement: A distiller run that stopped goes on

The file of a round SHALL keep the id of its distiller run. A later call of `distill` SHALL go on with that run, and start no new one, while the run is unfinished or waits at its gate, or when it ended in a way that closes the round. When the run waits at its gate and made no draft, the command SHALL exit with an error that names the run, and the round SHALL stay open. A closed round SHALL be left as it is. A new distiller run SHALL be refused while the store holds an unfinished run.

#### Scenario: A stop during the review loses no run
- **WHEN** the file of round 1 names a distiller run that waits at its gate with one draft, and a person runs `distill small 1`
- **THEN** the script starts no new run, and answers the gate of that run

### Requirement: The script answers the review gate by the size limit

When the distiller run waits at its gate, the script SHALL read the draft `lessons.json` of the run and count the words of the texts of all its lessons. With a count at or under the size limit it SHALL answer `approve`. With a count over the limit it SHALL answer `revise`, with a comment that names the count and the limit. After an approve the round SHALL be closed, and the file of the round SHALL hold the count of each draft and the revision of the lessons.

#### Scenario: A draft under the limit is approved
- **WHEN** the first draft holds lessons of 310 words together, and the limit is 400
- **THEN** the script runs `loom answer <run> approve`, and the file of the round holds one draft of 310 words and the new revision

#### Scenario: A draft over the limit goes back
- **WHEN** the first draft holds lessons of 520 words together, and the limit is 400
- **THEN** the script runs `loom answer <run> revise` with a comment that names 520 and 400

### Requirement: A round keeps the earlier lessons when the third draft is over the limit

When the third draft of a distiller run is over the size limit, the script SHALL answer `revise`, so that the run ends with no new revision. The round SHALL be closed with the note that it kept the earlier lessons, and with the count of each draft.

#### Scenario: Three drafts over the limit close the round with the earlier lessons
- **WHEN** the three drafts of a run hold 520, 470 and 430 words, and the limit is 400
- **THEN** the script answers `revise` three times, the project artifact gets no new revision, and the file of the round says that the round kept the earlier lessons

### Requirement: A distiller run that gives no draft leaves the round open

When the distiller run ends before it reaches its gate, the command SHALL exit with an error that names the run and its status, and the round SHALL stay open. A later call of `distill` for that round SHALL start a new run.

#### Scenario: A run that ends as invalid leaves the round open
- **WHEN** the distiller run ends with no draft
- **THEN** the command exits with an error that names the run, and `round small 2` is refused because round 1 is not closed

### Requirement: A draft that the script cannot count leaves the round open

When a draft `lessons.json` of the distiller run is not JSON, holds no list of lessons, or holds a lesson with no text, the command `distill` SHALL exit with an error that names the fault, SHALL answer no gate, and the round SHALL stay open.

#### Scenario: A draft with a lesson with no text is refused
- **WHEN** the distiller run of round 1 waits at its gate, and lesson 2 of its draft holds no text
- **THEN** the command exits with an error that names lesson 2, answers no gate, and round 1 stays open

### Requirement: A round goes on after a failed start, and the records stop at a failed call

In a round, a failed `loom start` SHALL print the id of the notice and `FAILED`, and the round SHALL go on with the next notice. The notice keeps no run, so a later call of the round starts it again. The command `correct` SHALL exit with an error that names the run when a `loom feedback import` fails. The command `distill` SHALL exit with an error when a `loom start` or a `loom answer` fails, and the round SHALL stay open.

#### Scenario: A failed start leaves the notice for the next call
- **WHEN** `loom start` fails for one notice of round 1, and a person runs `round small 1` again
- **THEN** the first call prints `FAILED` with the id of that notice and starts the next notice, and the second call starts that notice again

#### Scenario: A failed import stops the records
- **WHEN** `loom feedback import` fails for a run of round 1
- **THEN** `correct small 1` exits with an error that names that run

#### Scenario: A failed answer leaves the round open
- **WHEN** `loom answer` fails on the gate of the distiller run of round 1
- **THEN** `distill small 1` exits with an error that names the run, and round 1 stays open

### Requirement: A run that did not end stops the command

After `loom serve --drain`, when the status of a run of a round, of `final` or of `probes` is not `delivered` or `abandoned`, or cannot be read, the command SHALL stop with an error that names the run and its status, and SHALL start no further run. The file SHALL keep no result for that notice, so that a run that never ended never counts as a run with no answer.

#### Scenario: A run that is still ready stops the round
- **WHEN** a run of round 1 is still `ready` after `loom serve --drain`
- **THEN** `round small 1` exits with an error that names that run and `ready`, starts no further run, and the file of the round holds no result for that notice

### Requirement: A distiller run whose status cannot be read is kept

When `loom status` of a distiller run fails, the command `distill` SHALL exit with an error that names the run, SHALL start no new run, and the round SHALL stay open. The file of the round SHALL keep the id of that run, so that a later call goes on with it.

#### Scenario: A failed status starts no second distiller run
- **WHEN** the file of round 1 names a distiller run, and `loom status` of that run fails
- **THEN** `distill small 1` exits with an error that names the run, starts no distiller run, and the file of round 1 still names that run
