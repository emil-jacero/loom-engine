# gate-answers Specification

## Purpose

How a run that waits at a gate takes a person's answer, alone or together with a file of feedback records.

## Requirements

### Requirement: A waiting gate takes one of its declared answers

`loom answer <run> <answer>` SHALL record the answer of the gate at which the run waits, move the run on as the topology says, and print the run's new status and state. It takes an optional comment. The kernel MUST refuse an answer that the gate does not declare, and an answer to a run that is not waiting at a gate. The kernel MUST also refuse `loom answer` at a gate whose list of methods does not hold the command line.

#### Scenario: A declared answer moves the run on
- **WHEN** a run waits at a gate that declares `approve` and `revise`, and a person runs `loom answer <run> approve`
- **THEN** the command prints the run's new status and state, and the run is no longer waiting at that gate

#### Scenario: An answer that the gate does not declare is refused
- **WHEN** a person runs `loom answer <run> maybe` at a gate that declares `approve` and `revise`
- **THEN** the command fails, names the gate's answers, and the run still waits

#### Scenario: A run that is not waiting is refused
- **WHEN** a person answers a run that is delivered
- **THEN** the command fails and says that the run is not waiting for an answer

#### Scenario: An unknown run is refused
- **WHEN** a person answers a run id that does not exist
- **THEN** the command fails and names the run

#### Scenario: A gate that does not list the command line refuses the answer
- **WHEN** a run waits at a gate whose list of methods holds only a page, and a person runs `loom answer <run> approve`
- **THEN** the command fails, says that the gate does not allow the command line, names the allowed method, and the run still waits

### Requirement: A gate answer is a feedback record

Every accepted gate answer SHALL also be stored as a feedback record of kind `answer`. Its target is the gate in the run, its value is the answer, and its text is the comment.

#### Scenario: An answer shows in the run's feedback
- **WHEN** a person runs `loom answer <run> revise --comment "the plan misses pricing"`
- **THEN** `loom feedback list <run>` shows a record of kind `answer` on that gate, with the value `revise` and the comment

### Requirement: A gate answer takes a file of feedback records

`loom answer <run> <answer> --feedback <file>` SHALL read a file of records in the record format, check every record, and save the answer and all records together. When one record is refused, the kernel MUST save nothing, and the run MUST still wait at the gate. The file MUST NOT hold a record of kind `answer`.

#### Scenario: An answer and its records are saved together
- **WHEN** a person answers `revise` with a file of two valid comments on the artifact that the gate shows
- **THEN** the run moves on, and `loom feedback list <run>` shows the answer and the two comments

#### Scenario: A refused record saves nothing
- **WHEN** a person answers `revise` with a file whose second record names a quote that is not in the artifact
- **THEN** the command fails, says which record was refused and why, the run still waits at the gate, and `loom feedback list <run>` shows no new record

#### Scenario: A gate answer in the file is refused
- **WHEN** a person answers `revise` with a file that holds a record of kind `answer`
- **THEN** the command fails, says that an answer is given with `loom answer`, and the run still waits at the gate

#### Scenario: A stop halfway leaves both or neither
- **WHEN** the kernel stops while it saves an answer with its records, and is started again
- **THEN** the run has the answer and every record of the file, or it still waits at the gate with none of them
