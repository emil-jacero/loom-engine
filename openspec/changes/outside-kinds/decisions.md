# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### Can one artifact have revisions of different kinds?

> Yes, the kind belongs to the revision

**Doubt:** A later reader that expects one kind for each artifact, such as a declaration of a step in change 4, may want the rule after all.

### What does the store keep as the digest of a pointer?

> The content id, in the digest that each revision has

**Doubt:** The digest now has three forms: a plain SHA-256, a git commit id and an OCI digest with sha256: in front. A reader that takes it for a plain SHA-256 must look at the storage kind first.

### Which limits does a read from outside have?

> 60 seconds for a read, and 100 MiB for a web page

**Doubt:** A large file on a slow line can need more than 60 seconds. The person can then download it and add the file.

### Which forms can a source have?

> http and https for a web page, git+https, git+http, git+ssh and git+file for a commit, oci for an artifact, and any other text is a local file

**Doubt:** The question to the owner showed https only. Plain http is accepted too, although nothing proves who sent such a page.

### How does Loom call the git program safely?

> With a list of allowed transports, no prompt, no terminal, and a check of the name before it is an argument

**Doubt:** An ssh key with a passphrase and no agent fails in place of asking. The error of git is shown, but it may not say so clearly.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| What does Loom print when a person shows a git commit or an OCI artifact? | The record of the commit or of the artifact | owner |
| Who can add a web page, a git commit or an OCI artifact in this change? | Only a person, with a command | owner |
| Can a person add a git commit or an OCI artifact that needs a login? | Yes, with the logins that the person's own tools hold | owner |
| What does an add with the name of a branch or a tag keep? | The content id that the name stands for at the add | agent |
| Can a run take in a pointer in this change? | No, the start refuses it, as it refuses a file that is not text | agent |
| What happens when the place of a pointer cannot be reached? | Show fails and names the place, and the revision stays | agent |
| Can one artifact have revisions of different kinds? | Yes, the kind belongs to the revision | agent |

### What does Loom print when a person shows a git commit or an OCI artifact?

> The record of the commit or of the artifact

**Why:** 

**Not chosen:**

- The record, and a new command that copies the files into a folder: The parts of an OCI artifact are packed in many ways, so this needs a rule for each, before any step needs the files.
- Only the place and the content id: The milestone is done when one set of commands reads all four kinds, and this does not read two of them.

---

### Who can add a web page, a git commit or an OCI artifact in this change?

> Only a person, with a command

**Why:** 

**Not chosen:**

- A person, and also a step that hands over a commit or an OCI artifact: It is designed with no workflow to try it on, and change 4 may change it again.

---

### Can a person add a git commit or an OCI artifact that needs a login?

> Yes, with the logins that the person's own tools hold

**Why:** 

**Not chosen:**

- No, only public places until the gateway of milestone 5: A private repository cannot be an artifact until then.

---

### What does an add with the name of a branch or a tag keep?

> The content id that the name stands for at the add

**Why:** An artifact never changes (principle 9), and docs/artifacts.md of loom-design says that a branch name and a tag are no artifacts. The name that was given is kept as a fact, so a person sees where the id came from. A later add of the same name adds the next revision when the id changed, and says that nothing changed when it did not.

**Not chosen:**

- The name: A name can stand for something else tomorrow, so the revision would change.

---

### Can a run take in a pointer in this change?

> No, the start refuses it, as it refuses a file that is not text

**Why:** The inputs of a run are change 3 in the order that the owner chose. A capture whose content is text is an ordinary revision, so a run takes it in today.

**Not chosen:**

- Yes, the step gets the record as text: A step wants the files of a commit and not its record, so change 3 would change this again.

---

### What happens when the place of a pointer cannot be reached?

> Show fails and names the place, and the revision stays

**Why:** The facts of the revision still say what it pointed at. The command that shows it reads the place each time and checks what it read against the content id.

**Not chosen:**

- Loom keeps a copy of the record and shows that: The owner decided that a pointer keeps no content in Loom.

