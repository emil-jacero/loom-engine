# step-files Specification

## Purpose

How a thing that is no text, such as a picture, a video or a PDF, goes into a step, out of a step and into a run: as a file, with the same bytes, and never inside the JSON of a step.

## Requirements

### Requirement: The declared media type says whether a thing is a file

A thing SHALL travel as a file when the media type that is declared for it is no text. `text/*`, `*/*`, JSON, XML, YAML, TOML, SQL, JavaScript, GraphQL, shell scripts, and each type that ends in `+json`, `+xml` or `+yaml` SHALL be text. Every other media type and pattern SHALL be a file. For a memory, `*/*` SHALL be a file of any kind.

#### Scenario: A picture is a file and a drawing in SVG is a text
- **WHEN** a step gives `chart.png` as `image/png` and `chart.svg` as `image/svg+xml`
- **THEN** the first travels as a file, and the second as text in the envelope

#### Scenario: A workflow from before files goes on
- **WHEN** a step gives `sources/*` with the media type `*/*`, and hands each source over as text in its envelope
- **THEN** the launch passes as before

### Requirement: A step hands over a file in the folder that it returns

The function `run` of a step that gives a file SHALL return a folder. The folder SHALL hold the envelope as `envelope.json`, and each file under the name of its artifact. The artifact SHALL have no `content` in the envelope. A text MAY lie in that folder too. The kernel SHALL store each file byte for byte under its digest, as a revision with its media type.

#### Scenario: A step hands over a picture
- **WHEN** a step returns a folder with `envelope.json` and `chart.png`, and gives `chart.png` as `image/png`
- **THEN** `loom artifact list --run <run>` shows `chart.png` with `image/png`, and `loom artifact show <run>/chart.png` prints the bytes that the step wrote

#### Scenario: The content stands in the envelope
- **WHEN** the envelope holds `chart.png` with a `content`
- **THEN** the launch fails, and the reason names the step, the thing and its media type

#### Scenario: The file is not there
- **WHEN** the envelope names `chart.png`, and the folder does not hold it
- **THEN** the launch fails, and the reason names `chart.png`

#### Scenario: A link in the folder is not followed
- **WHEN** `chart.png`, or a folder on the way to it, is a link
- **THEN** the launch fails, and nothing of what the link leads to is stored

### Requirement: A step gets a file as a file

The function `run` of a step that takes a file SHALL get a second argument, `files`, a folder with the files that the step takes. In the bundle, the thing SHALL stand where it stands as a text, with its media type, its `digest` and its `path` in that folder, and with no `content`. The path SHALL be `steps/<step>/<name>` for a thing of a step, and `memory/<memory>` for a memory. A file that is not there yet SHALL be left out.

#### Scenario: The next step reads the picture
- **WHEN** the step `look` takes `chart.png` of the step `draw`
- **THEN** its folder holds `steps/draw/chart.png` with the bytes that `draw` wrote, and `files.draw` in its bundle names that path

#### Scenario: A step with files and texts
- **WHEN** a step takes `chart.png` and `note.md` of one step
- **THEN** the bundle holds the text of `note.md`, and the path of `chart.png`

### Requirement: A run starts on a file

A memory of a workflow MAY declare a `media_type`, which MAY be a pattern. A start SHALL refuse a revision with another media type, name both, and create no run. A memory with no media type SHALL take text only. A step SHALL write through a memory only what the memory takes.

#### Scenario: A run starts on a PDF
- **WHEN** a memory declares `application/pdf`, and a person starts a run on a project artifact that is a PDF
- **THEN** the run is created, and a step that takes the memory reads the PDF as a file, byte for byte

#### Scenario: A text for a memory of PDFs is refused
- **WHEN** a person starts that workflow on a project artifact with the media type `text/markdown`
- **THEN** the command fails, names `text/markdown` and `application/pdf`, and no run is created

### Requirement: A file passes through every kind of step

A `workflow` step SHALL hand over a file that its inner run delivered, and with `each` one file for each item. A memory of the inner workflow SHALL take everything that the memory of the outer one, which it is bound to, may hold. One with `write` SHALL also write nothing that the outer one does not take. `loom check` SHALL refuse a workflow step that uses a file as the question, the prompt or the list of its inner runs, and one that gives a thing as text which the inner workflow gives as a file.

#### Scenario: A picture comes out of an inner run
- **WHEN** a workflow step gives `chart.png/*` with `each`, and each inner run delivers a `chart.png`
- **THEN** a later step gets one file for each item, with the bytes of its run

#### Scenario: An inner workflow could write another kind
- **WHEN** the outer memory takes `application/pdf`, and the inner memory that is bound to it takes `*/*` and has `write`
- **THEN** `loom check` exits non-zero, and names the step and the memory

### Requirement: A file has a limit

A file that a step hands over, or that a run starts on, SHALL have at most 100 MB (100,000,000 bytes), or as many megabytes as `LOOM_MAX_FILE_MB` says. A larger one that is handed over SHALL end the step as `invalid` at once, with no second launch, and nothing of the launch SHALL be stored. A start on a larger one SHALL be refused. The reason SHALL name the file and the limit. A file that came in SHALL stay in the run, whatever the limit is later.

#### Scenario: A step hands over a file that is too large
- **WHEN** a step hands over `chart.png` with 100,000,001 bytes
- **THEN** the step ends as `invalid` after one launch, and `loom status <run>` names `chart.png` and the limit

#### Scenario: A person allows larger files
- **WHEN** `LOOM_MAX_FILE_MB` is 150, and a step hands over the same file
- **THEN** the run goes on

#### Scenario: The limit is lower when the run goes on
- **WHEN** a run with a file of 120 MB waits at a gate, and `loom serve` starts again without `LOOM_MAX_FILE_MB`
- **THEN** the next step gets the file

### Requirement: No content of a file stands in a text

The content of a file SHALL NOT stand in the bundle, in the envelope, in the journal or in an error.

#### Scenario: The journal of a run with a picture
- **WHEN** a run hands a picture from one step to another
- **THEN** its journal holds the digest and the path of the picture, and none of its bytes
