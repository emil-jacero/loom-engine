# repo-code Specification

## Purpose

How a workflow works on the code of a repo: what a person says about the repo, how its files reach a step at one commit, what a change is, and what a command of the project can reach.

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

#### Scenario: A change of another commit
- **WHEN** a step takes a source, and a change that names another commit
- **THEN** the step refuses to work and names both

### Requirement: A command reaches only the hosts of the person

A command of the project SHALL run in the image that the memory names, on a copy of the code with no history of git. It SHALL reach the hosts in `hosts` and nothing else. It SHALL find no key and no address of the repo.

#### Scenario: A command tries another host
- **WHEN** a command calls a host that the memory lists, and one that it does not list
- **THEN** the first call passes, and the second does not
