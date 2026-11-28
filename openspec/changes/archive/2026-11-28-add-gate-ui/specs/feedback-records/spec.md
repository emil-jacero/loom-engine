# Spec Delta

## ADDED Requirements

### Requirement: A marked record shows its mark

A record SHALL take one mark, which says that the kernel did not find the record's quote, with the reason. Only the kernel sets it. `loom feedback list <run>` SHALL print the mark and its reason with the record. The kernel MUST refuse a record that comes from a file and holds the mark.

#### Scenario: A marked comment is listed with its mark
- **WHEN** a run holds a comment from a page whose quote is not in the artifact
- **THEN** `loom feedback list <run>` shows that comment with its quote, and says that the quote was not found

#### Scenario: A record with no mark is listed as before
- **WHEN** a run holds a comment whose quote is in the artifact once
- **THEN** `loom feedback list <run>` shows that comment with no mark

#### Scenario: A file cannot set the mark
- **WHEN** a person imports a file whose record holds the mark
- **THEN** the command fails, says that only the kernel sets the mark, and stores nothing

## MODIFIED Requirements

### Requirement: A feedback record has one target

A feedback record SHALL point at exactly one target: a part of an artifact, or a gate in a run. A part of an artifact is the whole artifact, a quote from it, or one item and one field of it. A record on a gate SHALL be of kind `answer` or `comment`. The kernel MUST refuse a record whose target it cannot find. One exception: a comment from a page SHALL keep a quote that the kernel does not find exactly once, and the kernel SHALL mark that record as failed, with the reason.

#### Scenario: A comment on a quote is accepted
- **WHEN** a record of kind `comment` names an artifact and a quote that is in the artifact once
- **THEN** the record is accepted

#### Scenario: A quote that is not in the artifact is refused
- **WHEN** a record that does not come from a page names a quote that is not in the artifact
- **THEN** the record is refused, and the reason says that the quote is not in the artifact

#### Scenario: A quote that matches more than once is refused
- **WHEN** a record that does not come from a page names a quote that is in the artifact twice, with no text before or after it
- **THEN** the record is refused, and the reason says that the quote matches more than once

#### Scenario: Text before the quote picks one match
- **WHEN** a record names a quote that is in the artifact twice, and the text before the quote that fits only one of them
- **THEN** the record is accepted

#### Scenario: A record on the whole artifact is accepted
- **WHEN** a record of kind `comment` names an artifact and no part of it
- **THEN** the record is accepted

#### Scenario: An unknown item is refused
- **WHEN** a record names an item that the artifact does not hold
- **THEN** the record is refused, and the reason names the item

#### Scenario: A gate that the run does not have is refused
- **WHEN** a record names a run and a step that is not a gate of that run
- **THEN** the record is refused, and the reason names the step

#### Scenario: A comment on a gate is accepted
- **WHEN** a record of kind `comment` names a run and a gate of that run
- **THEN** the record is accepted

#### Scenario: A rating on a gate is refused
- **WHEN** a record of kind `rating` names a run and a gate of that run
- **THEN** the record is refused, and the reason says that only an answer or a comment targets a gate

#### Scenario: A page comment whose quote is not in the artifact is kept and marked
- **WHEN** a record of kind `comment` that comes from a page names a quote that is not in the artifact
- **THEN** the record is accepted with its quote, and it is marked as failed with the reason that the quote is not in the artifact

#### Scenario: A page comment whose quote matches more than once is kept and marked
- **WHEN** a record of kind `comment` that comes from a page names a quote that is in the artifact twice, with no text before or after it
- **THEN** the record is accepted with its quote, and it is marked as failed with the reason that the quote matches more than once

#### Scenario: A page result with one quote that is not found saves every record
- **WHEN** a page hands in three comments, and the quote of the second one is not in the artifact
- **THEN** `loom feedback list <run>` shows the three comments, and only the second one has a mark

### Requirement: A file of records is imported as a whole

`loom feedback import <run> <file>` SHALL read a JSON file that holds a list of records in the record format, check every record, and store all of them or none. A target in the file names an artifact by its digest, or by its name in the run. A file MUST NOT hold a record of kind `answer`: only `loom answer` and `loom open` record a gate answer.

#### Scenario: A file of valid records is stored
- **WHEN** a person imports a file with three valid records on the run's report
- **THEN** the command prints three ids, and `loom feedback list <run>` shows the three records

#### Scenario: One refused record stores none
- **WHEN** a person imports a file whose second record names a quote that is not in the artifact
- **THEN** the command fails, says which record was refused and why, and `loom feedback list <run>` shows no new record

#### Scenario: A file that is not in the format is refused
- **WHEN** a person imports a file that is not JSON, or holds no list of records
- **THEN** the command fails and stores nothing

#### Scenario: A comment on a gate is imported
- **WHEN** a person imports a file with a record of kind `comment` on a gate of the run
- **THEN** the command prints its id, and `loom feedback list <run>` shows the comment on that gate

#### Scenario: A gate answer in a file is refused
- **WHEN** a person imports a file that holds a record of kind `answer`
- **THEN** the command fails, says that an answer is given with `loom answer`, and `loom feedback list <run>` shows no new record
