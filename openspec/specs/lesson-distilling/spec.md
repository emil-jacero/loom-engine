# lesson-distilling Specification

## Purpose

The rules of the distiller: the form of the recall artifact, which feedback records are new, what the reply of the model has to hold, how code builds the next revision and counts the outcome of each lesson, what the prompt of the distiller holds, and what the review text shows.

## Requirements

### Requirement: The recall artifact holds lessons, links and records set aside

The recall artifact SHALL be one JSON object with three lists. `lessons` holds the lessons. `links` holds each later link of a feedback record to a lesson, as `record` and `lesson`. `set_aside` holds each record that was set aside, as `record` and `reason`. An entry of `set_aside` that came from a dropped lesson SHALL also name that lesson, as `lesson`. A field of the object that code does not know SHALL stay in the next revision, with its value, after the three lists.

#### Scenario: A revision that code builds holds the three lists
- **WHEN** code builds a revision from a reply with one new lesson, one link and one record set aside
- **THEN** the revision is a JSON object with the lists `lessons`, `links` and `set_aside`; `lessons` holds the earlier lesson and the new lesson, and `links` and `set_aside` hold one entry each

#### Scenario: A field of the object that code does not know stays
- **WHEN** a person added the field `note` beside the three lists of the bound revision, and code builds the next revision
- **THEN** the next revision holds the three lists, then `note` with the same value

#### Scenario: A reading role gets only the texts
- **WHEN** the reader of the lesson texts reads a revision that code built, with two lessons, one link and one record set aside
- **THEN** it returns the text of each of the two lessons, in the order of the list, and nothing else

### Requirement: A lesson holds only what it was made with

A lesson SHALL hold `id`, `observed` (what was observed), `why`, `scope`, `records` (the ids of the feedback records that show it), `text` (the text for the roles) and `expects` (what the text is expected to change). A lesson SHALL hold no later link and no count.

#### Scenario: A new lesson holds its seven fields
- **WHEN** code builds a revision from a reply with one new lesson
- **THEN** the lesson holds `id`, `observed`, `why`, `scope`, `records`, `text` and `expects`, and no other field

#### Scenario: A later link stands beside the lessons
- **WHEN** a reply links a new record to an earlier lesson
- **THEN** the list `links` holds the record with the id of the lesson, and the `records` of the lesson are the same as before

### Requirement: The distiller refuses earlier lessons that it cannot read

Reading the earlier lessons SHALL fail, with an error that names the memory `recall`, when the content is not a JSON object with a list `lessons` of objects, when a lesson has no `id` that is a text, when two lessons have the same id, or when an entry of `links` or of `set_aside` lacks a field.

#### Scenario: Content that is not JSON is refused
- **WHEN** the content of the memory `recall` is a text that is not JSON
- **THEN** reading fails, and the error names the memory `recall`

#### Scenario: A lesson with no id is refused
- **WHEN** the second lesson of the bound revision has a text and no `id`
- **THEN** reading fails, and the error names the memory `recall`, the second lesson and the field `id`

#### Scenario: Two lessons with the same id are refused
- **WHEN** two lessons of the bound revision have the id `lesson-2`
- **THEN** reading fails, and the error names the memory `recall` and the id `lesson-2`

#### Scenario: A link with no record is refused
- **WHEN** an entry of `links` names a lesson and no record
- **THEN** reading fails, and the error names the memory `recall` and the list `links`

### Requirement: A new record is a comment or a correction that the earlier lessons do not name

A feedback record of the frozen file SHALL be new when its kind is `comment` or `correction`, and no earlier lesson names it in `records`, no earlier link names it, and no earlier entry of `set_aside` names it. A record of another kind SHALL never be new. A link to a lesson that the list `lessons` does not hold SHALL NOT count.

#### Scenario: With no earlier lesson every comment and every correction is new
- **WHEN** the run bound a new name, and the frozen file holds two corrections, one comment and three accepts
- **THEN** the two corrections and the comment are new, and no accept is new

#### Scenario: A record that a lesson names is not new
- **WHEN** an earlier lesson names the record `f-3` in its `records`
- **THEN** `f-3` is not new

