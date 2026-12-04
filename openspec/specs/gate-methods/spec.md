# gate-methods Specification

## Purpose

How a workflow declares the methods through which a person answers a gate or gives feedback on an artifact, how the kernel refuses a method that is not listed, and how a person sees the allowed methods of a run.

## Requirements

### Requirement: A workflow declares the methods of a gate

A gate in the topology SHALL take an optional list of methods. A method has a kind, `command` or `annotate`. A method of the kind `annotate` names a module, an optional function (required in legacy module topologies; defaulting to `annotate` in `loom.workflow/v1` manifests), exactly one artifact as its input, and for each of its two results, `approve` and `feedback`, one of the gate's answers. The kernel MUST refuse a topology whose list is not well formed, when the run starts.

#### Scenario: A gate with a well-formed list starts a run
- **WHEN** a module returns a topology whose gate lists the method `command`, and a method `annotate` with a module, a function, the input `plan.md` and a result for `approve` and for `feedback` that the gate declares as answers
- **THEN** `loom start` creates the run

#### Scenario: A gate with no list still starts
- **WHEN** a module returns a topology whose gate has no list of methods
- **THEN** `loom start` creates the run

#### Scenario: An unknown kind is refused
- **WHEN** a gate lists a method of the kind `form`
- **THEN** `loom start` fails, names the kind, and creates no run

#### Scenario: An empty list is refused
- **WHEN** a gate has a list of methods with no entry
- **THEN** `loom start` fails, names the gate, and creates no run

#### Scenario: A page with no module is refused
- **WHEN** a gate lists a method `annotate` that names a function and no module
- **THEN** `loom start` fails, says that the module is missing, and creates no run

#### Scenario: A result that maps to an undeclared answer is refused
- **WHEN** a gate declares the answers `approve` and `revise`, and its method `annotate` maps the result `feedback` to `reject`
- **THEN** `loom start` fails, names the answer, and creates no run

#### Scenario: A page with two inputs is refused
- **WHEN** a method `annotate` of a gate names the inputs `plan.md` and `notes.md`
- **THEN** `loom start` fails, says that a page takes one input, and creates no run

#### Scenario: A command method that names a module is refused
- **WHEN** a gate lists a method `command` that names a module
- **THEN** `loom start` fails, says that the method `command` names no module, and creates no run

#### Scenario: A page input with no name is refused
- **WHEN** a method `annotate` of a gate names one input whose name is empty
- **THEN** `loom start` fails, says that the input has no name, and creates no run

#### Scenario: A page result with an unknown key is refused
- **WHEN** a method `annotate` of a gate maps the results `approve`, `feedback` and `later`
- **THEN** `loom start` fails, names the result `later`, and creates no run

#### Scenario: A list on an agent step is refused
- **WHEN** a step of the kind `agent` has a list of methods
- **THEN** `loom start` fails, names the step, and creates no run

#### Scenario: A workflow manifest annotate method defaults function to annotate
- **WHEN** a `loom.workflow/v1` manifest lists a gate method `annotate` with a module, input `plan.md`, and mapped results, and omits `function`
- **THEN** validation succeeds and the method uses the function `annotate`

### Requirement: A workflow declares the methods of an artifact

The `feedback` block of the topology SHALL take, for each artifact name, an optional list of methods through which a person gives feedback on that artifact. A method of the kind `annotate` on an artifact names a module and an optional function (required in legacy module topologies; defaulting to `annotate` in `loom.workflow/v1` manifests). It MUST NOT name an input or a result, because the artifact is the input and no gate is answered.

#### Scenario: An artifact with a well-formed list starts a run
- **WHEN** the `feedback` block lists, for `report.md`, the method `command` and a method `annotate` with a module and a function
- **THEN** `loom start` creates the run

#### Scenario: A result on an artifact's method is refused
- **WHEN** a method `annotate` of an artifact maps the result `approve` to an answer
- **THEN** `loom start` fails, names the artifact, and creates no run

#### Scenario: A workflow manifest artifact annotate method defaults function to annotate
- **WHEN** a `loom.workflow/v1` manifest lists an artifact method `annotate` with a module and omits `function`
- **THEN** validation succeeds and the method uses the function `annotate`

