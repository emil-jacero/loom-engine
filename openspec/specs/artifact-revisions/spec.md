# artifact-revisions Specification

## Purpose

What an artifact and a revision are, how each artifact that a step returns becomes a revision with a why, and how a person edits, reads and lists revisions.

## Requirements

### Requirement: An artifact has a name that is unique in the project and a list of revisions

Every artifact SHALL have one name that is unique in the project, and a list of revisions. A run's own artifact SHALL have the name `<run>/<name>`, where `<name>` is its name inside the run. A project artifact SHALL have a plain name of lowercase letters, digits and hyphens, with a letter or a digit first and at most 64 characters. The list SHALL only grow: the kernel MUST NOT change or delete a revision.

#### Scenario: A run's own artifact is named by its run
- **WHEN** a step of a run returns the artifact `plan.md`
- **THEN** `loom artifact list <run>/plan.md` shows revision 1

#### Scenario: Two runs that write the same name have two artifacts
- **WHEN** two runs each return an artifact `plan.md`
- **THEN** each run has an artifact of its own with a revision 1

#### Scenario: A revision is never changed
- **WHEN** a second revision of an artifact is added
- **THEN** `loom artifact show <name>@1` prints the content that revision 1 had before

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

### Requirement: A revision may come from a program

A revision that a program outside of any run wrote over the web API SHALL have the maker `program`. A revision that is written over the web API with no kind, and one that `loom artifact add` or `loom artifact edit` makes, SHALL keep the kind that the artifact has.

#### Scenario: An edit keeps the kind
- **WHEN** a person edits a project artifact of the kind `advisory-score` with `loom artifact edit`
- **THEN** the new revision is of the kind `advisory-score`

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

### Requirement: A step gives a why for each artifact that it returns

Each artifact in the envelope SHALL have a field `why` with a text that is not empty. The text says why this revision was written. An envelope with an artifact that has no why SHALL NOT count as a valid envelope, so the launch fails as for every envelope that is not valid.

#### Scenario: An artifact with a why is stored with it
- **WHEN** a step returns `plan.md` with the why `The first plan for the question.`
- **THEN** the revision holds that why

#### Scenario: An artifact with no why fails the launch
- **WHEN** a step returns an envelope whose artifact `plan.md` has no `why`
- **THEN** the kernel counts a failed launch, the reason names the artifact and the field `why`, and no artifact of that envelope is stored

#### Scenario: An empty why fails the launch
- **WHEN** a step returns an artifact whose `why` holds only spaces
- **THEN** the kernel counts a failed launch

#### Scenario: A second launch with no why ends the step as invalid
- **WHEN** both launches of a step return an artifact with no why
- **THEN** the step ends as `invalid`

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

### Requirement: A person lists the revisions of an artifact

`loom artifact list <name>` SHALL print each revision of that artifact, oldest first, with its number, its maker, its time, its why and its digest. The command SHALL take a project artifact and a run's own artifact.

#### Scenario: The revisions of a run's own artifact are listed
- **WHEN** a run returned `plan.md` twice
- **THEN** `loom artifact list <run>/plan.md` prints two revisions, oldest first, each with its maker and its why

#### Scenario: An unknown name fails
- **WHEN** a person lists an artifact that has no revision
- **THEN** the command fails and names the artifact

### Requirement: A person edits a project artifact in an editor

`loom artifact edit <name> -m <why>` SHALL open the newest revision that counts in the editor that `EDITOR` names, and wait. It SHALL read no other variable. Saved content that is not empty and that differs SHALL become the next revision, with the maker `person` and the given why. A name with no revision starts with an empty file. The command SHALL refuse a missing why, an unset `EDITOR` and a run's own artifact, before an editor starts.

#### Scenario: A changed file becomes the next revision
- **WHEN** a project artifact has one revision, and the editor changes the file and ends
- **THEN** the artifact has a revision 2 with the changed content, the maker `person` and the given why

#### Scenario: An unchanged file adds no revision
- **WHEN** the editor ends and the file holds what it held
- **THEN** no revision is added, and the output says that nothing changed

