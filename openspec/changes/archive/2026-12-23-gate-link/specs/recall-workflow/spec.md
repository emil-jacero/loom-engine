# Spec Delta

## MODIFIED Requirements

### Requirement: A person reviews the draft at a gate

`workflows/recall/workflow.json` SHALL route `distill` `"done"` to gate `review` with answers `approve` and `revise`, mapping `"approve"` to `"deliver"` and `"revise"` to `"distill"`. Gate `review` SHALL be a review that shows `review.md`, with a page of `../../modules/plannotator` that maps `approve` to `approve` and `feedback` to `revise`.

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
