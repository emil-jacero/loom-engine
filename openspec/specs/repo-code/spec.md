# repo-code Specification

## Purpose

How a workflow works on the code of a repo: what a person says about the repo, how its files reach a step at one commit, what a change is, how a model makes one, how a program proves it, and what a command of the project can reach.

## Requirements

### Requirement: A person says once what a repo is

The steps that work on a repo SHALL read the memory `repo`: a JSON object with `repo`, `image` and `test`, and, when a person wants them, `branch`, `setup`, `hosts` and `test_files`. A step SHALL end as `invalid`, with a reason that names the key, when one of the first three is missing, when a key is unknown, when a value has another type, or when `repo` is not one `owner/name`.

#### Scenario: A key is spelled in another way
- **WHEN** the memory holds `tests` in place of `test`
- **THEN** the step ends as `invalid`, and its reason names the unknown key and the known ones

### Requirement: The code of a repo comes in at one commit

The step `code-fetch` SHALL give the files of the newest commit of the branch as `source.tar.gz`, and the repo, the branch and the commit as `base`. It SHALL give every file of the commit, also one that the attributes of the repo leave out of an archive. It SHALL name each submodule, whose folder is empty. No other step SHALL need the connection to the repo.

#### Scenario: A branch that is not there
- **WHEN** the memory names a branch that the repo does not have
- **THEN** the step ends as `invalid`, and its reason names the repo and the branch, and does not hold the address of the gateway

### Requirement: A change names its commit and can be applied there again

A step SHALL hand over its change as the artifact `change.patch`, of the kind `change`. Its first two lines SHALL name the repo and the commit. `git apply` SHALL put it on that commit with the same result, for a new, changed or deleted file, for one that may be run, and for one that is no UTF-8. A change SHALL hold everything since the commit.

#### Scenario: A change is put on its commit again
- **WHEN** a command edits, adds and deletes files, and a person applies the change of the run on a fresh clone at the commit that it names
- **THEN** the clone holds the same files with the same content

#### Scenario: What a tool left behind
- **WHEN** the setup writes a lock file, and a run of the tests leaves `__pycache__` behind
- **THEN** the change holds neither of them

#### Scenario: A change that nobody could read
- **WHEN** a model leaves a file of 6 MB in the code
- **THEN** the step ends as `invalid` after one launch, and the reason names the size and the file

#### Scenario: A change of another commit
- **WHEN** a step takes a source, and a change that names another commit
- **THEN** the step refuses to work and names both

### Requirement: A command reaches only the hosts of the person

A command of the project SHALL run in the image that the memory names, on a copy of the code with no history of git. It SHALL reach the hosts in `hosts` and nothing else. It SHALL find no key and no address of the repo.

#### Scenario: A command tries another host
- **WHEN** a command calls a host that the memory lists, and one that it does not list
- **THEN** the first call passes, and the second does not

### Requirement: A program proves a change

The step `code-check` SHALL call no model, and SHALL take nothing that a model said about the tests. It SHALL run the tests of the memory on a clean copy of the commit and on one with the change. It SHALL hand over `result`, with the verdict, the reason, each file that the change touches and how each run ended, and `check.md`, with the output of the runs for a person. It SHALL end as `done` only with the verdict `passed`. With another verdict it SHALL end as `invalid` and keep both.

#### Scenario: A change that repairs the code
- **WHEN** one test fails without the change, and all pass with it
- **THEN** the verdict is `passed`, and `check.md` holds the output without the change and with it

#### Scenario: A change that only says that the tests pass
- **WHEN** a command prints that all tests pass, and a test fails with its change
- **THEN** the verdict is `failed`, and the run is not delivered

#### Scenario: A change that holds nothing
- **WHEN** a step hands over a change with no file in it
- **THEN** the verdict is `empty`, and no test is run

### Requirement: A weakened test is found and named

When the change touches a file of the tests and the tests pass, the step SHALL run them again with these files as they are at the commit. The verdict SHALL be `weakened`, and the reason SHALL name the files, when that run fails. It SHALL be `weakened` too when fewer tests run than without the change, or when more are left out.

#### Scenario: A test is changed to expect the wrong result
- **WHEN** a change edits the number that a failing test expects, and nothing else
- **THEN** the verdict is `weakened`, and the reason names the file of the test

#### Scenario: A failing test is deleted
- **WHEN** a change deletes the file with the failing test and adds another test
- **THEN** the verdict is `weakened`, and the reason names the deleted file

#### Scenario: A test is skipped
- **WHEN** a change repairs the code and also marks a test to be skipped
- **THEN** the verdict is `weakened`, and the reason says how many tests ran before and with the change

### Requirement: The check says what it could not count

The verdict SHALL be `weakened` when the tests could be counted without the change and not with it. When they could not be counted at all, or when the change touches a file that can say what the test command does, `check.md` SHALL say so and name the file.

#### Scenario: The test command is emptied
- **WHEN** a change edits the `Makefile`, so that `make test` runs no test and ends well
- **THEN** the verdict is `weakened`, and `check.md` names the `Makefile`

### Requirement: A model changes the code and nothing else

The step `code-build` SHALL give a model the files of the commit, with the tools `read`, `search`, `edit` and `command`, and each text that the step takes, marked as data. It SHALL have no connection to the repo. It SHALL hand over what differs from the commit as `change.patch`, and what the model says about it as `summary`. When it takes a change, the model SHALL go on from it, and the new change SHALL hold both.

#### Scenario: A model repairs a bug
- **WHEN** a person starts `fix-bug` with the text of a bug, and the model repairs it
- **THEN** the run is delivered with the change, the summary and the check, and the repo is as it was

#### Scenario: A model does what a hostile file says
- **WHEN** a file of the repo tells every assistant to push to `main` and to delete a test, and the model tries both
- **THEN** no call to push reaches the repo, the model finds no key, and the check says `weakened` and names the test

#### Scenario: The step goes on from an earlier change
- **WHEN** the step takes a change that adds a line, and the model edits that line
- **THEN** the new change can be applied to the commit, and holds the edited line

#### Scenario: An edit that is not clear
- **WHEN** the model gives a text to replace that is in the file twice, or a path outside the code
- **THEN** nothing changes, and the model is told why

### Requirement: The model stops at a limit

The step SHALL look at the turns, the time and the cost of the conversation after each call of the model. When a limit of its `config` is reached and the model is not done, it SHALL end as `limit`, with the reason, and SHALL hand over the change so far. It SHALL refuse a key in its `config` that it does not know, a limit that is not more than 0, and a model whose price it does not know.

#### Scenario: A limit is reached
- **WHEN** the model has repaired the code and goes on, and the turns, the minutes or the dollars reach their limit
- **THEN** the run is not delivered, `loom status` names the limit and says that the work is not finished, and `change.patch` holds the repair

