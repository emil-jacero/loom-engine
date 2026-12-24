# Feedback architecture for milestone 2

Status: draft, 2026-11-27. The list of methods on a gate, which this note describes, is superseded by ADR 0029 (2026-12-22): a gate declares its kind, each method serves the kinds it can, and a review gate names its page. An artifact keeps its list of methods. Written during the explore step for milestone 2 (`docs/roadmap.md`, section 2). It records the design as discussed so far, at a high level. It is not complete: the open points are listed at the end.

Each decision carries a mark:

- **owner**: the owner decided it.
- **assumed**: the agent assumes it, and the owner has not confirmed it.
- **open**: no decision yet.

The core decisions about the store are fixed in `docs/adr/0008-feedback-is-one-append-only-store-of-records.md`. This note builds on `feedback.md` and `prompt-parts.md` in this folder. Where this note and `feedback.md` differ, this note is newer. The evidence is in `docs/research/feedback-loops/report.md` and `ai-platform/research/workflow-services/report.md`.

## The goal

What a person says about a result changes the next run, and nobody rewrites the workflow to make that happen.

The design has to serve three users of it:

- the deep-research workflow, now
- routine workflows such as CVE triage, in v1
- the software factory, later

The kernel holds nothing that is specific to one of them.

## Two loops

| | In loop | Out of loop |
|---|---|---|
| Changes | the context of a run | the workflow itself |
| What that is | every input to a workflow: the question and the content of each slot | the topology, the role code, the role prompts, the list of slots |
| Workflow version | stays the same | a new version |
| Needs | a binding that the run records | a test |
| When | milestone 2 | milestone 9, with the Lab |

The owner's definition of the in loop (2026-11-27, renamed 2026-12-13): it adds new context from earlier feedback, with no rewrite of the workflow. Any context that is an input to a workflow belongs to it.

## The parts

```
  person
    |
    |  command line, or a review page at a gate
    v
+--------------------------- kernel (Go, one SQLite store) ---------------------------+
|                                                                                     |
|   feedback records        journal                      artifacts                    |
|   append-only table       gate answers,                files named by SHA-256,      |
|                           slot bindings per run        never changed                |
|                                                                                     |
+-------------------------------------------------------------------------------------+
        |                                                        ^
        | a snapshot, handed to a step as a folder               | a new artifact
        v                                                        |
+--------------------------- derivation workflow ---------------------------+
|   a normal run in a Dagger module: recall builder, example picker,        |
|   ADR writer, CVE calibrator                                              |
+---------------------------------------------------------------------------+

  a run binds a slot with a flag at its start  -->  the run gets the revision as context
```

The kernel never calls a model (principle 1), so every step that learns from feedback is a workflow. The kernel stores, checks and records.

## Feedback records

A feedback record is one thing a person said about one target.

- **One store, one shape** (owner). A comment on a report and an answer to a question are the same kind of record.
- **Fields:** target, scope, kind, value, reason, author, time, and `repeats`.
- **Target** (owner): a part of an artifact, or a gate in a run.
  - `{artifact: sha256:ab…, selector: {quote: "…"}}`
  - `{run: r-01, step: plan}`
- **Selector** (owner): the whole artifact, a quote, or an item and a field. The kernel checks that the quote is in the artifact and that the item exists. An artifact never changes, so a selector never loses its place.
- **Kind:** a comment, a rating, a correction or an accept. To accept takes one command, and gives a record of the kind `accept`. To disagree takes a reason.
- **Scope:** a name that the workflow declares. Deep research declares `sources`, `style` and `coverage`. The software factory declares `product`, `architecture` and `program`.
- **`repeats`** (owner): the id of an earlier record that said the same thing. A person sets it.
- **Declared in the topology** (owner): each workflow declares its scopes, its ratings with their scale and pass mark, and the fields that a person can correct. The kernel checks ratings and corrections against the run's own copy of the topology. A comment is free on any part.
- **Storage** (owner): an append-only table in the store. When a derivation run starts, the kernel writes the records that it selects as one artifact. The run names that digest as its input, so the record shows exactly what the run read.
- **Timing:** a person gives feedback at a gate, or after the run is delivered. A delivered run stays delivered.

