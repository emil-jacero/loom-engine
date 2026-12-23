# gate-methods Specification

## Purpose

How a workflow declares the methods through which a person answers a gate or gives feedback on an artifact, how the kernel refuses a method that is not listed, and how a person sees the allowed methods of a run.

## Requirements

### Requirement: A workflow declares the methods of an artifact

The `feedback` block of the topology SHALL take, for each artifact name, an optional list of methods through which a person gives feedback on that artifact. A method of the kind `annotate` on an artifact names a module and an optional function (defaulting to `annotate`). It MUST NOT name an input or a result, because the artifact is the input and no gate is answered. The method `command` is the command line, and the method `viewer` is the web API of the viewer.

#### Scenario: An artifact with a well-formed list starts a run
- **WHEN** the `feedback` block lists, for `report.md`, the method `command` and a method `annotate` with a module and a function
- **THEN** `loom start` creates the run

#### Scenario: A result on an artifact's method is refused
- **WHEN** a method `annotate` of an artifact maps the result `approve` to an answer
- **THEN** `loom start` fails, names the artifact, and creates no run

#### Scenario: A workflow manifest artifact annotate method defaults function to annotate
- **WHEN** a `loom.workflow/v1` manifest lists an artifact method `annotate` with a module and omits `function`
- **THEN** validation succeeds and the method uses the function `annotate`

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

The deep-research workflow and the stub workflow SHALL declare the gate `plan` as a review that shows `plan.md`, with the page of `modules/plannotator` that maps `approve` to `approve` and `feedback` to `revise`. For `report.md` they SHALL list the methods `command` and `viewer` and a method `annotate`.

#### Scenario: A run of the stub workflow shows the methods of its plan gate
- **WHEN** a run of the stub workflow waits at the gate `plan`, and a person runs `loom status <run>`
- **THEN** the output names the gate kind `review` and the methods `command`, `viewer` and `annotate`

#### Scenario: A run of the stub workflow shows the methods of its report
- **WHEN** a person starts a run of the stub workflow and runs `loom feedback fields <run>`
- **THEN** the output names the methods `command`, `viewer` and `annotate` under `report.md`

#### Scenario: A run of the deep-research workflow shows the methods of its report
- **WHEN** a person starts a run of the deep-research workflow and runs `loom feedback fields <run>`
- **THEN** the output names the methods `command`, `viewer` and `annotate` under `report.md`

### Requirement: The deep-research workflow delivers its plan as an artifact

The step before the gate `plan` SHALL deliver the plan as the artifact `plan.md`, in the deep-research workflow and in the stub workflow. The text of `plan.md` SHALL name each angle of the plan with its question and its reason.

#### Scenario: A run of the stub workflow lists its plan
- **WHEN** a run of the stub workflow waits at the gate `plan`, and a person runs `loom status <run>`
- **THEN** the output lists the artifact `plan.md`

#### Scenario: The plan of the deep-research workflow names each angle
- **WHEN** the plan step of the deep-research workflow ends with a plan of two angles
- **THEN** its artifact `plan.md` names both questions, each with its reason

### Requirement: An artifact allows only the methods it lists

An artifact with no list of methods in the `feedback` block SHALL allow the command line and the web API. An artifact with a list SHALL allow exactly the methods on it. The kernel MUST refuse a record that comes through a method that its artifact does not list, and MUST say which methods the artifact allows.

#### Scenario: An artifact that lists only a page refuses a comment from the command line
- **WHEN** the `feedback` block lists only a method `annotate` for `report.md`, and a person runs `loom feedback comment <run> report.md "<remark>"`
- **THEN** the command fails, names the allowed method, and `loom feedback list <run>` shows no new record

#### Scenario: An artifact that lists only a page refuses an imported record
- **WHEN** the `feedback` block lists only a method `annotate` for `report.md`, and a person imports a file with a comment on `report.md`
- **THEN** the command fails, names the allowed method, and stores nothing

#### Scenario: An artifact with no list takes a comment from the command line
- **WHEN** the `feedback` block has no list of methods for `report.md`, and a person runs `loom feedback comment <run> report.md "<remark>"`
- **THEN** the command prints the id of the new record
