# Spec Delta

## MODIFIED Requirements

### Requirement: Every artifact that a step returns is a revision

Each artifact in the envelope of a step SHALL add the next revision of the run's own artifact of that name, unless the artifact names a memory. The kernel SHALL add the revisions in the transaction that writes the end record of the step. An artifact of the same name that a run returns again SHALL add the next revision, also when the content is the same. Inside its run, an artifact SHALL still be found by its short name, and the newest delivery wins.

#### Scenario: A plan that is written again is revision 2
- **WHEN** the step `scope` returns `plan.md`, the gate sends the run back, and the step returns `plan.md` again
- **THEN** `<run>/plan.md` has the revisions 1 and 2, each with its own why

#### Scenario: A step that returns several artifacts adds one revision for each
- **WHEN** a step returns `report.md` and two source files
- **THEN** each of the three artifacts has a revision 1

#### Scenario: Equal content still adds a revision
- **WHEN** a step returns `plan.md` twice with the same content
- **THEN** `<run>/plan.md` has two revisions

#### Scenario: A failed launch adds no revision
- **WHEN** a launch returns no valid envelope
- **THEN** no revision is added

#### Scenario: Feedback by name reaches the newest delivery
- **WHEN** a run has two revisions of `plan.md`, and a person comments on `plan.md` of that run
- **THEN** the stored record holds the digest of revision 2

