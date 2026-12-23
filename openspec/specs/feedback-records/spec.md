# feedback-records Specification

## Purpose

What a feedback record is, how the kernel checks one, how a person writes and lists records from the command line, and that a stored record never changes.

## Requirements

### Requirement: A feedback record has one target

A feedback record SHALL point at exactly one target: a part of an artifact, or a gate in a run. A part is the whole artifact, a quote, one item and one field, or one field that the kind of the artifact declares. A record on a gate SHALL be of kind `answer` or `comment`. The kernel MUST refuse a record whose target it cannot find. One exception: a comment from a page SHALL keep a quote that the kernel does not find exactly once, and the kernel SHALL mark that record as failed, with the reason.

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

### Requirement: A record states its kind, its author and an optional scope

A record SHALL have one of the kinds `comment`, `rating`, `correction`, `accept` and `answer`. It SHALL name the kind of its author, `person` or `model`. The record format has no field for the name of a person. An author of kind `model` SHALL also name its role, its model and its run. A scope is optional, and a scope that is given MUST be one that the run's topology declares.

#### Scenario: An unknown kind is refused
- **WHEN** a record has the kind `note`
- **THEN** the record is refused, and the reason names the kind

#### Scenario: A record with no author kind is refused
- **WHEN** a record names an author with no kind
- **THEN** the record is refused, and the reason says that the author kind is missing

#### Scenario: A model author with no run is refused
- **WHEN** a record names an author of kind `model` with a role and a model and no run
- **THEN** the record is refused, and the reason says what is missing

#### Scenario: A scope that the workflow does not declare is refused
- **WHEN** a record has the scope `tone`, and the run's topology declares `sources`, `style` and `coverage`
- **THEN** the record is refused, and the reason names the scope

#### Scenario: A comment with no text is refused
- **WHEN** a record of kind `comment` has an empty text
- **THEN** the record is refused

### Requirement: A rating follows its declaration

A record of kind `rating` SHALL target the whole of an artifact. It SHALL name a rating that the run's topology declares for the artifact, with a value on its scale, or `up` or `down` for a thumbs rating.

#### Scenario: A rating on its scale is accepted
- **WHEN** a record rates `overall` as 4, and the topology declares `overall` from 1 to 5 with pass mark 4
- **THEN** the record is accepted

#### Scenario: A rating off its scale is refused
- **WHEN** a record rates `overall` as 6, and the scale is 1 to 5
- **THEN** the record is refused, and the reason names the scale

#### Scenario: A rating that is not declared is refused
- **WHEN** a record rates `clarity`, and the topology declares no such rating for the artifact
- **THEN** the record is refused, and the reason names the rating

#### Scenario: A rating on a part of an artifact is refused
- **WHEN** a record rates `overall` as 4 with a quote selector
- **THEN** the record is refused, and the reason says that a rating targets the whole artifact

### Requirement: Accepting an artifact needs no declaration

A record of kind `accept` says that its author accepts an artifact as it is. It SHALL target the whole of an artifact, and it SHALL carry no value. It needs no declaration and no reason, so it SHALL be accepted on every artifact that a step of the run returned.

#### Scenario: Accepting needs no declaration
- **WHEN** a record of kind `accept` targets the whole of an artifact whose run declares no feedback fields
- **THEN** the record is accepted

#### Scenario: An accept on a part of an artifact is refused
- **WHEN** a record of kind `accept` has a quote selector
- **THEN** the record is refused, and the reason says that an accept targets the whole artifact

#### Scenario: An accept with a value is refused
- **WHEN** a record of kind `accept` carries a value
- **THEN** the record is refused, and the reason says that an accept carries no value

### Requirement: Disagreeing takes a reason

The kernel MUST refuse a record that disagrees and gives no reason. A record disagrees when it is a rating below its pass mark, a thumbs rating of `down`, or a correction.

#### Scenario: A low rating with no reason is refused
- **WHEN** a record rates `overall` as 2 with no reason, and the pass mark is 4
- **THEN** the record is refused, and the reason says that a reason is needed

#### Scenario: A low rating with a reason is accepted
- **WHEN** a record rates `overall` as 2 with the reason "cites vendor blogs as evidence", and the pass mark is 4
- **THEN** the record is accepted

#### Scenario: A rating at the pass mark needs no reason
- **WHEN** a record rates `overall` as 4 with no reason, and the pass mark is 4
- **THEN** the record is accepted

#### Scenario: A thumbs down with no reason is refused
- **WHEN** a record rates the thumbs rating `useful` as `down` with no reason
- **THEN** the record is refused, and the reason says that a reason is needed

### Requirement: A correction names what it corrects

A record of kind `correction` SHALL name an item and a field that the run's topology declares as correctable, with one of the field's allowed values. A correction SHALL also be accepted on a quote, with the corrected text as its value.

A correction that is given over the web API SHALL also be accepted on a field that the kind of the artifact declares, with no item and with a value that fits the field.

#### Scenario: A field of the kind takes a value that fits
- **WHEN** a person corrects over the web API the field `severity` of a score to `critical` with a reason, and the kind of the score declares that value
- **THEN** the record is accepted, and it names no item

#### Scenario: A declared field takes an allowed value
- **WHEN** a record corrects the field `severity` of the item `CVE-2026-1234` to `MEDIUM` with a reason, and the topology allows `LOW`, `MEDIUM`, `HIGH` and `CRITICAL`
- **THEN** the record is accepted

#### Scenario: A value that is not allowed is refused
- **WHEN** a record corrects the field `severity` to `SEVERE`
- **THEN** the record is refused, and the reason names the allowed values

