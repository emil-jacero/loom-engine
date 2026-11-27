# Proposal

## Why

Milestone 2 of `docs/roadmap.md` passes when a comment on one run's report changes the next report. Today a person gives that comment by typing each quoted passage into a shell. That is too slow for the reports of an experiment, and it invites wrong quotes. This change lets a person review an artifact on a page in the browser, at a gate and after a run is delivered. It also makes the way a gate is answered a choice of the workflow's author (ADR 0009).

## What Changes

- **A gate and an artifact list their methods.** A method is one way in which a person gives an answer or feedback. The workflow declares the allowed methods in the topology, and its author owns the list (ADR 0009).
- **The command line is a method like any other.** A gate with no list allows the command line only, as today. A gate with a list allows exactly the methods on it, so `loom answer` is refused at a gate that does not list the command line. The same rule holds for the `loom feedback` commands on an artifact.
- **A page in the browser is a method, of the kind `annotate`.** The kernel starts a module function that returns the page as a Dagger service, hands it the artifact as a file, and takes its result back through a listener with a token.
- **Two new commands.** `loom open <run>` opens the page of a waiting gate and saves the answer with its comments together. `loom review <run> <artifact>` opens the page for an artifact of a run, such as the report of a delivered run, and saves the comments only.
- **Plannotator is the first page program,** in a Dagger module of its own, `modules/plannotator` (ADR 0010). A parser in that module turns Plannotator's result into feedback records.
- **A comment whose quote is not found is kept.** It stays attached to its quote, and the kernel marks the record as failed with the reason. This holds for a result from a page only. The command asks the person to review again, and the next page shows that comment.
- **The plan of the deep-research workflow becomes an artifact,** `plan.md`, so that the page at the plan gate has a file to show.

## Out of scope

- A guard on the page's port. The page is reachable from the local network while a review is open (decided by the owner, ADR 0010).
- A second kind of page. The name `form` is kept for it.
- A reference to a published Dagger module. The `module` value is the name of a module in the modules folder for now.
- More than one artifact on one page.
- Recall, slots and the snapshot of records (`add-recall`), and the blind comparison (`recall-experiment`).
- A record written by a model.

## User stories

- As a person who reads a report, I want to select a passage in the browser and comment on it, so that I never type a quote.
- As a person at a gate, I want to answer and hand in my comments from one page, so that the next step gets all of them.
- As a person whose comment lost its passage, I want it kept and shown again, so that I can attach it again.
- As a workflow author, I want to list the methods of each gate, so that I decide how my gate is answered.
- As a workflow author, I want to use the page with one entry in my topology, so that my module holds no page code.
- As the author of a later page module, I want one contract for a page, so that my module works with no change to the kernel.

## Capabilities

### New Capabilities

- `gate-methods`: how a workflow declares the methods of a gate and of an artifact, how the kernel refuses a method that is not listed, and how a person sees the methods.
- `review-pages`: how a person opens a page at a gate or for an artifact, how the page's result is taken and saved, and how a comment that lost its passage is shown again.
- `plannotator-page`: how the Plannotator module turns a review into the result of a page.

### Modified Capabilities

- `gate-answers`: `loom answer` is refused at a gate that does not list the command line.
- `feedback-records`: a comment from a page keeps a quote that the kernel cannot find, with a mark. A gate answer is also recorded by `loom open`.

## Impact

- **Kernel (`internal/kernel`):** the topology takes a list of methods on a gate and on an artifact. The record check gets the mark for a page result. The Dagger runner starts and stops a page, and a listener takes its result.
- **Command line (`cmd/loom`):** the commands `loom open` and `loom review`. `loom answer` and the `loom feedback` commands check the list of methods. `loom status` and `loom feedback fields` print the methods.
- **Modules:** a new module `modules/plannotator`. `modules/research` and `modules/stub` deliver `plan.md` and declare their methods. `modules/stub` gets a stand-in page for the kernel's integration test.
- **Public contracts:** the topology format, the commands, the record format (one new field), the schema of the store (one new column), and the contract between the kernel and a page module.
- **Dependencies:** Plannotator, pinned, fetched into a container (ADR 0010). No new dependency of the Go program.
- **Docs:** `README.md` and `docs/research/loom-v1/feedback-architecture.md`.
