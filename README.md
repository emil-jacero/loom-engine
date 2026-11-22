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

## Tests

| Level | Command | Needs |
|---|---|---|
| Unit | `go test ./...` | Go |
| Integration | `go test -tags integration ./...` | A local Dagger engine |
| End to end | `sh test/restart.sh` and `sh test/stop.sh` | Dagger and Docker |

## Dagger

The CLI and the engine are v1.0.0-beta.28. `dagger.toml` pins the Python SDK to a commit, because the released v1.8.0 does not compile on beta.28. After a change of a module's source, run `dagger generate -y`.
