# Spec Delta

## MODIFIED Requirements

### Requirement: A role refuses content that it cannot read

When the content of the memory `recall` is not a JSON object with a list `lessons` of objects, or a lesson has a `text` that is not a string, building the prompt SHALL fail with an error that names the memory `recall` and says what is wrong. A role SHALL NOT go on with no lessons in that case.

#### Scenario: Content that is not JSON is refused
- **WHEN** the memory `recall` holds a text that is not JSON
- **THEN** building the prompt of a role fails, and the error names the memory `recall`

#### Scenario: Content with no list of lessons is refused
- **WHEN** the memory `recall` holds a JSON object with no field `lessons`
- **THEN** building the prompt of a role fails, and the error names the memory `recall` and the field `lessons`

#### Scenario: A lesson that is not an object is refused
- **WHEN** the list `lessons` holds a plain string
- **THEN** building the prompt of a role fails, and the error names the memory `recall`

#### Scenario: A text that is not a string is refused
- **WHEN** a lesson has the number 3 as its `text`
- **THEN** building the prompt of a role fails, and the error names the memory `recall` and the field `text`

## REMOVED Requirements

### Requirement: A role of the deep-research workflow reads the texts of the lessons
**Reason**: The word slot is renamed to memory.
**Migration**: See the requirement "A role of the deep-research workflow reads the texts of the lessons in its memory" of this capability.

## ADDED Requirements

### Requirement: A role of the deep-research workflow reads the texts of the lessons in its memory

The content of the memory `recall` SHALL be read as a JSON object with a list `lessons`. The field `text` of a lesson is the part that a role reads. The prompt of each of the roles `scope`, `research` and `write` SHALL hold the text of every lesson, in the order of the list, in one section that names the texts as lessons from feedback on earlier runs. It SHALL hold no other field of a lesson. With no lesson text, the prompt SHALL be the same as with no memory.

#### Scenario: The prompt of each role holds the lesson texts
- **WHEN** the bundle holds the memory `recall` with two lessons that have a text
- **THEN** the prompt of the role `scope`, of the role `research` and of the role `write` each hold both texts, the first before the second

#### Scenario: The prompt holds no other field of a lesson
- **WHEN** a lesson has a text, a reason why, a scope and a list of feedback records
- **THEN** the prompt holds the text, and holds neither the reason, nor the scope, nor the id of a record

#### Scenario: A lesson with no text is left out
- **WHEN** the list holds one lesson with a text and one lesson with no `text` field
- **THEN** the prompt holds the one text, and nothing of the other lesson

#### Scenario: An empty memory leaves the prompt as it is
- **WHEN** the bundle has no `memory` field
- **THEN** the prompt of each role is the same as the prompt that the role builds today for that bundle

#### Scenario: A list with no lesson leaves the prompt as it is
- **WHEN** the memory `recall` holds a JSON object with an empty list `lessons`
- **THEN** the prompt of each role is the same as with no memory