Ratings as a direct reward signal are not ruled out (owner). A constrained workflow can use them where there is no risk that the model learns to please the rater.

The owner has not decided to use Hearsay. This design does not depend on it.

## How feedback gets in

One JSON format for records, and three entrances (owner):

```
review page at a gate        -->  kernel listener, with the token of loom open
gate from the command line   -->  loom answer r-01 revise --feedback review.json
after the run is delivered   -->  loom feedback import review.json
                                  loom feedback comment | rate | correct | accept
```

The kernel saves a gate answer and its records in one transaction (principle 4).

## Gates and review pages

A gate declares a list of methods in the topology, and a person answers it through one of them (owner, ADR 0009). An artifact declares its own list in the `feedback` block. A gate or an artifact with no list takes the command line only.

```
gate "plan"
  answers: approve | revise
  methods:
    - kind: command
    - kind:     annotate
      module:   plannotator
      function: annotate        returns the page as a Dagger service
      inputs:   [plan.md]       one artifact, by digest
      results:  {approve: approve, feedback: revise}
```

- **Kind** says what the answer is. `command` is the command line. Each other kind has one fixed answer schema, and the kernel checks it. The `annotate` answer is one of the gate's answers, plus one feedback record per comment.
- **Module and function** say which program shows the page. A workflow keeps its kind when the program changes.
- **Results** map the two results of a page, `approve` and `feedback`, each to one of the gate's answers. A method on an artifact has no inputs and no results.
- **Milestone 2 builds one page kind and one page program** (owner): `annotate`, shown by Plannotator. Plannotator runs in a container as a service from a module of its own, on the person's own machine (ADR 0010). The name `form` is reserved for a later kind.
- **The kernel names no product.** The wrapper around Plannotator lives in the module.

The flow at a gate:

1. The run reaches the gate. The kernel records the gate and its inputs. It records no token.
2. The person opens the gate with `loom open <run>`. The command makes a random token and keeps it in memory only. It starts the service through Dagger, with the recorded artifact and the address of its listener as input.
3. The person reviews the page in the browser.
4. The wrapper turns Plannotator's result into feedback records and one result, `approve` or `feedback`. The command maps that result to one of the gate's answers, by the method's `results`.
5. The wrapper sends the answer and the records to the listener of `loom open`, with the token.
6. The command checks the token, saves the answer and the records, and stops the service.

What the prototype showed (2026-11-27, Plannotator 0.28.32, Dagger v1.0.0-beta.28):

- Plannotator runs in a container, and its page reaches the host browser. A cold start takes 5.1 s and a warm start 1.1 s.
- The result is `{"decision": "annotated", "feedback": "<Markdown>"}`. Each comment has its kind, its line and the exact selected text, inside one Markdown string. The wrapper parses that string (owner). The Plannotator version is pinned, and a test holds a real result as a fixed sample.
- The Dagger command that serves the page does not exit when Plannotator exits. The kernel has to stop it.
- A service ends with its run. The owner accepts that. A later platform can keep a sandbox alive for a long time.

Plannotator is a new dependency, so principle 10 needs an ADR for it (open). Its licence is Apache-2.0.

## The in loop, step by step

1. People write feedback records.
2. A derivation workflow starts. Its question names the workflow to learn from. The kernel freezes a snapshot of the feedback records and the run records of that workflow, and a step of the run reads the snapshot as a folder (`add-snapshots`, `docs/snapshots.md`). The run produces an artifact: a recall set, a set of examples, a proposed ADR or a calibration table.
3. The artifact is a project artifact with revisions. A revision of the derivation run counts once that run is delivered. The delivery, after its gate, is the approval of the project owner (`feedback.md`, ADR 0011, `docs/milestones/2-feedback/decisions.md`).
4. A person starts the next run with the flag `--slot <slot>=<project artifact>`. The kernel binds the slot to one revision at the start of the run, and records the project artifact, the revision and the digest. Every step of the run gets that revision as context (`add-project-artifacts`).
5. A person can see what a slot holds, and can remove it.

