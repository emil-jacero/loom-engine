# Spec Delta

## MODIFIED Requirements

### Requirement: A revision records its content, its maker and its why

A revision SHALL hold its number, the digest of its content, its maker, its time and a why. The content SHALL be stored under its digest, as every artifact is, unless the revision is a pointer. A pointer SHALL hold the content id as its digest, and its content SHALL NOT be stored. The maker SHALL be the run and the step that returned the artifact, or `person` for a revision that a person made. The numbers of one artifact SHALL count from 1 with no gap.

#### Scenario: A revision from a step names its run and its step
- **WHEN** the step `scope` of a run returns `plan.md` with a why
- **THEN** `loom artifact list <run>/plan.md` shows revision 1 with that run, the step `scope` and the why

#### Scenario: Equal content is stored once
- **WHEN** two revisions hold the same content
- **THEN** both revisions name the same digest

#### Scenario: A pointer holds the content id as its digest
- **WHEN** a person adds a git commit as the artifact `tool`
- **THEN** `loom artifact list tool` shows revision 1 with the id of the commit as its digest, the maker `person` and the why

### Requirement: A person reads a revision

`loom artifact show <name>` SHALL print the content of the newest revision of the artifact, and `loom artifact show <name>@<revision>` SHALL print the content of that revision. The output SHALL be the content and nothing else. For a pointer, the content is the record that its place holds: the commit object or the manifest. The command SHALL take a project artifact and a run's own artifact.

#### Scenario: The newest revision is printed
- **WHEN** a run returned `plan.md` twice, and a person runs `loom artifact show <run>/plan.md`
- **THEN** the output is the content of revision 2

#### Scenario: A named revision is printed
- **WHEN** a person runs `loom artifact show <run>/plan.md@1`
- **THEN** the output is the content of revision 1

#### Scenario: An unknown name fails
- **WHEN** a person names an artifact that has no revision
- **THEN** the command fails and names the artifact

#### Scenario: An unknown revision fails
- **WHEN** a person names revision 7 of an artifact with two revisions
- **THEN** the command fails and names the revision

### Requirement: A person adds a local file as an artifact

`loom artifact add <name> <file> -m "<why>"` SHALL add the next revision of the project artifact `<name>`, made by a person, with the content of the file. A text that starts as a source outside Loom does names no local file; every other text does. The kernel SHALL store a copy of the content under its digest, so a later change of the file changes no revision. The command SHALL take any file, text or not. It SHALL print the address of the artifact with the number of the revision.

#### Scenario: A file becomes revision 1
- **WHEN** a person runs `loom artifact add notes ./notes.md -m "The first notes."` and no artifact `notes` exists
- **THEN** the command prints `loom:notes@1`, and `loom artifact show notes` prints the content of the file

#### Scenario: A second add is revision 2
- **WHEN** the artifact `notes` has one revision, and a person adds a file with other content
- **THEN** the command prints `loom:notes@2`, and `loom artifact show notes@1` still prints the first content

#### Scenario: The revision is a copy
- **WHEN** a person adds a file, and then changes the file on the disk
- **THEN** `loom artifact show <name>` prints the content that the file had at the add

#### Scenario: A file that is not text is added
- **WHEN** a person adds a file whose bytes are no text in UTF-8
- **THEN** a revision is added, and `loom artifact show <name>` writes the same bytes

#### Scenario: A file whose name starts like a source is added by its path
- **WHEN** a folder holds a file at the path `./oci:/x`, and a person adds `./oci:/x`
- **THEN** the content of that file is revision 1

### Requirement: An add that cannot be made adds no revision

`loom artifact add` MUST fail, and add no revision, when the why is missing or empty, when the name is no name of a project artifact, and when the file is missing, is a folder or is empty. When the digest, the media type, the facts, the storage kind, the place and the source all equal those of the newest revision, the command SHALL add no revision and say that nothing changed.

#### Scenario: An add with no why is refused
- **WHEN** a person runs `loom artifact add notes ./notes.md` with no `-m`
- **THEN** the command fails, asks for the why, and no revision is added

