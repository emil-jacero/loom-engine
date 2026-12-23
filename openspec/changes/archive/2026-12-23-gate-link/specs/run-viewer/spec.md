# Spec Delta

## MODIFIED Requirements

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

### Requirement: The viewer abandons a run only for the person who started it

The viewer SHALL abandon a run, as `loom abandon` does with who asked `viewer`, only on a request to `POST /api/runs/{id}/abandon` that passes the same Host, Origin and token checks as every other request. A request that fails them SHALL change nothing in the store.

#### Scenario: A request from another site abandons nothing
- **WHEN** a request to abandon a waiting run names the Origin `http://evil.example`
- **THEN** the viewer answers 403, and the run still waits with the same journal

#### Scenario: Another address needs the token to abandon
- **WHEN** `loom view` runs with `--addr 100.64.0.1:7420`, and a request to abandon a waiting run carries no token
- **THEN** the viewer answers 401, and the run still waits with the same journal

### Requirement: The viewer shows a run from its journal

For one run, the viewer SHALL show the run's steps in the order of the journal, each with its launches, and each launch with its model calls. Each call SHALL show its thinking, its text, its tool calls, its usage, its duration and its status. The viewer SHALL show a retry, a launch that failed with no valid envelope, a gate that waits with its gate kind, the answer of a gate with its method, and the end of the run.

#### Scenario: A delivered run is shown whole
- **WHEN** a person opens a delivered run of three steps, one of them retried
- **THEN** the viewer shows the three steps in order, the retried step with two launches, every model call of each launch, and the end of the run

#### Scenario: A gate that waits is shown as waiting
- **WHEN** a run has started a gate step that has no answer
- **THEN** the viewer shows that gate as waiting, with its gate kind and its answers

## ADDED Requirements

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

The run page SHALL send each `boolean` field of a form, as `false` when the person left its box unticked. So the bundle of the next step holds `false` for such a field, where `loom answer` with no `--field` for it gives no field.

#### Scenario: An unticked box is sent as false
- **WHEN** a person answers a form with an optional `boolean` field `urgent` from the run page and leaves its box unticked
- **THEN** the bundle of the next step holds the field `urgent` with `false`

### Requirement: The run page says why an artifact is missing

When the run page cannot read an artifact that a waiting review shows, it SHALL show the status and the message of the refusal where the text of the artifact would be.

#### Scenario: An artifact that cannot be read shows why
- **WHEN** a person opens a run that waits at a review whose artifact the viewer answers with 404
- **THEN** the page shows the status 404 and its message where the text of the artifact would be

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