Roles declare the slots (`docs/design.md`). A role's prompt text is part of the workflow, unless the role declares a slot for it (assumed, question A).

## The out of loop

Feedback that keeps coming back across runs becomes a proposed change to the workflow. The workflow's author approves it, and it ships as a new version with a test. This comes in milestone 9.

## The problem ledger

Both loops have the same shape (owner, 2026-11-27): see a failure, name the problem, propose a change, predict what it fixes, try it, record what happened.

The shape comes from the paper "Self-Improvement Memory Enables Continual Recursive Self-Improvement" (arXiv 2611.18856v1, Google Cloud AI, Google DeepMind and Penn State). The paper tested it for a loop that rewrites an agent's harness, with automatic scores. That is the out of loop here. Its use for the in loop is an inference, not a finding of the paper.

The two loops share one memory: a list of problems. Each problem holds every attempt to fix it.

```
problem: "reports cite vendor blogs as evidence"        scope: sources
  records:   r-12, r-19 (repeats r-12), r-31 (repeats r-12)

  attempt 1  in-loop      recall item bound to scope.recall    model X, workflow v3
             predicted: no repeat     observed: repeated in 2 of 4 runs
  attempt 2  in-loop      two approved reports as examples     model X, workflow v3
             predicted: no repeat     observed: repeated in 1 of 3 runs
  attempt 3  out-of-loop  workflow v4 adds a source-check step  model X
             predicted: test passes   observed: passed, no repeat in 5 runs
```

| | In loop | Out of loop |
|---|---|---|
| An attempt is | a slot bound to a new artifact | a new workflow version |
| Proposed by | a derivation workflow | the author, a coding agent, later the Lab |
| Approved by | the project owner | the workflow's author |
| The outcome shows as | the same feedback comes back in later runs, or it does not | a test or a blind experiment |

Five rules from the paper hold for both loops:

1. **Remember by problem**, not by edit and not by comment. A chain of `repeats` is a problem.
2. **Write the prediction before and the outcome after.** Each attempt names the problem that it is meant to fix.
3. **Keep the reason and the failed attempts**, not only the result. In the paper, the problem names alone gave mixed results. The attempts with their outcomes won in every setting.
4. **Record the setting** of each attempt: the model, the workflow version and the project. Trust an entry less when the setting differs more.
5. **Keep what a loop learns from apart from what judges it.**

Three more rules follow for Loom (assumed):

- An outcome is a count, such as "repeated in 1 of 3 runs". It is never "fixed", because no repeat can also mean that nobody looked.
- A problem that survives several in-loop attempts becomes a proposed change to the workflow. The number is open.
- After a change of model or workflow version, the derivation workflow checks each inherited item again. Context that was tuned in one setting can make another setting worse.

Grouping records into problems is a judgement. A person makes it with `repeats`, or a derivation workflow proposes it. The kernel only counts.

Milestone 2 stores three fields and no ledger table. The ledger is computed from them later:

1. `repeats` on a record (owner).
2. `records` on each lesson of a recall artifact: the feedback records that the lesson came from. It is the prediction, because it names the complaint that the lesson is meant to stop. A later link of a record to a lesson stands in the list `links` of the artifact, beside the lessons, so the `records` of a lesson stay as they were made. It comes with `add-recall`.
3. The model and the workflow version of each run (owner). A run already stores its workflow version as `module_digest`. Each conversation that a step records already names its model (principle 5), so nothing new is stored.

### Feedback from models (open)

The owner's idea (2026-11-27): models give feedback in the same system, and the system tracks their predictions and duplicates. The improvement loop then improves itself.

