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

On a loopback address, the viewer SHALL refuse a request whose Host is not the address it listens on, and a request that names an Origin other than its own, with the HTTP status 403. On an address that is not a loopback address, `loom view` SHALL make a random token, print the URL with it, and refuse every request to a route under `/api/` that carries the token neither in the header `Authorization: Bearer <token>` nor in the query `?token=`, with the HTTP status 401.

#### Scenario: A request from another site is refused
- **WHEN** a request to the viewer names the Origin `http://evil.example`
- **THEN** the viewer answers 403 and changes nothing

#### Scenario: A request for another host name is refused
- **WHEN** a request to the viewer on the loopback address carries the Host `evil.example:7420`
- **THEN** the viewer answers 403

#### Scenario: Another address needs the token
- **WHEN** a person runs `loom view --addr 100.64.0.1:7420`
- **THEN** it prints a URL that holds a token, a request to `/api/runs` without the token gets 401, a request with the token in the header or in the query gets 200, and no answer sets a cookie

### Requirement: The viewer lists the runs of the store

The viewer SHALL list every run of the store, the newest first, with its id, its workflow, its status, its current step and the time it started and last changed. The list SHALL show a run that is running and a run that has ended alike, and SHALL show a run that a person started after the page was opened within a few seconds. The inner runs of a run SHALL stand right below it, indented, in the order in which they started, each with the start of the text of its item.

#### Scenario: Running and ended runs are listed
- **WHEN** the store holds one delivered run, one run that waits at a gate and one running run
- **THEN** the list shows all three, the newest first, each with its status

#### Scenario: A new run appears
- **WHEN** a run is started while the list is open
- **THEN** the list shows it within five seconds, with no reload of the page

#### Scenario: Inner runs stand below their outer run
- **WHEN** the store holds a run with two inner runs, and a run that is newer than all three
- **THEN** the list shows the newer run, then the outer run, then its two inner runs

### Requirement: The viewer shows a run from its journal

For one run, the viewer SHALL show the run's steps in the order of the journal, each with its launches, and each launch with its model calls. Each call SHALL show its thinking, its text, its tool calls, its usage, its duration and its status. The viewer SHALL show a retry, a launch that failed with no valid envelope, a gate that waits with its gate kind, the answer of a gate with its method, and the end of the run.

#### Scenario: A delivered run is shown whole
- **WHEN** a person opens a delivered run of three steps, one of them retried
- **THEN** the viewer shows the three steps in order, the retried step with two launches, every model call of each launch, and the end of the run

#### Scenario: A gate that waits is shown as waiting
- **WHEN** a run has started a gate step that has no answer
- **THEN** the viewer shows that gate as waiting, with its gate kind and its answers

### Requirement: The viewer shows the runs inside a run

Under a workflow step the viewer SHALL show each inner run with the start of the text of its item, its id, its status and a link to it, and each item whose run is not started yet. An inner run SHALL link back to its outer run.

#### Scenario: A person goes from the outer run to the gate that waits
- **WHEN** a person opens a run whose second inner run waits at a gate
- **THEN** the step shows that inner run as waiting for the person, and its link opens the run page where the gate can be answered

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

While a run is running, waiting or inside, the viewer SHALL show each new journal entry of that run, and each change of the status or the step of its inner runs, within one second, with no reload of the page. It SHALL stop following when the run is delivered or abandoned and no inner run of it is open.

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

The viewer SHALL draw each kind of element of a workflow with its own shape: an agent step, a process step, a workflow step with the name of its workflow and its limit, a gate with one exit for each answer and a mark when it is optional, a deliver end and an abandon end. It SHALL draw each loop as a line back to its target, marked with the step's limit of visits. It SHALL show on each step the memory it takes, its secrets and its tools.

#### Scenario: Every workflow of the repo is drawn
- **WHEN** the viewer runs with `LOOM_WORKFLOWS` set to the repo's `workflows` folder
- **THEN** it draws each workflow there with no error

#### Scenario: A gate and a loop are drawn
- **WHEN** a person opens a workflow whose gate answer `revise` leads back to an earlier step with a limit of three visits
- **THEN** the drawing shows the gate with one exit for each answer, and a line from `revise` back to that step marked with the limit 3

### Requirement: The viewer queues a new run