#### Scenario: A new name gets its first revision
- **WHEN** a person runs the command with a name that has no revision, and the editor saves a text
- **THEN** the project artifact exists with that text as revision 1

#### Scenario: An empty file adds no revision
- **WHEN** the editor saves an empty file
- **THEN** no revision is added

#### Scenario: A missing why is refused
- **WHEN** a person runs `loom artifact edit <name>` with no `-m`
- **THEN** the command fails, names the flag, and starts no editor

#### Scenario: A name that breaks the rule is refused
- **WHEN** a person runs `loom artifact edit` with the name `My Notes`
- **THEN** the command fails, names the rule, and starts no editor

#### Scenario: An unset EDITOR is refused
- **WHEN** `EDITOR` is not set and `VISUAL` is set
- **THEN** the command fails, names `EDITOR`, and starts no editor

#### Scenario: An editor with arguments is started
- **WHEN** `EDITOR` holds a program and an argument, such as `code --wait`
- **THEN** the program is started with that argument and with the file as the last argument

#### Scenario: An editor that fails adds no revision
- **WHEN** the editor ends with an error
- **THEN** the command fails, and no revision is added

#### Scenario: A run's own artifact is refused
- **WHEN** a person runs the command with the name `<run>/plan.md`
- **THEN** the command fails, says that a run writes its own artifacts, and starts no editor

### Requirement: A person lists the project artifacts

`loom artifact list` with no name SHALL print each project artifact with the number of its newest revision. It SHALL print no artifact of a run.

#### Scenario: The project artifacts are listed
- **WHEN** the store holds two project artifacts and the artifacts of a run
- **THEN** `loom artifact list` prints the two project artifacts, and no artifact of the run

#### Scenario: A store with no project artifact prints none
- **WHEN** no project artifact exists
- **THEN** `loom artifact list` says that there is none

### Requirement: The deep-research workflow gives a why for each artifact that it returns

The steps of the deep-research workflow SHALL give a why for `plan.md`, for each source file and for `report.md`. The code of the step SHALL write the why. The change SHALL NOT alter what a model is asked.

#### Scenario: The first plan says that it is the first
- **WHEN** the step `scope` writes `plan.md` in a run with no gate answer
- **THEN** the why says that this is the first plan for the question

#### Scenario: A revised plan names the comment
- **WHEN** the step `scope` writes `plan.md` after the answer `revise` with the comment `Add the pricing angle`
- **THEN** the why says that the plan was revised after that answer, and holds the comment

#### Scenario: A source names what returned it
- **WHEN** the step `research` returns a source file
- **THEN** its why names the search query or the address that returned the source

#### Scenario: The report says what it was written from
- **WHEN** the step `write` returns `report.md`
- **THEN** its why says from how many findings the report was written

### Requirement: A revision has facts

Every revision SHALL have facts: named values that are fixed when the revision is written. The kernel SHALL set the facts `loom.digest`, `loom.maker`, `loom.media_type`, `loom.time` and `loom.why` on every revision, and the facts `loom.run` and `loom.step` on a revision that a step returned. A step or a person MAY set more facts on a revision that it writes. The kernel MUST NOT change, add or delete a fact of a revision that is written.

#### Scenario: The kernel sets its facts
- **WHEN** a person adds a file as the artifact `notes` with the why `The first notes.`
- **THEN** `loom artifact facts notes` shows `loom.digest`, `loom.maker` with the value `person`, `loom.media_type`, `loom.time`, and `loom.why` with the value `The first notes.`

#### Scenario: A fact of an earlier revision stays
- **WHEN** revision 1 of an artifact has the fact `source` with the value `feed`, and revision 2 is added with the fact `source` and the value `mail`
- **THEN** `loom artifact facts <name>@1` shows `source` with the value `feed`

### Requirement: A fact that a step or a person sets follows the rules of a name and a value