- **The author of a record is a person or a model** (owner). A model author names its role, its model and its run. The author kind comes with `add-feedback-store`. No model writes a record in that change.
- **A model's record is a prediction of what a person says.** When a person later gives feedback on the same target, the kernel compares the two. The agreement rate is the track record of that reviewer.
- **A derivation workflow is a workflow.** It gets feedback records and problems like any other workflow. So the loop that improves runs is improved by the same loop.
- **The guard** (assumed): a model's record opens a problem and states a prediction. It does not count as an observed outcome. Only a person's record or a test counts.
- **The kernel calls no model** (principle 1). A model's record comes from a workflow step, in the same JSON format as every other record.

## How milestone 2 is measured

- **Where it runs** (owner): the experiment runs on the CVE workflow, `cve-severity`, not on deep research and no longer on the choice workflow (`docs/milestones/2-feedback/recall-test.md`). Deep research is too expensive for it and not useful enough yet. A run rates one CVE as low, moderate, important or critical, and code scores the severity against the one that Red Hat gave.
- **Done when** (roadmap): a correction of one run's answer changes the next answer, and on the test cases of the CVE workflow, runs with recall give the Red Hat severity more often than runs without it.
- **The cases** (owner): code picked them from the Red Hat security data, and no person picked one. 100 teaching cases became public in the first half of 2026, and each holds the statement of Red Hat. 500 test cases became public from July to October 2026. A component has at most two cases in a file, and no component of a teaching case is a test case. The dataset attribution and pick rules are in `docs/milestones/2-feedback/cve-look-1/data.md`.
- **The records** (`docs/milestones/2-feedback/recall-test.md`): a script writes the feedback records of a teaching pass from the Red Hat records, with the author kind `person`. A match gets an accept, and a miss gets a correction with the Red Hat severity and the statement as its reason. Such a record is an earlier judgement, not a reaction to the run. No run on a test case gets a record.
- **The first half** (`docs/milestones/2-feedback/recall-test.md`): after the lessons are approved, the teaching cases run twice more, with no recall and with recall. The half holds when the pass with recall gives the Red Hat severity on more of the cases that got a correction.
- **The pass mark** (owner) is set before the first run, and it is as strict as the MVP's. Each test case runs once in each of two test passes, one with no recall and one with the approved lessons. A case differs when exactly one pass gives the Red Hat severity. Recall meets the mark when two equal passes would reach its wins on the differing cases at most 11 times in 1,024, the chance of 9 wins of 10. With fewer than 7 differing cases the mark is not met.
- **Looks** (`docs/milestones/2-feedback/recall-test.md`): each scoring of a batch of test cases is a look with a number, and the record of a result names its look.
- **Repeats** (owner): the experiment reports how often the same feedback comes back across runs, with recall and without it. It is a reported number, not a pass mark.
- **What a step can read** (owner): only what the kernel passes to it, which is its bundle and its bound slots. A step of a workflow that learns from feedback also gets the snapshot, as a folder (`add-snapshots`). Dagger gives a function only its arguments. Loom adds no jail.

## The seven changes

| # | Change | Builds |
|---|---|---|
| 1 | `add-feedback-store` | feedback records with `repeats` and an author kind, selectors, the `loom feedback` commands, the declarations in the topology |
| 2 | `add-gate-ui` | the list of methods of a gate and of an artifact, the listener of `loom open` and its token, Plannotator as a module service, its wrapper and parser |
| 3 | `add-project-artifacts` | revisions with a why for every artifact, project artifacts, the `loom artifact` commands, the slots block of the topology, the flag `--slot` of `loom start` and the binding in the run record (ADR 0011, `docs/milestones/2-feedback/decisions.md`) |
| 4 | `add-snapshots` | the `snapshot` block of the topology, the question that names the workflow to learn from, the flag `--prompt` of `loom start`, the frozen file and its digest in the run record, and the snapshot folder that a step receives (`docs/snapshots.md`). No model step. |
| 5 | `add-choice-workflow` | the choice workflow, which answers a design question with one letter, its question set, and a script that scores a pass and writes its feedback records. No kernel code. |
| 6 | `add-recall` | the first derivation workflow, which reads a snapshot as a folder, distils feedback into lessons on a person's command and writes them through the slot `recall` (ADR 0012). Since ADR 0050 an automation that a person wrote may start it too |
| 7 | `cve-recall-test` | the CVE workflow, its frozen cases from the Red Hat security data, a script that runs a pass, writes the records of a teaching pass and counts both halves of the done-when, and the pass mark (`docs/milestones/2-feedback/recall-test.md`). No kernel code. |

