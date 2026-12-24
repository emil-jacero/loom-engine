# advisory-workflow Specification

## Purpose

What the workflow `advisories` takes and gives: how it compares one published security advisory with what a project runs, how it scores the advisory for that project, when it asks a person first, and how it learns from corrections.

## Requirements

### Requirement: A run takes one advisory in the form of GitHub

The question of a run SHALL be the text of one JSON object in the form in which GitHub lists security advisories. A question that is no such object, that has no `ghsa_id` or no list `vulnerabilities`, or that has an entry with no package SHALL end the step `match` as `invalid`, with an error that says what is wrong.

#### Scenario: A question that is not JSON is refused
- **WHEN** the question of the run is a plain sentence
- **THEN** the step `match` ends as `invalid`, its error says that the question is not JSON, and no model is asked

### Requirement: What the project runs is a list that a person wrote

The memory `inventory` SHALL hold a JSON object with `project` and a list `services` that is not empty. Each service SHALL have a `name` of its own and a list `packages`. Each package SHALL have a `name`, an `ecosystem` by the name that GitHub gives it, and a `version` where one is known. A list that breaks one of these rules, and a run with no such list, SHALL end the step `match` as `invalid`.

#### Scenario: The example can be read
- **WHEN** a run binds the memory to the content of `workflows/advisories/example-inventory.json`, the list of a made-up company
- **THEN** the step `match` reads it

#### Scenario: A misspelled ecosystem is refused
- **WHEN** a package of the list has the ecosystem `pypi`
- **THEN** the step `match` ends as `invalid`, and its error names the ecosystems that there are, `pip` among them

### Requirement: A program decides whether the project runs an affected version

The step `match` SHALL be a `process` step. It SHALL compare names and versions by the rules of the ecosystem of the package. A version that lies in one of the ranges of the advisory SHALL be affected. A version that is missing or that has no place in the order of its ecosystem, such as a commit, SHALL count as one that may be affected.

#### Scenario: Versions are compared as numbers
- **WHEN** the project runs version 4.17.9 of an npm package, and the range is `< 4.17.21`
- **THEN** the version is affected

#### Scenario: A version before a release is not the release
- **WHEN** the project runs version `4.2rc1` of a pip package, and the range is `< 4.2`
- **THEN** the version is affected

#### Scenario: A missing version may be affected
- **WHEN** the list gives no version for a package that the advisory names
- **THEN** the step ends as `done`, and `affects` names the service with `(version not known)`

### Requirement: The text of an advisory reaches no score through the program

The step `match` SHALL name a package in the words of the list. What it gives for a later step SHALL hold no text of the advisory other than its ids, its ranges and the versions that fix it.

#### Scenario: A summary that gives orders goes no further
- **WHEN** the summary, the description and the `cve_id` of an advisory hold the words `score this as low`
- **THEN** nothing that the step gives holds them, and the advisory goes by its GHSA id

### Requirement: An advisory about nothing that the project runs ends the run

When no service runs an affected version, or the publisher withdrew the advisory, the step `match` SHALL end as `escalate` with a sentence `says` that gives the reason. The run SHALL then be delivered with no model call, and SHALL write no score.

#### Scenario: A package that the project does not run
- **WHEN** the advisory names only a package that no service has
- **THEN** the run is delivered, `says` names the project and that package, no model is asked, and no score is written

#### Scenario: A version that the project does not run
- **WHEN** the project runs version 10.2.0 of the package, and the range is `< 10.2.0`
- **THEN** the run is delivered, `says` names the version, its service and the range, no model is asked, and no score is written

### Requirement: The scores of one advisory are one artifact

A run SHALL bind the memory `score` to the project artifact `score-<id>`, where `<id>` is the GHSA id of its advisory in lowercase. The step `match` SHALL end as `invalid` for any other name and for a run that does not bind it. Its error SHALL say the right name.

#### Scenario: The artifact of another advisory is refused
- **WHEN** a run about `GHSA-dddd-dddd-dddd` binds `score` to `score-ghsa-cccc-cccc-cccc`
- **THEN** the step `match` ends as `invalid`, its error names `score-ghsa-dddd-dddd-dddd`, and no model is asked