---

### Can one artifact have revisions of different kinds?

> Yes, the kind belongs to the revision

**Why:** The glossary defines a storage kind by the content of a revision. A person can replace a page that was captured with a file that they wrote.

**Not chosen:**

- No, the first revision fixes the kind: It adds a rule and a refusal that nothing asks for.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| An add takes a source outside Loom | public-contract | The form of the source on the command line is a loom command that people and scripts type. | agent |
| Loom keeps no login | security | An address can carry a password, and the store keeps every fact for good. | agent |
| A store made before storage kinds keeps every revision | lost-data | The change alters how a revision is stored, and the store of a person already holds revisions. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| How does a person say what kind of thing they add? | By the start of the source | owner |
| What does Loom use to read a git commit? | The git program on the computer | owner |
| Does principle 9 of Loom get a sentence about pointers? | Yes, add one sentence | owner |
| What does the store keep as the digest of a pointer? | The content id, in the digest that each revision has | agent |
| Where does the store keep the storage kind, the place and the source of a revision? | As facts of the kernel, in the table of facts | agent |
| What does Loom do with a login that stands in a source? | Refuse the source before any call | agent |
| Which limits does a read from outside have? | 60 seconds for a read, and 100 MiB for a web page | agent |
| Are the storage kinds a part of Loom, or add-on modules? | Built into Loom | owner |
| Which parts does the change have? | Six parts: the source text, the storage kinds, the web reader, the revision store, the artifact commands, and the other readers of a revision | agent |
| Test seam of the source text: where do its tests go? | The function of the kernel that reads it, in unit tests | rule |
| Test seam of the storage kind git: where do its tests go? | The interface of the storage kinds, with the real git program on a repository in a temporary folder, in integration tests | rule |
| Test seam of the storage kind OCI: where do its tests go? | The interface of the storage kinds, against a registry that runs inside the test | rule |
| Test seam of the web reader: where do its tests go? | The function that reads a web address, against a web server that runs inside the test | rule |
| Test seam of the revision store: where do its tests go? | The methods of the SQLite store, on a real file in a temporary folder | rule |
| Test seam of the artifact commands and of the other readers: where do their tests go? | The command entry of cmd/loom, with a real store and the stand-ins of the kinds | rule |
| Which answers of the owner does no test catch? | The sentence in principle 9, the line on git in the README and the status of the milestone | agent |
| Which of your answers become a decision record (ADR)? | The storage kinds are built into Loom behind one interface; The git program reads a commit | owner |
| Does this word go into the glossary? | Content id | owner |

### How does a person say what kind of thing they add?

> By the start of the source

**Why:** 

**Not chosen:**

- By an option for each kind: Four ways to give one thing, with rules for which options go together.

---

### What does Loom use to read a git commit?

> The git program on the computer

**Why:** 

**Not chosen:**

- Dagger: The Dagger engine must run for an add and a show, and the logins must be handed to it.
- A Go library for git: It is a large new dependency, and it does not use the login helpers that git uses.

---

### Does principle 9 of Loom get a sentence about pointers?

> Yes, add one sentence

**Why:** 

**Not chosen:**

- No, leave it as it is: By its words, a pointer breaks the rule, and each reviewer must know why it does not count.

---

### What does the store keep as the digest of a pointer?

> The content id, in the digest that each revision has

**Why:** The content of a pointer is its record, and the content id is the digest of that record. So a revision still holds the digest of its content, as the spec says, and a reader that knows no pointer fails loudly on a missing file.

**Not chosen:**

- Nothing, with the content id in a field of its own: The start of a run reads an empty digest as a memory that holds nothing, so a pointer would pass there without a word.

---

### Where does the store keep the storage kind, the place and the source of a revision?

> As facts of the kernel, in the table of facts

**Why:** The facts are loom.storage_kind (file, git or oci), loom.place (the repository of a pointer) and loom.source (what the person typed). A person and a step cannot set a name that starts with loom. The schema does not change, and a revision with no such row has the storage kind file, so an old store needs no step.

