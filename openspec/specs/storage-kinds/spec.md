# storage-kinds Specification

## Purpose

How a person adds a thing that lives outside Loom as an artifact: a web page as a capture, and a git commit or an OCI artifact as a pointer. It says which sources exist, what Loom keeps, how it reads a pointer back, and how it handles a login.

## Requirements

### Requirement: An add takes a source outside Loom

`loom artifact add <name> <source> -m "<why>"` SHALL tell the kind of the source by its start. A source that starts with `https://` or `http://` is a web page. A source that starts with `git+https://`, `git+http://`, `git+ssh://` or `git+file://` is a git commit. A source that starts with `oci://` is an OCI artifact. Any other text is a local file. An add that fails MUST add no revision.

#### Scenario: A git commit becomes a pointer
- **WHEN** a person runs `loom artifact add tool git+file:///srv/tool.git@main -m "The tool."` and no artifact `tool` exists
- **THEN** the command prints `loom:tool@1`, the word `git` and the id of the commit that `main` names

#### Scenario: An OCI artifact becomes a pointer
- **WHEN** a person adds `oci://<registry>/charts/app:1.2`
- **THEN** the command prints the address with the number 1, the word `oci` and the digest that the tag names

#### Scenario: A web page becomes a capture
- **WHEN** a person adds `http://<host>/advisory.html`
- **THEN** the command prints the address with the number 1 and the word `capture`, and `loom artifact show <name>` prints the bytes that the server sent

#### Scenario: One artifact holds revisions of different kinds
- **WHEN** an artifact has a capture as revision 1, and a person adds a local file to it
- **THEN** revision 2 is the local file, and `loom artifact show <name>@1` still prints the capture

### Requirement: An add says what it made

`loom artifact add` SHALL print the address of the artifact with the number of the revision on one line. For a pointer the line SHALL also hold the storage kind and the content id, and for a web page the word `capture`. For a local file it SHALL hold nothing more.

#### Scenario: Any other text is a local file
- **WHEN** a person adds `./notes.md`
- **THEN** the command prints only the address with the number, as it did before

### Requirement: A pointer keeps a content id and no content

For a git commit and for an OCI artifact, Loom SHALL turn the name in the source into a content id at the add, and SHALL keep the place, the content id and the source. The content id of a git commit SHALL be the full id of the commit, also when the name is an annotated tag. The content id of an OCI artifact SHALL be the digest of its manifest. Loom SHALL store no content of a pointer. When the name later stands for other content, the revision SHALL NOT change.

#### Scenario: A branch that moves changes no revision
- **WHEN** a person adds a commit by the branch `main`, and the branch then gets another commit
- **THEN** `loom artifact show <name>@1` still prints the first commit

#### Scenario: A second add of a branch that moved is revision 2
- **WHEN** a person adds a commit by the branch `main`, the branch gets another commit, and the person adds the same source again
- **THEN** the artifact has a revision 2 with the id of the second commit

#### Scenario: An annotated tag gives its commit
- **WHEN** a person adds a commit by an annotated tag
- **THEN** the content id is the id of the commit and not the id of the tag

#### Scenario: A full commit id is taken
- **WHEN** a person adds a commit by its full id, and that commit is no head of a branch
- **THEN** a revision is added with that id

#### Scenario: A digest is taken
- **WHEN** a person adds `oci://<registry>/charts/app@sha256:<digest>`
- **THEN** a revision is added with that digest

#### Scenario: The store holds no content of a pointer
- **WHEN** a person adds a git commit
- **THEN** the folder of the artifacts holds no new file

### Requirement: Loom reads the record of a pointer and checks it

`loom artifact show` SHALL print the record of a pointer: the commit object of a git commit, and the manifest of an OCI artifact, each byte for byte. Loom SHALL read the record from the place at each call, and SHALL check it against the content id. A record that does not match MUST NOT be printed. When the place cannot be reached or no longer holds the content, the command SHALL fail and name the place, and the revision SHALL stay.

#### Scenario: Show prints the commit
- **WHEN** a person shows a pointer to a git commit
- **THEN** the output is the commit object, with its tree, its author and its message

