# review-pages Specification

## Purpose

How a person opens a page in the browser to answer a gate or to give feedback on an artifact of a run, how the kernel takes and saves the page's result, and how a comment that lost its passage is shown again.

## Requirements

### Requirement: A person opens the page of a waiting gate

`loom open <run>` SHALL start the page that the waiting review gate names, with the artifact that the gate shows, and print the page's address. The kernel SHALL map the page's result to one of the gate's answers as the page says, and save that answer and every record of the result together, with the result's text as the answer's comment. A page that is closed with no decision MUST store nothing.

#### Scenario: An approve on the page moves the run on
- **WHEN** a run waits at a review gate whose page maps `approve` to the answer `approve`, a person runs `loom open <run>`, and the page hands in the result `approve`
- **THEN** the command prints the page's address and the run's new status and state, and the run is no longer waiting at that gate

#### Scenario: Feedback on the page gives the mapped answer and stores the comments
- **WHEN** the page of a review gate maps `feedback` to the answer `revise`, and it hands in the result `feedback` with two comments on passages of the artifact that the gate shows
- **THEN** `loom feedback list <run>` shows a record of kind `answer` with the value `revise`, and the two comments on that artifact

#### Scenario: The text of the page is the answer's comment
- **WHEN** a page hands in a result with a text
- **THEN** `loom feedback list <run>` shows the record of kind `answer` with that text

#### Scenario: An answer from a page records its method
- **WHEN** a gate is answered through `loom open`
- **THEN** the journal record of that answer names the method `annotate`

#### Scenario: A page that is closed with no decision stores nothing
- **WHEN** a page hands in the result `none`
- **THEN** the command says that no answer was given, the run still waits at the gate, and `loom feedback list <run>` shows no new record

#### Scenario: A run that is not waiting is refused
- **WHEN** a person runs `loom open` on a run that is delivered
- **THEN** the command fails, says that the run is not waiting for an answer, and starts no page

#### Scenario: A gate with no page is refused
- **WHEN** a run waits at a choice gate, or at a review gate that names no page, and a person runs `loom open <run>`
- **THEN** the command fails, says that the gate has no page, and starts no page

#### Scenario: An input that no step delivered is refused
- **WHEN** a review gate with a page shows `plan.md`, and no step of the run delivered an artifact of that name
- **THEN** the command fails, names the artifact, and starts no page

#### Scenario: A module that is not there is refused
- **WHEN** the page of a gate names a module that is no longer at its pinned path
- **THEN** the command fails, names the module, and the run still waits

### Requirement: A page hands in its result with a token

The kernel SHALL give each page a token of its own, and MUST save a result only when it carries that token. The kernel MUST take one result from a page, sent as a `POST` with a JSON body, and MUST refuse a request that is not a `POST`, a body that is not JSON, and every result after the first. The kernel MUST check every record of a result as it checks any feedback record. When a record is refused, the kernel MUST save nothing of that result.

#### Scenario: A result with a wrong token is not saved
- **WHEN** a result arrives with another token than the page's own
- **THEN** nothing is saved, and the run still waits at the gate

#### Scenario: A second result is refused
- **WHEN** a page hands in the result `approve`, and then hands in the result `feedback` with the same token
- **THEN** the second result is refused with the status 409, and the command saves the first result only

#### Scenario: A body that is not JSON is refused
- **WHEN** a page posts a body that is not JSON to the listener
- **THEN** the post is refused with the status 400, and the page can still hand in its result

#### Scenario: A request that is not a POST is refused
- **WHEN** a page sends a `GET` to the listener
- **THEN** the request is refused with the status 405, and the page can still hand in its result

#### Scenario: An unknown result is refused
- **WHEN** a page hands in the result `later`
- **THEN** the command fails, names the result, and the run still waits at the gate

#### Scenario: A refused record saves nothing
- **WHEN** a page hands in the result `feedback` with two comments, and the second one names an artifact that the page did not show
- **THEN** the command fails, says which record was refused and why, the run still waits at the gate, and `loom feedback list <run>` shows no new record

### Requirement: A page ends with its command

The kernel SHALL stop a page when its result is saved, and when the command or the viewer that opened it ends. A command that is interrupted MUST store nothing.

