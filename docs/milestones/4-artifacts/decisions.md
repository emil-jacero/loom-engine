# Decisions of milestone 4

This file holds the decisions of the owner for milestone 4 that are no architectural decisions. The form of the address of an artifact has its own record, ADR 0024. The spec `artifact-revisions` holds the behaviour of the first change. This file holds the reasons and the forms that were not chosen.

Decisions 1 to 15 were made on 2026-12-21, in the Idea phase of the change `artifact-model`. Decisions 16 to 20 were made on 2026-12-22, in the Idea phase of the change `run-inputs`. Each decision ends with who decided it: the owner, the agent as a default that the owner may change, or a rule of the repo.

## The milestone as a whole

1. **The milestone is built as several changes.** The roadmap speaks of the first change of the milestone and names two points to settle in it. One change of the whole milestone cannot be reviewed at one plan gate. Each later change is a run of its own. (By: rule.)
2. **The changes are built in this order: outside kinds, then run inputs, then declarations.** Run inputs before outside kinds would give the start command a second pass, because a run input from a web address or a git commit waits for the outside kinds. Declarations before outside kinds would design the hand-over of a step before a pointer to a git commit exists, so the outside kinds might change the envelope a second time. (By: owner.)
3. **The first change holds the artifact model with the local file kind.** Every order starts with the model: an artifact with its facts and its address, and the commands to add, show and list one. The first change leaves out the web address, the git commit and the OCI artifact, the inputs of a run as artifacts, the declarations of a step, and a kind with a list by fact. (By: agent.)

## Things outside Loom

4. **Loom copies a web address and points at git and OCI.** A copy of everything would copy a container image or a repository, which can be gigabytes, and a git commit would no longer live where git tools find it. Never a copy would leave Loom unable to show what a run read when a web page changes, and the check and the replay of a run need that content. A web address has no content id that cannot change, so it is copied. A git commit and an OCI digest cannot change, so they are pointed at. (By: owner.)
5. **A local file is copied into the store of Loom.** A path can change and has no content id, so a pointer would not fix a revision. The local file kind is Loom's own store of files under their digest. (By: agent.)
6. **A folder is left out of the first change.** It adds one file to the kind. (By: agent.)

## What a step takes in and gives out

7. **A step gets only what it declares as its input.** The other form was everything, with the declaration as a record. A step could then read what it did not declare, so the record could be wrong and nothing would show it. Milestone 7 would have to make the rule strict anyway. (By: owner.)
8. **The question and the prompt of a start, the frozen file of a snapshot, and the output that a step hands to later steps become artifacts.** The owner's aim is that every input and every output of a step is an artifact. The manifest and the step modules that a run used did not get picked. The output of a step for later steps waits for the fourth change (point 18). (By: owner.)
9. **The rule covers what a step hands over: its data and its files.** A secret must never be stored as an artifact. The config of a step is a part of the manifest. The outcome, the error and the tool call counts steer or measure the run, and no later step takes them in. Whether the answer of a gate and the conversations with the model become artifacts is asked in the run of the change that adds the declarations, because the first change does not rest on it. (By: agent.)

## Facts and kinds

10. **A fact belongs to one revision.** Where and when a web address was read, or which commit a branch named, differs from revision to revision and has no home on the artifact. A fact that is set later would also change what an approved revision says about itself. Facts on both levels would need two sets of rules and a history for the facts of the artifact. (By: owner.)
11. **The first change has open facts only.** It gives an artifact no kind and no list by fact. What a kind is, and who may say it, is settled before the Pane exists to test it. Declared fields and sorted queries are designed with no screen that uses them, in the part of the roadmap that builds nothing for the platform. (By: owner.)
12. **The terms Fact, Capture, Storage kind and Pointer go into the glossary.** (By: owner.)

## Records

13. **The address has its own ADR,** 0024. The interface of the storage kinds waits for the second change, which builds it with the first pointer. One kind that keeps bytes in a folder would shape an interface that a pointer to a host that can fail would then reshape. (By: owner.)
14. **The term Address does not go into the glossary.** (By: owner.)
15. **The add command takes any file.** Text only would be a rule that is built now and removed two changes later, and a person could not keep a PDF in Loom until then. A run still takes in only text from a project artifact for now. (By: owner.)

## What a run takes in

16. **A thing is an artifact when two questions both get a yes.** Can it be kept so that it is the same tomorrow? Does somebody need to name it later? The first is needed because a revision never changes. The second keeps out what is stored and nobody opens. So these are no artifact: an address, a secret, something live, a setting, a signal and the history of a run. (By: the agent proposed the test, and the choice of the owner followed it.)
17. **The third change names only what a run takes in already.** That is the question, the prompt and the frozen file of a snapshot. The other forms were named inputs together with a real workflow that uses them, which is much larger because the workflow needs a role, prompts and a check of its quality, and the earlier plan proven with the test workflow, which guesses a form that may have to change. (By: owner.)

    This puts off the items below until a workflow needs them, because no workflow in the repo needs one now, so its form would be a guess. The owner answered the first questions on them before putting them off, and the change that takes them up starts from these answers:
    - A workflow declares named inputs. Each one is required, unless the workflow marks it as optional.
    - A step gets the files of a git commit or an OCI artifact in a folder. Loom fetches them at the start and keeps them until the run ends.
    - A start takes a source from outside, which Loom adds to the artifact store by itself.
    - An artifact that another run wrote can be an input.
18. **A file that is no text from a step waits for the fourth change,** which designs what a step gives out. In this change it would make the form in which a step returns its results change twice. The data that a step hands to the next step waits for the fourth change too, so point 8 holds for it only from then. (By: the owner for the file, the agent for the data.)
19. **The three artifacts of a run are named `question`, `prompt` and `snapshot`.** The other form was `question.txt`, `prompt.txt` and `snapshot.json`, which is longer and which a step can more easily choose too. (By: owner.)
20. **A version of a website, such as test or staging, can become an artifact later,** as the storage kind "Web server" of the roadmap. (By: owner.)
