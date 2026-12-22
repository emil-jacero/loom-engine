# Loom reads a git commit with the git program

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `outside-kinds`, the second change of milestone 4 in `docs/roadmap.md`. The change `outside-kinds` builds it.

**Context.** A git commit is a pointer: Loom keeps the repository and the commit id, and reads the commit from the repository when a person shows it. Until now Loom needed Go, Dagger and Docker, and never called git. A person can add a commit of a private repository, with the login that git already has. Principle 10 asks for the Go standard library, SQLite and subprocesses. A check on 2026-12-22 read one commit by its full id from GitHub and from GitLab in under a second, with about 100 kB on disk. The decision binds the kernel and what a person installs. The drivers, in order, are: private repositories work with no login handed over, no large dependency, and no engine that must run.

## Decided

1. **The kernel calls the `git` program as a subprocess** to turn a name into a commit id and to read a commit.
2. **Loom needs git only for this storage kind.** Without git, an add or a show of a commit fails and says that git is missing. Everything else works.

## Considered

- **Dagger,** which Loom needs anyway and which read the same commit in 1.3 seconds. Rejected: the engine must run for each add and each show, and the login must be handed to it.
- **A git library in Go.** Rejected: it is a large new dependency, and it does not use the login helpers that git uses.

## Consequences

- Good: the login helpers, the ssh keys and the settings of a person work as they are.
- Good: no line is added to `go.mod`.
- Bad: git is one more program that Loom needs, and its version differs from computer to computer.
- Bad: git can run other programs, so Loom allows it only the transports https, http, ssh and file, and never lets it ask a question.
- Confirmation: the integration tests of the storage kind git run the real program on a repository in a temporary folder.

## Review when

Loom runs where no git is installed, or the gateway of milestone 5 takes over the calls to the outside.
