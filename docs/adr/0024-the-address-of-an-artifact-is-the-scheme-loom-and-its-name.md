# The address of an artifact is the scheme loom and its name

Status: decided by the owner, 2026-12-21, in the Idea phase of the change `artifact-model`, the first change of milestone 4 in `docs/roadmap.md`. The change `artifact-model` builds it.

**Context.** Milestone 4 gives each artifact one address, the same for all its revisions. The design of the Integration Platform needs it so that a message can name an artifact with one link. Until now a text named an artifact by its plain name, which a reader cannot tell from a file path or from a word. The name of an artifact is already unique in the project (ADR 0011), and a project is the store on one machine. Loom has one user and no name for a project. Loom has no web server that stays up: each review page listens on a new port, and the planned viewer listens only while `loom view` runs. The decision binds the kernel, the commands of `loom`, and every later reader of an address, such as the declaration of a step and the Pane. The drivers, in order, are: an address never changes for an artifact, the first change adds no concept that has no user yet, and the form leaves room for an address across projects.

## Decided

1. **The address of an artifact is the scheme `loom`, a colon and the name of the artifact.** The project artifact `recall` has the address `loom:recall`. The report of the run `r-3fa91c` has the address `loom:r-3fa91c/report`.
2. **The address is the same for every revision.** A number after the address picks one revision, as it does after a name: `loom:recall@2`.
3. **An address names an artifact inside one project.** The project is the store at hand.

## Considered

- **The scheme, a project and the name,** such as `loom://advisories/recall`. Rejected for now: Loom has no name for a project, and the change would add one with one user and one project to test it on. The short form leaves room for it, and then means the project at hand.
- **A web link of a local server.** Rejected: the address breaks when the host or the port changes, and Loom has no server that stays up.

## Consequences

- Good: the address needs nothing new, because the name is already unique in the project.
- Good: a text that holds an address says by its form that it names an artifact, and not a file or a web page.
- Bad: with one project the address is the name with a prefix, so it adds little on the command line.
- Bad: a browser cannot open the address. The Pane must turn it into a link.
- Bad: two projects can hold the same address for two artifacts. An address that leaves its project needs the longer form.
- Confirmation: the scenarios of the address in the spec of the change are tests.

## Review when

Loom gets a name for a project, a second user, or a server that stays up.
