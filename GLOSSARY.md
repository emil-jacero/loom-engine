# Loom

Loom runs workflows. Code decides the order of the steps, models do the work of a step, and people answer at gates. This glossary holds the words that the docs, the specs and the code of Loom use with one meaning.

## Language

**Artifact**:
A named piece of work that a step or a person wrote, or that a run took in when it started. It has a name that is unique in the project, and a list of revisions.
_Avoid_: File, output, document

**Revision**:
One state of an artifact. It never changes, and it records who made it and why.
_Avoid_: Version, snapshot

**Project artifact**:
An artifact that is shared across runs. A run is attached to it through a memory.
_Avoid_: Shared artifact, binding

**Memory**:
A named place in a workflow that a run binds to a project artifact when the run starts. A role reads the bound revision there, and a step writes the next one.
_Avoid_: Slot (the old word), input, parameter, context variable

**Lesson**:
One thing learned from feedback: what was observed, why, and a text for later runs. A lesson says to change a thing or to keep it.
_Avoid_: Problem, feedback item, entry, statement

**Snapshot**:
A frozen copy of the feedback and the run records of one workflow. It is made when a run that learns from them starts, and that run records what was frozen.
_Avoid_: Frozen copy, export, dump

**Agent**:
An LLM-backed step in a workflow. Each agent step is a standalone Dagger module that takes a bundle and returns a step envelope with a closed outcome.
_Avoid_: Worker, bot, assistant, long-lived agent

**In loop**:
Adapting within a fixed workflow version: making decisions, feeding context through memory (such as recall), or sending a run back to an earlier step to steer what is built without rewriting the workflow itself.
_Avoid_: Fast loop

**Out of loop**:
Stepping outside the workflow after reviewed runs to analyse decisions and feedback against outcomes and improve the workflow, skills, tools, prompts or guardrails into a new workflow version.
_Avoid_: Slow loop

**Journal**:
The record of one run in the store: one entry per event, written before the kernel acts on it.
_Avoid_: Log, trace, history

**Abandon**:
A person's act that ends an open run for good, with status abandoned, before the run reaches its end.
_Avoid_: cancel, kill, delete

**Stop request**:
The record that asks loom serve to cut the launch of a running run and end the run as abandoned.
_Avoid_: force stop, kill signal

**Gate kind**:
What a gate decides and what its answer carries: choice, review or form. The workflow declares it.
_Avoid_: Gate type, gate mode

**Method**:
A way through which a person answers a gate: the command line, the viewer or a page of a module. The journal names it with each answer.
_Avoid_: Surface, channel, UI

**Model call**:
One request from a step to the model and its reply, kept in the journal as two entries: one before the request goes out, and one when the reply has ended or the call has failed. The second entry holds the model's thinking apart from its answer.
_Avoid_: LLM call, completion, turn, span

**Replay**:
Showing a recorded run again from its journal, step by step, with nothing run again.
_Avoid_: Playback (milestone 7: go on from a step), rerun

**Go on**:
To make a new run that starts at a step of a run that has ended, with something changed or not. The earlier run stays as it was.
_Avoid_: Rewind, resume, fork, rerun

**Taken over**:
Said of a visit that a run did not do itself: it points at the visit of the earlier run that did.
_Avoid_: Copied, cached, reused

**Digest of a visit**:
One value for what a visit of a step was made from: the declaration of the step, its code, the number of the visit and each thing that it took in.
_Avoid_: Cache key, fingerprint, step hash

**Viewer**:
The local web page of Loom that lists runs and workflows, starts and abandons a run, and shows the replay of a run.
_Avoid_: UI, dashboard, frontend, run view

**Workflow drawing**:
The picture of a workflow: its steps, gates, ends and loops, each kind with its own shape.
_Avoid_: Flow, graph, diagram

**Fact**:
A named value that Loom records about a revision of an artifact, such as who added it, when, and in which run. It is fixed when the revision is written, and the set of facts is open.
_Avoid_: Metadata, label, attribute, property

