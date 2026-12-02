# snapshots Specification

## MODIFIED Requirements

### Requirement: A real Dagger call hands the folder to a module function

`loom` SHALL hand the snapshot folder to `run` on a real step module through Dagger. The standalone test module `test/modules/read-snapshot` SHALL expose `run(bundle, records)` to read `snapshot.json` and return the workflow name and feedback record ids, calling no model.

#### Scenario: A function of the stub module reads the frozen file on a local Dagger engine
- **WHEN** a run with a snapshot that lists one feedback record launches a manifest step pointing to `test/modules/read-snapshot` on a local Dagger engine
- **THEN** the run is delivered, and the output of the step names the workflow and the id of that record
