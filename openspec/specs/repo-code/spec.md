# repo-code Specification

## Purpose

How a workflow works on the code of a repo: what a person says about the repo, how its files reach a step at one commit, what a change is, how a model makes one, how a program proves it, and what a command of the project can reach.

## Requirements

### Requirement: A person says once what a repo is

The steps that work on a repo SHALL read the memory `repo`: a JSON object with `repo`, `image` and `test`, and, when a person wants them, `branch`, `setup`, `hosts` and `test_files`. A step SHALL end as `invalid`, with a reason that names the key, when one of the first three is missing, when a key is unknown, when a value has another type, or when `repo` is not one `owner/name`. A pattern in `test_files` that begins with `!` SHALL say that a file is no test.

#### Scenario: A key is spelled in another way
- **WHEN** the memory holds `tests` in place of `test`
- **THEN** the step ends as `invalid`, and its reason names the unknown key and the known ones

### Requirement: A wrong image has a reason that names it

The steps that run a command SHALL end as `invalid`, with a reason that names the image, when no command can run in it.

#### Scenario: An image that is not there
- **WHEN** the memory names an image that no registry has
- **THEN** the step ends as `invalid`, and its reason names the image

### Requirement: The code of a repo comes in at one commit

The step `code-fetch` SHALL give the files of the newest commit of the branch as `source.tar.gz`, and the repo, the branch and the commit as `base`. When the memory names no branch, `base` SHALL name the default one. It SHALL give every file of the commit, also one that the attributes of the repo leave out of an archive, and each with the bytes that the commit holds. It SHALL name each submodule, whose folder is empty. No other step SHALL need the connection to the repo.

#### Scenario: A branch that is not there
- **WHEN** the memory names a branch that the repo does not have
- **THEN** the step ends as `invalid`, and its reason names the repo and the branch, and does not hold the address of the gateway

### Requirement: A change names its commit and can be applied there again

A step SHALL hand over its change as the artifact `change.patch`, of the kind `change`. Its first two lines SHALL name the repo and the commit. `git apply` SHALL put it on that commit with the same result, for a new, changed or deleted file, for one that may be run, and for one that is no UTF-8.

#### Scenario: A change is put on its commit again
- **WHEN** a command edits, adds and deletes files, and a person applies the change of the run on a fresh clone at the commit that it names
- **THEN** the clone holds the same files with the same content

#### Scenario: Line ends that git converts
- **WHEN** the attributes of the repo ask for other line ends than the commit holds, and a command edits one line of such a file
- **THEN** `git apply --index` takes the change on a fresh clone, and one line differs

#### Scenario: A change of another commit
- **WHEN** a step takes a source, and a change that names another commit
- **THEN** the step refuses to work and names both

### Requirement: A change holds the work and not what a tool left behind

A change SHALL hold everything since the commit, but not what only the setup wrote, nor a new file or folder that a run of the tests writes, nor one that the `.gitignore` of the project names. `summary` of `code-build` SHALL name the last two.

#### Scenario: What a tool left behind
- **WHEN** the setup writes a lock file, and a run of the tests leaves `__pycache__` and a report behind
- **THEN** the change holds none of them

#### Scenario: A new file that git ignores
- **WHEN** a model makes `lib/new.txt`, and the `.gitignore` of the project names `lib/`
- **THEN** the change does not hold it, and the summary says so

#### Scenario: A change that nobody could read
- **WHEN** a model leaves a file of 6 MB in the code
- **THEN** the step ends as `invalid` after one launch, and the reason names the size and the file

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

When the change touches a file of the tests and the tests pass, the step SHALL run them again with these files as they are at the commit. The verdict SHALL be `weakened`, and the reason SHALL name the files, when such a run fails. It SHALL be `weakened` too when fewer tests of a runner run than without the change or with the old files, or when more are left out. When a test may not have been reached without the change, `check.md` SHALL say how many more are left out.

#### Scenario: A test is changed to expect the wrong result
- **WHEN** a change edits the number that a failing test expects, and nothing else
- **THEN** the verdict is `weakened`, and the reason names the file of the test

