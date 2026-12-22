# Design: outside-kinds

## Context

See `proposal.md` for why. The facts this design rests on:

- A revision is one row of the table `revisions`, and each fact that a person or a step set is one row of the table `facts` (`internal/kernel/sqlite.go`). The facts of the kernel are read from the fields of the revision. A name that starts with `loom.` is refused for a person and for a step, so the kernel can keep facts of its own in that table.
- Four readers open the file of a revision by its digest: `loom artifact show`, `loom artifact edit`, the start of a run, and the snapshot folder. The step `distill` of the recall workflow opens the file of each listed revision in that folder.
- Git reads one commit by its full id from GitHub and GitLab in under a second, also when it is no head of a branch. A short id is refused by the server (`evidence/01-read-outside/README.md`).
- With a list of allowed transports git starts no other program. `git ls-remote` exits 0 with no output for a name that does not exist. A commit id equals the hash of the record, for SHA-1 and for SHA-256 repositories (`evidence/05-git-safety/README.md`).
- The login client of oras-go reads a login of docker and, when it is told the file, one of podman. It reads a manifest whose reply has no length, which the manifest call of the library does not (`evidence/06-oras-podman/README.md`, `evidence/04-oras-login/README.md`).
- Three libraries for a registry were checked (`evidence/02-oci-library/README.md`).

The design was held against the ten rules of `docs/principles.md`. Rule 9 gets a sentence on pointers, which the owner decided. Rule 10 asks for a reason for a new dependency: two ADRs give it, for oras-go and for git. The other eight hold: the change adds no state outside the store, no step, no model call and no name of a workflow in the kernel.

## Goals / Non-Goals

**Goals:**

- Every reader of a revision either handles a pointer or refuses it with a message that says why.
- One interface for the storage kinds, so that a later kind changes one part.
- A login is in no row of the store and in no message.
- The schema of the store does not change.

**Non-Goals:**

- No run reads a pointer, and no command prints a file of a commit.
- No cache of a record: a show reads the place each time.
- No storage kind of a workflow or of a third party.

## Decisions

The decisions of this change, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- [The digest of a revision has three forms: a plain SHA-256, a commit id, and an OCI digest with `sha256:` in front.] → A reader looks at the storage kind first. A reader that does not finds no file and fails loudly.
- [A web address can hold a secret in its query, such as a signed link. Loom keeps the source for good.] → Loom cannot tell such a part from any other. `docs/reference.md` warns of it.
- [A fetch with git runs a program with the settings of the person.] → Only four transports are allowed, git gets no terminal and asks no question, and the fetch goes into a temporary folder that is removed.
- [An ssh key with a passphrase and no agent fails in place of asking.] → The message shows what git said.
- [oras-go had 16 security advisories between June and December 2026.] → Version 2.7.1 has none open. Only one file imports it.
- [A registry names the address that gives the token, and the login goes there.] → Every client of a registry works this way. Loom sends no login to a registry that the person did not name.

## Migration Plan

Nothing to do. The schema does not change. A revision that was written before has no row for a storage kind, and Loom reads that as `file`. An older `loom` on a store with a pointer lists it, shows its new facts as facts of a person, and fails on its content with a missing file.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Source text | The function of the kernel that reads a source, and the function that reads an address, in unit tests | Each form of a source, each refused form, a login in a source, and the broken percent form | That the add command calls it | None |
| Storage kind git | The interface of the storage kinds, with the real git program, in integration tests | A branch and a tag that become a commit id, a record that equals the id, a name or a place that is gone, and a transport that is not allowed | A login at a real host | A git repository in a temporary folder stands in for the host |
| Storage kind OCI | The interface of the storage kinds, against a registry inside the test | A tag that becomes a digest, bytes that do not match, the logins of docker and podman, and a reply with no length | The quirks of real registries, which `evidence/01-read-outside` covered once on four of them | A registry in the test process stands in for the real one |
| Web reader | The function that reads a web address, against a web server inside the test | The bytes, the media type, an answer that is no success, and the limits | The real web | A web server in the test process stands in for the web |
| Revision store | The methods of the SQLite store, on a real SQLite file in a temporary folder | That a revision lands with its storage kind, its place and its source in one transaction, and that a store from before this change keeps every revision | The output that a person sees | The real SQLite file |
| Artifact commands | The command entry of `loom` in `cmd/loom`, with a real store and a temporary `LOOM_HOME` | The arguments, the printed lines, each refusal, a start and an edit that refuse a pointer, and the frozen file and the folder of a snapshot | Nothing of a model or of Dagger, which these commands do not reach | The stand-ins of the rows above |
| Distill step | The function of the recall module that finds the highest number of a lesson, in its Python unit tests | That a pointer is skipped, and that another missing file still fails | A run with a model | None |
| Docs and records | Not proven by a test | Nothing | No test reads the docs. Verify reads them against the Docs section of this design | None |

