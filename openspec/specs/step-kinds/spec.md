# step-kinds Specification

## Purpose

The two kinds of step beside the agent step: a process step, which runs a program with no model, and a workflow step, which starts a run inside the run, or one run for every item of a list. How they are declared, what they give, and how their runs are started, limited, stopped and carried on after a restart.

## Requirements

### Requirement: A process step runs a program with no model

A step of the kind `process` SHALL name a `module` and SHALL take, give and end as an agent step does, through the same entry function `run`, bundle and envelope. Its launch SHALL get no key of a model provider, no address of the model proxy and no `--allow-llm`. A manifest whose process step names `builtin_tools` MUST be refused.

#### Scenario: A program gives its result with no model call
- **WHEN** a run of `stub-item` goes through its process step `rate`
- **THEN** the step ends as `done` with the things that it declares, and the journal of the run holds no model call

#### Scenario: A program that asks for a model fails
- **WHEN** the module of a process step asks Dagger for a model
- **THEN** the launch fails, the journal holds the reason, and no model call goes out

### Requirement: A workflow step starts a run inside the run

A step of the kind `workflow` SHALL name a `workflow`: the folder with that name beside the folder of the outer workflow, or else the one folder there whose `workflow.json` has the name. The inner run SHALL be a run like any other, with its own id, journal, status and artifacts, and its start entry SHALL name the outer run, the step and the visit as its `parent`. While its inner runs are open, the outer run SHALL have the status `inside`.

#### Scenario: The outer run waits and goes on with what was delivered
- **WHEN** the inner run of a workflow step is delivered
- **THEN** the step ends as `done` with the last thing of each name that it gives and that the inner run gave, and the outer run goes on

#### Scenario: A gate inside is answered like any other
- **WHEN** an inner run waits at a gate, and a person runs `loom answer <inner run> approve`
- **THEN** the inner run goes on, and the outer run goes on when the inner run has ended

#### Scenario: An inner run that is not delivered fails the step
- **WHEN** an inner run ends as `abandoned`, by its workflow or by a person
- **THEN** the workflow step ends as `invalid`, with an error that names the inner run and says why it ended

### Requirement: A workflow step binds the inputs of its inner run

A workflow step SHALL bind the `question` of the inner run under `inputs`, and MAY bind its `prompt`, each to an input of the run, the answer of a gate or a thing that a step gave. A value that is no text SHALL go in as its JSON. Under `memory` it MAY bind a memory of the inner workflow to one of the outer.

#### Scenario: The question of the outer run goes in
- **WHEN** a workflow step binds `question` to `{"input": "question"}`
- **THEN** the inner run has the question of the outer run

### Requirement: The inner workflow is fixed when the outer run starts

`loom check` and `loom start` SHALL load and check the workflow of each workflow step. The start of a run SHALL store it with the run, and its digest SHALL be part of the digest of the outer workflow.

#### Scenario: A change of the inner manifest does not reach a run that has started
- **WHEN** the `workflow.json` of the inner workflow is changed or removed after the outer run started
- **THEN** each inner run of that outer run uses the workflow as it was at the start

### Requirement: Every inner run gets the same program

Before each launch in an inner run, the kernel SHALL compare the code of a local module, with the local packages that it uses, with the digest from the start. When they differ, the step MUST end as `invalid` with that reason and no launch.

#### Scenario: A program that changes under a list
- **WHEN** a person edits the module of the inner workflow while the first item of a list waits at its gate
- **THEN** the run of the second item ends with no launch, and the outer step names that item and says that the module has changed

### Requirement: A workflow step that cannot work is refused

`loom check` and `loom start` MUST refuse a workflow that contains itself, at once or through others, and SHALL show the way back. They MUST also refuse a give that no step of the inner workflow gives, a memory that one of the two workflows does not declare, an inner workflow that reads a snapshot, and an inner step with a grant that the workflow step does not have.

#### Scenario: A workflow that contains itself is refused
- **WHEN** the workflow `a` starts `b`, and `b` starts `a`, and a person runs `loom check a`
- **THEN** the command fails with an error that shows `a -> b -> a`

#### Scenario: An inner step may not reach more than the outer step
- **WHEN** a step of the inner workflow may read from a host that the grants of the workflow step do not have
- **THEN** `loom check` of the outer workflow fails and names the step and the host

### Requirement: What an inner workflow would lose is said before a run

