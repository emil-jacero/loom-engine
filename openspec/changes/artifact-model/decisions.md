# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### How are the facts of the kernel named?

> With names that start with loom.

**Doubt:** The names with the start loom. are longer to read and to type, and the owner may prefer plain names for the facts that the roadmap lists.

### Does the address escape the characters of a name?

> Yes, by the percent rule of a URI

**Doubt:** No artifact name of today holds a character that needs the percent form, so the rule may be machinery with no user.

### Where does the store keep the facts of a revision?

> The columns of a revision stay, and a new table holds the open facts

**Doubt:** Two places for the facts of a revision make each reader join them, and the storage kinds of the second change may want their facts beside the columns.

### What does the list of the artifacts of a run hold?

> What the run took in through its memories and each revision that it wrote, with a hyphen for the step on a line of what it took in

**Doubt:** The change that makes the inputs of a run artifacts may want the memory on these lines, in a column of its own, so this part may be written twice.

## Changed in the build

### What does the list of the artifacts of a run hold?

- **Before:** What the run took in through its slots and each revision that it wrote
- **Now:** What the run took in through its memories and each revision that it wrote, with a hyphen for the step on a line of what it took in
- **Decided by:** agent

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Is milestone 4 built as one change or as several? | Several changes | rule |
| When a thing lives outside Loom, does Loom keep its own copy of it? | Copy a web address, point at git and OCI | owner |
| Does a step get only what it declares as its input? | Only what it declares | owner |
| Which of these things become artifacts in this milestone? | The question and the prompt of a start; The frozen file of a snapshot; The output that a step hands to later steps | owner |
| Does this milestone give an artifact a kind, and a way to list artifacts by it? | Open facts only | owner |
| What does the rule that every input and output of a step is an artifact cover? | What a step hands over: its data and its files | agent |
| In which order are the changes of the milestone built? | Outside kinds, then run inputs, then declarations | owner |
| What does the first change of the milestone hold? | The artifact model with the local file kind | agent |
| What does Loom keep when a person adds a local file as an artifact? | A copy in its own store | agent |
| Who sets a fact in the first change? | The kernel, a step and a person | agent |
| Does a fact belong to an artifact, or to one revision of it? | To one revision | owner |
| Which of these terms go into the glossary? | Fact; Capture; Storage kind; Pointer | owner |

### Is milestone 4 built as one change or as several?

> Several changes

**Why:** The roadmap speaks of the first change of milestone 4 and names two points to settle in it, so it expects several. This run settles the product design of the whole milestone and then designs and writes the first change only. Each later change is a run of its own in the same thread.

**Not chosen:**

- One change: The milestone holds the facts of an artifact, its address, four storage kinds, the inputs of a run as artifacts and the declared inputs of every step. One change of that size cannot be reviewed at one plan gate.

---

### When a thing lives outside Loom, does Loom keep its own copy of it?

> Copy a web address, point at git and OCI

**Why:** 

**Not chosen:**

- A copy of everything: A container image or a repository is copied into the local store, which can be gigabytes. A git commit then no longer lives where git tools find it.
- Never a copy: When a web page changes, Loom can tell that it changed but can no longer show what a run read. The check and the replay of a run need that content.

---

### Does a step get only what it declares as its input?

> Only what it declares

**Why:** 

**Not chosen:**

- Everything, with the declaration as a record: A step can still read what it did not declare, so the record can be wrong and nothing shows it. Milestone 7 would have to make the rule strict anyway.

---

### Which of these things become artifacts in this milestone?

> The question and the prompt of a start; The frozen file of a snapshot; The output that a step hands to later steps

**Note:** The output that a step hands to later steps: Essentially i want all inputs and outputs in a step to be an artifact. Can you critique me on this decision.

**Not picked:**

- The manifest and the step modules that a run used

---

### Does this milestone give an artifact a kind, and a way to list artifacts by it?

> Open facts only

**Why:** 

**Not chosen:**

- Facts, a kind and a list by fact: What a kind is, and who may say it, is settled before the Pane exists to test it.
- The full need of the Pane: Declared fields and sorted queries are designed with no screen that uses them, in the part of the roadmap that builds nothing for the platform.

---

### What does the rule that every input and output of a step is an artifact cover?

> What a step hands over: its data and its files

**Why:** The owner's words name inputs and outputs. A secret must never be stored as an artifact, the config of a step is a part of the manifest, and the outcome, the error and the counts steer or measure the run. Whether the answer of a gate and the conversations with the model become artifacts is asked in the run of the change that adds the declarations, because the first change does not rest on it.

