# feedback-records

## ADDED Requirements

### Requirement: Feedback on an artifact is feedback on what a step returned

A feedback record that targets an artifact SHALL target one that a step of the run returned. Loom SHALL refuse a record on the question, the prompt or the snapshot that the run took in at its start, name the artifact, and store no record.

#### Scenario: Feedback on what the run took in is refused
- **WHEN** a person comments on `question`, or accepts it, for a run that has the artifact `<run>/question`
- **THEN** the command fails, says that no step delivered `question`, and the run has no new feedback record

## MODIFIED Requirements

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
