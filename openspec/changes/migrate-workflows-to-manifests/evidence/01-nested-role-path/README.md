# A step module four folders deep can load loom_role

**Question.** Can a Python step module under `workflows/<name>/modules/<step>/` depend on the shared package `loom-role` by the path `../../../../modules/role`?

**Check.** `run.sh` builds a copy of the layout in a folder outside the repo: a `dagger.toml` with the repo's Python SDK pin, a copy of `modules/role`, and one step module at `workflows/w/modules/s` whose only function returns `loom_role.__name__`. It runs `dagger generate -y`, then calls that function on the local engine. It calls no model.

**Result** (Dagger v1.0.0-beta.28, 2026-12-13, `output.txt`):

- `dagger generate -y` passed and wrote the mount `workspace.directory("../../../../modules/role")` into the module's entrypoint.
- `dagger api call --silent -m ./workflows/w/modules/s role` printed `loom_role`.

So the path works, and no step module needs a copy of `loom_role`.