**Kind**:
What a thing that a step gives is, such as a report or a severity rating. The step declares it, and Loom records it on the revision as a fact. A gate kind and a storage kind are other things.
_Avoid_: Type, category, class

**Capture**:
A revision whose content Loom read once from a web address and stored in its own store. It records the address and the time of the read.
_Avoid_: Download, fetch, snapshot

**Storage kind**:
A place where the content of a revision is kept, and the way Loom reads it there: Loom's own store of files, a git repository or an OCI registry. A web address is no storage kind, only the source of a capture.
_Avoid_: Backend, provider

**Pointer**:
A revision that keeps no content in Loom's own store, only the place of the content and its content id, such as a git commit id or an OCI digest.
_Avoid_: Link, reference

**Content id**:
The id that is made from the content itself, such as the id of a git commit or the digest of an OCI artifact. One id always names the same content.
_Avoid_: Hash, version, ref

**Gateway**:
The one door of Loom to the outside. A step calls a service through it, and the gateway checks the call, adds the credential, passes it on and records it.
_Avoid_: Proxy (the model proxy is another part), broker, firewall

**Closed engine**:
The Dagger engine that Loom starts for its steps. It has no network, and its one way out is the gateway.
_Avoid_: Sandbox, isolated engine, private engine

**Connection**:
One account at an outside service that a person has connected on this computer. It says where the credential is found and what it allows at most.
_Avoid_: Integration, account, secret

**Connector**:
The code that knows one kind of service, such as GitHub. It says which act a call is.
_Avoid_: Plugin, driver, adapter

**Grant**:
What a workflow lets one step reach outside: a connection with acts and what they act on, or hosts to read from. A program that is no step names the grants that its person gave it.
_Avoid_: Permission, scope, policy

**Base**:
The one commit of a repo that a run works on, with the name of the repo and of the branch.
_Avoid_: Head, starting point, snapshot

**Change**:
What a step did to the code of a repo since the base, as one text that names the base and that git can apply. In the texts of OpenSpec the word stands for a change of Loom itself.
_Avoid_: Diff, patch set, edit

**Act**:
One thing that a call does at a service, such as push or merge, on one thing, such as a branch.
_Avoid_: Action, operation, verb

**Actor**:
Who did something: a person, a launch of a step, an automation, live data or a program. It also names who stands at the start of the chain.
_Avoid_: User, caller, principal

**News**:
What the engine tells programs as it happens, over all runs: a run moved, a gate opened or closed, a revision or a record of feedback was written.
_Avoid_: Notification, webhook, event bus

**Rule**:
A query that chooses artifacts by their kind and by the declared fields of that kind, and orders them.
_Avoid_: Filter, search, view

**Key of a start**:
A text that a program gives with a start, so that sending the start again gives the same run and not a second one.
_Avoid_: Idempotency key, token, run id

**Outside call**:
One call to a service outside Loom through the gateway. The journal keeps it, also when it was refused.
_Avoid_: Request, egress

**Cost**:
What the model calls of a run cost at list prices, worked out when somebody asks. It is not known when that of one call is not known.
_Avoid_: Spend, price (what one token costs), bill

**Process step**:
A step that runs a program with no model. Its launch has no way to a model.
_Avoid_: Script step, code step, tool step

**Workflow step**:
A step that starts a run of another workflow, or one run for every item of a list, and gives what those runs delivered.
_Avoid_: Nested workflow, sub-workflow, fan-out

**Inner run**:
A run that a workflow step started. It is a run like any other, and names the outer run as its parent.
_Avoid_: Child run, sub-run

**Outer run**:
The run whose workflow step started an inner run. Its status is inside while an inner run is open.
_Avoid_: Parent run, main run

**Optional gate**:
A gate that a person can switch off when a run starts. The workflow names the answer that the run then goes on with, and the journal names it with the method `off`.
_Avoid_: Skippable gate, soft gate