With `each`, `loom check` and `loom start` MUST refuse a memory that the inner workflow writes, because only what the last run writes would count, and a plain give with a kind that has fields, because a list has none. `loom check` SHALL print a note for each memory of the inner workflow that the step does not bind.

#### Scenario: Every item would write the same memory
- **WHEN** a step with `each` binds a memory that its inner workflow writes, and a person runs `loom check`
- **THEN** the command fails and names the step and the memory

#### Scenario: A memory is not bound
- **WHEN** a workflow step starts a workflow with the memory `recall` and binds none, and a person runs `loom check`
- **THEN** the command prints `valid`, and a note that the runs start without `recall`

### Requirement: each starts one inner run for every item

A workflow step MAY have an `each` with the list `of` and a `limit`, which is required. The list SHALL be a JSON list, or a text with one item in each line. At least one input SHALL be `{"item": true}`, the item that the run is for. An item that is empty SHALL end the step as `invalid`, with no run started. At most `limit` inner runs of the step SHALL be open at the same time, and a run that waits at a gate is open.

#### Scenario: A limit holds the third run back
- **WHEN** a list of three items has the limit 2, and the first two runs wait at their gates
- **THEN** the third is not started, and it starts once one of the two has ended

#### Scenario: One item fails and the others go on
- **WHEN** the run of the second of three items ends as `abandoned`
- **THEN** the other two run to their end, and then the step ends as `invalid` with a list that names the item, its run and the reason

### Requirement: A step with each gives lists and files

With `each`, a give with a plain name SHALL be a JSON list with one member for each item, in the order of the items, and `null` where a run did not give it. A give `<name>/*` SHALL be a file `<name>/<number of the item>` for each item.

#### Scenario: Three items give a list and three files
- **WHEN** a step over three items gives `score` and `note.md/*`, and its inner runs are delivered
- **THEN** `score` is a list with three members in the order of the items, and the notes are `note.md/1`, `note.md/2` and `note.md/3`

#### Scenario: An empty list gives empty lists
- **WHEN** the list has no item
- **THEN** the step ends as `done`, and each plain give is an empty list

### Requirement: No inner run starts twice

The kernel SHALL create an inner run and record its place in the outer run in one transaction. After the kernel is killed at any moment, the next `loom serve` SHALL carry the outer run on, and each item SHALL have exactly one inner run.

#### Scenario: The kernel is killed in the middle of a list
- **WHEN** `loom serve` is killed at any step of a list of three items, and a new one starts
- **THEN** the outer run goes to its end, and the store holds three inner runs of it

### Requirement: A stop of the kernel is no failed launch

A launch that ends because `loom serve` was killed or stopped SHALL be done again by the next one, for a step of every kind. It SHALL NOT count as one of the two failed launches after which a step ends as `invalid`.

#### Scenario: The kernel stops three times in one step
- **WHEN** `loom serve` is stopped three times during the launch of one step, and a fourth one runs on
- **THEN** the step is launched again and the run goes on, and the journal holds each cut launch with its reason

### Requirement: The end of the outer run ends its inner runs

When a person abandons a run that is `inside`, the run and each of its open inner runs SHALL end in one transaction, with the inner runs of those too: a ready, waiting or inside run as `abandoned`, and a running run through a stop request. An inner run that was not started yet SHALL never start. The end of an inner run SHALL name the outer run and its reason.

#### Scenario: A list is abandoned
- **WHEN** one inner run waits at a gate, one is running and one is not started, and a person abandons the outer run
- **THEN** the first is `abandoned` at once, `loom serve` cuts the second and ends it as `abandoned`, and the third never starts

### Requirement: loom serve launches several runs at the same time

`loom serve` SHALL launch the steps of up to `--parallel` runs at the same time, 4 by default, and never two steps of one run. With `--parallel 1` it SHALL do one launch after the other. An error of the store SHALL cut the launches that are at work, and `loom serve` SHALL record each of them before it ends with the error.

#### Scenario: Two inner runs are at work together
- **WHEN** a list with the limit 2 has two items whose steps take some seconds each, and `loom serve` runs with its default
- **THEN** the two launches are open at the same time

### Requirement: loom status shows the runs inside a run

`loom status <run>` SHALL show one line for each inner run of the run, with its step, its number, the start of the text of its item, its id, its status and its step, or that it is not started yet. For an inner run it SHALL show the outer run and the step that started it.

#### Scenario: A person finds the run that waits
- **WHEN** a person runs `loom status` on a run whose second inner run waits at the gate `check`
- **THEN** a line names that inner run with `waiting at check`