#### Scenario: The name of an artifact of a run is refused
- **WHEN** a person runs `loom artifact add <run>/report.md ./report.md -m "A fix."` for a run that exists
- **THEN** the command fails, says that a run writes its own artifacts, and no revision is added

#### Scenario: A missing file is refused
- **WHEN** a person names a file that does not exist
- **THEN** the command fails, names the path, and no revision is added

#### Scenario: A folder is refused
- **WHEN** a person names a folder in place of a file
- **THEN** the command fails, says that the path is a folder, and no revision is added

#### Scenario: An empty file is refused
- **WHEN** a person names a file with no content
- **THEN** the command fails, says that the file is empty, and no revision is added

#### Scenario: An add that changes nothing adds no revision
- **WHEN** a person adds the same file again, with the same media type and the same facts
- **THEN** the command says that nothing changed, and the artifact still has one revision

#### Scenario: The same content with another fact is a new revision
- **WHEN** a person adds the same file again with one more fact
- **THEN** the artifact has two revisions with the same digest, and only revision 2 has the new fact

#### Scenario: The same source with the same content changes nothing
- **WHEN** a person adds a git commit by the branch `main` twice, and the branch did not move
- **THEN** the command says that nothing changed, and the artifact still has one revision

#### Scenario: The same commit by another name is a new revision
- **WHEN** a person adds a commit by the branch `main`, and then the same commit by the tag `v1`
- **THEN** the artifact has two revisions with the same digest, and the source of revision 2 names `v1`

### Requirement: The artifact commands take an address

`loom artifact show`, `loom artifact list` and `loom artifact facts` SHALL take an address where they take a name. A number after `@` SHALL pick a revision after an address as it does after a name. A text that starts with `loom:` and has no name, or holds a broken percent form, MUST be refused.

#### Scenario: Show takes an address
- **WHEN** a person runs `loom artifact show loom:notes`
- **THEN** the command prints what `loom artifact show notes` prints

#### Scenario: An address with a revision
- **WHEN** the artifact `notes` has two revisions, and a person runs `loom artifact show loom:notes@1`
- **THEN** the command prints the content of revision 1

#### Scenario: List takes an address
- **WHEN** a person runs `loom artifact list loom:notes`
- **THEN** the command prints what `loom artifact list notes` prints

#### Scenario: An address with no name is refused
- **WHEN** a person runs `loom artifact show loom:`
- **THEN** the command fails and says that the address names no artifact

#### Scenario: An address with a broken percent form is refused
- **WHEN** a person runs `loom artifact show loom:notes%zz`
- **THEN** the command fails and names the address

#### Scenario: A broken percent form with the revision 0 is refused as broken
- **WHEN** a person runs `loom artifact show loom:no%zz@0`
- **THEN** the command fails and says that the percent form of the address is broken

#### Scenario: An address with the revision 0 is refused
- **WHEN** the artifact `notes` exists, and a person runs `loom artifact show loom:notes@0`
- **THEN** the command fails and says that there is no revision 0

### Requirement: An add sets a media type

`--media-type <type>` of `loom artifact add` SHALL set the media type of the revision. Without it, the media type of a local file SHALL come from the ending of the file name, by a list that is the same on every machine: `md`, `txt`, `json`, `html`, `csv`, `yaml`, `yml`, `pdf`, `png`, `jpg` and `jpeg`. The ending SHALL be read with no regard to the case of its letters, so `MD` gives what `md` gives. Any other ending SHALL give `application/octet-stream`.

#### Scenario: The media type comes from the ending
- **WHEN** a person adds the file `advisory.json` with no `--media-type`
- **THEN** the fact `loom.media_type` of the revision is `application/json`

#### Scenario: The media type comes from the option
- **WHEN** a person adds a file with `--media-type text/markdown`
- **THEN** the fact `loom.media_type` of the revision is `text/markdown`

#### Scenario: An unknown ending gives the general media type
- **WHEN** a person adds the file `data.zzz9` with no `--media-type`
- **THEN** the fact `loom.media_type` of the revision is `application/octet-stream`