A person SHALL be able to start a run of a workflow from the viewer, with its question, its prompt and the memory it binds, and to switch each optional gate of the workflow off. The viewer SHALL check and create the run as `loom start` does with the same arguments, and SHALL only queue it: `loom serve` runs it. A start that `loom start` would refuse SHALL be refused with the same message, and SHALL create no run. The viewer SHALL take a workflow only by a name of its workflow list.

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
- **WHEN** `loom view` runs with `--addr 100.64.0.1:7420`, and a request to abandon a waiting run carries no token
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

The header of the run page SHALL offer an Abandon button for a run that is ready, running, waiting or inside, and none for a stopping or ended run. The button SHALL open a confirm dialog that names the run, says that runs inside it end with it, and takes an optional reason. Only a confirm SHALL send the abandon; a cancel SHALL send nothing.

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
- **THEN** it says that the run can be abandoned when the run is ready, running, waiting or inside, and that it cannot when the run is stopping, delivered or abandoned, and the page shows the Abandon button only for a run that can be abandoned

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

The run document SHALL hold the run's question, prompt, memory (each memory's name, artifact and revision) and the gates that are switched off, and its workflow name when its folder is a workflow of the list. The run page SHALL offer Start again, which fills the Start screen with those inputs and queues nothing until the person starts the run. A run whose folder is not in the list SHALL show that it cannot be started again from the viewer.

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

### Requirement: The viewer goes on from a step of a run that has ended

The run page SHALL offer "Go on from here" at each visit that ended, also at one that the run took over, once the run has ended. It SHALL also offer it where a person ended the run, at the step or the gate at which the run stood. It SHALL open the Start screen with what the step took in there, and send only what the person changed. It SHALL say so beside a thing that no step from there on takes in, and name the step to go on from. It SHALL queue nothing before the person presses Go on. A refusal for a changed workflow SHALL show with a box to go on with the workflow as it is now. The page SHALL name the run from which a run goes on, what was changed, and the run that did each visit taken over.

The feed SHALL show each question whether a step may change something outside, with the answer, how it came and its comment. When the run ended at the question, it SHALL say that nobody allowed it.

#### Scenario: A person gives a better plan
- **WHEN** a person presses "Go on from here" at `research` of a delivered run, changes the field `angles` and presses Go on
- **THEN** the page opens a new run, which names the earlier run and `angles of scope` as changed, and shows `scope` and `plan` as taken from it

#### Scenario: A better plan at the gate that only shows it
- **WHEN** a person presses "Go on from here" at the gate `plan`, which shows `plan.md` of `scope`, and `research` takes in only `angles` of `scope`
- **THEN** the field says that no later step takes `plan.md` in, and names `research` and `angles`

#### Scenario: A run that a person stopped in a step
- **WHEN** a person abandons a run while `scope` runs, and opens it
- **THEN** the end of the feed offers "Go on from here" at `scope`

#### Scenario: A person allowed a push
- **WHEN** a person answers `allow` in the viewer with a comment, and the step starts
- **THEN** the feed shows before the launch that the step was allowed by `viewer`, with the comment

#### Scenario: A run that is still at work
- **WHEN** a person opens a run that has not ended
- **THEN** no step offers "Go on from here"

### Requirement: The token stays in the tab of the run page

The viewer SHALL set no cookie and SHALL take no token from a cookie. The run page SHALL keep the token of its URL in the session storage of its tab, send it in the header `Authorization: Bearer <token>` with each request, and put it in the query only for the stream of a run, which a browser opens with no header. So a page on another port of the same host, such as a review page, gets no token. The files of the page hold no run data and need no token.

#### Scenario: The page files need no token
- **WHEN** `loom view` runs with `--addr 100.64.0.1:7420`, and a request for the page carries no token
- **THEN** the viewer answers 200 with the page, which holds no run data

#### Scenario: A cookie is no token
- **WHEN** `loom view` runs with `--addr 100.64.0.1:7420`, and a request to `/api/runs` carries the token only in a cookie `loom_view`
- **THEN** the viewer answers 401

#### Scenario: The run page sends the token in the header
- **WHEN** a person opens the URL that `loom view --addr 100.64.0.1:7420` printed, and the run page asks for the list of runs
- **THEN** the request carries the header `Authorization: Bearer <token>`, and the browser holds no cookie of the viewer

### Requirement: The viewer answers a gate only for the person who started it

The viewer SHALL answer a gate, and start the review page of a gate, only on a request to `POST /api/runs/{id}/answer` or `POST /api/runs/{id}/page` that passes the same Host, Origin and token checks as every other request. A request that fails them SHALL change nothing in the store and start no page.