## Interface sheet

Settled at Program design.

### Source text

- `kernel.ParseSource(text string) (Source, error)` reads what a person typed. `Source` holds `Type` (`SourceFile`, `SourceWeb`, `SourceGit` or `SourceOCI`), `Text` (the text as typed), `Place` and `Ref`.
- The place of a git source is the address without `git+` and without the name. The name is the text after the last `@` of the path. The place of an OCI source is the registry and the repository. The name is a tag or a digest. A web page and a file have no name.
- It makes no call and reads no file.
- Errors: a source with a password, a user name in a web address, in a `git+https` or `git+http` source and in an OCI source, a git source with no name, a name that starts with a hyphen, an OCI source with no registry, repository, tag or digest, and a source of more than 1000 characters. No error prints the password or that user name.
- `kernel.ParseArtifactRef` keeps its form. An address with a broken percent form is refused before its number is read.

### Storage kind git

- `kernel.StorageKind` is the interface of both kinds:
  - `Resolve(ctx context.Context, src Source) (Pointer, error)` turns the name in a source into a `Pointer` with `Place`, `ContentID` and `MediaType`. It has read and checked the record when it returns.
  - `Read(ctx context.Context, place, contentID string) ([]byte, error)` returns the record, checked against the content id.
- `kernel.GitKind{MaxDownload, MaxMemory}` is the kind `git`. A field of zero means the limit of the spec: 100 MiB for what git writes to the disk in one read, and 1 GiB for the memory of git and the programs that it starts. The memory is read on Linux only. A name is looked up as a branch, then as a tag, then taken as a commit id when it has 40 or 64 hex digits. An annotated tag gives its commit.
- The media type is `text/x-git-commit`.
- Each call ends after `kernel.ReadTimeout` (60 seconds), and a record has at most `kernel.MaxRecord` (4 MiB).
- Errors: git is missing, the name does not exist at the place, a short commit id, the place cannot be read (with the line in which git or ssh says why, or else the line of git and the last one of ssh, in English, and no login in it), the download is too large, git uses too much memory, the record does not match, and the time is over.
- It hides the git program, its settings, the temporary repository and the hash of a commit.

### Storage kind OCI

- `kernel.OCIKind{}` is the kind `oci`, with the interface above. It reads the login files from the environment of the program.
- It looks for a login in the file of docker first (`DOCKER_CONFIG`, else `.docker` in the home folder), and then in the files of podman (`REGISTRY_AUTH_FILE`, else `containers/auth.json` in `XDG_RUNTIME_DIR` and in the config folder). In one file, the login that fits the most of the registry and the repository wins, as podman does, and a login for another path is never sent. A helper for the registry is asked alone, an empty entry that fits ends the search in that file, and `docker.io` comes before the older names of Docker Hub. It never writes one of them. It passes over a file that it cannot read, and names it when the registry then refuses the read.
- The place is the registry and the repository. A registry on `localhost`, `127.0.0.1` or `::1` is read with http, and every other one with https.
- The media type is the one that the registry names for the manifest, with no parameter, or `application/octet-stream` when it names none or a text that is no media type.
- Errors: the tag or the digest does not exist, a login is needed, the registry cannot be reached, the content does not match, the record is too large, and the time is over. Each names the place.
- It hides the library, the token exchange and the two names of Docker Hub.

### Web reader

- `kernel.WebReader{Timeout, MaxBytes}` has one method, `Read(ctx context.Context, address string) (content []byte, mediaType string, err error)`. A field of zero means the limit of the spec: 60 seconds and 100 MiB.
- Errors: the server cannot be reached, an answer that is no success (with its status), an answer with no content, more than ten redirects, too many bytes, and the time is over. Each names the address.
- It hides the redirects and how the limit is counted.

### Revision store

- `Revision` gains `StorageKind`, `Place` and `Source`. `StorageKind` is `file` when the store holds none. `Revision.IsPointer() bool` is true for `git` and `oci`.
- `AllFacts()` holds `loom.storage_kind` always, and `loom.place` and `loom.source` when they are set. `Facts` holds only what a person or a step set, as today.
- `AddPersonRevision(v Revision) (Revision, error)` takes the artifact, the digest, the media type, the why, the facts, the storage kind, the place and the source, and writes them in one transaction.
- Errors: an error of the database, passed on.
- It hides that the three values are rows of the table `facts`.

### Artifact commands

Every command exits 0 when it did what it says, and 1 with `loom: <message>` on standard error when it refuses or fails. The message has one line, and a second one only when it repeats the last line of ssh.

