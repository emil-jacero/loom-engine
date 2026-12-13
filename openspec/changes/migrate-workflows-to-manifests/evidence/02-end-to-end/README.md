# The end-to-end scripts on workflows/stub

Run in the fix round of verify, on the owner's word (2026-12-13), at commit 9a503d4. The scripts use `workflows/stub`, whose steps call no model. They restart and stop the shared local Dagger engine.

- `sh test/restart.sh`: PASS. The run was delivered after a restart of the kernel and the engine.
- `sh test/stop.sh`: PASS, for TERM and for KILL.

The full output is in `output.txt`. The scenario is "The restart and stop scripts run on workflows/stub" of `specs/workflow-manifests/spec.md`.