**Not chosen:**

- Every field of the bundle and of the envelope: A secret would be kept forever in the store and shown by a command. The outcome, the error and the tool call counts are signals to the kernel, and no later step takes them in.

---

### In which order are the changes of the milestone built?

> Outside kinds, then run inputs, then declarations

**Why:** 

**Not chosen:**

- Run inputs, then outside kinds, then declarations: A run input from a web address or a git commit waits for the outside kinds, so the start command gets a second pass.
- Run inputs, then declarations, then outside kinds: The hand-over of a step is designed before a pointer to a git commit exists. The outside kinds may then change the envelope a second time.

---

### What does the first change of the milestone hold?

> The artifact model with the local file kind

**Why:** The owner's answer on the order starts every order with the artifact model: an artifact with its facts and its address, the commands to add, show and list one, and the list of the artifacts of a run. The roadmap builds the local file kind first. The first change leaves out the web address, the git commit and the OCI artifact, the inputs of a run as artifacts, the declarations of a step, and a kind with a list by fact.

**Not chosen:**

- The model and one outside kind: The owner put the outside kinds in the second change.

---

### What does Loom keep when a person adds a local file as an artifact?

> A copy in its own store

**Why:** The owner's answer on outside things copies what has no content id that cannot change. A local path is such a thing, like a web address. The local file kind is then Loom's own store of files under their digest, as today. A folder is left out of the first change: it adds one file.

**Not chosen:**

- A pointer to the path: A file at a path can change and has no content id, so a revision would not be fixed.

---

### Who sets a fact in the first change?

> The kernel, a step and a person

**Why:** The roadmap says that the set of facts is open and that a workflow adds its own. The kernel sets when, by whom and in which run. A step sets facts on an artifact that it returns, as a new optional field of the envelope. A person sets facts when they add a file.

**Not chosen:**

- The kernel only: The set of facts would not be open, and the roadmap lets a workflow add its own.

---

### Does a fact belong to an artifact, or to one revision of it?

> To one revision

**Why:** 

**Not chosen:**

- To the artifact: Where and when a web address was read, or which commit a branch named, differs from revision to revision and has no home. A fact that is set later also changes what an approved revision says about itself.
- Both: Two sets of facts with two sets of rules. The facts of the artifact can change, so they need a history of their own, and every reader must know at which level a fact sits.

---

### Which of these terms go into the glossary?

> Fact; Capture; Storage kind; Pointer

**Note:** The owner gave no note.

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| An artifact has one address | public-contract | People and later tools keep the address of an artifact, so its form cannot change freely. | agent |
| A step sets facts on an artifact that it returns | public-contract | The step envelope is a public contract, and every step module writes it. | agent |
| A person shows and lists artifacts with their facts | public-contract | The loom commands and their output are a public contract of the repo. | agent |
| A person adds a local file as an artifact | security | The command reads a path and a name that come from outside and writes into the store. | agent |
| A store made before facts keeps every revision | lost-data | The change alters the store schema, and a fault at the opening of an old store loses the revisions of earlier runs. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| What form does the address of an artifact take? | The scheme loom and the name | owner |
| Does the first change build the interface of the storage kinds? | In the second change, with the first pointer | owner |
| Which parts does the first change have? | Five parts: the fact rules, the address, the revision store, the artifact commands and the facts of a step | agent |
| Test seam of the fact rules: where do the tests of a fact name and a fact value go? | The check function of the kernel, in unit tests | agent |
| Test seam of the address: where do the tests of the address go? | The functions of the kernel that write and read an address, in unit tests | agent |
| Test seam of the revision store: where do the tests of a revision with its facts go? | The methods of the SQLite store, on a real SQLite file in a temporary folder | agent |
| Test seam of the artifact commands: where do the tests of add, show and list go? | The command entry of cmd/loom, with a real store and real files in a temporary LOOM_HOME | agent |
| Test seam of the facts of a step: where do the tests of a fact that a step sets go? | The envelope parser in unit tests, the kernel loop with the fake runner, and one integration test on the stub workflow | agent |
| Which of your architecture answers get a decision record? | The form of the address of an artifact | owner |
| Does the term Address go into the glossary? | None of these | owner |
| Where does the store keep the facts of a revision? | The columns of a revision stay, and a new table holds the open facts | agent |

### What form does the address of an artifact take?

> The scheme loom and the name

**Why:** 

**Note:** Show me an example please

**Not chosen:**

- The scheme, a project and the name: Loom has no name for a project today. The change must add one, with one user and one project to test it on.
- A web link of a local server: The address breaks when the host or the port changes. It needs a server that stays up, which Loom does not have.