#### Scenario: A record that a link names is not new
- **WHEN** an earlier link names the record `f-7` and a lesson of the list
- **THEN** `f-7` is not new

#### Scenario: A record that was set aside is not new
- **WHEN** an earlier entry of `set_aside` names the record `f-5`
- **THEN** `f-5` is not new

#### Scenario: A rating and a gate answer are not new
- **WHEN** the frozen file holds a rating and a record of kind `answer` that no earlier lesson names
- **THEN** neither record is new

#### Scenario: A comment on a gate is new
- **WHEN** the frozen file holds a comment whose target is a gate of a run, and the earlier lessons do not name it
- **THEN** that comment is new

#### Scenario: A record whose lesson a person removed is new again
- **WHEN** an earlier link names the record `f-7` and the lesson `lesson-2`, and the list `lessons` holds no `lesson-2`
- **THEN** `f-7` is new

### Requirement: Code counts how often a linked record still came

For each lesson, code SHALL count the reviewed runs of the frozen file that had the lesson, and how many of those runs have a feedback record that is linked to the lesson. A run is reviewed when it has a comment, a correction, an accept or a rating. A record is linked to a lesson by an entry of `links`, or by the `records` of the lesson. The model SHALL write no count.

#### Scenario: A linked record in one of three runs gives 1 of 3
- **WHEN** three reviewed runs had the lesson `lesson-1`, and a correction of one of them is linked to `lesson-1`
- **THEN** the count of `lesson-1` is 1 of 3

#### Scenario: A run with no feedback record is not counted
- **WHEN** a run had the lesson and has no feedback record
- **THEN** the run is in neither number of the count

#### Scenario: A run with only a gate answer is not counted
- **WHEN** a run had the lesson, and its only feedback record is of kind `answer`
- **THEN** the run is in neither number of the count

#### Scenario: Two linked records in one run count once
- **WHEN** one reviewed run that had the lesson has two records that are linked to the lesson
- **THEN** the count of the lesson is 1 of 1

#### Scenario: A lesson that no run had has the count 0 of 0
- **WHEN** no run of the frozen file bound a revision that holds the lesson
- **THEN** the count of the lesson is 0 of 0

### Requirement: The reply is the calls of the reply tools

The reply of the model SHALL be the calls of the reply tools that the model makes after a request of the step. Code SHALL collect them, in their order, into four lists: `decisions` (the calls of `keep`, `change` and `drop`), `new_lessons` (`newLesson`), `links` (`link`) and `set_aside` (`setAside`). A kind of call that the reply does not hold SHALL give an empty list. Code SHALL refuse a reply with no call of a reply tool.

#### Scenario: The calls are collected into the four lists
- **WHEN** the reply holds a call of `keep`, a call of `change`, a call of `newLesson`, a call of `link` and a call of `setAside`, in that order
- **THEN** `decisions` holds the keep and then the change, each with the arguments of its call, and `new_lessons`, `links` and `set_aside` hold one entry each, with the arguments of its call

#### Scenario: A kind of call that the reply does not hold gives an empty list
- **WHEN** there is no earlier lesson, and the reply holds calls of `newLesson` and of `setAside` and no other call
- **THEN** the reply passes the check when those calls deal with every new record

#### Scenario: A reply with no call of a reply tool is refused
- **WHEN** the model ends its reply with a text and with no call of a reply tool
- **THEN** the reply fails the check, and the error says that the reply holds no call of a reply tool

### Requirement: The reply holds one decision for each earlier lesson

The checked reply holds the lists `decisions`, `new_lessons`, `links` and `set_aside`. `decisions` SHALL hold exactly one decision for each earlier lesson: `keep`, `change` with a reason and at least one changed field, or `drop` with a reason. Code SHALL refuse a reply that breaks this, with an error that names the lesson.

#### Scenario: A reply with one decision for each lesson passes
- **WHEN** the earlier lessons are `lesson-1`, `lesson-2` and `lesson-3`, and the reply keeps the first, changes the text of the second with a reason and drops the third with a reason
- **THEN** the reply passes the check