#### Scenario: A request from another site answers nothing
- **WHEN** a request to answer a waiting gate names the Origin `http://evil.example`
- **THEN** the viewer answers 403, and the run still waits with the same journal

#### Scenario: Another address needs the token to answer
- **WHEN** `loom view` runs with `--addr 100.64.0.1:7420`, and a request to answer a waiting gate carries no token
- **THEN** the viewer answers 401, and the run still waits with the same journal

#### Scenario: A request from another site starts no page
- **WHEN** a request to start the page of a waiting review gate names the Origin `http://evil.example`
- **THEN** the viewer answers 403, and starts no page

### Requirement: The answer route answers with the run's new status

The body of an answer SHALL be one JSON object of the type `application/json`, at most 1 MiB, with an `answer`, an optional `comment` and, at a form, optional `fields`. The viewer SHALL answer the gate through the kernel with the method `viewer`, and answer 200 with the run's new status and state; 404 for an unknown run; 409 for a run that does not wait at a gate; 400 for an answer or fields that the kernel refuses, and any other body; and 501 when it has no way to answer.

#### Scenario: A waiting gate is answered from the viewer
- **WHEN** a person's page sends the answer `approve` with the comment `looks right` to a run that waits at the gate `plan`
- **THEN** the viewer answers 200 with the run's new status and state, and `loom feedback list <run>` shows the answer `approve` with the comment `looks right`

#### Scenario: An answer of an unknown run is not found
- **WHEN** a person's page sends an answer to a run id that the store does not hold
- **THEN** the viewer answers 404, and the store is the same as before

#### Scenario: An answer to a run that does not wait is refused
- **WHEN** a person's page sends an answer to a delivered run
- **THEN** the viewer answers 409 with a message that says why, and the run's row and journal are the same as before

#### Scenario: An undeclared answer is refused
- **WHEN** a person's page sends the answer `maybe` to a gate that declares `approve` and `revise`
- **THEN** the viewer answers 400 with the gate's answers, and the run still waits with the same journal

#### Scenario: A form answer with a bad field is refused
- **WHEN** a person's page sends an answer to a form whose `number` field `budget` holds the text `five`
- **THEN** the viewer answers 400, names the field, and the run still waits with the same journal

#### Scenario: An answer that is no single JSON object is refused
- **WHEN** a person's page sends an answer whose body is not of the type `application/json`, is larger than 1 MiB, holds more than one JSON value, or is `null`
- **THEN** the viewer answers 400, and the run's row and journal are the same as before

#### Scenario: A viewer with no way to answer answers nothing
- **WHEN** the viewer was set up with no answer function, and a person's page sends an answer
- **THEN** the viewer answers 501, and the store is the same as before

#### Scenario: An answer that fails for another reason is a server error
- **WHEN** a person's page sends an answer, and the answer function fails with an error that names no unknown run, no run that does not wait and no refused answer
- **THEN** the viewer answers 500 with the error's message

### Requirement: The viewer shows the artifacts of a run

`GET /api/runs/{id}/artifacts/{name}` SHALL answer with the content of the newest artifact of that name that a step of the run delivered, and SHALL change nothing in the store. It SHALL answer 404 for an unknown run, and for a name that no step of the run delivered.

#### Scenario: The artifact of a gate is shown
- **WHEN** a run waits at a review gate that shows `plan.md`, and a person's page asks for `plan.md` of that run
- **THEN** the viewer answers with the content of the `plan.md` that the run's step delivered, byte for byte

#### Scenario: An artifact that the run did not deliver is not found
- **WHEN** a person's page asks for `notes.md` of a run whose steps delivered no artifact of that name
- **THEN** the viewer answers 404, and changes nothing

### Requirement: The artifact route reads only what the store holds

The artifact route SHALL answer 404 for an artifact whose content the store does not hold, and for an artifact whose digest in the journal is no bare file name, so that it reads no file outside the store. It SHALL answer 500 when the journal of the run holds a step end that it cannot read.

#### Scenario: An artifact whose content is gone is not found
- **WHEN** a person's page asks for `plan.md` of a run whose step delivered it, and the store no longer holds its content
- **THEN** the viewer answers 404, and changes nothing

#### Scenario: A digest that is no file name reads nothing
- **WHEN** a person's page asks for `plan.md` of a run whose journal gives it the digest `../../secret`
- **THEN** the viewer answers 404, and reads no file outside the store

#### Scenario: A step end that cannot be read is a server error
- **WHEN** a person's page asks for an artifact of a run whose journal holds a step end that does not decode
- **THEN** the viewer answers 500, and changes nothing

