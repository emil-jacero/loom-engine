# tender-workflow Specification

## Purpose

What the workflow `tender-sort` takes and returns, what it declares for feedback and for lessons, and how its agent builds its prompt, offers the model a tool for its answer and checks that answer.

## Requirements

### Requirement: A run takes one notice with its id, its title, its text and its fields

The question of a run SHALL be the text of one JSON object. The object holds `id`, `title` and `text`, each a text that is not empty, and `fields`, an object whose values are each a text, a number or null. The prompt of the agent SHALL hold the id, the title, the text, and the name and the value of each field in the order of the object. A field whose value is null SHALL stand in the prompt with the word `none`. The agent SHALL read no other key of the object.

#### Scenario: A notice is read
- **WHEN** the question of the run is an object with the id `449445-2026`, a title, a text and the fields `country` with `IRL` and `value-eur` with 75000
- **THEN** the prompt holds the id, the title, the text, `country` with `IRL` and `value-eur` with 75000

#### Scenario: A field with no value is shown as none
- **WHEN** the field `value-eur` of the notice is null
- **THEN** the prompt holds `value-eur` with the word `none`

#### Scenario: Another key of the object is not read
- **WHEN** the object also holds the key `bin` with the value `cedar`
- **THEN** the prompt holds neither that key nor its value

### Requirement: The agent refuses a question that it cannot read

A question that is no JSON object, that lacks `id`, `title` or `text` as a text that is not empty, whose `fields` is no object, or that has a field whose value is a list or an object SHALL end the step as `invalid`, with an error that names what is wrong. The step SHALL then make no model call.

#### Scenario: A question that is not JSON is refused
- **WHEN** the question of the run is a plain sentence
- **THEN** the step ends as `invalid`, and the error says that the question is not a JSON object

#### Scenario: A notice with no text is refused
- **WHEN** the object holds an empty `text`
- **THEN** the step ends as `invalid`, and the error names the field `text`

#### Scenario: A field that holds a list is refused
- **WHEN** the field `country` of the notice holds a list
- **THEN** the step ends as `invalid`, and the error names the field `country`

#### Scenario: A question that the agent cannot read costs no model call
- **WHEN** the question of the run is a plain sentence
- **THEN** the conversation of the step holds no model call

### Requirement: The model answers through a tool with a schema

The step SHALL make the conversation for the model `claude-haiku-5-5`, and SHALL offer the model one tool, `answer`, with the arguments `bin` and `reason`. The answer of the model SHALL be the arguments of its one call of that tool. The step SHALL offer the model no other function of the module.

#### Scenario: The conversation is made for the model of the test
- **WHEN** the step runs on a notice that it can read
- **THEN** the conversation is made for the model `claude-haiku-5-5`, with the tool `answer` and no other tool

#### Scenario: One model call is enough
- **WHEN** the first reply holds one call of `answer` with the bin `cedar` and a reason
- **THEN** the step ends as `done` after one model call

### Requirement: The answer is checked before it counts

The step SHALL accept an answer whose `bin` is one of the four bins, in any letter case, and whose `reason` is a text that is not empty. A reply that fails the check, that holds no call of `answer` or that holds more than one SHALL go back to the model once, with what is wrong and the names of the four bins. A second failed reply SHALL end the step as `invalid`. A budget that runs out SHALL end the step as `limit`.

#### Scenario: A bin in another letter case passes in lowercase
- **WHEN** the reply gives the bin `Cedar`
- **THEN** the step ends as `done`, and its output holds the bin `cedar`

#### Scenario: A bin outside the four goes back once
- **WHEN** the first reply gives the bin `oak`, and the second gives `birch`
- **THEN** the second request names the four bins, and the step ends as `done` with the bin `birch`

#### Scenario: Two failed replies end the step as invalid
- **WHEN** two replies in a row hold no call of `answer`
- **THEN** the step ends as `invalid`, and the error says that the reply failed its check twice

#### Scenario: A budget that runs out ends the step as limit
- **WHEN** the conversation gives no reply because its budget ran out
- **THEN** the step ends as `limit`

### Requirement: A run stores its bin as one item

A step that ends as `done` SHALL return the artifact `bin.json`, a JSON object with the list `bins` of one item. The item holds the id `bin`, the bin and the reason. The artifact SHALL have a why that names the bin. The envelope SHALL hold the conversation with the model.

#### Scenario: The envelope holds the bin
- **WHEN** the answer gives the bin `maple` and the reason `It is a notice for works.`
- **THEN** the envelope holds `bin.json` with one item whose id is `bin`, whose bin is `maple` and whose reason is that text, and a why that names `maple`

#### Scenario: The envelope holds the conversation
- **WHEN** the step ends as `done`
- **THEN** the envelope holds one conversation with the request and the reply

### Requirement: The tender workflow declares one step, its bin and its memory

The workflow folder `workflows/tender/` SHALL hold `workflow.json` (`loom.workflow/v1`) named `tender-sort`, with `"entry": "sort"`, one `agent` step `sort` on the module `./modules/sort` with `"on": {"done": "deliver"}`, and no gate. The manifest SHALL declare the artifact `bin.json` with one field, `bin`, that a person corrects to one of the values `alder`, `birch`, `cedar` and `maple`. It SHALL declare the memory `recall` with a description.

#### Scenario: A run of the tender workflow starts
- **WHEN** a person runs `loom start workflows/tender "<question>"` (or `loom start tender "<question>"`) on a local Dagger engine
- **THEN** the run is created, and `loom status` shows it with the workflow `tender-sort`

#### Scenario: The field of the bin is listed
- **WHEN** a person runs `loom feedback fields <run>` for a run of the tender workflow
- **THEN** the output names `bin.json` with the field `bin` and the values `alder`, `birch`, `cedar` and `maple`

#### Scenario: A run binds the memory recall
- **WHEN** a person starts a run of the tender workflow with `--memory recall=<name>`, and a project artifact of that name has a revision that counts
- **THEN** the run is created, and `loom status <run>` names the memory `recall` with that artifact and its revision

### Requirement: The agent reads the texts of the lessons in its memory

When the run bound the memory `recall`, the prompt SHALL hold the text of each lesson of the bound revision, after the notice. With no bound memory, the prompt SHALL hold no part for lessons. Memory content that the agent cannot read SHALL end the step as `invalid` with no model call.

#### Scenario: The lessons stand in the prompt
- **WHEN** the bundle of the step holds the memory `recall` with two lessons
- **THEN** the prompt holds the text of both lessons, after the notice

#### Scenario: A run with no memory has no part for lessons
- **WHEN** the bundle of the step holds no memory
- **THEN** the prompt ends with the notice

#### Scenario: Lessons that are not JSON end the step as invalid
- **WHEN** the content of the memory `recall` is not JSON
- **THEN** the step ends as `invalid`, and the conversation holds no model call
