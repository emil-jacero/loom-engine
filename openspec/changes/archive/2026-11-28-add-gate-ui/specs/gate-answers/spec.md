# Spec Delta

## MODIFIED Requirements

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
