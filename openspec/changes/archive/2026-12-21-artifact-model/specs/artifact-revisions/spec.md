## ADDED Requirements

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

`loom artifact add <name> <file> -m "<why>"` SHALL add the next revision of the project artifact `<name>`, made by a person, with the content of the file. The kernel SHALL store a copy of the content under its digest, so a later change of the file changes no revision. The command SHALL take any file, text or not. It SHALL print the address of the artifact with the number of the revision.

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

`--media-type <type>` of `loom artifact add` SHALL set the media type of the revision. Without it, the media type SHALL come from the ending of the file name, by a list that is the same on every machine: `md`, `txt`, `json`, `html`, `csv`, `yaml`, `yml`, `pdf`, `png`, `jpg` and `jpeg`. The ending SHALL be read with no regard to the case of its letters, so `MD` gives what `md` gives. Any other ending SHALL give `application/octet-stream`.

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

### Requirement: An add that cannot be made adds no revision

`loom artifact add` MUST fail, and add no revision, when the why is missing or empty, when the name is no name of a project artifact, and when the file is missing, is a folder or is empty. When the content, the media type and the facts all equal those of the newest revision, the command SHALL add no revision and say that nothing changed.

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

`loom artifact list --run <run>` SHALL print one line for each revision that the run took in when it started, and then one line for each revision that a step of the run wrote, in the order of the writes. Each line SHALL hold the address, the number, the word `in` or `out`, the step or a hyphen for a line of `in`, and the media type. The command MUST fail for a run that does not exist, and when a name is given beside `--run`. A run with no such revision SHALL get the line `no artifact`.

#### Scenario: The revisions that a run wrote
- **WHEN** the step `write` of a run returns `report.md` and one source file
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
- **WHEN** a run took in nothing and no step of it returned an artifact
- **THEN** the command says that the run has no artifact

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

### Requirement: A run reads only text from a project artifact

A run SHALL take in a revision of a project artifact only when its content is text in UTF-8. A start that names a project artifact whose chosen revision is not text MUST be refused: the command fails, names the artifact and the revision, says that a step can read only text for now, and creates no run. `loom artifact edit` MUST refuse a project artifact whose newest revision that counts is not text, and say so.

#### Scenario: A start on a file that is not text is refused
- **WHEN** the newest revision of the project artifact `team-lessons` is a file that is not text, and a person starts a run that takes in `team-lessons`
- **THEN** the command fails, names `team-lessons` and the revision, and no run is created

#### Scenario: A start on an earlier text revision works
- **WHEN** revision 1 of `team-lessons` is text and revision 2 is not, and a person starts a run on `team-lessons@1`
- **THEN** the run is created, and it holds revision 1

#### Scenario: The editor refuses a file that is not text
- **WHEN** the newest revision that counts of a project artifact is not text, and a person runs `loom artifact edit <name> -m "A fix."`
- **THEN** the command fails, says that the revision is not text, and starts no editor