**Not chosen:**

- In a new table for pointers: It is a second table and a second read for values that are facts by the glossary.
- In new columns of the table of revisions: It changes the table that holds every revision of an old store.

---

### What does Loom do with a login that stands in a source?

> Refuse the source before any call

**Why:** The store keeps each fact for good. The user name of an ssh address, such as git, is no login and stays allowed.

**Not chosen:**

- Use it and leave it out of the store: The login would still stand in the history of the shell, and the source that is kept would not be the one that was typed.

---

### Which limits does a read from outside have?

> 60 seconds for a read, and 100 MiB for a web page

**Why:** The kernel has no shared rule for a read from outside today. The record of a pointer is small, so it gets a limit of 4 MiB.

**Not chosen:**

- No limit, as for a local file: A server that never ends its answer would hold the command and fill the disk.

---

### Are the storage kinds a part of Loom, or add-on modules?

> Built into Loom

**Why:** 

**Not chosen:**

- A Dagger module for each kind: Each add and each show starts the engine, and your logins must be handed into a container.

---

### Which parts does the change have?

> Six parts: the source text, the storage kinds, the web reader, the revision store, the artifact commands, and the other readers of a revision

**Why:** The source text says the kind. The storage kinds stand behind one interface with two calls, for git and for an OCI registry. The web reader is no storage kind: it hands over bytes that Loom stores as its own file. The other readers are the start of a run, the editor and the snapshot folder.

**Not chosen:**

- One part for each kind, from the command to the store: The commands and the store would then hold a branch for each kind in many places.

---

### Test seam of the source text: where do its tests go?

> The function of the kernel that reads it, in unit tests

**Why:** It is pure text. The tests catch each form of a source, each refused form and a login in a source. They miss that the add command calls it, which the row of the commands catches. Nothing stands in.

---

### Test seam of the storage kind git: where do its tests go?

> The interface of the storage kinds, with the real git program on a repository in a temporary folder, in integration tests

**Why:** The strategy names the boundary of each storage kind as an integration test. The tests catch a branch and a tag that become a commit id, a record that equals the id, and a place or a commit that is gone. They miss a login at a real host, which no test may reach. The local repository stands in for the host.

---

### Test seam of the storage kind OCI: where do its tests go?

> The interface of the storage kinds, against a registry that runs inside the test

**Why:** The tests catch a tag that becomes a digest, bytes that do not equal the digest, a private registry with a login file in a temporary folder, and a registry that is down. They miss the quirks of real registries, which a check on four of them covered once. The registry in the test stands in for the real one, with no process outside the test.

---

### Test seam of the web reader: where do its tests go?

> The function that reads a web address, against a web server that runs inside the test

**Why:** The tests catch the bytes, the media type, an answer that is an error, the limit on size and the limit on time. They miss the real web, which no test may reach.

---

### Test seam of the revision store: where do its tests go?

> The methods of the SQLite store, on a real file in a temporary folder

**Why:** The tests catch that a revision lands with its storage kind, its place and its source in one transaction, and that a store from before the change keeps every revision and shows the storage kind file. They miss what a person sees.

---

### Test seam of the artifact commands and of the other readers: where do their tests go?

> The command entry of cmd/loom, with a real store and the stand-ins of the kinds

**Why:** The commands and their output are a public contract. The tests catch the add of each kind, show, list and facts, each refusal with no revision added, a start and an edit that refuse a pointer, and a snapshot of an artifact with a pointer among its revisions.

---

### Which answers of the owner does no test catch?

> The sentence in principle 9, the line on git in the README and the status of the milestone

**Why:** They are text in documents. The docs check of verify reads them. Every other answer has a row in the map, and each critical behaviour has one too.

---

### Which of your answers become a decision record (ADR)?

> The storage kinds are built into Loom behind one interface; The git program reads a commit

**Note:** The owner gave no note.