---

### Does the first change build the interface of the storage kinds?

> In the second change, with the first pointer

**Why:** 

**Not chosen:**

- In the first change, with one kind: One kind that keeps bytes in a folder shapes the interface. A pointer reads from a host that can fail or be gone, and a git commit is a tree of files. The second change is then likely to reshape the interface.

---

### Which parts does the first change have?

> Five parts: the fact rules, the address, the revision store, the artifact commands and the facts of a step

**Why:** The fact rules and the address are pure kernel code. The revision store is the SQLite store, which gains a table of facts and a read of the artifacts of a run. The artifact commands are the loom artifact commands in cmd/loom. The facts of a step go through a new optional field of the envelope and the stub workflow. The owner put the interface of the storage kinds in the second change, so the first change has no such part.

---

### Test seam of the fact rules: where do the tests of a fact name and a fact value go?

> The check function of the kernel, in unit tests

**Why:** docs/test-strategy.md puts kernel logic with no side effect in unit tests. The tests catch each refused name, each reserved name of a kernel fact and each refused value. They miss that the envelope and the add command call the check, which the rows of those two parts catch.

---

### Test seam of the address: where do the tests of the address go?

> The functions of the kernel that write and read an address, in unit tests

**Why:** The address is a public contract and its form is pure text. The tests catch the form of the address of a project artifact and of an artifact of a run, the number of a revision after it, and each refused text. They miss that a command takes an address, which the row of the artifact commands catches.

---

### Test seam of the revision store: where do the tests of a revision with its facts go?

> The methods of the SQLite store, on a real SQLite file in a temporary folder

**Why:** docs/test-strategy.md tests SQLite persistence at its boundary, with the real database. The tests catch that a revision and its facts land in one transaction, that a fact cannot change after the write, the list of the artifacts of a run, and that a store file made before the change opens and keeps every revision. The old store is a database file built with the old schema in the test. They miss the output that a person sees.

---

### Test seam of the artifact commands: where do the tests of add, show and list go?

> The command entry of cmd/loom, with a real store and real files in a temporary LOOM_HOME

**Why:** The loom commands and their output are a public contract, and the existing tests of the artifact commands go through the same entry. The tests catch the arguments, the printed lines, the refusals of a bad name or a bad path, and that an added file is a copy under its digest. Nothing stands in for an outside system, because the commands reach none.

---

### Test seam of the facts of a step: where do the tests of a fact that a step sets go?

> The envelope parser in unit tests, the kernel loop with the fake runner, and one integration test on the stub workflow

**Why:** The envelope is a public contract. The parser tests catch a refused fact, the loop tests with the fake runner catch that the facts of a step land with its revision, and the integration test catches that a real Dagger module of the stub workflow can set a fact. The stub workflow stands in for a workflow with a model, so no test calls a model.

---

### Which of your architecture answers get a decision record?

> The form of the address of an artifact

**Note:** The owner gave no note.

**Not picked:**

- The interface of the storage kinds waits for the second change

---

### Does the term Address go into the glossary?

> None of these

**Note:** The owner gave no note.

**Not picked:**

- Address

---

### Where does the store keep the facts of a revision?

> The columns of a revision stay, and a new table holds the open facts

**Why:** The maker, the run, the step, the why, the time and the media type of a revision stay columns and are shown as facts under fixed names. A fact that a step or a person sets goes into a new table, keyed by the artifact and the number of the revision. The schema change only adds a table, so an old store needs no move of rows.

**Not chosen:**

- One table of facts holds everything: Every row of an old store would have to move, which is the fault that the lost-data mark names, and every read of a maker or a time would become a join.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Does the add command take any file, or only text? | Any file | owner |
| Which command shows the facts of a revision? | A new command, loom artifact facts | agent |
| When does add write no new revision? | When the content, the media type and the facts all equal the newest revision | agent |
| Does the bundle of a step carry the facts of what a slot holds? | No, not in the first change | agent |
| How are the facts of the kernel named? | With names that start with loom. | agent |
| Does the address escape the characters of a name? | Yes, by the percent rule of a URI | agent |
| Where does the add command take the media type of a file from? | A list of endings in the kernel | agent |
| What does the list of the artifacts of a run hold? | What the run took in through its memories and each revision that it wrote, with a hyphen for the step on a line of what it took in | agent |

### Does the add command take any file, or only text?

> Any file

**Why:** 

**Not chosen:**

- Only text for now: The rule is built now and removed two changes later. A person cannot keep a PDF in Loom until then.

---