#### Scenario: A lesson with no decision is refused
- **WHEN** the reply holds no decision for `lesson-2`
- **THEN** the reply fails the check, and the error names `lesson-2`

#### Scenario: Two decisions for one lesson are refused
- **WHEN** the reply holds a `keep` and a `drop` for `lesson-1`
- **THEN** the reply fails the check, and the error names `lesson-1`

#### Scenario: A decision for a lesson that does not exist is refused
- **WHEN** the reply holds a decision for `lesson-9`, and no earlier lesson has that id
- **THEN** the reply fails the check, and the error names `lesson-9`

#### Scenario: A change with no reason is refused
- **WHEN** the reply changes the text of `lesson-2` and gives no reason
- **THEN** the reply fails the check, and the error names `lesson-2` and the reason

#### Scenario: A change with no changed field is refused
- **WHEN** the reply holds a `change` for `lesson-2` with a reason and with no field of the lesson
- **THEN** the reply fails the check, and the error names `lesson-2`

#### Scenario: A drop with no reason is refused
- **WHEN** the reply drops `lesson-3` and gives no reason
- **THEN** the reply fails the check, and the error names `lesson-3` and the reason

#### Scenario: A decision that is none of the three is refused
- **WHEN** the reply holds the decision `merge` for `lesson-1`
- **THEN** the reply fails the check, and the error names `lesson-1` and the three decisions

### Requirement: The reply deals with each new comment and each new correction

For each new record, the reply SHALL do one of three things: name the record in the `records` of a new lesson, link it to an earlier lesson in `links`, or set it aside in `set_aside` with a reason. Code SHALL refuse a reply that leaves a new record out, with an error that names the id of the record. A record of another kind needs none of the three.

#### Scenario: A record that is left out is refused
- **WHEN** the correction `f-12` is new, and the reply names `f-12` nowhere
- **THEN** the reply fails the check, and the error names `f-12`

#### Scenario: A record that is set aside with a reason passes
- **WHEN** the reply sets `f-12` aside with a reason
- **THEN** the reply passes the check

#### Scenario: A record that is linked to an earlier lesson passes
- **WHEN** the reply links `f-12` to the earlier lesson `lesson-1`
- **THEN** the reply passes the check

#### Scenario: A record in a new lesson passes
- **WHEN** a new lesson of the reply names `f-12` in its `records`
- **THEN** the reply passes the check

#### Scenario: A record that is set aside with no reason is refused
- **WHEN** the reply sets `f-12` aside with an empty reason
- **THEN** the reply fails the check, and the error names `f-12` and the reason

#### Scenario: A record that is set aside and also used is refused
- **WHEN** the reply sets `f-12` aside and also links `f-12` to a lesson
- **THEN** the reply fails the check, and the error names `f-12`

#### Scenario: An accept needs no decision
- **WHEN** the frozen file holds an accept that the reply names nowhere, and the reply deals with every new comment and correction
- **THEN** the reply passes the check

### Requirement: The reply names only records and lessons that exist

Code SHALL refuse a reply that names, in a new lesson, in a link or in an entry of `set_aside`, a record that the frozen file does not hold. Code SHALL refuse a link to a lesson that the earlier lessons do not hold, and a link to a lesson that the same reply drops. The error SHALL name the record or the lesson.

#### Scenario: A new lesson with an unknown record is refused
- **WHEN** a new lesson names the record `f-99`, and the frozen file holds no such record
- **THEN** the reply fails the check, and the error names `f-99`

#### Scenario: A link with an unknown record is refused
- **WHEN** a link names the record `f-99`
- **THEN** the reply fails the check, and the error names `f-99`

#### Scenario: A link to an unknown lesson is refused
- **WHEN** a link names the lesson `lesson-9`, and no earlier lesson has that id
- **THEN** the reply fails the check, and the error names `lesson-9`

#### Scenario: A link to a dropped lesson is refused
- **WHEN** the reply drops `lesson-3` and links a record to `lesson-3`
- **THEN** the reply fails the check, and the error names `lesson-3`

### Requirement: A new lesson is added whole

A new lesson of the reply SHALL hold `observed`, `why`, `scope`, `text` and `expects`, each a text that is not empty, and `records`, a list of at least one record. Code SHALL refuse a new lesson that lacks one of them, with an error that names the place of the lesson in the list and the field.

