# run-go-on Specification

## Purpose

How a run goes on from a step of a run that has ended, with something changed, so that a person need not pay again for the steps before it.

## Requirements

### Requirement: A run that goes on is a new run

`loom go-on <run> <step>` SHALL create a run that starts at that step and print its id. `--visit <number>` SHALL name a visit, and without it the last one SHALL count. The step MAY be a gate, where the new run then waits. The earlier run SHALL NOT change. The new run SHALL be created whole or not at all.

#### Scenario: From a step in the middle
- **WHEN** a person goes on from `research` of a delivered run
- **THEN** the new run launches `research` and the steps after it, and the journal of the earlier run is as before

#### Scenario: From a gate
- **WHEN** a person goes on from the gate `plan`
- **THEN** the new run waits at `plan` and shows the plan of the earlier run

#### Scenario: The kernel stops in the middle
- **WHEN** the kernel is killed at any of its writes while such a run is at work
- **THEN** the next one goes on with it, and no step before the chosen one is launched

### Requirement: The visits before the step are taken over

The new run SHALL NOT launch a visit from before the chosen one. A table SHALL say for each of them which run and which visit it was taken from, also when that run went on from another one itself, and no entry SHALL be copied. `loom status`, `loom artifact list --run` and the document of the run SHALL name the run that did each one. The number of a visit SHALL count on from the earlier run.

#### Scenario: The status says where a step comes from
- **WHEN** a person looks at a run that went on from `research` of the run `r-1`
- **THEN** `loom status` prints `taken     scope, visit 1, from r-1: done`, and that the run goes on from `r-1`

#### Scenario: A run goes on from a run that went on
- **WHEN** a person goes on from `write` of a run that itself went on from `research` of the run `r-1`
- **THEN** `scope` is taken from `r-1`, and `research` from the run in between

#### Scenario: Nothing changed
- **WHEN** a run goes on from a step and nothing was changed
- **THEN** the first visit of that step has the digest that it has in the earlier run

### Requirement: A person changes what the steps take in

A person MAY change an input of the run, a memory, a thing that an earlier step gave, and the comment and the fields of an answer, with `--input`, `--memory`, `--thing`, `--comment` and `--field`. The new run SHALL record each change as the entry `loom.change`, and `loom status` and the document of the run SHALL name it. A changed thing SHALL be an artifact of the new run, made by who changed it. A changed answer SHALL count as given at that moment.

#### Scenario: A better plan
- **WHEN** a person goes on from `research` with other `angles` of `scope`
- **THEN** `research` gets the new ones, the status of the run prints `changed   step/scope/angles`, and `scope` is not launched

### Requirement: A change that does nothing is refused

A change that no step from there on takes, and that no gate from there on shows, MUST be refused. So MUST data that is no JSON, and a thing that does not fit the fields of its kind.

#### Scenario: A change that would do nothing
- **WHEN** a person goes on from `research` with another prompt, and neither `research` nor a later step takes the prompt
- **THEN** no run is created, and the error says so

### Requirement: A run that cannot go on says why

The kernel MUST refuse to go on from a run that has not ended, from a step or a visit that the run never came to, from a run whose steps do not say what they take in, and from one whose workflow folder is gone. It MUST refuse another question for a workflow that reads a snapshot. Each refusal SHALL name the run and the reason, and create nothing. A run from before the day was an input SHALL go on with the day on which it started.

#### Scenario: A run that still runs
- **WHEN** a person goes on from a run that waits at a gate
- **THEN** the command fails and says that only a run that has ended goes on

#### Scenario: A run from before steps declared what they take in
- **WHEN** a person goes on from such a run
- **THEN** the command fails and says that Loom cannot tell what its steps need

### Requirement: A changed workflow is used only when the person says so

When the workflow, or the code of a step from there on, is not what it was in the earlier run, the kernel MUST refuse and name the steps that it knows to have changed. With `--with-changes` the new run SHALL use the workflow as it is now, and record that.

#### Scenario: A module was edited in between
- **WHEN** a person edits the module of `write` and goes on from `research`
- **THEN** the command fails, names `write`, and names the flag `--with-changes`

### Requirement: The web API goes on from a step

`GET /api/runs/<run>/go-on?step=<step>&visit=<number>` SHALL answer what the step took in there, each thing with its source and its text. `POST /api/runs/<run>/go-on` SHALL create the run, with `step`, `visit`, `inputs`, `memory`, `things`, `comments`, `fields`, `with_changes`, `started_by` and `key`, and answer as a start does. It SHALL answer 404 for an unknown run, 409 for a workflow that has changed, and 400 for any other refusal and for a field that it does not know.

#### Scenario: A program sends the same request twice
- **WHEN** a program sends a go-on with a `key` twice
- **THEN** the first one answers 201 and the second one 200, with the same run