The name of a fact that a step or a person sets SHALL hold lowercase letters, digits, dots, hyphens and underscores, with a letter first and at most 64 characters. It MUST NOT start with `loom.`, because those names belong to the kernel. The value SHALL be text of one line that is not empty and has at most 1000 characters.

#### Scenario: A fact name that breaks the rule is refused
- **WHEN** a person adds a file with `--fact Source=feed`
- **THEN** the command fails, names the fact `Source`, and no revision is added

#### Scenario: A fact name of the kernel is refused
- **WHEN** a person adds a file with `--fact loom.maker=me`
- **THEN** the command fails, says that names that start with `loom.` belong to the kernel, and no revision is added

#### Scenario: A fact with an empty value is refused
- **WHEN** a person adds a file with `--fact source=`
- **THEN** the command fails, names the fact `source`, and no revision is added

#### Scenario: A fact value of two lines is refused
- **WHEN** a person adds a file with a fact whose value holds a line break
- **THEN** the command fails, names the fact, and no revision is added

#### Scenario: A fact value that is too long is refused
- **WHEN** a person adds a file with a fact whose value has 1001 characters
- **THEN** the command fails, names the fact, and no revision is added

### Requirement: A person adds a local file as an artifact

`loom artifact add <name> <file> -m "<why>"` SHALL add the next revision of the project artifact `<name>`, made by a person, with the content of the file. A text that starts as a source outside Loom names no local file; every other text does. The kernel SHALL store a copy of the content under its digest, so a later change of the file changes no revision. The command SHALL take any file, text or not. It SHALL print the address of the artifact with the number of the revision.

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

### Requirement: An add sets facts

`--fact <name>=<value>` of `loom artifact add` SHALL set one fact on the revision, and it MAY be given more than once. A fact that is not written as a name, an equals sign and a value, and a fact that is given twice, MUST be refused, and no revision is added.

#### Scenario: An add sets facts
- **WHEN** a person adds a file with `--fact source=feed --fact year=2026`
- **THEN** `loom artifact facts <name>` shows `source` with the value `feed` and `year` with the value `2026`

#### Scenario: A fact with no equals sign is refused
- **WHEN** a person adds a file with `--fact source`
- **THEN** the command fails, says that a fact is written as a name, an equals sign and a value, and no revision is added

#### Scenario: A fact that is given twice is refused
- **WHEN** a person adds a file with `--fact source=feed --fact source=mail`
- **THEN** the command fails, names the fact `source`, and no revision is added

### Requirement: An add sets a media type

`--media-type <type>` of `loom artifact add` SHALL set the media type of the revision. Without it, the media type of a local file SHALL come from the ending of the file name, by a list that is the same on every machine and that the scenario below names in full. The ending SHALL be read with no regard to the case of its letters, so `MD` gives what `md` gives. Any other ending SHALL give `application/octet-stream`.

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
- **WHEN** a person adds files with the endings `md`, `txt`, `json`, `html`, `csv`, `yaml`, `yml`, `pdf`, `png`, `jpg`, `jpeg`, `gif`, `webp`, `svg`, `mp4`, `webm`, `mov`, `mp3`, `m4a`, `wav`, `ogg` and `flac`, each with no `--media-type`
- **THEN** their media types are `text/markdown`, `text/plain; charset=utf-8`, `application/json`, `text/html`, `text/csv`, `application/yaml`, `application/yaml`, `application/pdf`, `image/png`, `image/jpeg`, `image/jpeg`, `image/gif`, `image/webp`, `image/svg+xml`, `video/mp4`, `video/webm`, `video/quicktime`, `audio/mpeg`, `audio/mp4`, `audio/wav`, `audio/ogg` and `audio/flac`

#### Scenario: An ending in capital letters has the same media type
- **WHEN** a person adds the file `NOTES.MD` with no `--media-type`
- **THEN** the fact `loom.media_type` of the revision is `text/markdown`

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

### Requirement: An artifact has one address

Every artifact SHALL have one address: the text `loom:` and the name of the artifact. The address SHALL be the same for every revision of the artifact. In the address, each character of the name other than a letter, a digit, a hyphen, a dot, an underscore, a tilde and a slash SHALL be written in the percent form of a URI.