- `loom artifact add <name> <source> -m "<why>" [--fact <name>=<value>]... [--media-type <type>]`
  - Prints `<address>@<number>` for a local file. For a web page it adds a space and `capture`. For a pointer it adds the storage kind and the content id, such as `loom:tool@1 git 2024960b9aab31f0d08a189761301cacd76e3c5d`.
  - Refuses `--media-type` for a pointer.
  - When nothing changed, it says so and exits 0.
- `loom artifact show <name>[@<revision>]` prints the record of a pointer, and reads its place at each call.
- `loom artifact list <name>` prints the content id of a pointer in the column of the digest.
- `loom artifact facts <name>` prints the new facts among the others.
- `loom artifact edit` and `loom start` with `--memory` refuse a pointer, before an editor starts and before a run is created.
- A frozen file has the field `storage_kind` on a revision that is a pointer, and on no other. The snapshot folder holds no file for it.

### Distill step

- `highest(frozen, artifact, read_file, used)` keeps its form. It skips an entry with a `storage_kind`. Any other file that is missing still raises `OSError`.

## Libraries

Settled at Program design.

- go, `oras.land/oras-go/v2`, v2.7.1, new, `evidence/02-oci-library/oras-go/sheet.md`
- go, `github.com/opencontainers/go-digest`, v1.0.0, new, indirect: `oras-go` needs it (ADR 0027)
- go, `github.com/opencontainers/image-spec`, v1.1.1, new, indirect: `oras-go` needs it (ADR 0027)
- go, `golang.org/x/sync`, v0.25.0, new in `go.mod`, indirect: `oras-go` needs it (ADR 0027)

## Docs

Settled at Slices and tests.

### New

- A reader must learn the sources that `loom artifact add` takes, with an example of each: `docs/reference.md`.
- A reader must learn which facts a pointer and a capture have, and what `loom artifact show` prints for a pointer: `docs/reference.md`.
- A reader must learn which logins Loom uses, that it stores none, and that a secret in the query of a web address is kept with the source: `docs/reference.md`.
- A reader must learn the limits of a read from outside: `docs/reference.md`.
- A reader must learn that git is needed for a git commit only: `README.md`.
- A reader must find where the storage kinds stand in the code: `docs/program-design.md`.

### Changed

- Principle 9 gets the sentence of the owner: "A pointer keeps no content in Loom, only the place and a content id that is made from the content, so it cannot change either." Search `docs/principles.md` for `Artifacts never change`.
- `loom artifact add` takes a source and not only a file. Search for `artifact add`.
- A run takes in only text, and no pointer. Search `docs/reference.md` for `only text in UTF-8`.
- The folder of a snapshot holds no file for a pointer. Search `docs/snapshots.md` and `docs/program-design.md` for `artifacts/`.
- The status of the milestone is stale. Search `docs/milestones/4-artifacts/README.md` for `waits for review` and `not started`.

### Retired

none

### Removed

none

## Slices

### S1: A person points at a git commit

Delivers: storage-kinds "A git commit becomes a pointer", "Show prints the commit", "The store holds no content of a pointer", "Any other text is a local file"; artifact-revisions "A pointer holds the content id as its digest", "A pointer shows its place and its source", "A local file has the storage kind file".
Seam: Source text; Storage kind git; Revision store; Artifact commands
Depends on: none
Done when: an add of `git+file:///srv/tool.git@main` prints `loom:tool@1 git <commit id>`, and `loom artifact show tool` prints the commit object.
Evidence: evidence/01-read-outside/README.md (outside tool: a read of one commit by its id); evidence/05-git-safety/README.md (outside tool: the settings and the hash of a commit)

### S2: A store from before keeps every revision

Delivers: Tests only: storage-kinds "A revision of an earlier store has the storage kind file", "A pointer is added to an earlier store".
Seam: Revision store; Artifact commands
Depends on: S1
Done when: a test opens a store that was made with the code of before this change, and finds every revision with its facts and the storage kind `file`.
Evidence: none

### S3: The names, the limits and the refusals of git

