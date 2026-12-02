# role-package Specification

## Purpose

What the Python package that the workflow modules share offers to a role: the check of a reply of its model, the envelope of a step and the reader of the lesson texts. A test runs each of them with no Dagger SDK.

## Requirements

### Requirement: A reply is checked before it counts

The package SHALL send a prompt to the model of a role, read the reply with the check of the step, and return an outcome, a value and an error. A reply that fails the check SHALL go back to the model once, with what is wrong. A second failure SHALL give the outcome `invalid`. A conversation whose budget runs out before a reply SHALL give the outcome `limit`.

#### Scenario: A reply that passes gives done
- **WHEN** the first reply of the model passes the check of the step
- **THEN** the outcome is `done`, the value is the value of that reply, the error is empty, and the model was asked once

#### Scenario: A failed check goes back to the model once
- **WHEN** the first reply fails the check, and the second reply passes
- **THEN** the model was asked twice, the second request holds each error of the first reply, and the outcome is `done` with the value of the second reply

#### Scenario: A second failed check gives invalid
- **WHEN** both replies of the model fail the check
- **THEN** the outcome is `invalid`, and the error says what failed in the second reply

#### Scenario: A budget that runs out gives limit
- **WHEN** the conversation gives no reply because its budget ran out
- **THEN** the outcome is `limit`, and the error says why the conversation stopped

#### Scenario: The second reply is read by a reader of its own
- **WHEN** a step gives a second reader, and the first reply fails the check
- **THEN** the second reply is read by the second reader

### Requirement: A reply is read as one JSON object

The package SHALL read the JSON object that a reply holds, also when text stands before it or after it. A reply that holds no JSON object SHALL fail the check, with an error that says that the reply is not JSON.

#### Scenario: Text around the object is dropped
- **WHEN** a reply holds a sentence, then a JSON object inside a code fence
- **THEN** the value of the reply is that object

#### Scenario: A reply with no object fails the check
- **WHEN** a reply holds a sentence and no JSON object
- **THEN** the reply fails the check, and the error says that the reply is not JSON

### Requirement: The envelope of a step holds every field of the contract

The package SHALL build the envelope that a step returns, as one JSON object with the fields `outcome`, `output`, `artifacts`, `conversations`, `tool_calls` and `error`. A field that the step does not give SHALL still be in the envelope, with an empty value.

#### Scenario: An envelope with only an outcome holds every field
- **WHEN** a step builds an envelope with the outcome `invalid` and an error, and gives nothing else
- **THEN** the envelope holds the six fields, with no output, an empty list of artifacts, an empty list of conversations and no tool call

### Requirement: The package reads the texts of the lessons

The package SHALL read the content of the slot `recall` of a bundle as a JSON object with a list `lessons`, and SHALL return the field `text` of each lesson, in the order of the list. A lesson with no text SHALL give none. The package SHALL read no other field of a lesson and no other field of the object. A bundle with no filled slot, or a slot with no content, SHALL give no text.

#### Scenario: The texts are read in the order of the list
- **WHEN** the slot `recall` holds two lessons with a text each
- **THEN** the reader returns both texts, the first before the second

#### Scenario: A lesson with no text gives none
- **WHEN** the list holds one lesson with a text and one lesson with no field `text`
- **THEN** the reader returns the one text

#### Scenario: A slot with no content gives no text
- **WHEN** the bundle names a project artifact for the slot `recall`, with no revision and no content
- **THEN** the reader returns no text

#### Scenario: The lists beside the lessons are not read
- **WHEN** the content holds a list `lessons` with two texts, a list `links` and a list `set_aside`
- **THEN** the reader returns the two texts, and nothing of the two other lists

### Requirement: The package refuses lessons that it cannot read

When the content of the slot `recall` is not a JSON object with a list `lessons` of objects, or a lesson has a `text` that is not a string, the reader SHALL fail with an error that names the slot `recall` and says what is wrong. It SHALL NOT return an empty list in that case.

#### Scenario: Content that is not JSON is refused
- **WHEN** the slot `recall` holds a text that is not JSON
- **THEN** the reader fails, and the error names the slot `recall`

#### Scenario: Content with no list of lessons is refused
- **WHEN** the slot `recall` holds a JSON object with no field `lessons`
- **THEN** the reader fails, and the error names the slot `recall` and the field `lessons`

#### Scenario: A lesson that is not an object is refused
- **WHEN** the list `lessons` holds a plain string
- **THEN** the reader fails, and the error names the slot `recall`

#### Scenario: A text that is not a string is refused
- **WHEN** a lesson has the number 3 as its `text`
- **THEN** the reader fails, and the error names the slot `recall` and the field `text`

### Requirement: The package builds the part of a prompt that holds the lessons

The package SHALL build one part for the prompt of a role that holds each lesson text, in the order of the list, and that names the texts as lessons from feedback on earlier runs. With no lesson text, the part SHALL be empty.

#### Scenario: The part holds the texts in order
- **WHEN** the slot `recall` holds two lessons with a text each
- **THEN** the part holds both texts, the first before the second, and names them as lessons from feedback on earlier runs

#### Scenario: With no lesson text the part is empty
- **WHEN** the bundle holds no filled slot, or the list `lessons` is empty
- **THEN** the part is an empty text

### Requirement: The shared code runs with no Dagger SDK

The check of a reply, the envelope and the reader of the lesson texts SHALL load and run in a Python process that has no Dagger SDK. Loading the package SHALL NOT load the conversation with the model, which needs the SDK.

#### Scenario: The tests of the package run with no Dagger SDK
- **WHEN** the tests of the check, of the envelope and of the reader run in a Python process that has no Dagger SDK
- **THEN** each test loads the code that it tests, and runs

### Requirement: A module that imports the package asks its model what it asked before

The research module and the choice module SHALL take the conversation with the model, the check of a reply and the reader of the lesson texts from the package. The move SHALL NOT alter what a model is asked, how a reply is checked, or what a step returns.

#### Scenario: The prompts of the deep-research roles stay the same
- **WHEN** the prompts of the roles `scope`, `research` and `write` are built for the bundle that the tests of the research module pin
- **THEN** each prompt equals the prompt that the role built before the move

#### Scenario: The deep-research roles still read the lessons
- **WHEN** the bundle holds the slot `recall` with two lessons that have a text
- **THEN** the prompt of each of the three roles holds both texts, the first before the second

#### Scenario: The role of the choice workflow still reads the question and the lessons
- **WHEN** the prompt of the role `decide` is built for a question with three options and a slot `recall` with two lessons
- **THEN** the prompt holds the question, each option under its letter and both lesson texts

#### Scenario: The step of the choice workflow still checks its reply
- **WHEN** the first reply of the model names a letter that the question does not offer, and the second reply names an offered letter with a reason
- **THEN** the model is asked twice, and the step ends with the outcome `done`

#### Scenario: A step of the research module still runs on a local Dagger engine
- **WHEN** the step `scope` of the real research module is launched on a local Dagger engine, with the stand-in for the model API
- **THEN** the step ends with the outcome `done`, and its output holds the plan of the reply
