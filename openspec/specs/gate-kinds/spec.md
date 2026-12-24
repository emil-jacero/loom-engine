# gate-kinds Specification

## Purpose

How a gate declares its gate kind, what it shows and its fields, which method serves which kind, and how the kernel checks an answer of each kind.

## Requirements

### Requirement: A workflow declares the kind of a gate

A gate step in `workflow.json` SHALL take an optional `gate_kind`: `choice`, `review` or `form`. A gate with no `gate_kind` SHALL be a choice. The kernel MUST refuse, when the run starts and in `loom check`, a gate whose kind is unknown and a gate that lists `methods`, and each refusal SHALL name the gate.

#### Scenario: A gate with no kind is a choice
- **WHEN** a workflow declares a gate with `answers` and `on` and no `gate_kind`, and a person runs `loom start`
- **THEN** the run is created, and when it waits at that gate `loom status <run>` names the gate kind `choice`

#### Scenario: An unknown kind is refused
- **WHEN** a gate declares `"gate_kind": "grant"`
- **THEN** `loom check` and `loom start` fail, name the gate and the kind, and create no run

#### Scenario: A list of methods on a gate is refused
- **WHEN** a gate declares a list of `methods`
- **THEN** `loom check` and `loom start` fail, name the gate, say that a gate declares its `gate_kind`, and create no run

### Requirement: A review declares what it shows and its page

A review SHALL declare `shows`, a list of one or more artifact names. It MAY declare a `page` with a `module`, an optional `function` (default `annotate`) and `results`, which map the page results `approve` and `feedback` to answers of the gate. A page SHALL show exactly one artifact. The kernel MUST refuse `shows` or a `page` on a gate that is not a review, a review with nothing to show, a page with two artifacts, no module, or a result that is unknown or maps to an undeclared answer.

#### Scenario: A review with a page starts a run
- **WHEN** a gate declares `"gate_kind": "review"`, `"shows": ["plan.md"]` and a `page` with a module, the results `approve` and `feedback` mapped to declared answers, and no function
- **THEN** `loom start` creates the run, and the page uses the function `annotate`

#### Scenario: A choice that shows an artifact is refused
- **WHEN** a gate with no `gate_kind` declares `"shows": ["plan.md"]`
- **THEN** `loom start` fails, names the gate, says that only a review shows artifacts, and creates no run

#### Scenario: A review with nothing to show is refused
- **WHEN** a gate declares `"gate_kind": "review"` and no `shows`
- **THEN** `loom start` fails, names the gate, and creates no run

#### Scenario: A page with two artifacts to show is refused
- **WHEN** a review with a page declares `"shows": ["plan.md", "notes.md"]`
- **THEN** `loom start` fails, says that a page shows one artifact, and creates no run

#### Scenario: A page with no module is refused
- **WHEN** a review declares a `page` with a function and no module
- **THEN** `loom start` fails, says that the module is missing, and creates no run

#### Scenario: A page result mapped to an undeclared answer is refused
- **WHEN** a review declares the answers `approve` and `revise`, and its page maps the result `feedback` to `reject`
- **THEN** `loom start` fails, names the answer, and creates no run

#### Scenario: A page result with an unknown key is refused
- **WHEN** a page of a review maps the results `approve`, `feedback` and `later`
- **THEN** `loom start` fails, names the result `later`, and creates no run

### Requirement: A gate may say what it asks

A gate of any kind MAY declare a `title` and a `text`, both not empty, which say in the words of the workflow what the gate asks. A list of the gates that wait SHALL show them. A gate with neither SHALL work as before.

#### Scenario: A gate speaks for itself
- **WHEN** a gate declares `"title": "Is this score right?"`, and a run waits at it
- **THEN** `GET /api/gates` gives that title

### Requirement: A gate may ask with the words of a step

A gate of any kind MAY declare `asks`, which names a step and a thing that the step gives: a JSON object with a `title` and a `text`. They SHALL come before the words of the workflow, each for itself, from the last visit of that step, whatever its outcome was. A thing that is missing, or that is no such object, SHALL leave the words of the workflow. `loom check` SHALL refuse `asks` that names a thing that no step gives before the gate, and `asks` on a step that is no gate.

