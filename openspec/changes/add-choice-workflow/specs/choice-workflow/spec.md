# Spec Delta

## Purpose

What the workflow `choice` takes and returns, what it declares for feedback and for lessons, and how its role builds its prompt and checks the reply of the model.

## ADDED Requirements

### Requirement: The choice workflow declares one step, its answer and its slot

The module `modules/choice` SHALL return a topology named `choice` with one step of the kind agent and no gate. The topology SHALL declare the artifact `answer.json` with one field, `choice`, that a person corrects to one of the letters `a`, `b`, `c` and `d`. It SHALL declare the slot `recall` with a description.

#### Scenario: A run of the choice workflow starts
- **WHEN** a person runs `loom start modules/choice "<question>"` on a local Dagger engine
- **THEN** the run is created, and `loom status` shows it with the workflow `choice`

#### Scenario: The field of the letter is listed
- **WHEN** a person runs `loom feedback fields <run>` for a run of the choice workflow
- **THEN** the output names `answer.json` with the field `choice` and the values `a`, `b`, `c` and `d`

#### Scenario: A run binds the slot recall
- **WHEN** a person starts a run of the choice workflow with `--slot recall=<name>`, and a project artifact of that name has a revision that counts
- **THEN** the run is created, and `loom status <run>` names the slot `recall` with that artifact and its revision

### Requirement: A run takes one question with lettered options

The question of a run SHALL be the text of one JSON object. The object holds `question`, a text that is not empty, and `options`, an object of two to four texts under the letters `a`, `b`, `c` and `d`, with no letter left out before the last one. The prompt of the role SHALL hold the question and each option under its letter, in the order of the letters.

#### Scenario: A question with three options is read
- **WHEN** the question of the run is an object with a question text and the options `a`, `b` and `c`
- **THEN** the prompt holds the question text and the three options, each under its letter, in the order `a`, `b`, `c`

### Requirement: The role refuses a question that it cannot read

When the question of the run is not one JSON object with a question text and two to four lettered options, building the prompt SHALL fail with an error that says what is wrong. The role SHALL NOT go on with a question that it cannot read.

#### Scenario: A question that is not JSON is refused
- **WHEN** the question of the run is a plain sentence
- **THEN** building the prompt fails, and the error says that the question is not a JSON object

#### Scenario: A question with one option is refused
- **WHEN** the object holds only the option `a`
- **THEN** building the prompt fails, and the error says that a question has two to four options

#### Scenario: A letter that is left out is refused
- **WHEN** the object holds the options `a` and `c`
- **THEN** building the prompt fails, and the error names the letter `b`

#### Scenario: An option that is not a text is refused
- **WHEN** the option `b` is a number
- **THEN** building the prompt fails, and the error names the option `b`

### Requirement: The role reads the texts of the lessons

When the slot `recall` is filled, the prompt of the role SHALL hold the text of each lesson, in the order of the list, and SHALL name them as lessons from feedback on earlier runs. The prompt SHALL hold no other field of a lesson. A lesson with no text SHALL be left out. With no filled slot, or with no lesson that has a text, the prompt SHALL be the same as for a run with no slot.

#### Scenario: The prompt holds the lesson texts in order
- **WHEN** the slot `recall` holds two lessons with a text each
- **THEN** the prompt holds both texts, the first before the second, and names them as lessons from feedback on earlier runs

#### Scenario: The prompt holds no other field of a lesson
- **WHEN** a lesson holds a text and other fields, such as what was observed and why
- **THEN** the prompt holds the text and none of the other fields

#### Scenario: A run with no slot has no lessons
- **WHEN** the bundle of the step holds no filled slot
- **THEN** the prompt names no lessons, and it is the same as the prompt for a slot with an empty list of lessons

### Requirement: The role refuses lessons that it cannot read

When the content of the slot `recall` is not a JSON object with a list `lessons` of objects, or a lesson has a `text` that is not a string, building the prompt SHALL fail with an error that names the slot `recall`. The role SHALL NOT go on with no lessons in that case.

#### Scenario: Content that is not JSON is refused
- **WHEN** the slot `recall` holds a text that is not JSON
- **THEN** building the prompt fails, and the error names the slot `recall`

### Requirement: The reply is checked before it counts

The role SHALL ask the model for one JSON object with a `choice` and a `reason`. A reply counts only when its `choice` is one of the letters that the question offers, and its `reason` is a text that is not empty. A reply that fails the check SHALL go back to the model once, with what is wrong. A second failure SHALL end the step with the outcome `invalid` and an error that says what failed.

#### Scenario: A reply with an offered letter passes
- **WHEN** the question offers `a`, `b` and `c`, and the model replies with the choice `b` and a reason
- **THEN** the step ends with the outcome `done`, and its output holds the choice `b` and the reason

#### Scenario: A letter that was not offered goes back once
- **WHEN** the question offers `a` and `b`, the first reply holds the choice `e`, and the second reply holds the choice `b` and a reason
- **THEN** the model is asked twice, the second request names the offered letters, and the step ends with the outcome `done` and the choice `b`

#### Scenario: A reply with no reason is refused
- **WHEN** a reply holds the choice `a` and an empty reason
- **THEN** the reply fails the check, and the error names the reason

#### Scenario: Two failed replies end the step as invalid
- **WHEN** both replies of the model fail the check
- **THEN** the step ends with the outcome `invalid`, its error says what failed, and it returns no artifact

### Requirement: A run stores its answer as one item

A step that ends with the outcome `done` SHALL return one artifact, `answer.json`, with a why. The artifact SHALL be a JSON object with a list `answers` that holds one item: the id `choice`, the `choice` and the `reason`. The envelope of the step SHALL hold the conversation with the model.

#### Scenario: The answer is one item with the letter and the reason
- **WHEN** a reply with the choice `b` and a reason passes the check
- **THEN** the envelope holds the artifact `answer.json`, whose list `answers` has one item with the id `choice`, the choice `b` and the reason

#### Scenario: The artifact has a why
- **WHEN** a step returns `answer.json`
- **THEN** the artifact holds a why that is not empty

#### Scenario: The envelope holds the conversation
- **WHEN** a step ends after one reply of the model
- **THEN** the envelope holds one conversation, with the name of the model and its messages
