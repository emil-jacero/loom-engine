# gate-methods Specification

## MODIFIED Requirements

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
