# snapshots

## ADDED Requirements

### Requirement: The frozen file of a run is an artifact of the run

The frozen file of a run with a snapshot SHALL be revision 1 of the artifact `<run>/snapshot`, with the media type `application/json`, the maker `person` and a why that names the workflow to learn from. Loom SHALL add the revision together with the run. A run with no snapshot SHALL have no such artifact.

#### Scenario: The frozen file is shown by its address
- **WHEN** a run was created with a snapshot of the workflow `deep-research`
- **THEN** `loom artifact show loom:<run>/snapshot` prints the frozen file, and its fact `loom.digest` is the digest that `loom status <run>` prints

#### Scenario: The list of the run holds the snapshot
- **WHEN** a run was created with a question, a snapshot and a memory
- **THEN** `loom artifact list --run <run>` prints the line of `loom:<run>/snapshot` after the line of the question and before the line of the memory, with the word `in`

#### Scenario: A run with no snapshot has no such artifact
- **WHEN** a run of a workflow with no `snapshot` block was created
- **THEN** `loom artifact show <run>/snapshot` fails and names the artifact
