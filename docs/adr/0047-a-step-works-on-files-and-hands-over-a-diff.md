# A step works on files, and hands over a diff

Status: decided by the agent, 2026-12-24, in the Towpath thread `repo-work`, which builds it.

**Context.** A step with a model shall change the code of a repo. The text of a bug and the files of the repo may hold orders for the model. The decision binds every step that works on code, and the workflows that put a change into a repo. The drivers, in order: a model cannot push, a change can be proved later by a program that trusts nobody, and a person can read it.

## Decided

1. **One step fetches the code,** `modules/code-fetch`. It calls no model, and only it has a connection to the repo. The steps after it get the files, so no text in them can make a step push.
2. **The files travel as `source.tar.gz`** of one commit, made by `git archive`, which writes the id of the commit into it.
3. **A change is a text,** `change.patch`, as `git diff --binary` writes it, with two lines in front that name the repo and the commit. It is the whole change since the commit.
4. **The history lies outside the reach of a command.** The project's commands run in the image of the person, on a folder with no `.git`. A container of Loom compares that folder with the commit.
5. **The files that the setup wrote are left out,** unless somebody changed them afterwards.
6. **The shared code is a Python package,** `modules/code`, as for the roles (ADR 0015).

## Considered

- **Each step clones the repo.** Rejected: the step with the model would hold an address with which it can read the repo, and the branch can move between two steps.
- **A git bundle with commits.** Rejected: a person cannot read it, and a hook or a setting in a git folder is a program that somebody runs later.
- **The changed files as they are.** Rejected: a deleted file has no form there, and a person sees no difference.

## Consequences

- Good: `git apply` is all that a person or a program needs.
- Good: the change goes through the store of artifacts like any text, with revisions and a kind.
- Bad: a repo over 100 MB as an archive needs `LOOM_MAX_FILE_MB`.
- Bad: a command that asks git for the version of the project finds no history.
- Bad: submodules and files of git LFS are not there.
- Confirmation: `cmd/loom/code_integration_test.go`.