### Which command shows the facts of a revision?

> A new command, loom artifact facts

**Why:** The command prints the address, the number of the revision, each fact of the kernel and each open fact, one on a line, sorted by name. No output that exists today changes: show and list keep their lines and only learn to take an address.

**Not chosen:**

- An option of loom artifact show: The show command prints only the content of a revision, so that its output can go into a file or a pipe. An option that changes what it prints makes one command with two outputs.

---

### When does add write no new revision?

> When the content, the media type and the facts all equal the newest revision

**Why:** A person who wants other facts on the same content gets a new revision, because a fact is fixed when its revision is written. The command then prints that nothing changed, as the edit command does.

**Not chosen:**

- Never: each add writes a revision: A command that is run twice by mistake would add a revision that says nothing new.

---

### Does the bundle of a step carry the facts of what a slot holds?

> No, not in the first change

**Why:** A step sets facts through the envelope and reads none in the first change. The facts of a revision also go into the end record of the step in the journal, so that the journal stays the whole record of what happened.

**Not chosen:**

- Yes, beside the content of the slot: The bundle is a public contract that the last change of the milestone redesigns, so a field that is added now changes twice.

---

### How are the facts of the kernel named?

> With names that start with loom.

**Why:** The names loom.maker, loom.run, loom.step, loom.why, loom.time, loom.media_type and loom.digest follow the names of the journal events (ADR 0006). A step or a person that sets a name with this start is refused. A fact name holds lower-case letters, digits, dots, hyphens and underscores, starts with a letter and is at most 64 characters. A value is text of one line, not empty, at most 1000 characters.

**Not chosen:**

- With plain names on a reserved list: A fact that the kernel adds later, such as the source of a capture, could collide with a fact that a workflow already wrote into a store.

---

### Does the address escape the characters of a name?

> Yes, by the percent rule of a URI

**Why:** The address is the scheme loom, a colon and the name, with each character outside the unreserved set and the slash written in percent form. Reading an address turns it back. The Go standard library does both, so no library is added.

**Not chosen:**

- No, the name is written as it is: A name with a space or a number sign would give a text that is no URI, and a name that ends in a number after the revision sign could not be told from a revision.

---

### Where does the add command take the media type of a file from?

> A list of endings in the kernel

**Why:** The kernel knows md, txt, json, html, csv, yaml, yml, pdf, png, jpg and jpeg. Any other ending gives application/octet-stream, and the option --media-type sets any type. A revision never changes, so its media type must not depend on the machine that added it.

**Not chosen:**

- The list of the operating system: The same file would get another media type on another machine, because each system holds its own list.

---

### What does the list of the artifacts of a run hold?

> What the run took in through its memories and each revision that it wrote, with a hyphen for the step on a line of what it took in

**Why:** loom artifact list --run <run> prints one line for each revision, with the address, the number, whether the run took it in or gave it out, the step, and the media type. A line of what the run took in holds a hyphen for the step. The decision before said the step or the slot there, which the spec and the design of the same plan contradict: the requirement on the list of a run says a hyphen for a line of in. Verify found the clash as finding F1. The record now says what the approved spec says, and the code is not changed.

**Not chosen:**

- The same lines, with the name of the memory in the step column of a line of what it took in: The column holds the step, and a memory is no step. The spec and the design that the owner approved at the plan gate say a hyphen, and so do the code and docs/reference.md.
- Only the revisions that the run wrote: The done-when of the milestone speaks of what a run takes in and gives out, and the run start record already holds what each memory held.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | Eight slices, with the add of a file and the read of its facts as the tracer | agent |

### How is the change cut into slices?

> Eight slices, with the add of a file and the read of its facts as the tracer

**Why:** S1 tracer: a person adds a local file with a fact, and the facts command prints the address, the facts of the kernel and the fact of the person (command, fact rules, address, store, file store; depends on none). S2 tests only: a store made before facts opens and keeps every revision (revision store; S1). S3 the fact rules and the refusals of add, with any file, the media type and the add that changes nothing (fact rules, artifact commands; S1). S4 the address: its percent form, and show, list and facts take it (address, artifact commands; S1). S5 a step sets facts through the envelope, a refused fact is a failed launch, and the stub workflow sets one (facts of a step, revision store; S1). S6 the list of the artifacts of a run (artifact commands, revision store; S1). S7 a start refuses a bound revision that is not text (artifact commands; S3). S8 docs and records: the milestone folder, the roadmap and the reference (not proven by a test; S1 to S7). Each scenario of the change belongs to one slice, and S1 crosses every layer that the change touches.
