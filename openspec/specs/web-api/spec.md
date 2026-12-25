# web-api Specification

## Purpose

The way in for programs: the calls of the web API that `loom view` and `loom up` serve, with which a program outside the `loom` command starts a run, hears what happens, answers a gate, and reads and writes artifacts and feedback. The API is that of the viewer, whose spec `run-viewer` holds the calls that the page made first.

## Requirements

### Requirement: loom up runs the engine and its web API

`loom up` SHALL run the kernel loop as `loom serve` does, and serve the viewer with its web API as `loom view` does, in one process on the store of `LOOM_HOME`, until it is stopped. It SHALL take `--addr`, `--poll` and `--timeout` as those two do, and print the URL of the viewer once both are ready.

#### Scenario: A program drives a run from start to end
- **WHEN** `loom up` runs and a program starts a run over the web API, answers its gate and sends the same start again
- **THEN** the run is delivered, the program reads the artifact that the run wrote, and the second start gives the same run

### Requirement: loom up fails as a whole

When the loop or the viewer of `loom up` ends with an error, the other SHALL stop, and `loom up` SHALL exit with 1 and the error. When it cannot listen on its address, it SHALL change no run.

#### Scenario: An address in use changes no run
- **WHEN** another program listens on the address, and the store holds a ready run
- **THEN** `loom up` exits with 1 and an error that names the address, and the run is still ready

### Requirement: One store has one loop

`loom serve` and `loom up` SHALL refuse to start while another process runs the loop of the same `LOOM_HOME`, with an error that names the folder and the process. The refused command SHALL change no run. The place SHALL be free again when that process ends in any way.

#### Scenario: A second loop is refused
- **WHEN** `loom serve` runs a step, and a person runs `loom up` on the same store
- **THEN** `loom up` exits with 1, the step runs on, and it is launched once

### Requirement: Every call of the web API is guarded and speaks JSON

Each request to a route under `/api/` SHALL pass the checks of the viewer for the Host, the Origin and the token before anything is read or written. Each error SHALL be answered with a fitting HTTP status and the JSON object `{"error": "<sentence>"}`. A route that does not exist SHALL answer 404 in the same form.

#### Scenario: A write from another site is refused
- **WHEN** a request that starts a run, writes a revision or gives feedback names another Host or another Origin than that of the viewer
- **THEN** it is answered with 403 and an error in JSON, and the store is the same as before

#### Scenario: A write without the token is refused
- **WHEN** the viewer listens on an address that is not loopback, and such a request carries no token
- **THEN** it is answered with 401 and an error in JSON, and the store is the same as before

### Requirement: A start with a key can be sent again

`POST /api/runs` SHALL take a `key` of at most 200 characters. A start with a key that no run has, or with none, SHALL create a run and answer 201 with that run. A later start with the same key SHALL create nothing and answer 200 with the first run, also when it asks for something else. The question and the prompt MAY stand in `inputs`, by these names.

#### Scenario: A start is sent twice
- **WHEN** a program sends two starts with one key, also at the same moment
- **THEN** the store holds one run, one answer has the status 201 and the other 200, and both name that run

### Requirement: The key is looked at first

A later start with a known key SHALL get its run before the rest of that start is checked. A start with a field that Loom does not know SHALL be answered with 400, so that a misspelled `key` starts no second run.

#### Scenario: A misspelled key starts nothing
- **WHEN** a start holds `keys` in place of `key`
- **THEN** it is answered with 400, and the store holds no new run

### Requirement: A run says who started it

A start SHALL take `started_by`, an actor of the kind `person`, `automation`, `live-data` or `program` with a name and an optional `for`, and record it with the run. Without it the person of the computer starts the run. The run list and the document of a run SHALL say who started it.

#### Scenario: An automation starts a run
- **WHEN** a start names the automation `nightly`
- **THEN** the run list shows the run as started by the automation `nightly`

#### Scenario: An actor that may not start is refused
- **WHEN** a start names an actor of the kind `launch`, or one with no name
- **THEN** it is answered with 400, and the store holds no new run

### Requirement: The gates that wait are listed over all runs

`GET /api/gates` SHALL answer the gates at which a run waits, the one that has waited longest first. Each SHALL have its run, its workflow, its step, its gate kind, its title, its text, its answers, the fields of a form, the address and the revision of each artifact that it shows, and the time at which it opened. Without a title or a text from a step or in the manifest, the title SHALL be `<workflow> waits at <step>`, and the text the question of the run.