#### Scenario: An interrupted command stores nothing
- **WHEN** a person interrupts `loom open` before the page hands in a result
- **THEN** the page is stopped, the run still waits at the gate, and `loom feedback list <run>` shows no new record

#### Scenario: A page that the viewer opened ends with the viewer
- **WHEN** the viewer opened the page of a waiting gate, and `loom view` stops before the page hands in a result
- **THEN** the page is stopped, the run still waits at the gate, and `loom feedback list <run>` shows no new record

### Requirement: The kernel starts a page through Dagger

The kernel SHALL start a page as the `annotate` function (or declared `function`) of the resolved module that the page of a review gate, or the method of an artifact, names, hand it the artifact as a file, and take its result through a local listener. The standalone test module `test/modules/stub-page` SHALL implement this contract with no external page program.

#### Scenario: A page function of a module returns its result
- **WHEN** a manifest review gate names `test/modules/stub-page` as its page, a person runs `loom open <run>`, and the stand-in page sends its canned result
- **THEN** the run moves on, `loom feedback list <run>` shows the records of the canned result, and the page's address no longer answers

### Requirement: A person reviews an artifact of a run on a page

`loom review <run> <artifact>` SHALL start the page of the first method of the kind `annotate` that the artifact lists, with that artifact, and print the page's address. An `approve` SHALL be stored as a record of kind `accept` on the artifact, together with the comments of the result. A `feedback` SHALL be stored as its comments. The kernel MUST NOT change the run's status or state, and MUST NOT add a record to the run's journal.

#### Scenario: An approve stores an accept
- **WHEN** a person runs `loom review <run> report.md` on a delivered run, and the page hands in the result `approve` with no comment
- **THEN** the command prints the id of a new record, and `loom feedback list <run>` shows a record of kind `accept` on `report.md`

#### Scenario: Feedback stores the comments
- **WHEN** the page hands in the result `feedback` with two comments on passages of `report.md`
- **THEN** `loom feedback list <run>` shows the two comments, each with its quote, and no record of kind `accept`

#### Scenario: A delivered run stays delivered
- **WHEN** a person stores comments on the report of a delivered run through `loom review`
- **THEN** `loom status <run>` shows the same status, the same state and the same journal as before

#### Scenario: A closed page stores nothing
- **WHEN** the page hands in the result `none`
- **THEN** the command says that no feedback was given, and `loom feedback list <run>` shows no new record

#### Scenario: An artifact with no page is refused
- **WHEN** the `feedback` block lists no method `annotate` for `report.md`, and a person runs `loom review <run> report.md`
- **THEN** the command fails, names the allowed method, and starts no page

#### Scenario: An artifact that the run does not have is refused
- **WHEN** a person runs `loom review` with the name of an artifact that no step of the run delivered
- **THEN** the command fails, names the artifact, and starts no page

### Requirement: A person is asked to review again

After a result with a marked comment, the command SHALL print each marked comment with its id, its quote and its reason, and name the command that opens the page again. The next page that opens for the same artifact name in that run SHALL be handed every marked comment that no later record names in `repeats`. A repaired comment SHALL name the first record in `repeats`, and both records SHALL stay stored.

#### Scenario: The command names each marked comment
- **WHEN** a page hands in a result with one comment whose quote is not in the artifact
- **THEN** the command prints that comment's id, its quote and its reason, and names the command to review again

#### Scenario: The next page is handed the marked comments
- **WHEN** a run holds one marked comment on `report.md`, and a person runs `loom review <run> report.md`
- **THEN** the page is handed that comment, with its id, its quote and its text

#### Scenario: A repaired comment names the first one
- **WHEN** a page hands in a comment on a passage of `report.md` that names the marked comment in `repeats`
- **THEN** `loom feedback list <run>` shows both records, and the new one names the id of the first

#### Scenario: A repaired comment is not handed over again
- **WHEN** a later record names a marked comment in `repeats`, and a person opens the page for that artifact again
- **THEN** the page is not handed that comment

#### Scenario: A page with no marked comment is handed none
- **WHEN** a run holds no marked comment on `report.md`, and a person runs `loom review <run> report.md`
- **THEN** the page is handed no comment
