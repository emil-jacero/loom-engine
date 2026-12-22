# run-viewer Specification

## Purpose

The viewer: the command `loom view` and the local page it serves, which lists runs and workflows, replays a run from its journal, follows a live run, draws a workflow, queues a new run, and abandons a run and starts it again.

## Requirements

### Requirement: loom view serves the viewer

`loom view` SHALL serve the viewer from the store of `LOOM_HOME` and the workflow folders of `LOOM_WORKFLOWS`, until it is stopped. It SHALL listen on `127.0.0.1:7420` unless `--addr` names another address, and SHALL print the URL of the page when it listens. It SHALL exit with 0 when it is stopped by an interrupt, and with 1 when it cannot listen or the store cannot be opened, with an error that says why. The page and its files SHALL be part of the `loom` binary.

#### Scenario: The viewer starts on the loopback address
- **WHEN** a person runs `loom view` with no flag
- **THEN** it listens on `127.0.0.1:7420` and prints `http://127.0.0.1:7420/`

#### Scenario: A port in use is an error
- **WHEN** another program listens on the address
- **THEN** `loom view` exits with 1 and an error that names the address

#### Scenario: An interrupt ends the viewer cleanly
- **WHEN** a person stops `loom view` with an interrupt
- **THEN** it exits with 0

### Requirement: Only the person who started the viewer can reach it

On a loopback address, the viewer SHALL refuse a request whose Host is not the address it listens on, and a request that names an Origin other than its own, with the HTTP status 403. On an address that is not a loopback address, `loom view` SHALL make a random token, print the URL with it, and refuse every request that carries neither the token nor the cookie that the first request with the token set, with the HTTP status 401. The cookie SHALL be HttpOnly and SameSite=Strict.

#### Scenario: A request from another site is refused
- **WHEN** a request to the viewer names the Origin `http://evil.example`
- **THEN** the viewer answers 403 and changes nothing

#### Scenario: A request for another host name is refused
- **WHEN** a request to the viewer on the loopback address carries the Host `evil.example:7420`
- **THEN** the viewer answers 403

#### Scenario: Another address needs the token
- **WHEN** a person runs `loom view --addr 100.64.0.1:7420`
- **THEN** it prints a URL that holds a token, a request without the token or its cookie gets 401, and a request with the token gets the page and a cookie that later requests may use instead

### Requirement: The viewer lists the runs of the store

The viewer SHALL list every run of the store, the newest first, with its id, its workflow, its status, its current step and the time it started and last changed. The list SHALL show a run that is running and a run that has ended alike, and SHALL show a run that a person started after the page was opened within a few seconds.

#### Scenario: Running and ended runs are listed
- **WHEN** the store holds one delivered run, one run that waits at a gate and one running run
- **THEN** the list shows all three, the newest first, each with its status

#### Scenario: A new run appears
- **WHEN** a run is started while the list is open
- **THEN** the list shows it within five seconds, with no reload of the page

### Requirement: The viewer shows a run from its journal

For one run, the viewer SHALL show the run's steps in the order of the journal, each with its launches, and each launch with its model calls. Each call SHALL show its thinking, its text, its tool calls, its usage, its duration and its status. The viewer SHALL show a retry, a launch that failed with no valid envelope, a gate that waits, the answer of a gate with its method, and the end of the run.

#### Scenario: A delivered run is shown whole
- **WHEN** a person opens a delivered run of three steps, one of them retried
- **THEN** the viewer shows the three steps in order, the retried step with two launches, every model call of each launch, and the end of the run

#### Scenario: A gate that waits is shown as waiting
- **WHEN** a run has started a gate step that has no answer
- **THEN** the viewer shows that gate as waiting, with its answers

### Requirement: The viewer shows the raw calls and changes nothing

The viewer SHALL show a model call whose end entry is missing as open while the run runs and the launch that made the call has not ended, and as cut off when that launch has ended or the run no longer runs. It SHALL load the raw request or reply of a call only when a person asks for it. Showing a run SHALL change nothing in the store.

#### Scenario: A call with no end is shown as cut off
- **WHEN** a run that is no longer running holds a call start entry with no end entry
- **THEN** the viewer shows that call as cut off

#### Scenario: A call of an ended launch is cut off while the run runs again
- **WHEN** a running run holds a call start entry with no end entry in a launch that has ended, and a later launch of the run is at work
- **THEN** the viewer shows that call as cut off, and a call of the launch at work that has no end entry yet as open

#### Scenario: The raw request is shown on demand
- **WHEN** a person asks for the raw request of a call
- **THEN** the viewer shows the stored request body of that call, byte for byte

#### Scenario: Opening a run changes nothing
- **WHEN** a person opens a run and every one of its calls
- **THEN** the run's row and its journal are the same as before