**Not picked:**

- The start of the source says the kind
- Principle 9 gets a sentence about pointers

---

### Does this word go into the glossary?

> Content id

**Note:** The owner gave no note.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Which code reads an OCI artifact from a registry? | The library oras-go, by the ORAS project | owner |
| Which forms can a source have? | http and https for a web page, git+https, git+http, git+ssh and git+file for a commit, oci for an artifact, and any other text is a local file | agent |
| What does one call of a storage kind take and give? | Resolve takes a source and gives a place, a content id and a media type, and Read takes a place and a content id and gives the record | agent |
| How does the store hand over the storage kind, the place and the source? | As fields of the revision, apart from the facts that a person or a step set | agent |
| When does an add of an outside source change nothing? | When the digest, the media type, the facts, the storage kind, the place and the source equal those of the newest revision | agent |
| Which media type does each kind get? | A web page the one that the server names, a commit text/x-git-commit, and an OCI artifact the one of its manifest | agent |
| How does Loom call the git program safely? | With a list of allowed transports, no prompt, no terminal, and a check of the name before it is an argument | agent |
| How does the snapshot folder treat a revision that is a pointer? | It lists the revision with its storage kind and copies no content | agent |
| How does the address loom:no%zz with a revision 0 fail? | As a broken percent form, checked before the number | agent |
| Where does the new code live? | In new files of internal/kernel, one for each part | agent |
| Which login files does Loom read for a registry? | The file of docker first, then the files of podman, each where that program looks for it | agent |
| When does Loom read a registry without encryption? | Only on localhost, 127.0.0.1 and ::1 | agent |
| Which short forms of an OCI source does Loom take? | None: the source names the registry, the repository and a tag or a digest | agent |
| Is "more established" a rule for each new library, or only for this one? | A rule of the repo | owner |
| What does the recall workflow do with a pointer among the revisions of its lessons? | It skips the pointer when it looks for the highest number of a lesson | agent |
| How do the tests of this build run while your run viewer is open? | I close the viewer | owner |
| May I go on pushing the commits of this build to the branch `outside-kinds`, which pull request 33 shows? | Yes, push to that branch until the build ends | owner |
| How much may git download when a person adds or shows a git commit? | Ask for the record only, and stop the download at 100 MiB | owner |
| Does Loom go on refusing a user name without a password in a git web address and in a registry address? | Yes, and the spec says so | owner |
| What does Loom do when a registry names no media type for an artifact, or one that is no media type? | It stores the general type, and the spec says so | owner |
| What does Loom do when a login file of docker or podman is broken? | It goes on, and names the file when the read is refused, and the spec says so | owner |
| Does the spec name the limit of ten redirects for a web page? | Yes, write ten into the spec | owner |
| May I correct one sentence in the decision record on the storage kinds? | Yes, the record says that the storage kind checks it | owner |
| Does the title of the commit that holds the build report stay as it is? | Keep it as it is | owner |
| Does the title of the commit with the usage text stay as it is? | Keep it as it is | owner |
| Does Loom also stop git when git uses too much memory? | Yes, stop git at 1 GiB of memory | owner |
| Does Loom show the messages of git in English, and skip its warnings? | Yes, and the spec says so | owner |
| Does Loom have to build on a Mac? | No, Loom is for Linux for now | owner |
| Does the commit that corrects the decision record stay without a reason in its message? | Keep it as it is | owner |
| Does the commit with the memory limit stay without a reason in its message? | Keep it as it is | owner |
| Does Loom choose among several podman logins of one registry as podman does? | Yes, and the spec says so | owner |
| Does Loom show the line of git when ssh gives only a warning and no reason? | Yes, fix it | owner |
| Does the commit that added a git commit stay without the note on a breaking change? | Keep it as it is | owner |
| Does the commit that added an OCI artifact stay without the note on a breaking change? | Keep it as it is | owner |
| Does the commit that added a web page stay without the note on a breaking change? | Keep it as it is | owner |
| Does the commit that changed a rule of the test strategy stay without a reason in its message? | Keep it as it is | owner |
| Does Loom follow podman also in the last cases where the two differ? | Yes, in all three cases | owner |
| What does Loom show when ssh ends with a line that Loom does not know? | Both lines: that of git, and then the last one of ssh | owner |
| Do I fix the six open points of the last check in one more round? | Yes, all six and the control characters | owner |
| What happens with the points that the next check still finds? | Rare ones go to the debt log, and I see them in the final review | owner |
| Do I remove control characters also from what a web server and a registry send? | Yes, in one more small round | owner |
| Which login does Loom use when a file names a helper program for all registries and also holds a login for the registry? | First the program, and then the login in the file | owner |

