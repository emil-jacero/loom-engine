# artifact-revisions

## ADDED Requirements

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
- **WHEN** a run with a question and a prompt launches a step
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

## MODIFIED Requirements

### Requirement: A person lists the artifacts of a run

`loom artifact list --run <run>` SHALL print one line for each revision that the run took in at its start, the question, the prompt and the snapshot before the memories, and then one line for each revision that a step of it wrote, in the order of the writes. Each line SHALL hold the address, the number, the word `in` or `out`, the step or a hyphen for a line of `in`, and the media type. It MUST fail for a run that does not exist, and for a name beside `--run`. A run with no such revision SHALL get the line `no artifact`.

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
- **WHEN** a run was made before Loom kept the question as an artifact, it took in no memory, and no step of it returned an artifact
- **THEN** the command says that the run has no artifact

#### Scenario: The question and the prompt stand first
- **WHEN** a person starts a run with the question `Is the sky blue?`, a prompt and revision 2 of the project artifact `team-lessons`
- **THEN** the list starts with the lines of `loom:<run>/question`, `loom:<run>/prompt` and `loom:team-lessons`, in this order, each with the word `in` and a hyphen for the step