#### Scenario: Show prints the manifest
- **WHEN** a person shows a pointer to an OCI artifact
- **THEN** the output is the manifest that the registry holds, byte for byte

#### Scenario: A commit of a repository with SHA-256 ids is read
- **WHEN** a person adds and shows a commit of a git repository that uses SHA-256
- **THEN** the content id has 64 characters, and the output is the commit object

#### Scenario: A manifest that does not match is refused
- **WHEN** a registry answers with bytes whose digest is not the content id
- **THEN** the command fails, says that the content does not match, and prints none of the bytes

#### Scenario: A registry that cannot be reached is named
- **WHEN** a person shows a pointer to an OCI artifact, and its registry is down
- **THEN** the command fails and names the registry

#### Scenario: A place that is gone fails and keeps the revision
- **WHEN** the repository of a pointer no longer exists, and a person shows the artifact
- **THEN** the command fails and names the place, and `loom artifact facts <name>` still prints the revision

#### Scenario: A registry that leaves out the length is read
- **WHEN** a registry sends a manifest without its length
- **THEN** the pointer is added

### Requirement: A source names exactly one thing

A source that Loom cannot read as one thing MUST be refused before any call to the outside. A git source SHALL name a branch, a tag or a full commit id after the last `@`. An OCI source SHALL name a registry, a repository, and a tag or a digest. A source SHALL have at most 1000 characters. A name that the place does not hold SHALL make the add fail.

#### Scenario: A git source with no name is refused
- **WHEN** a person adds `git+https://<host>/tool.git`
- **THEN** the command fails and says that a branch, a tag or a commit id is missing

#### Scenario: A short commit id is refused
- **WHEN** a person adds a commit by the first seven characters of its id, and no branch or tag has that name
- **THEN** the command fails and says that a commit id must be given in full

#### Scenario: A name that does not exist is refused
- **WHEN** a person adds a commit by a branch that the repository does not have
- **THEN** the command fails and names the branch and the place

#### Scenario: A name that reads as an option is refused
- **WHEN** a person adds a git source whose name starts with a hyphen
- **THEN** the command fails, and git is not started

#### Scenario: A source that is too long is refused
- **WHEN** a person adds a web address of 1001 characters
- **THEN** the command fails and names the limit, and no call is made

#### Scenario: An OCI source with no tag is refused
- **WHEN** a person adds `oci://<registry>/charts/app`
- **THEN** the command fails and says that a tag or a digest is missing

#### Scenario: A tag that does not exist is refused
- **WHEN** a person adds an OCI source with a tag that the registry does not have
- **THEN** the command fails and names the tag and the place

### Requirement: Loom keeps no login

Loom SHALL use the logins that the person's own tools hold: those of git for a commit, and those in the files of docker and podman for a registry. It MUST NOT write a login into its store or into a message. A source with a password in it MUST be refused before any call. So MUST a user name with no password in a web address, in a source that starts with `git+https://` or `git+http://`, and in an OCI source, because an access token is often written there. A web page SHALL be read without a login.

#### Scenario: A password in a source is refused
- **WHEN** a person adds `git+https://me:secret@<host>/tool.git@main`
- **THEN** the command fails, says that a source holds no login, does not print the password, and makes no call

#### Scenario: A user name with no password in a web address is refused
- **WHEN** a person adds `https://token@<host>/tool`
- **THEN** the command fails, says that a source holds no login, and does not print the user name

#### Scenario: A user name with no password in a git web address is refused
- **WHEN** a person adds `git+https://token@<host>/tool.git@main`
- **THEN** the command fails, says that a source holds no login, does not print the user name, and makes no call

#### Scenario: A user name with no password in an OCI source is refused
- **WHEN** a person adds `oci://token@<registry>/charts/app:1.2`
- **THEN** the command fails, says that a source holds no login, does not print the user name, and makes no call

#### Scenario: The user name of an ssh address is taken
- **WHEN** Loom reads the source `git+ssh://git@<host>/tool.git@main`
- **THEN** the place is `ssh://git@<host>/tool.git` and the name is `main`

#### Scenario: A private registry is read with the login of docker
- **WHEN** a registry needs a login, the file of docker holds it, and a person adds an artifact of that registry
- **THEN** a revision is added, and no fact of it holds the login

