# model-call-records Specification

## Purpose

What the journal and the store hold for each model call that a step makes: one entry before the call goes out, one entry when its reply has ended, and the raw bodies of both, so that a person can see what the model saw and thought.

## Requirements

### Requirement: The kernel records a model call before it goes out

Before the kernel passes a model call of a step on to the model API, it SHALL write a journal entry with the event `loom.model_call.start`. The entry SHALL name the run, the step and a call id that is unique in the run, and SHALL hold the model, whether the reply is streamed, and the digest and the size of the request body. The stored request SHALL be the body as the kernel passes it on, after the tools that the step does not allow are taken out. No header of the request SHALL be stored.

#### Scenario: A model call has a start entry before the model API sees it
- **WHEN** a step makes one model call, and the stand-in model API checks the journal when the call reaches it
- **THEN** the journal already holds a `loom.model_call.start` entry for that call, with the run, the step, the call id, the model and the digest of the request

#### Scenario: The stored request is the one the model saw
- **WHEN** Dagger sends a request that holds one of its own tools that the step does not allow
- **THEN** the stored request body holds no such tool, and is byte for byte the body that reached the model API

#### Scenario: No header is stored
- **WHEN** a model call carries the header `x-api-key` with a key
- **THEN** no journal entry and no stored body holds the key

### Requirement: The kernel records the reply of a model call

When the reply of a model call has ended, or the call has failed, the kernel SHALL write a journal entry with the event `loom.model_call.end` and the call id of its start entry. It SHALL hold the model, the HTTP status, the request id, the stop reason, the usage, the duration, and the digest and size of the reply body. Its content SHALL be three lists: thinking, text and tool calls. A streamed reply and a JSON reply SHALL give the same entry, except for the times.

#### Scenario: Thinking is kept apart from the answer
- **WHEN** the reply holds a thinking block, a text block and a tool call
- **THEN** the end entry holds the thinking in its thinking list, the text in its text list and the tool call in its tool call list, and the status `ok`

#### Scenario: Redacted thinking is marked
- **WHEN** the reply holds a redacted thinking block
- **THEN** the thinking list holds an item marked as redacted, with no text

#### Scenario: A streamed reply gives the same entry
- **WHEN** the same reply comes once as one JSON object and once as a stream of events
- **THEN** both end entries hold the same thinking, text, tool calls, stop reason and usage, and the stored reply body of the stream is the stream text as it arrived

#### Scenario: The request id is recorded
- **WHEN** the reply carries the header `request-id` with the value `req_1`
- **THEN** the end entry holds the request id `req_1`

### Requirement: The end entry holds the time to the first word

The end entry of a model call SHALL hold the time from the sending of the call to the first word of its reply, which is the first piece of a thought, a text or a tool call. It SHALL hold no such time when no word arrived.

#### Scenario: The first word comes before the end
- **WHEN** a streamed reply gives its first text after a pause, and ends after another pause
- **THEN** the time to the first word lies after the first pause and before the second

### Requirement: The end entry says what changed since the call before

The end entry of a model call SHALL name the earlier call of the same launch that the call goes on from, and the first thing that changed since: `model`, `tools`, `system`, `messages`, `settings`, or `nothing` when the call only adds to the earlier one. A cache mark that moved SHALL count as no change. For a call that starts a conversation both SHALL be empty.

#### Scenario: The system prompt changes between two calls
- **WHEN** a call goes on from an earlier one and has another system prompt
- **THEN** the end entry names the earlier call and the change `system`

#### Scenario: Two conversations at the same time
- **WHEN** one launch holds two conversations, and their calls take turns
- **THEN** each call names the earlier call of its own conversation

### Requirement: The end entry holds the prices of the day

The end entry of a model call SHALL hold the list prices of the model that answered, with the date of the list. For a model that the list does not name, it SHALL say that the price is not known, and SHALL hold no price. It SHALL hold no sum of money.

#### Scenario: A model with no known price
- **WHEN** the model that answers is not in the list
- **THEN** the end entry says that the price is not known, and holds no price of 0

### Requirement: The end entry gives the status of the call

The end entry of a model call SHALL hold a status: `ok` for a reply that ended normally, `error` for an error reply or a model API that could not be reached, `refused` for a reply that called a tool that the step does not allow, and `cut` for a stream that ended early.

#### Scenario: An error reply is recorded
- **WHEN** the model API answers with the HTTP status 529 and an error body
- **THEN** the end entry holds the status `error`, the HTTP status 529, and the digest of the error body

#### Scenario: A model API that cannot be reached is recorded
- **WHEN** the model API refuses the connection
- **THEN** the end entry holds the status `error` and no reply body

#### Scenario: A refused tool call is recorded
- **WHEN** the reply calls a tool that the step does not allow
- **THEN** the end entry holds the status `refused` and the name of that tool

#### Scenario: A stream that ends early is recorded
- **WHEN** the model API closes a streamed reply before its last event
- **THEN** the end entry holds the status `cut`, and the stored reply body holds the events that arrived

### Requirement: The store keeps each body once, compressed, by its digest

The store SHALL keep the raw bytes of each request body and each reply body in `loom.db`, compressed, under the SHA-256 digest of the raw bytes. A body that is stored a second time SHALL be kept once. A body SHALL be written in the same transaction as the entry that names it. A body read back SHALL be byte for byte the body that was stored.

#### Scenario: A body reads back unchanged
- **WHEN** a call is recorded, and its request body is read back by the digest in its start entry
- **THEN** the bytes are the bytes that reached the model API

#### Scenario: The same body is kept once
- **WHEN** two calls send the same request body
- **THEN** the store holds one copy of that body, and both start entries name its digest

### Requirement: A model call that cannot be recorded does not count

When the kernel cannot write the start entry of a model call, it SHALL NOT pass the call on, and SHALL answer the step with an API error. When it cannot write the end entry, the launch SHALL fail, and the kernel SHALL treat it as any failed launch: it retries the step once, and a second failure ends the step as `invalid`.

#### Scenario: A call whose start entry fails is not sent
- **WHEN** the store refuses the start entry of a call
- **THEN** the stand-in model API receives no request, and the step's call gets an API error

#### Scenario: A launch whose end entry fails is retried
- **WHEN** the store refuses the end entry of a call
- **THEN** the launch fails, and the journal holds a `loom.retry` entry for the step

### Requirement: Each launch keeps its model calls

The entries of a model call SHALL stay in the journal whatever the launch's end. A launch that fails or crashes SHALL keep the entries of each call it made. The end record of a step SHALL still hold the step's conversations inline, as before.

#### Scenario: A crashed launch keeps its calls
- **WHEN** a launch makes two model calls and then exits with no valid envelope
- **THEN** the journal holds both calls with their start and end entries, before the `loom.retry` entry of that launch

#### Scenario: A call cut by a crash keeps its start entry
- **WHEN** the kernel stops while a call waits for its reply
- **THEN** the journal holds the start entry of that call, with its request body, and no end entry

#### Scenario: The end record of a step is unchanged
- **WHEN** a step ends as `done` after model calls
- **THEN** its `loom.step.end` record holds its conversations inline, as before this change