### Which code reads an OCI artifact from a registry?

> The library oras-go, by the ORAS project

**Why:** 

**Note:** Lets go with something more established

**Not chosen:**

- The library ociregistry, by the people who make CUE: It has no stable version yet and no security policy of its own, and it skips two less common places of a podman login.
- Our own code, about 300 lines: The code for logins would be ours to get right and to keep safe.

---

### Which forms can a source have?

> http and https for a web page, git+https, git+http, git+ssh and git+file for a commit, oci for an artifact, and any other text is a local file

**Why:** The owner chose that the start of the source says the kind. The name after the last at sign of a git source is the branch, the tag or the commit id, and it must be there. An oci source needs a tag or a digest. A commit id must be the full one, because a server refuses a short one.

**Not chosen:**

- Only https, git+https and oci: An ssh address is how many people reach a private repository.

---

### What does one call of a storage kind take and give?

> Resolve takes a source and gives a place, a content id and a media type, and Read takes a place and a content id and gives the record

**Why:** Read checks the record against the content id itself, so no caller can forget it. Resolve reads the record once, so an add never keeps an id that cannot be read.

**Not chosen:**

- One call that does both: A show knows the place and the content id already, and must never look at the branch again.

---

### How does the store hand over the storage kind, the place and the source?

> As fields of the revision, apart from the facts that a person or a step set

**Why:** The kernel already keeps the digest and the maker as fields and shows them as facts. A revision that is a local file shows the storage kind file and no place.

**Not chosen:**

- In the map of the facts: The rule for an equal revision and the journal use that map for the facts of a person or a step.

---

### When does an add of an outside source change nothing?

> When the digest, the media type, the facts, the storage kind, the place and the source equal those of the newest revision

**Why:** It is the rule of today with the new facts in it: the same content with another fact is a new revision.

**Not chosen:**

- When the digest is equal: A person who adds the tag of a commit that they added by its branch would lose the tag.

---

### Which media type does each kind get?

> A web page the one that the server names, a commit text/x-git-commit, and an OCI artifact the one of its manifest

**Why:** The option --media-type still wins for a web page, and it is refused for a pointer, whose record has a fixed form. A page with no media type gets application/octet-stream.

---

### How does Loom call the git program safely?

> With a list of allowed transports, no prompt, no terminal, and a check of the name before it is an argument

**Why:** The login helpers and the ssh keys of the person still work. The fetch goes into a repository in a temporary folder that is removed after the read, so nothing of the person's own repositories changes.

**Not chosen:**

- With the plain settings of the person: A source with ext:: in it would make git run any program, and a name that starts with a hyphen would be read as an option.

---

### How does the snapshot folder treat a revision that is a pointer?

> It lists the revision with its storage kind and copies no content

**Why:** Loom has no file for a pointer, and a launch must not depend on a place outside. The frozen file names the storage kind only for a pointer, so a frozen file of today stays the same.

**Not chosen:**

- It leaves the revision out: The numbers of the revisions would then have a hole that nothing explains.

---

### How does the address loom:no%zz with a revision 0 fail?

> As a broken percent form, checked before the number

**Why:** It is the bug that the owner folded into this change. A good address with revision 0 keeps the message of today.

**Not chosen:**