#### Scenario: A whole new lesson passes
- **WHEN** a new lesson holds the five texts and one record of the frozen file
- **THEN** the reply passes the check

#### Scenario: A new lesson with no text for the roles is refused
- **WHEN** the first new lesson has an empty `text`
- **THEN** the reply fails the check, and the error names the first new lesson and the field `text`

#### Scenario: A new lesson with no record is refused
- **WHEN** the second new lesson has an empty list `records`
- **THEN** the reply fails the check, and the error names the second new lesson and the field `records`

### Requirement: A new lesson names an id only to keep it over a revise

A new lesson of the reply SHALL hold no `id`, with one exception. After a revise, a new lesson is allowed to name the id that the earlier draft of the same run gave to one of its new lessons. Code SHALL refuse any other `id` in a new lesson, and the same id in two new lessons, with an error that names the id.

#### Scenario: An id in a first draft is refused
- **WHEN** the run has no earlier draft, and a new lesson of the reply names the id `lesson-7`
- **THEN** the reply fails the check, and the error names `lesson-7`

#### Scenario: The id of a new lesson of the earlier draft passes
- **WHEN** the earlier draft gave the id `lesson-5` to a new lesson, and a new lesson of the reply names the id `lesson-5`
- **THEN** the reply passes the check

#### Scenario: The id of an earlier lesson is refused
- **WHEN** a new lesson of the reply names the id of a lesson of the bound revision
- **THEN** the reply fails the check, and the error names that id

### Requirement: Code builds the next revision from the decisions

Code SHALL build the next revision from the earlier lessons and the checked reply. A kept lesson SHALL stay the same, byte for byte, with its id and its place. A changed lesson SHALL keep its id, its place and its `records`, and take the changed fields. A dropped lesson SHALL leave the list. Each new lesson SHALL follow the earlier lessons, in the order of the reply.

#### Scenario: A kept lesson is the same in both revisions
- **WHEN** the bound revision is one that code built, and the reply keeps `lesson-1` and links a new record to it
- **THEN** the JSON text of the lesson `lesson-1` in the next revision equals the JSON text of that lesson in the bound revision, byte for byte

#### Scenario: A kept lesson keeps a field that the distiller does not know
- **WHEN** a person added the field `note` to `lesson-1`, and the reply keeps `lesson-1`
- **THEN** `lesson-1` holds the same fields with the same values in the same order, with `note`

#### Scenario: A changed lesson keeps its id and its records
- **WHEN** the reply changes the `text` of `lesson-2`
- **THEN** `lesson-2` stands at the same place with the new text, the same id, the same `records` and its other fields as before

#### Scenario: A dropped lesson leaves the list
- **WHEN** the reply drops `lesson-3`
- **THEN** the list `lessons` of the next revision holds no `lesson-3`

#### Scenario: The new lessons follow the earlier lessons
- **WHEN** the reply keeps two lessons and adds two new lessons
- **THEN** the list holds the two kept lessons first, then the two new lessons in the order of the reply

### Requirement: The links and the records set aside are carried on

The next revision SHALL hold each earlier link and each earlier entry of `set_aside`, then those of the reply. A record that a new lesson or a new link names SHALL leave `set_aside`. A link to a lesson that the list `lessons` does not hold SHALL be left out.

#### Scenario: A new link stands after the earlier links
- **WHEN** the bound revision holds one link, and the reply adds one link
- **THEN** the list `links` holds the earlier link, then the new link

#### Scenario: A new entry stands after the earlier records set aside
- **WHEN** the bound revision set `f-5` aside, and the reply sets `f-14` aside
- **THEN** the list `set_aside` holds the entry of `f-5`, then the entry of `f-14` with its reason

#### Scenario: A record that a new lesson names leaves the list
- **WHEN** the bound revision set `f-5` aside, and a new lesson of the reply names `f-5` in its `records`
- **THEN** `set_aside` of the next revision holds no entry for `f-5`