#### Scenario: The question names what the run found
- **WHEN** a gate declares `"asks": {"step": "file", "name": "asks"}`, and that step ended as `ask` with the title `openssl: is "critical" right?`
- **THEN** `GET /api/gates` gives that title

#### Scenario: The next visit asks anew
- **WHEN** the run comes to the gate a second time, and the step gave another text in between
- **THEN** the list gives the new text

#### Scenario: A thing that nobody gives is refused
- **WHEN** `asks` names the thing `words`, and the step does not give it
- **THEN** `loom check` fails, and names the gate and the thing

### Requirement: The status of a run says what its gate asks

When a run waits at a gate that declares a `title`, a `text` or `asks`, `loom status <run>` SHALL print the title and the text, as `GET /api/gates` gives them.

#### Scenario: A person at the command line reads the question
- **WHEN** a run waits at a gate that asks with the words of a step
- **THEN** `loom status <run>` prints a line `title` and a line `text` with these words

### Requirement: A form declares its fields

A form SHALL declare `fields`, a map from a field name to a field with a `type` of `text`, `number`, `boolean` or `one_of`, an optional `required`, and for `one_of` a non-empty list of `values`. The kernel MUST refuse `fields` on a gate that is not a form, a form with no field, a field of an unknown type, and a `one_of` with no values, and each refusal SHALL name the gate and the field.

#### Scenario: A form with fields starts a run
- **WHEN** a gate declares `"gate_kind": "form"` and the fields `budget` of the type `number` with `"required": true` and `model` of the type `one_of` with the values `small` and `large`
- **THEN** `loom start` creates the run

#### Scenario: Fields on a choice are refused
- **WHEN** a gate with no `gate_kind` declares `fields`
- **THEN** `loom start` fails, names the gate, says that only a form takes fields, and creates no run

#### Scenario: A form with no field is refused
- **WHEN** a gate declares `"gate_kind": "form"` and no field
- **THEN** `loom start` fails, names the gate, and creates no run

#### Scenario: A field of an unknown type is refused
- **WHEN** a form declares a field `when` of the type `date`
- **THEN** `loom start` fails, names the field and the type, and creates no run

#### Scenario: A pick with no values is refused
- **WHEN** a form declares a field `model` of the type `one_of` with no values
- **THEN** `loom start` fails, names the field, and creates no run

### Requirement: Only a pick declares values

The kernel MUST refuse a form field that declares `values` and is not of the type `one_of`, and the refusal SHALL name the gate and the field and say that only a `one_of` has values.

#### Scenario: Values on a number field are refused
- **WHEN** a form declares the field `budget` of the type `number` with the values `1` and `2`
- **THEN** `loom start` fails, names the gate and the field `budget`, says that only a `one_of` has values, and creates no run

### Requirement: A name in a gate made only of blanks is refused

The kernel MUST refuse an artifact that a review shows, a page function and a form field whose name is made only of blanks, as it refuses an empty name, and the refusal SHALL name the gate.

#### Scenario: An artifact name made only of blanks is refused
- **WHEN** a review declares `"shows": ["  "]`
- **THEN** `loom start` fails, names the gate, and creates no run

#### Scenario: A page function made only of blanks is refused
- **WHEN** a review declares a page whose function is `"  "`
- **THEN** `loom start` fails, names the gate, and creates no run

#### Scenario: A field name made only of blanks is refused
- **WHEN** a form declares a field whose name is `"  "`
- **THEN** `loom start` fails, names the gate, and creates no run

### Requirement: Each method serves the gate kinds it can

The command line and the viewer SHALL answer a gate of every kind. The page of a module SHALL answer a review only. The kernel MUST check every answer against the gate's kind and answers in the same way, whatever the method, and MUST refuse an answer through a method that does not serve the kind, naming the methods that do.

#### Scenario: The command line answers a review
- **WHEN** a run waits at a review gate, and a person runs `loom answer <run> approve`
- **THEN** the run moves on, and the journal record of the answer names the method `command`

#### Scenario: The viewer answers a choice
- **WHEN** a run waits at a choice gate, and the viewer sends the answer `go`
- **THEN** the run moves on, and the journal record of the answer names the method `viewer`

#### Scenario: A page does not answer a choice
- **WHEN** a run waits at a choice gate, and an answer comes through the method `annotate`
- **THEN** the kernel refuses it, names the methods `command` and `viewer`, and the run still waits

