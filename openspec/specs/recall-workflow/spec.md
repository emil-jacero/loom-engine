# recall-workflow Specification

## Purpose

How a person starts a run of the recall workflow, what its step `distill` takes and returns, when the step ends before any model call, how a run ends that has nothing to learn, and how a person reviews the draft of the lessons at the gate `review`.

## Requirements

### Requirement: A person starts a run of the recall workflow

The workflow folder `workflows/recall/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `recall`, declaring a snapshot, the memory `recall` with `write`, `"entry": "distill"`, and `agent` step `distill` pointing to `./modules/distill` with snapshot argument `folder`. The question names the workflow to learn from; the manifest SHALL name no workflow to learn from.

#### Scenario: A run starts with a new name for its lessons
- **WHEN** a person runs `loom start recall <workflow> --memory recall=<name>` (or `loom start workflows/recall ...`), a run of that workflow exists, and no project artifact has that name
- **THEN** the run is created, and `loom status <run>` shows the workflow `recall`, the state `distill`, the memory `recall` with that name and no revision, and the snapshot line with that workflow

### Requirement: A run that an automation started goes the same way

An automation that a person wrote may start a run in place of that person (ADR 0050). Such a run SHALL go the same way as one that a person started, so its lessons count only after the answer `approve` of a person.

#### Scenario: The lessons of a morning run wait
- **WHEN** an automation starts a run, and a correction is new
- **THEN** the run waits at the gate `review`, and a later run still reads the earlier lessons until a person approves

### Requirement: A person reviews the draft at a gate

`workflows/recall/workflow.json` SHALL route `distill` `"done"` to gate `review` with answers `approve` and `revise`, mapping `"approve"` to `"deliver"` and `"revise"` to `"distill"`. Gate `review` SHALL be a review that shows `review.md`, with a page of `../../modules/plannotator` that maps `approve` to `approve` and `feedback` to `revise`. It SHALL ask with the thing `asks` of `distill`, whose title names the workflow and how many lessons are new, changed and dropped, and whose text says where the draft comes from and what each answer does. The manifest SHALL hold a title and a text for a run with no such thing.

#### Scenario: The gate says what it asks
- **WHEN** a run waits at `review` with a draft that adds one lesson for the workflow `advisories` and drops one
- **THEN** `GET /api/gates` gives the title `advisories: 1 new lesson, 1 dropped. Is that right?`, and a text that says what `approve` and `revise` do

#### Scenario: The gate has the answers approve and revise
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` declares the answers `approve` and `revise` and no other answer

#### Scenario: Approve delivers the run
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` maps `"approve"` to `"deliver"`

#### Scenario: Revise goes back to the step distill
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` maps `"revise"` to `"distill"`

#### Scenario: The gate lists the command line and a page that shows the review text
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** gate `review` declares the gate kind `review`, shows `review.md`, and names a page of `../../modules/plannotator` that maps `approve` to `approve` and `feedback` to `revise`

### Requirement: A run writes at most three drafts

`workflows/recall/workflow.json` SHALL set `"max_visits": 3` on step `distill` so a run enters `distill` at most three times.

#### Scenario: The step distill has a limit of three visits
- **WHEN** `workflows/recall/workflow.json` is validated
- **THEN** step `distill` holds `"max_visits": 3`

### Requirement: The model of the distiller gets the snapshot tools and no tool of Dagger

The step `distill` SHALL ask the model `claude-opus-5-5` at the effort `high`. The model SHALL get the functions `files`, `read` and `search` of the snapshot tools, over the snapshot folder of the run, the six reply tools of the recall module, and no other tool. The topology SHALL name no tool of Dagger for the step.

#### Scenario: The conversation is made for the model, the effort and the nine tools
- **WHEN** the step asks its model
- **THEN** the conversation is made for the model `claude-opus-5-5` at the effort `high`, with the snapshot tools and the reply tools, and its record names the tools `files`, `read`, `search`, `keep`, `change`, `drop`, `newLesson`, `link` and `setAside`

### Requirement: The reply of the distiller has a schema through the reply tools

The module `workflows/recall/modules/distill` SHALL expose `run(bundle, folder)` (hidden from the model) and six reply tools: `keep(lesson)`, `change(lesson, reason, observed, why, scope, text, expects)`, `drop(lesson, reason)`, `newLesson(observed, why, scope, records, text, expects, id)`, `link(record, lesson)` and `setAside(record, reason)`. `records` SHALL be a list of texts, and every other argument a text. Only `id` and the five texts of `change` after its reason SHALL be optional.

#### Scenario: The request holds the schema of each reply tool
- **WHEN** step `distill` of `workflows/recall` is launched on a local Dagger engine, with the stand-in for the model API
- **THEN** the request lists `change` with a schema that requires `lesson` and `reason` and no other argument, and `newLesson` with a schema in which `records` is a list of texts and `id` is not required

### Requirement: The step reads the reply from the calls of the reply tools