- As no revision 0, as today: The message then names an artifact that the address cannot name.

---

### Where does the new code live?

> In new files of internal/kernel, one for each part

**Why:** The files are source.go, storage_kind.go, git_kind.go, oci_kind.go and web.go. The commands stay in cmd/loom/artifact.go.

**Not chosen:**

- In a new package: The store, the artifact files and the runner of Dagger all live in the kernel package, and the interface would need a second home.

---

### Which login files does Loom read for a registry?

> The file of docker first, then the files of podman, each where that program looks for it

**Why:** Docker: DOCKER_CONFIG, else the folder .docker in the home folder. Podman: REGISTRY_AUTH_FILE, else the runtime folder, then the config folder. For Docker Hub, Loom looks under both names that the two programs use. Loom only reads these files and never writes them.

**Not chosen:**

- Only the file of docker: The owner's answer names the logins of docker and of podman.

---

### When does Loom read a registry without encryption?

> Only on localhost, 127.0.0.1 and ::1

**Why:** Everywhere else a login could be read on the way. The registry inside the tests is on this computer too.

**Not chosen:**

- Never: A person with a registry on their own computer could not use it, and docker allows it there.

---

### Which short forms of an OCI source does Loom take?

> None: the source names the registry, the repository and a tag or a digest

**Why:** The rule of the project is that a reference is always explicit. An example is oci://docker.io/library/alpine:3.

**Not chosen:**

- The short names of docker, such as alpine: A short name means another registry on another computer.

---

### Is "more established" a rule for each new library, or only for this one?

> A rule of the repo

**Why:** 

**Not chosen:**

- For this change only: The next session can recommend a young library again, as I did here.

---

### What does the recall workflow do with a pointer among the revisions of its lessons?

> It skips the pointer when it looks for the highest number of a lesson

**Why:** The step reads the file of every listed revision to find the highest number of a lesson. A pointer holds no lesson. The list in the prompt still names the revision with its maker and its why.

**Not chosen:**

- It fails, because the folder holds no such file: One pointer that a person added by mistake would stop the workflow for good, because a revision is never removed.

---

### How do the tests of this build run while your run viewer is open?

> I close the viewer

**Why:** 

**Note:** I closed it

**Not chosen:**

- Keep it open, and run those tests apart: The test command does not run in its normal form, and each report of the build says so.

---

### May I go on pushing the commits of this build to the branch `outside-kinds`, which pull request 33 shows?

> Yes, push to that branch until the build ends

**Why:** 

**Not chosen:**

- No, keep the commits on this computer: The pull request stays at slice 5 until then.

---

### How much may git download when a person adds or shows a git commit?

> Ask for the record only, and stop the download at 100 MiB

**Why:** 

**Not chosen:**

- Ask for the record only, with no limit of size: A server that sends all files anyway can still fill the disk for up to 60 seconds.

---

### Does Loom go on refusing a user name without a password in a git web address and in a registry address?

> Yes, and the spec says so

**Why:** 

**Not chosen:**

- No, take it in a git web address: A token in that place would be stored in Loom and shown by `loom artifact facts`.

---

### What does Loom do when a registry names no media type for an artifact, or one that is no media type?

> It stores the general type, and the spec says so

**Why:** 

**Not chosen:**

- It refuses the add: An artifact that Loom can point at correctly is refused for a detail.

---

### What does Loom do when a login file of docker or podman is broken?

> It goes on, and names the file when the read is refused, and the spec says so

**Why:** 

**Not chosen:**

- It stops at once and names the file: Every registry is blocked, a public one too, until the file is repaired.

---

### Does the spec name the limit of ten redirects for a web page?

> Yes, write ten into the spec

**Why:** 

**Not chosen:**

- No, take the number out of the docs: A person who meets the refusal finds no explanation in the docs.

---

### May I correct one sentence in the decision record on the storage kinds?

> Yes, the record says that the storage kind checks it

**Why:** 

**Not chosen:**

