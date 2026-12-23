# Spec Delta

## REMOVED Requirements

### Requirement: A waiting gate takes one of its declared answers

**Reason**: Its scenario "A gate that does not list the command line refuses the answer" names a list of methods on a gate, which a gate no longer has: the command line answers every gate kind.

**Migration**: See "A waiting gate takes a declared answer from the command line" below, which keeps the other scenarios and adds the fields of a form.

## ADDED Requirements

### Requirement: A waiting gate takes a declared answer from the command line

`loom answer <run> <answer>` SHALL record the answer of the gate at which the run waits, at a gate of every kind, move the run on as the topology says, and print the run's new status and state. It takes an optional comment, and at a form a `--field <name>=<value>`, or `--field=<name>=<value>`, for each field it gives, read by the field's type. The kernel MUST refuse an answer that the gate does not declare, a run that is not waiting at a gate, and fields that gate-kinds refuses.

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

#### Scenario: A form takes its fields from the command line
- **WHEN** a run waits at a form with a `number` field `budget` and a `one_of` field `model`, and a person runs `loom answer <run> go --field budget=5 --field model=large`
- **THEN** the run moves on, and the bundle of the next step holds the field `budget` with the number 5 and `model` with `large`

#### Scenario: A field flag with an equals sign is read alike
- **WHEN** a run waits at a form with a `number` field `budget`, and a person runs `loom answer <run> go --field=budget=5`
- **THEN** the run moves on, and the bundle of the next step holds the field `budget` with the number 5

#### Scenario: A field value that does not read as its type is refused
- **WHEN** a person runs `loom answer <run> go --field budget=five` at a form whose `budget` is a `number`
- **THEN** the command fails, names the field and its type, and the run still waits

#### Scenario: A field flag with no value is refused
- **WHEN** a person runs `loom answer <run> go --field budget` at a form
- **THEN** the command fails, says that a field takes `<name>=<value>`, and the run still waits
