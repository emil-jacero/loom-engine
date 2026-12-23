# Spec Delta

## REMOVED Requirements

### Requirement: A workflow declares the methods of a gate

**Reason**: A gate no longer lists its methods. It declares its gate kind, what it shows and its page, and each method serves the kinds it can.

**Migration**: See the requirements "A workflow declares the kind of a gate" and "Each method serves the gate kinds it can" of gate-kinds. A run stored with a list keeps working, as "A run from before gate kinds still answers" says.

### Requirement: A method that is not listed is refused

**Reason**: Its gate scenarios name a list of methods on a gate, which a gate no longer has. The rule still holds for an artifact.

**Migration**: See "An artifact allows only the methods it lists" below for an artifact, and "Each method serves the gate kinds it can" of gate-kinds for a gate.

## ADDED Requirements

### Requirement: An artifact allows only the methods it lists

An artifact with no list of methods in the `feedback` block SHALL allow the command line only. An artifact with a list SHALL allow exactly the methods on it. The kernel MUST refuse a record that comes through a method that its artifact does not list, and MUST say which methods the artifact allows.

#### Scenario: An artifact that lists only a page refuses a comment from the command line
- **WHEN** the `feedback` block lists only a method `annotate` for `report.md`, and a person runs `loom feedback comment <run> report.md "<remark>"`
- **THEN** the command fails, names the allowed method, and `loom feedback list <run>` shows no new record

#### Scenario: An artifact that lists only a page refuses an imported record
- **WHEN** the `feedback` block lists only a method `annotate` for `report.md`, and a person imports a file with a comment on `report.md`
- **THEN** the command fails, names the allowed method, and stores nothing

#### Scenario: An artifact with no list takes a comment from the command line
- **WHEN** the `feedback` block has no list of methods for `report.md`, and a person runs `loom feedback comment <run> report.md "<remark>"`
- **THEN** the command prints the id of the new record

## MODIFIED Requirements

### Requirement: An answer records its method

The journal record of a gate answer SHALL name the method that gave the answer: `command` for the command line, `viewer` for the viewer, and `annotate` for the page of a module.

#### Scenario: An answer from the command line names the command line
- **WHEN** a person answers a gate with `loom answer`
- **THEN** the journal record of that answer names the method `command`

#### Scenario: An answer from the viewer names the viewer
- **WHEN** a person answers a gate with a button of the viewer
- **THEN** the journal record of that answer names the method `viewer`

### Requirement: A person sees the allowed methods

`loom status <run>` SHALL print the gate kind of the gate at which the run waits, and the methods that serve that kind. `loom feedback fields <run>` SHALL print the allowed methods of each artifact that declares a list.

#### Scenario: A waiting gate shows its methods
- **WHEN** a run waits at a review gate that names a page, and a person runs `loom status <run>`
- **THEN** the output names the gate kind `review` and the methods `command`, `viewer` and `annotate`

#### Scenario: A gate with no list shows the command line
- **WHEN** a run waits at a gate with no `gate_kind`, and a person runs `loom status <run>`
- **THEN** the output names the gate kind `choice` and the methods `command` and `viewer`

#### Scenario: An artifact shows its methods
- **WHEN** the `feedback` block lists `command` and `annotate` for `report.md`, and a person runs `loom feedback fields <run>`
- **THEN** the output names the methods `command` and `annotate` under `report.md`

### Requirement: The deep-research workflow declares its methods

The deep-research workflow and the stub workflow SHALL declare the gate `plan` as a review that shows `plan.md`, with the page of `modules/plannotator` that maps `approve` to `approve` and `feedback` to `revise`. For `report.md` they SHALL list the method `command` and a method `annotate`.

#### Scenario: A run of the stub workflow shows the methods of its plan gate
- **WHEN** a run of the stub workflow waits at the gate `plan`, and a person runs `loom status <run>`
- **THEN** the output names the gate kind `review` and the methods `command`, `viewer` and `annotate`

#### Scenario: A run of the stub workflow shows the methods of its report
- **WHEN** a person starts a run of the stub workflow and runs `loom feedback fields <run>`
- **THEN** the output names the methods `command` and `annotate` under `report.md`

#### Scenario: A run of the deep-research workflow shows the methods of its report
- **WHEN** a person starts a run of the deep-research workflow and runs `loom feedback fields <run>`
- **THEN** the output names the methods `command` and `annotate` under `report.md`
