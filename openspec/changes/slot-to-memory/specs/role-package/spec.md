# Spec Delta

## MODIFIED Requirements

### Requirement: The package refuses lessons that it cannot read

When the content of the memory `recall` is not a JSON object with a list `lessons` of objects, or a lesson has a `text` that is not a string, the reader SHALL fail with an error that names the memory `recall` and says what is wrong. It SHALL NOT return an empty list in that case.

#### Scenario: Content that is not JSON is refused
- **WHEN** the memory `recall` holds a text that is not JSON
- **THEN** the reader fails, and the error names the memory `recall`

#### Scenario: Content with no list of lessons is refused
- **WHEN** the memory `recall` holds a JSON object with no field `lessons`
- **THEN** the reader fails, and the error names the memory `recall` and the field `lessons`

#### Scenario: A lesson that is not an object is refused
- **WHEN** the list `lessons` holds a plain string
- **THEN** the reader fails, and the error names the memory `recall`

#### Scenario: A text that is not a string is refused
- **WHEN** a lesson has the number 3 as its `text`
- **THEN** the reader fails, and the error names the memory `recall` and the field `text`

### Requirement: The package builds the part of a prompt that holds the lessons

The package SHALL build one part for the prompt of a role that holds each lesson text, in the order of the list, and that names the texts as lessons from feedback on earlier runs. With no lesson text, the part SHALL be empty.

#### Scenario: The part holds the texts in order
- **WHEN** the memory `recall` holds two lessons with a text each
- **THEN** the part holds both texts, the first before the second, and names them as lessons from feedback on earlier runs

#### Scenario: With no lesson text the part is empty
- **WHEN** the bundle holds no bound memory, or the list `lessons` is empty
- **THEN** the part is an empty text

### Requirement: The deep-research step modules ask their model what they asked before

The step modules `scope`, `research` and `write` of `workflows/deep-research` SHALL take the conversation with the model, the check of a reply and the reader of the lesson texts from the package. The move SHALL NOT alter what a model is asked, how a reply is checked, or what a step returns.

#### Scenario: The prompts of the deep-research roles stay the same
- **WHEN** the prompts of the roles `scope`, `research` and `write` are built for the bundle that the tests of the three step modules pin
- **THEN** each prompt equals the prompt that the role built before the move

#### Scenario: The deep-research roles still read the lessons
- **WHEN** the bundle holds the memory `recall` with two lessons that have a text
- **THEN** the prompt of each of the three roles holds both texts, the first before the second

#### Scenario: A deep-research step module still runs on a local Dagger engine
- **WHEN** the step module `workflows/deep-research/modules/scope` is launched on a local Dagger engine, with the stand-in for the model API
- **THEN** the step ends with the outcome `done`, and its output holds the plan of the reply

## REMOVED Requirements

### Requirement: The package reads the texts of the lessons
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "The package reads the texts of the lessons in the memory recall" of this capability.

## ADDED Requirements

### Requirement: The package reads the texts of the lessons in the memory recall

The package SHALL read the content of the memory `recall` of a bundle as a JSON object with a list `lessons`, and SHALL return the field `text` of each lesson, in the order of the list. A lesson with no text SHALL give none. The package SHALL read no other field of a lesson and no other field of the object. A bundle with no bound memory, or a memory with no content, SHALL give no text.

#### Scenario: The texts are read in the order of the list
- **WHEN** the memory `recall` holds two lessons with a text each
- **THEN** the reader returns both texts, the first before the second

#### Scenario: A lesson with no text gives none
- **WHEN** the list holds one lesson with a text and one lesson with no field `text`
- **THEN** the reader returns the one text

#### Scenario: A memory with no content gives no text
- **WHEN** the bundle names a project artifact for the memory `recall`, with no revision and no content
- **THEN** the reader returns no text

#### Scenario: The lists beside the lessons are not read
- **WHEN** the content holds a list `lessons` with two texts, a list `links` and a list `set_aside`
- **THEN** the reader returns the two texts, and nothing of the two other lists