#### Scenario: Each known ending has its media type
- **WHEN** a person adds files with the endings `md`, `txt`, `json`, `html`, `csv`, `yaml`, `yml`, `pdf`, `png`, `jpg` and `jpeg`, each with no `--media-type`
- **THEN** their media types are `text/markdown`, `text/plain; charset=utf-8`, `application/json`, `text/html`, `text/csv`, `application/yaml`, `application/yaml`, `application/pdf`, `image/png`, `image/jpeg` and `image/jpeg`

#### Scenario: An ending in capital letters has the same media type
- **WHEN** a person adds the file `NOTES.MD` with no `--media-type`
- **THEN** the fact `loom.media_type` of the revision is `text/markdown`

## ADDED Requirements

### Requirement: The facts of a revision say where its content is

The kernel SHALL set the fact `loom.storage_kind` on every revision, with the value `file`, `git` or `oci`. A pointer SHALL also have the fact `loom.place`, the place that holds its content. A pointer and a capture SHALL have the fact `loom.source`, which holds the source as the person gave it.

#### Scenario: A local file has the storage kind file
- **WHEN** a person adds a local file
- **THEN** `loom artifact facts <name>` shows `loom.storage_kind` with the value `file`, and no `loom.place` and no `loom.source`

#### Scenario: A pointer shows its place and its source
- **WHEN** a person adds a git commit by the branch `main`
- **THEN** `loom artifact facts <name>` shows `loom.storage_kind` with the value `git`, `loom.digest` with the id of the commit, `loom.place` with the address of the repository, and `loom.source` with the source and its `main`

#### Scenario: A capture shows its source
- **WHEN** a person adds a web page
- **THEN** `loom artifact facts <name>` shows `loom.storage_kind` with the value `file` and `loom.source` with the address

### Requirement: A source outside Loom has a media type

For a web page, `--media-type` SHALL win over the media type that the server names. A pointer to a git commit SHALL have the media type `text/x-git-commit`, and a pointer to an OCI artifact the media type that the registry names for its manifest, with no parameter. When the registry names none, or a text that is no media type, the pointer SHALL have `application/octet-stream`. The option MUST be refused for a pointer.

#### Scenario: The option wins over the server
- **WHEN** a person adds a web page with `--media-type text/markdown`, and the server names `text/plain`
- **THEN** the fact `loom.media_type` of the revision is `text/markdown`

#### Scenario: A pointer has the media type of its record
- **WHEN** a person adds a git commit and an OCI artifact
- **THEN** their media types are `text/x-git-commit` and the media type that the manifest has at the registry

#### Scenario: A manifest with no media type gets the general one
- **WHEN** a registry names no media type for a manifest, or a text that is no media type, and a person adds the artifact
- **THEN** a revision is added, and its media type is `application/octet-stream`

#### Scenario: A media type for a pointer is refused
- **WHEN** a person adds a git commit with `--media-type text/plain`
- **THEN** the command fails, says that a pointer has the media type of its record, and no revision is added

### Requirement: A run and the editor refuse a pointer

A start that names a project artifact whose chosen revision is a pointer MUST be refused: the command fails, names the artifact and the revision, says that a step cannot read a pointer for now, and creates no run. `loom artifact edit` MUST refuse a project artifact whose newest revision that counts is a pointer, and say so. A capture SHALL be treated as a local file.

#### Scenario: A start on a pointer is refused
- **WHEN** the newest revision of the project artifact `team-lessons` is a git commit, and a person starts a run that takes in `team-lessons`
- **THEN** the command fails, names `team-lessons` and the revision, says that it is a pointer, and no run is created

#### Scenario: A start on a capture that is text works
- **WHEN** the newest revision of `team-lessons` is a capture whose content is text, and a person starts a run on it
- **THEN** the run is created, and it holds that content

#### Scenario: The editor refuses a pointer
- **WHEN** the newest revision that counts of a project artifact is a pointer, and a person runs `loom artifact edit <name> -m "A fix."`
- **THEN** the command fails, says that the revision is a pointer, and starts no editor