#### Scenario: A field that is not declared is refused
- **WHEN** a record corrects the field `vendor`, and the topology does not declare it as correctable
- **THEN** the record is refused, and the reason names the field

#### Scenario: A correction of quoted text is accepted
- **WHEN** a record corrects a quote that is in the artifact once, with the corrected text and a reason
- **THEN** the record is accepted

### Requirement: A person gives feedback on a run's artifact from the command line

The commands `loom feedback comment`, `rate`, `correct` and `accept` SHALL each take a run and the name of one of its artifacts, check one record, store it, and print its id. The stored record has the author kind `person`. A refused record MUST leave the store unchanged.

#### Scenario: A comment on a quote is stored
- **WHEN** a person runs `loom feedback comment <run> report.md --quote "<text in the report>" "<remark>"`
- **THEN** the command prints the id of the new record, and `loom feedback list <run>` shows the record with the quote and the remark

#### Scenario: A rating is stored
- **WHEN** a person runs `loom feedback rate <run> report.md overall 4`
- **THEN** the command prints the id of the new record

#### Scenario: A correction is stored
- **WHEN** a person runs `loom feedback correct` on a run with the item, the field, an allowed value and a reason
- **THEN** the command prints the id of the new record

#### Scenario: Accepting takes one command
- **WHEN** a person runs `loom feedback accept <run> report.md`
- **THEN** the command prints the id of the new record, and asks for nothing more

#### Scenario: A refused record stores nothing
- **WHEN** a person runs `loom feedback rate <run> report.md overall 2` with no reason, and the pass mark is 4
- **THEN** the command fails, says that a reason is needed, and `loom feedback list <run>` shows no new record

#### Scenario: An artifact that the run does not have is refused
- **WHEN** a person names an artifact that no step of the run delivered
- **THEN** the command fails and names the artifact

### Requirement: A record keeps where it came from

A stored record SHALL hold its id, its time, its author kind, the run, the digest of the artifact and the step that made the artifact.

#### Scenario: A record on an artifact by name holds its digest and step
- **WHEN** a person comments on `report.md` of a run, and the step `write` delivered that artifact
- **THEN** `loom feedback list <run>` shows the record with the artifact's digest and the step `write`

### Requirement: Feedback on a delivered run leaves the run delivered

The kernel SHALL accept feedback on an artifact of a run that is delivered. It MUST NOT change the run's status or state, and it MUST NOT add a record to the run's journal.

#### Scenario: A delivered run stays delivered
- **WHEN** a person stores a comment on the report of a delivered run
- **THEN** `loom status <run>` shows the same status, the same state and the same journal as before

### Requirement: A record names an earlier record that said the same thing

A record SHALL take an optional `repeats` field with the id of an earlier record. The kernel MUST refuse a record whose `repeats` names no stored record.

#### Scenario: A record that repeats an earlier one is stored
- **WHEN** a person stores a comment with `--repeats <id of a stored record>`
- **THEN** `loom feedback list <run>` shows the new record with the id that it repeats

#### Scenario: An id that does not exist is refused
- **WHEN** a person stores a comment with `--repeats f-999`, and no such record is stored
- **THEN** the command fails, names the id, and stores nothing

### Requirement: A stored record never changes

The kernel MUST NOT change or remove a stored record. `loom` SHALL offer no command that edits or deletes one.

#### Scenario: Earlier records stay as they were
- **WHEN** a person stores a record, and later stores a second record on the same target
- **THEN** `loom feedback list <run>` shows both records, and the first one is the same as before

### Requirement: A person lists the records of a run

`loom feedback list <run>` SHALL print every record whose target is an artifact or a gate of that run, in the order in which they were stored.

#### Scenario: The records of a run are listed in order
- **WHEN** a person stores a comment and then a rating on a run's report
- **THEN** `loom feedback list <run>` prints the comment first and the rating second, each with its id, kind, target, author kind and time

#### Scenario: A run with no records says so
- **WHEN** a person runs `loom feedback list` on a run with no records
- **THEN** the output says that the run has no feedback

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

### Requirement: A record that breaks several rules names the first one

When a record breaks more than one rule, it SHALL be refused with the reason of the first rule that it breaks. A file of records refuses a record of kind `answer` before any other rule. After that the order is: the run and the artifact that its target names, its kind, its author, its scope, the form of target that its kind takes (a gate or an artifact, and the whole artifact for a rating and an accept), the part of the artifact that its selector names, and then the other rules of its kind.

#### Scenario: A missing part comes before an undeclared field
- **WHEN** a record corrects the field `vendor` of the item `CVE-2026-1234` of `report.md`, and the topology declares no items for `report.md`
- **THEN** the record is refused, and the reason names the item and says that the artifact declares no items

#### Scenario: An artifact that the run does not have comes before an unknown kind
- **WHEN** a person imports a file with a record of kind `note` on the artifact `missing.md`, which no step of the run delivered
- **THEN** the command fails, names the artifact `missing.md`, and stores nothing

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

### Requirement: Feedback on an artifact is feedback on what a step returned

A feedback record that targets an artifact SHALL target one that a step of the run returned. Loom SHALL refuse a record on the question, the prompt or the snapshot that the run took in at its start, name the artifact, and store no record.

#### Scenario: Feedback on what the run took in is refused
- **WHEN** a person comments on `question`, or accepts it, for a run that has the artifact `<run>/question`
- **THEN** the command fails, says that no step delivered `question`, and the run has no new feedback record