#### Scenario: An answered gate leaves the list
- **WHEN** two runs wait at a gate, and a person answers one
- **THEN** the list held both, and now holds the other

### Requirement: An answer can name the gate that it is for

`POST /api/runs/{id}/answer` SHALL take an optional `opened`, the time at which the gate opened, as `GET /api/gates` gives it. When the run waits at no gate that opened at that time, the answer SHALL be refused with 409 and change nothing.

#### Scenario: A late answer lands on no later gate
- **WHEN** a person has answered a gate, the run waits at its next gate, and a program answers with the `opened` of the first
- **THEN** it is answered with 409, and the run still waits at the next gate

### Requirement: A program reads artifacts and their content

`GET /api/artifacts/{address}` SHALL answer the address, the name and the kind of an artifact, and its revisions, the oldest first, each with its number, its digest, its media type, its size, its time, its author and its facts. For a project artifact it SHALL answer in `counts` the number of the revision that a later run reads when it names none (spec `workflow-memory`), or `null` when none counts yet. It SHALL leave `counts` out for an artifact of a run, and when the journal of a run that decides it cannot be read, and still answer the rest. `GET /api/artifacts/{address}/content` SHALL answer the bytes of the newest revision, or of the one that `revision` names, with its media type. An unknown artifact or revision SHALL be answered with 404.

#### Scenario: The author of a revision is known
- **WHEN** a step of a run wrote revision 1 of an artifact
- **THEN** the revision has an author of the kind `launch`, whose name holds the run, the step, the visit and the launch, and whose `for` is who started the run

#### Scenario: Which revision counts
- **WHEN** a person approved revision 1 of a project artifact, and revision 2 is a draft in a run that waits
- **THEN** `counts` is 1

#### Scenario: Nothing counts yet
- **WHEN** the only revision of a project artifact is a draft in a run that waits
- **THEN** `counts` is `null`

#### Scenario: The journal of a run cannot be read
- **WHEN** the journal of a run that wrote a revision is damaged
- **THEN** the answer holds the revisions, and no `counts`

### Requirement: The content of a revision is safe to open

The content of a revision SHALL be answered so that a browser that opens its address runs nothing of it and does not guess its media type. A request with `Range` SHALL get that part of the bytes. An address SHALL be one part of the path, with each slash in it written `%2F`.

#### Scenario: A page that a model wrote runs nothing
- **WHEN** a browser opens the content of a revision of the media type `text/html` that holds a script
- **THEN** the script does not run

### Requirement: Artifacts are listed by rule

`GET /api/artifacts` SHALL answer the newest revision of each artifact whose newest revision is of the kind that `kind` names, and of every artifact without `kind`. Each row SHALL hold the revision, the values that the artifact holds for the declared fields, and the corrections of that content, the oldest first: those of the revision, and those of the revisions right before it with the same digest. `target` of each names the revision that it was given on. The answer SHALL hold the declaration of the fields.

#### Scenario: Only the newest revision counts
- **WHEN** revision 1 of an artifact is `critical` and revision 2 is `moderate`
- **THEN** `where=severity:critical` does not list the artifact

#### Scenario: The same content again
- **WHEN** a person corrected revision 1, and a run that goes on wrote the same content again as revision 2
- **THEN** the row holds revision 2 and the correction, whose `target` names revision 1

### Requirement: A rule filters and sorts by declared fields

Each `where=<field>:<value>` SHALL keep the rows with that value. `sort` SHALL order the rows by a list of fields, each from low to high, or from high to low with a `-` before it. A `one_of` SHALL sort in the order in which its values are declared. `time` SHALL sort by the time of the revision, for a kind that declares no field of that name.

#### Scenario: Ten scores are listed by severity
- **WHEN** ten artifacts of one kind hold a severity, and a program asks with `sort=-severity,-time`
- **THEN** the rows go from the highest declared severity to the lowest, and those of one severity from the newest to the oldest

### Requirement: A rule asks only for what the kind declares

A field that the kind does not declare, and a value that does not fit its field, SHALL be answered with 400. A kind that no run has declared and no artifact has SHALL give an empty list. A row with no value for a declared field SHALL match no `where` on that field, and stand last in either direction.

#### Scenario: An unknown field is refused
- **WHEN** a program asks with `sort=color`, and the kind declares no field `color`
- **THEN** it is answered with 400 and an error that names the declared fields

### Requirement: A value counts from the day its field is declared

