# loom-engine

Loom runs routine work as workflows. Code decides the order of the steps, AI models do the work inside a step, and a person decides at each gate. Each execution of a workflow is a run. A run can wait days for a person, and it survives a restart. What the person says about a result is stored, and later runs can learn from it.

This repo is the engine of Loom: the `loom` command, written in Go, and the workflows that it runs. Each step of a workflow is a small [Dagger](https://dagger.io) module, written in Python.

## Status

Loom is early and experimental. Today it runs on one machine, for one person. Version 1 has twelve milestones, and the first three are closed: a first workflow that survives a long wait, feedback, and workflows as folders. Milestone 4, artifacts, has started. Its first three changes are built: the artifact model, the sources outside Loom and the artifacts of what a run takes in. [`docs/roadmap.md`](docs/roadmap.md) holds the plan, and what each closed milestone showed.

[`docs/design.md`](docs/design.md) describes where Loom is going: a platform for teams. Most of that is not built yet.

## What you need

- Go 1.26.5 or newer.
- Dagger v1.0.0-beta.28, both the CLI and the engine. Loom is pinned to this version.
- Docker on Linux, which runs the Dagger engine. Loom starts an engine of its own with no network, so a step reaches only what its workflow names. `loom engine remove` takes it away.
- Python 3, for the unit tests only.
- git, to add or show a git commit as an artifact, and for the integration tests. No other command needs it.

## Try it

The workflow `stub` has canned steps. It calls no model, so it costs nothing.

```
CGO_ENABLED=0 go build -o loom ./cmd/loom
./loom check stub                           # checks the workflow and runs nothing
./loom start stub "Why is the sky blue?"    # creates a run and prints its id
./loom serve --drain                        # runs the step before the gate, then stops
./loom status <run>                         # the run waits at the gate "plan"
./loom answer <run> approve                 # the run is ready again
./loom serve --drain                        # runs the steps after the gate, then stops
./loom status <run>                         # the run is delivered
./loom artifact show <run>/report.md        # prints the report
```

`serve` is in the list twice on purpose. With `--drain` it stops when no run is ready, and a run that waits at a gate is not ready. So the first `serve` ran the step `scope`, which wrote a plan, and stopped. No process held the run while it waited for your answer. After `approve`, the second `serve` ran the steps `research` and `write`. `loom status <run>` lists each of these events in order.

Without `--drain`, `serve` keeps running and takes each run that becomes ready. Then you start it once, in a second terminal. `./loom up` does the same and also serves the viewer on `http://127.0.0.1:7420/`.

The stub stands in for the research workflow, so Loom prints its name as `deep-research`. Loom keeps its store and its artifacts in `.loom/`. `./loom help` lists every command.

## Run a real workflow

The other workflows call Claude models through the Anthropic API, and that costs money. `loom serve` reads the keys from its environment. It reads no `.env` file.

```
export ANTHROPIC_API_KEY=<key>
export BRAVE_API_KEY=<key>                  # the research step searches the web with Brave Search
./loom start deep-research "<question>"
./loom serve --drain
```

The run then goes on as in "Try it". It waits at the gate `plan` for `approve` or `revise`.

## The workflows

| Folder | What the workflow does |
|---|---|
| `workflows/deep-research` | Scopes a question, waits for you to approve the plan, researches the web, and writes a report. |
| `workflows/recall` | Reads the feedback on the runs of another workflow and writes lessons from it. You approve the lessons at a gate. |
| `workflows/cve` | Rates one security flaw (a CVE) by severity. It was built to test whether lessons help. |
| `workflows/fix-bug` | Goes from the text of a bug to a change of a repo that passes its tests. It pushes nothing. |
| `workflows/advisories` | Scores one published security advisory against a list of what a project runs. It asks you about a critical score. |
| `workflows/tender` | Sorts one public procurement notice into one of four bins. It was built for a second test of lessons. |
| `workflows/stub` | The research workflow with canned steps. It is for the tests, and for a first try of Loom. |

## What Loom does today

- **A workflow is a folder.** Its file `workflow.json` lists the steps and their order. Each step names its code, a module that is usually in the same folder. `loom check <workflow>` validates it and runs nothing.
- **A gate waits for a person.** A gate declares its kind: a choice, a review that shows an artifact, or a form that takes fields. You answer with `loom answer` (a form takes `--field <name>=<value>`, once for each field), in the viewer, or with `loom open` on the page of a review in the browser.
- **You can end a run.** `loom abandon <run>` ends a ready, waiting or inside run for good, with the runs inside it, and `--reason` says why. A running run gets a stop request instead: `loom serve` cuts its step and ends the run. The viewer has an Abandon button too. Its Start again button fills in a new start with the question, the prompt and the memory of a run.
- **Feedback is stored.** `loom feedback` stores a comment, a rating, a correction or an accept on a result. `loom review` takes comments on a page in the browser.
- **Later runs learn from it.** The `recall` workflow writes lessons from the feedback. A later run reads them when you start it with `--memory recall=<name>`.
- **Nothing is overwritten.** Each result is an artifact with a list of revisions. `loom artifact` adds a file, a web page, a git commit or an OCI artifact, lists and shows revisions, and prints their facts.
- **Every run is on record.** The journal of a run holds each step, each answer at a gate and each model call, with its request and reply.
- **You can watch a run.** `loom view` serves a page on `http://127.0.0.1:7420/` with the runs, their steps and each model call, also while a run goes on. At a waiting gate the page shows the artifact of a review, has a button for each answer with a confirm, and for a review with a page a button that opens the page in a new tab. `--addr` serves it on another address, with a token in the URL it prints.
- **A program can drive it.** `loom up` runs the engine and its web API with one command. Over it a program starts a run, hears that a gate opened, answers it, and reads what was written. [`examples/drive.py`](examples/drive.py) is a small program that does all of this.

A page of `loom open`, `loom review` or the viewer can be reached from your whole network. Open one only on a trusted network.

[`docs/reference.md`](docs/reference.md) explains each of these in full.

## Where things are

| Path | What it holds |
|---|---|
| `cmd/loom/` | The `loom` command. |
| `internal/kernel/` | The kernel, the core of the engine: the store, the loop that runs the steps, and the checks of a workflow. |
| `internal/view/` | The viewer that `loom view` serves: its page, and the code that turns a journal into what the page shows. |
| `workflows/` | One folder for each workflow. |
| `examples/` | A small program that drives Loom over its web API. |
| `modules/` | Code that the workflows share: the web tools, the review page, the tools that read past runs, the Python package of the roles, and the steps that work on the code of a repo. |
| `test/` | The end-to-end scripts and the helper modules of the tests. |
| `openspec/specs/` | The exact behaviour of each feature. |
| `docs/` | The design, the roadmap, the decisions and the results. |

## Read more

- [`docs/design.md`](docs/design.md): what Loom is for, and why.
- [`docs/roadmap.md`](docs/roadmap.md): the milestones, and what each closed one showed.
- [`docs/architecture.md`](docs/architecture.md): the parts of the engine, and one run from start to end.
- [`docs/reference.md`](docs/reference.md): the commands, the files and the fields.
- [`GLOSSARY.md`](GLOSSARY.md): the words that Loom uses with one meaning.
- [`docs/README.md`](docs/README.md): the list of all docs.

## Work on the code

```
sh scripts/test.sh     # the unit and integration tests: needs Docker and git, calls no model
sh scripts/check.sh    # the static checks: needs Node and the pinned OpenSpec
```

[`AGENTS.md`](AGENTS.md) holds the rules for work on this repo, for people and for coding agents: the flow from an idea to code, the commit rules and the setup of OpenSpec.

## Licence

Apache License 2.0. See [`LICENSE`](LICENSE).
