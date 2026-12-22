# The storage kinds are built into Loom behind one interface

Status: decided by the owner, 2026-12-22, in the Idea phase of the change `outside-kinds`, the second change of milestone 4 in `docs/roadmap.md`. The change `outside-kinds` builds it.

**Context.** Until now every revision was a file in Loom's own store. Milestone 4 adds pointers: revisions whose content stays in a git repository or in an OCI registry. Loom must turn a name, such as a branch or a tag, into a content id, and read the record of a content id back. On 2026-12-21 the owner put off the interface of the storage kinds to the change that builds the first pointer, because a kind that only keeps bytes in a folder would shape an interface that a host that can fail would then reshape. The roadmap names two more kinds for later, S3 and a web server. A person can add things from private places with the logins of their own tools. The decision binds the kernel, the artifact commands and every later storage kind. The drivers, in order, are: a login goes to as few places as possible, a person adds and shows an artifact with nothing else running, and a later kind changes one part.

## Decided

1. **Each storage kind is Go code inside the `loom` program.**
2. **All storage kinds stand behind one interface of the kernel with two calls.** The first turns a source into a place, a content id and a media type. The second reads the record of a content id at a place. The storage kind checks the record against the content id.
3. **The interface is internal.** It is no public contract, and a later change may change it.

## Considered

- **A Dagger module for each storage kind,** as the steps of a workflow are. Rejected: each add and each show would start the Dagger engine, the logins of a person would have to be handed into a container, and the interface would be a public contract from the first day. Its strong side is that anyone could add a kind without a change of Loom, and nobody has asked for one.

## Consequences

- Good: an add and a show need no running engine.
- Good: a login is read by `loom` itself or by git, and is handed to no container.
- Good: the kernel reads every pointer in one way, and a later kind is one more implementation.
- Bad: a new kind needs a change of Loom.
- Bad: the libraries and programs that a kind needs become needs of Loom.
- Confirmation: the scenarios of the storage kinds in the spec of the change are tests at this interface.

## Review when

Someone other than the authors of Loom needs a storage kind of their own, or the gateway of milestone 5 takes over the calls to the outside.