### Requirement: The viewer opens the review page of a gate

`POST /api/runs/{id}/page` SHALL start the page of the waiting review gate, as `loom open` does, and answer 200 with its address: the request's host and the page's port. While that page is open, it SHALL give the same address and start no other. It SHALL save the page's result with the method `annotate` and stop the page; a result with no decision stores nothing. It SHALL answer 404 for an unknown run, 409 when the run waits at no review gate with a page, and 501 when it cannot start a page.

#### Scenario: The page of a waiting review is opened from the viewer
- **WHEN** a run waits at a review gate whose page is `test/modules/stub-page`, and a person's page sends a page request
- **THEN** the viewer answers 200 with an address on the host of the request, the stand-in page sends its canned result, the run moves on, the journal record of the answer names the method `annotate`, and the page's address no longer answers

#### Scenario: A second page request gives the open page
- **WHEN** a page of a waiting gate is open, and a person's page sends a second page request for that run
- **THEN** the viewer answers 200 with the same address, and starts no second page

#### Scenario: A page that hands in no decision stores nothing
- **WHEN** the viewer opened the page of a waiting gate, and the page hands in the result `none`
- **THEN** the run still waits with the same journal, and the page is stopped

#### Scenario: A gate with no page is refused
- **WHEN** a person's page sends a page request to a run that waits at a choice gate
- **THEN** the viewer answers 409 with a message that says the gate has no page, and starts no page

#### Scenario: A viewer with no way to start a page starts none
- **WHEN** the viewer was set up with no page function, and a person's page sends a page request
- **THEN** the viewer answers 501, and starts no page

#### Scenario: A page that fails to start is a server error
- **WHEN** a person's page sends a page request, and the page fails to start
- **THEN** the viewer answers 500 with the error's message, and the run still waits with the same journal

### Requirement: A page for another gate replaces the open page

When a page of a run is open and the run now waits at another gate, or at the same gate for another artifact, a page request SHALL stop the open page and start the page of the gate as it is now.

#### Scenario: A page for a new gate replaces the open page
- **WHEN** a page of a waiting gate is open, the run now waits at another review gate, and a person's page sends a page request
- **THEN** the viewer stops the open page, starts the page of the new gate, and answers 200 with its address

### Requirement: The viewer keeps the error of a page

When a page that the viewer opened fails, or the result that it handed in cannot be saved, the viewer SHALL keep the error. The run document SHALL give it to the waiting gate as `page_error` until a new page of that run opens or the run no longer waits at the gate whose page failed, and the stream of the run SHALL send the document again when it changes.

#### Scenario: A result that cannot be saved is shown on the run page
- **WHEN** the viewer opened the page of a waiting gate, and saving the result that the page handed in fails
- **THEN** the run still waits with the same journal, the page is stopped, and the run document gives the waiting gate a `page_error` that says why

#### Scenario: A page that fails is shown on the run page
- **WHEN** the viewer opened the page of a waiting gate, and the page fails before it hands in a result
- **THEN** the run still waits with the same journal, and the run document gives the waiting gate a `page_error` that says why

#### Scenario: A page error ends when the run leaves its gate
- **WHEN** the page of a waiting review gate failed, and the run is then answered another way and waits at a later review gate
- **THEN** the run document gives the later gate no `page_error`

### Requirement: The viewer shows an error of reading the run

While a page of a run is open, when the viewer cannot read that run from the store, it SHALL give that error to the waiting gate as `page_error`, after the error of a page where there is one, and SHALL drop it once the run can be read again.

#### Scenario: A run that the viewer cannot read is shown on the run page
- **WHEN** a page of a waiting gate is open, and the viewer cannot read its run from the store
- **THEN** the run document gives the waiting gate a `page_error` that says the viewer cannot read the run, and once the run can be read again it gives that error no more

### Requirement: The viewer stops a page whose gate no longer waits

While a page that the viewer opened is open, the viewer SHALL stop it within a few seconds once its run no longer waits at the gate that the page serves: the gate was answered another way, the run was abandoned, or the run is gone. A result that the page hands in after that SHALL store nothing.

#### Scenario: A page stops when its gate is answered another way
- **WHEN** the viewer opened the page of a waiting review gate, and a person answers the gate with `loom answer`
- **THEN** the page's address no longer answers within a few seconds, and the journal holds only the answer of the command line

#### Scenario: A page stops when its run is abandoned
- **WHEN** the viewer opened the page of a waiting review gate, and the run is abandoned
- **THEN** the page's address no longer answers within a few seconds

