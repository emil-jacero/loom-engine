# Spec Delta

## MODIFIED Requirements

### Requirement: The frozen file lists each run with its state

For each listed run, the frozen file SHALL hold its status, its module digest, its input, its memory and the number of its last journal record at the time of the freeze. A run that has not ended SHALL be listed like every other run.

#### Scenario: A listed run names what it was started with
- **WHEN** a run of the named workflow was started with a memory bound to revision 2 of a project artifact, and is delivered
- **THEN** the frozen file lists that run with the status delivered, its module digest, its input, and that memory with the project artifact, revision 2 and the digest

#### Scenario: A run that has not ended is listed
- **WHEN** a run of the named workflow waits at a gate when the new run is created
- **THEN** the frozen file lists that run with the status waiting and with the number of its last journal record

### Requirement: The frozen file lists the revisions of each bound project artifact

The frozen file SHALL hold each revision of each project artifact that the new run bound to a memory, whoever made the revision. For each revision it SHALL hold the number, the digest, the maker, the time and the why.

#### Scenario: The revisions of a bound project artifact are listed
- **WHEN** the new run bound a memory to a project artifact with two revisions
- **THEN** the frozen file lists both revisions of that project artifact, each with its number, its digest, its maker and its why

#### Scenario: A draft of a run that has not ended is listed
- **WHEN** another run wrote revision 3 of that project artifact through a memory and still waits at a gate
- **THEN** the frozen file lists revision 3 with that run as its maker

#### Scenario: A project artifact with no revision is listed with none
- **WHEN** the new run bound a memory with `write` to a name that has no revision yet
- **THEN** the frozen file names that project artifact with an empty list of revisions

