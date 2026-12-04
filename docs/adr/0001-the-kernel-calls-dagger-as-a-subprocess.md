# The kernel calls Dagger as a subprocess

Status: decided by the owner, 2026-11-22. MVP step 2 in `docs/mvp.md`.

**Context.** The kernel is written in Go. A step is a function in a Python Dagger module. The kernel has to run that function and get its result. The facts below were checked on Dagger v1.0.0-beta.27 (`docs/research/loom-v1/report.html`) and again on beta.28 in the scaffold.

## Decided

1. **One `dagger api call` subprocess per launch.** Each launch gets its own Dagger session, and no code is generated.
2. **The step function returns the envelope as a JSON string.** `--json` prints an object as a reference (`Type@xxh3:…`), not as JSON, so a string is the way to get the data out.
3. **A step cannot outlive the kernel.** The kernel starts the subprocess in its own process group and ends the group when the kernel stops. The end-to-end test asserts this, because an orphaned step keeps paying for model calls.
4. **The kernel reaches Dagger only through the `Runner` interface.** A fake runner serves the unit tests, and another runner can replace this one.

## Considered

- **A gRPC call.** Not available. Dagger's API is GraphQL. The engine carries it over a gRPC session (`docs/research/dagger-substrate-sandboxing/report-engine-internals.md`), so there is no separate gRPC API to call. The Go SDK is the client for the GraphQL API.
- **The Go SDK, loading the Python module at runtime.** It works. Rejected for the MVP, for three reasons:
  - It is a dependency that principle 10 would have to justify, and the MVP gains nothing from it.
  - A module's functions have no Go types unless code is generated, so the kernel would send the call as a query string. That is no safer than a command line.
  - A call that hangs would sit inside the kernel. A subprocess is ended with its process group, and a failed launch (principle 2) is an exit code or a time limit.

## Consequences

- Each launch costs a few seconds of startup. That does not matter for four steps.
- A failed launch gives the kernel an exit code and the text on stderr, not a typed error.
- One command-line argument holds at most 128 KB on Linux, and the findings passed to `write` can be larger. So the step's input is a file: `dagger api call --silent -m <module> <function> --bundle <file>`. The scaffold confirmed on beta.28 that a `File` argument takes a path on the host, with a bundle of 300 KB.

## Review when

The stepped-turn spike runs (milestone 3 in `docs/mvp.md`). A kernel that drives `llm.step()` makes many calls per turn, and then the Go SDK may be the better choice.
