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