#### Scenario: A private registry is read with the login of podman
- **WHEN** a registry needs a login, only the file of podman holds it, and a person adds an artifact of that registry
- **THEN** a revision is added

#### Scenario: A private registry without a login is refused
- **WHEN** a registry needs a login, and neither file holds one
- **THEN** the command fails, names the registry and says that a login is needed

#### Scenario: Git asks no question
- **WHEN** a person adds a commit of a repository on a web server that needs a login, and git holds none
- **THEN** the command fails and does not wait for an input

### Requirement: A login for a path of a registry is used for that path only

A login file can hold several logins for one registry, each for a path in it. Loom SHALL take the login from the first file that holds one that fits the source. In that file, the login that fits the most of the registry and the repository SHALL win, and that of the whole registry comes last. Loom MUST NOT send a login that a file holds for another path.

#### Scenario: The login for the path of the source is used
- **WHEN** the file of podman holds a login for the registry, one for the path of the source and one for another path, and a person adds an artifact of that path
- **THEN** a revision is added, and Loom sent only the login for the path of the source

#### Scenario: A login for another path is not sent
- **WHEN** a registry needs a login, and the files hold only a login for another path of it
- **THEN** the command fails, says that a login is needed, and Loom sent no login

### Requirement: Loom reads the entries of a login file as podman does

When a login file names a credential helper for the registry, Loom SHALL ask the helper only. Else the entry that fits best SHALL decide: when it holds no login, Loom takes no other one from that file. An entry with a scheme, such as `https://example.com`, stands for the whole registry when the file has none under the name of the registry.

#### Scenario: Only the helper for the registry is asked
- **WHEN** a login file names a credential helper for the registry and also holds a login that fits the source
- **THEN** Loom asks the helper, and does not send the login of the file

#### Scenario: An empty entry for the path ends the search in that file
- **WHEN** a login file holds an empty entry for the path of the source and a login for the whole registry
- **THEN** Loom does not send that login, and goes on to the next login file

### Requirement: A helper for every registry comes before the entry of the whole registry

docker can name one credential helper for every registry in its login file. When no helper for the registry and no entry for a path fits, Loom SHALL ask this helper first, for the whole registry. When the helper has no login, or cannot be asked, the entry of the file for the registry SHALL decide.

#### Scenario: The helper for every registry comes before a stored login
- **WHEN** a login file names a helper for every registry and holds a login for the registry, and both have one
- **THEN** Loom sends only the login of the helper

#### Scenario: A stored login is used when the helper for every registry has none
- **WHEN** a login file names a helper for every registry that has no login for the registry, or that is not on the computer, and the file holds a login for the registry
- **THEN** a revision is added, with the login of the file

### Requirement: Docker Hub has more than one name in a login file

For Docker Hub, an entry or a helper of a login file under an older name, such as `https://index.docker.io/v1/`, SHALL count only when the file has neither under `docker.io`. A key with a scheme, such as `https://docker.io`, is an older name too. Of several older names in a file only one counts: `https://index.docker.io/v1/` comes first, then `index.docker.io`.

#### Scenario: A helper for every registry is asked for both names of Docker Hub
- **WHEN** a login file names a helper for every registry, and holds no other helper and no entry for a path for Docker Hub
- **THEN** Loom asks it under `docker.io`, and then under `https://index.docker.io/v1/`, until it gives a login

#### Scenario: The helper for an older name comes before the helper for every registry
- **WHEN** a login file names a helper for `https://index.docker.io/v1/` and another one for every registry, and holds nothing under `docker.io`
- **THEN** Loom asks only the helper for `https://index.docker.io/v1/`

#### Scenario: The login under docker.io is used before the one under an older name
- **WHEN** one login file holds a login for Docker Hub under `docker.io` and another one under `https://index.docker.io/v1/`, and a person adds an artifact of Docker Hub
- **THEN** Loom sends only the login under `docker.io`

### Requirement: A login file that cannot be read does not stop a read

When a login file of docker or podman cannot be read, Loom SHALL go on to the next file. When the registry then refuses the read, the message SHALL name the file.

#### Scenario: A login file that cannot be read is passed over
- **WHEN** the login file of docker is broken, the file of podman holds the login of a registry, and a person adds an artifact of that registry
- **THEN** a revision is added