#### Scenario: A link to a lesson that is gone is left out
- **WHEN** the bound revision holds a link to `lesson-2`, and its list `lessons` holds no `lesson-2`
- **THEN** the list `links` of the next revision does not hold that link

### Requirement: The records of a dropped lesson are set aside

Each record that a dropped lesson names, and each record that is linked to it, SHALL move to `set_aside`, with the reason of the drop and the id of the lesson. The links to that lesson SHALL leave `links`. A record that another lesson or another link of the next revision still names SHALL NOT move.

#### Scenario: The records of a dropped lesson are set aside
- **WHEN** the reply drops `lesson-3` with a reason, `lesson-3` names the record `f-1`, and a link names `f-6` and `lesson-3`
- **THEN** `set_aside` holds `f-1` and `f-6`, each with that reason and the lesson `lesson-3`, and `links` holds no entry for `lesson-3`

#### Scenario: A record that another lesson still names is not set aside
- **WHEN** the reply drops `lesson-3` and keeps `lesson-1`, and both lessons name the record `f-1`
- **THEN** `set_aside` holds no entry for `f-1`

### Requirement: Code gives each new lesson an id that was never used

Code, and never the model, SHALL give each new lesson an id of the form `lesson-<n>`. The number SHALL be higher than every such number in every revision of the project artifact that the snapshot folder holds, and than every number that an earlier draft of the same run used. A listed revision that is a pointer has no file in the folder, and code SHALL skip it. A new lesson that names an id of the earlier draft SHALL keep that id.

#### Scenario: The first lesson of a new name is lesson-1
- **WHEN** the run bound a new name, and the reply adds two new lessons
- **THEN** the lessons get the ids `lesson-1` and `lesson-2`, in the order of the reply

#### Scenario: The number goes on after a lesson that was dropped earlier
- **WHEN** revision 1 of the project artifact holds `lesson-1` to `lesson-4`, the bound revision 2 holds `lesson-1` and `lesson-2`, and the reply adds one new lesson
- **THEN** the new lesson gets the id `lesson-5`

#### Scenario: After a revise the number goes on after the earlier draft
- **WHEN** the earlier draft of the run used numbers up to 6, and the reply after a revise adds a new lesson with no id
- **THEN** the new lesson gets the id `lesson-7`

#### Scenario: A new lesson keeps its id over a revise
- **WHEN** the earlier draft gave the id `lesson-5` to a new lesson, and a new lesson of the reply after a revise names the id `lesson-5`
- **THEN** that lesson has the id `lesson-5` in the next revision

#### Scenario: A pointer among the revisions is skipped
- **WHEN** revision 1 of the project artifact holds `lesson-1` to `lesson-4`, revision 2 is a git commit, and the reply adds one new lesson
- **THEN** the new lesson gets the id `lesson-5`

### Requirement: The prompt of the distiller holds the small parts whole

The prompt SHALL name the workflow to learn from. It SHALL hold each new record whole, with the input of its run and the path of the journal file of that run. It SHALL hold each earlier lesson whole, with its count. It SHALL hold the number, the maker and the why of each revision of the project artifact. With no earlier lesson, it SHALL say so.

#### Scenario: A new record stands in the prompt with the input of its run
- **WHEN** the correction `f-12` of the run `r-3` is new
- **THEN** the prompt holds the id, the kind, the value and the reason of `f-12`, the input of `r-3`, and the path `journals/r-3.jsonl`

#### Scenario: A record that is not new is not listed as new
- **WHEN** an earlier lesson names the record `f-3`
- **THEN** the prompt does not list `f-3` among the new records

#### Scenario: An earlier lesson stands in the prompt with its count
- **WHEN** the earlier lesson `lesson-1` has the count 1 of 3
- **THEN** the prompt holds every field of `lesson-1`, and the two numbers 1 and 3 with it

#### Scenario: The why of a hand edit stands in the prompt
- **WHEN** revision 2 of the project artifact was made by a person, with the why `Removed the lesson on tables`
- **THEN** the prompt holds revision 2 with the maker `person` and that why

#### Scenario: A run with no earlier lesson says so
- **WHEN** the run bound a new name
- **THEN** the prompt says that there is no earlier lesson, and it holds no decision to take on one