A call of a reply tool SHALL change nothing: the step reads the arguments from the calls of the conversation. An optional argument that a call does not give SHALL NOT be part of the entry. A call that Dagger refused, such as a call with a missing required argument, SHALL NOT be part of the reply.

#### Scenario: A change gives only the fields that it changes
- **WHEN** the reply holds a call of `change` with the arguments `lesson`, `reason` and `text`
- **THEN** the decision holds the lesson, the reason and the new `text`, and none of `observed`, `why`, `scope` and `expects`

#### Scenario: A new lesson gives its records as a list
- **WHEN** the reply holds a call of `newLesson` with the five texts and the `records` `f-12` and `f-14`
- **THEN** the new lesson holds the five texts and the list of the two records, and no `id`

#### Scenario: A call that Dagger refused is not part of the reply
- **WHEN** the reply holds a call of `drop` for `lesson-3` that Dagger refused, and then a call of `drop` for `lesson-3` with a reason
- **THEN** the reply holds one decision for `lesson-3`, and it passes the check

### Requirement: A run with no new record ends well, before a model call

When the snapshot holds no new comment and no new correction, the step `distill` SHALL end with the outcome `escalate`, and with a sentence `says` that tells so and names the workflow and the project artifact of the lessons. It SHALL then call no model and return no artifact. `workflows/recall/workflow.json` SHALL route `distill` `"escalate"` to `"deliver"`, so that such a run counts as no failure.

#### Scenario: A run with nothing new is delivered
- **WHEN** a run binds lessons that name every comment and every correction of the workflow to learn from
- **THEN** the run is delivered, nobody was asked, no model was asked, and the lessons have no new revision

#### Scenario: A snapshot with no new record ends the step as escalate
- **WHEN** every comment and every correction of the frozen file is named by the earlier lessons
- **THEN** the step ends with the outcome `escalate`, `says` tells that no comment and no correction is new and names the workflow and the lessons, and no model is asked

#### Scenario: A snapshot with accepts only ends the step as escalate
- **WHEN** the frozen file holds accepts and ratings, and no comment and no correction
- **THEN** the step ends with the outcome `escalate`, and no model is asked

### Requirement: The step ends before a model call when it cannot read the snapshot

When `snapshot.json` is no JSON object with a list `feedback`, the step `distill` SHALL end with the outcome `invalid`, and with an error that names the file. It SHALL then call no model and return no artifact.

#### Scenario: A snapshot that cannot be read ends the step as invalid
- **WHEN** `snapshot.json` is no JSON, or holds no list `feedback`
- **THEN** the step ends with the outcome `invalid`, the error names `snapshot.json`, and no model is asked

### Requirement: The step ends before a model call when it cannot read the earlier lessons

When the step cannot read the revision that the run bound to the memory `recall`, it SHALL end with the outcome `invalid`, and with the error of the reader. It SHALL then call no model and return no artifact.

#### Scenario: Earlier lessons that are not JSON end the step as invalid
- **WHEN** the content of the memory `recall` is a text that is not JSON
- **THEN** the step ends with the outcome `invalid`, the error names the memory `recall`, and no model is asked

### Requirement: The reply of the distiller is checked before it counts

A reply that fails the check of the distiller SHALL go back to the model once, with each error. A second failure SHALL end the step with the outcome `invalid` and with no artifact. A budget that runs out before a reply SHALL end the step with the outcome `limit`.

#### Scenario: A failed reply goes back once
- **WHEN** the first reply leaves one new correction out, and the second reply deals with every new record
- **THEN** the model is asked twice, the second request names the id of that correction, and the step ends with the outcome `done`

#### Scenario: Only the calls after the second request count
- **WHEN** the first reply holds calls that fail the check, and the second reply holds calls that pass it
- **THEN** the checked reply holds the calls of the second reply, and no call of the first reply

#### Scenario: Two failed replies end the step as invalid
- **WHEN** both replies of the model fail the check
- **THEN** the step ends with the outcome `invalid`, its error says what failed, and the envelope holds no artifact

#### Scenario: A budget that runs out ends the step as limit
- **WHEN** the conversation gives no reply because its budget ran out
- **THEN** the step ends with the outcome `limit`, and the envelope holds the conversation and no artifact

### Requirement: The output of the step holds the draft

The output of a step that ends with the outcome `done` SHALL hold the question of the gate, the workflow to learn from, the name of the project artifact, the checked reply with the id of each new lesson, and the highest number of a lesson id that is in use. The next launch of the step after a revise reads the draft there.

#### Scenario: The output holds the reply with the ids of the new lessons
- **WHEN** a reply adds two new lessons to earlier lessons whose highest id is `lesson-4`
- **THEN** the output holds the decisions, the links and the records set aside of the reply, the two new lessons with the ids `lesson-5` and `lesson-6`, and the number 6

### Requirement: Code writes the why of each artifact