### Requirement: A method that is not listed is refused

A gate or an artifact with no list SHALL allow the command line only. A gate or an artifact with a list SHALL allow exactly the methods on it. The kernel MUST refuse an answer or a record that comes through a method that its target does not list, and MUST say which methods the target allows.

#### Scenario: A gate with no list takes an answer from the command line
- **WHEN** a run waits at a gate with no list of methods, and a person runs `loom answer <run> approve`
- **THEN** the run moves on

#### Scenario: A gate that lists only a page refuses the command line
- **WHEN** a run waits at a gate that lists only a method `annotate`, and a person runs `loom answer <run> approve`
- **THEN** the command fails, names the allowed method, and the run still waits

#### Scenario: An artifact that lists only a page refuses a comment from the command line
- **WHEN** the `feedback` block lists only a method `annotate` for `report.md`, and a person runs `loom feedback comment <run> report.md "<remark>"`
- **THEN** the command fails, names the allowed method, and `loom feedback list <run>` shows no new record

#### Scenario: An artifact that lists only a page refuses an imported record
- **WHEN** the `feedback` block lists only a method `annotate` for `report.md`, and a person imports a file with a comment on `report.md`
- **THEN** the command fails, names the allowed method, and stores nothing

#### Scenario: An artifact with no list takes a comment from the command line
- **WHEN** the `feedback` block has no list of methods for `report.md`, and a person runs `loom feedback comment <run> report.md "<remark>"`
- **THEN** the command prints the id of the new record

### Requirement: An answer records its method

The journal record of a gate answer SHALL name the method that gave the answer.

#### Scenario: An answer from the command line names the command line
- **WHEN** a person answers a gate with `loom answer`
- **THEN** the journal record of that answer names the method `command`

### Requirement: A person sees the allowed methods

`loom status <run>` SHALL print the allowed methods of the gate at which the run waits. `loom feedback fields <run>` SHALL print the allowed methods of each artifact that declares a list.

#### Scenario: A waiting gate shows its methods
- **WHEN** a run waits at a gate that lists `command` and `annotate`, and a person runs `loom status <run>`
- **THEN** the output names the methods `command` and `annotate`

#### Scenario: A gate with no list shows the command line
- **WHEN** a run waits at a gate with no list of methods, and a person runs `loom status <run>`
- **THEN** the output names the method `command`

#### Scenario: An artifact shows its methods
- **WHEN** the `feedback` block lists `command` and `annotate` for `report.md`, and a person runs `loom feedback fields <run>`
- **THEN** the output names the methods `command` and `annotate` under `report.md`

### Requirement: The deep-research workflow declares its methods

The deep-research workflow and the stub workflow SHALL list, for the gate `plan`, the method `command` and a method `annotate` that shows `plan.md`. For `report.md` they SHALL list the method `command` and a method `annotate`.

#### Scenario: A run of the stub workflow shows the methods of its plan gate
- **WHEN** a run of the stub workflow waits at the gate `plan`, and a person runs `loom status <run>`
- **THEN** the output names the methods `command` and `annotate`

#### Scenario: A run of the stub workflow shows the methods of its report
- **WHEN** a person starts a run of the stub workflow and runs `loom feedback fields <run>`
- **THEN** the output names the methods `command` and `annotate` under `report.md`

#### Scenario: A run of the deep-research workflow shows the methods of its report
- **WHEN** a person starts a run of the deep-research workflow and runs `loom feedback fields <run>`
- **THEN** the output names the methods `command` and `annotate` under `report.md`

### Requirement: The deep-research workflow delivers its plan as an artifact

The step before the gate `plan` SHALL deliver the plan as the artifact `plan.md`, in the deep-research workflow and in the stub workflow. The text of `plan.md` SHALL name each angle of the plan with its question and its reason.

#### Scenario: A run of the stub workflow lists its plan
- **WHEN** a run of the stub workflow waits at the gate `plan`, and a person runs `loom status <run>`
- **THEN** the output lists the artifact `plan.md`

#### Scenario: The plan of the deep-research workflow names each angle
- **WHEN** the plan step of the deep-research workflow ends with a plan of two angles
- **THEN** its artifact `plan.md` names both questions, each with its reason
