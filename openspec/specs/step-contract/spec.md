# step-contract Specification

## Purpose

How a step of a workflow says what it takes in and what it gives out, and how the kernel holds it to that: `loom check` finds a name that nothing gives, the bundle holds only what is taken, and an envelope hands over only what is declared.

## Requirements

### Requirement: A step declares what it takes in

An agent or process step SHALL name what it gets in the list `takes`, which is empty for a step that needs nothing. Each entry SHALL name exactly one source: an `input` of the run, a `memory`, the `answer` of a gate, or a `step` with the `name` of a thing that it gives. The kernel SHALL refuse an entry whose source does not exist or can never run before the step, and the error SHALL name the step and the wrong name. A gate SHALL have no `takes`.

#### Scenario: A workflow that takes what is given passes
- **WHEN** the step `write` takes the answer of the gate `plan` and the `findings` of the step `research`, and `research` gives `findings`
- **THEN** `loom check` exits with 0

#### Scenario: A step that says nothing is refused
- **WHEN** an agent step of a `workflow.json` has no `takes`, or no `gives`
- **THEN** `loom check` and `loom start` exit non-zero, and the error names the step and the missing list

#### Scenario: A misspelled name is refused
- **WHEN** the step `write` takes `findngs` of the step `research`, which gives `findings`
- **THEN** `loom check` exits non-zero, and the error names the step `write`, the name `findngs` and what `research` gives

#### Scenario: A source that does not exist is refused
- **WHEN** a step takes an input other than `question`, `prompt` and `today`, a memory that is not declared, the answer of a step that is no gate, or a thing of an unknown step
- **THEN** `loom check` exits non-zero, and the error names the step and the source

#### Scenario: A step that never runs before is refused
- **WHEN** the step `research` takes `report.md` of the step `write`, and no path leads from `write` to `research`
- **THEN** `loom check` exits non-zero and names both steps

#### Scenario: A step takes from its own earlier visit
- **WHEN** the step `scope` takes its own `angles`, and the gate `plan` can send the run back to `scope`
- **THEN** `loom check` exits with 0

### Requirement: The day is an input of the run

Each run SHALL have the input `today`, the day on which it was started, such as `2027-01-31`, by the clock and the time zone of the computer. A step SHALL get it when it takes it. An inner run SHALL have the day of its outer run, also when only a step inside takes it, and a workflow step SHALL NOT bind it. No step of a workflow of the repo SHALL tell a model another day than this one. A step of a run from before this input SHALL use the day of its launch.

#### Scenario: Every step names one day
- **WHEN** a run of deep research starts on 31 January, and a person approves its plan on 2 February
- **THEN** each of its steps tells its model that the day is 31 January

#### Scenario: A workflow step that binds the day is refused
- **WHEN** a workflow step has `today` under `inputs`
- **THEN** `loom check` exits non-zero and says that an inner run gets the day of its outer run

### Requirement: A step declares what it gives out

An agent, process or workflow step SHALL name what it hands over in the list `gives`, which is empty for a step that hands over nothing. Each entry SHALL have a `name` and a `media_type`, and MAY have a `kind`. A name MAY end in `/*` for every name below that folder, and a media type MAY be `<type>/*` or `*/*`. The kernel SHALL refuse an entry that breaks a rule and a name that stands twice, and name the step and the entry. A gate SHALL have no `gives`.

#### Scenario: An entry with no media type is refused
- **WHEN** an entry of `gives` has a name and no `media_type`
- **THEN** `loom check` exits non-zero and names the step and the entry

#### Scenario: A name that belongs to Loom is refused
- **WHEN** a step gives `question`, `prompt` or `snapshot`, and the workflow has no memory with `write`
- **THEN** `loom check` exits non-zero and names the step and the name

#### Scenario: A folder of names is taken
- **WHEN** the step `research` gives `sources/*` with the media type `*/*`
- **THEN** `loom check` exits with 0

### Requirement: The bundle holds only what the step takes