A revision that was written before any run declared the fields of its kind SHALL be listed with the values that its content holds for them. Content that does not fit the declaration SHALL give no value.

#### Scenario: A score comes before the first run
- **WHEN** a program writes a score of the severity `critical` into a new store, and then a run declares the field `severity` for that kind
- **THEN** `where=severity:critical` lists the score

### Requirement: A rule goes by the value that a person sees

A row SHALL be filtered and sorted by the last correction of the field that the row holds, and by the value in the artifact when there is none. A correction SHALL change no value of the row: both stand beside each other.

#### Scenario: A correction moves a row
- **WHEN** a person corrects the severity of the newest revision of an artifact from `low` to `critical`
- **THEN** `where=severity:critical` lists the artifact, its value for the field is still `low`, and the correction stands beside it

### Requirement: A program writes a revision

`POST /api/artifacts/{address}` SHALL add the next revision of a project artifact. The body SHALL be the content, at most 32 MiB and not empty, `Content-Type` its media type, `kind` its kind and `why` its why. The header `Loom-Author` SHALL name who writes it, as the JSON of an actor of the kinds that may start a run. Without it the person of the computer writes it.

#### Scenario: A program and a person write one artifact
- **WHEN** a program writes `loom:notes`, and then a request with no author writes it
- **THEN** `loom:notes` has two revisions, the first by the program and the second by the person

### Requirement: A written revision fits its artifact

The first revision of an artifact that names a kind SHALL set the kind of the artifact. A write that names another kind, and a write to an artifact of a run, SHALL be answered with 409. The fields of the kind SHALL be read by the declaration of the newest run that declares it, and content that does not fit SHALL be answered with 400. A refused write SHALL add no revision.

#### Scenario: An artifact of a run is refused
- **WHEN** a program writes to `loom:<run>/score.json`
- **THEN** it is answered with 409, and the artifact has the revisions that it had

### Requirement: A person gives feedback over the web API

`POST /api/feedback` SHALL store a comment, or a correction of a declared field or of a quote, on one revision, and answer 201 with the record. A correction SHALL have a reason, and a value that fits its field. The author SHALL be the person of the computer, whatever the request says. An unknown artifact or revision SHALL be answered with 404, and a record that is not well formed with 400.

#### Scenario: A correction changes no artifact
- **WHEN** a person corrects a field of a revision
- **THEN** the artifact has the revisions that it had, and `loom feedback list <run>` shows the correction

### Requirement: Feedback over the web API is a method that a workflow allows

Feedback over the web API SHALL count as the method `viewer`. A record on an artifact of a run SHALL be refused with 400 when the workflow does not list `viewer` for that artifact, and the error SHALL name the methods that it allows. A project artifact SHALL take feedback over the web API.

#### Scenario: A workflow asks for the command line
- **WHEN** a workflow lists only the method `command` for `score.json`, or no method, and a program sends a comment on it
- **THEN** it is answered with 400, and the run has no new record

### Requirement: The feedback on an artifact is read over the web API

`GET /api/feedback?artifact=<address>` SHALL answer the records on every revision of the artifact, the oldest first, those of `loom feedback` included. A record on an artifact of a run SHALL be a record of that run.

#### Scenario: A record of the command line is read
- **WHEN** a person comments on an artifact with `loom feedback comment`
- **THEN** `GET /api/feedback` for that artifact gives the comment with the revision that it is about

### Requirement: The news tells of every change once and in order

`GET /api/news` SHALL be a stream of server-sent events over all runs. The events SHALL be `run`, when a run begins, moves or ends; `gate`, when a gate opens or closes; `revision`, when an artifact gets a revision; and `feedback`, when a record on an artifact is stored. Each event SHALL be an entry of the journal, written in the transaction of the change, and its id the number of that entry. The entry SHALL belong to no run.

#### Scenario: The journal of a run stays as it was
- **WHEN** a run is delivered
- **THEN** its journal holds no entry of the news

### Requirement: The news goes on where a program left it

The stream of the news SHALL begin after the number that the header `Last-Event-ID` or the query `after` gives, and with neither at the newest one. It SHALL first send the number at which it begins, as an id with no event.

#### Scenario: A program that was away misses nothing
- **WHEN** a program is cut off in the middle of a run, and asks again with the last number that it saw
- **THEN** the events before and after the cut are those that a program got that was never cut off, once and in the same order

#### Scenario: A store from before the news
- **WHEN** a program listens to a store that an earlier Loom made
- **THEN** it gets the news of each change from now on, and none of what happened before