Delivers: storage-kinds "A branch that moves changes no revision", "A second add of a branch that moved is revision 2", "An annotated tag gives its commit", "A full commit id is taken", "A commit of a repository with SHA-256 ids is read", "A place that is gone fails and keeps the revision", "A git source with no name is refused", "A short commit id is refused", "A name that does not exist is refused", "A name that reads as an option is refused", "A source that is too long is refused", "A password in a source is refused", "A user name with no password in a web address is refused", "A user name with no password in a git web address is refused", "The user name of an ssh address is taken", "Git asks no question", "Another transport of git is refused", "A commit is read without its files", "A download of git that is too large is stopped", "A list of names that fills the memory is stopped", "A commit that unpacks to more than the memory limit is stopped", "A warning of git does not hide the cause", "A warning of ssh does not hide the cause", "A git that only warns gives its exit status", "A control character of a server is not repeated", "A connection that breaks keeps the reason of ssh", "A warning of ssh with no cause after it is not shown", "A last line of ssh that Loom does not know follows the line of git", "A commit without git is refused"; artifact-revisions "A media type for a pointer is refused", "The same source with the same content changes nothing", "The same commit by another name is a new revision", "A file whose name starts like a source is added by its path".
Seam: Source text; Storage kind git; Artifact commands
Depends on: S1
Done when: each refused git source exits 1 with its message and adds no revision, and an add of a branch that moved is revision 2.
Evidence: evidence/05-git-safety/README.md (outside tool: names that do not exist, transports and prompts)

### S4: A person points at an OCI artifact

Delivers: storage-kinds "An OCI artifact becomes a pointer", "Show prints the manifest", "A digest is taken", "A manifest that does not match is refused", "A manifest that is too large is refused", "A registry that cannot be reached is named", "A registry that leaves out the length is read", "An OCI source with no tag is refused", "A tag that does not exist is refused", "A private registry is read with the login of docker", "A private registry is read with the login of podman", "The login for the path of the source is used", "A login for another path is not sent", "The login under docker.io is used before the one under an older name", "A helper for every registry is asked for both names of Docker Hub", "The helper for an older name comes before the helper for every registry", "The helper for every registry comes before a stored login", "A stored login is used when the helper for every registry has none", "Only the helper for the registry is asked", "An empty entry for the path ends the search in that file", "A private registry without a login is refused", "A user name with no password in an OCI source is refused", "A login file that cannot be read is passed over", "A login file that cannot be read is named when the login is missing", "A registry on another computer is read with encryption"; artifact-revisions "A pointer has the media type of its record", "A manifest with no media type gets the general one".
Seam: Source text; Storage kind OCI; Artifact commands
Depends on: S1
Done when: an add of `oci://<registry>/charts/app:1.2` prints the digest, `loom artifact show` prints the manifest byte for byte, and a private registry is read with a login file of docker and with one of podman.
Evidence: evidence/04-oras-login/README.md (outside tool: the manifest call and a missing length); evidence/06-oras-podman/README.md (outside tool: the login client with a file of podman)

### S5: A person captures a web page

Delivers: storage-kinds "A web page becomes a capture", "The error of a web page holds no control character", "The media type of a page holds no control character", "One artifact holds revisions of different kinds", "A place that does not answer ends the add", "A page that is too large is refused", "A capture stays when the page changes", "A capture of a page that is gone is still read", "The media type comes from the server", "A page that is not found is refused", "A page with no content is refused", "A web page is added without git"; artifact-revisions "A capture shows its source", "The option wins over the server".
Seam: Web reader; Artifact commands
Depends on: S1
Done when: an add of a page of a test server prints `capture`, and `loom artifact show` prints its bytes after the server stopped.
Evidence: none

### S6: The other readers handle a pointer

Delivers: artifact-revisions "A start on a pointer is refused", "A start on a capture that is text works", "The editor refuses a pointer"; snapshots "A pointer is listed with its storage kind", "A pointer has no file in the folder"; lesson-distilling "A pointer among the revisions is skipped".
Seam: Artifact commands; Distill step
Depends on: S1, S5
Done when: a start and an edit on a pointer exit 1 and say that it is a pointer, and a snapshot folder is written for an artifact with a pointer among its revisions.
Evidence: none

### S7: A broken address is refused as broken

Delivers: artifact-revisions "A broken percent form with the revision 0 is refused as broken", "An address with the revision 0 is refused".
Seam: Source text; Artifact commands
Depends on: none
Done when: `loom artifact show loom:no%zz@0` exits 1 and says that the percent form is broken.
Evidence: none

### S8: Docs and records

Delivers: the Docs section of this design.
Seam: Docs and records
Depends on: S1, S2, S3, S4, S5, S6, S7
Done when: each item of the Docs section is true in the docs.
Evidence: none

### S9: A page behind ten redirects is read

A fix slice for a bug that the docs writer of S8 found in the code of S5: the reader follows nine redirects, and its message says that ten are allowed.

Delivers: storage-kinds "A page behind ten redirects is read", "A page behind eleven redirects is refused".
Seam: Web reader
Depends on: S5
Done when: with a local server on which `/hop/<n>` redirects n times, `loom artifact add r10 http://127.0.0.1:<port>/hop/10 -m "x"` prints `loom:r10@1 capture`, `/hop/11` fails with "the page was redirected more than 10 times", and `docs/reference.md` says ten.
