# Spec Delta

## MODIFIED Requirements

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
