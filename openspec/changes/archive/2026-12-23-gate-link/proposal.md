# Proposal: gate-link

## Why

A person cannot act on a gate in the viewer. The viewer shows a waiting gate and its answers, and nothing more: it shows no artifact, takes no answer, and cannot open the review page, which only `loom open` starts. A gate also lists its methods by name, so a new way to answer, such as the viewer, means an edit of every workflow.

## User stories

- As the owner, I want to answer a waiting gate in the viewer, so that I need no terminal to move a run on.
- As the owner, I want to read the artifact of a gate in the viewer before I answer, so that I see what I approve.
- As the owner, I want to open the review page of a gate from the viewer in a new tab, so that I can comment on passages with one click.
- As the owner, I want a gate that takes typed fields, such as a budget or a pick of a model, so that a step can read my settings.
- As a workflow author, I want to declare what a gate decides and shows, not each way to answer it, so that a new way to answer needs no edit of my workflow.

## What Changes

- **BREAKING:** a gate in `workflow.json` declares its gate kind, `choice`, `review` or `form`, in the field `gate_kind`, in place of a list of `methods`. A gate with no `gate_kind` is a choice. A review declares the artifacts it `shows` and may name a `page` with its module and the map of its results. A form declares its `fields`, each of the type `text`, `number`, `boolean` or `one_of`. A `methods` list on a gate is refused.
- Each method serves the gate kinds it can: the command line and the viewer serve every kind, and the page of a module serves a review. The journal names the method of each answer, now also `viewer`.
- The answer of a form carries its fields. The kernel checks them, and the step after the gate reads them with the answer.
- `loom answer` takes `--field <name>=<value>` for a form. `loom status` prints the gate kind of a waiting gate and the methods that serve it. `loom open` starts the page that a review gate names.
- A run that started before this change keeps its old `methods` list in its topology. The kernel reads that list as a gate kind, so the run still answers.
- The workflows `deep-research`, `recall` and `stub` declare their gates as reviews.
- The viewer gains `POST /api/runs/{id}/answer`, `GET /api/runs/{id}/artifacts/{name}` and `POST /api/runs/{id}/page`, behind its guard. The run page shows a waiting gate's artifacts, a button for each answer with a comment box and a confirm, the fields of a form, and a button that opens the review page in a new tab. The viewer starts that page itself and saves its result.

Out of scope:

- The gate kind `grant`, which waits for the gateway of milestone 5. Its name is kept.
- Comments on passages of an artifact in the viewer itself: they stay on the review page.
- The methods of an artifact in the `feedback` block, which stay as they are.

## Capabilities

### New Capabilities

- `gate-kinds`: how a gate declares its kind, what it shows and its fields, which method serves which kind, and how an answer of a form is checked.

### Modified Capabilities

- `gate-methods`: the methods of a gate go; a method that is not listed is refused for an artifact only; a person sees the kind of a waiting gate and its methods; the workflows declare reviews.
- `gate-answers`: `loom answer` takes the fields of a form, and the command line answers every gate kind.
- `review-pages`: `loom open` starts the page that a review gate names, and a page also ends with the viewer that opened it.
- `run-viewer`: the viewer answers a gate, shows its artifacts and starts its review page.
- `workflow-manifests`: a gate step takes its kind, and the page module of a gate is resolved and pinned.
- `recall-workflow`: the gate `review` is declared as a review.

## Impact

- `workflow.json` of every workflow with a gate, and its CUE schema.
- The kernel's topology, its answer path and the bundle of a step.
- `loom answer`, `loom open`, `loom status` and `loom view`.
- The page of the viewer.
- Docs that show the gate form or the methods of a gate: `docs/reference.md`, `README.md`, `docs/architecture.md` and `docs/program-design.md` (structure only).
- Two new decision records: a gate declares its kind (it supersedes points 2 and 3 of ADR 0009), and the viewer starts the review page (it amends point 2 of ADR 0020).