#### Scenario: A login file that cannot be read is named when the login is missing
- **WHEN** a registry needs a login, the login file of docker is broken, and no other file holds a login for the registry
- **THEN** the command fails, says that a login is needed, and names the file that cannot be read

### Requirement: Loom repeats no control character of a server

A server can send characters that clear or change what stands on a terminal, such as in a certificate, in the address of a redirect or in the media type of a page. No message of Loom and no fact of a revision SHALL hold a control character, a terminal code or a character that changes the direction of the text from a server. The content of an artifact stays as the server sent it.

#### Scenario: The error of a web page holds no control character
- **WHEN** a web server sends a certificate for a name with a terminal code in it, and a person adds a page of it
- **THEN** the command fails, and the message holds no control character

#### Scenario: The media type of a page holds no control character
- **WHEN** a web server names a media type with a control character in it
- **THEN** the fact `loom.media_type` holds the media type without that character

### Requirement: Loom limits what a read from outside can do

A read of a web page, of a commit or of a manifest SHALL end after 60 seconds. A web page SHALL have at most 100 MiB, and a record of a pointer at most 4 MiB. For a commit, Loom SHALL ask the server for the commit without its files. A server can send them anyway, so git SHALL stop when a download takes more than 100 MiB on disk. Git SHALL use only the transports https, http, ssh and file. A registry SHALL be read without encryption only on `localhost`, `127.0.0.1` and `::1`.

#### Scenario: A place that does not answer ends the add
- **WHEN** a web server takes the call and never answers
- **THEN** the command fails at the limit and names the address

#### Scenario: A page that is too large is refused
- **WHEN** a web server sends more bytes than the limit
- **THEN** the command fails and names the limit

#### Scenario: A manifest that is too large is refused
- **WHEN** a registry sends a manifest of more than 4 MiB
- **THEN** the command fails and names the limit, and no revision is added

#### Scenario: A commit is read without its files
- **WHEN** a server can leave out the files of a commit, and a person adds a commit whose files are larger than the limit of a download
- **THEN** a revision is added

#### Scenario: A download of git that is too large is stopped
- **WHEN** a server sends all files of a commit, and they are larger than the limit of a download
- **THEN** the command fails, names the place and the limit, adds no revision, and leaves no file of the download behind

#### Scenario: Another transport of git is refused
- **WHEN** the settings of git turn the address of a source into one with the transport `ext`, which starts a program
- **THEN** the command fails, and that program is not started

#### Scenario: A registry on another computer is read with encryption
- **WHEN** Loom reads the source `oci://registry.example/charts/app:1.2`
- **THEN** the address of the call starts with `https://`

### Requirement: Git stops when it uses too much memory

A server can make git keep data in memory before a limit of size counts it, such as a long list of names. So on Linux, Loom SHALL stop git when git and the programs that it starts use more than 1 GiB of memory together. The list of names has no other limit of size.

#### Scenario: A list of names that fills the memory is stopped
- **WHEN** a server answers with a list of names that makes git use more memory than the limit
- **THEN** the command fails, names the place and the limit, adds no revision, and leaves no process of git behind

#### Scenario: A commit that unpacks to more than the memory limit is stopped
- **WHEN** a small download holds a commit that makes git use more memory than the limit
- **THEN** the command fails, names the place and the limit, and adds no revision

### Requirement: A failed read by git says why

When git cannot read a place, the message SHALL repeat the line in which git, or the ssh program that git starts, says why. The line is in English and holds no login. A warning MUST NOT take its place. When git ends with nothing but warnings, the message SHALL give the exit status of git.

#### Scenario: A warning of git does not hide the cause
- **WHEN** git prints a warning before the line that says why it failed
- **THEN** the message holds the line with the cause, and not the warning

#### Scenario: A warning of ssh does not hide the cause
- **WHEN** the ssh program prints a warning, in any form, before the line that says why it failed
- **THEN** the message holds the line with the cause, such as `Permission denied (publickey).`, and not the warning

#### Scenario: A git that only warns gives its exit status
- **WHEN** git prints a warning and ends with a failure and no other line
- **THEN** the message holds the exit status of git, and not the warning