The code of the step SHALL write the why of `lessons.json` and of `review.md`. No model is asked for a why. The why of `lessons.json` SHALL name the workflow, the number of new records, and how many lessons are new, changed, dropped and kept. It SHALL give the reason of each change and of each drop, with the id of the lesson.

#### Scenario: The why of a first draft says what it was distilled from
- **WHEN** a step distills four new records of the workflow `choice` into one new lesson and keeps two lessons
- **THEN** the why of `lessons.json` names `choice`, four new records, one new lesson and two kept lessons

#### Scenario: The why gives the reason of a change and of a drop
- **WHEN** a reply changes `lesson-2` with a reason and drops `lesson-3` with a reason
- **THEN** the why of `lessons.json` names `lesson-2` with its reason and `lesson-3` with its reason

#### Scenario: Each artifact has a why
- **WHEN** a step ends with the outcome `done`
- **THEN** `lessons.json` and `review.md` each hold a why that is not empty

### Requirement: A revise gives a new draft from the same earlier lessons

After the answer `revise`, the step SHALL build the next draft from the revision that the run bound when it started, and from the new reply. It SHALL return `lessons.json` and `review.md` again. The why of each SHALL say that the draft was revised after the answer `revise`, and SHALL hold the comment of that answer.

#### Scenario: A revised draft is built from the bound revision
- **WHEN** the bundle holds the answer `revise` and the output of an earlier launch of `distill`, and the new reply drops a lesson that the earlier draft kept
- **THEN** the content of `lessons.json` is built from the bound revision and the new reply, and it does not hold the dropped lesson

#### Scenario: The why of a revised draft holds the comment
- **WHEN** the bundle holds the answer `revise` with the comment `Merge the two lessons on the store`
- **THEN** the why of `lessons.json` and the why of `review.md` each say that the draft was revised after the answer `revise`, and hold that comment

### Requirement: The step distill runs on a local Dagger engine

`loom` SHALL launch the step `distill` of the real module through Dagger, with the bundle and with the snapshot folder that the kernel wrote. The model SHALL be offered the three snapshot tools, the six reply tools and no other tool, and each snapshot tool SHALL read that folder.

#### Scenario: The model is offered the snapshot tools, the reply tools and no other
- **WHEN** the step `distill` of the real module is launched on a local Dagger engine, with the stand-in for the model API and a snapshot folder that the kernel wrote
- **THEN** each request to the model API names the model `claude-opus-5-5`, and lists the tools `files`, `read`, `search`, `keep`, `change`, `drop`, `newLesson`, `link` and `setAside` and no other tool, each reply tool with a schema that names its arguments

#### Scenario: Each tool reads the folder that the kernel wrote
- **WHEN** the stand-in calls `files`, then `read` with the path `snapshot.json`, then `search` with the id of a feedback record of the frozen file
- **THEN** the next requests hold a tool result that lists `snapshot.json`, a tool result with text of the frozen file, and a tool result that names a place in `snapshot.json`

#### Scenario: The step returns the draft
- **WHEN** the stand-in then replies with calls of the reply tools that deal with each new record of the frozen file
- **THEN** the step ends with the outcome `done`, and its envelope holds `lessons.json` with the memory `recall`, `review.md`, a why for each, and the conversation

### Requirement: The step ends before a model call when the run bound no memory

When the run bound no project artifact to the memory `recall`, the step `distill` SHALL end with the outcome `invalid`, and with an error that names the flag `--memory recall=<project artifact>`. It SHALL then call no model and return no artifact.

#### Scenario: A run with no memory flag ends as invalid
- **WHEN** the bundle of the step holds no memory `recall`
- **THEN** the step ends with the outcome `invalid`, the error names the flag `--memory recall=<project artifact>`, no model is asked, and the envelope holds no artifact

### Requirement: The step returns the lessons through the memory, and a review text

A step that ends with the outcome `done` SHALL return two artifacts. `lessons.json` SHALL name the memory `recall` and hold the next revision of the recall artifact. `review.md` SHALL hold the review text of that draft, and SHALL name no memory. The envelope SHALL hold the conversation with the model.

#### Scenario: The envelope holds the two artifacts
- **WHEN** a reply passes the check
- **THEN** the envelope holds the artifact `lessons.json`, which names the memory `recall`, and the artifact `review.md`, which names no memory, and no other artifact

#### Scenario: The lessons are the next revision
- **WHEN** a reply keeps one earlier lesson and adds one new lesson
- **THEN** the content of `lessons.json` is a JSON object whose list `lessons` holds the kept lesson and the new lesson with its id

#### Scenario: The page of the gate finds the review text
- **WHEN** a step ends with the outcome `done`
- **THEN** the envelope holds an artifact with the name that the gate `review` shows

#### Scenario: The envelope holds the conversation
- **WHEN** a step ends after one reply of the model
- **THEN** the envelope holds one conversation, with the name of the model and its messages