#### Scenario: The address of a project artifact
- **WHEN** a person adds a file as the artifact `notes`
- **THEN** `loom artifact facts notes` shows the address `loom:notes`

#### Scenario: The address of an artifact of a run
- **WHEN** a step of the run `<run>` returns the artifact `report.md`
- **THEN** `loom artifact facts <run>/report.md` shows the address `loom:<run>/report.md`

#### Scenario: The address is the same for every revision
- **WHEN** an artifact has two revisions
- **THEN** `loom artifact facts <name>@1` and `loom artifact facts <name>@2` show the same address

#### Scenario: A name with a space has a percent form
- **WHEN** a step of a run returns the artifact `my plan.md`
- **THEN** its address is `loom:<run>/my%20plan.md`, and `loom artifact show loom:<run>/my%20plan.md` prints its content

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

### Requirement: A person shows and lists artifacts with their facts

`loom artifact facts <name>[@<revision>]` SHALL print the address of the artifact, the number of the revision, and each fact of the revision with its name and its value, one on a line, sorted by the name of the fact. With no revision it SHALL print the facts of the newest revision. The command MUST fail for an artifact with no revision and for a revision that does not exist. `loom artifact show` and `loom artifact list` SHALL print what they printed before facts existed.

#### Scenario: The facts of the newest revision
- **WHEN** an artifact has two revisions, and a person runs `loom artifact facts <name>`
- **THEN** the command prints the number 2 and the facts of revision 2

#### Scenario: The facts are sorted by name
- **WHEN** a revision has the facts `year` and `source`
- **THEN** `loom artifact facts <name>` prints the facts of the kernel first, then `source`, then `year`

#### Scenario: The facts of a revision that a step returned
- **WHEN** the step `write` of a run returns `report.md`
- **THEN** `loom artifact facts <run>/report.md` shows `loom.maker` with the value `run`, `loom.run` with the id of the run and `loom.step` with the value `write`

#### Scenario: An artifact with no revision is refused
- **WHEN** a person runs `loom artifact facts nothing` and no artifact `nothing` exists
- **THEN** the command fails and says that the artifact has no revision

#### Scenario: A revision that does not exist is refused
- **WHEN** an artifact has one revision, and a person runs `loom artifact facts <name>@4`
- **THEN** the command fails and names the newest revision

#### Scenario: The list of revisions prints what it printed before
- **WHEN** a revision has facts, and a person runs `loom artifact list <name>`
- **THEN** the command prints the number, the time, the maker, the digest and the why of each revision, and no fact

### Requirement: A person lists the artifacts of a run

`loom artifact list --run <run>` SHALL print one line for each revision that the run took in at its start, the memories last, and then one line for each revision that a step of it wrote, in the order of the writes. Each line SHALL hold the address, the number, `in` or `out`, the step (a hyphen for `in`) and the media type. It MUST fail for a run that does not exist, and for a name beside `--run`. A run with no such revision SHALL get the line `no artifact`.

#### Scenario: The revisions that a run wrote
- **WHEN** the step `write` of a run returns `report.md`, one source file and no data
- **THEN** `loom artifact list --run <run>` prints two lines with the word `out`, each with its address, the number 1, the step `write` and its media type

#### Scenario: A plan that is written twice has two lines
- **WHEN** the step `scope` of a run returns `plan.md` twice
- **THEN** the list holds one line for revision 1 and one line for revision 2 of `loom:<run>/plan.md`

#### Scenario: What a run took in
- **WHEN** a run starts on revision 2 of the project artifact `team-lessons`
- **THEN** the list holds a line with the address `loom:team-lessons`, the number 2, the word `in` and a hyphen for the step

#### Scenario: A revision that a run wrote to a project artifact
- **WHEN** a step of a run writes revision 3 of the project artifact `team-lessons`
- **THEN** the list holds a line with the address `loom:team-lessons`, the number 3, the word `out` and that step