### Requirement: The run page tells a person without the token what to do

Once the run page has kept the token of its URL, it SHALL take `?token=` off the address bar, so that later entries of the browser's history do not hold the token. The first visit to the printed URL stays in the browser's history: a risk accepted while that `loom view` runs. When the viewer answers a request of the run page with 401, the page SHALL show a message that says to open the URL that `loom view` printed, with its token.

#### Scenario: The address bar loses the token
- **WHEN** a person opens the URL that `loom view --addr 100.64.0.1:7420` printed
- **THEN** the address bar no longer holds `?token=`, and the run page still lists the runs

#### Scenario: A request without the token says what to do
- **WHEN** a person opens the viewer on `100.64.0.1:7420` with no token
- **THEN** the run page shows a message that says to open the URL that `loom view` printed, with its token

### Requirement: The run page answers a waiting gate

For a waiting gate, the run page SHALL show its kind, the text of each artifact a review shows, a button per answer, a comment box, and an input per field of a form. A button SHALL open a confirm that names the answer, and only a confirm SHALL send it. A review with a page SHALL get a button that opens the page in a new tab. The run document SHALL give a waiting gate its kind, what it shows, its fields and whether it has a page. In a replay the controls follow the run as it is now.

#### Scenario: A confirmed answer moves the run on
- **WHEN** a person opens a run that waits at the gate `plan`, presses `approve`, types a comment and confirms
- **THEN** the page shows the run moved on, and the gate's controls are gone

#### Scenario: A cancelled answer changes nothing
- **WHEN** a person presses an answer of a waiting gate and cancels the confirm
- **THEN** no answer is sent, and the run still waits

#### Scenario: The run document gives a waiting form its fields
- **WHEN** the viewer gives the run document of a run that waits at a form with the fields `budget` and `model`
- **THEN** the document gives the waiting gate the kind `form`, both fields with their types and the values of `model`, and no page

#### Scenario: The run document of a waiting review gives what it shows and its page
- **WHEN** the viewer gives the run document of a run that waits at a review that shows `plan.md` and names a page
- **THEN** the document gives the waiting gate the kind `review`, the artifact `plan.md`, and that a page can be opened

#### Scenario: In a replay the gate controls follow the run as it is now
- **WHEN** a person replays a delivered run at the entry where it waited at its gate
- **THEN** the page shows no answer buttons and no page button for that gate

### Requirement: The run page reads an unticked box as no

The run page SHALL send each `boolean` field of a form, as `false` when the person left its box unticked. So the bundle of a step that takes the answer holds `false` for such a field, where `loom answer` with no `--field` for it gives no field.

#### Scenario: An unticked box is sent as false
- **WHEN** a person answers a form with an optional `boolean` field `urgent` from the run page and leaves its box unticked
- **THEN** the bundle of a step that takes the answer holds the field `urgent` with `false`

### Requirement: The run page says why an artifact is missing

When the run page cannot read an artifact that a waiting review shows, it SHALL show the status and the message of the refusal where the text of the artifact would be.

#### Scenario: An artifact that cannot be read shows why
- **WHEN** a person opens a run that waits at a review whose artifact the viewer answers with 404
- **THEN** the page shows the status 404 and its message where the text of the artifact would be

### Requirement: The run page shows how a step ended

When the output of a step holds a text `says`, the run document SHALL give it with the step, and the run page SHALL show it where the step ends and in the details of the step. The page SHALL mark the end of a step as a fault only when the step ended with an error, as `limit` or as `invalid`.

#### Scenario: A step that ended with a sentence shows it
- **WHEN** a person opens a delivered run whose step ended as `escalate` with the output `{"says": "Nothing is new."}`
- **THEN** the page shows `Nothing is new.` below the end of the step and in its details, and shows that end in the colour of a step that did its work

### Requirement: The page button shows a message

By the page button, the run page SHALL show the page's address when the browser blocks the new tab, the status and message of a refused page request, and the `page_error` of the waiting gate.

#### Scenario: A blocked tab shows the address
- **WHEN** a person presses the page button, and the browser blocks the new tab
- **THEN** the page shows the page's address by the button

#### Scenario: A refused page request shows why
- **WHEN** a person presses the page button, and the viewer refuses the page request
- **THEN** the page shows the status and the message of the refusal by the button

#### Scenario: A page error is shown by the page button
- **WHEN** a person opens a run whose waiting review gate has a `page_error`
- **THEN** the page shows that error by the page button
