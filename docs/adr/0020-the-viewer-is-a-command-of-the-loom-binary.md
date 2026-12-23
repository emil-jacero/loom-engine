# The viewer is a command of the loom binary

Status: decided by the owner, 2026-12-21, in the Idea phase of the change `journal-replay`. The change `journal-replay` builds it. Point 2 is amended by ADR 0030, 2026-12-22: the viewer starts the review page of a gate. Point 2 is also changed by ADR 0029, 2026-12-22, for the answer of a gate: the viewer's own page answers a gate of every kind, and only a review page that a gate names stays a page program in a Dagger module.

**Context.** A person needs to see what a run did: its steps, each model call and its thinking, and a live run as it goes. v0 had a page for this, served by its own binary. AGENTS.md said Loom has no UI, ADR 0010 rejected a page that Loom writes itself for annotation, and `docs/design.md` plans a separate loom-frontend repo. Loom is single user first, and the store is one SQLite file in WAL mode, which another process can read while `loom serve` writes. This decision binds `cmd/loom`, the store and the rule on UI code in AGENTS.md. The drivers, in order, are: a live run is a plain read of the store, one binary to install, and few moving parts for one person.

## Decided

1. **`loom view` serves the viewer.** It is a Go HTTP server in the `loom` binary, with the page files built in (`go:embed`). It reads `loom.db` directly.
2. **Loom has one page of its own: the viewer of its own store.** A page that takes a person's answer on an artifact stays a page program in a Dagger module (ADR 0010). The viewer may queue a run, through the same kernel function as `loom start`, and runs nothing itself.

## Considered

- **A Dagger module, as for the Plannotator page.** Rejected: Dagger opens the port on every interface, a live run would be streamed into a container, and the page ends with its command.
- **A separate loom-frontend repo with a data API in Loom.** Rejected: two repos and a stable API between them, for one person's tool.

## Consequences

- Good: a live run is a query on the same file, and the viewer needs no container and no network.
- Good: the fold of the journal and the layout of the workflow drawing are Go, under `go test`.
- Bad: Loom now holds UI code: HTML, CSS and JavaScript that `go test` does not reach. Verify looks at each screen in a browser.
- Bad: the plan of a separate loom-frontend in `docs/design.md` no longer covers the run view; it changes with this change.
- Confirmation: the HTTP API of `loom view` is tested through `httptest` against a temp store; AGENTS.md no longer says Loom has no UI.

## Review when

A second person uses Loom, a product outside Loom needs the same views, or the page grows past what plain modules keep readable.