#### Scenario: A run that does not exist is refused
- **WHEN** a person runs `loom artifact list --run r-000000` and no such run exists
- **THEN** the command fails and names the run

#### Scenario: A run and a name together are refused
- **WHEN** a person runs `loom artifact list --run <run> notes`
- **THEN** the command fails and says that `--run` takes no name

#### Scenario: A run with no artifact
- **WHEN** a run was made before Loom kept the question as an artifact, it took in no memory, and no step of it returned data or an artifact
- **THEN** the command says that the run has no artifact

#### Scenario: The question and the prompt stand first
- **WHEN** a person starts a run with the question `Is the sky blue?`, a prompt and revision 2 of the project artifact `team-lessons`
- **THEN** the list starts with the lines of `loom:<run>/question`, `loom:<run>/prompt` and `loom:team-lessons`, in this order, each with the word `in` and a hyphen for the step

### Requirement: A step sets facts on an artifact that it returns

An artifact in the envelope of a step MAY hold `facts`, an object that maps the name of each fact to its value as text. The kernel SHALL write the facts with the revision of the artifact, in the transaction that writes the end record of the step, and the end record SHALL hold them. An artifact with no `facts` SHALL be valid. A fact that breaks the rule of a fact name or of a fact value, or a value that is no text, SHALL make the envelope invalid, so the launch fails and no revision is added.

#### Scenario: A fact of a step is a fact of the revision
- **WHEN** a step returns `report.md` with the facts `{"topic": "sky"}`
- **THEN** `loom artifact facts <run>/report.md` shows `topic` with the value `sky`

#### Scenario: An artifact with no facts is valid
- **WHEN** a step returns an artifact with no `facts`
- **THEN** the revision is added with the facts of the kernel only

#### Scenario: The end record holds the facts
- **WHEN** a step returns an artifact with a fact
- **THEN** the artifact in the end record of the step in the journal holds that fact

#### Scenario: A fact name of the kernel fails the launch
- **WHEN** a launch returns an artifact with the fact `loom.maker`
- **THEN** the launch fails, the reason names the artifact and the fact, and no revision is added

#### Scenario: A fact value that is no text fails the launch
- **WHEN** a launch returns an artifact with the facts `{"year": 2026}`
- **THEN** the launch fails, the reason names the artifact and the fact, and no revision is added

#### Scenario: Each revision of a step has its own facts
- **WHEN** a step returns two artifacts, and only the first has a fact
- **THEN** only the revision of the first artifact shows that fact

### Requirement: The stub workflow sets a fact

The step `write` of the stub workflow SHALL set the fact `workflow` with the value `stub` on the artifact `report.md`.

#### Scenario: The report of a stub run has the fact
- **WHEN** a run of the stub workflow ends
- **THEN** `loom artifact facts <run>/report.md` shows `workflow` with the value `stub`

### Requirement: A store made before facts keeps every revision

A store that an earlier Loom made SHALL open with no step by a person. Every revision in it SHALL keep its number, its digest, its maker, its time and its why. Such a revision SHALL have the facts of the kernel and no other fact. A revision that is added to such a store SHALL take facts as in a new store.

#### Scenario: An old store opens and keeps its revisions
- **WHEN** a store that was made before facts holds three revisions of two artifacts, and Loom opens it
- **THEN** `loom artifact list <name>` shows each revision with the number, the digest, the maker, the time and the why that it had

#### Scenario: A revision of an old store shows the facts of the kernel
- **WHEN** Loom opens a store that was made before facts
- **THEN** `loom artifact facts <name>` shows the facts of the kernel of the newest revision, and no other fact

#### Scenario: A new revision in an old store takes facts
- **WHEN** a person adds a file with a fact to an artifact of a store that was made before facts
- **THEN** the new revision shows that fact, and the earlier revisions show none

### Requirement: A memory with no media type takes only text

A memory that declares no `media_type` SHALL take a revision of a project artifact only when its content is text in UTF-8. Any other start MUST be refused with an error that names the artifact and the revision, and create no run. The spec `step-files` holds what a memory with a media type takes. `loom artifact edit` MUST refuse a project artifact whose newest revision that counts is not text, and say so.