#### Scenario: A control character of a server is not repeated
- **WHEN** a server sends a line with a control character, such as one that clears the screen, and that line stands in the message
- **THEN** the message holds the words of the line, and no control character of it

### Requirement: A message about ssh shows what Loom does not know as such

When ssh fails, git ends with a line of its own, such as that it could not read from the remote repository. A reason of ssh that Loom knows SHALL stand in its place. Else the message SHALL give the line of git first, and after it the last line of ssh with a letter or a digit. A line of a warning that Loom knows, or after a warning in a frame, is no such line. A `remote:` line is one only when git could not read from the remote repository.

#### Scenario: A connection that breaks keeps the reason of ssh
- **WHEN** the connection breaks in the middle of an answer, ssh says `Connection reset by 192.0.2.1 port 22`, and git ends with a line about the end of the answer, such as `fatal: the remote end hung up unexpectedly` or `fatal: expected flush after ref listing`
- **THEN** the message holds the line of ssh, and not that line of git

#### Scenario: A warning of ssh with no cause after it is not shown
- **WHEN** the ssh program prints a warning and then ends without a line that says why
- **THEN** the message holds the line of git that it could not read from the remote repository, and no line of the warning

#### Scenario: A last line of ssh that Loom does not know follows the line of git
- **WHEN** the ssh program ends after a line that is no reason and no warning that Loom knows, such as `Failed to add the host to the list of known hosts`
- **THEN** the message holds the line of git that it could not read from the remote repository, and after it that line of ssh

### Requirement: A capture is a copy of what a web address sent

For a web page, Loom SHALL store the bytes of the answer under their digest, as it stores a local file, and SHALL keep the address as the source. It SHALL follow at most ten redirects. The media type SHALL be the one that the server names, and `application/octet-stream` when it names none. An answer that is no success, and an answer with no content, MUST make the add fail.

#### Scenario: A capture stays when the page changes
- **WHEN** a person adds a web page, and the page then changes
- **THEN** `loom artifact show <name>` prints the content of the time of the add

#### Scenario: A capture of a page that is gone is still read
- **WHEN** a person adds a web page, and the server then stops
- **THEN** `loom artifact show <name>` prints the captured content

#### Scenario: The media type comes from the server
- **WHEN** a web server names the media type `text/html; charset=utf-8`
- **THEN** the fact `loom.media_type` has that value

#### Scenario: A page behind ten redirects is read
- **WHEN** a web address leads to a page over ten redirects
- **THEN** a revision is added, with the content of that page

#### Scenario: A page behind eleven redirects is refused
- **WHEN** a web address leads to a page over eleven redirects
- **THEN** the command fails, names the address, and says that the page was redirected more than 10 times

#### Scenario: A page that is not found is refused
- **WHEN** a web server answers with the status 404
- **THEN** the command fails and names the address and the status

#### Scenario: A page with no content is refused
- **WHEN** a web server answers with a success and no bytes
- **THEN** the command fails and says that the page is empty

### Requirement: Only a git commit needs the git program

An add and a show of a git commit SHALL use the `git` program of the computer. When it is missing, both MUST fail with a message that says that git is missing. Every other command SHALL work without it.

#### Scenario: A commit without git is refused
- **WHEN** no `git` program is on the path, and a person adds a git source
- **THEN** the command fails and says that git is missing

#### Scenario: A web page is added without git
- **WHEN** no `git` program is on the path, and a person adds a web page
- **THEN** a revision is added

### Requirement: A store made before storage kinds keeps every revision

A store that an earlier Loom made SHALL open with no step by a person. Every revision in it SHALL keep its number, its digest, its maker, its time, its why and its facts, and SHALL have the storage kind `file`.

#### Scenario: A revision of an earlier store has the storage kind file
- **WHEN** Loom opens a store that was made before storage kinds
- **THEN** `loom artifact facts <name>` shows `loom.storage_kind` with the value `file`, and every fact that the revision had

#### Scenario: A pointer is added to an earlier store
- **WHEN** a person adds a git commit to an artifact of a store that was made before storage kinds
- **THEN** the new revision is a pointer, and `loom artifact show <name>@1` prints the content of revision 1 as before
