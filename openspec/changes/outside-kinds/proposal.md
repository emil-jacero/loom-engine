# Proposal: outside-kinds

## Why

A person can add only a local file as an artifact. A web page, a commit of a git repository or a chart in a registry must first be saved by hand, and the revision then says nothing of where it came from. Milestone 4 of `docs/roadmap.md` lets a run start on a thing from outside Loom. This change is its second part: Loom takes in the thing and records where it came from. The third change lets a run read a pointer.

## User stories

- As the owner, I want to add a web page as an artifact, so that I keep what the page said on the day that I read it.
- As the owner, I want to point at a git commit or an OCI artifact, so that Loom names exactly one state of it without a copy.
- As the owner, I want to see the record of a pointer, so that I can check what it names.
- As the owner, I want private places to work with the logins that my tools hold, so that I give Loom no secret.

## What Changes

- `loom artifact add` takes a source in place of a file. The start of the source says the kind: `https://` or `http://` is a web page, `git+https://`, `git+http://`, `git+ssh://` or `git+file://` a git commit, and `oci://` an OCI artifact. Any other text is a local file.
- A web page becomes a capture: Loom stores a copy of what the server sent.
- A git commit and an OCI artifact become pointers: Loom keeps the place and the content id, and no content.
- `loom artifact show` prints the record of a pointer, the commit object or the manifest, and checks it against the content id.
- Every revision has the fact `loom.storage_kind`. A pointer has `loom.place`, and a pointer and a capture have `loom.source`.
- Private repositories and registries work with the logins that git, docker and podman hold. Loom stores no login and refuses a source with a password in it.
- A start of a run and `loom artifact edit` refuse a pointer for now. A snapshot lists a pointer and holds no file for it.
- An address with a broken percent form and the revision 0, such as `loom:no%zz@0`, is refused as broken and no longer as a missing revision.
- Principle 9 says that a pointer keeps no content in Loom.

One thing that works today changes: a local path that starts with one of these forms, such as `oci://x`, is now a source. `./` in front of it names the file.

Out of scope:

- A run that reads a pointer, and the files of a commit or of an artifact. That is the third change.
- A step that returns a capture or a pointer. That is the fourth change.
- The storage kinds S3 and web server, which the roadmap puts later.
- A login for a web page.

## Capabilities

### New Capabilities

- `storage-kinds`: the sources outside Loom, what Loom keeps of each, how it reads a pointer back, and the logins.

### Modified Capabilities

- `artifact-revisions`: a revision can be a pointer, the kernel sets three more facts, and the commands and the start of a run say what they do with a source and with a pointer.
- `snapshots`: a pointer is listed with its storage kind and has no file in the folder.
- `lesson-distilling`: the recall workflow skips a pointer when it looks for the highest number of a lesson.

## Impact

- Code: `internal/kernel` (new files for the source, the storage kinds and the web reader, and changes in the address, the store and the snapshot), `cmd/loom/artifact.go`, the start of a run in `cmd/loom/main.go`, and `workflows/recall/modules/distill`.
- Public contracts: the argument and the output of `loom artifact add`, three new facts of the kernel, and a new optional field in the frozen file. The schema of the store does not change.
- Dependencies: `oras.land/oras-go/v2` v2.7.1, with an ADR. The `git` program, only for git commits, with an ADR.
- Docs: `docs/reference.md`, `docs/principles.md`, `README.md`, `docs/program-design.md`, `docs/roadmap.md`, `docs/milestones/4-artifacts/`, `GLOSSARY.md` and three new ADRs.