- No, change the code to fit the record: Each part of Loom that reads a pointer must then remember the check.

---

### Does the title of the commit that holds the build report stay as it is?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does the title of the commit with the usage text stay as it is?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does Loom also stop git when git uses too much memory?

> Yes, stop git at 1 GiB of memory

**Why:** 

**Not chosen:**

- No, the 60 seconds are enough: A hostile server can slow down or freeze the computer for up to a minute.

---

### Does Loom show the messages of git in English, and skip its warnings?

> Yes, and the spec says so

**Why:** 

**Not chosen:**

- No, repeat the first line in the language of the person: Often the line is only a warning about the server, and the real reason is lost.

---

### Does Loom have to build on a Mac?

> No, Loom is for Linux for now

**Why:** 

**Not chosen:**

- Yes, note it as work for later: Nobody here can test a Mac build today, so the fix may be half proven.

---

### Does the commit that corrects the decision record stay without a reason in its message?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does the commit with the memory limit stay without a reason in its message?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does Loom choose among several podman logins of one registry as podman does?

> Yes, and the spec says so

**Why:** 

**Not chosen:**

- Leave it, and write it into the debt log: With several logins a read fails at random, and the message blames the login.

---

### Does Loom show the line of git when ssh gives only a warning and no reason?

> Yes, fix it

**Why:** 

**Not chosen:**

- Leave it, and write it into the debt log: A person can look for the fault in the wrong place.

---

### Does the commit that added a git commit stay without the note on a breaking change?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does the commit that added an OCI artifact stay without the note on a breaking change?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does the commit that added a web page stay without the note on a breaking change?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does the commit that changed a rule of the test strategy stay without a reason in its message?

> Keep it as it is

**Why:** 

**Not chosen:**

- Stop, and leave the point open: The verify step cannot pass while it is open.

---

### Does Loom follow podman also in the last cases where the two differ?

> Yes, in all three cases

**Why:** 

**Not chosen:**

- Leave it, and write it into the debt log: The spec says something that the code does not do in these cases.

---

### What does Loom show when ssh ends with a line that Loom does not know?

> Both lines: that of git, and then the last one of ssh

**Why:** 

**Not chosen:**

- Only the line of git: A reason that a git server gives in its own words is lost.
- Leave it, and write it into the debt log: A line that is no reason can still be shown as the reason, against your earlier answer.

---

### Do I fix the six open points of the last check in one more round?

> Yes, all six and the control characters

**Why:** 

**Not chosen:**

- Only point 1, the two sentences and the control characters: Three rare differences stay in the debt log.
- None, write all into the debt log: A broken connection over ssh gives a message without its reason.

---

### What happens with the points that the next check still finds?

> Rare ones go to the debt log, and I see them in the final review

**Why:** 

**Not chosen:**

- Each point comes to me as a question: There can be more rounds like the last ones.

---

### Do I remove control characters also from what a web server and a registry send?

> Yes, in one more small round

**Why:** 

**Not chosen:**

- No, write it into the debt log: A hostile server can change what you see in the terminal.

---

### Which login does Loom use when a file names a helper program for all registries and also holds a login for the registry?

> First the program, and then the login in the file

**Why:** 

**Not chosen:**

- Only the program, as docker does: A read can fail although the file holds the right login.
- Only the login in the file, as podman does: An old login that docker no longer uses can win over the right one.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | Eight slices: a git commit from the command to the record, stores from before, the names and refusals of git, OCI artifacts, web pages, the other readers, the broken address, and the docs | agent |

### How is the change cut into slices?

> Eight slices: a git commit from the command to the record, stores from before, the names and refusals of git, OCI artifacts, web pages, the other readers, the broken address, and the docs

**Why:** The first slice crosses every layer: the source text, the interface of the storage kinds, the store and the commands. Each later slice adds one thing that a person can do or that Loom refuses. Each new scenario belongs to one slice.

**Not chosen:**

- One slice for each part of the code: No slice would then do anything that a person can see before the last one.