The order is decided by the owner. The owner split the work of recall into the changes 4 and 6 in the explore of `add-recall`: change 4 is the kernel half, and change 6 builds the workflow on it. The owner moved the test of recall to the choice workflow, so change 5 comes before `add-recall`, which is built and tuned on it. The owner later moved the test to CVEs (`docs/milestones/2-feedback/recall-test.md`): change 7 tests recall on the CVE workflow, and the choice workflow is no longer its test bed. Change 1 also removes the outdated text about sealed folders from `AGENTS.md`, and the hook script that guarded the sealed folders (owner).

## How later workflows use it

- **Software factory.** An exploration asks questions, each with a scope: product, architecture or program. Each question is a gate, and each answer is a feedback record on that gate. An ADR writer is a derivation workflow: it reads those records and proposes ADRs. A bound ADR is context for the next exploration, which then does not ask the same question again.
- **CVE triage.** A person corrects the severity of one advisory. That is a correction on an item and a field. A calibrator workflow reads the corrections and produces the context for the next triage run.

Neither needs a change to the kernel. Each one declares its scopes, its fields and its slots.

## Open points

1. **Question A:** does anything outside declared slots belong to the in loop? Assumed: no.
2. **Question B:** what the first derivation workflow produces. The candidates are examples from approved runs, raw records chosen by rules, and a condensed recall set. The roadmap names the condensed set. The research found that condensed sets get worse over time.
3. **The ADR for Plannotator** (principle 10).
4. **The pass mark** of the experiment.
5. **The mapping** from a page's decision to the gate's answers, and what happens when the person closes the page with no decision.
6. **The test seams**, one per change.
7. **The shared list of slot names** (`prompt-parts.md`).
8. **The field that names the records of a derived item:** settled in `add-recall`. A lesson names its records in `records`, and a later link stands in `links`.
9. **The number of failed in-loop attempts** that moves a problem to the out of loop.
10. **Feedback from models:** which change adds the first model reviewer, and when its records count as an outcome.

## Noted for later

The owner stated these on 2026-11-28, at the end of the explore of recall. None of them is part of `add-project-artifacts`, `add-snapshots` or `add-recall`. The decisions of that explore are in ADR 0011, ADR 0012 and `docs/snapshots.md`.

1. **Feedback from any step** (owner). An agent writes a feedback record at any step of a workflow: an error that it detected, a compliance check that was wrong, a fact that was incorrect. The record says what happened and why, at the moment it happened. That is the raw material of the distiller, as each attempt is in the SIM paper. No step can write a record today: the envelope that a step returns has no place for one.
2. **Recall, version 2** (owner). Recall gathers from several project artifacts: product design, architecture design, program design, taste, project scope, and any other data that is meant to change the outcome of a workflow. It presents a different part to each role. The spec writer gets one part, the code writer another, and the document writer a third. Version 1 does not block this: a workflow can declare several slots, and ADR 0011 leaves room for a step that names its own slots.
3. **An out-of-loop workflow without the Lab** (owner). An optimization workflow, run in Loom, is allowed to change any part of the workflow that it works on. It needs no system that runs many test runs for one change. The full Lab stays in the future. The agent's condition, not yet confirmed by the owner: each such change carries a prediction, the workflow's author approves it at a gate, later feedback is counted against the prediction, and the earlier version stays in reach.
4. **The hand-over between the loops** (assumed). A lesson with no text for the roles says that context cannot fix what was observed. Such a lesson, or one whose complaint keeps coming back, is the input of the optimization workflow.