#### Scenario: An unknown run or body is not found
- **WHEN** a person asks the viewer for a run id or a body digest that the store does not hold
- **THEN** the viewer answers that it is not found, and changes nothing

### Requirement: The viewer follows a live run

While a run is running or waiting, the viewer SHALL show each new journal entry of that run within one second, with no reload of the page, and SHALL stop following when the run is delivered or abandoned.

#### Scenario: A new call appears while the run runs
- **WHEN** a person has a running run open and the kernel records a new model call
- **THEN** the viewer shows the call as open within one second, and shows its reply within one second of the end entry

#### Scenario: The stream ends with the run
- **WHEN** an open run is delivered
- **THEN** the viewer shows the run as delivered and stops following it

### Requirement: The viewer replays a run

The viewer SHALL replay a recorded run: a play button steps through the journal entries in their order and shows the run as it stood after each one. A person SHALL be able to pause the replay and step back or forward one entry. A replay SHALL run nothing again and SHALL write nothing.

#### Scenario: Play steps through the run
- **WHEN** a person presses play on a delivered run
- **THEN** the viewer shows the run after the first entry, then after each later entry in journal order, until the end of the run

#### Scenario: A replay writes nothing
- **WHEN** a replay runs to its end
- **THEN** the store is the same as before

### Requirement: The viewer lets a person arrange its panels

The run screen SHALL have a steps tree, the lanes of the run and a detail panel. A person SHALL be able to resize each of the three, to hide and show the steps tree and the detail panel with an icon, and to switch the view of the lanes from a dropdown in the header of the lanes.

#### Scenario: A panel is hidden and shown again
- **WHEN** a person hides the detail panel with its icon and then shows it again
- **THEN** the lanes take its room while it is hidden, and it comes back at the width it had

#### Scenario: A panel is resized
- **WHEN** a person drags the edge between the steps tree and the lanes
- **THEN** the steps tree takes the new width

### Requirement: The viewer lists the workflows

The viewer SHALL list each workflow folder under `LOOM_WORKFLOWS` with its name. A folder whose `workflow.json` does not load SHALL be listed with its error, and SHALL offer no drawing.

#### Scenario: Every workflow of the repo is listed
- **WHEN** the viewer runs with `LOOM_WORKFLOWS` set to the repo's `workflows` folder
- **THEN** it lists every workflow there

#### Scenario: A broken workflow is listed with its error
- **WHEN** a folder under `LOOM_WORKFLOWS` holds a `workflow.json` that does not load
- **THEN** the list shows that folder with the error, and offers no drawing for it

### Requirement: The viewer draws a workflow

The viewer SHALL draw each kind of element of a workflow with its own shape: an agent step, a gate with one exit for each answer, a deliver end and an abandon end. It SHALL draw each loop as a line back to its target, marked with the step's limit of visits. It SHALL show on each step the memory it reads or writes, its secrets and its tools.

#### Scenario: Every workflow of the repo is drawn
- **WHEN** the viewer runs with `LOOM_WORKFLOWS` set to the repo's `workflows` folder
- **THEN** it draws each workflow there with no error

#### Scenario: A gate and a loop are drawn
- **WHEN** a person opens a workflow whose gate answer `revise` leads back to an earlier step with a limit of three visits
- **THEN** the drawing shows the gate with one exit for each answer, and a line from `revise` back to that step marked with the limit 3

### Requirement: The viewer queues a new run

A person SHALL be able to start a run of a workflow from the viewer, with its question, its prompt and the memory it binds. The viewer SHALL check and create the run as `loom start` does with the same arguments, and SHALL only queue it: `loom serve` runs it. A start that `loom start` would refuse SHALL be refused with the same message, and SHALL create no run. The viewer SHALL take a workflow only by a name of its workflow list.

#### Scenario: A run is queued
- **WHEN** a person starts the workflow `stub` from the viewer with a question
- **THEN** the store holds a new ready run of `stub` with that question, and the viewer opens it

#### Scenario: A refused start creates no run
- **WHEN** a person starts a workflow that reads a snapshot with a question that names no workflow with a run
- **THEN** the viewer shows the message that `loom start` gives for it, and the store holds no new run

#### Scenario: The viewer runs nothing
- **WHEN** a run is queued from the viewer, and no `loom serve` runs
- **THEN** the run stays ready, and the viewer shows it as waiting for `loom serve`

#### Scenario: A workflow path is refused
- **WHEN** a person starts a workflow from the viewer by a folder path, such as `../other` or an absolute path, even one that holds a `workflow.json`
- **THEN** the viewer refuses the start, and the store holds no new run

#### Scenario: A start that is no single JSON object is refused
- **WHEN** a person's page sends a start whose body is not of the type `application/json`, is larger than 1 MiB, or holds more than one JSON value
- **THEN** the viewer refuses it, and the store holds no new run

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