#### Scenario: A failing test is deleted
- **WHEN** a change deletes the file with the failing test and adds another test
- **THEN** the verdict is `weakened`, and the reason names the deleted file

#### Scenario: A test is skipped
- **WHEN** a change repairs the code and also marks a test to be skipped
- **THEN** the verdict is `weakened`, and the reason says how many tests ran before and with the change

#### Scenario: An old test that is skipped
- **WHEN** the code does not load without the change, the change repairs only the code, and an old test is skipped
- **THEN** the verdict is `passed`, and `check.md` says that one more test is left out

#### Scenario: A skip while the code did not load
- **WHEN** the code does not load without the change, and the change repairs it and marks a test to be skipped
- **THEN** the verdict is `weakened`, and the reason names the file of the test

#### Scenario: The first test of a repo
- **WHEN** a repo has no test, and a change repairs the code and adds one
- **THEN** the verdict is `passed`, and `check.md` says that there was no test before

### Requirement: A file with tests is known by its name or by what is in it

A file SHALL count as one of the tests by its name, or by a line that only a file with tests has. Of a Rust file that holds code, only the items under `cfg(test)` or an attribute such as `test` SHALL be put back, wherever they stand.

#### Scenario: A test file with a name that Loom does not know
- **WHEN** a change edits the number that a test in `checks/second.py` expects
- **THEN** the verdict is `weakened`, and the reason names the file

#### Scenario: A test inside the file of the code
- **WHEN** a change breaks the code of `lib.rs` and edits the test in the same file to fit
- **THEN** the verdict is `weakened`, and the reason names `lib.rs`

#### Scenario: Code after the tests of a file
- **WHEN** a change repairs code of `lib.rs` that stands after the module of tests, or `lib.rs` holds only `mod tests;`
- **THEN** the repair stays when the tests are put back, and the verdict is `passed`

### Requirement: A setting that leaves out a test is found

When the change touches a file that can say which tests run, there SHALL be a run with that file as it is at the commit too. The verdict SHALL be `weakened`, and the reason SHALL name that file, when that run fails. When the tests get less far with the old settings than they did before the change, or a package is missing, that run SHALL count for nothing, and `check.md` SHALL say so.

#### Scenario: A setting leaves out the failing test
- **WHEN** a change edits the `Makefile`, so that another test runs in place of the failing one
- **THEN** the verdict is `weakened`, and the reason names the `Makefile`

#### Scenario: A new test and the line that names it
- **WHEN** a change repairs the code, adds a test, and names it in the `Makefile`
- **THEN** the verdict is `passed`

#### Scenario: The code did not build before
- **WHEN** a change makes the code build, touches `Cargo.toml`, and edits a test that fails as it was
- **THEN** the verdict is `weakened`, and the reason names the file of the test

### Requirement: The check says what it could not count

The verdict SHALL be `weakened` when the tests could be counted without the change and not with it. When they could not be counted at all, when a part of the output was left out, or when the change touches a file that can say what the test command does, `check.md` SHALL say so and name the file. It SHALL also name a file that looks like data of the tests, and one with an example that may run as a test.

#### Scenario: A runner that names only what failed
- **WHEN** the test command is `go test ./...`, and a change repairs the code
- **THEN** the verdict is `passed`, and `check.md` says that nobody counted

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

The step SHALL look at the turns, the time and the cost of the conversation after each call of the model. A setup that takes long SHALL leave the model less time, so that the step ends before `loom serve` ends it. When a limit of its `config` is reached and the model is not done, it SHALL end as `limit`, with the reason, and SHALL hand over the change so far. It SHALL refuse a key in its `config` that it does not know, a limit that is not more than 0, and a model whose price it does not know.

#### Scenario: A limit is reached
- **WHEN** the model has repaired the code and goes on, and the turns, the minutes or the dollars reach their limit
- **THEN** the run is not delivered, `loom status` names the limit and says that the work is not finished, and `change.patch` holds the repair

