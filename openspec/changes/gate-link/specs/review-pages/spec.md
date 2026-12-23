# Spec Delta

## MODIFIED Requirements

### Requirement: A person opens the page of a waiting gate

`loom open <run>` SHALL start the page that the waiting review gate names, with the artifact that the gate shows, and print the page's address. The kernel SHALL map the page's result to one of the gate's answers as the page says, and save that answer and every record of the result together, with the result's text as the answer's comment. A page that is closed with no decision MUST store nothing.

#### Scenario: An approve on the page moves the run on
- **WHEN** a run waits at a review gate whose page maps `approve` to the answer `approve`, a person runs `loom open <run>`, and the page hands in the result `approve`
- **THEN** the command prints the page's address and the run's new status and state, and the run is no longer waiting at that gate

#### Scenario: Feedback on the page gives the mapped answer and stores the comments
- **WHEN** the page of a review gate maps `feedback` to the answer `revise`, and it hands in the result `feedback` with two comments on passages of the artifact that the gate shows
- **THEN** `loom feedback list <run>` shows a record of kind `answer` with the value `revise`, and the two comments on that artifact

#### Scenario: The text of the page is the answer's comment
- **WHEN** a page hands in a result with a text
- **THEN** `loom feedback list <run>` shows the record of kind `answer` with that text

#### Scenario: An answer from a page records its method
- **WHEN** a gate is answered through `loom open`
- **THEN** the journal record of that answer names the method `annotate`

#### Scenario: A page that is closed with no decision stores nothing
- **WHEN** a page hands in the result `none`
- **THEN** the command says that no answer was given, the run still waits at the gate, and `loom feedback list <run>` shows no new record

#### Scenario: A run that is not waiting is refused
- **WHEN** a person runs `loom open` on a run that is delivered
- **THEN** the command fails, says that the run is not waiting for an answer, and starts no page

#### Scenario: A gate with no page is refused
- **WHEN** a run waits at a choice gate, or at a review gate that names no page, and a person runs `loom open <run>`
- **THEN** the command fails, says that the gate has no page, and starts no page

#### Scenario: An input that no step delivered is refused
- **WHEN** a review gate with a page shows `plan.md`, and no step of the run delivered an artifact of that name
- **THEN** the command fails, names the artifact, and starts no page

#### Scenario: A module that is not there is refused
- **WHEN** the page of a gate names a module that is no longer at its pinned path
- **THEN** the command fails, names the module, and the run still waits

### Requirement: A page ends with its command

The kernel SHALL stop a page when its result is saved, and when the command or the viewer that opened it ends. A command that is interrupted MUST store nothing.

#### Scenario: An interrupted command stores nothing
- **WHEN** a person interrupts `loom open` before the page hands in a result
- **THEN** the page is stopped, the run still waits at the gate, and `loom feedback list <run>` shows no new record

#### Scenario: A page that the viewer opened ends with the viewer
- **WHEN** the viewer opened the page of a waiting gate, and `loom view` stops before the page hands in a result
- **THEN** the page is stopped, the run still waits at the gate, and `loom feedback list <run>` shows no new record

### Requirement: The kernel starts a page through Dagger

The kernel SHALL start a page as the `annotate` function (or declared `function`) of the resolved module that the page of a review gate, or the method of an artifact, names, hand it the artifact as a file, and take its result through a local listener. The standalone test module `test/modules/stub-page` SHALL implement this contract with no external page program.

#### Scenario: A page function of a module returns its result
- **WHEN** a manifest review gate names `test/modules/stub-page` as its page, a person runs `loom open <run>`, and the stand-in page sends its canned result
- **THEN** the run moves on, `loom feedback list <run>` shows the records of the canned result, and the page's address no longer answers
