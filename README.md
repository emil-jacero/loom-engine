# loom-engine

The Loom kernel and its workflow modules. Start with `docs/README.md`.

## Build and run

```
go build -o loom ./cmd/loom
./loom start stub "Why is the sky blue?"   # prints the run's id
./loom serve --drain                        # runs until nothing is ready
./loom status <run>                         # shows the plan and the gate's answers
./loom answer <run> approve
./loom serve --drain
./loom status <run>                         # shows where the report is
```

The store and the artifacts are in `.loom/` (`LOOM_HOME`). `modules/stub` is the workflow with canned steps. It calls no model.

`modules/research` is the real workflow, started with `./loom start research "<question>"`. Its `scope` step calls a model. `research` and `write` are still canned (MVP step 4).

## Feedback

A person can leave feedback on a run. Loom stores each record with the run (ADR 0008).

- `loom feedback comment <run> <artifact> "<text>"` stores a comment.
- `loom feedback rate <run> <artifact> <rating> <value>` stores a rating.
- `loom feedback correct <run> <artifact> "<new value>"` stores a correction.
- `loom feedback accept <run> <artifact>` stores an accept.
- `loom feedback list <run>` lists the records of a run.
- `loom feedback import <run> <file>` stores a file of records. Loom stores all of them or none.
- `loom feedback fields <run>` lists the scopes, ratings and correctable fields that the workflow declares.
- `loom answer <run> <answer> --feedback <file>` saves a gate answer and the records of the file together.

## Artifacts and revisions

An artifact has a name that is unique in the project, and a list of revisions (ADR 0011). A revision never changes. It records its content, who made it, when, and why. The list only grows.

- A run's own artifact is named `<run>/<name>`, such as `<run>/plan.md`. Each artifact that a step returns adds the next revision of it, also when the content is the same. Inside its run, the short name still finds the newest delivery.
- A project artifact is shared across runs. Its name holds lowercase letters, digits and hyphens, starts with a letter or a digit, and has at most 64 characters.
- Each artifact in the envelope of a step has a field `why`, a text that says why this revision was written. An artifact with no `why`, or with an empty one, makes the envelope invalid, and the launch fails.

A person reads and edits revisions with `loom artifact`:

- `loom artifact show <name>[@<revision>]` prints the content of a revision, the newest by default. It takes a project artifact and a run's own artifact.
- `loom artifact list <name>` lists the revisions of an artifact, oldest first, each with its number, maker, time, why and digest.
- `loom artifact list` with no name lists the project artifacts, each with the number of its newest revision.
- `loom artifact edit <name> -m "<why>"` opens the newest revision that counts of a project artifact in `EDITOR`. A changed file that is not empty becomes the next revision, made by `person`, with the given why. A new name starts with an empty file. The command refuses a run's own artifact: a run writes its own artifacts.

## Slots

A workflow declares its slots in the `slots` block of its topology. Each slot has a description, and a slot that a step writes through is marked with `write`. A run binds a slot to a project artifact when it starts:

```
./loom artifact edit team-lessons -m "The first lessons."
./loom start research "<question>" --slot recall=team-lessons
./loom status <run>                         # names the slot, the revision and its digest
```

- `--slot <slot>=<name>` binds the newest revision that counts. A revision counts when a person made it, or when the run that wrote it is delivered. `--slot <slot>=<name>@<revision>` binds that revision, whoever made it.
- The run keeps that revision to its end. Every step receives its content in the field `slots` of the bundle, also when a newer revision is added meanwhile.
- Loom refuses a slot that the workflow does not declare, a slot named twice, a run's own artifact, and a name or a revision that does not exist. A slot with `write` also takes a name with no revision yet.
- A step writes the next revision of the bound project artifact when an artifact in its envelope names the slot in its field `slot`.

The stub and the research workflow declare the slot `recall`, without `write`. Its content is a JSON object with a list `lessons`. Each role of the research workflow puts the `text` of each lesson into its prompt. The stub makes no use of the content.

## Methods and pages

A workflow lists the methods through which a person answers a gate or gives feedback on an artifact (ADR 0009). The method `command` is the command line. A method of the kind `annotate` is a page in the browser, served by a module function. `loom status <run>` prints the methods of the gate at which the run waits. `loom feedback fields <run>` prints the methods of each artifact. A gate or an artifact with no list takes the command line only. Loom refuses a method that the list does not name.

The stub and the research workflow list both methods for the gate `plan` and for `report.md`. Their plan step delivers the plan as the artifact `plan.md`. The page is Plannotator, in `modules/plannotator` (ADR 0010).

- `loom open <run>` opens the page of the gate at which the run waits. It prints the page's address. It saves the answer and the comments that the page hands in.
- `loom review <run> <artifact>` opens the page of an artifact of a run. It stores the comments that the page hands in. An approve also stores an accept. It changes nothing in the run.
- Both commands run until the page hands in its result, and then they stop the page. Ctrl-C stops the page and saves nothing.
- A comment whose quote Loom does not find in the artifact is stored and marked as failed. The command prints it, with the `loom review` command that shows it again on the page.

The page listens on a random port on every network interface, not only on the loopback address. Dagger cannot limit a forwarded port. While a page is open, a person on the same network who finds the port can read the artifact and answer in your place. Open a page only on a trusted network.

## Model calls

`loom serve` runs a proxy between the Dagger engine and the Anthropic API (ADR 0007). It takes Dagger's own tools out of every model call, except the ones a step's topology names in `builtin_tools`.

- The model key is `ANTHROPIC_API_KEY` in the environment of `loom serve`. A `.env` file is not read.
- The proxy listens on the Docker bridge address. `LOOM_PROXY_ADDR` sets another address that the engine can reach.
- `ANTHROPIC_BASE_URL` in the environment of `loom serve` is where the proxy sends the calls. The default is the Anthropic API.
- The `research` step searches with Brave Search. Its key is `BRAVE_API_KEY` in the environment of `loom serve`.

## Tests

| Level | Command | Needs |
|---|---|---|
| Unit | `go test ./...` | Go |
| Unit, Python | `python3 -m unittest discover -s modules/research/tests`, the same for `modules/tools/tests`, and `python3 -m unittest discover -s eval` for the script that blinds a scored round | Python 3 |
| Integration | `go test -tags integration ./...` | A local Dagger engine |
| End to end | `sh test/restart.sh` and `sh test/stop.sh` | Dagger and Docker |

## Dagger

The CLI and the engine are v1.0.0-beta.28. `dagger.toml` pins the Python SDK to a commit, because the released v1.8.0 does not compile on beta.28. After a change of a module's source, run `dagger generate -y`. Run it twice after a change of the function list in `modules/tools`, because that module's client for itself is one generation behind.