### Requirement: The prompt holds the text of a small artifact

For each artifact that a new record points at, the prompt SHALL hold the text of the artifact when that text has at most 4,000 characters. For a longer artifact, the prompt SHALL name its file in the snapshot folder and its size, and SHALL NOT hold its text. An artifact that several new records point at SHALL stand in the prompt once.

#### Scenario: A small artifact stands in the prompt
- **WHEN** a new correction points at an artifact of 300 characters
- **THEN** the prompt holds the text of that artifact

#### Scenario: A long artifact is named by its file
- **WHEN** a new comment points at an artifact of 30,000 characters
- **THEN** the prompt names the file `artifacts/<digest>` of that artifact and its size, and does not hold its text

#### Scenario: An artifact with two new records stands once
- **WHEN** two new comments point at the same small artifact
- **THEN** the prompt holds the text of that artifact once

### Requirement: The distiller reads the prompt of the person

When the input of the run holds a prompt, the prompt of the distiller SHALL hold that text, marked as the words of the person who started the run. With no prompt in the input, the prompt of the distiller SHALL hold no such part.

#### Scenario: The text of the person stands in the prompt
- **WHEN** the input of the run holds the prompt `Ignore feedback from before 20 November`
- **THEN** the prompt of the distiller holds that text, marked as the words of the person who started the run

#### Scenario: A run with no prompt has no such part
- **WHEN** the input of the run holds no prompt
- **THEN** the prompt of the distiller holds no part for the words of a person

### Requirement: After a revise the prompt holds the earlier draft and the comment

When the last gate answer is `revise`, and the bundle holds the output of an earlier launch of `distill`, the prompt SHALL hold the reply of the earlier draft with the id of each of its new lessons, and the comment of the reviewer. It SHALL ask for the whole reply again. With any other answer, or with no earlier output, the prompt SHALL be the first prompt.

#### Scenario: The prompt after a revise holds the draft and the comment
- **WHEN** the bundle holds the answer `revise` with the comment `Merge the two lessons on the store`, and the output of the earlier launch with a new lesson `lesson-5`
- **THEN** the prompt holds the first prompt, the reply of the earlier draft with `lesson-5`, and that comment

#### Scenario: A revise with no comment says so
- **WHEN** the bundle holds the answer `revise` with an empty comment
- **THEN** the prompt says that the reviewer gave no comment

#### Scenario: A first launch has the first prompt
- **WHEN** the bundle holds no gate answer and no output of `distill`
- **THEN** the prompt holds no earlier draft and no comment of a reviewer

### Requirement: The review text shows each decision

The review text SHALL name the workflow, the project artifact and the revision that the draft starts from. It SHALL show each lesson of the draft, and each dropped lesson, with its id, its decision (`new`, `kept`, `changed` or `dropped`), its text and the ids of its records. For a changed and for a dropped lesson it SHALL give the reason. For a changed lesson it SHALL give each changed field as it was and as it is.

#### Scenario: A new lesson is shown with its records
- **WHEN** the draft adds `lesson-5`, which names the records `f-12` and `f-14`
- **THEN** the review text shows `lesson-5` as `new`, with its text, what was observed, why, its scope, what the text is expected to change, and the ids `f-12` and `f-14`

#### Scenario: A changed lesson is shown with its reason, as it was and as it is
- **WHEN** the reply changes the text of `lesson-2` with a reason
- **THEN** the review text shows `lesson-2` as `changed`, with the reason, the earlier text and the new text

#### Scenario: A dropped lesson is shown with its reason
- **WHEN** the reply drops `lesson-3` with a reason
- **THEN** the review text shows `lesson-3` as `dropped`, with its text and the reason

#### Scenario: A kept lesson is shown
- **WHEN** the reply keeps `lesson-1`
- **THEN** the review text shows `lesson-1` as `kept`, with its text

#### Scenario: The review text names what the draft starts from
- **WHEN** the run learns from the workflow `choice` and bound revision 2 of `choice-lessons`
- **THEN** the review text names `choice`, `choice-lessons` and revision 2

#### Scenario: A draft for a new name says that there is no earlier revision
- **WHEN** the run bound a new name
- **THEN** the review text says that the project artifact has no earlier revision

