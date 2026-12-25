# run-go-on Specification

## Purpose

How a run goes on from a step of a run that has ended, with something changed, so that a person need not pay again for the steps before it.

## Requirements

### Requirement: A run that goes on is a new run

`loom go-on <run> <step>` SHALL create a run that starts at that step and print its id. `--visit <number>` SHALL name a visit, and without it the last one SHALL count. The step MAY be a gate, where the new run then waits, also when that gate was switched off in the earlier run. The earlier run SHALL NOT change. The new run SHALL be created whole or not at all.

#### Scenario: From a step in the middle
- **WHEN** a person goes on from `research` of a delivered run
- **THEN** the new run launches `research` and the steps after it, and the journal of the earlier run is as before

#### Scenario: From a gate
- **WHEN** a person goes on from the gate `plan`
- **THEN** the new run waits at `plan` and shows the plan of the earlier run

#### Scenario: From a gate that was off
- **WHEN** a person goes on from the gate `plan` of a run in which it was switched off
- **THEN** the new run waits at `plan`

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

A person MAY change an input of the run, a memory, a thing that an earlier step gave, and the comment and the fields of an answer, with `--input`, `--memory`, `--thing`, `--comment` and `--field`. The new run SHALL record each change as the entry `loom.change`, and `loom status` and the document of the run SHALL name it. A changed thing SHALL be an artifact of the new run, made by who changed it, also when the step wrote it through a memory. The artifact that the memory names SHALL then stay as it is. A changed answer SHALL count as given at that moment.

#### Scenario: A better plan
- **WHEN** a person goes on from `research` with other `angles` of `scope`
- **THEN** `research` gets the new ones, the status of the run prints `changed   step/scope/angles`, and `scope` is not launched

### Requirement: A change that does nothing is refused

A change that no step from there on takes, and that no gate from there on shows, MUST be refused. So MUST data that is no JSON, and a thing that does not fit the fields of its kind. A change of a thing that a gate shows and no step takes in SHALL be made, and `loom go-on` SHALL say on its error output that no later step works with it.

#### Scenario: A change that would do nothing
- **WHEN** a person goes on from `research` with another prompt, and neither `research` nor a later step takes the prompt
- **THEN** no run is created, and the error says so

### Requirement: A yes at a gate is a yes to the draft that it asks about

A draft is a revision of a project artifact that a taken visit wrote through a memory. A gate asks about it when the run comes to that gate before the step of the draft runs again, and the gate shows something that this step gave last or asks with its words. The next gate asks about a draft that nobody let stand yet, whatever it shows. A gate that is off asks nobody. The kernel MUST refuse to go on to such a gate when a newer revision of the artifact counts already, because a yes would change nothing. The refusal SHALL name what helps: a change by hand with `loom artifact edit`, another draft, or a new run. It MUST refuse a change of any thing that the step of the draft gave or that the gate shows, and a memory that binds the run to another artifact in its place, because a yes would then not be about the draft. It MUST also refuse a changed draft that no gate asks about and that does not count yet, because it never would. Each refusal SHALL name the artifact and the revision. `GET /api/runs/<run>/go-on` SHALL leave out what cannot be changed for that reason.

#### Scenario: A newer revision counts already
- **WHEN** a run of `recall` was abandoned at `review` with the draft `lessons@2`, a later run was delivered with `lessons@3`, and a person goes on from `review` of the first
- **THEN** no run is created, and the error names both revisions

#### Scenario: Another text for the lessons
- **WHEN** a person goes on from `review` of a run of `recall` with another `review.md`
- **THEN** no run is created, and the error says that the lessons stay as they are

#### Scenario: From a step before the draft
- **WHEN** a person goes on from the step that writes the draft
- **THEN** the run is created, and it writes a draft of its own

### Requirement: A yes takes away nothing that a person approved in between

A step writes a project artifact anew when it takes in a memory that is declared with `write` and writes the next revision through it, as `distill` of `recall` does. The kernel MUST refuse to go on when such a step can run in the new run and would start from an older revision than the newest that counts. The refusal SHALL name both revisions and the way that helps, `--memory <memory>=<name>`, which binds the newest one. When the newest one that counts is the draft that a gate asks about again, the kernel SHALL go on, because sending that draft back is what leads to the step. The kernel MUST also refuse to go on to a gate that asks about a draft of such a step, when a newer revision than the one that the draft started from counts by now, and it is not the draft itself. A step that only reads the memory, while another step writes it, MUST NOT be refused for this reason.

#### Scenario: The step would start from an older revision
- **WHEN** a run of `recall` read `lessons@1`, `lessons@3` counts, and a person goes on from `distill` of that run
- **THEN** no run is created, and the error names both revisions and `--memory recall=lessons`

#### Scenario: The newest lessons are bound
- **WHEN** the person goes on from `distill` with `--memory recall=lessons`
- **THEN** the run is created, and its draft starts from `lessons@3`

#### Scenario: The draft starts from an older revision
- **WHEN** two runs of `recall` that read `lessons@1` wrote `lessons@2` and `lessons@3`, the person approved the first and abandoned the second, and goes on from `review` of the second
- **THEN** no run is created, and the error says that `lessons@2` counts by now

#### Scenario: A step that only reads
- **WHEN** a newer score of the advisory counts, and a person goes on from `match`, `score` or `file` of an older run of `advisories`
- **THEN** the run is created

