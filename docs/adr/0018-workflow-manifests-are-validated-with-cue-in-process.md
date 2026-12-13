# Workflow manifests are validated in-process with CUE

Status: decided by the owner, 2026-12-02, in the explore of `workflow-manifests`. Milestone 3 in `docs/roadmap.md`. The change `add-workflow-manifests` built the first part, and the change `migrate-workflows-to-manifests` migrated every workflow.

**Context.** In milestone 3, a Loom workflow becomes a hand-written JSON manifest (`workflow.json`) whose steps point to Dagger modules. The owner wants every step kind, transition rule and manifest field defined in CUE schemas, so that the schema is easy to read, holds structural constraints and validates manifests directly. Today `go.mod` holds only `modernc.org/sqlite`, and principle 10 (`docs/principles.md`) requires a decision record for any new dependency. The decision binds `go.mod`, the `loom` binary, `internal/kernel` manifest loading, `loom check` and the `.cue` schema files. The drivers, in order, are: one source of truth for schema validation at both authoring time and runtime, single-binary portability with no extra CLI required at runtime, and keeping the dependency footprint bounded.

## Decided

1. **Add `cuelang.org/go` to `go.mod` and embed the `.cue` schema files in `loom`.** The `.cue` files live in the repository, where a person can read them and run `cue vet` on them directly. The Go package embeds them with `//go:embed` and validates every manifest JSON against them in-process.
2. **Every manifest check uses this one CUE validator.** `loom start`, `loom check` and the Go unit tests all call the same in-process CUE check before running Go graph checks (reachability from `entry`, `max_visits` on cycles) and module reference checks.

## Considered

- **Shell out to the `cue` CLI (`cue vet`) as a subprocess.** Rejected by the owner: it avoids a new Go dependency, but it requires a pinned `cue` binary on `PATH` wherever `loom` runs, needs temporary files for the embedded schema and adds subprocess overhead and stderr parsing to every validation.
- **Run `cue vet` only in `scripts/check.sh` and CI, and validate in Go at `loom start`.** Rejected by the owner: two validators can drift apart, and external manifests passed to `loom start` would not be checked against the CUE schema at runtime.

## Consequences

- Good: one CUE schema is the single source of truth for authors, `loom check`, `loom start` and unit tests, with no drift between static docs and runtime checks.
- Good: `loom` remains one self-contained Go binary with no runtime dependency on an external `cue` executable.
- Bad: `go.mod` and `go.sum` gain `cuelang.org/go` and its transitive Go dependencies, which increases the compiled binary size, build time and dependency maintenance surface.
- Bad: graph properties that CUE cannot express cleanly (such as reachability from `entry` and cycle `max_visits` enforcement) still live in Go code beside the CUE schema, so validation has two layers (CUE for structure and closed sets, Go for graph and filesystem checks).
- `AGENTS.md` is updated to remove the line stating that Loom has no CUE.
- Confirmation: unit tests in `internal/kernel` validate valid and invalid manifests through the embedded CUE schema, `loom check` runs on every workflow under `workflows/` in `scripts/check.sh`, and `go vet ./...` passes with no `cue` binary invoked by `loom`.

## Review when

`cuelang.org/go` causes unacceptable binary size or build time, breaks on a Go toolchain upgrade, or a future schema language replaces CUE across Loom.