### Requirement: The answer of a form carries its fields

An answer at a form SHALL carry a value for each required field, and MAY carry one for each other field: a string for `text`, a number for `number`, true or false for `boolean`, and one of the declared values for `one_of`. The kernel MUST refuse, saving nothing, an answer that misses a required field, gives a value that does not fit its field, or names a field that the form does not declare, and fields at a gate that is not a form. The step after the gate SHALL read the fields with the answer.

#### Scenario: A form answer with its fields moves the run on
- **WHEN** a run waits at a form with a required `budget` of the type `number`, and an answer `go` carries `budget` 5
- **THEN** the run moves on, and the bundle of the next step, which takes the answer of the gate, holds the answer `go` with the field `budget` and the value 5

#### Scenario: A missing required field is refused
- **WHEN** a run waits at a form with a required `budget`, and an answer carries no `budget`
- **THEN** the kernel refuses it, names the field `budget`, and the run still waits with the same journal

#### Scenario: A value of the wrong type is refused
- **WHEN** an answer at a form gives the `number` field `budget` the value `"five"`
- **THEN** the kernel refuses it, names the field and its type, and the run still waits

#### Scenario: A value that the pick does not declare is refused
- **WHEN** an answer at a form gives the `one_of` field `model` the value `huge`, and the field declares `small` and `large`
- **THEN** the kernel refuses it, names the declared values, and the run still waits

#### Scenario: A field that the form does not declare is refused
- **WHEN** an answer at a form carries a field `colour` that the form does not declare
- **THEN** the kernel refuses it, names the field, and the run still waits

#### Scenario: Fields at a choice are refused
- **WHEN** an answer at a choice gate carries a field
- **THEN** the kernel refuses it, says that only a form takes fields, and the run still waits

### Requirement: A run from before gate kinds still answers

A run whose stored topology holds a gate with a list of `methods` and no `gate_kind` SHALL still answer. The kernel SHALL read a list that holds a method `annotate` as a review that shows that method's input, with a page of that method's module, function and results, and any other list as a choice.

#### Scenario: An old gate with a page is a review
- **WHEN** a run stored before this change waits at a gate that lists `command` and an `annotate` method with the input `plan.md`
- **THEN** `loom status <run>` names the gate kind `review`, `loom open <run>` starts that page on `plan.md`, and `loom answer <run> approve` moves the run on

#### Scenario: An old gate with the command line only is a choice
- **WHEN** a run stored before this change waits at a gate that lists only `command`
- **THEN** `loom status <run>` names the gate kind `choice`, and the viewer can answer it

### Requirement: A person can switch an optional gate off

A gate of every kind MAY declare `"optional": true` with `when_off`, one of its answers. `loom start --without <gate>` SHALL switch such a gate off for that run, and MAY repeat. A gate of an inner run SHALL be named `<step>/<gate>`. When the run comes to a gate that is off, the kernel SHALL write the answer `when_off` itself, with the method `off`, and go on. That answer SHALL be no feedback of a person. The start entry of the run SHALL name the gates that are off.

#### Scenario: A gate is switched off for one run
- **WHEN** the gate `check` is optional with `"when_off": "approve"`, and a person runs `loom start stub-item "CVE 5" --without check`
- **THEN** the run does not wait, its journal holds the answer `approve` with the method `off`, and the next run without the flag waits at the gate

#### Scenario: A gate inside a list is switched off
- **WHEN** a person runs `loom start stub-list "<three items>" --without score/check`
- **THEN** no inner run waits at its gate `check`

### Requirement: Only an optional gate can be switched off

The kernel MUST refuse an optional gate with no `when_off`, a `when_off` that the gate does not declare or that stands on a gate that is not optional, and an optional form with a required field. `loom start` MUST refuse `--without` for a name that is no optional gate, and SHALL list the optional gates.

#### Scenario: An optional gate with no answer is refused
- **WHEN** a gate declares `"optional": true` and no `when_off`
- **THEN** `loom check` fails and names the gate

#### Scenario: A gate that is not optional stays on
- **WHEN** a person runs `loom start` with `--without` and the name of a gate that is not optional
- **THEN** the command fails, lists the optional gates of the workflow, and creates no run