The bundle of a step that declares `takes` SHALL hold what the entries name, and nothing else of the run. A taken input SHALL stand under `input`, a memory under `memory`, a member of the output of a step under `outputs.<step>.<name>`, and a file of a step under `files.<step>.<name>` with its media type and its text, or for a thing that is no text with its place (spec `step-files`). The answer of each taken gate SHALL stand under `answers.<gate>`, and the newest of them also under `answer`.

#### Scenario: A thing that the step does not name is not in its bundle
- **WHEN** the step `write` takes the answer of `plan` and the `findings` of `research`, and the step `scope` gave `angles`
- **THEN** the bundle of `write` holds the answer and the findings, and neither the angles nor the question

#### Scenario: A step takes a file of an earlier step
- **WHEN** a step takes `plan.md` of the step `scope`
- **THEN** its bundle holds the media type and the text of the file under `files.scope` and `plan.md`

#### Scenario: A step takes the answers of two gates
- **WHEN** a step takes the answers of the gates `a` and `b`, and `b` was answered last
- **THEN** `answers` holds both, and `answer` holds the one of `b`

### Requirement: A take reads the last visit that ended as done

A thing of a step SHALL come from the last visit of that step that ended as `done`. A thing that is not there when the step starts SHALL be left out of the bundle, and the launch SHALL go on.

#### Scenario: Nothing is there yet
- **WHEN** the step `scope` takes the answer of `plan` and its own `angles`, and it runs for the first time
- **THEN** its bundle holds no answer and no angles, and the step is launched

#### Scenario: A later visit left a thing out
- **WHEN** a step gave `note` in its first visit and not in its second one
- **THEN** a step that takes `note` gets none

### Requirement: A run from before the declarations goes on

A stored run whose steps have no `takes` SHALL be answered, launched and ended as before. Its steps SHALL get the whole input, the last output of each step that ended as `done`, the last answer at a gate and each bound memory, and MAY hand over anything.

#### Scenario: A run that waited at a gate is answered
- **WHEN** a store holds a run that waits at a gate and that was started before steps declared anything, and a person answers it
- **THEN** the next steps get the bundle of before, and the run is delivered

### Requirement: A step hands over only what it gives

The kernel SHALL check each thing that a step hands over against the `gives` of the step, whatever its outcome: each member of the `output`, which is data with the media type `application/json`, and each entry of `artifacts`, which is a file. A thing that `gives` does not declare, or with another media type, SHALL end the launch as invalid, with a reason that names the thing. Nothing of that launch SHALL be stored as an artifact. A thing that is declared and not handed over is no error.

#### Scenario: A step hands over data that it did not declare
- **WHEN** the step `research` gives `findings`, and its output has the members `findings` and `secret_note`
- **THEN** the launch fails, `loom.retry` names `research` and `secret_note`, and the run gets no artifact `secret_note`

#### Scenario: A step hands over a file that it did not declare
- **WHEN** the step `write` gives `report.md`, and its envelope holds an artifact `draft.md`
- **THEN** the launch fails, and the reason names `write` and `draft.md`

#### Scenario: Another media type is refused
- **WHEN** the step `scope` gives `plan.md` as `text/markdown` and hands it over as `text/html`
- **THEN** the launch fails, and the reason names `plan.md` and both media types

#### Scenario: An output that is no object is refused
- **WHEN** a step ends as `done` with a list or a text as its `output`
- **THEN** the launch fails, and the reason says that the output is no JSON object

#### Scenario: One name for data and a file is refused
- **WHEN** an envelope has a member of the output and an artifact with the same name
- **THEN** the launch fails, and the reason names it

### Requirement: loom status says why the last launch failed

When the last step of a run ended because no launch returned a valid envelope, `loom status <run>` SHALL print the reason of the last launch below the end of the step, on one line that starts with `last launch failed:`. The line SHALL leave out the trace ids that Dagger adds. Of a reason with more than 280 characters it SHALL hold the first 80 and the last 200, and SHALL say so.

#### Scenario: Both launches of a step fail
- **WHEN** both launches of the step `scope` hand over `plan.md` with no why, and a person runs `loom status <run>`
- **THEN** it prints that 2 launches returned no valid envelope, and on the next line the reason of the second one, which names `plan.md`