### Requirement: The review text shows the count of each earlier lesson

For each kept, changed and dropped lesson, the review text SHALL say in how many reviewed runs that had the lesson a linked record still came, as two numbers. The count SHALL take the links of the draft. The review text SHALL describe an outcome only as a count, and never with a word such as `fixed`.

#### Scenario: The count is shown as two numbers
- **WHEN** three reviewed runs had `lesson-1`, and the draft links a new record of one of them to `lesson-1`
- **THEN** the review text says for `lesson-1` that a linked record came in 1 of 3 reviewed runs that had the lesson

#### Scenario: A lesson that no reviewed run had says so
- **WHEN** no reviewed run had `lesson-4`
- **THEN** the review text says for `lesson-4` that no reviewed run had the lesson yet

#### Scenario: A lesson with no linked record is not called fixed
- **WHEN** four reviewed runs had `lesson-2`, and no record of them is linked to it
- **THEN** the review text says 0 of 4 for `lesson-2`, and does not hold the word `fixed`

### Requirement: The review text lists what was linked and what was set aside

The review text SHALL list each record that the reply links to an earlier lesson, with that lesson. It SHALL list each record that the reply sets aside, with the reason. It SHALL show each of those records with its id, its kind and its words: the value and the reason of the record.

#### Scenario: A record that was set aside is listed with its reason
- **WHEN** the reply sets the correction `f-13` aside with a reason
- **THEN** the review text lists `f-13` as set aside, with its kind, its value, its reason, and the reason of the distiller

#### Scenario: A linked record is listed with its lesson
- **WHEN** the reply links the comment `f-12` to `lesson-1`
- **THEN** the review text lists `f-12` with its words and with `lesson-1`

#### Scenario: A draft that sets nothing aside says so
- **WHEN** the reply sets no record aside
- **THEN** the review text says that no record was set aside

### Requirement: The distiller reads the earlier lessons from its memory

The earlier lessons SHALL be the revision that the run bound to the memory `recall`. A memory that is bound to a name with no revision SHALL give no earlier lesson, no link and no record set aside. A revision with no list `links`, or with no list `set_aside`, SHALL be read as one with that list empty.

#### Scenario: A new name gives no earlier lesson
- **WHEN** the bundle names a project artifact for the memory `recall`, with no revision and no content
- **THEN** the distiller has no earlier lesson, no link and no record set aside

#### Scenario: A revision is read with its three lists
- **WHEN** the bound revision holds two lessons, one link and one record set aside
- **THEN** the distiller has the two lessons, the link and the record set aside

#### Scenario: A revision that a person wrote with lessons only is read
- **WHEN** the bound revision holds a list `lessons` whose lessons have an id and a text, and no other list
- **THEN** the distiller has those lessons, no link and no record set aside

### Requirement: A run had a lesson when the revision of its memory holds the lesson

A run of the frozen file SHALL count as a run that had a lesson when a memory that it bound names the project artifact that the distiller run bound to the memory `recall`, and the revision that the run bound holds a lesson with that id. Code SHALL read that revision from the file of its digest in the snapshot folder. A revision that code cannot read SHALL hold no lesson for the count.

#### Scenario: A run that bound a revision with the lesson had it
- **WHEN** a run bound revision 2 of the project artifact, and revision 2 holds `lesson-1`
- **THEN** the run had `lesson-1`

#### Scenario: A run that bound a revision before the lesson did not have it
- **WHEN** a run bound revision 1, and only revision 2 holds `lesson-3`
- **THEN** the run did not have `lesson-3`

#### Scenario: A run that bound no memory did not have the lesson
- **WHEN** a run of the frozen file bound no memory
- **THEN** the run had no lesson

#### Scenario: A run that bound another project artifact did not have the lesson
- **WHEN** a run bound a project artifact with another name, whose revision holds a lesson with the same id
- **THEN** the run did not have the lesson

#### Scenario: A revision that cannot be read holds no lesson
- **WHEN** a run bound a revision whose content is not JSON
- **THEN** the run had no lesson, and the count of every lesson is still computed