#### Scenario: A start on a file that is not text is refused
- **WHEN** the newest revision of the project artifact `team-lessons` is a file that is not text, and a person starts a run that takes in `team-lessons` for a memory with no media type
- **THEN** the command fails, names `team-lessons` and the revision, and no run is created

#### Scenario: A start on an earlier text revision works
- **WHEN** revision 1 of `team-lessons` is text and revision 2 is not, and a person starts a run on `team-lessons@1`
- **THEN** the run is created, and it holds revision 1

#### Scenario: The editor refuses a file that is not text
- **WHEN** the newest revision that counts of a project artifact is not text, and a person runs `loom artifact edit <name> -m "A fix."`
- **THEN** the command fails, says that the revision is not text, and starts no editor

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

### Requirement: The question says who gave it

When no person starts the run, the question and the prompt SHALL have the maker `program` and the author who started the run, and their why SHALL name that actor.

#### Scenario: An automation asks
- **WHEN** the automation `nightly` starts a run with a question
- **THEN** the author of `loom:<run>/question` is the automation `nightly`, and its why names it

### Requirement: The question and the prompt of a start are artifacts of the run

`loom start` SHALL add the question as revision 1 of the artifact `<run>/question` of the new run. With a prompt, it SHALL add the prompt as revision 1 of `<run>/prompt`. The content SHALL be the text as the person gave it, the media type `text/plain`, and the maker `person`. The why SHALL say what the text is. Loom SHALL add the revisions together with the run, so that a start that is refused adds none. A start from the viewer SHALL do the same.

#### Scenario: A question is shown by its address
- **WHEN** a person starts a run with the question `Is the sky blue?`
- **THEN** `loom artifact show loom:<run>/question` prints `Is the sky blue?`, and `loom artifact facts <run>/question` shows the maker `person` and the media type `text/plain`

#### Scenario: A prompt is shown by its address
- **WHEN** a person starts a run with the prompt `Use primary sources.`
- **THEN** `loom artifact show <run>/prompt` prints `Use primary sources.`

#### Scenario: A run with no prompt has no such artifact
- **WHEN** a person starts a run with no `--prompt`
- **THEN** `loom artifact show <run>/prompt` fails and names the artifact

#### Scenario: A question that is JSON stays text
- **WHEN** a person starts a run whose question is the text of a JSON object
- **THEN** the artifact `<run>/question` holds the text unchanged, with the media type `text/plain`

#### Scenario: A refused start adds no artifact
- **WHEN** a start is refused, such as one with a memory that the workflow does not declare
- **THEN** the store holds no run and no revision of it

#### Scenario: A start from the viewer adds the same artifacts
- **WHEN** a person starts a run from the viewer with a question and a prompt
- **THEN** the run has the artifacts `<run>/question` and `<run>/prompt` with these texts

#### Scenario: The steps get the same bundle
- **WHEN** a run with a question and a prompt launches a step that takes both
- **THEN** the bundle holds both under `input`, as before, and nothing of the new artifacts

### Requirement: The names question, prompt and snapshot of a run belong to Loom

A step SHALL NOT return an artifact with the name `question`, `prompt` or `snapshot`, unless the artifact names a memory. Such an envelope SHALL NOT count as a valid envelope, whether or not the run took in a prompt or a snapshot, so the launch fails as for every envelope that is not valid.

#### Scenario: A step that returns one of the names fails the launch
- **WHEN** a step returns an artifact named `question`
- **THEN** the kernel counts a failed launch, the reason names the artifact and says that the name belongs to Loom, and no artifact of that envelope is stored

#### Scenario: A name with an ending is free
- **WHEN** a step returns an artifact named `question.md`
- **THEN** the revision is added

#### Scenario: An artifact that is written through a memory may have the name
- **WHEN** a step returns an artifact named `snapshot` that names a memory with write
- **THEN** the project artifact that the run bound to the memory gets its next revision