### Requirement: A run that cannot go on says why

The kernel MUST refuse to go on from a run that has not ended, from a step or a visit that the run never came to, from a run whose steps do not say what they take in, and from one whose workflow folder is gone. It MUST refuse another question for a workflow that reads a snapshot. Each refusal SHALL name the run and the reason, and create nothing. A run from before the day was an input SHALL go on with the day on which it started.

#### Scenario: A run that still runs
- **WHEN** a person goes on from a run that waits at a gate
- **THEN** the command fails and says that only a run that has ended goes on

#### Scenario: A run from before steps declared what they take in
- **WHEN** a person goes on from such a run
- **THEN** the command fails and says that Loom cannot tell what its steps need

### Requirement: A changed workflow is used only when the person says so

When the workflow, or the code of a step from there on, is not what it was in the earlier run, the kernel MUST refuse and name the steps that it knows to have changed. Of a step that the earlier run never came to, the kernel SHALL compare the code of its own module, and not that of a module which it calls, because no visit says what that one was. With `--with-changes` the new run SHALL use the workflow as it is now, and record that.

#### Scenario: A module was edited in between
- **WHEN** a person edits the module of `write` and goes on from `research`
- **THEN** the command fails, names `write`, and names the flag `--with-changes`

### Requirement: The web API goes on from a step

`GET /api/runs/<run>/go-on?step=<step>&visit=<number>` SHALL answer what the step took in there, each thing with its source and its text. It SHALL leave out the question of a workflow that reads a snapshot, because no other one is taken. The `note` of a thing SHALL say when no step from there on takes it in. `POST /api/runs/<run>/go-on` SHALL create the run, with `step`, `visit`, `inputs`, `memory`, `things`, `comments`, `fields`, `with_changes`, `started_by` and `key`, and answer as a start does. It SHALL answer 404 for an unknown run, 409 for a workflow that has changed, and 400 for any other refusal and for a field that it does not know.

#### Scenario: A program sends the same request twice
- **WHEN** a program sends a go-on with a `key` twice
- **THEN** the first one answers 201 and the second one 200, with the same run

### Requirement: Nothing goes out a second time before a person allows it

In a run that goes on, the kernel MUST NOT launch a step that may change something outside before a person has allowed that step in that run. The run SHALL wait there, and the entry `loom.hold` SHALL name the grants and the keys, and the hosts that a step with a key may reach by its grants. A grant that reads a value of a memory SHALL be named with that value, in the entry and in the text. A step may change something when its grants let it, and when it holds a key itself (`secrets`), because Loom cannot see what it does with that key. `GET` of the connector `http` and `read` of the connector `github` change nothing, and every other act does. A workflow step SHALL count with the steps inside it, and not with its own grants, which only bound theirs. In the grants of such an inner step `{run}` SHALL stay as it is, and the text SHALL say that it is the id of each inner run.

#### Scenario: A run that pushed
- **WHEN** a person goes on from a step before the push of a run that pushed
- **THEN** the new run waits at the step that pushes, and the service gets no call from that step

#### Scenario: A step that only reads
- **WHEN** a run goes on through a step whose only act is `read`
- **THEN** the step is launched, and nobody is asked

#### Scenario: A step that holds a key
- **WHEN** a run goes on through a step that names a key under `secrets`
- **THEN** the run waits at that step, and the text names the variable of the key and the hosts in the grants of the step

#### Scenario: A repo that a memory names
- **WHEN** a run goes on through a step that may push to the repo that the memory `repo` names
- **THEN** the run waits at that step, and the text names the repo itself

#### Scenario: A first run
- **WHEN** a person starts a run of the same workflow with `loom run`
- **THEN** no step is held

### Requirement: A person allows the step or ends the run

A run that waits before such a step SHALL be shown as a waiting gate of the gate kind `choice`, with the id of the step, a text that names the acts and the keys, and the answers `allow` and `abandon`. The command line, the viewer and the web API SHALL take them. The kernel MUST refuse any other answer, and feedback with it. `abandon` SHALL end the run.

#### Scenario: A person allows the push
- **WHEN** a person answers `allow`
- **THEN** the step is launched, and the visit has the number that it would have had

#### Scenario: A person says no
- **WHEN** a person answers `abandon`
- **THEN** the run ends as abandoned at that step, and the service gets no call

### Requirement: A yes counts for one step in one run

The answer `allow` SHALL be recorded as `loom.allow` and SHALL count for that step in that run, for each of its visits. It SHALL be no answer that a step can take in. When a launch of an allowed step broke off after it may have changed something outside, the kernel MUST NOT launch the step again before a person allows it once more. That SHALL also hold for a step of a run inside a run that goes on. The launches that broke off SHALL stay counted.

#### Scenario: The next step that pushes
- **WHEN** a later step of the same run may change something outside too
- **THEN** the run waits again before that step

#### Scenario: The kernel stops after the push
- **WHEN** the kernel is killed after an allowed step has pushed and before the step has ended
- **THEN** the run waits at that step again, and the service gets no second push until a person allows it

#### Scenario: The launch fails before any call
- **WHEN** the launch of an allowed step without a key fails before it called anything
- **THEN** the step is launched again, and nobody is asked

#### Scenario: A run that goes on from an allowed one
- **WHEN** a person goes on from a run in which they allowed the step
- **THEN** the new run waits before that step again