#### Scenario: The reason is a page of output
- **WHEN** the last launch failed with the whole output of a program as its reason, and the error stands at the end of it
- **THEN** `loom status <run>` prints one line with the start of it and that error, and says that the viewer has it whole

### Requirement: The data of a step is an artifact of the run

Each member of the output of a step that declares `gives` SHALL add a revision of the artifact `<run>/<name>`, made by the step, with the media type `application/json`, the JSON of the member as its content, and a why that names the step. `loom status` SHALL show it on a line that starts with `data`. The three names of what a run took in stay refused.

#### Scenario: The data that a step hands to a later step is listed
- **WHEN** the step `research` gives `findings`, the step `write` takes them, and a person runs `loom artifact list --run <run>`
- **THEN** the list holds `loom:<run>/findings` with the way `out`, the step `research` and the media type `application/json`

#### Scenario: The content is what the later step got
- **WHEN** a person runs `loom artifact show <run>/findings`
- **THEN** it prints the JSON that stood under `outputs.research.findings` in the bundle of `write`

### Requirement: A revision keeps the kind that its step declares

A revision that a step wrote SHALL have the fact `loom.kind` with the `kind` of the entry in `gives` that stands for it. A revision whose entry has no kind SHALL have no such fact. A kind SHALL keep to the name rule of a memory.

#### Scenario: The kind is a fact of the revision
- **WHEN** the step `write` gives `report.md` with the kind `report`, and a person runs `loom artifact facts <run>/report.md`
- **THEN** the facts hold `loom.kind` with the value `report`

### Requirement: A workflow declares the fields of a kind

A manifest MAY declare `kinds`, and for each kind its `fields`. A field SHALL have a `type`, which is `text`, `number`, `time` or `one_of`, and a place `at`, a JSON Pointer. Only a `one_of` SHALL have `values`. The kernel SHALL refuse a field that breaks a rule, a kind in `kinds` that no step gives, and a kind with fields on a thing whose media type is no JSON. The error SHALL name the kind or the step.

#### Scenario: A kind that no step gives is refused
- **WHEN** `kinds` declares `advisory-score`, and the only step gives a thing of the kind `advisory-scoer`
- **THEN** `loom check` exits non-zero and names `advisory-score`

#### Scenario: Fields on a thing that is no JSON are refused
- **WHEN** a step gives `score.md` as `text/markdown` with a kind that has fields
- **THEN** `loom check` exits non-zero and names the step and the thing

### Requirement: The values of the fields are kept beside the revision

When the kernel stores a revision of a kind with fields, it SHALL keep the value of each field beside the facts of the revision, with what it sorts by: a number by its size, a time by its moment, and a `one_of` by the place among its `values`. A place that is not in the JSON, or that holds null, SHALL give no value. A value that does not fit its type SHALL end the launch as invalid, with a reason that names the thing and the field.

#### Scenario: The values are read from the store
- **WHEN** a step gives a score with `severity` at `/ratings/0/severity`, and hands over `{"ratings": [{"severity": "important"}]}`
- **THEN** the store gives `important` for the field `severity` of that revision, and `loom artifact facts` prints `field severity` with it

#### Scenario: A one_of sorts in its declared order
- **WHEN** the values of `severity` are declared as `low`, `moderate`, `important` and `critical`
- **THEN** a revision with `critical` sorts after one with `important`, and that one after one with `low`

#### Scenario: A value that is not declared fails the launch
- **WHEN** the step hands over the severity `urgent`
- **THEN** the launch fails, and the reason names the thing, the field `severity` and the declared values

### Requirement: Every workflow of the repo declares its steps

Each step of `stub`, `stub-files`, `stub-item`, `stub-list`, `cve`, `tender`, `recall`, `fix-bug` and `deep-research` SHALL declare what it takes in and what it gives out. What a module reads of the run SHALL stand in the `takes` of its step, and what it hands over in its `gives`.

#### Scenario: A workflow of the repo runs to its end
- **WHEN** a person runs `cve` on one advisory to its end
- **THEN** no launch fails for a thing that is not declared, and `rating.json` has the kind `severity-rating` and the field `severity`
