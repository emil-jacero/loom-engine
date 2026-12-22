# Spec Delta

## MODIFIED Requirements

### Requirement: The frozen file lists the revisions of each bound project artifact

The frozen file SHALL hold each revision of each project artifact that the new run bound to a memory, whoever made the revision. For each revision it SHALL hold the number, the digest, the maker, the time and the why. For a pointer it SHALL also hold the storage kind, and for any other revision no such field.

#### Scenario: The revisions of a bound project artifact are listed
- **WHEN** the new run bound a memory to a project artifact with two revisions
- **THEN** the frozen file lists both revisions of that project artifact, each with its number, its digest, its maker and its why

#### Scenario: A draft of a run that has not ended is listed
- **WHEN** another run wrote revision 3 of that project artifact through a memory and still waits at a gate
- **THEN** the frozen file lists revision 3 with that run as its maker

#### Scenario: A project artifact with no revision is listed with none
- **WHEN** the new run bound a memory with `write` to a name that has no revision yet
- **THEN** the frozen file names that project artifact with an empty list of revisions

#### Scenario: A pointer is listed with its storage kind
- **WHEN** the new run bound a memory to revision 1 of a project artifact, and revision 2 is a git commit
- **THEN** the frozen file lists both revisions, revision 2 with the storage kind `git`, and revision 1 with no storage kind

### Requirement: The folder holds the artifacts that the frozen file points at

The folder SHALL hold one file `artifacts/<digest>` with the content of each artifact that a listed feedback record or a listed revision points at. It SHALL hold no file for a revision that is a pointer. It SHALL hold no file for any other artifact. The kernel SHALL NOT read or check the content of an artifact.

#### Scenario: The folder holds the artifact that a record points at
- **WHEN** a listed feedback record points at a report of a listed run
- **THEN** the folder holds a file under `artifacts`, named by the digest of the report, with the content of the report

#### Scenario: The folder holds the content of each listed revision
- **WHEN** the frozen file lists two revisions of a bound project artifact
- **THEN** the folder holds one file under `artifacts` for each of the two digests

#### Scenario: An artifact that nothing points at is left out
- **WHEN** a listed run stored a source file, and no listed feedback record and no listed revision points at it
- **THEN** the folder holds no file for that digest

#### Scenario: A pointer has no file in the folder
- **WHEN** the frozen file lists a revision that is a git commit
- **THEN** the folder is written, it holds no file for that revision, and no call goes to the repository
