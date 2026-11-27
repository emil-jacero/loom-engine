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
