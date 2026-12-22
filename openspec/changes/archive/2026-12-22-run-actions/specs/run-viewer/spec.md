# Spec Delta

## ADDED Requirements

### Requirement: The viewer abandons a run only for the person who started it

The viewer SHALL abandon a run, as `loom abandon` does with who asked `viewer`, only on a request to `POST /api/runs/{id}/abandon` that passes the same Host, Origin and token checks as every other request. A request that fails them SHALL change nothing in the store.

#### Scenario: A request from another site abandons nothing
- **WHEN** a request to abandon a waiting run names the Origin `http://evil.example`
- **THEN** the viewer answers 403, and the run still waits with the same journal

#### Scenario: Another address needs the token to abandon
- **WHEN** `loom view` runs with `--addr 100.64.0.1:7420`, and a request to abandon a waiting run carries neither the token nor its cookie
- **THEN** the viewer answers 401, and the run still waits with the same journal

### Requirement: The abandon route answers with the run's new status

The body of an abandon SHALL be one JSON object of the type `application/json`, at most 1 MiB, with an optional `reason`. The viewer SHALL answer 200 with the run's new status, `abandoned` or `stopping`; 404 for an unknown run; 409 for an ended or a stopping run; 400 for any other body; and 501 when it has no way to abandon a run. A refused abandon SHALL change nothing.

#### Scenario: A waiting run is abandoned from the viewer
- **WHEN** a person's page sends an abandon of a waiting run with the reason `wrong memory`
- **THEN** the viewer answers 200 with the status `abandoned`, and the run's `loom.run.end` entry holds who asked `viewer` and the reason `wrong memory`

#### Scenario: An abandon of an unknown run is not found
- **WHEN** a person's page sends an abandon of a run id that the store does not hold
- **THEN** the viewer answers 404, and the store is the same as before

#### Scenario: An abandon that is no single JSON object is refused
- **WHEN** a person's page sends an abandon whose body is not of the type `application/json`, is larger than 1 MiB, or holds more than one JSON value
- **THEN** the viewer answers 400, and the run's row and journal are the same as before

#### Scenario: A viewer with no way to abandon abandons nothing
- **WHEN** the viewer was set up with no abandon function, and a person's page sends an abandon
- **THEN** the viewer answers 501, and the store is the same as before

#### Scenario: An abandon that fails for another reason is a server error
- **WHEN** a person's page sends an abandon, and the abandon function fails with an error that names no unknown, ended or stopping run
- **THEN** the viewer answers 500 with the error's message

#### Scenario: A running run gets a stop request from the viewer
- **WHEN** a person's page sends an abandon of a running run
- **THEN** the viewer answers 200 with the status `stopping`, and the run's `loom.stop_request.start` entry holds who asked `viewer`

#### Scenario: An ended or stopping run is refused
- **WHEN** a person's page sends an abandon of a delivered run, or of a stopping run
- **THEN** the viewer answers 409 with a message that says why, and the run's row and journal are the same as before

### Requirement: The run page abandons a run after a confirm

The header of the run page SHALL offer an Abandon button for a run that is ready, running or waiting, and none for a stopping or ended run. The button SHALL open a confirm dialog that names the run and takes an optional reason. Only a confirm SHALL send the abandon; a cancel SHALL send nothing.

#### Scenario: A confirmed abandon ends the run
- **WHEN** a person opens a waiting run, presses Abandon, types a reason and confirms
- **THEN** the page shows the run as `abandoned`, and the Abandon button is gone

#### Scenario: A cancelled confirm changes nothing
- **WHEN** a person presses Abandon on a waiting run and cancels the dialog
- **THEN** no abandon is sent, and the run still waits

#### Scenario: Leaving the run closes the dialog
- **WHEN** a person opens the Abandon dialog of a run and then goes to another run before confirming
- **THEN** the dialog closes, and no abandon is sent

#### Scenario: The run document says whether a run can be abandoned
- **WHEN** the viewer gives the run document of a run
- **THEN** it says that the run can be abandoned when the run is ready, running or waiting, and that it cannot when the run is stopping, delivered or abandoned, and the page shows the Abandon button only for a run that can be abandoned

#### Scenario: In a replay the buttons follow the run as it is now
- **WHEN** a person replays a run that waits now, at an entry where its first step was still running
- **THEN** the header shows the Abandon and Start again buttons as the run's document as it is now gives them, not as the replayed entry gives them, so a replay of an ended run never offers Abandon

### Requirement: The viewer shows a stopping run

The viewer SHALL show a stopping run with the status `stopping` in the run list and on the run page, and SHALL say on the run page that `loom serve` ends it. It SHALL go on following a stopping run until the run ends. A model call of a stopping run with no end entry SHALL be shown as open while its launch has not ended.

#### Scenario: A stopping run is shown as stopping
- **WHEN** a run is stopping, and a person opens the run list and the run
- **THEN** the list and the run document give the status `stopping`, and the run page shows it with the note that `loom serve` ends it and no Abandon button

#### Scenario: The stream follows a stopping run
- **WHEN** a person has a running run open, and a stop request is recorded for it
- **THEN** the stream sends the document with the status `stopping` within one second, and does not end

#### Scenario: A call of a stopping run stays open
- **WHEN** a stopping run holds a call start entry with no end entry in a launch that has not ended
- **THEN** the viewer shows that call as open

#### Scenario: The open step of a stopping run is drawn as running
- **WHEN** a run is stopping, and the launch of its step has not ended
- **THEN** the run document gives that step visit as running, and the step graph draws it as running

### Requirement: The viewer shows who ended a run and why

The run document of an ended run SHALL hold who asked for its end and the reason, as its `loom.run.end` entry holds them. The run page SHALL show them in its header. A run that its workflow ended SHALL show no one who asked.

#### Scenario: An abandoned run shows who ended it and why
- **WHEN** a person abandons a waiting run with `loom abandon <run> --reason "no longer needed"`, and opens it in the viewer
- **THEN** the run document holds who asked `cli` and the reason `no longer needed`, and the run page shows both

#### Scenario: A run ended by its workflow shows no one
- **WHEN** a person opens a run that its workflow ended as `abandoned`
- **THEN** the run document holds no one who asked and no reason

### Requirement: The viewer starts a run again from its inputs

The run document SHALL hold the run's question, prompt and memory (each memory's name, artifact and revision), and its workflow name when its folder is a workflow of the list. The run page SHALL offer Start again, which fills the Start screen with those inputs and queues nothing until the person starts the run. A run whose folder is not in the list SHALL show that it cannot be started again from the viewer.

#### Scenario: The run document gives the inputs
- **WHEN** a run of the workflow `stub` was started with a question, a prompt and a memory bound to revision 2 of a project artifact
- **THEN** its run document holds that question, that prompt, the memory's name with the artifact and revision 2, and the workflow name `stub`

#### Scenario: A run of a folder outside the list has no workflow name
- **WHEN** a run was started from a workflow folder that is not right under `LOOM_WORKFLOWS`
- **THEN** its run document holds an empty workflow name, and the run page says that it cannot be started again from the viewer

#### Scenario: Start again fills the Start screen
- **WHEN** a person opens an abandoned run of `stub` and presses Start again
- **THEN** the Start screen shows `stub`, the run's question, its prompt and its memory, and the store holds no new run until the person starts it

#### Scenario: The run document gives each memory as Start again fills it
- **WHEN** a run bound the memory `notes` to revision 2 of `team-notes`, and the memory `refs` to `team-refs` with no revision yet
- **THEN** the run document gives the memory `notes` as `notes=team-notes@2` and the memory `refs` as `refs=team-refs`, the text that Start again puts in the Start screen
